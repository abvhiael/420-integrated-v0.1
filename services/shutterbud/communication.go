package shutterbud

import(
 "context"
 "crypto/subtle"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
 notify "github.com/420integrated/420-integrated/notifications/runtime"
 searchapi "github.com/420integrated/420-integrated/search/httpapi"
 "github.com/420integrated/420-integrated/search/privacy"
)
type CommunicationConfig struct{
 SearchOrigin,NoticeURL,NoticeCredential,SourceCredential string
 NoticeReceiptKey []byte
 HTTP *http.Client
 notices *notify.ShutterBudNoticeClient
}
func(h *Handler) ConfigureCommunication(c CommunicationConfig)error{
 u,e:=url.Parse(c.SearchOrigin);if h==nil||h.communication!=nil||e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Path!=""||(len(c.SourceCredential)<32||len(c.SourceCredential)>4096||!regexp.MustCompile("^[!-~]+$").MatchString(c.SourceCredential))||c.SourceCredential==c.NoticeCredential{return ErrInvalid}
 n,e:=notify.NewShutterBudNoticeClient(c.NoticeURL,c.NoticeCredential,c.NoticeReceiptKey,c.HTTP);if e!=nil{return e};c.notices=n
 var cl http.Client;if c.HTTP!=nil{cl=*c.HTTP};cl.Timeout=5*time.Second;cl.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse};c.HTTP=&cl
 h.communication=&c;return nil
}
func(h *Handler) serveEcosystemSearch(w http.ResponseWriter,r *http.Request,ctx context.Context){
 q,ok:=queryFields(r,"q","cursor");term:=strings.TrimSpace(q.Get("q"));cursor:=q.Get("cursor")
 if r.Method!="GET"||!ok||term==""||!textOK(term,100,false)||len(cursor)>4096{deny(w,400);return}
 if h.communication==nil{deny(w,503);return}
 // Only an explicit ecosystem-search query leaves the application. No
 // subject, profile, graph, private post, cookie or personalized signals.
 v:=url.Values{"q":{term},"limit":{"20"}};if cursor!=""{v.Set("cursor",cursor)}
 req,e:=http.NewRequestWithContext(ctx,"GET",h.communication.SearchOrigin+"/v1/search?"+v.Encode(),nil);if e!=nil{deny(w,503);return}
 res,e:=h.communication.HTTP.Do(req);if e!=nil{deny(w,503);return};defer res.Body.Close()
 var out searchapi.SearchResponse;d:=json.NewDecoder(io.LimitReader(res.Body,2*1024*1024+1))
 if res.StatusCode!=200||res.TLS==nil||d.Decode(&out)!=nil||d.Decode(new(any))!=io.EOF||len(out.Results)>20||(out.NextCursor!=nil&&len(*out.NextCursor)>4096){deny(w,503);return}
 for _,v:=range out.Results{if v.Validate()!=nil||privacy.AdmitGenesis(privacy.Candidate{Source:v.Provenance.Source,Domain:v.Domain,Classification:privacy.ClassPublicOnChain,Public:true})!=nil{deny(w,503);return}}
 // Sponsored placements are not shown until the sponsored-attention stage.
 out.Sponsored=nil;for _,v:=range out.Results{if v.Sponsorship.Sponsored{deny(w,503);return}}
 reply(w,200,out)
}
func noticeApproval(ctx context.Context,db *sql.DB,q notify.ShutterBudNoticeRequest)(notify.ShutterBudNoticeApproval,error){
 a:=notify.ShutterBudNoticeApproval{Request:q};if !q.Valid(){return a,ErrInvalid}
 var recipient string;e:=db.QueryRowContext(ctx,`SELECT n.recipient FROM shutterbud.notice_events n JOIN shutterbud.notice_delivery d ON d.event_id=n.id JOIN shutterbud.notice_preferences p ON p.subject=n.recipient WHERE n.id=$1 AND d.channel=$2 AND d.status='pending' AND d.attempts<6 AND n.created_at>=clock_timestamp()-interval '24 hours' AND CASE WHEN $2='email' THEN p.email ELSE p.push END AND shutterbud.notice_current(n.actor,n.recipient,n.kind,n.target)`,q.EventID,q.Channel).Scan(&recipient)
 if errors.Is(e,sql.ErrNoRows){return a,nil};if e!=nil{return a,e};a.Approved=true;a.Recipient=recipient;return a,nil
}
func(h *Handler) serveNoticeSource(w http.ResponseWriter,r *http.Request){
 c:=h.communication;if c==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Origin")!=""||len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+c.SourceCredential))!=1{deny(w,403);return}
 var q notify.ShutterBudNoticeRequest;if !strict(w,r,&q)||!q.Valid(){deny(w,400);return};a,e:=noticeApproval(r.Context(),h.db,q);if e!=nil{deny(w,503);return};reply(w,200,a)
}
func(h *Handler) RunNoticeDelivery(ctx context.Context)error{
 if h.communication==nil{return ErrInvalid}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var q notify.ShutterBudNoticeRequest
 e=tx.QueryRowContext(ctx,"SELECT event_id::text,channel FROM shutterbud.notice_delivery WHERE status='pending' AND attempts<6 AND next_attempt<=clock_timestamp() ORDER BY next_attempt,event_id,channel LIMIT 1 FOR UPDATE SKIP LOCKED").Scan(&q.EventID,&q.Channel)
 if errors.Is(e,sql.ErrNoRows){return nil};if e!=nil{return e}
 a,e:=noticeApproval(ctx,h.db,q);if e!=nil{return e};status:="suppressed";if a.Approved{status,e=h.communication.notices.Deliver(ctx,q)}
 if e!=nil{if _,e=tx.ExecContext(ctx,"UPDATE shutterbud.notice_delivery SET attempts=attempts+1,status=CASE WHEN attempts+1>=6 THEN 'dead' ELSE 'pending' END,next_attempt=clock_timestamp()+make_interval(secs=>30*(1<<attempts)) WHERE event_id=$1 AND channel=$2",q.EventID,q.Channel);e!=nil{return e}}else if _,e=tx.ExecContext(ctx,"UPDATE shutterbud.notice_delivery SET status=$3 WHERE event_id=$1 AND channel=$2",q.EventID,q.Channel,status);e!=nil{return e};return tx.Commit()
}
