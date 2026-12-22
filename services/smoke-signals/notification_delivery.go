package smokesignals

import(
 "context"
 "crypto/subtle"
 "database/sql"
 "errors"
 "net/http"
 "regexp"
 "github.com/lib/pq"
 notify "github.com/420integrated/420-integrated/notifications/runtime"
)
type NoticeDeliveryConfig struct{
 URL,Credential,SourceCredential string
 ReceiptKey []byte
 client *notify.SmokeNoticeClient
}
func(h *Handler) ConfigureNoticeDelivery(cfg NoticeDeliveryConfig)error{
 if h==nil||h.noticeDelivery!=nil||len(cfg.SourceCredential)<32||len(cfg.SourceCredential)>4096||!regexp.MustCompile("^[!-~]+$").MatchString(cfg.SourceCredential)||cfg.SourceCredential==cfg.Credential{return ErrInvalid}
 c,e:=notify.NewSmokeNoticeClient(cfg.URL,cfg.Credential,cfg.ReceiptKey,nil);if e!=nil{return e};cfg.client=c;h.noticeDelivery=&cfg;return nil
}
func noticeApproval(ctx context.Context,db *sql.DB,q notify.SmokeNoticeRequest)(notify.SmokeNoticeApproval,error){
 a:=notify.SmokeNoticeApproval{Request:q}
 if !q.Valid(){return a,ErrSignalInput}
 var recipient,kind,handle string;var parts []string
 e:=db.QueryRowContext(ctx,`SELECT n.recipient,n.kind,r.handle,COALESCE(p.parts,ARRAY[]::text[])
 FROM smoke_signals.notification_events n JOIN smoke_signals.notification_delivery d ON d.event_id=n.id
 JOIN smoke_signals.profiles r ON r.subject=n.recipient LEFT JOIN smoke_signals.publications p ON p.id=n.target
 WHERE n.id=$1 AND d.channel=$2 AND d.status='pending' AND d.attempts<6 AND n.created_at>=clock_timestamp()-interval '24 hours'
 AND EXISTS(SELECT 1 FROM smoke_signals.notification_preferences x WHERE x.recipient=n.recipient AND x.kind=n.kind AND x.channel=d.channel)
 AND smoke_signals.notice_current(n.actor,n.recipient,n.kind,n.target)`,q.EventID,q.Channel).Scan(&recipient,&kind,&handle,pq.Array(&parts))
 if errors.Is(e,sql.ErrNoRows){return a,nil};if e!=nil{return a,e}
 if kind=="mention"&&!hasMention(parts,handle){return a,nil}
 a.Approved=true;a.Recipient=recipient;return a,nil
}
func(h *Handler) serveNotificationSource(w http.ResponseWriter,r *http.Request){
 cfg:=h.noticeDelivery
 if cfg==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+cfg.SourceCredential))!=1{deny(w,403);return}
 var q notify.SmokeNoticeRequest;if !strict(r,&q)||!q.Valid(){deny(w,400);return}
 a,e:=noticeApproval(r.Context(),h.db,q);if e!=nil{deny(w,503);return}
 if !a.Approved&&h.rewards!=nil{a,e=h.rewardNoticeApproval(r.Context(),q);if e!=nil{deny(w,503);return}}
 reply(w,200,a)
}
// One bounded claim per tick. Row lock excludes concurrent dispatch across
// processes; provider's deterministic idempotency key survives lost receipts.
// No remote response can mark delivered unless the owner receipt verifies.
func(h *Handler) RunNoticeDelivery(ctx context.Context)error{
 if h.noticeDelivery==nil||h.noticeDelivery.client==nil{return ErrInvalid}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var q notify.SmokeNoticeRequest
 e=tx.QueryRowContext(ctx,`SELECT event_id::text,channel FROM smoke_signals.notification_delivery WHERE status='pending' AND attempts<6 AND next_attempt<=clock_timestamp() ORDER BY next_attempt,event_id,channel LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&q.EventID,&q.Channel)
 if errors.Is(e,sql.ErrNoRows){return nil};if e!=nil{return e}
 // Source recheck is also performed independently by Notifications. Read
 // committed MVCC permits the source callback while the claim is locked.
 a,e:=noticeApproval(ctx,h.db,q);if e!=nil{return e}
 status:="suppressed"
 if a.Approved{status,e=h.noticeDelivery.client.Deliver(ctx,q)}
 if e!=nil{
  if _,err:=tx.ExecContext(ctx,`UPDATE smoke_signals.notification_delivery SET attempts=attempts+1,status=CASE WHEN attempts+1>=6 THEN 'dead' ELSE 'pending' END,next_attempt=clock_timestamp()+make_interval(secs=>30*(1<<attempts)) WHERE event_id=$1 AND channel=$2`,q.EventID,q.Channel);err!=nil{return err}
 }else if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.notification_delivery SET status=$3 WHERE event_id=$1 AND channel=$2",q.EventID,q.Channel,status);e!=nil{return e}
 return tx.Commit()
}
