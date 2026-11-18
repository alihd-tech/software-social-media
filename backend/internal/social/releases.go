package social

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"
 "unicode/utf8"
 "github.com/jackc/pgx/v5"
)
type Release struct {
 ID string `json:"id"`
 Version string `json:"version"`
 Title string `json:"title"`
 Notes string `json:"notes"`
 Source string `json:"source"`
 URL string `json:"url"`
 Prerelease bool `json:"prerelease"`
 ReleasedAt time.Time `json:"releasedAt"`
 Announced bool `json:"announced"`
}
var repoPattern=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{0,38}/[A-Za-z0-9_.-]{1,100}$")
func validRepo(s string)bool{return repoPattern.MatchString(s)&&!strings.HasSuffix(s,"/.")&&!strings.HasSuffix(s,"/..")}
func (a *API) RegisterLifecycle(m *http.ServeMux){
 m.HandleFunc("GET /v1/software/{handle}/releases",a.publicReleases)
 m.HandleFunc("GET /v1/managed/software/{id}/releases",a.read(a.managedReleases))
 m.HandleFunc("POST /v1/managed/software/{id}/releases",a.write(false,a.manualRelease))
 m.HandleFunc("POST /v1/managed/software/{id}/releases/{release}/announce",a.write(false,a.announceRelease))
 m.HandleFunc("GET /v1/managed/software/{id}/github",a.read(a.githubConnection))
 m.HandleFunc("PUT /v1/managed/software/{id}/github",a.write(false,a.connectGithub))
 m.HandleFunc("DELETE /v1/managed/software/{id}/github",a.write(false,a.disconnectGithub))
 m.HandleFunc("POST /v1/managed/software/{id}/github/sync",a.syncGithub)
}
func manageProduct(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor,write bool)(string,bool){
 id,ok:=pathID(w,r,"id");if !ok{return "",false}
 var role string
 err:=tx.QueryRow(r.Context(),"SELECT m.role FROM identity_members m JOIN software_profiles s ON s.identity_id=m.identity_id WHERE m.identity_id=$1 AND m.account_id=$2 FOR SHARE OF m",id,p.account).Scan(&role)
 if errors.Is(err,pgx.ErrNoRows){fail(w,404,"software not found");return "",false};if err!=nil{dbfail(w,err);return "",false}
 if write&&role!="owner"&&role!="admin"{fail(w,403,"owner or admin required");return "",false};return id,true
}
const releaseColumns="r.id::text,r.version,r.title,r.notes,r.source,r.release_url,r.prerelease,r.released_at,r.announcement_id IS NOT NULL"
func listReleases(w http.ResponseWriter,rows pgx.Rows,err error){
 if err!=nil{dbfail(w,err);return};defer rows.Close()
 out:=[]Release{};for rows.Next(){var v Release;if err=rows.Scan(&v.ID,&v.Version,&v.Title,&v.Notes,&v.Source,&v.URL,&v.Prerelease,&v.ReleasedAt,&v.Announced);err!=nil{dbfail(w,err);return};out=append(out,v)}
 if rows.Err()!=nil{dbfail(w,rows.Err());return};send(w,200,out)
}
func(a *API) publicReleases(w http.ResponseWriter,r *http.Request){
 rows,err:=a.db.Query(r.Context(),"SELECT "+releaseColumns+" FROM software_releases r JOIN software_profiles p ON p.identity_id=r.software_id JOIN identities i ON i.id=p.identity_id WHERE p.published AND i.handle=$1 ORDER BY r.released_at DESC,r.id DESC LIMIT 100",r.PathValue("handle"));listReleases(w,rows,err)
}
func(a *API) managedReleases(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 id,ok:=manageProduct(w,r,tx,p,false);if !ok{return};rows,err:=tx.Query(r.Context(),"SELECT "+releaseColumns+" FROM software_releases r WHERE software_id=$1 ORDER BY released_at DESC,id DESC LIMIT 100",id);listReleases(w,rows,err)
}
func releaseText(version,title,notes string)bool{return strings.TrimSpace(version)!=""&&strings.TrimSpace(title)!=""&&validText(version,100)&&validText(title,200)&&validText(notes,10000)}
func(a *API) manualRelease(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return false};var v struct{Version,Title,Notes string;Prerelease bool}
 if !input(w,r,&v){return false};v.Version=strings.TrimSpace(v.Version);v.Title=strings.TrimSpace(v.Title);if !releaseText(v.Version,v.Title,v.Notes){fail(w,400,"invalid release");return false}
 tag,err:=tx.Exec(r.Context(),"INSERT INTO software_releases(software_id,version,title,notes,source,prerelease) VALUES($1,$2,$3,$4,'manual',$5) ON CONFLICT DO NOTHING",id,v.Version,v.Title,v.Notes,v.Prerelease)
 if err!=nil{dbfail(w,err);return false};if tag.RowsAffected()==0{fail(w,409,"version already exists");return false};return true
}
func(a *API) announceRelease(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return false};rid,ok:=pathID(w,r,"release");if !ok{return false}
 var version,title,announcement string;var published bool
 err:=tx.QueryRow(r.Context(),"SELECT r.version,r.title,coalesce(r.announcement_id::text,''),s.published FROM software_releases r JOIN software_profiles s ON s.identity_id=r.software_id WHERE r.id=$1 AND r.software_id=$2 FOR UPDATE OF r FOR SHARE OF s",rid,id).Scan(&version,&title,&announcement,&published)
 if err!=nil{dbfail(w,err);return false};if !published{fail(w,403,"publish software first");return false};if announcement!=""{return true}
 var post string;err=tx.QueryRow(r.Context(),"INSERT INTO social_posts(author_id,body,visibility) VALUES($1,$2,'public') RETURNING id::text",id,"Release "+version+" — "+title).Scan(&post);if err!=nil{dbfail(w,err);return false}
 if _,err=tx.Exec(r.Context(),"UPDATE software_releases SET announcement_id=$1 WHERE id=$2",post,rid);err!=nil{dbfail(w,err);return false}
 if _,err=tx.Exec(r.Context(),"INSERT INTO identity_notifications(recipient_id,actor_id,kind,subject_id) SELECT f.follower_id,$1,'release',$2 FROM social_follows f JOIN social_identities i ON i.id=f.follower_id WHERE f.target_id=$1",id,rid);err!=nil{dbfail(w,err);return false};return true
}
func(a *API) githubConnection(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 id,ok:=manageProduct(w,r,tx,p,false);if !ok{return}
 var repository string;var last *time.Time
 err:=tx.QueryRow(r.Context(),"SELECT repository,last_sync_at FROM software_github_connections WHERE software_id=$1",id).Scan(&repository,&last)
 if err!=nil&&!errors.Is(err,pgx.ErrNoRows){dbfail(w,err);return};send(w,200,map[string]any{"repository":repository,"lastSyncAt":last,"verified":false})
}
func(a *API) connectGithub(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return false};var v struct{Repository string};if !input(w,r,&v){return false};v.Repository=strings.ToLower(strings.TrimSpace(v.Repository));if !validRepo(v.Repository){fail(w,400,"use owner/repository");return false}
 _,err:=tx.Exec(r.Context(),"INSERT INTO software_github_connections(software_id,repository) VALUES($1,$2) ON CONFLICT(software_id) DO UPDATE SET repository=excluded.repository,last_sync_at=NULL WHERE software_github_connections.repository<>excluded.repository",id,v.Repository);if err!=nil{dbfail(w,err);return false};return true
}
func(a *API) disconnectGithub(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor)bool{
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return false};_,err:=tx.Exec(r.Context(),"DELETE FROM software_github_connections WHERE software_id=$1",id);if err!=nil{dbfail(w,err);return false};return true
}
type githubRelease struct{
 ID int64 `json:"id"`
 Tag string `json:"tag_name"`
 Name string `json:"name"`
 Body string `json:"body"`
 Draft bool `json:"draft"`
 Prerelease bool `json:"prerelease"`
 PublishedAt time.Time `json:"published_at"`
}
func truncate(s string,n int)string{if utf8.RuneCountInString(s)<=n{return s};return string([]rune(s)[:n])}
func fetchGithub(ctx context.Context,repo string)([]githubRelease,error){
 if !validRepo(repo){return nil,fmt.Errorf("invalid repository")}
 client:=&http.Client{Timeout:8*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,err:=http.NewRequestWithContext(ctx,"GET","https://api.github.com/repos/"+repo+"/releases?per_page=30",nil);if err!=nil{return nil,err}
 req.Header.Set("Accept","application/vnd.github+json");req.Header.Set("X-GitHub-Api-Version","2022-11-28");req.Header.Set("User-Agent","software-social-media")
 res,err:=client.Do(req);if err!=nil{return nil,err};defer res.Body.Close();if res.StatusCode!=200{return nil,fmt.Errorf("github status %d",res.StatusCode)}
 body,err:=io.ReadAll(io.LimitReader(res.Body,4<<20));if err!=nil{return nil,err};var out []githubRelease;if err=json.Unmarshal(body,&out);err!=nil{return nil,err};return out,nil
}
// Network request is outside the transaction; reauthorize and lock the connection before import.
func(a *API) syncGithub(w http.ResponseWriter,r *http.Request){
 ctx:=r.Context();tx,err:=a.db.Begin(ctx);if err!=nil{dbfail(w,err);return};defer tx.Rollback(ctx)
 p,err:=actorQuery(ctx,tx,r);if errors.Is(err,pgx.ErrNoRows){fail(w,401,"authentication required");return};if err!=nil{dbfail(w,err);return}
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return}
 var repo string;var last *time.Time
 err=tx.QueryRow(ctx,"SELECT repository,last_sync_at FROM software_github_connections WHERE software_id=$1",id).Scan(&repo,&last);if err!=nil{dbfail(w,err);return}
 if last!=nil&&time.Since(*last)<time.Minute{fail(w,429,"wait one minute between imports");return}
 if err=tx.Commit(ctx);err!=nil{dbfail(w,err);return}
 releases,err:=fetchGithub(ctx,repo);if err!=nil{fail(w,502,"GitHub release fetch failed; check public repository and rate limit");return}
 tx,err=a.db.Begin(ctx);if err!=nil{dbfail(w,err);return};defer tx.Rollback(ctx)
 p,err=actorQuery(ctx,tx,r);if err!=nil{if errors.Is(err,pgx.ErrNoRows){fail(w,401,"authentication required")}else{dbfail(w,err)};return}
 if _,ok=manageProduct(w,r,tx,p,true);!ok{return}
 var current string;err=tx.QueryRow(ctx,"SELECT repository,last_sync_at FROM software_github_connections WHERE software_id=$1 FOR UPDATE",id).Scan(&current,&last)
 if err!=nil{dbfail(w,err);return};if current!=repo{fail(w,409,"repository changed");return};if last!=nil&&time.Since(*last)<time.Minute{fail(w,429,"recent import");return}
 count:=0
 for _,v:=range releases{if v.Draft||v.PublishedAt.IsZero()||v.ID<=0{continue};title:=v.Name;if strings.TrimSpace(title)==""{title=v.Tag};title=truncate(title,200);notes:=truncate(v.Body,10000);if !releaseText(v.Tag,title,notes){continue}
  tag,err:=tx.Exec(ctx,"INSERT INTO software_releases(software_id,version,title,notes,source,source_key,release_url,prerelease,released_at) VALUES($1,$2,$3,$4,'github',$5,$6,$7,$8) ON CONFLICT(software_id,version) DO UPDATE SET title=excluded.title,notes=excluded.notes,prerelease=excluded.prerelease,released_at=excluded.released_at WHERE software_releases.source='github' AND software_releases.source_key=excluded.source_key",id,v.Tag,title,notes,fmt.Sprintf("%s:%d",repo,v.ID),"https://github.com/"+repo+"/releases",v.Prerelease,v.PublishedAt);if err!=nil{dbfail(w,err);return};count+=int(tag.RowsAffected())
 }
 if _,err=tx.Exec(ctx,"UPDATE software_github_connections SET last_sync_at=now() WHERE software_id=$1",id);err!=nil{dbfail(w,err);return};if err=tx.Commit(ctx);err!=nil{dbfail(w,err);return};send(w,200,map[string]int{"processed":count})
}
