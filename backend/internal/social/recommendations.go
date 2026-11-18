package social

import (
 "net/http"
 "strings"
 "github.com/jackc/pgx/v5"
)
type RelatedProduct struct{
 ID string `json:"id"`; Handle string `json:"handle"`; DisplayName string `json:"displayName"`; Tagline string `json:"tagline"`; Category string `json:"category"`; Kind string `json:"kind"`; Reason string `json:"reason"`
}
func(a *API) relationships(w http.ResponseWriter,r *http.Request){
 rows,err:=a.db.Query(r.Context(),`WITH root AS (
 SELECT p.identity_id,p.category FROM software_profiles p JOIN identities i ON i.id=p.identity_id WHERE p.published AND i.handle=$1
 ), matches AS (
 SELECT p.identity_id id,rel.kind,'Maintainer-listed relationship' reason,0 priority
 FROM root JOIN software_relationships rel ON rel.software_id=root.identity_id JOIN software_profiles p ON p.identity_id=rel.target_id AND p.published
 UNION ALL SELECT p.identity_id,'similar','Same software category',1 FROM root JOIN software_profiles p ON lower(p.category)=lower(root.category) AND p.published AND p.identity_id<>root.identity_id
 )
 SELECT i.id::text,i.handle,i.display_name,p.tagline,p.category,m.kind,m.reason FROM matches m JOIN identities i ON i.id=m.id JOIN software_profiles p ON p.identity_id=i.id
 WHERE m.priority=0 OR NOT EXISTS(SELECT 1 FROM matches e WHERE e.id=m.id AND e.priority=0)
 ORDER BY m.priority,i.handle,m.kind LIMIT 50`,r.PathValue("handle"))
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]RelatedProduct{}
 for rows.Next(){var x RelatedProduct;if err=rows.Scan(&x.ID,&x.Handle,&x.DisplayName,&x.Tagline,&x.Category,&x.Kind,&x.Reason);err!=nil{dbfail(w,err);return};out=append(out,x)}
 if err=rows.Err();err!=nil{dbfail(w,err);return};send(w,200,out)
}
func(a *API) setRelationship(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return false};target,ok:=pathID(w,r,"target");if !ok{return false}
 var v struct{Kind string;Saved *bool};if !input(w,r,&v){return false};if v.Saved==nil||strings.EqualFold(id,target){fail(w,400,"invalid relationship");return false}
 switch v.Kind{case "alternative","integration","related":default:fail(w,400,"invalid relationship kind");return false}
 var err error;if *v.Saved{
  var yes bool;err=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM software_profiles WHERE identity_id=$1 AND published)",target).Scan(&yes);if err!=nil{dbfail(w,err);return false};if !yes{fail(w,404,"target software not found");return false}
  _,err=tx.Exec(r.Context(),"INSERT INTO software_relationships(software_id,target_id,kind) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",id,target,v.Kind)
 }else{_,err=tx.Exec(r.Context(),"DELETE FROM software_relationships WHERE software_id=$1 AND target_id=$2 AND kind=$3",id,target,v.Kind)}
 if err!=nil{dbfail(w,err);return false};return true
}
type Recommendation struct{
 ID string `json:"id"`; Handle string `json:"handle"`; DisplayName string `json:"displayName"`; Tagline string `json:"tagline"`; Category string `json:"category"`; Rating float64 `json:"rating"`; ReviewCount int `json:"reviewCount"`; Score float64 `json:"score"`; Reason string `json:"reason"`
}
func(a *API) recommendations(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 // All personalization is scoped to the account and its current identity. No private seed IDs leave the API.
 rows,err:=tx.Query(r.Context(),`WITH seeds AS (
 SELECT target_id id FROM social_follows WHERE follower_id=$1
 UNION SELECT ci.software_id FROM software_collection_items ci JOIN software_collections c ON c.id=ci.collection_id WHERE c.account_id=$2
 UNION SELECT software_id FROM eligible_software_endorsements WHERE account_id=$2
 ), interests AS (
 SELECT DISTINCT lower(p.category) category FROM seeds s JOIN software_profiles p ON p.identity_id=s.id AND p.published
 ), candidates AS (
 SELECT i.id,i.handle,i.display_name,p.tagline,p.category,
 EXISTS(SELECT 1 FROM interests c WHERE c.category=lower(p.category)) category_match,
 EXISTS(SELECT 1 FROM software_relationships rel JOIN seeds s ON s.id=rel.software_id JOIN software_profiles src ON src.identity_id=s.id AND src.published WHERE rel.target_id=i.id) relationship_match,
 (SELECT count(*) FROM eligible_software_reviews r WHERE r.software_id=i.id) review_count,
 coalesce((SELECT avg(r.rating) FROM eligible_software_reviews r WHERE r.software_id=i.id),0)::float8 rating,
 (SELECT count(*) FROM eligible_software_endorsements e WHERE e.software_id=i.id) endorsements
 FROM software_profiles p JOIN identities i ON i.id=p.identity_id WHERE p.published AND NOT EXISTS(SELECT 1 FROM seeds s WHERE s.id=i.id)
 AND NOT EXISTS(SELECT 1 FROM identity_members m WHERE m.identity_id=i.id AND m.account_id=$2)
 ), ranked AS (
 SELECT *,4*(category_match::int)+3*(relationship_match::int)+((rating*review_count+15)/(review_count+5))/5.0+least(endorsements,20)*0.05 score FROM candidates
 )
 SELECT id::text,handle,display_name,tagline,category,rating,review_count,score,
 CASE WHEN category_match AND relationship_match THEN 'Matches your interests and product relationships' WHEN category_match THEN 'Matches your software interests' WHEN relationship_match THEN 'Related to software you follow or save' ELSE 'Community ratings and endorsements' END
 FROM ranked ORDER BY score DESC,id LIMIT 30`,p.id,p.account)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]Recommendation{}
 for rows.Next(){var x Recommendation;if err=rows.Scan(&x.ID,&x.Handle,&x.DisplayName,&x.Tagline,&x.Category,&x.Rating,&x.ReviewCount,&x.Score,&x.Reason);err!=nil{dbfail(w,err);return};out=append(out,x)}
 if err=rows.Err();err!=nil{dbfail(w,err);return};send(w,200,out)
}
