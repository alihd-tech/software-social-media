package platform

import (
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "log/slog"
 "net"
 "net/http"
 "net/netip"
 "net/url"
 "os"
 "strings"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
)
type Security struct {
 Production bool
 Proxy netip.Prefix
 Origins map[string]bool
}
func LoadSecurity()(Security,error){
 s:=Security{Origins:Origins()}
 mode:=Env("APP_ENV","development")
 if mode!="development"&&mode!="production"{return s,fmt.Errorf("invalid APP_ENV")}
 s.Production=mode=="production"
 if v:=os.Getenv("TRUSTED_PROXY_CIDR");v!=""{
  p,e:=netip.ParsePrefix(v);if e!=nil||p.Bits()==0{return s,fmt.Errorf("invalid trusted proxy CIDR")};s.Proxy=p
 }
 if s.Production{
  raw:=os.Getenv("DATABASE_URL")
  u,e:=url.Parse(raw)
  if e!=nil||u==nil||u.Host==""||u.User==nil||(u.Scheme!="postgres"&&u.Scheme!="postgresql"){return s,fmt.Errorf("production database URL required")}
  password,ok:=u.User.Password();if !ok||len(password)<20||password=="software_dev"{return s,fmt.Errorf("strong database password required")}
  if os.Getenv("CORS_ORIGINS")==""{return s,fmt.Errorf("explicit production CORS origins required")}
 }
 for o:=range s.Origins{u,e:=url.Parse(o);if e!=nil||u.Host==""||u.User!=nil||u.Path!=""||u.RawQuery!=""||u.Fragment!=""||(u.Scheme!="https"&&(s.Production||u.Scheme!="http"))||strings.Contains(o,"*"){return s,fmt.Errorf("invalid CORS origin")}}
 return s,nil
}
func (s Security) trusted(r *http.Request)bool{
 h,_,e:=net.SplitHostPort(r.RemoteAddr);if e!=nil{return false};ip,e:=netip.ParseAddr(h);return e==nil&&s.Proxy.IsValid()&&s.Proxy.Contains(ip.Unmap())
}
func(s Security) client(r *http.Request)string{
 h,_,e:=net.SplitHostPort(r.RemoteAddr);if e!=nil{h="unknown"}
 if s.trusted(r){if ip,e:=netip.ParseAddr(r.Header.Get("X-Real-IP"));e==nil{return ip.Unmap().String()}}
 if ip,e:=netip.ParseAddr(h);e==nil{return ip.Unmap().String()};return "unknown"
}
func(s Security) secureTransport(r *http.Request)bool{return r.TLS!=nil||(s.trusted(r)&&r.Header.Get("X-Forwarded-Proto")=="https")}
type limitSpec struct{key string; max int}
func limits(r *http.Request,ip string)[]limitSpec{
 out:=[]limitSpec{{"ip:"+ip,600}}
 if r.Method=="POST"&&(r.URL.Path=="/v1/auth/login"||r.URL.Path=="/v1/auth/register"||r.URL.Path=="/v1/auth/password"){out=append(out,limitSpec{"auth:"+ip,8})}
 if r.Method!="GET"&&r.Method!="HEAD"&&r.Method!="OPTIONS"{
  if token,ok:=strings.CutPrefix(r.Header.Get("Authorization"),"Bearer ");ok&&len(token)==43{out=append(out,limitSpec{"write:"+token,60})}
 }
 return out
}
func allow(w http.ResponseWriter,r *http.Request,db *pgxpool.Pool,s Security)bool{
 for _,l:=range limits(r,s.client(r)){
  key:=sha256.Sum256([]byte(l.key));var hits int
  err:=db.QueryRow(r.Context(),`INSERT INTO api_rate_windows(bucket,window_start,hits) VALUES($1,date_trunc('minute',now()),1)
   ON CONFLICT(bucket,window_start) DO UPDATE SET hits=least(api_rate_windows.hits+1,1000000) RETURNING hits`,key[:]).Scan(&hits)
  if err!=nil{writeError(w,503,"temporarily unavailable");return false}
  if hits>l.max{w.Header().Set("Retry-After","60");writeError(w,429,"too many requests");return false}
 }
 return true
}
func writeError(w http.ResponseWriter,status int,msg string){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ =json.NewEncoder(w).Encode(map[string]string{"error":msg})}
type recorder struct{http.ResponseWriter;status int}
func(w *recorder) WriteHeader(status int){if w.status!=0{return};w.status=status;w.ResponseWriter.WriteHeader(status)}
func(w *recorder) Write(p []byte)(int,error){if w.status==0{w.WriteHeader(200)};return w.ResponseWriter.Write(p)}
func Middleware(mux *http.ServeMux,db *pgxpool.Pool,s Security)http.Handler{
 return http.HandlerFunc(func(base http.ResponseWriter,r *http.Request){
  w:=&recorder{ResponseWriter:base};start:=time.Now()
  defer func(){
   if recover()!=nil{slog.Error("request panic");if w.status==0{writeError(w,500,"internal error")}}
   // Do not log request bodies, authorization, query strings, concrete paths, IPs or private content.
   _,pattern:=mux.Handler(r);slog.Info("http request","method",r.Method,"route",pattern,"status",w.status,"duration_ms",time.Since(start).Milliseconds())
  }()
  w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Cache-Control","no-store");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Frame-Options","DENY")
  if r.URL.Path=="/healthz"||r.URL.Path=="/readyz"{mux.ServeHTTP(w,r);return}
  if s.Production&&!s.secureTransport(r){writeError(w,400,"HTTPS required");return}
  if s.Production{w.Header().Set("Strict-Transport-Security","max-age=31536000")}
  if o:=r.Header.Get("Origin");o!=""{w.Header().Add("Vary","Origin");if !s.Origins[o]{writeError(w,403,"origin not allowed");return};w.Header().Set("Access-Control-Allow-Origin",o);w.Header().Set("Access-Control-Allow-Headers","Authorization, Content-Type");w.Header().Set("Access-Control-Allow-Methods","GET, POST, PATCH, PUT, DELETE, OPTIONS");if r.Method=="OPTIONS"{w.WriteHeader(204);return}}
  if !allow(w,r,db,s){return}
  mux.ServeHTTP(w,r)
 })
}
