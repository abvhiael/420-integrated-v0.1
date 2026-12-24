package shutterbud

import (
 "bytes"
 "context"
 "database/sql"
 "errors"
 "image"
 _ "image/jpeg"
 "image/png"
 "io"
 "net/http"
 "net/url"
 "strings"
)
const maxImage=2097152
var errDenied=errors.New("social access denied")
var errMissing=errors.New("social target unavailable")
func socialTx(ctx context.Context,db *sql.DB)(*sql.Tx,error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return nil,e}
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420004003)");e!=nil{tx.Rollback();return nil,e};return tx,nil
}
func socialReady(ctx context.Context,db *sql.DB)error{
 var ok bool
 e:=db.QueryRowContext(ctx,`SELECT has_table_privilege(current_user,'shutterbud.schema_versions','SELECT')
 AND NOT has_table_privilege(current_user,'shutterbud.schema_versions','INSERT')
 AND NOT has_table_privilege(current_user,'shutterbud.schema_versions','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.schema_versions','DELETE')
 AND NOT has_table_privilege(current_user,'shutterbud.schema_versions','TRUNCATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','avatar','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','banner','UPDATE')
 AND has_table_privilege(current_user,'shutterbud.follows','SELECT') AND has_table_privilege(current_user,'shutterbud.follows','INSERT') AND has_table_privilege(current_user,'shutterbud.follows','DELETE')
 AND has_column_privilege(current_user,'shutterbud.follows','state','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.follows','actor','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.follows','target','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.follows','TRUNCATE')
 AND has_table_privilege(current_user,'shutterbud.controls','SELECT') AND has_table_privilege(current_user,'shutterbud.controls','INSERT') AND has_table_privilege(current_user,'shutterbud.controls','DELETE')
 AND NOT has_table_privilege(current_user,'shutterbud.controls','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.controls','TRUNCATE')
 AND has_function_privilege(current_user,'shutterbud.can_view(text,text)','EXECUTE')
 AND has_function_privilege(current_user,'shutterbud.can_interact(text,text)','EXECUTE')`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrInvalid}
 rows,e:=db.QueryContext(ctx,"SELECT version,sha256 FROM shutterbud.schema_versions ORDER BY version");if e!=nil{return e};defer rows.Close()
 n:=0;for rows.Next(){var v int;var hash string;if e=rows.Scan(&v,&hash);e!=nil{return e};if n>=len(migrationFiles)||v!=n+1{return ErrInvalid};want,_,e:=migrationDigest(migrationFiles[n]);if e!=nil{return e};if hash!=want{return ErrInvalid};n++}
 if e=rows.Err();e!=nil{return e};if n!=len(migrationFiles){return ErrInvalid};return nil
}
func active(ctx context.Context,db interface{QueryRowContext(context.Context,string,...any)*sql.Row},actor string)error{
 var ok bool;e:=db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.profiles WHERE subject=$1 AND status='active')",actor).Scan(&ok);if e!=nil{return e};if !ok{return errDenied};return nil
}
type socialCommand struct{Action string `json:"action"`;Handle string `json:"handle"`}
func applySocial(ctx context.Context,db *sql.DB,actor string,c socialCommand)error{
 if !subjectRE.MatchString(actor)||!handleRE.MatchString(c.Handle){return ErrInvalid}
 switch c.Action{case "follow","unfollow","accept","reject","block","unblock","restrict","unrestrict","mute","unmute":default:return ErrInvalid}
 tx,e:=socialTx(ctx,db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 var target,state string;var public bool
 e=tx.QueryRowContext(ctx,"SELECT subject,status,public FROM shutterbud.profiles WHERE handle=$1",c.Handle).Scan(&target,&state,&public)
 if errors.Is(e,sql.ErrNoRows){return errMissing};if e!=nil{return e};if target==actor{return ErrInvalid}
 removal:=c.Action=="unblock"||c.Action=="unrestrict"||c.Action=="unmute"||c.Action=="unfollow"||c.Action=="reject"
 if state!="active"&&!removal{return errMissing}
 var blocked,restricted bool
 e=tx.QueryRowContext(ctx,`SELECT shutterbud.blocked($1,$2), EXISTS(SELECT 1 FROM shutterbud.controls WHERE actor=$2 AND target=$1 AND kind='restrict')`,actor,target).Scan(&blocked,&restricted);if e!=nil{return e}
 exec:=func(q string,args ...any)error{_,e:=tx.ExecContext(ctx,q,args...);return e}
 switch c.Action{
 case "follow":
  if blocked||restricted{return errMissing}
  next:="pending";if public{next="accepted"}
  e=exec(`INSERT INTO shutterbud.follows(actor,target,state) VALUES($1,$2,$3) ON CONFLICT(actor,target) DO NOTHING`,actor,target,next)
 case "unfollow":e=exec("DELETE FROM shutterbud.follows WHERE actor=$1 AND target=$2",actor,target)
 case "accept":
  if blocked{return errMissing}
  var denied bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.controls WHERE actor=$1 AND target=$2 AND kind='restrict')",actor,target).Scan(&denied);e!=nil{return e};if denied{return errMissing}
  e=exec("UPDATE shutterbud.follows SET state='accepted' WHERE actor=$2 AND target=$1 AND state='pending'",actor,target)
 case "reject":e=exec("DELETE FROM shutterbud.follows WHERE actor=$2 AND target=$1 AND state='pending'",actor,target)
 case "block","restrict","mute":
  if blocked&&c.Action!="block"{return errMissing}
  e=exec("INSERT INTO shutterbud.controls(actor,target,kind) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",actor,target,c.Action)
  if e==nil&&c.Action=="block"{e=exec("DELETE FROM shutterbud.follows WHERE (actor=$1 AND target=$2) OR (actor=$2 AND target=$1)",actor,target)}
  if e==nil&&c.Action=="restrict"{e=exec("DELETE FROM shutterbud.follows WHERE actor=$2 AND target=$1",actor,target)}
 case "unblock","unrestrict","unmute":e=exec("DELETE FROM shutterbud.controls WHERE actor=$1 AND target=$2 AND kind=$3",actor,target,strings.TrimPrefix(c.Action,"un"))
 }
 if e!=nil{return e};return tx.Commit()
}
func socialError(w http.ResponseWriter,e error){
 switch{case errors.Is(e,ErrInvalid):deny(w,400);case errors.Is(e,errDenied):deny(w,403);case errors.Is(e,errMissing):deny(w,404);default:dbError(w,e)}
}
type socialCard struct{Handle string `json:"handle"`;DisplayName string `json:"displayName,omitempty"`;Avatar bool `json:"avatar"`}
func cards(ctx context.Context,db *sql.DB,query string,args ...any)([]socialCard,error){
 rows,e:=db.QueryContext(ctx,query,args...);if e!=nil{return nil,e};defer rows.Close()
 out:=[]socialCard{};for rows.Next(){var p socialCard;if e=rows.Scan(&p.Handle,&p.DisplayName,&p.Avatar);e!=nil{return nil,e};out=append(out,p)};return out,rows.Err()
}
const visibleCard="p.handle,CASE WHEN shutterbud.can_view(p.subject,$1) THEN p.display_name ELSE '' END,shutterbud.can_view(p.subject,$1) AND p.avatar IS NOT NULL"
const unmuted="NOT EXISTS(SELECT 1 FROM shutterbud.controls c WHERE c.actor=$1 AND c.target=p.subject AND c.kind='mute')"
func (h *Handler) serveSocial(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string)bool{
 path:=r.URL.Path
 switch{
 case path=="/api/v1/social/commands":
  if r.Method!="POST"{deny(w,405);return true}
  var c socialCommand;if !strict(w,r,&c){deny(w,400);return true}
  if e:=applySocial(ctx,h.db,actor,c);e!=nil{socialError(w,e);return true}
  reply(w,200,map[string]bool{"updated":true});return true
 case path=="/api/v1/discover":
  if r.Method!="GET"{deny(w,405);return true}
  q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil||len(q)!=1||len(q["q"])!=1||!handleRE.MatchString(q.Get("q")){deny(w,400);return true}
  if e=active(ctx,h.db,actor);e!=nil{socialError(w,e);return true}
  list,e:=cards(ctx,h.db,"SELECT "+visibleCard+" FROM shutterbud.profiles p WHERE p.subject<>$1 AND p.status='active' AND p.public AND p.discoverable AND shutterbud.can_view(p.subject,$1) AND "+unmuted+" AND left(p.handle,length($2))=$2 ORDER BY p.handle LIMIT 50",actor,q.Get("q"));if e!=nil{dbError(w,e);return true};reply(w,200,list);return true
 case strings.HasPrefix(path,"/api/v1/social/"):
  if r.Method!="GET"{deny(w,405);return true}
  if e:=active(ctx,h.db,actor);e!=nil{socialError(w,e);return true}
  kind:=strings.TrimPrefix(path,"/api/v1/social/")
  var query string
  switch kind{
  case "followers":query="SELECT "+visibleCard+" FROM shutterbud.follows f JOIN shutterbud.profiles p ON p.subject=f.actor WHERE f.target=$1 AND f.state='accepted' AND p.status='active' AND NOT shutterbud.blocked(p.subject,$1) AND "+unmuted
  case "following":query="SELECT "+visibleCard+" FROM shutterbud.follows f JOIN shutterbud.profiles p ON p.subject=f.target WHERE f.actor=$1 AND f.state='accepted' AND p.status='active' AND NOT shutterbud.blocked(p.subject,$1) AND "+unmuted
  case "requests":query="SELECT "+visibleCard+" FROM shutterbud.follows f JOIN shutterbud.profiles p ON p.subject=f.actor WHERE f.target=$1 AND f.state='pending' AND p.status='active' AND NOT shutterbud.blocked(p.subject,$1)"
  case "outgoing":query="SELECT "+visibleCard+" FROM shutterbud.follows f JOIN shutterbud.profiles p ON p.subject=f.target WHERE f.actor=$1 AND f.state='pending' AND p.status='active' AND NOT shutterbud.blocked(p.subject,$1)"
  case "blocks","restrictions","mutes":
   k:=map[string]string{"blocks":"block","restrictions":"restrict","mutes":"mute"}[kind]
   query="SELECT p.handle,''::text,false FROM shutterbud.controls c JOIN shutterbud.profiles p ON p.subject=c.target WHERE c.actor=$1 AND c.kind='"+k+"' AND p.status<>'deleted'"
  default:deny(w,404);return true
  }
  list,e:=cards(ctx,h.db,query+" ORDER BY p.handle LIMIT 100",actor);if e!=nil{dbError(w,e);return true};reply(w,200,list);return true
 case strings.HasPrefix(path,"/api/v1/me/")&&path!="/api/v1/me/lifecycle":
  kind:=strings.TrimPrefix(path,"/api/v1/me/");if kind!="avatar"&&kind!="banner"{deny(w,404);return true}
  h.serveImage(w,r,ctx,actor,"",kind);return true
 case strings.HasPrefix(path,"/api/v1/profiles/"):
  p:=strings.Split(strings.TrimPrefix(path,"/api/v1/profiles/"),"/");if len(p)==1{return false}
  if len(p)!=2||!handleRE.MatchString(p[0])||(p[1]!="avatar"&&p[1]!="banner"){deny(w,404);return true}
  h.serveImage(w,r,ctx,actor,p[0],p[1]);return true
 }
 return false
}
func normalizeImage(r *http.Request)([]byte,error){return normalizeOriginalImage(r,nil)}
func normalizeOriginalImage(r *http.Request,original *string)([]byte,error){
 typ:=r.Header.Get("Content-Type");if typ!="image/png"&&typ!="image/jpeg"||r.Header.Get("Content-Encoding")!=""{return nil,ErrInvalid}
 b,e:=io.ReadAll(io.LimitReader(r.Body,maxImage+1));if e!=nil||len(b)>maxImage{return nil,ErrInvalid}
 if original!=nil{*original=digestVisual(b)}
 cfg,format,e:=image.DecodeConfig(bytes.NewReader(b));if e!=nil||"image/"+format!=typ||cfg.Width<1||cfg.Height<1||cfg.Width>1600||cfg.Height>1600||cfg.Width*cfg.Height>1600000{return nil,ErrInvalid}
 im,_,e:=image.Decode(bytes.NewReader(b));if e!=nil{return nil,ErrInvalid};var out bytes.Buffer
 if e=png.Encode(&out,im);e!=nil||out.Len()>maxImage{return nil,ErrInvalid};return out.Bytes(),nil
}
func(h *Handler)serveImage(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,handle,kind string){
 if r.Method=="GET"{
  var b []byte;var e error
  if handle==""{e=h.db.QueryRowContext(ctx,"SELECT "+kind+" FROM shutterbud.profiles WHERE subject=$1 AND status='active'",actor).Scan(&b)}else{e=h.db.QueryRowContext(ctx,"SELECT "+kind+" FROM shutterbud.profiles WHERE handle=$1 AND shutterbud.can_view(subject,$2)",handle,actor).Scan(&b)}
  if errors.Is(e,sql.ErrNoRows)||e==nil&&len(b)==0{deny(w,404);return};if e!=nil{dbError(w,e);return};w.Header().Set("Content-Type","image/png");w.WriteHeader(200);_,_=w.Write(b);return
 }
 if handle!=""||(r.Method!="PUT"&&r.Method!="DELETE"){deny(w,405);return}
 var b []byte;var e error
 if r.Method=="PUT"{b,e=normalizeImage(r);if e!=nil{deny(w,400);return}}else if r.ContentLength!=0{deny(w,400);return}
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{socialError(w,e);return}
 if _,e=tx.ExecContext(ctx,"UPDATE shutterbud.profiles SET "+kind+"=$2,updated_at=clock_timestamp() WHERE subject=$1",actor,b);e!=nil{dbError(w,e);return}
 if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]bool{"updated":true})
}
