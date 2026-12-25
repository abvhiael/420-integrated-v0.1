// Package shutterbud owns only application-local profiles. 420ID owns all authentication.
package shutterbud

import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "database/sql"
 "embed"
 "encoding/json"
 "errors"
 "io"
 "mime"
 "net/http"
 "regexp"
 "strings"
 "time"
 "unicode"
 "unicode/utf8"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 "github.com/lib/pq"
)
const AppID="shutterbud"
const Origin="https://shutterbud.420integrated.org"
const databaseName="shutterbud"
var ErrInvalid=errors.New("invalid ShutterBud identity configuration")
var handleRE=regexp.MustCompile("^[a-z0-9_]{3,30}$")
var subjectRE=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
//go:embed schema.sql migrations/*.sql account.html account.mjs account.css publishing.mjs visual.mjs canonical.mjs feed.mjs messenger.mjs rewards.mjs sponsored.mjs studio.mjs darkroom.mjs communities.mjs live.mjs safety.mjs ecosystem.mjs
var assets embed.FS
type Input struct {
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Bio string `json:"bio"`
 Classification string `json:"classification"`
 Public bool `json:"public"`
 Discoverable bool `json:"discoverable"`
}
type Profile struct {Input; Status string `json:"status"`}
func textOK(s string,n int,newlines bool)bool{
 if !utf8.ValidString(s)||utf8.RuneCountInString(s)>n{return false}
 for _,r:=range s{if (unicode.IsControl(r)&&!(newlines&&r=='\n'))||unicode.Is(unicode.Cf,r){return false}}
 return true
}
func normalize(v Input)(Input,error){
 v.Handle=strings.ToLower(strings.TrimSpace(v.Handle));v.DisplayName=strings.TrimSpace(v.DisplayName)
 if !handleRE.MatchString(v.Handle)||v.DisplayName==""||!textOK(v.DisplayName,80,false)||!textOK(v.Bio,500,true)||v.Discoverable&&!v.Public{return v,ErrInvalid}
 switch v.Handle{case "admin","moderator","support","shutterbud","shutterbud_admin","shutterbud_support","420id","420wallet","420pay":return v,ErrInvalid}
 switch v.Classification{case "personal","creator","business":default:return v,ErrInvalid}
 return v,nil
}
func ownDB(ctx context.Context,db *sql.DB)error{
 if db==nil{return ErrInvalid};var name string
 if e:=db.QueryRowContext(ctx,"SELECT current_database()").Scan(&name);e!=nil{return e};if name!=databaseName{return ErrInvalid};return nil
}
var migrationFiles=[]string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql","migrations/008_sponsored_attention.sql","migrations/009_creator_studio.sql","migrations/010_darkroom.sql","migrations/011_communities.sql","migrations/012_livestream.sql","migrations/013_safety.sql","migrations/014_ecosystem.sql","migrations/015_recovery_performance.sql"}
func migrationDigest(path string)(string,[]byte,error){
 b,e:=assets.ReadFile(path);return fmt.Sprintf("%x",sha256.Sum256(b)),b,e
}
func Migrate(ctx context.Context,db *sql.DB)error{return migrateSchema(ctx,db,migrationFiles)}
func migrateSchema(ctx context.Context,db *sql.DB,files []string)error{
 if e:=ownDB(ctx,db);e!=nil{return e}
 if e:=gateway.Migrate(ctx,db);e!=nil{return e}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420004003)");e!=nil{return e}
 if _,e=tx.ExecContext(ctx,`CREATE SCHEMA IF NOT EXISTS shutterbud;
 CREATE TABLE IF NOT EXISTS shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'
),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())`);e!=nil{return e}
 var count,max int
 if e=tx.QueryRowContext(ctx,"SELECT count(*),COALESCE(max(version),0) FROM shutterbud.schema_versions").Scan(&count,&max);e!=nil{return e};if count!=max||max>len(files){return ErrInvalid}
 for i,path:=range files{
  hash,body,e:=migrationDigest(path);if e!=nil{return e}
  if i<max{var stored string;if e=tx.QueryRowContext(ctx,"SELECT sha256 FROM shutterbud.schema_versions WHERE version=$1",i+1).Scan(&stored);e!=nil{return e};if stored!=hash{return ErrInvalid};continue}
  if _,e=tx.ExecContext(ctx,string(body));e!=nil{return e}
  if _,e=tx.ExecContext(ctx,"INSERT INTO shutterbud.schema_versions(version,sha256) VALUES($1,$2)",i+1,hash);e!=nil{return e}
 }
 return tx.Commit()
}
func Ready(ctx context.Context,db *sql.DB)error{
 if e:=ownDB(ctx,db);e!=nil{return e};var ok bool
 e:=db.QueryRowContext(ctx,`SELECT has_schema_privilege(current_user,'shutterbud','USAGE')
 AND NOT has_schema_privilege(current_user,'shutterbud','CREATE')
 AND has_table_privilege(current_user,'shutterbud.profiles','SELECT')
 AND has_table_privilege(current_user,'shutterbud.profiles','INSERT')
 AND has_column_privilege(current_user,'shutterbud.profiles','handle','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','display_name','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','bio','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','classification','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','public','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','discoverable','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','status','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.profiles','updated_at','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.profiles','subject','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.profiles','DELETE')
 AND NOT has_table_privilege(current_user,'shutterbud.profiles','TRUNCATE')
 AND NOT EXISTS(SELECT 1 FROM pg_namespace WHERE nspname='account420')`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrInvalid};if e=socialReady(ctx,db);e!=nil{return e};if e=publishingReady(ctx,db);e!=nil{return e};if e=visualReady(ctx,db);e!=nil{return e};if e=canonicalMediaReady(ctx,db);e!=nil{return e};if e=MessengerReady(ctx,db);e!=nil{return e};if e=experienceReady(ctx,db);e!=nil{return e};if e=rewardsReady(ctx,db);e!=nil{return e};if e=SponsoredReady(ctx,db);e!=nil{return e};if e=StudioReady(ctx,db);e!=nil{return e};if e=darkroomReady(ctx,db);e!=nil{return e};if e=communityReady(ctx,db);e!=nil{return e};if e=liveReady(ctx,db);e!=nil{return e};if e=safetyReady(ctx,db);e!=nil{return e};return ecosystemReady(ctx,db)
}
type Handler struct{db *sql.DB;auth *gateway.Gateway;canonical *CanonicalMediaConfig;messenger *MessengerConfig;communication *CommunicationConfig;rewards *RewardConfig;sponsored *SponsoredConfig;commerce *CommerceConfig;live *LiveConfig;safety *SafetyConfig;ecosystemRegistry *EcosystemRegistryConfig;ecosystemShares *EcosystemShareConfig;mobilePush *MobilePushConfig}
func New(ctx context.Context,db *sql.DB,auth *gateway.Gateway)(*Handler,error){
 return newHandler(ctx,db,auth,nil)
}
func newHandler(ctx context.Context,db *sql.DB,auth *gateway.Gateway,c *CanonicalMediaConfig)(*Handler,error){
 if auth==nil||auth.App.ID!=AppID||auth.App.Origin!=Origin{return nil,ErrInvalid}
 if e:=Ready(ctx,db);e!=nil{return nil,e};if e:=auth.Ready(ctx);e!=nil{return nil,e};required,e:=canonicalRequired(ctx,db);if e!=nil{return nil,e};if required!=(c!=nil){return nil,ErrInvalid};return &Handler{db:db,auth:auth,canonical:c},nil
}
func reply(w http.ResponseWriter,n int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(n);_ =json.NewEncoder(w).Encode(v)}
func deny(w http.ResponseWriter,n int){reply(w,n,map[string]string{"error":http.StatusText(n)})}
func dbError(w http.ResponseWriter,e error){var p *pq.Error;if errors.Is(e,sql.ErrNoRows){deny(w,404)}else if errors.As(e,&p)&&p.Code=="23505"{deny(w,409)}else{deny(w,503)}}
func strict(w http.ResponseWriter,r *http.Request,v any)bool{
 if len(r.Header.Values("Content-Type"))!=1||len(r.Header.Values("Content-Encoding"))!=0{return false}
 t,params,e:=mime.ParseMediaType(r.Header.Get("Content-Type"))
 if e!=nil||t!="application/json"||(len(params)!=0&&(len(params)!=1||!strings.EqualFold(params["charset"],"utf-8")))||r.Header.Get("Content-Encoding")!=""{return false}
 r.Body=http.MaxBytesReader(w,r.Body,8192);raw,e:=io.ReadAll(r.Body);if e!=nil||!utf8.Valid(raw)||!uniqueJSONObject(raw){return false}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();return d.Decode(v)==nil&&d.Decode(&struct{}{})==io.EOF
}
const projection="handle,display_name,bio,classification,public,discoverable,status"
func scan(s interface{Scan(...any)error})(Profile,error){var p Profile;e:=s.Scan(&p.Handle,&p.DisplayName,&p.Bio,&p.Classification,&p.Public,&p.Discoverable,&p.Status);return p,e}
func(h *Handler)ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Frame-Options","DENY");w.Header().Set("X-Robots-Tag","noindex,nofollow");w.Header().Set("Permissions-Policy","camera=(), microphone=(), geolocation=(), payment=()")
 w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; media-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
 if h.live!=nil&&(r.URL.Path=="/account"||r.URL.Path=="/"||r.URL.Path=="/account.html"){w.Header().Set("Permissions-Policy","camera=(self), microphone=(self), geolocation=(), payment=()")}
 if r.Host!="shutterbud.420integrated.org"||(r.TLS==nil&&(len(r.Header.Values("X-Forwarded-Proto"))!=1||r.Header.Get("X-Forwarded-Proto")!="https"))||r.URL.RawPath!=""||r.URL.ForceQuery{deny(w,403);return}
 if r.URL.Path=="/api/v1/internal/ecosystem/search"||r.URL.Path=="/api/v1/internal/ecosystem/analytics"{h.serveEcosystemProjection(w,r);return}
 if strings.HasPrefix(r.URL.Path,"/api/v1/internal/ecosystem/share/"){ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel();h.serveExport(w,r,ctx);return}
 if r.URL.Path=="/api/v1/internal/sponsored-proof"{h.serveSponsoredProof(w,r);return}
 if r.URL.Path=="/api/v1/internal/reward-source"{h.serveRewardSource(w,r);return}
 if r.URL.Path=="/api/v1/internal/messenger-source"{h.serveMessengerSource(w,r);return}
 if r.URL.Path=="/api/v1/internal/notice-source"{h.serveNoticeSource(w,r);return}
 if r.URL.Path=="/api/v1/internal/mobile/push-authority"{h.serveMobilePushAuthority(w,r);return}
 if r.URL.Path=="/api/v1/mobile/push"{h.serveMobilePush(w,r);return}
 if strings.HasPrefix(r.URL.Path,gateway.APIPath){h.auth.ServeHTTP(w,r);return}
 if r.URL.RawQuery!=""&&r.URL.Path!="/api/v1/discover"&&!strings.HasPrefix(r.URL.Path,"/api/v1/publishing/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/visual/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/canonical-media/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/experience/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/messages")&&!strings.HasPrefix(r.URL.Path,"/api/v1/rewards")&&!strings.HasPrefix(r.URL.Path,"/api/v1/sponsored"){deny(w,400);return}
 if r.Method=="GET"||r.Method=="HEAD"{
  var file,typ string
  switch r.URL.Path{case "/","/account","/account.html":file="account.html";typ="text/html; charset=utf-8";case "/account.mjs":file="account.mjs";typ="text/javascript; charset=utf-8";case "/account.css":file="account.css";typ="text/css; charset=utf-8";case "/publishing.mjs":file="publishing.mjs";typ="text/javascript; charset=utf-8";case "/visual.mjs":file="visual.mjs";typ="text/javascript; charset=utf-8";case "/canonical.mjs":file="canonical.mjs";typ="text/javascript; charset=utf-8";case "/feed.mjs":file="feed.mjs";typ="text/javascript; charset=utf-8";case "/messenger.mjs":file="messenger.mjs";typ="text/javascript; charset=utf-8";case "/rewards.mjs":file="rewards.mjs";typ="text/javascript; charset=utf-8";case "/sponsored.mjs":file="sponsored.mjs";typ="text/javascript; charset=utf-8";case "/studio.mjs":file="studio.mjs";typ="text/javascript; charset=utf-8";case "/darkroom.mjs":file="darkroom.mjs";typ="text/javascript; charset=utf-8";case "/communities.mjs":file="communities.mjs";typ="text/javascript; charset=utf-8";case "/live.mjs":file="live.mjs";typ="text/javascript; charset=utf-8";case "/safety.mjs":file="safety.mjs";typ="text/javascript; charset=utf-8";case "/ecosystem.mjs":file="ecosystem.mjs";typ="text/javascript; charset=utf-8"}
  if file!=""{b,e:=assets.ReadFile(file);if e!=nil{deny(w,503);return};w.Header().Set("Content-Type",typ);if r.Method=="GET"{_,_=w.Write(b)};return}
 }
 if r.URL.Path!="/api/v1/me"&&r.URL.Path!="/api/v1/me/lifecycle"&&!strings.HasPrefix(r.URL.Path,"/api/v1/profiles/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/social/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/me/")&&r.URL.Path!="/api/v1/discover"&&!strings.HasPrefix(r.URL.Path,"/api/v1/publishing/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/visual/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/canonical-media/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/experience/")&&!strings.HasPrefix(r.URL.Path,"/api/v1/messages")&&!strings.HasPrefix(r.URL.Path,"/api/v1/rewards")&&!strings.HasPrefix(r.URL.Path,"/api/v1/sponsored")&&r.URL.Path!="/api/v1/studio"&&!strings.HasPrefix(r.URL.Path,"/api/v1/studio/")&&r.URL.Path!=darkroomPath&&!strings.HasPrefix(r.URL.Path,darkroomPath+"/")&&r.URL.Path!=communityPath&&!strings.HasPrefix(r.URL.Path,communityPath+"/")&&r.URL.Path!=livePath&&!strings.HasPrefix(r.URL.Path,livePath+"/")&&r.URL.Path!=safetyPath&&!strings.HasPrefix(r.URL.Path,safetyPath+"/")&&r.URL.Path!="/api/v1/ecosystem"&&!strings.HasPrefix(r.URL.Path,"/api/v1/ecosystem/"){deny(w,404);return}
 timeout:=12*time.Second;if strings.HasPrefix(r.URL.Path,"/api/v1/ecosystem"){timeout=30*time.Second};if strings.HasPrefix(r.URL.Path,safetyPath+"/"){timeout=40*time.Second};if r.URL.Path==livePath||strings.HasPrefix(r.URL.Path,livePath+"/"){timeout=80*time.Second};if r.URL.Path==communityPath+"/reward"{timeout=40*time.Second};if r.URL.Path==darkroomPath||strings.HasPrefix(r.URL.Path,darkroomPath+"/"){timeout=120*time.Second};if r.URL.Path=="/api/v1/studio"||strings.HasPrefix(r.URL.Path,"/api/v1/studio/"){timeout=40*time.Second};if strings.HasPrefix(r.URL.Path,"/api/v1/sponsored"){timeout=40*time.Second};if strings.HasPrefix(r.URL.Path,"/api/v1/rewards"){timeout=40*time.Second};if strings.HasPrefix(r.URL.Path,"/api/v1/messages"){timeout=35*time.Second};if h.canonical!=nil&&(strings.HasPrefix(r.URL.Path,"/api/v1/canonical-media/")||strings.HasPrefix(r.URL.Path,"/api/v1/publishing/")||strings.HasPrefix(r.URL.Path,"/api/v1/visual/")){timeout=90*time.Second};if r.Method=="POST"&&strings.HasPrefix(r.URL.Path,"/api/v1/visual/uploads/")&&strings.HasSuffix(r.URL.Path,"/finish"){if h.canonical==nil{timeout=35*time.Second}}
 if strings.HasPrefix(r.URL.Path,"/api/v1/visual/")&&strings.Contains(r.URL.Path,"/mobile/"){timeout=90*time.Second}
 ctx,cancel:=context.WithTimeout(r.Context(),timeout);defer cancel()
 subject,e:=h.auth.Current(ctx,r)
 if errors.Is(e,gateway.ErrNotAuthenticated){deny(w,401);return};if e!=nil||!subjectRE.MatchString(subject){deny(w,503);return}
 if r.URL.Path==safetyPath||strings.HasPrefix(r.URL.Path,safetyPath+"/"){h.serveSafety(w,r,ctx,subject);return}
 if (r.URL.Path!="/api/v1/me"||r.Method!="GET")&&r.URL.Path!="/api/v1/me/lifecycle"{var hidden bool;if e=h.db.QueryRowContext(ctx,"SELECT shutterbud.safety_hidden('account',$1)",subject).Scan(&hidden);e!=nil{dbError(w,e);return};if hidden{deny(w,403);return}}
 if r.URL.Path=="/api/v1/ecosystem"||strings.HasPrefix(r.URL.Path,"/api/v1/ecosystem/"){if r.Method!="GET"&&r.Header.Get("Origin")!=Origin{deny(w,401);return};if e:=active(ctx,h.db,subject);e!=nil{pubError(w,e);return};path:=strings.TrimPrefix(r.URL.Path,"/api/v1/");if path=="ecosystem/shares"||strings.HasPrefix(path,"ecosystem/reference/"){h.serveEcosystemShares(w,r,ctx,subject,path);return};h.serveRegistry(w,r,ctx,subject,path);return}
 if strings.HasPrefix(r.URL.Path,"/api/v1/messages"){h.serveMessages(w,r.WithContext(ctx),strings.TrimPrefix(r.URL.Path,"/api/v1/"));return}
 if r.URL.Path=="/api/v1/sponsored"||strings.HasPrefix(r.URL.Path,"/api/v1/sponsored/"){h.serveSponsored(w,r.WithContext(ctx),ctx,subject,strings.TrimPrefix(r.URL.Path,"/api/v1/"));return}
 if r.URL.Path=="/api/v1/studio"||strings.HasPrefix(r.URL.Path,"/api/v1/studio/"){h.serveStudio(w,r,ctx,subject);return}
 if r.URL.Path==darkroomPath||strings.HasPrefix(r.URL.Path,darkroomPath+"/"){_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(125*time.Second));if r.Method=="PUT"&&strings.HasSuffix(r.URL.Path,"/source"){_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(30*time.Second))};h.serveDarkroom(w,r,ctx,subject);return}
 if r.URL.Path==communityPath||strings.HasPrefix(r.URL.Path,communityPath+"/"){h.serveCommunity(w,r,ctx,subject);return}
 if r.URL.Path==livePath||strings.HasPrefix(r.URL.Path,livePath+"/"){if r.Method=="PUT"{_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(85*time.Second))};h.serveLive(w,r,ctx,subject);return}
 if h.serveRewards(w,r,ctx,subject){return}
 if h.serveExperience(w,r,ctx,subject){return}
 if h.serveCanonical(w,r,ctx,subject){return}
 if h.serveVisual(w,r,ctx,subject){return}
 if h.servePublishing(w,r,ctx,subject){return}
 if h.serveSocial(w,r,ctx,subject){return}
 switch{
 case r.URL.Path=="/api/v1/me"&&r.Method=="GET":
  p,e:=scan(h.db.QueryRowContext(ctx,"SELECT "+projection+" FROM shutterbud.profiles WHERE subject=$1",subject))
  if errors.Is(e,sql.ErrNoRows){reply(w,200,map[string]any{"profile":nil,"walletRequired":false});return};if e!=nil{dbError(w,e);return}
  if p.Status=="deleted"{deny(w,403);return};reply(w,200,map[string]any{"profile":p,"walletRequired":false})
 case r.URL.Path=="/api/v1/me"&&r.Method=="PUT":
  var v Input;if !strict(w,r,&v){deny(w,400);return};v,e=normalize(v);if e!=nil{deny(w,400);return}
  tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
  p,e:=scan(tx.QueryRowContext(ctx,`INSERT INTO shutterbud.profiles(subject,handle,display_name,bio,classification,public,discoverable) VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT(subject) DO UPDATE SET handle=EXCLUDED.handle,display_name=EXCLUDED.display_name,bio=EXCLUDED.bio,classification=EXCLUDED.classification,public=EXCLUDED.public,discoverable=EXCLUDED.discoverable,updated_at=clock_timestamp()
 WHERE shutterbud.profiles.status='active' RETURNING `+projection,subject,v.Handle,v.DisplayName,v.Bio,v.Classification,v.Public,v.Discoverable))
  if errors.Is(e,sql.ErrNoRows){deny(w,403);return};if e!=nil{dbError(w,e);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,p)
 case r.URL.Path=="/api/v1/me/lifecycle"&&r.Method=="POST":
  var v struct{Action string `json:"action"`};if !strict(w,r,&v){deny(w,400);return}
  var query string
  switch v.Action{
  case "deactivate":query="UPDATE shutterbud.profiles SET status='deactivated',public=false,discoverable=false,updated_at=clock_timestamp() WHERE subject=$1 AND status='active'"
  case "reactivate":query="UPDATE shutterbud.profiles SET status='active',public=false,discoverable=false,updated_at=clock_timestamp() WHERE subject=$1 AND status='deactivated'"
  case "delete":query="UPDATE shutterbud.profiles SET status='deleted',public=false,discoverable=false,display_name='',bio='',classification='personal',avatar=NULL,banner=NULL,updated_at=clock_timestamp() WHERE subject=$1 AND status IN ('active','deactivated')"
  default:deny(w,400);return}
  tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
  result,e:=tx.ExecContext(ctx,query,subject);if e!=nil{dbError(w,e);return};n,e:=result.RowsAffected();if e!=nil{deny(w,503);return};if n!=1{deny(w,403);return}
  if v.Action!="reactivate"{if _,e=tx.ExecContext(ctx,"DELETE FROM shutterbud.follows WHERE actor=$1 OR target=$1",subject);e!=nil{dbError(w,e);return}}
  if v.Action=="delete"{if _,e=tx.ExecContext(ctx,"DELETE FROM shutterbud.controls WHERE actor=$1 OR target=$1",subject);e!=nil{dbError(w,e);return}}
  if e=publicationLifecycle(ctx,tx,subject,v.Action);e!=nil{dbError(w,e);return}
  if e=visualLifecycle(ctx,tx,subject,v.Action);e!=nil{dbError(w,e);return}
  if v.Action!="reactivate"{if e=liveLifecycle(ctx,tx,subject);e!=nil{dbError(w,e);return}}
  if v.Action!="reactivate"{if e=ecosystemLifecycle(ctx,tx,subject);e!=nil{dbError(w,e);return}}
  if v.Action=="delete"{if e=safetyLifecycle(ctx,tx,subject);e!=nil{dbError(w,e);return}}
  if v.Action=="delete"{if e=communityLifecycle(ctx,tx,subject);e!=nil{dbError(w,e);return}}
  if v.Action=="delete"{if e=execPub(ctx,tx,"DELETE FROM shutterbud.darkroom_drafts WHERE owner=$1",subject);e!=nil{dbError(w,e);return}}
  if v.Action!="reactivate"{if e=execPub(ctx,tx,"UPDATE shutterbud.sponsored_opt_in SET enabled=false,revision=revision+1 WHERE subject=$1",subject);e!=nil{dbError(w,e);return};if e=execPub(ctx,tx,"DELETE FROM shutterbud.sponsored_observations WHERE subject=$1",subject);e!=nil{dbError(w,e);return}}
  if v.Action!="reactivate"{if e=execPub(ctx,tx,"UPDATE shutterbud.reward_consent SET enabled=false,revision=revision+1,changed_at=clock_timestamp() WHERE subject=$1",subject);e!=nil{dbError(w,e);return}}
  if v.Action!="reactivate"{if e=experienceLifecycle(ctx,tx,subject);e!=nil{dbError(w,e);return}}
  if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]bool{"updated":true})
 case strings.HasPrefix(r.URL.Path,"/api/v1/profiles/")&&r.Method=="GET":
  handle:=strings.TrimPrefix(r.URL.Path,"/api/v1/profiles/");if !handleRE.MatchString(handle){deny(w,404);return}
  // Private profiles are visible only to their owner and accepted followers.
  p,e:=scan(h.db.QueryRowContext(ctx,"SELECT "+projection+" FROM shutterbud.profiles WHERE handle=$1 AND shutterbud.can_view(subject,$2)",handle,subject));if e!=nil{dbError(w,e);return}
  reply(w,200,struct{Handle string `json:"handle"`;DisplayName string `json:"displayName"`;Bio string `json:"bio"`;Classification string `json:"classification"`}{p.Handle,p.DisplayName,p.Bio,p.Classification})
 default:deny(w,404)
 }
}