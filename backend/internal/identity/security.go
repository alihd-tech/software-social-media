package identity

import (
 "errors"
 "net/http"
 "time"

 "github.com/jackc/pgx/v5"
 "golang.org/x/crypto/bcrypt"
)
type SessionInfo struct{
 ID string `json:"id"`; CreatedAt time.Time `json:"createdAt"`; ExpiresAt time.Time `json:"expiresAt"`; Current bool `json:"current"`
}
func(a *API) sessions(w http.ResponseWriter,r *http.Request,p principal){
 rows,err:=a.db.Query(r.Context(),"SELECT encode(sha256(token_hash),'hex'),created_at,expires_at,token_hash=$2 FROM sessions WHERE account_id=$1 AND expires_at>now() ORDER BY created_at DESC LIMIT 100",p.account,p.hash);if err!=nil{dbError(w,err);return};defer rows.Close();out:=[]SessionInfo{}
 for rows.Next(){var s SessionInfo;if err=rows.Scan(&s.ID,&s.CreatedAt,&s.ExpiresAt,&s.Current);err!=nil{dbError(w,err);return};out=append(out,s)}
 if err=rows.Err();err!=nil{dbError(w,err);return};respond(w,200,out)
}
func(a *API) revokeOthers(w http.ResponseWriter,r *http.Request,p principal){
 _,err:=a.db.Exec(r.Context(),"DELETE FROM sessions WHERE account_id=$1 AND token_hash<>$2",p.account,p.hash);if err!=nil{dbError(w,err);return};w.WriteHeader(204)
}
func(a *API) changePassword(w http.ResponseWriter,r *http.Request,p principal){
 var v struct{CurrentPassword,NewPassword string};if !decode(w,r,&v){return}
 if !validPassword(v.CurrentPassword)||!validPassword(v.NewPassword)||v.CurrentPassword==v.NewPassword{fail(w,400,"invalid password change");return}
 ctx:=r.Context();var old string
 err:=a.db.QueryRow(ctx,"SELECT password_hash FROM accounts WHERE id=$1",p.account).Scan(&old);if err!=nil{dbError(w,err);return}
 if bcrypt.CompareHashAndPassword([]byte(old),[]byte(v.CurrentPassword))!=nil{fail(w,401,"invalid credentials");return}
 hash,err:=bcrypt.GenerateFromPassword([]byte(v.NewPassword),12);if err!=nil{dbError(w,err);return}
 tx,err:=a.db.Begin(ctx);if err!=nil{dbError(w,err);return};defer tx.Rollback(ctx)
 tag,err:=tx.Exec(ctx,"UPDATE accounts SET password_hash=$1 WHERE id=$2 AND password_hash=$3",string(hash),p.account,old);if err!=nil{dbError(w,err);return};if tag.RowsAffected()!=1{fail(w,409,"password changed concurrently");return}
 if _,err=tx.Exec(ctx,"DELETE FROM sessions WHERE account_id=$1",p.account);err!=nil{dbError(w,err);return}
 if err=tx.Commit(ctx);err!=nil{dbError(w,err);return};w.WriteHeader(204)
}
// Login rechecks the verified hash under the account lock so stale credentials
// cannot mint a new session after a concurrent password change.
func(a *API) issueLogin(w http.ResponseWriter,r *http.Request,account,hash,id string){
 token,h,err:=newToken();if err!=nil{dbError(w,err);return}
 ctx:=r.Context();tx,err:=a.db.Begin(ctx);if err!=nil{dbError(w,err);return};defer tx.Rollback(ctx)
 var current string
 err=tx.QueryRow(ctx,"SELECT password_hash FROM accounts WHERE id=$1 FOR UPDATE",account).Scan(&current)
 if errors.Is(err,pgx.ErrNoRows)||err==nil&&current!=hash{fail(w,401,"invalid credentials");return};if err!=nil{dbError(w,err);return}
 if _,err=tx.Exec(ctx,"DELETE FROM sessions WHERE account_id=$1 AND (expires_at<=now() OR token_hash IN(SELECT token_hash FROM sessions WHERE account_id=$1 ORDER BY created_at DESC,token_hash OFFSET 19))",account);err!=nil{dbError(w,err);return}
 if _,err=tx.Exec(ctx,"INSERT INTO sessions(token_hash,account_id,active_identity_id,expires_at) VALUES($1,$2,$3,now()+interval '7 days')",h,account,id);err!=nil{dbError(w,err);return}
 if err=tx.Commit(ctx);err!=nil{dbError(w,err);return};respond(w,200,map[string]string{"token":token,"activeIdentityId":id})
}
