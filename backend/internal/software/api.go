package software

import (
 "crypto/sha256"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "unicode"
 "unicode/utf8"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
)

type API struct{db *pgxpool.Pool}
func New(db *pgxpool.Pool)*API{return &API{db}}
type Details struct {
 Tagline string `json:"tagline"`
 Description string `json:"description"`
 Category string `json:"category"`
 License string `json:"license"`
 WebsiteURL string `json:"websiteUrl"`
 RepositoryURL string `json:"repositoryUrl"`
 DocumentationURL string `json:"documentationUrl"`
 LogoURL string `json:"logoUrl"`
 CoverURL string `json:"coverUrl"`
 Screenshots []string `json:"screenshots"`
 Technologies []string `json:"technologies"`
 Platforms []string `json:"platforms"`
 Published bool `json:"published"`
}
type Product struct{
 ID string `json:"id"`
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Bio string `json:"bio"`
 Details
}
type scanner interface{Scan(...any)error}
const columns="i.id::text,i.handle,i.display_name,i.bio,p.tagline,p.description,p.category,p.license,p.website_url,p.repository_url,p.documentation_url,p.logo_url,p.cover_url,p.screenshots,p.technologies,p.platforms,p.published"
func scan(row scanner)(Product,error){
 var p Product
 err:=row.Scan(&p.ID,&p.Handle,&p.DisplayName,&p.Bio,&p.Tagline,&p.Description,&p.Category,&p.License,&p.WebsiteURL,&p.RepositoryURL,&p.DocumentationURL,&p.LogoURL,&p.CoverURL,&p.Screenshots,&p.Technologies,&p.Platforms,&p.Published)
 return p,err
}
var uuid=regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
var handle=regexp.MustCompile("^[a-z0-9][a-z0-9_]{2,29}$")
func send(w http.ResponseWriter,code int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(code);_ = json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,status int,message string){send(w,status,map[string]string{"error":message})}
func result(w http.ResponseWriter,p Product,err error){
 if errors.Is(err,pgx.ErrNoRows){fail(w,404,"software not found");return}
 if err!=nil{fail(w,500,"internal error");return};send(w,200,p)
}
func httpsURL(v string)bool{
 if v==""{return true}
 if len(v)>2048||strings.ContainsRune(v,'\\')||strings.IndexFunc(v,func(r rune)bool{return unicode.IsSpace(r)||unicode.IsControl(r)})>=0{return false}
 u,err:=url.Parse(v)
 return err==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil
}
func (d *Details) normalize()bool{
 d.Tagline=strings.TrimSpace(d.Tagline);d.Description=strings.TrimSpace(d.Description);d.Category=strings.TrimSpace(d.Category);d.License=strings.TrimSpace(d.License)
 for _,field:=range []struct{v string;n int}{{d.Tagline,120},{d.Description,5000},{d.Category,60},{d.License,100}}{if utf8.RuneCountInString(field.v)>field.n||strings.ContainsRune(field.v,0){return false}}
 if d.Published&&(d.Tagline==""||d.Category==""){return false}
 for _,v:=range []*string{&d.WebsiteURL,&d.RepositoryURL,&d.DocumentationURL,&d.LogoURL,&d.CoverURL}{*v=strings.TrimSpace(*v);if !httpsURL(*v){return false}}
 for _,list:=range []struct{v *[]string;max int;urls bool}{{&d.Screenshots,6,true},{&d.Technologies,20,false},{&d.Platforms,8,false}}{
  if len(*list.v)>list.max{return false}
  seen:=map[string]bool{};out:=[]string{}
  for _,v:=range *list.v{v=strings.TrimSpace(v);if v==""{continue};if list.urls{if !httpsURL(v){return false}}else if utf8.RuneCountInString(v)>60||strings.IndexFunc(v,unicode.IsControl)>=0{return false}
   key:=v;if !list.urls{key=strings.ToLower(v)};if !seen[key]{seen[key]=true;out=append(out,v)}
  };*list.v=out
 }
 return true
}
func(a *API) Register(m *http.ServeMux){
 m.HandleFunc("GET /v1/software",a.list)
 m.HandleFunc("GET /v1/software/{handle}",a.public)
 m.HandleFunc("GET /v1/managed/software/{id}",a.managed)
 m.HandleFunc("PUT /v1/managed/software/{id}",a.update)
}
func(a *API) public(w http.ResponseWriter,r *http.Request){
 h:=r.PathValue("handle");if !handle.MatchString(h){fail(w,404,"software not found");return}
 p,err:=scan(a.db.QueryRow(r.Context(),"SELECT "+columns+" FROM software_profiles p JOIN identities i ON i.id=p.identity_id WHERE i.kind='software' AND p.published AND i.handle=$1",h));result(w,p,err)
}
func(a *API) list(w http.ResponseWriter,r *http.Request){
 after:=r.URL.Query().Get("after");if after==""{after="00000000-0000-0000-0000-000000000000"}
 if !uuid.MatchString(after){fail(w,400,"invalid cursor");return}
 limit:=20;if raw:=r.URL.Query().Get("limit");raw!=""{n,e:=strconv.Atoi(raw);if e!=nil||n<1||n>50{fail(w,400,"limit must be 1–50");return};limit=n}
 rows,err:=a.db.Query(r.Context(),"SELECT "+columns+" FROM software_profiles p JOIN identities i ON i.id=p.identity_id WHERE i.kind='software' AND p.published AND i.id>$1 ORDER BY i.id LIMIT $2",after,limit+1)
 if err!=nil{fail(w,500,"internal error");return};defer rows.Close()
 items:=[]Product{};for rows.Next(){p,e:=scan(rows);if e!=nil{fail(w,500,"internal error");return};items=append(items,p)}
 if rows.Err()!=nil{fail(w,500,"internal error");return}
 next:="";if len(items)>limit{items=items[:limit];next=items[len(items)-1].ID}
 send(w,200,map[string]any{"items":items,"nextCursor":next})
}
func(a *API) session(w http.ResponseWriter,r *http.Request)([]byte,bool){
 raw,ok:=strings.CutPrefix(r.Header.Get("Authorization"),"Bearer ");if !ok||len(raw)!=43{fail(w,401,"authentication required");return nil,false}
 h:=sha256.Sum256([]byte(raw));var exists bool
 if err:=a.db.QueryRow(r.Context(),"SELECT EXISTS(SELECT 1 FROM sessions WHERE token_hash=$1 AND expires_at>now())",h[:]).Scan(&exists);err!=nil{fail(w,500,"internal error");return nil,false}
 if !exists{fail(w,401,"invalid session");return nil,false};return h[:],true
}
const membership=" JOIN identity_members m ON m.identity_id=i.id JOIN sessions s ON s.account_id=m.account_id AND s.token_hash=$2 AND s.expires_at>now() "
func(a *API) managed(w http.ResponseWriter,r *http.Request){
 h,ok:=a.session(w,r);if !ok{return};id:=r.PathValue("id");if !uuid.MatchString(id){fail(w,400,"invalid identity id");return}
 p,err:=scan(a.db.QueryRow(r.Context(),"SELECT "+columns+" FROM software_profiles p JOIN identities i ON i.id=p.identity_id "+membership+" WHERE i.kind='software' AND i.id=$1",id,h));result(w,p,err)
}
func(a *API) update(w http.ResponseWriter,r *http.Request){
 h,ok:=a.session(w,r);if !ok{return};id:=r.PathValue("id");if !uuid.MatchString(id){fail(w,400,"invalid identity id");return}
 r.Body=http.MaxBytesReader(w,r.Body,64<<10)
 decoder:=json.NewDecoder(r.Body);decoder.DisallowUnknownFields()
 var d *Details
 if err:=decoder.Decode(&d);err!=nil||d==nil{fail(w,400,"invalid request");return}
 if err:=decoder.Decode(new(any));err!=io.EOF||!d.normalize(){fail(w,400,"invalid software details; use HTTPS links and provide a tagline and category before publishing");return}
 // Membership and session checks belong to the write statement, not solely the preflight.
 // Owners/admins control visibility; editors may edit content without changing visibility.
 query:="UPDATE software_profiles p SET tagline=$3,description=$4,category=$5,license=$6,website_url=$7,repository_url=$8,documentation_url=$9,logo_url=$10,cover_url=$11,screenshots=$12,technologies=$13,platforms=$14,published=$15,updated_at=now() FROM identities i "+membership+" WHERE i.id=p.identity_id AND i.kind='software' AND i.id=$1 AND (m.role IN ('owner','admin') OR (m.role='editor' AND p.published=$15)) RETURNING "+columns
 p,err:=scan(a.db.QueryRow(r.Context(),query,id,h,d.Tagline,d.Description,d.Category,d.License,d.WebsiteURL,d.RepositoryURL,d.DocumentationURL,d.LogoURL,d.CoverURL,d.Screenshots,d.Technologies,d.Platforms,d.Published))
 if errors.Is(err,pgx.ErrNoRows){fail(w,403,"not authorized");return};result(w,p,err)
}
