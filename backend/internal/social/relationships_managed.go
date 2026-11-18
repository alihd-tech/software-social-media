package social

import (
 "net/http"
 "github.com/jackc/pgx/v5"
)

func(a *API) RegisterManagedReputation(m *http.ServeMux){
 m.HandleFunc("GET /v1/managed/software/{id}/relationships",a.read(a.managedRelationships))
}
func(a *API) managedRelationships(w http.ResponseWriter,r *http.Request,tx pgx.Tx,p actor){
 id,ok:=manageProduct(w,r,tx,p,true);if !ok{return}
 rows,err:=tx.Query(r.Context(),`SELECT i.id::text,CASE WHEN s.published THEN i.handle ELSE '' END,CASE WHEN s.published THEN i.display_name ELSE 'Unpublished software' END,CASE WHEN s.published THEN s.tagline ELSE '' END,CASE WHEN s.published THEN s.category ELSE '' END,rel.kind,
 CASE WHEN s.published THEN 'Maintainer-listed relationship' ELSE 'Target is unpublished' END
 FROM software_relationships rel JOIN identities i ON i.id=rel.target_id JOIN software_profiles s ON s.identity_id=i.id
 WHERE rel.software_id=$1 ORDER BY i.handle,rel.kind`,id)
 if err!=nil{dbfail(w,err);return};defer rows.Close();out:=[]RelatedProduct{}
 for rows.Next(){var x RelatedProduct;if err=rows.Scan(&x.ID,&x.Handle,&x.DisplayName,&x.Tagline,&x.Category,&x.Kind,&x.Reason);err!=nil{dbfail(w,err);return};out=append(out,x)}
 if err=rows.Err();err!=nil{dbfail(w,err);return};send(w,200,out)
}
