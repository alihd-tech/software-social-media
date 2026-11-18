package social

import (
 "errors"
 "net/http"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
)

func(a *API) RegisterReputation(m *http.ServeMux){
 m.HandleFunc("GET /v1/software/{handle}/reputation",a.reputation)
 m.HandleFunc("GET /v1/software/{handle}/reviews",a.publicReviews)
 m.HandleFunc("GET /v1/reputation/software/{id}/mine",a.read(a.myReview))
 m.HandleFunc("PUT /v1/reputation/software/{id}/review",a.write(false,a.saveReview))
 m.HandleFunc("DELETE /v1/reputation/software/{id}/review",a.write(false,a.deleteReview))
 m.HandleFunc("PUT /v1/reputation/software/{id}/endorsement",a.write(false,a.endorse))
 m.HandleFunc("PUT /v1/reputation/reviews/{id}/helpful",a.write(false,a.helpful))
 m.HandleFunc("POST /v1/reputation/reviews/{id}/report",a.write(false,a.reportReview))
 m.HandleFunc("GET /v1/software/{handle}/relationships",a.relationships)
 m.HandleFunc("PUT /v1/managed/software/{id}/relationships/{target}",a.write(false,a.setRelationship))
 m.HandleFunc("GET /v1/discovery/recommendations",a.read(a.recommendations))
}
type Reputation struct{
 Average float64 `json:"average"`
 ReviewCount int `json:"reviewCount"`
 Endorsements int `json:"endorsements"`
 Distribution [5]int `json:"distribution"`
}
func(a *API) reputation(w http.ResponseWriter,r *http.Request){
 var v Reputation
 err:=a.db.QueryRow(r.Context(),`SELECT coalesce(avg(e.rating),0)::float8,count(e.id),
 (SELECT count(*) FROM eligible_software_endorsements ee WHERE ee.software_id=p.identity_id),
 count(e.id) FILTER(WHERE e.rating=1),count(e.id) FILTER(WHERE e.rating=2),count(e.id) FILTER(WHERE e.rating=3),count(e.id) FILTER(WHERE e.rating=4),count(e.id) FILTER(WHERE e.rating=5)
 FROM software_profiles p JOIN identities i ON i.id=p.identity_id LEFT JOIN eligible_software_reviews e ON e.software_id=p.identity_id
 WHERE p.published AND i.handle=$1 GROUP BY p.identity_id`,r.PathValue("handle")).Scan(&v.Average,&v.ReviewCount,&v.Endorsements,&v.Distribution[0],&v.Distribution[1],&v.Distribution[2],&v.Distribution[3],&v.Distribution[4])
 if err!=nil{dbfail(w,err);return};send(w,200,v)
}
type Review struct{
 ID string `json:"id"`
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Rating int `json:"rating"`
 Body string `json:"body"`
 CreatedAt time.Time `json:"createdAt"`
 UpdatedAt time.Time `json:"updatedAt"`
 Helpful int `json:"helpful"`
}
func(a *API) publicReviews(w http.ResponseWriter,r *http.Request){
 before,bid,ok:=pageCursor(w,r);if !ok{return}
 rows,err:=a.db.Query(r.Context(),`SELECT e.id::text,u.handle,u.display_name,e.rating,e.body,e.created_at,e.updated_at,
 (SELECT count(*) FROM eligible_review_helpful h WHERE h.review_id=e.id)
 FROM eligible_software_reviews e JOIN identities i ON i.id=e.software_id JOIN identities u ON u.account_id=e.account_id AND u.kind='user'
 WHERE i.handle=$1 AND ($2::timestamptz IS NULL OR (e.created_at,e.id)<($2,$3::uuid)) ORDER BY e.created_at DESC,e.id DESC LIMIT 21`,r.PathValue("handle"),before,bid)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]Review{}
 for rows.Next(){var v Review;if err=rows.Scan(&v.ID,&v.Handle,&v.DisplayName,&v.Rating,&v.Body,&v.CreatedAt,&v.UpdatedAt,&v.Helpful);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if err=rows.Err();err!=nil{dbfail(w,err);return};next:="";if len(out)>20{out=out[:20];next=makeCursor(Post{ID:out[19].ID,CreatedAt:out[19].CreatedAt})};send(w,200,map[string]any{"items":out,"nextCursor":next})
}
func reviewEligible(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor,id string)bool{
 var visible,member bool
 err:=tx.QueryRow(r.Context(),"SELECT published,EXISTS(SELECT 1 FROM identity_members m WHERE m.identity_id=$1 AND m.account_id=$2) FROM software_profiles WHERE identity_id=$1 FOR SHARE",id,p.account).Scan(&visible,&member)
 if errors.Is(err,pgx.ErrNoRows)||err==nil&&!visible{fail(w,404,"software not found");return false};if err!=nil{dbfail(w,err);return false}
 if member{fail(w,403,"product members cannot rate or endorse their own software");return false};return true
}
func(a *API) myReview(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 id,ok:=pathID(w,r,"id");if !ok{return}
 var member,visible,endorsement bool
 err:=tx.QueryRow(r.Context(),"SELECT published,EXISTS(SELECT 1 FROM identity_members WHERE identity_id=$1 AND account_id=$2),EXISTS(SELECT 1 FROM software_endorsements WHERE software_id=$1 AND account_id=$2) FROM software_profiles WHERE identity_id=$1",id,p.account).Scan(&visible,&member,&endorsement)
 if err!=nil{dbfail(w,err);return};if !visible{fail(w,404,"software not found");return}
 var rating int;var body string
 err=tx.QueryRow(r.Context(),"SELECT rating,body FROM software_reviews WHERE software_id=$1 AND account_id=$2",id,p.account).Scan(&rating,&body)
 if err!=nil&&!errors.Is(err,pgx.ErrNoRows){dbfail(w,err);return}
 send(w,200,map[string]any{"eligible":!member,"rating":rating,"body":body,"endorsed":endorsement})
}
func validReview(rating int,body string)bool{return rating>=1&&rating<=5&&strings.TrimSpace(body)!=""&&validText(body,2000)}
func(a *API) saveReview(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok||!reviewEligible(w,r,tx,p,id){return false}
 var v struct{Rating int;Body string};if !input(w,r,&v){return false};v.Body=strings.TrimSpace(v.Body);if !validReview(v.Rating,v.Body){fail(w,400,"rating 1–5 and review text required");return false}
 // Serialize edits per account/product, keep one review, and discard votes when its content changes.
 var rid string;var oldRating int;var oldBody string;var moderated bool
 _,err:=tx.Exec(r.Context(),"SELECT pg_advisory_xact_lock(hashtextextended($1::text||':'||$2::text, 72318))",p.account,id);if err!=nil{dbfail(w,err);return false}
 err=tx.QueryRow(r.Context(),"SELECT id::text,rating,body,moderated_at IS NOT NULL FROM software_reviews WHERE software_id=$1 AND account_id=$2 FOR UPDATE",id,p.account).Scan(&rid,&oldRating,&oldBody,&moderated)
 if err==nil&&moderated{fail(w,403,"review removed by moderation");return false}
 if errors.Is(err,pgx.ErrNoRows){_,err=tx.Exec(r.Context(),"INSERT INTO software_reviews(software_id,account_id,rating,body) VALUES($1,$2,$3,$4)",id,p.account,v.Rating,v.Body)}else if err==nil&&(oldRating!=v.Rating||oldBody!=v.Body){
  _,err=tx.Exec(r.Context(),"UPDATE software_reviews SET rating=$2,body=$3,updated_at=now() WHERE id=$1",rid,v.Rating,v.Body)
  if err==nil{_,err=tx.Exec(r.Context(),"DELETE FROM software_review_helpful WHERE review_id=$1",rid)}
 }
 if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) deleteReview(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false}
 _,err:=tx.Exec(r.Context(),"DELETE FROM software_reviews WHERE software_id=$1 AND account_id=$2 AND moderated_at IS NULL",id,p.account)
 if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) endorse(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Endorsed *bool};if !input(w,r,&v){return false};if v.Endorsed==nil{fail(w,400,"endorsed required");return false}
 var err error;if *v.Endorsed{if !reviewEligible(w,r,tx,p,id){return false};_,err=tx.Exec(r.Context(),"INSERT INTO software_endorsements(software_id,account_id) VALUES($1,$2) ON CONFLICT DO NOTHING",id,p.account)}else{_,err=tx.Exec(r.Context(),"DELETE FROM software_endorsements WHERE software_id=$1 AND account_id=$2",id,p.account)}
 if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) helpful(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Helpful *bool};if !input(w,r,&v){return false};if v.Helpful==nil{fail(w,400,"helpful required");return false}
 var err error
 if *v.Helpful{
  var product,author string
  err=tx.QueryRow(r.Context(),"SELECT software_id::text,account_id::text FROM eligible_software_reviews WHERE id=$1",id).Scan(&product,&author);if err!=nil{dbfail(w,err);return false}
  if author==p.account{fail(w,403,"cannot vote on your own review");return false};if !reviewEligible(w,r,tx,p,product){return false}
  // Lock the actual review row; recheck eligibility after concurrent edits/deletion.
  var locked string;err=tx.QueryRow(r.Context(),"SELECT id::text FROM software_reviews WHERE id=$1 FOR SHARE",id).Scan(&locked);if err!=nil{dbfail(w,err);return false}
  _,err=tx.Exec(r.Context(),"INSERT INTO software_review_helpful(review_id,account_id) VALUES($1,$2) ON CONFLICT DO NOTHING",id,p.account)
 }else{_,err=tx.Exec(r.Context(),"DELETE FROM software_review_helpful WHERE review_id=$1 AND account_id=$2",id,p.account)}
 if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) reportReview(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Reason string};if !input(w,r,&v){return false}
 switch v.Reason{case "spam","abuse","conflict","other":default:fail(w,400,"invalid reason");return false}
 tag,err:=tx.Exec(r.Context(),"INSERT INTO software_review_reports(review_id,account_id,reason) SELECT id,$2,$3 FROM eligible_software_reviews WHERE id=$1 ON CONFLICT DO NOTHING",id,p.account,v.Reason)
 if err!=nil{dbfail(w,err);return false};if tag.RowsAffected()==0{var yes bool;err=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM eligible_software_reviews WHERE id=$1)",id).Scan(&yes);if err!=nil{dbfail(w,err);return false};if !yes{fail(w,404,"review not found");return false}};return true
}
