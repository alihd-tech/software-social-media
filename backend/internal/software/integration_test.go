package software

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
 "github.com/alihd-tech/software-social-media/backend/migrations"
)

func TestSoftwareLifecycle(t *testing.T){
 dbURL:=os.Getenv("TEST_DATABASE_URL");if dbURL==""{t.Skip("TEST_DATABASE_URL not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,err:=pgxpool.New(ctx,dbURL);if err!=nil{t.Fatal(err)};defer db.Close()
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 var b [6]byte;if _,err=rand.Read(b[:]);err!=nil{t.Fatal(err)};prefix:="p2"+hex.EncodeToString(b[:])
 defer func(){_,_=db.Exec(context.Background(),"DELETE FROM identities WHERE handle LIKE $1",prefix+"%");_,_=db.Exec(context.Background(),"DELETE FROM accounts WHERE email LIKE $1",prefix+"%@example.test")}()
 mux:=http.NewServeMux();identity.New(db).Register(mux);New(db).Register(mux)
 call:=func(method,path,token string,body any,want int)map[string]any{
  t.Helper();var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  r:=httptest.NewRequest(method,path,bytes.NewReader(raw));if token!=""{r.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();mux.ServeHTTP(w,r)
  if w.Code!=want{t.Fatalf("%s %s got %d want %d: %s",method,path,w.Code,want,w.Body.String())}
  var out map[string]any;if w.Body.Len()>0{if err:=json.Unmarshal(w.Body.Bytes(),&out);err!=nil{t.Fatal(err)}}
  return out
 }
 account:=func(suffix string)string{return call("POST","/v1/auth/register","",map[string]string{"email":prefix+suffix+"@example.test","password":"test-password-123","handle":prefix+suffix,"displayName":suffix},201)["token"].(string)}
 owner,other:=account("owner"),account("other")
 h:=prefix+"product"
 p:=call("POST","/v1/identities",owner,map[string]string{"kind":"software","handle":h,"displayName":"Product","bio":"test"},201)
 id:=p["id"].(string);managed:="/v1/managed/software/"+id;public:="/v1/software/"+h
 call("GET",public,"",nil,404)
 call("GET",managed,"",nil,401)
 call("GET",managed,other,nil,404)
 draft:=call("GET",managed,owner,nil,200);if draft["published"]!=false{t.Fatal("new profile not private")}
 d:=Details{Tagline:"Example software",Category:"Developer tools",Technologies:[]string{"Go"},Published:true}
 call("PUT",managed,other,d,403)
 bad:=d;bad.LogoURL="http://example.org/logo";call("PUT",managed,owner,bad,400)
 call("PUT",managed,owner,d,200)
 visible:=call("GET",public,"",nil,200);if visible["id"]!=id||visible["published"]!=true{t.Fatal("published profile unavailable")}
 // Verify cursor shape and bounded result count. Other tests may run concurrently.
 list:=call("GET","/v1/software?limit=1","",nil,200);if len(list["items"].([]any))!=1{t.Fatal("invalid listing size")}
 call("GET","/v1/software?after=invalid","",nil,400)
 var otherID string;if err=db.QueryRow(ctx,"SELECT id::text FROM accounts WHERE email=$1",prefix+"other@example.test").Scan(&otherID);err!=nil{t.Fatal(err)}
 if _,err=db.Exec(ctx,"INSERT INTO identity_members VALUES($1,$2,'viewer')",id,otherID);err!=nil{t.Fatal(err)}
 call("GET",managed,other,nil,200);call("PUT",managed,other,d,403)
 if _,err=db.Exec(ctx,"UPDATE identity_members SET role='editor' WHERE identity_id=$1 AND account_id=$2",id,otherID);err!=nil{t.Fatal(err)}
 d.Tagline="Edited";call("PUT",managed,other,d,200)
 d.Published=false;call("PUT",managed,other,d,403)
 call("PUT",managed,owner,d,200)
 call("GET",public,"",nil,404)
 call("GET",managed,owner,nil,200)
}
