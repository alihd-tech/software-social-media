package platform

import (
 "net/http/httptest"
 "net/netip"
 "testing"
)
func TestProxyTrust(t *testing.T){
 s:=Security{Proxy:netip.MustParsePrefix("10.20.30.0/24")}
 r:=httptest.NewRequest("GET","http://example.com/v1/me",nil)
 r.RemoteAddr="192.0.2.1:1234";r.Header.Set("X-Real-IP","203.0.113.1");r.Header.Set("X-Forwarded-Proto","https")
 if s.client(r)!="192.0.2.1"||s.secureTransport(r){t.Fatal("trusted spoofed header")}
 r.RemoteAddr="10.20.30.5:1234";if s.client(r)!="203.0.113.1"||!s.secureTransport(r){t.Fatal("proxy not honored")}
 r.Header.Set("X-Real-IP","invalid");if s.client(r)!="10.20.30.5"{t.Fatal("invalid spoof")}
}
func TestLimits(t *testing.T){
 r:=httptest.NewRequest("POST","/v1/auth/login",nil)
 if l:=limits(r,"127.0.0.1");len(l)!=2||l[1].max!=8{t.Fatal(l)}
}
func TestProductionConfig(t *testing.T){
 t.Setenv("APP_ENV","production");t.Setenv("DATABASE_URL","");t.Setenv("CORS_ORIGINS","https://app.example.com");t.Setenv("TRUSTED_PROXY_CIDR","")
 if _,e:=LoadSecurity();e==nil{t.Fatal("accepted missing DB")}
 t.Setenv("DATABASE_URL","postgres://user:long-password-for-test@db/db?sslmode=require")
 if _,e:=LoadSecurity();e!=nil{t.Fatal(e)}
 t.Setenv("CORS_ORIGINS","http://app.example.com");if _,e:=LoadSecurity();e==nil{t.Fatal("accepted insecure origin")}
}
