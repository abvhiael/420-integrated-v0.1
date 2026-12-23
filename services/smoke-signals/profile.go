package smokesignals

import (
 "bytes"
 "context"
 "database/sql"
 _ "embed"
 "encoding/json"
 "errors"
 "image"
 "image/png"
 _ "image/jpeg"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "unicode"
 "unicode/utf8"
 "github.com/lib/pq"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)
const Origin="https://smokesignals.420integrated.org"
const AppID="smoke-signals"
const maxMedia=2097152
//go:embed schema.sql
var schema string
var handleRE=regexp.MustCompile("^[a-z0-9_]{3,30}$")
var subjectRE=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
var ErrInvalid=errors.New("invalid profile")
type Profile struct {
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Bio string `json:"bio"`
 Website string `json:"website"`
 Public bool `json:"public"`
 Status string `json:"status"`
 Avatar bool `json:"avatar"`
 Banner bool `json:"banner"`
}
type Input struct {
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Bio string `json:"bio"`
 Website string `json:"website"`
 Public bool `json:"public"`
}
func cleanText(s string,max int,allowNL bool)bool{
 if !utf8.ValidString(s)||utf8.RuneCountInString(s)>max{return false}
 for _,r:=range s{if (unicode.IsControl(r)&&!(allowNL&&r=='\n'))||unicode.Is(unicode.Cf,r){return false}}
 return true
}
func normalize(in Input)(Input,error){
 in.Handle=strings.ToLower(strings.TrimSpace(in.Handle));in.DisplayName=strings.TrimSpace(in.DisplayName);in.Website=strings.TrimSpace(in.Website)
 if reservedSafetyHandle(in.Handle)||!handleRE.MatchString(in.Handle)||in.DisplayName==""||!cleanText(in.DisplayName,80,false)||!cleanText(in.Bio,500,true)||!cleanText(in.Website,512,false){return in,ErrInvalid}
 if in.Website!=""{u,e:=url.Parse(in.Website);if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.Opaque!=""||strings.ContainsAny(in.Website,"\\ \t\r\n"){return in,ErrInvalid}}
 return in,nil
}
func Migrate(ctx context.Context,db *sql.DB)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420003003)");e!=nil{return e}
 if _,e=tx.ExecContext(ctx,schema);e!=nil{return e};if _,e=tx.ExecContext(ctx,publishingSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,socialSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,feedSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,richSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,notificationSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,messageSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,rewardSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,sponsoredSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,studioSchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,communitySchema);e!=nil{return e};if _,e=tx.ExecContext(ctx,moderationSchema);e!=nil{return e};return tx.Commit()
}
func Ready(ctx context.Context,db *sql.DB)error{
 var ok bool
 e:=db.QueryRowContext(ctx,`SELECT has_schema_privilege(current_user,'smoke_signals','USAGE') AND has_table_privilege(current_user,'smoke_signals.profiles','SELECT') AND has_table_privilege(current_user,'smoke_signals.profiles','INSERT') AND has_column_privilege(current_user,'smoke_signals.profiles','status','UPDATE') AND has_column_privilege(current_user,'smoke_signals.profiles','avatar','UPDATE') AND NOT has_column_privilege(current_user,'smoke_signals.profiles','subject','UPDATE') AND NOT has_table_privilege(current_user,'smoke_signals.profiles','DELETE') AND NOT has_table_privilege(current_user,'smoke_signals.profiles','TRUNCATE') AND NOT has_schema_privilege(current_user,'smoke_signals','CREATE')`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrInvalid};return nil
}
// Suspension is an operator action, not an account endpoint. Deleted rows are terminal.
func Suspend(ctx context.Context,operator *sql.DB,handle string)error{
 if !handleRE.MatchString(handle){return ErrInvalid}
 r,e:=operator.ExecContext(ctx,"UPDATE smoke_signals.profiles SET status='suspended',public=false,updated_at=clock_timestamp() WHERE handle=$1 AND status IN ('active','deactivated')",handle)
 if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return sql.ErrNoRows};return nil
}
type Handler struct{ db *sql.DB; auth *gateway.Gateway; canonical *CanonicalMediaConfig; noticeDelivery *NoticeDeliveryConfig; mobilePush *MobilePushConfig; messenger *MessengerConfig; rewards *RewardConfig; sponsored *SponsoredConfig; commerce *CommerceConfig; communitySources map[string]CommunitySource; communityClient *http.Client; safetyAuthority SafetyAuthorityReader; ecosystemProjection *EcosystemProjectionConfig; ecosystemRegistry *EcosystemRegistryConfig }
func New(db *sql.DB,auth *gateway.Gateway)(*Handler,error){
 if db==nil||auth==nil||auth.App.ID!=AppID||auth.App.Origin!=Origin{return nil,ErrInvalid};return &Handler{db:db,auth:auth},nil
}
const projection="handle,display_name,bio,website,public,status,avatar IS NOT NULL,banner IS NOT NULL"
type scanner interface{Scan(...any)error}
func scan(s scanner)(Profile,error){var p Profile;e:=s.Scan(&p.Handle,&p.DisplayName,&p.Bio,&p.Website,&p.Public,&p.Status,&p.Avatar,&p.Banner);return p,e}
func reply(w http.ResponseWriter,n int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(n);_ =json.NewEncoder(w).Encode(v)}
func deny(w http.ResponseWriter,n int){reply(w,n,map[string]string{"error":http.StatusText(n)})}
func dbError(w http.ResponseWriter,e error){var p *pq.Error;if errors.Is(e,sql.ErrNoRows){deny(w,404)}else if errors.As(e,&p)&&p.Code=="23505"{deny(w,409)}else{deny(w,503)}}
func strict(r *http.Request,out any)bool{
 if r.Header.Get("Content-Type")!="application/json"||r.Header.Get("Content-Encoding")!=""{return false}
 b,e:=io.ReadAll(io.LimitReader(r.Body,8193));if e!=nil||len(b)>8192{return false}
 d:=json.NewDecoder(bytes.NewReader(b));first,e:=d.Token();if e!=nil||first!=json.Delim('{'){return false}
 keys:=map[string]bool{};for d.More(){k,e:=d.Token();s,ok:=k.(string);if e!=nil||!ok{return false};s=strings.ToLower(s);if keys[s]{return false};keys[s]=true;var v json.RawMessage;if d.Decode(&v)!=nil{return false}}
 last,e:=d.Token();if e!=nil||last!=json.Delim('}')||d.Decode(new(any))!=io.EOF{return false}
 d=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();return d.Decode(out)==nil&&d.Decode(new(any))==io.EOF
}
func normalizeMedia(r *http.Request)([]byte,error){
 typ:=r.Header.Get("Content-Type");if (typ!="image/png"&&typ!="image/jpeg")||r.Header.Get("Content-Encoding")!=""{return nil,ErrInvalid}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,maxMedia+1));if e!=nil||len(raw)>maxMedia{return nil,ErrInvalid}
 cfg,format,e:=image.DecodeConfig(bytes.NewReader(raw));if e!=nil||("image/"+format)!=typ||cfg.Width<1||cfg.Height<1||cfg.Width>1600||cfg.Height>1600||cfg.Width*cfg.Height>1600000{return nil,ErrInvalid}
 im,_,e:=image.Decode(bytes.NewReader(raw));if e!=nil{return nil,ErrInvalid}
 var out bytes.Buffer;if png.Encode(&out,im)!=nil||out.Len()>maxMedia{return nil,ErrInvalid};return out.Bytes(),nil
}
func (h *Handler) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("Content-Security-Policy","default-src 'none'; frame-ancestors 'none'")
 if r.Host!="smokesignals.420integrated.org"||r.TLS==nil&&(len(r.Header.Values("X-Forwarded-Proto"))!=1||r.Header.Get("X-Forwarded-Proto")!="https")||r.URL.RawPath!=""||r.URL.ForceQuery{deny(w,403);return}
 if strings.HasPrefix(r.URL.Path,gateway.APIPath){h.auth.ServeHTTP(w,r);return}
 ctx:=r.Context();path:=strings.TrimPrefix(r.URL.Path,"/api/v1/")
 if path==r.URL.Path{deny(w,404);return}
 if strings.HasPrefix(path,"internal/ecosystem/"){h.serveEcosystemProjection(w,r,path);return}
 if path=="ecosystem"||strings.HasPrefix(path,"ecosystem/"){h.serveEcosystem(w,r,path);return}
 if path=="mobile/push"{h.serveMobilePush(w,r);return}
 if path=="internal/mobile/push-authority"{h.serveMobilePushAuthority(w,r);return}
 if path=="safety"||strings.HasPrefix(path,"safety/"){h.serveSafety(w,r,path);return}
 // Restrictions are checked before any authenticated application mutation.
 // Identity logout and account deletion remain independently available.
 if r.Method!="GET"&&r.Method!="HEAD"&&!strings.HasPrefix(path,"internal/")&&path!="me/lifecycle"&&path!="studio/cancel"&&path!="studio/disable-offer"&&path!="studio/withdraw-premium"&&path!="studio/disable-business"&&path!="sponsored/consent"&&path!="signals"&&path!="social/commands"{
  actor,e:=h.viewer(r);if e!=nil{deny(w,503);return}
  if actor!=""{var blocked bool;if e=h.db.QueryRowContext(ctx,"SELECT smoke_signals.safety_restricted($1)",actor).Scan(&blocked);e!=nil{deny(w,503);return};if blocked{deny(w,403);return}}
 }
 if path=="communities"||strings.HasPrefix(path,"communities/"){h.serveCommunities(w,r,path);return}
 if path=="studio"||strings.HasPrefix(path,"studio/"){h.serveStudio(w,r,path);return}
 if path=="internal/sponsored-proof"{h.serveSponsoredProof(w,r);return}
 if path=="sponsored"||strings.HasPrefix(path,"sponsored/"){h.serveSponsored(w,r,path);return}
 if path=="internal/reward-source"{h.serveRewardSource(w,r);return}
 if path=="rewards"||strings.HasPrefix(path,"rewards/"){h.serveRewards(w,r,path);return}
 if path=="internal/messenger-source"{h.serveMessengerSource(w,r);return}
 if path=="messages"||strings.HasPrefix(path,"messages/"){h.serveMessages(w,r,path);return}
 if path=="internal/notification-source"{h.serveNotificationSource(w,r);return}
 if path=="notifications"||strings.HasPrefix(path,"notifications/"){h.serveNotifications(w,r,path);return}
 if strings.HasPrefix(path,"canonical-media/"){h.serveCanonicalMedia(w,r,path);return}
 if strings.HasPrefix(path,"rich/"){h.serveRich(w,r,path);return}
 if strings.HasPrefix(path,"feed/"){h.serveFeed(w,r,path);return}
 if strings.HasPrefix(path,"social/"){h.serveSocial(w,r,path);return}
 if path=="signals"||strings.HasPrefix(path,"signals/")||path=="me/signals"{h.serveSignals(w,r,path);return}
 if r.Method=="GET"&&path=="profiles"{
  q:=strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")));if len(q)>30||q!=""&&!regexp.MustCompile("^[a-z0-9_]+$").MatchString(q)||len(r.URL.Query())>1||len(r.URL.Query()["q"])>1{deny(w,400);return}
  viewer,e:=h.viewer(r);if e!=nil{deny(w,503);return}
  rows,e:=h.db.QueryContext(ctx,"SELECT "+projection+" FROM smoke_signals.profiles WHERE public AND status='active' AND smoke_signals.safety_visible('account',subject,$2) AND left(handle,length($1))=$1 AND NOT smoke_signals.is_blocked(subject,$2) AND NOT EXISTS(SELECT 1 FROM smoke_signals.mutes m WHERE m.actor=$2 AND m.target=subject) ORDER BY handle LIMIT 50",q,viewer);if e!=nil{dbError(w,e);return};defer rows.Close()
  result:=[]Profile{};for rows.Next(){p,e:=scan(rows);if e!=nil{dbError(w,e);return};result=append(result,p)};if rows.Err()!=nil{deny(w,503);return};reply(w,200,result);return
 }
 if r.URL.RawQuery!=""{deny(w,400);return}
 if r.Method=="GET"&&strings.HasPrefix(path,"profiles/"){
  parts:=strings.Split(path,"/");if len(parts)<2||len(parts)>3||!handleRE.MatchString(parts[1]){deny(w,404);return}
  if len(parts)==2{viewer,e:=h.viewer(r);if e!=nil{deny(w,503);return};p,e:=scan(h.db.QueryRowContext(ctx,"SELECT "+projection+" FROM smoke_signals.profiles WHERE handle=$1 AND smoke_signals.can_view_profile(subject,$2)",parts[1],viewer));if e!=nil{dbError(w,e);return};reply(w,200,p);return}
  h.media(w,r,parts[1],parts[2],false);return
 }
 if !strings.HasPrefix(path,"me"){deny(w,404);return}
 subject,e:=h.auth.Current(ctx,r);if errors.Is(e,gateway.ErrNotAuthenticated){deny(w,401);return};if e!=nil||!subjectRE.MatchString(subject){deny(w,503);return}
 switch {
 case path=="me"&&r.Method=="GET":
  p,e:=scan(h.db.QueryRowContext(ctx,"SELECT "+projection+" FROM smoke_signals.profiles WHERE subject=$1",subject));if errors.Is(e,sql.ErrNoRows){reply(w,200,map[string]any{"profile":nil,"walletRequired":false});return};if e!=nil{dbError(w,e);return};if p.Status=="deleted"||p.Status=="suspended"{deny(w,403);return};reply(w,200,map[string]any{"profile":p,"walletRequired":false})
 case path=="me"&&r.Method=="PUT":
  var in Input;if !strict(r,&in){deny(w,400);return};in,e=normalize(in);if e!=nil{deny(w,400);return}
  p,e:=scan(h.db.QueryRowContext(ctx,`INSERT INTO smoke_signals.profiles(subject,handle,display_name,bio,website,public) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(subject) DO UPDATE SET handle=EXCLUDED.handle,display_name=EXCLUDED.display_name,bio=EXCLUDED.bio,website=EXCLUDED.website,public=EXCLUDED.public,updated_at=clock_timestamp()
 WHERE smoke_signals.profiles.status='active' RETURNING `+projection,subject,in.Handle,in.DisplayName,in.Bio,in.Website,in.Public))
  if errors.Is(e,sql.ErrNoRows){deny(w,403);return};if e!=nil{dbError(w,e);return};reply(w,200,p)
 case path=="me/lifecycle"&&r.Method=="POST":
  var in struct{Action string `json:"action"`};if !strict(r,&in){deny(w,400);return}
  var query string
  switch in.Action{case "deactivate":query="UPDATE smoke_signals.profiles SET status='deactivated',public=false,updated_at=clock_timestamp() WHERE subject=$1 AND status='active'"
  case "reactivate":query="UPDATE smoke_signals.profiles SET status='active',public=false,updated_at=clock_timestamp() WHERE subject=$1 AND status='deactivated'"
  case "delete":query="UPDATE smoke_signals.profiles SET status='deleted',public=false,display_name='',bio='',website='',avatar=NULL,banner=NULL,updated_at=clock_timestamp() WHERE subject=$1 AND status IN ('active','deactivated')"
  default:deny(w,400);return}
  result,e:=h.db.ExecContext(ctx,query,subject);if e!=nil{dbError(w,e);return};n,e:=result.RowsAffected();if e!=nil{deny(w,503);return};if n!=1{deny(w,403);return};reply(w,200,map[string]bool{"updated":true})
 case (path=="me/avatar"||path=="me/banner")&&r.Method=="PUT":
  kind:=strings.TrimPrefix(path,"me/");data,e:=normalizeMedia(r);if e!=nil{deny(w,400);return}
  result,e:=h.db.ExecContext(ctx,"UPDATE smoke_signals.profiles SET "+kind+"=$2,updated_at=clock_timestamp() WHERE subject=$1 AND status='active'",subject,data);if e!=nil{dbError(w,e);return};n,e:=result.RowsAffected();if e!=nil||n!=1{deny(w,403);return};reply(w,200,map[string]bool{"uploaded":true})
 case (path=="me/avatar"||path=="me/banner")&&r.Method=="GET":h.media(w,r,subject,strings.TrimPrefix(path,"me/"),true)
 default:deny(w,404)
 }
}
func(h *Handler) media(w http.ResponseWriter,r *http.Request,key,kind string,owner bool){
 if kind!="avatar"&&kind!="banner"{deny(w,404);return}
 where:="handle=$1 AND smoke_signals.can_view_profile(subject,$2)";args:=[]any{key};if owner{where="subject=$1 AND status='active'"}else{viewer,e:=h.viewer(r);if e!=nil{deny(w,503);return};args=append(args,viewer)}
 var data []byte;e:=h.db.QueryRowContext(r.Context(),"SELECT "+kind+" FROM smoke_signals.profiles WHERE "+where,args...).Scan(&data);if e!=nil||len(data)==0{if e!=nil&&!errors.Is(e,sql.ErrNoRows){dbError(w,e)}else{deny(w,404)};return}
 w.Header().Set("Content-Type","image/png");w.WriteHeader(200);_,_=w.Write(data)
}

// Reserved platform service names may be issued only by an independent operator.
func reservedSafetyHandle(h string)bool{switch h{case "smokesignals","smoke_signals","smokesignals_support","smokesignals_admin","smokesignals_moderation","admin","moderator","support","420identity","420id","420trust","420reputation","420pay":return true};return false}
