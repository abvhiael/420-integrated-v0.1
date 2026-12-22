package smokesignals

import(
 "context"
 "database/sql"
 _ "embed"
 "net/http"
 "time"
)
//go:embed studio.sql
var studioSchema string

// Only aggregated counts, never viewers, follower identities, IP addresses,
// demographic inference or private bookmark counts. Small cohorts withheld.
func studioCount(n int64)*int64{if n<5{return nil};return &n}
type StudioPerformance struct{
 ID,State,Audience string
 Revision int64
 ScheduledAt,PublishedAt *time.Time
 Likes,Reposts,Replies,Quotes *int64
}
type StudioEligibility struct{Publication string;RequestedAt time.Time;State string}
type StudioDashboard struct{
 Publications []StudioPerformance
 Eligibility []StudioEligibility
 Followers,Following,EngagedAudience *int64
 Published,Drafts,Scheduled int64
 Rewards []RewardHistory
 RewardAvailable bool
}
func(h *Handler) studioDashboard(ctx context.Context,subject string)(StudioDashboard,error){
 v:=StudioDashboard{Publications:[]StudioPerformance{},Eligibility:[]StudioEligibility{},Rewards:[]RewardHistory{}}
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return v,e};defer tx.Rollback()
 var followers,following,audience int64
 e=tx.QueryRowContext(ctx,`SELECT
 (SELECT count(*) FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles p ON p.subject=f.follower AND p.status='active' WHERE f.author=$1 AND NOT smoke_signals.is_blocked(f.follower,$1)),
 (SELECT count(*) FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles p ON p.subject=f.author AND p.status='active' WHERE f.follower=$1 AND NOT smoke_signals.is_blocked(f.author,$1)),
 (SELECT count(DISTINCT e.actor) FROM smoke_signals.engagement e JOIN smoke_signals.publications p ON p.id=e.publication_id JOIN smoke_signals.profiles a ON a.subject=e.actor AND a.status='active' WHERE p.author=$1 AND p.state='published' AND p.audience='public' AND e.actor<>$1 AND e.kind IN ('like','repost') AND smoke_signals.can_view_published(p.id,e.actor)),
 count(*) FILTER (WHERE state='published'),count(*) FILTER (WHERE state='draft'),count(*) FILTER (WHERE state='scheduled')
 FROM smoke_signals.publications WHERE author=$1`,subject).Scan(&followers,&following,&audience,&v.Published,&v.Drafts,&v.Scheduled);if e!=nil{return v,e}
 v.Followers=studioCount(followers);v.Following=studioCount(following);v.EngagedAudience=studioCount(audience)
 rows,e:=tx.QueryContext(ctx,`SELECT p.id::text,p.state,p.audience,p.revision,p.scheduled_at,p.published_at,
 (SELECT count(*) FROM smoke_signals.engagement e JOIN smoke_signals.profiles a ON a.subject=e.actor AND a.status='active' WHERE e.publication_id=p.id AND e.kind='like' AND e.actor<>$1 AND smoke_signals.can_view_published(p.id,e.actor)),
 (SELECT count(*) FROM smoke_signals.engagement e JOIN smoke_signals.profiles a ON a.subject=e.actor AND a.status='active' WHERE e.publication_id=p.id AND e.kind='repost' AND e.actor<>$1 AND smoke_signals.can_view_published(p.id,e.actor)),
 (SELECT count(DISTINCT r.author) FROM smoke_signals.publications r WHERE r.parent_id=p.id AND r.author<>$1 AND r.audience='public' AND smoke_signals.can_view_published(r.id,$1)),
 (SELECT count(DISTINCT r.author) FROM smoke_signals.publications r WHERE r.quote_id=p.id AND r.author<>$1 AND r.audience='public' AND smoke_signals.can_view_published(r.id,$1))
 FROM smoke_signals.publications p WHERE p.author=$1 AND p.state<>'deleted' ORDER BY p.updated_at DESC,p.id LIMIT 100`,subject);if e!=nil{return v,e}
 for rows.Next(){var p StudioPerformance;var l,r,c,q int64;if e=rows.Scan(&p.ID,&p.State,&p.Audience,&p.Revision,&p.ScheduledAt,&p.PublishedAt,&l,&r,&c,&q);e!=nil{rows.Close();return v,e};if p.Audience=="public"&&p.State=="published"{p.Likes=studioCount(l);p.Reposts=studioCount(r);p.Replies=studioCount(c);p.Quotes=studioCount(q)};v.Publications=append(v.Publications,p)}
 if e=rows.Err();e!=nil{rows.Close();return v,e};rows.Close()
 rows,e=tx.QueryContext(ctx,`SELECT r.publication_id::text,r.requested_at,CASE WHEN p.state='published' AND p.audience='public' AND c.enabled THEN 'review-requested' ELSE 'no-current-eligibility' END FROM smoke_signals.reward_requests r JOIN smoke_signals.publications p ON p.id=r.publication_id LEFT JOIN smoke_signals.reward_consent c ON c.subject=r.subject WHERE r.subject=$1 ORDER BY r.requested_at DESC LIMIT 100`,subject);if e!=nil{return v,e}
 for rows.Next(){var p StudioEligibility;if e=rows.Scan(&p.Publication,&p.RequestedAt,&p.State);e!=nil{rows.Close();return v,e};v.Eligibility=append(v.Eligibility,p)};e=rows.Err();rows.Close();if e!=nil{return v,e};if e=tx.Commit();e!=nil{return v,e}
 if h.rewards!=nil{if history,e:=h.rewardHistory(ctx,subject);e==nil{v.Rewards=history;v.RewardAvailable=true}}
 return v,nil
}
func(h *Handler) serveStudio(w http.ResponseWriter,r *http.Request,path string){
 if r.URL.RawQuery!=""{deny(w,400);return};ctx:=r.Context();subject,e:=h.auth.Current(ctx,r);if e!=nil{deny(w,401);return};if activeNoticeSubject(ctx,h.db,subject)!=nil{deny(w,403);return}
 if r.Method=="GET"&&(path=="studio"||path=="studio/export"){
  v,e:=h.studioDashboard(ctx,subject);if e!=nil{deny(w,503);return}
  if path=="studio/export"{
   // Export only analytics and creator-owned publication metadata. No wallet,
   // transaction hashes, audience keys or private identity joins.
   w.Header().Set("Content-Disposition","attachment; filename=smokesignals-analytics.json")
   reply(w,200,map[string]any{"publications":v.Publications,"followers":v.Followers,"following":v.Following,"engagedAudience":v.EngagedAudience,"published":v.Published,"drafts":v.Drafts,"scheduled":v.Scheduled,"smallCountsSuppressed":true});return
  }
  reply(w,200,v);return
 }
 if path=="studio/schedule"&&r.Method=="POST"{
  var in SignalCommand;if !strictSignal(r,&in)||(in.Action!="schedule"&&in.Action!="unschedule"&&in.Action!="publish"){deny(w,400);return};v,e:=h.ApplySignal(ctx,subject,in);if e!=nil{signalError(w,e);return};reply(w,200,v);return
 }
 h.serveCommerce(w,r,path,subject)
}

func StudioReady(ctx context.Context,db *sql.DB)error{
 columns:=map[string][]string{
  "studio_business":{"subject","merchant","label","enabled"},
  "studio_offers":{"id","creator","kind","title","price","days","enabled"},
  "studio_premium":{"id","offer_id","title","body","enabled","created_at"},
  "studio_orders":{"id","offer_id","buyer","seller","payer","payee","merchant","amount","term_days","created_at","expires_at","refund_until","cancelled"},
  "studio_collaborations":{"id","sponsor","creator","campaign","kind","state","created_at"},
 }
 for table,cols:=range columns{
  var read,insert,del,trunc bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","smoke_signals."+table).Scan(&read,&insert,&del,&trunc)
  if e!=nil{return e};if !read||!insert||del||trunc{return ErrInvalid}
  for _,col:=range cols{var allowed bool;e=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","smoke_signals."+table,col).Scan(&allowed);if e!=nil{return e}
   want:=(table=="studio_business"&&(col=="label"||col=="enabled"))||(table=="studio_offers"&&(col=="title"||col=="enabled"))||(table=="studio_premium"&&(col=="title"||col=="body"||col=="enabled"))||(table=="studio_orders"&&col=="cancelled")||(table=="studio_collaborations"&&col=="state")
   if allowed!=want{return ErrInvalid}
  }
 };return nil
}
