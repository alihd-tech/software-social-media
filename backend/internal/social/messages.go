package social

import (
 "net/http"
 "strings"
 "time"
 "github.com/jackc/pgx/v5"
)
func(a *API) RegisterMessaging(m *http.ServeMux){
 m.HandleFunc("GET /v1/messages/conversations",a.read(a.conversations))
 m.HandleFunc("POST /v1/messages/conversations",a.write(true,a.startConversation))
 m.HandleFunc("GET /v1/messages/conversations/{id}",a.read(a.messages))
 m.HandleFunc("POST /v1/messages/conversations/{id}",a.write(true,a.sendMessage))
 m.HandleFunc("PUT /v1/messages/blocks/{id}",a.write(true,a.messageBlock))
 m.HandleFunc("GET /v1/notifications",a.read(a.notifications))
 m.HandleFunc("PUT /v1/notifications/{id}/read",a.write(true,a.markNotification))
 m.HandleFunc("POST /v1/notifications/read-all",a.write(true,a.markAllNotifications))
}
type Conversation struct{
 ID string `json:"id"`; PeerID string `json:"peerId"`; Handle string `json:"handle"`; DisplayName string `json:"displayName"`; Blocked bool `json:"blocked"`; BlockedByMe bool `json:"blockedByMe"`; CreatedAt time.Time `json:"createdAt"`
}
func(a *API) conversations(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 // Direct messages are shared by maintainers of an identity, not by unrelated accounts.
 if p.role=="viewer"{fail(w,403,"viewer cannot read direct messages");return}
 rows,err:=tx.Query(r.Context(),`SELECT c.id::text,i.id::text,i.handle,i.display_name,
 EXISTS(SELECT 1 FROM identity_message_blocks b WHERE (b.blocker_id=$1 AND b.blocked_id=i.id) OR (b.blocked_id=$1 AND b.blocker_id=i.id)),
 EXISTS(SELECT 1 FROM identity_message_blocks b WHERE b.blocker_id=$1 AND b.blocked_id=i.id),c.created_at
 FROM direct_conversations c JOIN identities i ON i.id=CASE WHEN c.first_identity=$1 THEN c.second_identity ELSE c.first_identity END
 WHERE $1 IN(c.first_identity,c.second_identity) ORDER BY coalesce((SELECT max(created_at) FROM direct_messages WHERE conversation_id=c.id),c.created_at) DESC,c.id LIMIT 100`,p.id)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]Conversation{}
 for rows.Next(){var v Conversation;if err=rows.Scan(&v.ID,&v.PeerID,&v.Handle,&v.DisplayName,&v.Blocked,&v.BlockedByMe,&v.CreatedAt);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};send(w,200,out)
}
func pairLock(r *http.Request,tx pgx.Tx,a,b string)error{
 _,err:=tx.Exec(r.Context(),"SELECT pg_advisory_xact_lock(hashtextextended(least($1::text,$2::text)||':'||greatest($1::text,$2::text), 81067))",strings.ToLower(a),strings.ToLower(b));return err
}
func messagingAllowed(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor,peer string)bool{
 var yes bool;err:=tx.QueryRow(r.Context(),`SELECT EXISTS(SELECT 1 FROM social_identities WHERE id=$2) AND
 NOT EXISTS(SELECT 1 FROM identity_message_blocks WHERE (blocker_id=$1 AND blocked_id=$2) OR (blocker_id=$2 AND blocked_id=$1))`,p.id,peer).Scan(&yes)
 if err!=nil{dbfail(w,err);return false};if !yes{fail(w,403,"messaging unavailable");return false};return true
}
func(a *API) startConversation(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 var v struct{PeerID string};if !input(w,r,&v){return false};if !uuid.MatchString(v.PeerID)||strings.EqualFold(p.id,v.PeerID){fail(w,400,"invalid recipient");return false}
 if err:=pairLock(r,tx,p.id,v.PeerID);err!=nil{dbfail(w,err);return false};if !messagingAllowed(w,r,tx,p,v.PeerID){return false}
 _,err:=tx.Exec(r.Context(),"INSERT INTO direct_conversations(first_identity,second_identity) VALUES(least($1::uuid,$2::uuid),greatest($1::uuid,$2::uuid)) ON CONFLICT DO NOTHING",p.id,v.PeerID);if err!=nil{dbfail(w,err);return false};return true
}
func conversationPeer(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor,id string)(string,bool){
 if p.role=="viewer"{fail(w,403,"viewer cannot read direct messages");return "",false}
 var peer string;err:=tx.QueryRow(r.Context(),"SELECT CASE WHEN first_identity=$2 THEN second_identity ELSE first_identity END::text FROM direct_conversations WHERE id=$1 AND $2 IN(first_identity,second_identity)",id,p.id).Scan(&peer)
 if err!=nil{dbfail(w,err);return "",false};return peer,true
}
type Message struct{ID string `json:"id"`; SenderID string `json:"senderId"`; Body string `json:"body"`; CreatedAt time.Time `json:"createdAt"`}
func(a *API) messages(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 id,ok:=pathID(w,r,"id");if !ok{return};if _,ok=conversationPeer(w,r,tx,p,id);!ok{return};before,bid,ok:=pageCursor(w,r);if !ok{return}
 rows,err:=tx.Query(r.Context(),"SELECT id::text,sender_id::text,body,created_at FROM direct_messages WHERE conversation_id=$1 AND ($2::timestamptz IS NULL OR (created_at,id)<($2,$3::uuid)) ORDER BY created_at DESC,id DESC LIMIT 21",id,before,bid)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]Message{}
 for rows.Next(){var v Message;if err=rows.Scan(&v.ID,&v.SenderID,&v.Body,&v.CreatedAt);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};next:="";if len(out)>20{out=out[:20];next=makeCursor(Post{ID:out[19].ID,CreatedAt:out[19].CreatedAt})};send(w,200,map[string]any{"items":out,"nextCursor":next})
}
func(a *API) sendMessage(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};peer,ok:=conversationPeer(w,r,tx,p,id);if !ok{return false};if err:=pairLock(r,tx,p.id,peer);err!=nil{dbfail(w,err);return false};if !messagingAllowed(w,r,tx,p,peer){return false}
 var v struct{Body string};if !input(w,r,&v){return false};v.Body=strings.TrimSpace(v.Body);if v.Body==""||!validText(v.Body,4000){fail(w,400,"invalid message");return false}
 if _,err:=tx.Exec(r.Context(),"INSERT INTO direct_messages(conversation_id,sender_id,body) VALUES($1,$2,$3)",id,p.id,v.Body);err!=nil{dbfail(w,err);return false}
 if _,err:=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind,subject_id) VALUES($1,$2,'message',$3)",peer,p.id,id);err!=nil{dbfail(w,err);return false};return true
}
func(a *API) messageBlock(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};if strings.EqualFold(p.id,id){fail(w,400,"cannot block self");return false};var v struct{Blocked *bool};if !input(w,r,&v){return false};if v.Blocked==nil{fail(w,400,"blocked is required");return false}
 if err:=pairLock(r,tx,p.id,id);err!=nil{dbfail(w,err);return false}
 var err error;if *v.Blocked{var exists bool;if err=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM identities WHERE id=$1)",id).Scan(&exists);err!=nil{dbfail(w,err);return false};if !exists{fail(w,404,"identity not found");return false};_,err=tx.Exec(r.Context(),"INSERT INTO identity_message_blocks VALUES($1,$2) ON CONFLICT DO NOTHING",p.id,id)}else{_,err=tx.Exec(r.Context(),"DELETE FROM identity_message_blocks WHERE blocker_id=$1 AND blocked_id=$2",p.id,id)}
 if err!=nil{dbfail(w,err);return false};return true
}
type Notification struct{ID string `json:"id"`; Kind string `json:"kind"`; ActorHandle string `json:"actorHandle"`; SubjectID string `json:"subjectId"`; CreatedAt time.Time `json:"createdAt"`; Read bool `json:"read"`}
func(a *API) notifications(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 if p.role=="viewer"{fail(w,403,"viewer cannot access inbox");return};before,bid,ok:=pageCursor(w,r);if !ok{return}
 rows,err:=tx.Query(r.Context(),`SELECT n.id::text,n.kind,coalesce(i.handle,''),coalesce(n.subject_id::text,''),n.created_at,n.read_at IS NOT NULL
 FROM identity_notifications n LEFT JOIN social_identities i ON i.id=n.actor_id WHERE n.recipient_id=$1
 AND (n.actor_id IS NULL OR i.id IS NOT NULL)
 AND (n.kind NOT IN ('reaction','reply','mention') OR EXISTS(SELECT 1 FROM social_live_posts sp WHERE sp.id=n.subject_id AND social_can_read(sp,$1)))
 AND ($2::timestamptz IS NULL OR (n.created_at,n.id)<($2,$3::uuid)) ORDER BY n.created_at DESC,n.id DESC LIMIT 21`,p.id,before,bid)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]Notification{}
 for rows.Next(){var v Notification;if err=rows.Scan(&v.ID,&v.Kind,&v.ActorHandle,&v.SubjectID,&v.CreatedAt,&v.Read);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};next:="";if len(out)>20{out=out[:20];next=makeCursor(Post{ID:out[19].ID,CreatedAt:out[19].CreatedAt})};send(w,200,map[string]any{"items":out,"nextCursor":next})
}
func(a *API) markNotification(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};tag,err:=tx.Exec(r.Context(),"UPDATE identity_notifications SET read_at=coalesce(read_at,now()) WHERE id=$1 AND recipient_id=$2",id,p.id)
 if err!=nil{dbfail(w,err);return false};if tag.RowsAffected()==0{dbfail(w,pgx.ErrNoRows);return false};return true
}
func(a *API) markAllNotifications(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 _,err:=tx.Exec(r.Context(),"UPDATE identity_notifications SET read_at=now() WHERE recipient_id=$1 AND read_at IS NULL",p.id);if err!=nil{dbfail(w,err);return false};return true
}
