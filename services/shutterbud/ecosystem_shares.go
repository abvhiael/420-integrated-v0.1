package shutterbud
import(
 "context"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
 "encoding/json"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"
 share "github.com/420integrated/420-integrated/internal/ecosystemshare"
 "github.com/420integrated/420-integrated/internal/smokeprojection"
)
type EcosystemSource struct{Origin,Endpoint,Credential string}
type EcosystemShareConfig struct{
 SmokeCredential,SearchCredential,AnalyticsCredential string
 Sources map[string]EcosystemSource
 client *http.Client
}
var sb17Kinds=map[string]string{"smoke-signals":"publication","bong-goggles":"achievement","420bnb":"property-photography","420travel":"destination-gallery","doobr":"business-photography","liftd":"travel-photography"}
var sb17Path=regexp.MustCompile("^/[A-Za-z0-9_./-]+(#[A-Za-z0-9_=/.-]+)?$")
func(h *Handler) ConfigureEcosystemShares(c EcosystemShareConfig)error{return h.ConfigureEcosystemSharesWithRoots(c,nil)}
func(h *Handler) ConfigureEcosystemSharesWithRoots(c EcosystemShareConfig,roots *x509.CertPool)error{
 if h==nil||h.ecosystemShares!=nil||len(c.Sources)>6{return ErrInvalid}
 seen:=map[string]bool{}
 for _,v:=range []string{c.SmokeCredential,c.SearchCredential,c.AnalyticsCredential}{if v==""{continue};if !smokeprojection.ValidCredential(v)||seen[v]{return ErrInvalid};seen[v]=true}
 sources:=map[string]EcosystemSource{}
 for name,v:=range c.Sources{if sb17Kinds[name]==""||!ecosystemOrigin(v.Origin)||!rewardEndpoint(v.Endpoint)||strings.HasSuffix(v.Endpoint,"/")||v.Endpoint==v.Origin||v.Credential!=""&&(!smokeprojection.ValidCredential(v.Credential)||seen[v.Credential])||name!="bong-goggles"&&v.Credential==""{return ErrInvalid};if v.Credential!=""{seen[v.Credential]=true};sources[name]=v}
 tr:=http.DefaultTransport.(*http.Transport).Clone();tr.Proxy=nil;tr.TLSClientConfig=&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}
 c.Sources=sources;c.client=&http.Client{Transport:tr,Timeout:4*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 h.ecosystemShares=&c;return nil
}
func ecosystemReady(ctx context.Context,db *sql.DB)error{
 for _,t:=range []string{"ecosystem_exports","ecosystem_references"}{
  var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT') AND has_table_privilege(current_user,$1,'INSERT') AND has_column_privilege(current_user,$1,'revoked','UPDATE') AND NOT has_table_privilege(current_user,$1,'UPDATE') AND NOT has_table_privilege(current_user,$1,'DELETE') AND NOT has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+t).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid}
  for _,column:=range []string{"id","owner","post","created_at"}{if e=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+t,column).Scan(&ok);e!=nil||ok{return ErrInvalid}}
 };return nil
}
func(c *EcosystemShareConfig) preview(ctx context.Context,app,id string)(share.Projection,string,error){
 var v share.Projection;s,ok:=c.Sources[app];if !ok||!share.ValidID(id){return v,"",ErrInvalid}
 req,e:=http.NewRequestWithContext(ctx,"GET",s.Endpoint+"/"+id,nil);if e!=nil{return v,"",e};req.Header.Set("Accept","application/json");if s.Credential!=""{req.Header.Set("Authorization","Bearer "+s.Credential)}
 res,e:=c.client.Do(req);if e!=nil{return v,"",e};defer res.Body.Close()
 if res.StatusCode!=200||res.TLS==nil||!strings.HasPrefix(res.Header.Get("Content-Type"),"application/json"){return v,"",errDenied}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,8193));if e!=nil||len(raw)>8192{return v,"",ErrInvalid}
 d:=json.NewDecoder(strings.NewReader(string(raw)));d.DisallowUnknownFields()
 if d.Decode(&v)!=nil||d.Decode(new(any))!=io.EOF||v.App!=app||v.ID!=id||v.Kind!=sb17Kinds[app]||!v.Public||!v.Shareable||!share.Text(v.Title,120,false)||strings.Contains(v.Title,"\n")||!share.Text(v.Summary,500,true)||!sb17Path.MatchString(v.Path)||strings.Contains(v.Path,"//")||strings.Contains(v.Path,".."){return v,"",errDenied}
 return v,s.Origin+v.Path,nil
}
func(h *Handler) serveExport(w http.ResponseWriter,r *http.Request,ctx context.Context){
 c:=h.ecosystemShares;if c==nil||r.Method!="GET"||r.URL.RawQuery!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Origin")!=""||!smokeprojection.Authorized(r,c.SmokeCredential){deny(w,403);return}
 id:=strings.TrimPrefix(r.URL.Path,"/api/v1/internal/ecosystem/share/");if !subjectRE.MatchString(id){deny(w,404);return}
 var post,caption string;e:=h.db.QueryRowContext(ctx,"SELECT p.id::text,left(p.caption,240) FROM shutterbud.ecosystem_exports e JOIN shutterbud.posts p ON p.id=e.post WHERE e.id=$1 AND shutterbud.ecosystem_export_current(e.id,'smoke-signals')",id).Scan(&post,&caption);if e!=nil{deny(w,404);return}
 share.Write(w,share.Projection{App:"shutterbud",ID:id,Kind:"photograph",Title:"ShutterBud photograph",Summary:caption,Path:"/account#post="+post,Public:true,Shareable:true})
}
func(h *Handler) ecosystemCommand(ctx context.Context,actor string,in ecosystemCommand)error{
 if !subjectRE.MatchString(in.ID){return ErrInvalid}
 c:=h.ecosystemShares;if c==nil{return errDenied}
 if in.Action=="import"{if !share.ValidID(in.Source)||sb17Kinds[in.App]==""{return ErrInvalid};if _,_,e:=c.preview(ctx,in.App,in.Source);e!=nil{return errDenied}}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 switch in.Action{
 case "export":
  if !subjectRE.MatchString(in.Post)||!drEnum(in.App,"smoke-signals","search")||in.App=="smoke-signals"&&c.SmokeCredential==""||in.App=="search"&&c.SearchCredential==""||!in.Consent{return ErrInvalid}
  var existing bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.ecosystem_exports WHERE id=$1 AND owner=$2 AND post=$3 AND destination=$4)",in.ID,actor,in.Post,in.App).Scan(&existing);if e!=nil{return e};if existing{return tx.Commit()}
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.ecosystem_exports WHERE owner=$1",actor,500);e!=nil{return e}
  if e=changedPub(ctx,tx,"INSERT INTO shutterbud.ecosystem_exports(id,owner,post,destination,revision) SELECT $1,owner,id,$4,revision FROM shutterbud.posts WHERE id=$2 AND owner=$3 AND state='published' AND audience='public' AND sponsorship='' AND shutterbud.safety_visible('post',id::text,'') AND EXISTS(SELECT 1 FROM shutterbud.profiles a WHERE a.subject=$3 AND a.status='active' AND a.public AND a.discoverable AND shutterbud.safety_visible('account',a.subject,''))",in.ID,in.Post,actor,in.App);e!=nil{return e}
 case "revoke-export":e=changedPub(ctx,tx,"UPDATE shutterbud.ecosystem_exports SET revoked=true WHERE id=$1 AND owner=$2 AND NOT revoked",in.ID,actor)
 case "import":
  if !in.Consent{return ErrInvalid}
  var existing bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.ecosystem_references WHERE id=$1 AND owner=$2 AND app=$3 AND source_id=$4 AND COALESCE(post::text,'')=$5)",in.ID,actor,in.App,in.Source,in.Post).Scan(&existing);if e!=nil{return e};if existing{return tx.Commit()}
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.ecosystem_references WHERE owner=$1",actor,100);e!=nil{return e}
  var post any;if in.Post!=""{if !subjectRE.MatchString(in.Post){return ErrInvalid};var valid bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.posts WHERE id=$1 AND owner=$2 AND state='published' AND shutterbud.post_visible(id,$2))",in.Post,actor).Scan(&valid);if e!=nil||!valid{return errDenied};post=in.Post}
  e=execPub(ctx,tx,"INSERT INTO shutterbud.ecosystem_references(id,owner,app,source_id,post) VALUES($1,$2,$3,$4,$5)",in.ID,actor,in.App,in.Source,post)
 case "revoke-import":e=changedPub(ctx,tx,"UPDATE shutterbud.ecosystem_references SET revoked=true WHERE id=$1 AND owner=$2 AND NOT revoked",in.ID,actor)
 default:return ErrInvalid
 };if e!=nil{return e};return tx.Commit()
}
type ecosystemCommand struct{Action,ID,App,Source,Post string;Consent bool}
func(h *Handler) serveEcosystemShares(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,path string){
 c:=h.ecosystemShares;if c==nil{deny(w,503);return}
 if path=="ecosystem/shares"&&r.Method=="POST"{var q ecosystemCommand;if !strict(w,r,&q){deny(w,400);return};if e:=h.ecosystemCommand(ctx,actor,q);e!=nil{pubError(w,e);return};reply(w,200,map[string]bool{"updated":true});return}
 if path=="ecosystem/shares"&&r.Method=="GET"{
  exports,e:=readJSON(ctx,h.db,"SELECT COALESCE(jsonb_agg(v),'[]'::jsonb) FROM(SELECT jsonb_build_object('id',id,'post',post,'destination',destination,'revoked',revoked,'current',shutterbud.ecosystem_export_current(id,destination)) v FROM shutterbud.ecosystem_exports WHERE owner=$1 ORDER BY created_at DESC LIMIT 100) x",actor);if e!=nil{dbError(w,e);return}
  imports,e:=readJSON(ctx,h.db,"SELECT COALESCE(jsonb_agg(v),'[]'::jsonb) FROM(SELECT jsonb_build_object('id',id,'app',app,'source',source_id,'post',COALESCE(post::text,''),'revoked',revoked) v FROM shutterbud.ecosystem_references WHERE owner=$1 ORDER BY created_at DESC LIMIT 100) x",actor);if e!=nil{dbError(w,e);return}
  apps:=[]string{};for app:=range c.Sources{apps=append(apps,app)}
  reply(w,200,map[string]any{"exports":exports,"imports":imports,"sources":apps,"smoke":c.SmokeCredential!="","search":c.SearchCredential!=""});return
 }
 if strings.HasPrefix(path,"ecosystem/reference/")&&r.Method=="GET"{
  id:=strings.TrimPrefix(path,"ecosystem/reference/");if !subjectRE.MatchString(id){deny(w,404);return}
  var app,source string;e:=h.db.QueryRowContext(ctx,"SELECT app,source_id FROM shutterbud.ecosystem_references WHERE id=$1 AND owner=$2 AND NOT revoked",id,actor).Scan(&app,&source);if e!=nil{dbError(w,e);return}
  v,link,e:=c.preview(ctx,app,source);if e!=nil{deny(w,503);return}
  var current bool;if e=h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.ecosystem_references WHERE id=$1 AND owner=$2 AND NOT revoked)",id,actor).Scan(&current);e!=nil||!current{deny(w,404);return}
  reply(w,200,map[string]any{"projection":v,"link":link,"canonicalAuthority":false});return
 }
 deny(w,405)
}
func ecosystemLifecycle(ctx context.Context,tx *sql.Tx,actor string)error{
 if e:=execPub(ctx,tx,"UPDATE shutterbud.ecosystem_exports SET revoked=true WHERE owner=$1 AND NOT revoked",actor);e!=nil{return e};return execPub(ctx,tx,"UPDATE shutterbud.ecosystem_references SET revoked=true WHERE owner=$1 AND NOT revoked",actor)
}
