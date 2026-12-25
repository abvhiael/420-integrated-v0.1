package smokesignals
import("context";"net/http";"strings";"time";"github.com/420integrated/420-integrated/internal/ecosystemshare";"github.com/420integrated/420-integrated/internal/smokeprojection")
func(h *Handler) ConfigureShutterBudShare(ctx context.Context,credential string)error{
 if h.shutterBudShareCredential!=""||!smokeprojection.ValidCredential(credential){return ErrInvalid}
 var ok bool
 e:=h.db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,'smoke_signals.shutterbud_share_grants','SELECT') AND has_table_privilege(current_user,'smoke_signals.shutterbud_share_grants','INSERT') AND has_column_privilege(current_user,'smoke_signals.shutterbud_share_grants','revoked','UPDATE') AND NOT has_table_privilege(current_user,'smoke_signals.shutterbud_share_grants','UPDATE') AND NOT has_table_privilege(current_user,'smoke_signals.shutterbud_share_grants','DELETE') AND NOT has_table_privilege(current_user,'smoke_signals.shutterbud_share_grants','TRUNCATE')").Scan(&ok)
 if e!=nil||!ok{return ErrInvalid};h.shutterBudShareCredential=credential;return nil
}
func(h *Handler) serveShutterBudShare(w http.ResponseWriter,r *http.Request,path string){
 ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 if h.shutterBudShareCredential==""{deny(w,503);return}
 if strings.HasPrefix(path,"internal/ecosystem/share/"){
  id:=strings.TrimPrefix(path,"internal/ecosystem/share/")
  if r.Method!="GET"||r.URL.RawQuery!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Origin")!=""||!smokeprojection.Authorized(r,h.shutterBudShareCredential){deny(w,403);return}
  if !uuidRE.MatchString(id){deny(w,404);return}
  var publication,summary string
  e:=h.db.QueryRowContext(ctx,"SELECT p.id::text,left(array_to_string(p.parts,' '),240) FROM smoke_signals.shutterbud_share_grants g JOIN smoke_signals.publications p ON p.id=g.publication JOIN smoke_signals.profiles a ON a.subject=p.author WHERE g.id=$1 AND g.owner=p.author AND g.revision=p.revision AND NOT g.revoked AND g.expires_at>clock_timestamp() AND "+ecosystemPublic,id).Scan(&publication,&summary)
  if e!=nil{deny(w,404);return}
  ecosystemshare.Write(w,ecosystemshare.Projection{App:"smoke-signals",ID:id,Kind:"publication",Title:"SmokeSignals publication",Summary:summary,Path:"/signals.html#/signal/"+publication,Public:true,Shareable:true});return
 }
 if r.URL.RawQuery!=""{deny(w,400);return}
 actor,e:=h.viewer(r);if e!=nil||actor==""||activeNoticeSubject(ctx,h.db,actor)!=nil{deny(w,401);return}
 if r.Method=="GET"{
  rows,e:=h.db.QueryContext(ctx,"SELECT id::text,publication::text,revoked,expires_at FROM smoke_signals.shutterbud_share_grants WHERE owner=$1 ORDER BY created_at DESC LIMIT 100",actor);if e!=nil{dbError(w,e);return};defer rows.Close()
  type item struct{ID,Publication string;Revoked bool;ExpiresAt time.Time};out:=[]item{}
  for rows.Next(){var v item;if e=rows.Scan(&v.ID,&v.Publication,&v.Revoked,&v.ExpiresAt);e!=nil{dbError(w,e);return};out=append(out,v)};if e=rows.Err();e!=nil{dbError(w,e);return};reply(w,200,out);return
 }
 if r.Method!="POST"||r.Header.Get("Origin")!=Origin{deny(w,403);return}
 var q struct{Action,ID,Publication string;Consent bool};if !strict(r,&q)||!uuidRE.MatchString(q.ID){deny(w,400);return}
 switch q.Action{
 case "export":
  if !q.Consent||!uuidRE.MatchString(q.Publication){deny(w,400);return}
  res,e:=h.db.ExecContext(ctx,"INSERT INTO smoke_signals.shutterbud_share_grants(id,owner,publication,revision) SELECT $1,p.author,p.id,p.revision FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author WHERE p.id=$2 AND p.author=$3 AND "+ecosystemPublic+" AND (SELECT count(*) FROM smoke_signals.shutterbud_share_grants WHERE owner=$3)<500 ON CONFLICT DO NOTHING",q.ID,q.Publication,actor)
  if e!=nil{dbError(w,e);return};n,_:=res.RowsAffected();if n!=1{var same bool;if h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.shutterbud_share_grants WHERE id=$1 AND owner=$2 AND publication=$3 AND NOT revoked)",q.ID,actor,q.Publication).Scan(&same)!=nil||!same{deny(w,403);return}}
 case "revoke":
  res,e:=h.db.ExecContext(ctx,"UPDATE smoke_signals.shutterbud_share_grants SET revoked=true WHERE id=$1 AND owner=$2",q.ID,actor);if e!=nil{dbError(w,e);return};n,_:=res.RowsAffected();if n!=1{deny(w,404);return}
 default:deny(w,400);return
 };reply(w,200,map[string]bool{"updated":true})
}
