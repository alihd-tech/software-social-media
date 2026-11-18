package social

import (
 "net/http"
 "strings"
 "time"
 "github.com/jackc/pgx/v5"
)
type Community struct{
 ID string `json:"id"`
 SoftwareID string `json:"softwareId"`
 Handle string `json:"handle"`
 Title string `json:"title"`
 Description string `json:"description"`
 Joined bool `json:"joined"`
 Members int `json:"members"`
}
type Topic struct{
 ID string `json:"id"`
 AuthorID string `json:"authorId"`
 Handle string `json:"handle"`
 Kind string `json:"kind"`
 Title string `json:"title"`
 Body string `json:"body"`
 CreatedAt time.Time `json:"createdAt"`
 Closed bool `json:"closed"`
 ReplyCount int `json:"replyCount"`
}
func(a *API) RegisterCommunity(m *http.ServeMux){
 m.HandleFunc("GET /v1/communities",a.read(a.communities))
 m.HandleFunc("PUT /v1/managed/software/{id}/community",a.write(false,a.saveCommunity))
 m.HandleFunc("PUT /v1/communities/{id}/membership",a.write(true,a.joinCommunity))
 m.HandleFunc("GET /v1/communities/{id}/topics",a.read(a.topics))
 m.HandleFunc("POST /v1/communities/{id}/topics",a.write(true,a.createTopic))
 m.HandleFunc("GET /v1/communities/{id}/topics/{topic}/replies",a.read(a.topicReplies))
 m.HandleFunc("POST /v1/communities/{id}/topics/{topic}/replies",a.write(true,a.createTopicReply))
 m.HandleFunc("PUT /v1/communities/{id}/topics/{topic}/state",a.write(true,a.topicState))
}
func(a *API) communities(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 q:=strings.TrimSpace(r.URL.Query().Get("q"));if !validText(q,100){fail(w,400,"invalid search");return}
 rows,err:=tx.Query(r.Context(),`SELECT c.id::text,c.software_id::text,i.handle,c.title,c.description,
 EXISTS(SELECT 1 FROM community_members m WHERE m.community_id=c.id AND m.identity_id=$1),
 (SELECT count(*) FROM community_members m JOIN social_identities si ON si.id=m.identity_id WHERE m.community_id=c.id)
 FROM software_communities c JOIN social_identities i ON i.id=c.software_id
 WHERE ($2='' OR strpos(lower(c.title||' '||i.handle),lower($2))>0) ORDER BY c.title,c.id LIMIT 100`,p.id,q)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]Community{}
 for rows.Next(){var v Community;if err=rows.Scan(&v.ID,&v.SoftwareID,&v.Handle,&v.Title,&v.Description,&v.Joined,&v.Members);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};send(w,200,out)
}
func(a *API) saveCommunity(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return false}
 var v struct{Title,Description string};if !input(w,r,&v){return false};v.Title=strings.TrimSpace(v.Title)
 if v.Title==""||!validText(v.Title,100)||!validText(v.Description,1000){fail(w,400,"invalid community");return false}
 _,err:=tx.Exec(r.Context(),"INSERT INTO software_communities(software_id,title,description) VALUES($1,$2,$3) ON CONFLICT(software_id) DO UPDATE SET title=excluded.title,description=excluded.description",id,v.Title,v.Description);if err!=nil{dbfail(w,err);return false};return true
}
func communityVisible(w http.ResponseWriter,r *http.Request,tx pgx.Tx,id string)bool{
 var yes bool;if err:=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM software_communities c JOIN social_identities i ON i.id=c.software_id WHERE c.id=$1)",id).Scan(&yes);err!=nil{dbfail(w,err);return false};if !yes{fail(w,404,"community not found");return false};return true
}
func communityMember(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor,id string)bool{
 if !communityVisible(w,r,tx,id){return false};var member bool
 if err:=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM community_members WHERE community_id=$1 AND identity_id=$2)",id,p.id).Scan(&member);err!=nil{dbfail(w,err);return false};if !member{fail(w,403,"join community first");return false};return true
}
func(a *API) joinCommunity(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Joined *bool};if !input(w,r,&v){return false};if v.Joined==nil{fail(w,400,"joined is required");return false}
 var err error;if *v.Joined{if !communityVisible(w,r,tx,id){return false};_,err=tx.Exec(r.Context(),"INSERT INTO community_members(community_id,identity_id) VALUES($1,$2) ON CONFLICT DO NOTHING",id,p.id)}else{_,err=tx.Exec(r.Context(),"DELETE FROM community_members WHERE community_id=$1 AND identity_id=$2",id,p.id)}
 if err!=nil{dbfail(w,err);return false};return true
}
func pageCursor(w http.ResponseWriter,r *http.Request)(any,any,bool){
 c,ok:=parseCursor(r.URL.Query().Get("after"));if !ok{fail(w,400,"invalid cursor");return nil,nil,false};if c.Time.IsZero(){return nil,nil,true};return c.Time,c.ID,true
}
func(a *API) topics(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 id,ok:=pathID(w,r,"id");if !ok||!communityVisible(w,r,tx,id){return};before,bid,ok:=pageCursor(w,r);if !ok{return}
 rows,err:=tx.Query(r.Context(),`SELECT t.id::text,t.author_id::text,i.handle,t.kind,t.title,t.body,t.created_at,t.closed,
 (SELECT count(*) FROM community_replies r JOIN social_identities ri ON ri.id=r.author_id WHERE r.topic_id=t.id)
 FROM community_topics t JOIN social_identities i ON i.id=t.author_id WHERE t.community_id=$1 AND t.deleted_at IS NULL
 AND ($2::timestamptz IS NULL OR (t.created_at,t.id)<($2,$3::uuid)) ORDER BY t.created_at DESC,t.id DESC LIMIT 21`,id,before,bid)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]Topic{}
 for rows.Next(){var v Topic;if err=rows.Scan(&v.ID,&v.AuthorID,&v.Handle,&v.Kind,&v.Title,&v.Body,&v.CreatedAt,&v.Closed,&v.ReplyCount);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};next:="";if len(out)>20{out=out[:20];next=makeCursor(Post{ID:out[19].ID,CreatedAt:out[19].CreatedAt})};send(w,200,map[string]any{"items":out,"nextCursor":next})
}
func(a *API) createTopic(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok||!communityMember(w,r,tx,p,id){return false};var v struct{Kind,Title,Body string};if !input(w,r,&v){return false};v.Title=strings.TrimSpace(v.Title);v.Body=strings.TrimSpace(v.Body)
 if (v.Kind!="discussion"&&v.Kind!="question"&&v.Kind!="feature"&&v.Kind!="bug")||v.Title==""||v.Body==""||!validText(v.Title,120)||!validText(v.Body,4000){fail(w,400,"invalid topic");return false}
 var topic string;err:=tx.QueryRow(r.Context(),"INSERT INTO community_topics(community_id,author_id,kind,title,body) VALUES($1,$2,$3,$4,$5) RETURNING id::text",id,p.id,v.Kind,v.Title,v.Body).Scan(&topic);if err!=nil{dbfail(w,err);return false}
 _,err=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind,subject_id) SELECT software_id,$2,'community',$3 FROM software_communities WHERE id=$1 AND software_id<>$2",id,p.id,topic);if err!=nil{dbfail(w,err);return false};return true
}
func topicInfo(w http.ResponseWriter,r *http.Request,tx pgx.Tx,cid,tid string,lock bool)(string,bool,bool){
 query:="SELECT t.author_id::text,t.closed FROM community_topics t JOIN social_identities i ON i.id=t.author_id WHERE t.id=$1 AND t.community_id=$2 AND t.deleted_at IS NULL"
 if lock{query+=" FOR UPDATE OF t"}
 var author string;var closed bool;err:=tx.QueryRow(r.Context(),query,tid,cid).Scan(&author,&closed)
 if err!=nil{dbfail(w,err);return "",false,false};return author,closed,true
}
type CommunityReply struct{ID string `json:"id"`; AuthorID string `json:"authorId"`; Handle string `json:"handle"`; Body string `json:"body"`; CreatedAt time.Time `json:"createdAt"`}
func(a *API) topicReplies(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 cid,ok:=pathID(w,r,"id");if !ok||!communityVisible(w,r,tx,cid){return};tid,ok:=pathID(w,r,"topic");if !ok{return};if _,_,ok=topicInfo(w,r,tx,cid,tid,false);!ok{return}
 before,bid,ok:=pageCursor(w,r);if !ok{return}
 rows,err:=tx.Query(r.Context(),"SELECT r.id::text,r.author_id::text,i.handle,r.body,r.created_at FROM community_replies r JOIN social_identities i ON i.id=r.author_id WHERE r.topic_id=$1 AND ($2::timestamptz IS NULL OR (r.created_at,r.id)<($2,$3::uuid)) ORDER BY r.created_at DESC,r.id DESC LIMIT 21",tid,before,bid)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]CommunityReply{}
 for rows.Next(){var v CommunityReply;if err=rows.Scan(&v.ID,&v.AuthorID,&v.Handle,&v.Body,&v.CreatedAt);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};next:="";if len(out)>20{out=out[:20];next=makeCursor(Post{ID:out[19].ID,CreatedAt:out[19].CreatedAt})};send(w,200,map[string]any{"items":out,"nextCursor":next})
}
func(a *API) createTopicReply(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 cid,ok:=pathID(w,r,"id");if !ok||!communityMember(w,r,tx,p,cid){return false};tid,ok:=pathID(w,r,"topic");if !ok{return false};author,closed,ok:=topicInfo(w,r,tx,cid,tid,true);if !ok{return false};if closed{fail(w,409,"topic closed");return false}
 var v struct{Body string};if !input(w,r,&v){return false};v.Body=strings.TrimSpace(v.Body);if v.Body==""||!validText(v.Body,2000){fail(w,400,"invalid reply");return false}
 _,err:=tx.Exec(r.Context(),"INSERT INTO community_replies(topic_id,author_id,body) VALUES($1,$2,$3)",tid,p.id,v.Body);if err!=nil{dbfail(w,err);return false};if author!=p.id{if _,err=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind,subject_id) VALUES($1,$2,'community',$3)",author,p.id,tid);err!=nil{dbfail(w,err);return false}};return true
}
func(a *API) topicState(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 cid,ok:=pathID(w,r,"id");if !ok||!communityVisible(w,r,tx,cid){return false};tid,ok:=pathID(w,r,"topic");if !ok{return false}
 author,_,ok:=topicInfo(w,r,tx,cid,tid,true);if !ok{return false};var v struct{Closed *bool; Deleted bool};if !input(w,r,&v){return false};if v.Closed==nil&&!v.Deleted{fail(w,400,"state required");return false}
 var moderator bool;err:=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM software_communities c JOIN identity_members m ON m.identity_id=c.software_id WHERE c.id=$1 AND m.account_id=$2 AND m.role IN ('owner','admin'))",cid,p.account).Scan(&moderator);if err!=nil{dbfail(w,err);return false}
 if !moderator&&author!=p.id{fail(w,403,"not authorized");return false}
 _,err=tx.Exec(r.Context(),"UPDATE community_topics SET closed=coalesce($2,closed),deleted_at=CASE WHEN $3 THEN now() ELSE deleted_at END WHERE id=$1",tid,v.Closed,v.Deleted);if err!=nil{dbfail(w,err);return false};return true
}
