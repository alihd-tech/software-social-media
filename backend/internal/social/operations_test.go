package social

import(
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
func TestOperationalSecurity(t *testing.T){
 dbURL:=os.Getenv("TEST_DATABASE_URL");if dbURL==""{t.Skip("TEST_DATABASE_URL not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 db,err:=pgxpool.New(ctx,dbURL);if err!=nil{t.Fatal(err)};defer db.Close()
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)};if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 var b [6]byte;if _,err=rand.Read(b[:]);err!=nil{t.Fatal(err)};prefix:="ops"+hex.EncodeToString(b[:])
 defer func(){_,_=db.Exec(context.Background(),"DELETE FROM identities WHERE handle LIKE $1",prefix+"%");_,_=db.Exec(context.Background(),"DELETE FROM accounts WHERE email LIKE $1",prefix+"%@example.test")}()
 mux:=http.NewServeMux();identity.New(db).Register(mux);software.New(db).Register(mux);a:=New(db);a.Register(mux);a.RegisterReputation(mux);a.RegisterModeration(mux)
 call:=func(method,path,token string,body any,want int)any{
  t.Helper();var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  r:=httptest.NewRequest(method,path,bytes.NewReader(raw));if token!=""{r.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();mux.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %s: %d want %d: %s",method,path,w.Code,want,w.Body.String())}
  var out any;if w.Body.Len()>0{if err:=json.Unmarshal(w.Body.Bytes(),&out);err!=nil{t.Fatal(err)}};return out
 }
 reg:=func(suffix string)(string,string){v:=call("POST","/v1/auth/register","",map[string]string{"email":prefix+suffix+"@example.test","password":"test-password-123","handle":prefix+suffix,"displayName":suffix},201).(map[string]any);return v["token"].(string),v["activeIdentityId"].(string)}
 author,aid:=reg("author");reader,_:=reg("reader");mod,_:=reg("mod")
 login:=map[string]string{"email":prefix+"author@example.test","password":"test-password-123"}
 second:=call("POST","/v1/auth/login","",login,200).(map[string]any)["token"].(string)
 if len(call("GET","/v1/auth/sessions",author,nil,200).([]any))!=2{t.Fatal("session list")}
 call("POST","/v1/auth/sessions/revoke-others",author,nil,204);call("GET","/v1/me",second,nil,401)
 call("POST","/v1/auth/password",author,map[string]string{"currentPassword":"wrong-password-123","newPassword":"new-password-123"},401)
 call("POST","/v1/auth/password",author,map[string]string{"currentPassword":"test-password-123","newPassword":"new-password-123"},204)
 call("GET","/v1/me",author,nil,401);call("POST","/v1/auth/login","",login,401)
 login["password"]="new-password-123";author=call("POST","/v1/auth/login","",login,200).(map[string]any)["token"].(string)
 call("POST","/v1/social/posts",author,map[string]string{"body":"Report target","visibility":"public"},204)
 post:=call("GET","/v1/social/feed?mode=author&author="+aid,author,nil,200).(map[string]any)["items"].([]any)[0].(map[string]any)["id"].(string)
 call("POST","/v1/social/posts/"+post+"/reports",reader,map[string]string{"reason":"spam"},204)
 call("GET","/v1/moderation/reports",reader,nil,403)
 decision:=map[string]string{"action":"hide","reason":"Confirmed spam"}
 call("POST","/v1/moderation/post/"+post+"/resolve",reader,decision,403)
 if _,err=db.Exec(ctx,"INSERT INTO platform_moderators(account_id) SELECT id FROM accounts WHERE email=$1",prefix+"mod@example.test");err!=nil{t.Fatal(err)}
 cases:=call("GET","/v1/moderation/reports",mod,nil,200).([]any);found:=false
 for _,v:=range cases{if v.(map[string]any)["id"]==post{found=true}};if !found{t.Fatal("missing report")}
 call("POST","/v1/moderation/post/"+post+"/resolve",mod,decision,204)
 call("POST","/v1/moderation/post/"+post+"/resolve",mod,decision,409)
 if len(call("GET","/v1/social/feed?mode=author&author="+aid,reader,nil,200).(map[string]any)["items"].([]any))!=0{t.Fatal("hidden post leaked")}
 var count int;if err=db.QueryRow(ctx,"SELECT count(*) FROM moderation_audit WHERE target_id=$1",post).Scan(&count);err!=nil||count!=1{t.Fatal("missing audit",err,count)}
 product:=call("POST","/v1/identities",author,map[string]string{"kind":"software","handle":prefix+"product","displayName":"Product","bio":""},201).(map[string]any)["id"].(string)
 call("PUT","/v1/managed/software/"+product,author,software.Details{Tagline:"Test",Category:"Tools",Published:true},200)
 review:=map[string]any{"rating":1,"body":"Review to moderate"};path:="/v1/reputation/software/"+product+"/review";call("PUT",path,reader,review,204)
 pub:="/v1/software/"+prefix+"product";rid:=call("GET",pub+"/reviews","",nil,200).(map[string]any)["items"].([]any)[0].(map[string]any)["id"].(string)
 call("POST","/v1/reputation/reviews/"+rid+"/report",author,map[string]string{"reason":"spam"},204)
 call("POST","/v1/moderation/review/"+rid+"/resolve",mod,decision,204)
 call("DELETE",path,reader,nil,204);call("PUT",path,reader,review,403)
 if call("GET",pub+"/reputation","",nil,200).(map[string]any)["reviewCount"]!=float64(0){t.Fatal("hidden review counted")}
}
