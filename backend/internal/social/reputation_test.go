package social

import (
 "bytes"
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "testing"
 "time"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/alihd-tech/software-social-media/backend/internal/identity"
 "github.com/alihd-tech/software-social-media/backend/internal/software"
 "github.com/alihd-tech/software-social-media/backend/migrations"
)
func TestReviewValidation(t *testing.T){
 for _,n:=range []int{-1,0,6,99}{if validReview(n,"test"){t.Errorf("accepted rating %d",n)}}
 if !validReview(5,"Works well")||validReview(3," ")||validReview(1,"bad\x00"){t.Fatal("review validation failed")}
}
func TestReputationLifecycle(t *testing.T){
 dbURL:=os.Getenv("TEST_DATABASE_URL");if dbURL==""{t.Skip("TEST_DATABASE_URL not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,err:=pgxpool.New(ctx,dbURL);if err!=nil{t.Fatal(err)};defer db.Close()
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)};if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 var b [6]byte;if _,err=rand.Read(b[:]);err!=nil{t.Fatal(err)};prefix:="rep"+hex.EncodeToString(b[:])
 defer func(){_,_=db.Exec(context.Background(),"DELETE FROM identities WHERE handle LIKE $1",prefix+"%");_,_=db.Exec(context.Background(),"DELETE FROM accounts WHERE email LIKE $1",prefix+"%@example.test")}()
 mux:=http.NewServeMux();identity.New(db).Register(mux);software.New(db).Register(mux);a:=New(db);a.Register(mux);a.RegisterReputation(mux);a.RegisterManagedReputation(mux)
 call:=func(method,path,token string,body any,want int)any{
  t.Helper();var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  r:=httptest.NewRequest(method,path,bytes.NewReader(raw));if token!=""{r.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();mux.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %s: %d want %d: %s",method,path,w.Code,want,w.Body.String())}
  var out any;if w.Body.Len()>0{if err:=json.Unmarshal(w.Body.Bytes(),&out);err!=nil{t.Fatal(err)}};return out
 }
 register:=func(suffix string)string{return call("POST","/v1/auth/register","",map[string]string{"email":prefix+suffix+"@example.test","password":"test-password-123","handle":prefix+suffix,"displayName":suffix},201).(map[string]any)["token"].(string)}
 owner,reader,voter:=register("owner"),register("reader"),register("voter")
 create:=func(token,suffix string)string{return call("POST","/v1/identities",token,map[string]string{"kind":"software","handle":prefix+suffix,"displayName":suffix,"bio":""},201).(map[string]any)["id"].(string)}
 product,target:=create(owner,"tool"),create(voter,"other")
 publish:=func(token,id string,on bool){call("PUT","/v1/managed/software/"+id,token,software.Details{Tagline:"Example",Category:prefix,Published:on},200)}
 pub:="/v1/software/"+prefix+"tool";managed:="/v1/managed/software/"+product;rep:="/v1/reputation/software/"+product
 review:=map[string]any{"rating":5,"body":"Works well"}
 call("PUT",rep+"/review",reader,review,404)
 publish(owner,product,true);publish(voter,target,true)
 call("PUT",rep+"/review",owner,review,403);call("PUT",rep+"/review",reader,review,204);call("PUT",rep+"/review",reader,review,204)
 call("PUT",rep+"/endorsement",reader,map[string]bool{"endorsed":true},204);call("PUT",rep+"/endorsement",reader,map[string]bool{"endorsed":true},204)
 summary:=call("GET",pub+"/reputation","",nil,200).(map[string]any)
 if summary["reviewCount"]!=float64(1)||summary["average"]!=float64(5)||summary["endorsements"]!=float64(1){t.Fatal(summary)}
 list:=func()[]any{return call("GET",pub+"/reviews","",nil,200).(map[string]any)["items"].([]any)}
 rid:=list()[0].(map[string]any)["id"].(string);vote:="/v1/reputation/reviews/"+rid+"/helpful"
 call("PUT",vote,reader,map[string]bool{"helpful":true},403);call("PUT",vote,owner,map[string]bool{"helpful":true},403)
 call("PUT",vote,voter,map[string]bool{"helpful":true},204);call("PUT",vote,voter,map[string]bool{"helpful":true},204)
 if list()[0].(map[string]any)["helpful"]!=float64(1){t.Fatal("duplicate vote")}
 call("PUT",rep+"/review",reader,map[string]any{"rating":4,"body":"Updated review"},204);if list()[0].(map[string]any)["helpful"]!=float64(0){t.Fatal("stale votes")}
 call("POST","/v1/reputation/reviews/"+rid+"/report",owner,map[string]string{"reason":"conflict"},204)
 link:=managed+"/relationships/"+target
 call("PUT",link,reader,map[string]any{"kind":"integration","saved":true},404)
 call("PUT",link,owner,map[string]any{"kind":"integration","saved":true},204)
 if len(call("GET",managed+"/relationships",owner,nil,200).([]any))!=1{t.Fatal("relationship missing")}
 related:=call("GET",pub+"/relationships","",nil,200).([]any);if len(related)!=1||related[0].(map[string]any)["kind"]!="integration"{t.Fatal(related)}
 recs:=call("GET","/v1/discovery/recommendations",reader,nil,200).([]any);found:=false
 for _,x:=range recs{v:=x.(map[string]any);if v["id"]==product{t.Fatal("seed recommended")};if v["id"]==target{found=true}}
 if !found{t.Fatal("related product not recommended")}
 // Joining a product suppresses historical conflicts, regardless of active identity.
 var account string;if err=db.QueryRow(ctx,"SELECT id::text FROM accounts WHERE email=$1",prefix+"reader@example.test").Scan(&account);err!=nil{t.Fatal(err)}
 if _,err=db.Exec(ctx,"INSERT INTO identity_members VALUES($1,$2,'editor')",product,account);err!=nil{t.Fatal(err)}
 summary=call("GET",pub+"/reputation","",nil,200).(map[string]any);if summary["reviewCount"]!=float64(0)||summary["endorsements"]!=float64(0){t.Fatal("conflict not suppressed")}
 publish(voter,target,false);if len(call("GET",pub+"/relationships","",nil,200).([]any))!=0{t.Fatal("hidden target leaked")}
 call("DELETE",rep+"/review",reader,nil,204)
 publish(owner,product,false);call("GET",pub+"/reputation","",nil,404)
}
