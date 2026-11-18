package social

import (
 "context"
 "crypto/sha256"
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"
 "unicode/utf8"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/jackc/pgx/v5/pgconn"
)
type API struct{db *pgxpool.Pool}
func New(db *pgxpool.Pool)*API{return &API{db}}
type actor struct{account,id,role string}
var uuid=regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
var handle=regexp.MustCompile("@[a-z0-9][a-z0-9_]{2,29}")
func send(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ =json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,status int,msg string){send(w,status,map[string]string{"error":msg})}
func dbfail(w http.ResponseWriter,err error){if errors.Is(err,pgx.ErrNoRows){fail(w,404,"not found");return};fail(w,500,"internal error")}
func input(w http.ResponseWriter,r *http.Request,v any)bool{
 r.Body=http.MaxBytesReader(w,r.Body,32<<10);d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
 if d.Decode(v)!=nil||d.Decode(new(any))!=io.EOF{fail(w,400,"invalid request");return false};return true
}
func pathID(w http.ResponseWriter,r *http.Request,key string)(string,bool){id:=r.PathValue(key);if !uuid.MatchString(id){fail(w,400,"invalid id");return "",false};return id,true}
func validText(s string,max int)bool{return utf8.RuneCountInString(s)<=max&&!strings.ContainsRune(s,0)}
func (a *API) Register(m *http.ServeMux){
 m.HandleFunc("GET /v1/social/feed",a.read(a.feed))
 m.HandleFunc("GET /v1/social/identities",a.read(a.identities))
 m.HandleFunc("PUT /v1/social/follows/{id}",a.write(true,a.follow))
 m.HandleFunc("POST /v1/social/posts",a.write(true,a.create))
 m.HandleFunc("GET /v1/social/posts/{id}/replies",a.read(a.replies))
 m.HandleFunc("DELETE /v1/social/posts/{id}",a.write(true,a.remove))
 m.HandleFunc("PUT /v1/social/posts/{id}/reaction",a.write(true,a.react))
 m.HandleFunc("PUT /v1/social/posts/{id}/bookmark",a.write(false,a.bookmark))
 m.HandleFunc("POST /v1/social/posts/{id}/reports",a.write(false,a.report))
}
func actorQuery(ctx context.Context,tx pgx.Tx,r *http.Request)(actor,error){
 var p actor;token,ok:=strings.CutPrefix(r.Header.Get("Authorization"),"Bearer ");if !ok||len(token)!=43{return p,pgx.ErrNoRows}
 h:=sha256.Sum256([]byte(token))
 err:=tx.QueryRow(ctx,"SELECT s.account_id::text,s.active_identity_id::text,m.role FROM sessions s JOIN identity_members m ON m.account_id=s.account_id AND m.identity_id=s.active_identity_id WHERE s.token_hash=$1 AND s.expires_at>now() FOR SHARE OF s,m",h[:]).Scan(&p.account,&p.id,&p.role)
 return p,err
}
type reading func(http.ResponseWriter,*http.Request,pgx.Tx,actor)
type writing func(http.ResponseWriter,*http.Request,pgx.Tx,actor)bool
func(a *API) read(fn reading)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){
 tx,err:=a.db.Begin(r.Context());if err!=nil{dbfail(w,err);return};defer tx.Rollback(r.Context())
 p,err:=actorQuery(r.Context(),tx,r);if errors.Is(err,pgx.ErrNoRows){fail(w,401,"authentication required");return};if err!=nil{dbfail(w,err);return}
 fn(w,r,tx,p)
}}
func(a *API) write(asIdentity bool,fn writing)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){
 tx,err:=a.db.Begin(r.Context());if err!=nil{dbfail(w,err);return};defer tx.Rollback(r.Context())
 p,err:=actorQuery(r.Context(),tx,r);if errors.Is(err,pgx.ErrNoRows){fail(w,401,"authentication required");return};if err!=nil{dbfail(w,err);return}
 if asIdentity {var visible bool;err=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM social_identities WHERE id=$1)",p.id).Scan(&visible);if err!=nil{dbfail(w,err);return};if p.role=="viewer"||!visible{fail(w,403,"active identity cannot act; publish software first or switch identity");return}}
 if !fn(w,r,tx,p){return}
 if err=tx.Commit(r.Context());err!=nil{dbfail(w,err);return};w.WriteHeader(204)
}}
type Post struct{
 ID string `json:"id"`
 AuthorID string `json:"authorId"`
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Kind string `json:"kind"`
 Body string `json:"body"`
 Visibility string `json:"visibility"`
 ReplyTo string `json:"replyTo"`
 RepostOf string `json:"repostOf"`
 CreatedAt time.Time `json:"createdAt"`
 Reaction string `json:"reaction"`
 ReactionCount int `json:"reactionCount"`
 ReplyCount int `json:"replyCount"`
 Bookmarked bool `json:"bookmarked"`
 Following bool `json:"following"`
 Mentions []string `json:"mentions"`
}
const selectPost=`SELECT p.id::text,p.author_id::text,a.handle,a.display_name,a.kind,p.body,p.visibility,coalesce(p.reply_to::text,''),coalesce(p.repost_of::text,''),p.created_at,
coalesce((SELECT kind FROM social_reactions WHERE post_id=p.id AND identity_id=$1),''),
(SELECT count(*) FROM social_reactions r JOIN social_identities ri ON ri.id=r.identity_id WHERE r.post_id=p.id),
(SELECT count(*) FROM social_live_posts c WHERE c.reply_to=p.id AND social_can_read(c,$1)),
EXISTS(SELECT 1 FROM social_bookmarks WHERE account_id=$2 AND post_id=p.id),
EXISTS(SELECT 1 FROM social_follows WHERE follower_id=$1 AND target_id=p.author_id)
FROM social_live_posts p JOIN social_identities a ON a.id=p.author_id WHERE social_can_read(p,$1)`
type cursor struct{Time time.Time `json:"t"`; ID string `json:"id"`}
func parseCursor(v string)(cursor,bool){
 if v==""{return cursor{},true};if len(v)>300{return cursor{},false};raw,e:=base64.RawURLEncoding.DecodeString(v);if e!=nil{return cursor{},false}
 var c cursor;if json.Unmarshal(raw,&c)!=nil||c.Time.IsZero()||!uuid.MatchString(c.ID){return cursor{},false};return c,true
}
func makeCursor(p Post)string{b,_:=json.Marshal(cursor{p.CreatedAt,p.ID});return base64.RawURLEncoding.EncodeToString(b)}
func readPosts(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor,where string,arg string){
 c,ok:=parseCursor(r.URL.Query().Get("after"));if !ok{fail(w,400,"invalid cursor");return}
 var before any;var id any;if !c.Time.IsZero(){before=c.Time;id=c.ID}
 rows,err:=tx.Query(r.Context(),selectPost+where+" AND ($3::timestamptz IS NULL OR (p.created_at,p.id)<($3,$4::uuid)) AND ($5::text IS NOT NULL) ORDER BY p.created_at DESC,p.id DESC LIMIT 21",p.id,p.account,before,id,arg)
 if err!=nil{dbfail(w,err);return};defer rows.Close()
 items:=[]Post{};for rows.Next(){var v Post;if err=rows.Scan(&v.ID,&v.AuthorID,&v.Handle,&v.DisplayName,&v.Kind,&v.Body,&v.Visibility,&v.ReplyTo,&v.RepostOf,&v.CreatedAt,&v.Reaction,&v.ReactionCount,&v.ReplyCount,&v.Bookmarked,&v.Following);err!=nil{dbfail(w,err);return};v.Mentions=mentions(v.Body);items=append(items,v)}
 if err=rows.Err();err!=nil{dbfail(w,err);return};next:="";if len(items)>20{items=items[:20];next=makeCursor(items[19])};send(w,200,map[string]any{"items":items,"nextCursor":next})
}
func mentions(body string)[]string{out:=[]string{};seen:=map[string]bool{};for _,s:=range handle.FindAllString(body,-1){s=s[1:];if !seen[s]{out=append(out,s);seen[s]=true}};return out}
func(a *API) feed(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 where:=" AND p.reply_to IS NULL";arg:=""
 switch r.URL.Query().Get("mode"){case "", "following":where+=" AND (p.author_id=$1 OR EXISTS(SELECT 1 FROM social_follows f WHERE f.follower_id=$1 AND f.target_id=p.author_id))";case "global":case "bookmarks":where=" AND EXISTS(SELECT 1 FROM social_bookmarks b WHERE b.account_id=$2 AND b.post_id=p.id)";case "author":arg=r.URL.Query().Get("author");if !uuid.MatchString(arg){fail(w,400,"invalid author");return};where+=" AND p.author_id=$5::uuid";default:fail(w,400,"invalid feed");return}
 readPosts(w,r,tx,p,where,arg)
}
func canRead(ctx context.Context,tx pgx.Tx,id,viewer string)(bool,error){var yes bool;err:=tx.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM social_live_posts p WHERE p.id=$1 AND social_can_read(p,$2))",id,viewer).Scan(&yes);return yes,err}
func ensureRead(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor,id string)bool{yes,err:=canRead(r.Context(),tx,id,p.id);if err!=nil{dbfail(w,err);return false};if !yes{fail(w,404,"post not found");return false};return true}
func(a *API) replies(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){id,ok:=pathID(w,r,"id");if !ok||!ensureRead(w,r,tx,p,id){return};readPosts(w,r,tx,p," AND p.reply_to=$5::uuid",id)}
func(a *API) create(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 var v struct{Body string;Visibility string;ReplyTo string;RepostOf string}
 if !input(w,r,&v){return false};v.Body=strings.TrimSpace(v.Body)
 if !validText(v.Body,2000)||(v.Body==""&&v.RepostOf=="")||(v.Visibility!="public"&&v.Visibility!="followers")||(v.ReplyTo!=""&&v.RepostOf!=""){fail(w,400,"invalid post");return false}
 root:=v.ReplyTo;if root==""{root=v.RepostOf}
 if root!=""{if !uuid.MatchString(root){fail(w,400,"invalid reference");return false};if !ensureRead(w,r,tx,p,root){return false}
  var visibility string;err:=tx.QueryRow(r.Context(),"SELECT visibility FROM social_posts WHERE id=$1 AND reply_to IS NULL AND repost_of IS NULL AND deleted_at IS NULL FOR SHARE",root).Scan(&visibility)
  if errors.Is(err,pgx.ErrNoRows){fail(w,400,"only original posts can be referenced");return false};if err!=nil{dbfail(w,err);return false}
  if v.RepostOf!=""&&visibility!="public"{fail(w,403,"followers-only posts cannot be reposted");return false}
 }
 var created string
 err:=tx.QueryRow(r.Context(),"INSERT INTO social_posts(author_id,body,visibility,reply_to,repost_of) VALUES($1,$2,$3,nullif($4,'')::uuid,nullif($5,'')::uuid) RETURNING id::text",p.id,v.Body,v.Visibility,v.ReplyTo,v.RepostOf).Scan(&created);if err!=nil{dbfail(w,err);return false}
 if v.ReplyTo!=""{if _,err=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind,subject_id) SELECT author_id,$2,'reply',$3 FROM social_posts WHERE id=$1 AND author_id<>$2",v.ReplyTo,p.id,created);err!=nil{dbfail(w,err);return false}}
 if _,err=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind,subject_id) SELECT i.id,$1,'mention',$2 FROM social_identities i JOIN social_live_posts sp ON sp.id=$2 WHERE i.handle=ANY($3::text[]) AND i.id<>$1 AND social_can_read(sp,i.id)",p.id,created,mentions(v.Body));err!=nil{dbfail(w,err);return false};return true
}
func(a *API) remove(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};tag,err:=tx.Exec(r.Context(),"UPDATE social_posts SET deleted_at=now() WHERE id=$1 AND author_id=$2 AND deleted_at IS NULL",id,p.id);if err!=nil{dbfail(w,err);return false};if tag.RowsAffected()==0{fail(w,404,"post not found");return false};return true
}
func(a *API) follow(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Following *bool};if !input(w,r,&v){return false};if v.Following==nil||id==p.id{fail(w,400,"invalid follow");return false}
 if !*v.Following{_,err:=tx.Exec(r.Context(),"DELETE FROM social_follows WHERE follower_id=$1 AND target_id=$2",p.id,id);if err!=nil{dbfail(w,err);return false};return true}
 tag,err:=tx.Exec(r.Context(),"INSERT INTO social_follows(follower_id,target_id) SELECT $1,id FROM social_identities WHERE id=$2 ON CONFLICT DO NOTHING",p.id,id);if err!=nil{dbfail(w,err);return false};if tag.RowsAffected()==0{var exists bool;err=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM social_identities WHERE id=$1)",id).Scan(&exists);if err!=nil{dbfail(w,err);return false};if !exists{fail(w,404,"identity not found");return false}};if tag.RowsAffected()>0{if _,err=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind) VALUES($1,$2,'follow')",id,p.id);err!=nil{dbfail(w,err);return false}};return true
}
func(a *API) react(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Kind string};if !input(w,r,&v){return false}
 if v.Kind!=""&&v.Kind!="like"&&v.Kind!="love"&&v.Kind!="insightful"{fail(w,400,"invalid reaction");return false}
 var err error;if v.Kind==""{_,err=tx.Exec(r.Context(),"DELETE FROM social_reactions WHERE post_id=$1 AND identity_id=$2",id,p.id)}else{if !ensureRead(w,r,tx,p,id){return false};var tag pgconn.CommandTag;tag,err=tx.Exec(r.Context(),"INSERT INTO social_reactions(post_id,identity_id,kind) VALUES($1,$2,$3) ON CONFLICT(post_id,identity_id) DO UPDATE SET kind=excluded.kind,created_at=now() WHERE social_reactions.kind<>excluded.kind",id,p.id,v.Kind);if err==nil&&tag.RowsAffected()>0{_,err=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind,subject_id) SELECT author_id,$2,'reaction',$1 FROM social_posts WHERE id=$1 AND author_id<>$2",id,p.id)}}
 if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) bookmark(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Saved *bool};if !input(w,r,&v){return false};if v.Saved==nil{fail(w,400,"saved is required");return false}
 var err error;if *v.Saved{if !ensureRead(w,r,tx,p,id){return false};_,err=tx.Exec(r.Context(),"INSERT INTO social_bookmarks VALUES($1,$2) ON CONFLICT DO NOTHING",p.account,id)}else{_,err=tx.Exec(r.Context(),"DELETE FROM social_bookmarks WHERE account_id=$1 AND post_id=$2",p.account,id)};if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) report(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};var v struct{Reason string};if !input(w,r,&v){return false};if v.Reason!="spam"&&v.Reason!="abuse"&&v.Reason!="other"{fail(w,400,"invalid report reason");return false};if !ensureRead(w,r,tx,p,id){return false}
 _,err:=tx.Exec(r.Context(),"INSERT INTO social_reports(account_id,post_id,reason) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",p.account,id,v.Reason);if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) identities(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 q:=strings.TrimSpace(r.URL.Query().Get("q"));if !validText(q,100){fail(w,400,"invalid query");return}
 rows,err:=tx.Query(r.Context(),"SELECT i.id::text,i.kind,i.handle,i.display_name,i.bio,EXISTS(SELECT 1 FROM social_follows f WHERE f.follower_id=$1 AND f.target_id=i.id) FROM social_identities i WHERE ($2='' OR strpos(lower(i.handle||' '||i.display_name),lower($2))>0) ORDER BY i.handle LIMIT 50",p.id,q);if err!=nil{dbfail(w,err);return};defer rows.Close()
 items:=[]map[string]any{};for rows.Next(){var id,kind,handle,name,bio string;var following bool;if err=rows.Scan(&id,&kind,&handle,&name,&bio,&following);err!=nil{dbfail(w,err);return};items=append(items,map[string]any{"id":id,"kind":kind,"handle":handle,"displayName":name,"bio":bio,"following":following})};if err=rows.Err();err!=nil{dbfail(w,err);return};send(w,200,items)
}
