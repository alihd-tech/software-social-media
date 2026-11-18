package identity

import (
 "bytes"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestValidation(t *testing.T){
 if !validProfile("my_app","My app","hello"){t.Fatal("valid profile rejected")}
 for _,h:=range []string{"a","UPPER","bad handle","_bad",strings.Repeat("a",31)}{if validProfile(h,"Name",""){t.Fatalf("accepted %s",h)}}
 if validProfile("valid"," ","")||validPassword("short")||validPassword(strings.Repeat("x",73)){t.Fatal("invalid input accepted")}
}
func TestToken(t *testing.T){
 a,h,e:=newToken();if e!=nil||len(a)!=43||len(h)!=32||!bytes.Equal(h,hashToken(a)){t.Fatal("bad token")}
 b,_,e:=newToken();if e!=nil||a==b{t.Fatal("token collision")}
}
func TestDecodeRejectsTrailingJSON(t *testing.T){
 r:=httptest.NewRequest("POST","/",strings.NewReader("{} {}"));w:=httptest.NewRecorder()
 if decode(w,r,new(credentials))||w.Code!=400{t.Fatal("accepted trailing JSON")}
}
func TestSecureMissingToken(t *testing.T){
 a:=New(nil);w:=httptest.NewRecorder();r:=httptest.NewRequest("GET","/v1/me",nil)
 a.secure(nil).ServeHTTP(w,r)
 if w.Code!=401{t.Fatalf("got %d",w.Code)}
}
