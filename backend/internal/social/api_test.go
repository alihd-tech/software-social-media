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
func TestCursorAndMentions(t *testing.T){
 p:=Post{ID:"12345678-1234-1234-1234-123456789abc",CreatedAt:time.Now().UTC()}
 c,ok:=parseCursor(makeCursor(p));if !ok||c.ID!=p.ID||!c.Time.Equal(p.CreatedAt){t.Fatal("cursor round trip failed")}
 if _,ok=parseCursor("bad");ok{t.Fatal("accepted bad cursor")}
 if got:=mentions("hello @alpha and @alpha @beta");len(got)!=2||got[0]!="alpha"||got[1]!="beta"{t.Fatal(got)}
}
func TestSocialAndDiscoveryLifecycle(t *testing.T){
 dbURL:=os.Getenv("TEST_DATABASE_URL");if dbURL==""{t.Skip("TEST_DATABASE_URL not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,err:=pgxpool.New(ctx,dbURL);if err!=nil{t.Fatal(err)};defer db.Close()
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 var b [6]byte;if _,err=rand.Read(b[:]);err!=nil{t.Fatal(err)};prefix:="social"+hex.EncodeToString(b[:])
 defer func(){_,_=db.Exec(context.Background(),"DELETE FROM identities WHERE handle LIKE $1",prefix+"%");_,_=db.Exec(context.Background(),"DELETE FROM accounts WHERE email LIKE $1",prefix+"%@example.test")}()
 mux:=http.NewServeMux();identity.New(db).Register(mux);software.New(db).Register(mux);a:=New(db);a.Register(mux);a.RegisterDiscovery(mux)
 call:=func(method,path,token string,body any,want int)any{
  t.Helper();var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  r:=httptest.NewRequest(method,path,bytes.NewReader(raw));if token!=""{r.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();mux.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %s: %d want %d: %s",method,path,w.Code,want,w.Body.String())}
  var out any;if w.Body.Len()>0{if err:=json.Unmarshal(w.Body.Bytes(),&out);err!=nil{t.Fatal(err)}};return out
 }
 register:=func(suffix string)(string,string){
  v:=call("POST","/v1/auth/register","",map[string]string{"email":prefix+suffix+"@example.test","password":"test-password-123","handle":prefix+suffix,"displayName":suffix},201).(map[string]any)
  return v["token"].(string),v["activeIdentityId"].(string)
 }
 author,aid:=register("a");reader,_:=register("b")
 call("GET","/v1/social/feed","",nil,401)
 call("POST","/v1/social/posts",author,map[string]string{"body":"Followers update","visibility":"followers"},204)
 getPost:=func(token string)string{
  v:=call("GET","/v1/social/feed?mode=author&author="+aid,token,nil,200).(map[string]any)
  items:=v["items"].([]any);if len(items)==0{return ""};return items[0].(map[string]any)["id"].(string)
 }
 post:=getPost(author);if post==""||getPost(reader)!=""{t.Fatal("followers privacy failed")}
 path:="/v1/social/posts/"+post
 call("PUT",path+"/reaction",reader,map[string]string{"kind":"like"},404)
 call("PUT","/v1/social/follows/"+aid,reader,map[string]bool{"following":true},204)
 if getPost(reader)!=post{t.Fatal("follow did not expose post")}
 call("PUT",path+"/reaction",reader,map[string]string{"kind":"like"},204)
 call("PUT",path+"/bookmark",reader,map[string]bool{"saved":true},204)
 call("POST","/v1/social/posts",reader,map[string]string{"body":"Reply","visibility":"public","replyTo":post},204)
 call("GET",path+"/replies",reader,nil,200)
 call("POST","/v1/social/posts",reader,map[string]string{"body":"","visibility":"public","repostOf":post},403)
 call("PUT","/v1/social/follows/"+aid,reader,map[string]bool{"following":false},204)
 call("GET",path+"/replies",reader,nil,404)
 if getPost(reader)!=""{t.Fatal("unfollow did not hide post")}
 call("DELETE",path,reader,nil,404)
 call("DELETE",path,author,nil,204)
 if getPost(author)!=""{t.Fatal("deleted post still visible")}
 product:=call("POST","/v1/identities",author,map[string]string{"kind":"software","handle":prefix+"tool","displayName":prefix+" tool","bio":""},201).(map[string]any)["id"].(string)
 search:="/v1/discovery/software?q="+prefix
 if len(call("GET",search,"",nil,200).([]any))!=0{t.Fatal("draft leaked")}
 call("PUT","/v1/managed/software/"+product,author,software.Details{Tagline:"A tool",Category:"Tools",Technologies:[]string{"Go"},Platforms:[]string{"Linux"},Published:true},200)
 if len(call("GET",search+"&technology=Go&platform=Linux&category=Tools&sort=trending","",nil,200).([]any))!=1{t.Fatal("published software search failed")}
 call("POST","/v1/collections",reader,map[string]string{"name":"My tools"},204)
 collection:=call("GET","/v1/collections",reader,nil,200).([]any)[0].(map[string]any)["id"].(string)
 items:="/v1/collections/"+collection+"/items"
 call("GET",items,author,nil,404)
 call("PUT",items+"/"+product,author,map[string]bool{"saved":true},404)
 call("PUT",items+"/"+product,reader,map[string]bool{"saved":true},204)
 if len(call("GET",items,reader,nil,200).([]any))!=1{t.Fatal("collection save failed")}
 call("PUT","/v1/managed/software/"+product,author,software.Details{Tagline:"A tool",Category:"Tools",Published:false},200)
 if len(call("GET",items,reader,nil,200).([]any))!=0{t.Fatal("unpublished product leaked from collection")}
}
