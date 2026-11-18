package social

import (
 "errors"
 "net/http"
 "strings"
 "time"
 "github.com/jackc/pgx/v5"
)

func(a *API) RegisterModeration(m *http.ServeMux){
 m.HandleFunc("GET /v1/moderation/access",a.read(a.moderatorAccess))
 m.HandleFunc("GET /v1/moderation/reports",a.read(a.pendingReports))
 m.HandleFunc("POST /v1/moderation/{kind}/{id}/resolve",a.write(false,a.resolveReport))
}
func moderator(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 var account string
 err:=tx.QueryRow(r.Context(),"SELECT account_id::text FROM platform_moderators WHERE account_id=$1 FOR SHARE",p.account).Scan(&account)
 if errors.Is(err,pgx.ErrNoRows){fail(w,403,"moderator role required");return false};if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) moderatorAccess(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 var allowed bool;err:=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM platform_moderators WHERE account_id=$1)",p.account).Scan(&allowed)
 if err!=nil{dbfail(w,err);return};send(w,200,map[string]bool{"allowed":allowed})
}
type ReportCase struct {
 ID string `json:"id"`; Kind string `json:"kind"`; Body string `json:"body"`; Reports int `json:"reports"`; FirstReportedAt time.Time `json:"firstReportedAt"`
}
func(a *API) pendingReports(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 if !moderator(w,r,tx,p){return}
 rows,err:=tx.Query(r.Context(),`SELECT id,kind,body,reports,first_report FROM (
 SELECT p.id::text id,'post' kind,p.body,count(*) reports,min(r.created_at) first_report
 FROM social_reports r JOIN social_posts p ON p.id=r.post_id WHERE r.resolved_at IS NULL AND p.deleted_at IS NULL GROUP BY p.id
 UNION ALL SELECT v.id::text,'review',v.body,count(*),min(r.created_at)
 FROM software_review_reports r JOIN software_reviews v ON v.id=r.review_id WHERE r.resolved_at IS NULL AND v.moderated_at IS NULL GROUP BY v.id
 ) cases ORDER BY first_report,id LIMIT 100`)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]ReportCase{}
 for rows.Next(){var v ReportCase;if err=rows.Scan(&v.ID,&v.Kind,&v.Body,&v.Reports,&v.FirstReportedAt);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if err=rows.Err();err!=nil{dbfail(w,err);return};send(w,200,out)
}
func(a *API) resolveReport(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 if !moderator(w,r,tx,p){return false};id,ok:=pathID(w,r,"id");if !ok{return false}
 kind:=r.PathValue("kind");if kind!="post"&&kind!="review"{fail(w,400,"invalid report target");return false}
 var v struct{Action,Reason string};if !input(w,r,&v){return false};v.Reason=strings.TrimSpace(v.Reason)
 if (v.Action!="hide"&&v.Action!="dismiss")||v.Reason==""||!validText(v.Reason,500){fail(w,400,"action and reason required");return false}
 var locked string;var err error
 if kind=="post"{err=tx.QueryRow(r.Context(),"SELECT id::text FROM social_posts WHERE id=$1 FOR UPDATE",id).Scan(&locked)}else{err=tx.QueryRow(r.Context(),"SELECT id::text FROM software_reviews WHERE id=$1 FOR UPDATE",id).Scan(&locked)}
 if err!=nil{dbfail(w,err);return false}
 var pending int
 if kind=="post"{err=tx.QueryRow(r.Context(),"SELECT count(*) FROM social_reports WHERE post_id=$1 AND resolved_at IS NULL",id).Scan(&pending)}else{err=tx.QueryRow(r.Context(),"SELECT count(*) FROM software_review_reports WHERE review_id=$1 AND resolved_at IS NULL",id).Scan(&pending)}
 if err!=nil{dbfail(w,err);return false};if pending==0{fail(w,409,"no pending reports");return false}
 if v.Action=="hide"{if kind=="post"{_,err=tx.Exec(r.Context(),"UPDATE social_posts SET deleted_at=coalesce(deleted_at,now()) WHERE id=$1",id)}else{_,err=tx.Exec(r.Context(),"UPDATE software_reviews SET moderated_at=coalesce(moderated_at,now()) WHERE id=$1",id)};if err!=nil{dbfail(w,err);return false}}
 if kind=="post"{_,err=tx.Exec(r.Context(),"UPDATE social_reports SET resolved_at=now() WHERE post_id=$1 AND resolved_at IS NULL",id)}else{_,err=tx.Exec(r.Context(),"UPDATE software_review_reports SET resolved_at=now() WHERE review_id=$1 AND resolved_at IS NULL",id)}
 if err!=nil{dbfail(w,err);return false}
 _,err=tx.Exec(r.Context(),"INSERT INTO moderation_audit(moderator_id,target_type,target_id,action,reason) VALUES($1,$2,$3,$4,$5)",p.account,kind,id,v.Action,v.Reason);if err!=nil{dbfail(w,err);return false};return true
}
