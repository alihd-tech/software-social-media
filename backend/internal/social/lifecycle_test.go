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
func TestRepositorySyntax(t *testing.T){
 for _,v:=range []string{"owner/repo","owner-1/repo.go"}{if !validRepo(v){t.Errorf("rejected %s",v)}}
 for _,v:=range []string{"https://github.com/owner/repo","owner/..","owner/.","owner/repo?x=1","owner/repo/extra","owner/%2e"}{if validRepo(v){t.Errorf("accepted %s",v)}}
 if !releaseText("v1","First release","Notes")||releaseText("","Title","")||releaseText("v1"," ",""){t.Fatal("release validation failed")}
}
func TestLifecycleCommunityMessaging(t *testing.T){
 dbURL:=os.Getenv("TEST_DATABASE_URL");if dbURL==""{t.Skip("TEST_DATABASE_URL not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,err:=pgxpool.New(ctx,dbURL);if err!=nil{t.Fatal(err)};defer db.Close()
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)};if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 var b [6]byte;if _,err=rand.Read(b[:]);err!=nil{t.Fatal(err)};prefix:="lc"+hex.EncodeToString(b[:])
 defer func(){_,_=db.Exec(context.Background(),"DELETE FROM identities WHERE handle LIKE $1",prefix+"%");_,_=db.Exec(context.Background(),"DELETE FROM accounts WHERE email LIKE $1",prefix+"%@example.test")}()
 mux:=http.NewServeMux();identity.New(db).Register(mux);software.New(db).Register(mux);a:=New(db);a.Register(mux);a.RegisterLifecycle(mux);a.RegisterCommunity(mux);a.RegisterMessaging(mux)
 call:=func(method,path,token string,body any,want int)any{
  t.Helper();var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  r:=httptest.NewRequest(method,path,bytes.NewReader(raw));if token!=""{r.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();mux.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %s: %d want %d: %s",method,path,w.Code,want,w.Body.String())}
  var out any;if w.Body.Len()>0{if err:=json.Unmarshal(w.Body.Bytes(),&out);err!=nil{t.Fatal(err)}};return out
 }
 reg:=func(suffix string)(string,string){v:=call("POST","/v1/auth/register","",map[string]string{"email":prefix+suffix+"@example.test","password":"test-password-123","handle":prefix+suffix,"displayName":suffix},201).(map[string]any);return v["token"].(string),v["activeIdentityId"].(string)}
 owner,ownerID:=reg("owner");reader,readerID:=reg("reader");other,_:=reg("other")
 product:=call("POST","/v1/identities",owner,map[string]string{"kind":"software","handle":prefix+"tool","displayName":"Sample","bio":""},201).(map[string]any)["id"].(string)
 managed:="/v1/managed/software/"+product;public:="/v1/software/"+prefix+"tool"+"/releases"
 release:=map[string]any{"version":"v1","title":"One","notes":"Notes","prerelease":false}
 call("POST",managed+"/releases",reader,release,404);call("POST",managed+"/releases",owner,release,204);call("POST",managed+"/releases",owner,release,409)
 if len(call("GET",public,"",nil,200).([]any))!=0{t.Fatal("draft release leaked")}
 call("PUT",managed+"/github",owner,map[string]string{"repository":"owner/repo"},204)
 if call("GET",managed+"/github",owner,nil,200).(map[string]any)["verified"]!=false{t.Fatal("unverified repository marked verified")}
 call("PUT",managed,owner,software.Details{Tagline:"A tool",Category:"Tools",Published:true},200)
 call("PUT","/v1/social/follows/"+product,reader,map[string]bool{"following":true},204)
 rid:=call("GET",public,"",nil,200).([]any)[0].(map[string]any)["id"].(string)
 call("POST",managed+"/releases/"+rid+"/announce",owner,nil,204);call("POST",managed+"/releases/"+rid+"/announce",owner,nil,204)
 notifications:=call("GET","/v1/notifications",reader,nil,200).(map[string]any)["items"].([]any);if len(notifications)!=1||notifications[0].(map[string]any)["kind"]!="release"{t.Fatal("announcement not idempotent")}
 call("PUT",managed+"/community",owner,map[string]string{"title":prefix,"description":"Public community"},204)
 cid:=call("GET","/v1/communities?q="+prefix,reader,nil,200).([]any)[0].(map[string]any)["id"].(string)
 cp:="/v1/communities/"+cid
 topic:=map[string]string{"kind":"feature","title":"Idea","body":"Details"}
 call("POST",cp+"/topics",reader,topic,403);call("PUT",cp+"/membership",reader,map[string]bool{"joined":true},204);call("POST",cp+"/topics",reader,topic,204)
 tid:=call("GET",cp+"/topics",reader,nil,200).(map[string]any)["items"].([]any)[0].(map[string]any)["id"].(string)
 call("PUT",cp+"/topics/"+tid+"/state",other,map[string]bool{"closed":true},403)
 call("POST",cp+"/topics/"+tid+"/replies",reader,map[string]string{"body":"Reply"},204)
 call("PUT",cp+"/topics/"+tid+"/state",owner,map[string]bool{"closed":true},204)
 call("POST",cp+"/topics/"+tid+"/replies",reader,map[string]string{"body":"Reply"},409)
 call("POST","/v1/messages/conversations",reader,map[string]string{"peerId":ownerID},204)
 conversations:=call("GET","/v1/messages/conversations",reader,nil,200).([]any);id:=conversations[0].(map[string]any)["id"].(string)
 path:="/v1/messages/conversations/"+id
 call("POST",path,reader,map[string]string{"body":"Hello"},204)
 call("GET",path,other,nil,404);call("GET",path,owner,nil,200)
 call("PUT","/v1/messages/blocks/"+readerID,owner,map[string]bool{"blocked":true},204)
 call("POST",path,reader,map[string]string{"body":"Blocked"},403)
 call("GET",path,reader,nil,200)
 call("POST","/v1/notifications/read-all",reader,nil,204)
 for _,n:=range call("GET","/v1/notifications",reader,nil,200).(map[string]any)["items"].([]any){if n.(map[string]any)["read"]!=true{t.Fatal("notification not read")}}
}
