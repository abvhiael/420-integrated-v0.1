package shutterbud
import(
 "context"
 "crypto/rand"
 "database/sql"
 "encoding/csv"
 "fmt"
 "net/http"
 "strconv"
 "strings"
 "time"
)
func studioID()(string,error){var b [16]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e};b[6]=(b[6]&15)|64;b[8]=(b[8]&63)|128;return fmt.Sprintf("%x-%x-%x-%x-%x",b[:4],b[4:6],b[6:8],b[8:10],b[10:]),nil}
func studioCount(n int64)*int64{if n<5{return nil};return &n}
type StudioPerformance struct{ID,Kind,State,Audience,Sponsorship string;Revision int64;ScheduledAt,PublishedAt *time.Time;Likes,Comments,Views *int64}
type StudioEligibility struct{Publication,RootKind,State string;RequestedAt time.Time}
type StudioDashboard struct{
 Publications []StudioPerformance; Eligibility []StudioEligibility; Rewards []RewardHistory; Attention []SponsoredReward
 Followers,Following,EngagedAudience *int64
 Published,Drafts,Scheduled int64
 RewardAvailable,AttentionAvailable bool
 RewardNext,RewardNextKind string
}
func(h *Handler) studioDashboard(ctx context.Context,subject string,financial bool)(StudioDashboard,error){
 v:=StudioDashboard{Publications:[]StudioPerformance{},Eligibility:[]StudioEligibility{},Rewards:[]RewardHistory{},Attention:[]SponsoredReward{}}
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return v,e};defer tx.Rollback()
 if e=active(ctx,tx,subject);e!=nil{return v,e}
 var followers,following,audience int64
 e=tx.QueryRowContext(ctx,`SELECT
 (SELECT count(*) FROM shutterbud.follows f JOIN shutterbud.profiles p ON p.subject=f.actor AND p.status='active' WHERE f.target=$1 AND f.state='accepted' AND NOT shutterbud.blocked(f.actor,$1)),
 (SELECT count(*) FROM shutterbud.follows f JOIN shutterbud.profiles p ON p.subject=f.target AND p.status='active' WHERE f.actor=$1 AND f.state='accepted' AND NOT shutterbud.blocked(f.target,$1)),
 (SELECT count(DISTINCT a.actor) FROM (
 SELECT l.actor FROM shutterbud.post_likes l JOIN shutterbud.posts p ON p.id=l.post_id WHERE p.owner=$1 AND p.state='published' AND p.audience='public' AND p.sponsorship='' AND shutterbud.post_visible(p.id,l.actor)
 UNION SELECT c.actor FROM shutterbud.post_comments c JOIN shutterbud.posts p ON p.id=c.post_id WHERE p.owner=$1 AND p.state='published' AND p.audience='public' AND p.sponsorship='' AND shutterbud.post_visible(p.id,c.actor)
 UNION SELECT x.viewer FROM shutterbud.visual_views x JOIN shutterbud.visuals v ON v.id=x.visual_id WHERE v.owner=$1 AND v.state='published' AND v.audience='public' AND v.sponsorship='' AND shutterbud.visual_live(v.id,x.viewer)
 ) a WHERE a.actor<>$1),
 (SELECT count(*) FROM shutterbud.posts WHERE owner=$1 AND state='published')+(SELECT count(*) FROM shutterbud.visuals WHERE owner=$1 AND state='published' AND (expires_at IS NULL OR expires_at>clock_timestamp())),
 (SELECT count(*) FROM shutterbud.posts WHERE owner=$1 AND state='draft')+(SELECT count(*) FROM shutterbud.visuals WHERE owner=$1 AND state='draft'),
 (SELECT count(*) FROM shutterbud.posts WHERE owner=$1 AND state='scheduled')`,subject).Scan(&followers,&following,&audience,&v.Published,&v.Drafts,&v.Scheduled);if e!=nil{return v,e}
 v.Followers=studioCount(followers);v.Following=studioCount(following);v.EngagedAudience=studioCount(audience)
 rows,e:=tx.QueryContext(ctx,`SELECT id,kind,state,audience,sponsorship,revision,scheduled,published,likes,comments,views FROM (
 SELECT p.id::text id,'post' kind,p.state,p.audience,p.sponsorship,p.revision,p.scheduled_at scheduled,p.published_at published,p.created_at,
 (SELECT count(*) FROM shutterbud.post_likes l WHERE l.post_id=p.id AND l.actor<>$1 AND shutterbud.post_visible(p.id,l.actor)) likes,
 (SELECT count(DISTINCT c.actor) FROM shutterbud.post_comments c WHERE c.post_id=p.id AND c.actor<>$1 AND shutterbud.post_visible(p.id,c.actor)) comments,0::bigint views FROM shutterbud.posts p WHERE p.owner=$1 AND p.state<>'deleted'
 UNION ALL SELECT v.id::text,v.kind,v.state,v.audience,v.sponsorship,0::bigint,NULL::timestamptz,v.published_at,v.created_at,0::bigint,0::bigint,
 (SELECT count(*) FROM shutterbud.visual_views x WHERE x.visual_id=v.id AND x.viewer<>$1 AND shutterbud.visual_live(v.id,x.viewer)) FROM shutterbud.visuals v WHERE v.owner=$1 AND v.state<>'deleted') q ORDER BY created_at DESC,id LIMIT 100`,subject);if e!=nil{return v,e}
 for rows.Next(){var p StudioPerformance;var l,c,x int64;if e=rows.Scan(&p.ID,&p.Kind,&p.State,&p.Audience,&p.Sponsorship,&p.Revision,&p.ScheduledAt,&p.PublishedAt,&l,&c,&x);e!=nil{rows.Close();return v,e};if p.State=="published"&&p.Audience=="public"&&p.Sponsorship==""{if p.Kind=="post"{p.Likes=studioCount(l);p.Comments=studioCount(c)}else{p.Views=studioCount(x)}};v.Publications=append(v.Publications,p)};e=rows.Err();rows.Close();if e!=nil{return v,e}
 rows,e=tx.QueryContext(ctx,`SELECT r.publication_id::text,r.root_kind,r.requested_at,CASE WHEN c.enabled AND ((r.root_kind='post' AND EXISTS(SELECT 1 FROM shutterbud.posts p WHERE p.id=r.publication_id AND p.owner=$1 AND p.state='published' AND p.audience='public' AND p.sponsorship='' AND NOT shutterbud.safety_hidden('post',p.id::text) AND NOT shutterbud.safety_hidden('account',p.owner))) OR (r.root_kind='visual' AND EXISTS(SELECT 1 FROM shutterbud.visuals v WHERE v.id=r.publication_id AND v.owner=$1 AND v.kind='reel' AND v.state='published' AND v.audience='public' AND v.sponsorship='' AND NOT shutterbud.safety_hidden('visual',v.id::text) AND NOT shutterbud.safety_hidden('account',v.owner)))) THEN 'review-requested' ELSE 'no-current-eligibility' END FROM shutterbud.reward_requests r LEFT JOIN shutterbud.reward_consent c ON c.subject=r.subject WHERE r.subject=$1 ORDER BY r.requested_at DESC LIMIT 100`,subject);if e!=nil{return v,e}
 for rows.Next(){var x StudioEligibility;if e=rows.Scan(&x.Publication,&x.RootKind,&x.RequestedAt,&x.State);e!=nil{rows.Close();return v,e};v.Eligibility=append(v.Eligibility,x)};e=rows.Err();rows.Close();if e!=nil{return v,e};if e=tx.Commit();e!=nil{return v,e}
 if financial&&h.rewards!=nil{if history,e:=h.rewardHistory(ctx,subject,"00000000-0000-0000-0000-000000000000","",&v.RewardNext,&v.RewardNextKind);e==nil{v.Rewards=history;v.RewardAvailable=true}}
 if financial&&h.sponsored!=nil{c:=h.sponsored;if wallet,e:=c.wallet(ctx,subject);e==nil{if b,e:=c.snapshot(ctx,true);e==nil{if history,e:=c.history(ctx,b,wallet);e==nil&&c.chain.unchanged(ctx,b)==nil{v.Attention=history;v.AttentionAvailable=true}}}}
 return v,nil
}
func studioCSV(w http.ResponseWriter,v StudioDashboard){
 w.Header().Set("Content-Type","text/csv; charset=utf-8");w.Header().Set("Content-Disposition","attachment; filename=shutterbud-analytics.csv")
 c:=csv.NewWriter(w);_ =c.Write([]string{"publication_id","kind","state","audience","scheduled_utc","published_utc","likes","unique_commenters","visual_views","sponsored"})
 stamp:=func(t *time.Time)string{if t==nil{return ""};return t.UTC().Format(time.RFC3339)}
 count:=func(n *int64)string{if n==nil{return ""};return strconv.FormatInt(*n,10)}
 for _,p:=range v.Publications{_ =c.Write([]string{p.ID,p.Kind,p.State,p.Audience,stamp(p.ScheduledAt),stamp(p.PublishedAt),count(p.Likes),count(p.Comments),count(p.Views),strconv.FormatBool(p.Sponsorship!="")})};c.Flush()
}
func(h *Handler) serveStudio(w http.ResponseWriter,r *http.Request,ctx context.Context,subject string){
 if r.URL.RawQuery!=""{deny(w,400);return};if active(ctx,h.db,subject)!=nil{deny(w,403);return};path:=strings.TrimPrefix(r.URL.Path,"/api/v1/")
 if r.Method=="GET"&&(path=="studio"||path=="studio/export"){
  v,e:=h.studioDashboard(ctx,subject,path=="studio");if e!=nil{pubError(w,e);return};if path=="studio/export"{studioCSV(w,v);return};reply(w,200,v);return
 }
 if path=="studio/schedule"&&r.Method=="POST"{var c pubCommand;if !strict(w,r,&c)||(c.Action!="schedule"&&c.Action!="unschedule"&&c.Action!="publish"){deny(w,400);return};if e:=applyPublication(ctx,h.db,subject,c,h.canonical);e!=nil{pubError(w,e);return};reply(w,200,map[string]bool{"updated":true});return}
 if path=="studio/disclosure"&&r.Method=="POST"{
  var in struct{ID,Kind,Label string};if !strict(w,r,&in)||!subjectRE.MatchString(in.ID)||!studioText(in.Label,100,false)||(in.Kind!="post"&&in.Kind!="visual"){deny(w,400);return}
  table:="posts";if in.Kind=="visual"{table="visuals"};tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
  if active(ctx,tx,subject)!=nil{deny(w,403);return};res,e:=tx.ExecContext(ctx,"UPDATE shutterbud."+table+" SET sponsorship=$1 WHERE id=$2 AND owner=$3 AND state='draft' AND sponsorship=''",in.Label,in.ID,subject)
  if e!=nil{dbError(w,e);return};n,e:=res.RowsAffected();if e!=nil||n!=1{deny(w,403);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]bool{"updated":true});return
 }
 if strings.HasPrefix(path,"studio/premium-image/"){id:=strings.TrimPrefix(path,"studio/premium-image/");if !subjectRE.MatchString(id){deny(w,404);return}
  if r.Method=="GET"||r.Method=="HEAD"{if _,e:=h.premiumBody(ctx,subject,id);e!=nil{if e==errDenied{deny(w,403)}else{deny(w,503)};return};var b []byte;if e:=h.db.QueryRowContext(ctx,"SELECT image FROM shutterbud.studio_premium WHERE id=$1 AND enabled",id).Scan(&b);e!=nil||len(b)==0{deny(w,404);return};w.Header().Set("Content-Type","image/png");if r.Method=="GET"{_,_=w.Write(b)};return}
  if r.Method!="PUT"{deny(w,405);return};var own bool;if e:=h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.studio_premium x JOIN shutterbud.studio_offers o ON o.id=x.offer_id WHERE x.id=$1 AND o.creator=$2 AND x.enabled)",id,subject).Scan(&own);e!=nil||!own{deny(w,403);return}
  r.Body=http.MaxBytesReader(w,r.Body,maxImage);if e:=h.scanIncoming(ctx,r);e!=nil{pubError(w,e);return};b,e:=normalizeImage(r);if e!=nil{deny(w,400);return};tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
  if active(ctx,tx,subject)!=nil{deny(w,403);return};var used int64;if e=tx.QueryRowContext(ctx,"SELECT COALESCE(sum(octet_length(x.image)),0) FROM shutterbud.studio_premium x JOIN shutterbud.studio_offers o ON o.id=x.offer_id WHERE o.creator=$1 AND x.id<>$2",subject,id).Scan(&used);e!=nil{dbError(w,e);return};if used+int64(len(b))>104857600{deny(w,403);return}
  res,e:=tx.ExecContext(ctx,"UPDATE shutterbud.studio_premium SET image=$1 WHERE id=$2 AND enabled AND offer_id IN (SELECT id FROM shutterbud.studio_offers WHERE creator=$3)",b,id,subject);if e!=nil{dbError(w,e);return};n,_:=res.RowsAffected();if n!=1{deny(w,403);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]bool{"updated":true});return
 }
 h.serveCommerce(w,r.WithContext(ctx),path,subject)
}
