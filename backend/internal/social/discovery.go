package social

import (
 "net/http"
 "strings"
 "time"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgconn"
 "errors"
)
type DiscoveryItem struct {
 ID string `json:"id"`
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Tagline string `json:"tagline"`
 Category string `json:"category"`
 License string `json:"license"`
 Technologies []string `json:"technologies"`
 Platforms []string `json:"platforms"`
 Followers int `json:"followers"`
 TrendingScore int `json:"trendingScore"`
}
const discoveryColumns=`i.id::text,i.handle,i.display_name,p.tagline,p.category,p.license,p.technologies,p.platforms,
(SELECT count(*) FROM social_follows f JOIN social_identities fi ON fi.id=f.follower_id WHERE f.target_id=i.id),
(SELECT count(*) FROM social_follows f JOIN social_identities fi ON fi.id=f.follower_id WHERE f.target_id=i.id AND f.created_at>now()-interval '7 days')*3+
(SELECT count(*) FROM social_reactions r JOIN social_live_posts sp ON sp.id=r.post_id JOIN social_identities ri ON ri.id=r.identity_id WHERE sp.author_id=i.id AND sp.visibility='public' AND sp.reply_to IS NULL AND sp.repost_of IS NULL AND r.created_at>now()-interval '7 days')`
func scanDiscovery(rows pgx.Rows)([]DiscoveryItem,error){
 defer rows.Close();out:=[]DiscoveryItem{}
 for rows.Next(){var d DiscoveryItem;if err:=rows.Scan(&d.ID,&d.Handle,&d.DisplayName,&d.Tagline,&d.Category,&d.License,&d.Technologies,&d.Platforms,&d.Followers,&d.TrendingScore);err!=nil{return nil,err};out=append(out,d)}
 return out,rows.Err()
}
func(a *API) RegisterDiscovery(m *http.ServeMux){
 m.HandleFunc("GET /v1/discovery/software",a.discover)
 m.HandleFunc("GET /v1/discovery/categories",a.categories)
 m.HandleFunc("GET /v1/collections",a.read(a.collections))
 m.HandleFunc("POST /v1/collections",a.write(false,a.createCollection))
 m.HandleFunc("DELETE /v1/collections/{id}",a.write(false,a.deleteCollection))
 m.HandleFunc("GET /v1/collections/{id}/items",a.read(a.collectionItems))
 m.HandleFunc("PUT /v1/collections/{id}/items/{product}",a.write(false,a.saveCollectionItem))
}
func(a *API) discover(w http.ResponseWriter,r *http.Request){
 q:=strings.TrimSpace(r.URL.Query().Get("q"));category:=strings.TrimSpace(r.URL.Query().Get("category"));tech:=strings.TrimSpace(r.URL.Query().Get("technology"));platform:=strings.TrimSpace(r.URL.Query().Get("platform"));mode:=r.URL.Query().Get("sort")
 if !validText(q,100)||!validText(category,60)||!validText(tech,60)||!validText(platform,60){fail(w,400,"invalid search");return}
 order:="i.created_at DESC,i.id";switch mode{case "", "recent":case "trending":order="10 DESC,i.created_at DESC,i.id";case "popular":order="9 DESC,i.created_at DESC,i.id";default:fail(w,400,"invalid sort");return}
 rows,err:=a.db.Query(r.Context(),`SELECT `+discoveryColumns+` FROM software_profiles p JOIN identities i ON i.id=p.identity_id
 WHERE p.published AND i.kind='software' AND ($1='' OR
 to_tsvector('simple',i.handle||' '||i.display_name||' '||i.bio) @@ websearch_to_tsquery('simple',$1) OR
 to_tsvector('simple',p.tagline||' '||p.description||' '||p.category||' '||p.license) @@ websearch_to_tsquery('simple',$1)
 OR strpos(lower(i.handle||' '||i.display_name),lower($1))>0)
 AND ($2='' OR lower(p.category)=lower($2))
 AND ($3='' OR EXISTS(SELECT 1 FROM unnest(p.technologies) AS t(value) WHERE lower(t.value)=lower($3)))
 AND ($4='' OR EXISTS(SELECT 1 FROM unnest(p.platforms) AS t(value) WHERE lower(t.value)=lower($4)))
 ORDER BY `+order+" LIMIT 50",q,category,tech,platform)
 if err!=nil{dbfail(w,err);return};items,err:=scanDiscovery(rows);if err!=nil{dbfail(w,err);return};send(w,200,items)
}
func(a *API) categories(w http.ResponseWriter,r *http.Request){
 rows,err:=a.db.Query(r.Context(),"SELECT min(category),count(*) FROM software_profiles WHERE published GROUP BY lower(category) ORDER BY count(*) DESC,lower(category) LIMIT 100")
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]map[string]any{}
 for rows.Next(){var name string;var count int;if err=rows.Scan(&name,&count);err!=nil{dbfail(w,err);return};out=append(out,map[string]any{"name":name,"count":count})}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};send(w,200,out)
}
func(a *API) collections(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 rows,err:=tx.Query(r.Context(),"SELECT c.id::text,c.name,c.created_at,(SELECT count(*) FROM software_collection_items ci JOIN software_profiles sp ON sp.identity_id=ci.software_id AND sp.published WHERE ci.collection_id=c.id) FROM software_collections c WHERE c.account_id=$1 ORDER BY c.created_at DESC,c.id LIMIT 100",p.account)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]map[string]any{}
 for rows.Next(){var id,name string;var created time.Time;var count int;if err=rows.Scan(&id,&name,&created,&count);err!=nil{dbfail(w,err);return};out=append(out,map[string]any{"id":id,"name":name,"createdAt":created,"count":count})}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};send(w,200,out)
}
func(a *API) createCollection(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 var v struct{Name string};if !input(w,r,&v){return false};v.Name=strings.TrimSpace(v.Name)
 if v.Name==""||!validText(v.Name,80){fail(w,400,"invalid collection name");return false}
 // Serialize collection creation for this account to make the cap reliable.
 if _,err:=tx.Exec(r.Context(),"SELECT id FROM accounts WHERE id=$1 FOR UPDATE",p.account);err!=nil{dbfail(w,err);return false}
 var count int;if err:=tx.QueryRow(r.Context(),"SELECT count(*) FROM software_collections WHERE account_id=$1",p.account).Scan(&count);err!=nil{dbfail(w,err);return false};if count>=100{fail(w,409,"collection limit reached");return false}
 _,err:=tx.Exec(r.Context(),"INSERT INTO software_collections(account_id,name) VALUES($1,$2)",p.account,v.Name)
 if err!=nil{var pe *pgconn.PgError;if errors.As(err,&pe)&&pe.Code=="23505"{fail(w,409,"collection already exists")}else{dbfail(w,err)};return false};return true
}
func(a *API) deleteCollection(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};tag,err:=tx.Exec(r.Context(),"DELETE FROM software_collections WHERE id=$1 AND account_id=$2",id,p.account);if err!=nil{dbfail(w,err);return false};if tag.RowsAffected()==0{fail(w,404,"collection not found");return false};return true
}
func(a *API) collectionItems(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 id,ok:=pathID(w,r,"id");if !ok{return};var exists bool
 if err:=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM software_collections WHERE id=$1 AND account_id=$2)",id,p.account).Scan(&exists);err!=nil{dbfail(w,err);return};if !exists{fail(w,404,"collection not found");return}
 rows,err:=tx.Query(r.Context(),"SELECT "+discoveryColumns+" FROM software_collections c JOIN software_collection_items ci ON ci.collection_id=c.id JOIN software_profiles p ON p.identity_id=ci.software_id JOIN identities i ON i.id=p.identity_id WHERE c.id=$1 AND c.account_id=$2 AND p.published ORDER BY i.handle,i.id LIMIT 200",id,p.account)
 if err!=nil{dbfail(w,err);return};items,err:=scanDiscovery(rows);if err!=nil{dbfail(w,err);return};send(w,200,items)
}
func(a *API) saveCollectionItem(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=pathID(w,r,"id");if !ok{return false};product,ok:=pathID(w,r,"product");if !ok{return false}
 var v struct{Saved *bool};if !input(w,r,&v){return false};if v.Saved==nil{fail(w,400,"saved is required");return false}
 var locked string;if err:=tx.QueryRow(r.Context(),"SELECT id::text FROM software_collections WHERE id=$1 AND account_id=$2 FOR UPDATE",id,p.account).Scan(&locked);err!=nil{dbfail(w,err);return false}
 if !*v.Saved{_,err:=tx.Exec(r.Context(),"DELETE FROM software_collection_items WHERE collection_id=$1 AND software_id=$2",id,product);if err!=nil{dbfail(w,err);return false};return true}
 var count int;var present bool;if err:=tx.QueryRow(r.Context(),"SELECT count(*),coalesce(bool_or(software_id=$2),false) FROM software_collection_items WHERE collection_id=$1",id,product).Scan(&count,&present);err!=nil{dbfail(w,err);return false};if count>=200&&!present{fail(w,409,"collection item limit reached");return false}
 tag,err:=tx.Exec(r.Context(),"INSERT INTO software_collection_items SELECT $1,identity_id FROM software_profiles WHERE identity_id=$2 AND published ON CONFLICT DO NOTHING",id,product);if err!=nil{dbfail(w,err);return false}
 if tag.RowsAffected()==0{var visible bool;if err=tx.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM software_profiles WHERE identity_id=$1 AND published)",product).Scan(&visible);err!=nil{dbfail(w,err);return false};if !visible{fail(w,404,"software not found");return false}}
 return true
}
