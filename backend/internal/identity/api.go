package identity

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/mail"
 "regexp"
 "strings"
 "unicode/utf8"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgconn"
 "github.com/jackc/pgx/v5/pgxpool"
 "golang.org/x/crypto/bcrypt"
)

type API struct { db *pgxpool.Pool }
func New(db *pgxpool.Pool) *API {return &API{db}}
type Profile struct {
 ID string `json:"id"`
 Kind string `json:"kind"`
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Bio string `json:"bio"`
 Role string `json:"role"`
}
type principal struct {account, active string; hash []byte}
type credentials struct { Email string `json:"email"`; Password string `json:"password"`; Handle string `json:"handle"`; DisplayName string `json:"displayName"` }
type profileInput struct {Kind string `json:"kind"`; Handle string `json:"handle"`; DisplayName string `json:"displayName"`; Bio string `json:"bio"`}
var handleRE=regexp.MustCompile("^[a-z0-9][a-z0-9_]{2,29}$")
var uuidRE=regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
func validProfile(handle,name,bio string)bool{return handleRE.MatchString(handle)&&utf8.RuneCountInString(strings.TrimSpace(name))>=1&&utf8.RuneCountInString(name)<=80&&utf8.RuneCountInString(bio)<=500}
func validPassword(p string)bool{return len(p)>=12&&len(p)<=72}
func newToken()(string,[]byte,error){
 var b [32]byte
 if _,err:=rand.Read(b[:]);err!=nil{return "",nil,err}
 token:=base64.RawURLEncoding.EncodeToString(b[:]);return token,hashToken(token),nil
}
func hashToken(token string)[]byte{sum:=sha256.Sum256([]byte(token));return sum[:]}
func respond(w http.ResponseWriter,status int,value any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ =json.NewEncoder(w).Encode(value)}
func fail(w http.ResponseWriter,status int,msg string){respond(w,status,map[string]string{"error":msg})}
func decode(w http.ResponseWriter,r *http.Request,v any)bool{
 r.Body=http.MaxBytesReader(w,r.Body,32<<10)
 d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
 if err:=d.Decode(v);err!=nil{fail(w,400,"invalid request");return false}
 if err:=d.Decode(new(any));err!=io.EOF{fail(w,400,"invalid request");return false}
 return true
}
func dbError(w http.ResponseWriter,err error){
 var pe *pgconn.PgError
 if errors.As(err,&pe)&&pe.Code=="23505"{fail(w,409,"email or handle already in use");return}
 if errors.Is(err,pgx.ErrNoRows){fail(w,404,"not found");return}
 fail(w,500,"internal error")
}
func (a *API) Register(m *http.ServeMux){
 m.HandleFunc("POST /v1/auth/register",a.register)
 m.HandleFunc("POST /v1/auth/login",a.login)
 m.HandleFunc("POST /v1/auth/logout",a.secure(a.logout))
 m.HandleFunc("GET /v1/auth/sessions",a.secure(a.sessions))
 m.HandleFunc("POST /v1/auth/sessions/revoke-others",a.secure(a.revokeOthers))
 m.HandleFunc("POST /v1/auth/password",a.secure(a.changePassword))
 m.HandleFunc("GET /v1/me",a.secure(a.me))
 m.HandleFunc("GET /v1/identities",a.secure(a.list))
 m.HandleFunc("POST /v1/identities",a.secure(a.create))
 m.HandleFunc("PATCH /v1/identities/{id}",a.secure(a.update))
 m.HandleFunc("POST /v1/identities/{id}/activate",a.secure(a.activate))
}
func (a *API) secure(next func(http.ResponseWriter,*http.Request,principal))http.HandlerFunc{
 return func(w http.ResponseWriter,r *http.Request){
  token,ok:=strings.CutPrefix(r.Header.Get("Authorization"),"Bearer ")
  if !ok||len(token)!=43{fail(w,401,"authentication required");return}
  p:=principal{hash:hashToken(token)}
  err:=a.db.QueryRow(r.Context(),"SELECT account_id::text,active_identity_id::text FROM sessions WHERE token_hash=$1 AND expires_at>now()",p.hash).Scan(&p.account,&p.active)
  if errors.Is(err,pgx.ErrNoRows){fail(w,401,"invalid session");return};if err!=nil{dbError(w,err);return}
  next(w,r,p)
 }
}
func (a *API) register(w http.ResponseWriter,r *http.Request){
 var in credentials;if !decode(w,r,&in){return}
 in.Email=strings.ToLower(strings.TrimSpace(in.Email));in.DisplayName=strings.TrimSpace(in.DisplayName)
 addr,err:=mail.ParseAddress(in.Email)
 if err!=nil||addr.Address!=in.Email||len(in.Email)>254||!validPassword(in.Password)||!validProfile(in.Handle,in.DisplayName,""){fail(w,400,"invalid email, password (12–72 bytes), handle or display name");return}
 hash,err:=bcrypt.GenerateFromPassword([]byte(in.Password),12);if err!=nil{dbError(w,err);return}
 token,tokenHash,err:=newToken();if err!=nil{dbError(w,err);return}
 ctx:=r.Context();tx,err:=a.db.Begin(ctx);if err!=nil{dbError(w,err);return};defer tx.Rollback(ctx)
 var account,id string
 if err=tx.QueryRow(ctx,"INSERT INTO accounts(email,password_hash) VALUES($1,$2) RETURNING id::text",in.Email,string(hash)).Scan(&account);err!=nil{dbError(w,err);return}
 if err=tx.QueryRow(ctx,"INSERT INTO identities(kind,handle,display_name,account_id) VALUES('user',$1,$2,$3) RETURNING id::text",in.Handle,in.DisplayName,account).Scan(&id);err!=nil{dbError(w,err);return}
 if _,err=tx.Exec(ctx,"INSERT INTO identity_members VALUES($1,$2,'owner')",id,account);err!=nil{dbError(w,err);return}
 if _,err=tx.Exec(ctx,"INSERT INTO sessions(token_hash,account_id,active_identity_id,expires_at) VALUES($1,$2,$3,now()+interval '7 days')",tokenHash,account,id);err!=nil{dbError(w,err);return}
 if err=tx.Commit(ctx);err!=nil{dbError(w,err);return}
 respond(w,201,map[string]string{"token":token,"activeIdentityId":id})
}
func (a *API) login(w http.ResponseWriter,r *http.Request){
 var in credentials;if !decode(w,r,&in){return}
 if !validPassword(in.Password){fail(w,401,"invalid credentials");return}
 var account,hash,id string
 err:=a.db.QueryRow(r.Context(),"SELECT a.id::text,a.password_hash,i.id::text FROM accounts a JOIN identities i ON i.account_id=a.id WHERE a.email=$1",strings.ToLower(strings.TrimSpace(in.Email))).Scan(&account,&hash,&id)
 if errors.Is(err,pgx.ErrNoRows){fail(w,401,"invalid credentials");return};if err!=nil{dbError(w,err);return}
 if bcrypt.CompareHashAndPassword([]byte(hash),[]byte(in.Password))!=nil{fail(w,401,"invalid credentials");return}
 a.issueLogin(w,r,account,hash,id)
}
func (a *API) logout(w http.ResponseWriter,r *http.Request,p principal){
 if _,err:=a.db.Exec(r.Context(),"DELETE FROM sessions WHERE token_hash=$1",p.hash);err!=nil{dbError(w,err);return};w.WriteHeader(204)
}
func (a *API) profiles(ctx context.Context,account string)([]Profile,error){
 rows,err:=a.db.Query(ctx,"SELECT i.id::text,i.kind,i.handle,i.display_name,i.bio,m.role FROM identities i JOIN identity_members m ON i.id=m.identity_id WHERE m.account_id=$1 ORDER BY i.created_at,i.id",account)
 if err!=nil{return nil,err};defer rows.Close();out:=[]Profile{}
 for rows.Next(){var v Profile;if err=rows.Scan(&v.ID,&v.Kind,&v.Handle,&v.DisplayName,&v.Bio,&v.Role);err!=nil{return nil,err};out=append(out,v)}
 return out,rows.Err()
}
func (a *API) list(w http.ResponseWriter,r *http.Request,p principal){v,err:=a.profiles(r.Context(),p.account);if err!=nil{dbError(w,err);return};respond(w,200,v)}
func (a *API) me(w http.ResponseWriter,r *http.Request,p principal){v,err:=a.profiles(r.Context(),p.account);if err!=nil{dbError(w,err);return};respond(w,200,map[string]any{"activeIdentityId":p.active,"identities":v})}
func (a *API) create(w http.ResponseWriter,r *http.Request,p principal){
 var in profileInput;if !decode(w,r,&in){return};in.DisplayName=strings.TrimSpace(in.DisplayName)
 if (in.Kind!="software"&&in.Kind!="organization")||!validProfile(in.Handle,in.DisplayName,in.Bio){fail(w,400,"invalid identity");return}
 ctx:=r.Context();tx,err:=a.db.Begin(ctx);if err!=nil{dbError(w,err);return};defer tx.Rollback(ctx)
 v:=Profile{Kind:in.Kind,Handle:in.Handle,DisplayName:in.DisplayName,Bio:in.Bio,Role:"owner"}
 if err=tx.QueryRow(ctx,"INSERT INTO identities(kind,handle,display_name,bio) VALUES($1,$2,$3,$4) RETURNING id::text",v.Kind,v.Handle,v.DisplayName,v.Bio).Scan(&v.ID);err!=nil{dbError(w,err);return}
 if _,err=tx.Exec(ctx,"INSERT INTO identity_members VALUES($1,$2,'owner')",v.ID,p.account);err!=nil{dbError(w,err);return}
 if err=tx.Commit(ctx);err!=nil{dbError(w,err);return};respond(w,201,v)
}
func (a *API) update(w http.ResponseWriter,r *http.Request,p principal){
 id:=r.PathValue("id");if !uuidRE.MatchString(id){fail(w,400,"invalid identity id");return}
 var in struct { DisplayName string `json:"displayName"`; Bio string `json:"bio"` }
 if !decode(w,r,&in){return};in.DisplayName=strings.TrimSpace(in.DisplayName)
 if !validProfile("valid",in.DisplayName,in.Bio){fail(w,400,"invalid profile");return}
 var v Profile
 err:=a.db.QueryRow(r.Context(),"UPDATE identities i SET display_name=$1,bio=$2 FROM identity_members m WHERE i.id=$3 AND m.identity_id=i.id AND m.account_id=$4 AND m.role IN ('owner','admin','editor') RETURNING i.id::text,i.kind,i.handle,i.display_name,i.bio,m.role",in.DisplayName,in.Bio,id,p.account).Scan(&v.ID,&v.Kind,&v.Handle,&v.DisplayName,&v.Bio,&v.Role)
 if errors.Is(err,pgx.ErrNoRows){fail(w,403,"not authorized");return};if err!=nil{dbError(w,err);return};respond(w,200,v)
}
func (a *API) activate(w http.ResponseWriter,r *http.Request,p principal){
 id:=r.PathValue("id");if !uuidRE.MatchString(id){fail(w,400,"invalid identity id");return}
 result,err:=a.db.Exec(r.Context(),"UPDATE sessions s SET active_identity_id=$1 WHERE token_hash=$2 AND expires_at>now() AND EXISTS(SELECT 1 FROM identity_members m WHERE m.identity_id=$1 AND m.account_id=s.account_id)",id,p.hash)
 if err!=nil{dbError(w,err);return};if result.RowsAffected()!=1{fail(w,403,"not authorized");return};respond(w,200,map[string]string{"activeIdentityId":id})
}
