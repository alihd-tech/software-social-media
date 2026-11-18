package identity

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
 "github.com/alihd-tech/software-social-media/backend/migrations"
)

// TEST_DATABASE_URL must point at a disposable PostgreSQL database.
func TestIdentityLifecycle(t *testing.T){
 url:=os.Getenv("TEST_DATABASE_URL");if url==""{t.Skip("TEST_DATABASE_URL not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,err:=pgxpool.New(ctx,url);if err!=nil{t.Fatal(err)};defer db.Close()
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal("migration not idempotent:",err)}
 var b [6]byte;if _,err=rand.Read(b[:]);err!=nil{t.Fatal(err)};prefix:="test"+hex.EncodeToString(b[:])
 defer func(){_,_=db.Exec(context.Background(),"DELETE FROM identities WHERE handle LIKE $1",prefix+"%");_,_=db.Exec(context.Background(),"DELETE FROM accounts WHERE email LIKE $1",prefix+"%@example.test")}()
 mux:=http.NewServeMux();New(db).Register(mux)
 call:=func(method,path,token string,body any,want int)map[string]any{
  t.Helper();var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  req:=httptest.NewRequest(method,path,bytes.NewReader(raw));if token!=""{req.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();mux.ServeHTTP(w,req)
  if w.Code!=want{t.Fatalf("%s %s: got %d want %d: %s",method,path,w.Code,want,w.Body.String())}
  var out map[string]any;if w.Body.Len()>0{if err:=json.Unmarshal(w.Body.Bytes(),&out);err!=nil{t.Fatal(err)}}
  return out
 }
 register:=func(suffix string)string{
  r:=call("POST","/v1/auth/register","",map[string]string{"email":prefix+suffix+"@example.test","password":"test-password-123","handle":prefix+suffix,"displayName":"Test "+suffix},201)
  return r["token"].(string)
 }
 owner:=register("owner");other:=register("other")
 app:=call("POST","/v1/identities",owner,map[string]string{"kind":"software","handle":prefix+"app","displayName":"Test App","bio":"Initial"},201)
 id:=app["id"].(string)
 call("POST","/v1/identities/"+id+"/activate",other,nil,403)
 call("PATCH","/v1/identities/"+id,other,map[string]string{"displayName":"Unauthorized","bio":""},403)
 var otherID string
 if err=db.QueryRow(ctx,"SELECT id::text FROM accounts WHERE email=$1",prefix+"other@example.test").Scan(&otherID);err!=nil{t.Fatal(err)}
 if _,err=db.Exec(ctx,"INSERT INTO identity_members VALUES($1,$2,'viewer')",id,otherID);err!=nil{t.Fatal(err)}
 call("POST","/v1/identities/"+id+"/activate",other,nil,200)
 call("PATCH","/v1/identities/"+id,other,map[string]string{"displayName":"Viewer cannot edit","bio":""},403)
 call("PATCH","/v1/identities/"+id,owner,map[string]string{"displayName":"Updated","bio":"New bio"},200)
 call("POST","/v1/identities/"+id+"/activate",owner,nil,200)
 me:=call("GET","/v1/me",owner,nil,200);if me["activeIdentityId"]!=id{t.Fatal("identity activation not persisted")}
 login:=call("POST","/v1/auth/login","",map[string]string{"email":prefix+"owner@example.test","password":"test-password-123"},200)
 call("POST","/v1/auth/logout",login["token"].(string),nil,204)
 call("GET","/v1/me",login["token"].(string),nil,401)
 // A separate session remains valid when one session is revoked.
 call("GET","/v1/me",owner,nil,200)
}
