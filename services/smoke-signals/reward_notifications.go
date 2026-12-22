package smokesignals
import(
 "context"
 "database/sql"
 "errors"
 notify "github.com/420integrated/420-integrated/notifications/runtime"
)
func rewardNoticePreferences(ctx context.Context,db *sql.DB,subject string)(map[string]bool,error){
 out:=map[string]bool{"email":false,"push":false};rows,e:=db.QueryContext(ctx,"SELECT channel FROM smoke_signals.reward_notice_preferences WHERE subject=$1",subject);if e!=nil{return nil,e};defer rows.Close()
 for rows.Next(){var c string;if e=rows.Scan(&c);e!=nil{return nil,e};out[c]=true};return out,rows.Err()
}
func setRewardNoticePreference(ctx context.Context,db *sql.DB,subject,channel string,enabled bool)error{
 if channel!="email"&&channel!="push"{return ErrInvalid}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return e};status,e:=lockAuthor(ctx,tx,subject);if e!=nil||status!="active"{return ErrSignalForbidden}
 if enabled{_,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.reward_notice_preferences(subject,channel) VALUES($1,$2) ON CONFLICT DO NOTHING",subject,channel)}else{
  _,e=tx.ExecContext(ctx,"DELETE FROM smoke_signals.reward_notice_preferences WHERE subject=$1 AND channel=$2",subject,channel)
  if e==nil{_,e=tx.ExecContext(ctx,"UPDATE smoke_signals.reward_notice_delivery d SET status='suppressed' FROM smoke_signals.reward_notice_events n WHERE n.id=d.event_id AND n.subject=$1 AND d.channel=$2 AND d.status='pending'",subject,channel)}
 }
 if e!=nil{return e};return tx.Commit()
}
// The caller supplies a freshly verified finalized snapshot, never browser
// input. The durable event is deduplicated by canonical reward/state/tx.
func(h *Handler) captureRewardNotices(ctx context.Context,subject string,history []RewardHistory)error{
 if h.noticeDelivery==nil{return nil}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return e};status,e:=lockAuthor(ctx,tx,subject);if e!=nil||status!="active"{return ErrSignalForbidden}
 for _,v:=range history{
  hash:=v.AccrualTx;if v.State=="paid"{hash=v.PaymentTx}
  if !rewardHash.MatchString(v.RewardID)||!rewardHash.MatchString(hash)||(v.State!="reserved"&&v.State!="paid"){return ErrInvalid}
  // Existing events never create new delivery rows merely by re-enabling a preference.
  _,e=tx.ExecContext(ctx,`WITH inserted AS(
    INSERT INTO smoke_signals.reward_notice_events(subject,reward_id,state,tx_hash) VALUES($1,$2,$3,$4)
    ON CONFLICT(subject,reward_id,state,tx_hash) DO NOTHING RETURNING id)
    INSERT INTO smoke_signals.reward_notice_delivery(event_id,channel)
    SELECT inserted.id,p.channel FROM inserted CROSS JOIN smoke_signals.reward_notice_preferences p WHERE p.subject=$1`,subject,v.RewardID,v.State,hash);if e!=nil{return e}
 }
 return tx.Commit()
}
func(h *Handler) rewardNoticeApproval(ctx context.Context,q notify.SmokeNoticeRequest)(notify.SmokeNoticeApproval,error){
 a:=notify.SmokeNoticeApproval{Request:q};if h.rewards==nil||!q.Valid(){return a,nil}
 var subject,id,state,hash string
 e:=h.db.QueryRowContext(ctx,`SELECT n.subject,n.reward_id,n.state,n.tx_hash
 FROM smoke_signals.reward_notice_events n JOIN smoke_signals.reward_notice_delivery d ON d.event_id=n.id
 JOIN smoke_signals.profiles p ON p.subject=n.subject
 WHERE n.id=$1 AND d.channel=$2 AND d.status='pending' AND d.attempts<6 AND p.status='active'
 AND n.created_at>=clock_timestamp()-interval '24 hours'
 AND EXISTS(SELECT 1 FROM smoke_signals.reward_notice_preferences x WHERE x.subject=n.subject AND x.channel=d.channel)
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.notification_events s WHERE s.id=n.id)`,q.EventID,q.Channel).Scan(&subject,&id,&state,&hash)
 if errors.Is(e,sql.ErrNoRows){return a,nil};if e!=nil{return a,e}
 history,e:=h.rewardHistory(ctx,subject);if e!=nil{return a,e}
 for _,v:=range history{tx:=v.AccrualTx;if v.State=="paid"{tx=v.PaymentTx};if v.RewardID==id&&v.State==state&&tx==hash{a.Approved=true;a.Recipient=subject;break}}
 return a,nil
}
func(h *Handler) scanRewardNotices(ctx context.Context)error{
 var subject string
 // Claim one due active subject and rotate fairly. No chain state is
 // persisted as entitlement; next polling pass recovers failures.
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.reward_notice_scan(subject)
 SELECT DISTINCT r.subject FROM smoke_signals.reward_requests r JOIN smoke_signals.reward_notice_preferences p ON p.subject=r.subject
 JOIN smoke_signals.profiles a ON a.subject=r.subject AND a.status='active' ON CONFLICT DO NOTHING`);if e!=nil{return e}
 e=tx.QueryRowContext(ctx,`SELECT s.subject FROM smoke_signals.reward_notice_scan s JOIN smoke_signals.profiles a ON a.subject=s.subject AND a.status='active'
 WHERE s.last_checked<clock_timestamp()-interval '1 minute' AND EXISTS(SELECT 1 FROM smoke_signals.reward_notice_preferences p WHERE p.subject=s.subject)
 ORDER BY s.last_checked,s.subject LIMIT 1 FOR UPDATE OF s SKIP LOCKED`).Scan(&subject)
 if errors.Is(e,sql.ErrNoRows){return tx.Commit()};if e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.reward_notice_scan SET last_checked=clock_timestamp() WHERE subject=$1",subject);e!=nil{return e}
 if e=tx.Commit();e!=nil{return e}
 history,e:=h.rewardHistory(ctx,subject);if e!=nil{return e};return h.captureRewardNotices(ctx,subject,history)
}
func(h *Handler) RunRewardNoticeDelivery(ctx context.Context)error{
 if h.rewards==nil||h.noticeDelivery==nil{return nil}
 // Poll and dispatch are independent. A scan error leaves existing notices
 // intact and retries on the next due scan; no false approval.
 _=h.scanRewardNotices(ctx)
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var q notify.SmokeNoticeRequest
 e=tx.QueryRowContext(ctx,`SELECT event_id::text,channel FROM smoke_signals.reward_notice_delivery WHERE status='pending' AND attempts<6 AND next_attempt<=clock_timestamp()
 ORDER BY next_attempt,event_id,channel LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&q.EventID,&q.Channel)
 if errors.Is(e,sql.ErrNoRows){return nil};if e!=nil{return e}
 a,e:=h.rewardNoticeApproval(ctx,q);status:="suppressed"
 if e==nil&&a.Approved{status,e=h.noticeDelivery.client.Deliver(ctx,q)}
 if e!=nil{if _,e=tx.ExecContext(ctx,`UPDATE smoke_signals.reward_notice_delivery SET attempts=attempts+1,status=CASE WHEN attempts+1>=6 THEN 'dead' ELSE 'pending' END,next_attempt=clock_timestamp()+make_interval(secs=>30*(1<<attempts)) WHERE event_id=$1 AND channel=$2`,q.EventID,q.Channel);e!=nil{return e}}else{
  if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.reward_notice_delivery SET status=$3 WHERE event_id=$1 AND channel=$2",q.EventID,q.Channel,status);e!=nil{return e}
 };return tx.Commit()
}
