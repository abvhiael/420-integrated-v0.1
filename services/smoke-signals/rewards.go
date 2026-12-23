package smokesignals

import(
 "context"
 "crypto/rand"
 "crypto/hmac"
 "crypto/sha256"
 "database/sql"
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
 "github.com/lib/pq"
)
//go:embed rewards.sql
var rewardSchema string
func RewardsReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"reward_consent","reward_requests","reward_notice_reads","reward_notice_preferences","reward_notice_events","reward_notice_delivery","reward_notice_scan"}{
  var read,ins,del,trunc bool
  e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","smoke_signals."+table).Scan(&read,&ins,&del,&trunc)
  if e!=nil{return e};if !read||!ins||del!=(table=="reward_notice_preferences")||trunc{return ErrSignalForbidden}
 }
 for table,cols:=range map[string][]string{"reward_consent":{"subject","enabled","revision","changed_at"},"reward_requests":{"publication_id","subject","source_key","requested_at"},"reward_notice_reads":{"subject","reward_id","state"},"reward_notice_preferences":{"subject","channel"},"reward_notice_events":{"id","subject","reward_id","state","tx_hash","created_at"},"reward_notice_delivery":{"event_id","channel","status","attempts","next_attempt"},"reward_notice_scan":{"subject","last_checked"}}{
  for _,col:=range cols{var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","smoke_signals."+table,col).Scan(&ok);if e!=nil{return e};if ok!=(col=="enabled"||col=="revision"||col=="changed_at"||col=="requested_at"||col=="status"||col=="attempts"||col=="next_attempt"||col=="last_checked"){return ErrSignalForbidden}}
 };return nil
}
type RewardSource struct{
 Source string `json:"source"`;Subject string `json:"subject"`;Publication string `json:"publication"`
 Revision int64 `json:"revision"`;ConsentRevision int64 `json:"consentRevision"`;Kind string `json:"kind"`
 PublishedAt int64 `json:"publishedAt"`;Parts []string `json:"parts"`;Article string `json:"article"`;Media []string `json:"originalMediaSHA256"`
 Evidence string `json:"evidence"`
}
func rewardSource(ctx context.Context,q interface{QueryRowContext(context.Context,string,...any)*sql.Row;QueryContext(context.Context,string,...any)(*sql.Rows,error)},subject,id string,secret []byte)(RewardSource,error){
 var v RewardSource;v.Subject=subject;v.Publication=id;var published time.Time;var poll int
 e:=q.QueryRowContext(ctx,`SELECT p.revision,p.published_at,p.parts,COALESCE(r.article,''),COALESCE(cardinality(r.poll_options),0),c.revision
 FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author
 JOIN smoke_signals.reward_consent c ON c.subject=p.author
 LEFT JOIN smoke_signals.rich_content r ON r.publication_id=p.id
 WHERE p.id=$1 AND p.author=$2 AND smoke_signals.can_view_published(p.id,'') AND NOT smoke_signals.safety_restricted($2) AND a.status='active' AND a.public AND c.enabled AND p.state='published'
 AND p.audience='public' AND p.parent_id IS NULL AND p.quote_id IS NULL
 AND p.published_at<=clock_timestamp()-interval '24 hours' AND p.published_at>=clock_timestamp()-interval '7 days'
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.sponsored_publications s WHERE s.publication_id=p.id)`,id,subject).Scan(&v.Revision,&published,pq.Array(&v.Parts),&v.Article,&poll,&v.ConsentRevision)
 if e!=nil{return v,e};v.PublishedAt=published.Unix()
 rows,e:=q.QueryContext(ctx,`SELECT expected_sha,content_sha IS NOT NULL FROM smoke_signals.rich_uploads WHERE publication_id=$1 ORDER BY id LIMIT 33`,id);if e!=nil{return v,e};defer rows.Close()
 v.Media=[]string{};for rows.Next(){var sha string;var completed bool;if e=rows.Scan(&sha,&completed);e!=nil{return v,e};if !completed{return v,ErrSignalForbidden};v.Media=append(v.Media,sha)}
 if e=rows.Err();e!=nil{return v,e};if len(v.Media)>32{return v,ErrSignalForbidden}
 // Eligibility is an additional independent review; these are structural
 // filters only. Poll-only or link-only publications cannot enter.
 body:=strings.TrimSpace(strings.Join(v.Parts," "));if v.Article!=""{v.Kind="ARTICLE"}else if len(v.Media)>0{v.Kind="MEDIA"}else if len(v.Parts)>1{v.Kind="THREAD"}else{v.Kind="POST"}
 if v.Article==""&&len(v.Media)==0&&(body==""||strings.HasPrefix(body,"https://")&&!strings.Contains(body," ")||poll>0&&len([]rune(body))<20){return v,ErrSignalForbidden}
 if e=q.QueryRowContext(ctx,"SELECT source_key FROM smoke_signals.reward_requests WHERE publication_id=$1 AND subject=$2",id,subject).Scan(&v.Source);e!=nil{return v,e}
 raw,e:=json.Marshal(v);if e!=nil{return v,e};m:=hmac.New(sha256.New,secret);m.Write([]byte("420/SMOKE_SIGNALS/REWARD_EVIDENCE/V1\x00"));m.Write(raw);v.Evidence="0x"+hex.EncodeToString(m.Sum(nil));return v,nil
}
func setRewardConsent(ctx context.Context,db *sql.DB,subject string,enabled bool)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();if e=socialLock(ctx,tx);e!=nil{return e}
 status,e:=lockAuthor(ctx,tx,subject);if e!=nil{return e};if status!="active"&&!(status=="restricted"&&!enabled){return ErrSignalForbidden}
 _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.reward_consent(subject,enabled,revision) VALUES($1,$2,1)
 ON CONFLICT(subject) DO UPDATE SET enabled=EXCLUDED.enabled,revision=smoke_signals.reward_consent.revision+1,changed_at=clock_timestamp()`,subject,enabled);if e!=nil{return e};return tx.Commit()
}
func prepareReward(ctx context.Context,db *sql.DB,subject,id string,secret []byte)(RewardSource,error){
 if !uuidRE.MatchString(id){return RewardSource{},ErrSignalInput}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return RewardSource{},e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return RewardSource{},e}
 // Enforce ownership before even creating a candidate; all failures roll back.
 var owner string;if e=tx.QueryRowContext(ctx,"SELECT author FROM smoke_signals.publications WHERE id=$1",id).Scan(&owner);e!=nil||owner!=subject{return RewardSource{},ErrSignalForbidden}
 var b [32]byte;if _,e=rand.Read(b[:]);e!=nil{return RewardSource{},e}
 var old bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.reward_requests WHERE publication_id=$1)",id).Scan(&old);e!=nil{return RewardSource{},e}
 if !old{
  var count int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM smoke_signals.reward_requests WHERE subject=$1 AND requested_at>clock_timestamp()-interval '24 hours'",subject).Scan(&count);e!=nil||count>=3{return RewardSource{},ErrSignalForbidden}
  if _,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.reward_requests(publication_id,subject,source_key) VALUES($1,$2,$3)",id,subject,"0x"+hex.EncodeToString(b[:]));e!=nil{return RewardSource{},e}
 }
 v,e:=rewardSource(ctx,tx,subject,id,secret);if e!=nil{return v,e}
 if e=tx.Commit();e!=nil{return v,e};return v,nil
}
func(h *Handler) serveRewardSource(w http.ResponseWriter,r *http.Request){
 cfg:=h.rewards
 if cfg==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||!hmac.Equal([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+cfg.SourceCredential)){deny(w,403);return}
 var in struct{Source string};if !strict(r,&in)||!rewardHash.MatchString(in.Source){deny(w,400);return}
 tx,e:=h.db.BeginTx(r.Context(),&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{deny(w,503);return};defer tx.Rollback()
 var subject,id string;e=tx.QueryRowContext(r.Context(),"SELECT subject,publication_id::text FROM smoke_signals.reward_requests WHERE source_key=$1",in.Source).Scan(&subject,&id);if e!=nil{deny(w,404);return}
 v,e:=rewardSource(r.Context(),tx,subject,id,cfg.EvidenceKey);if e!=nil{deny(w,403);return};if tx.Commit()!=nil{deny(w,503);return};reply(w,200,v)
}
func(h *Handler) serveRewards(w http.ResponseWriter,r *http.Request,path string){
 if r.URL.RawQuery!=""{deny(w,400);return};ctx:=r.Context();subject,e:=h.auth.Current(ctx,r);if e!=nil{deny(w,401);return}
 if e=activeNoticeSubject(ctx,h.db,subject);e!=nil{deny(w,403);return}
 switch {
 case path=="rewards"&&r.Method=="GET":
  var enabled bool;var revision int64;e=h.db.QueryRowContext(ctx,"SELECT enabled,revision FROM smoke_signals.reward_consent WHERE subject=$1",subject).Scan(&enabled,&revision)
  if e!=nil&&!errors.Is(e,sql.ErrNoRows){deny(w,503);return}
  cfg:=h.rewards;if cfg==nil{reply(w,200,map[string]any{"available":false,"consent":enabled});return}
  snapshot,e:=h.rewardHistory(ctx,subject);if e!=nil{deny(w,503);return}
  prefs,e:=rewardNoticePreferences(ctx,h.db,subject);if e!=nil{deny(w,503);return}
  if e=h.captureRewardNotices(ctx,subject,snapshot);e!=nil{deny(w,503);return}
  reply(w,200,map[string]any{"available":true,"consent":enabled,"noticePreferences":prefs,"chainId":cfg.ChainID,"admission":cfg.Admission,"distributor":cfg.Distributor,"campaignRegistry":cfg.Campaigns,"pool":cfg.Pool,"explorer":cfg.Explorer,"history":snapshot});return
 case path=="rewards/consent"&&r.Method=="PUT":
  var in struct{Enabled *bool};if !strict(r,&in)||in.Enabled==nil{deny(w,400);return}
  if *in.Enabled&&h.rewards==nil{deny(w,503);return}
  if e=setRewardConsent(ctx,h.db,subject,*in.Enabled);e!=nil{signalError(w,e);return};reply(w,200,map[string]bool{"updated":true});return
 case path=="rewards/request"&&r.Method=="POST":
  if h.rewards==nil{deny(w,503);return};var in struct{Publication string};if !strict(r,&in){deny(w,400);return}
  v,e:=prepareReward(ctx,h.db,subject,in.Publication,h.rewards.EvidenceKey);if e!=nil{deny(w,403);return}
  reply(w,200,map[string]any{"source":v.Source,"kind":v.Kind,"status":"review-required"});return
 case path=="rewards/notice-preferences"&&r.Method=="PUT":
  var in struct{Channel string;Enabled *bool};if !strict(r,&in)||in.Enabled==nil||(in.Channel!="email"&&in.Channel!="push"){deny(w,400);return}
  if h.rewards==nil||h.noticeDelivery==nil{deny(w,503);return}
  if e=setRewardNoticePreference(ctx,h.db,subject,in.Channel,*in.Enabled);e!=nil{deny(w,503);return};reply(w,200,map[string]bool{"updated":true});return
 case path=="rewards/notice-read"&&r.Method=="POST":
  if h.rewards==nil{deny(w,503);return};var in struct{RewardID,State string};if !strict(r,&in)||!rewardHash.MatchString(in.RewardID)||(in.State!="reserved"&&in.State!="paid"){deny(w,400);return}
  history,e:=h.rewardHistory(ctx,subject);if e!=nil{deny(w,503);return};allowed:=false
  for _,v:=range history{if v.RewardID==in.RewardID&&v.State==in.State{allowed=true}}
  if !allowed{deny(w,404);return};_,e=h.db.ExecContext(ctx,"INSERT INTO smoke_signals.reward_notice_reads(subject,reward_id,state) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",subject,in.RewardID,in.State);if e!=nil{deny(w,503);return};reply(w,200,map[string]bool{"read":true});return
 case path=="rewards/limits"&&r.Method=="GET":
  if h.rewards==nil{deny(w,503);return};v,e:=h.rewards.limits(ctx);if e!=nil{deny(w,503);return};reply(w,200,v);return
 case path=="rewards/campaign"&&r.Method=="POST":
  if h.rewards==nil{deny(w,503);return};var in struct{Campaign string};if !strict(r,&in)||!rewardHash.MatchString(in.Campaign){deny(w,400);return}
  v,e:=h.rewards.campaignProjection(ctx,in.Campaign);if e!=nil{deny(w,503);return};reply(w,200,v);return
 default:deny(w,405)
 }
}
