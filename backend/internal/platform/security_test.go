package platform

import (
 "net/http/httptest"
 "net/http"
 "context"
 "fmt"
 "os"
 "time"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/alihd-tech/software-social-media/backend/migrations"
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

func TestPersistentLimiter(t *testing.T){
 raw:=os.Getenv("TEST_DATABASE_URL");if raw==""{t.Skip("TEST_DATABASE_URL not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,err:=pgxpool.New(ctx,raw);if err!=nil{t.Fatal(err)};defer db.Close()
 if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
 // Each run gets an isolated test bucket; no global table truncation.
 startStamp:=uint64(time.Now().UnixNano())
 var minute time.Time;if err=db.QueryRow(ctx,"SELECT date_trunc('minute',now())").Scan(&minute);err!=nil{t.Fatal(err)}
 for n:=0;n<9;n++{
  r:=httptest.NewRequest("POST","/v1/auth/login",nil).WithContext(ctx);
  // Direct admission uses the same persistent upsert as the middleware via trusted test IP.
  s:=Security{Proxy:netip.MustParsePrefix("192.0.2.0/24")}
  r.RemoteAddr="192.0.2.1:1234"
  r.Header.Set("X-Real-IP",fmt.Sprintf("2001:db8:%x:%x::1",uint16(startStamp>>16),uint16(startStamp)))
  w:=httptest.NewRecorder()
  accepted:=allow(w,r,db,s)
  var current time.Time;if err=db.QueryRow(ctx,"SELECT date_trunc('minute',now())").Scan(&current);err!=nil{t.Fatal(err)};if !minute.Equal(current){t.Skip("minute boundary during fixed window test")}
  if n<8&&!accepted{t.Fatalf("request %d unexpectedly blocked: %d",n,w.Code)}
  if n==8&&(accepted||w.Code!=http.StatusTooManyRequests){t.Fatal("limit not enforced")}
 }
}
