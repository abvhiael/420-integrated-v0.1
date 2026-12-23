package smokesignals
import(
 "context"
 "crypto/sha256"
 "database/sql"
 _ "embed"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "strings"
 "time"
 "github.com/lib/pq"
)
//go:embed feed.sql
var feedSchema string
type FeedPreference struct{Personalized bool `json:"personalized"`;Interests []string `json:"interests"`}
type FeedRequest struct{Mode,Query,Cursor string;Limit int}
type FeedItem struct{Signal Signal `json:"signal"`;RepostedBy string `json:"repostedBy,omitempty"`;Kind string `json:"kind"`}
type FeedPage struct{Items []FeedItem `json:"items"`;Next string `json:"next,omitempty"`}
type feedCursor struct{Scope string;AsOf time.Time;At time.Time;ID string;Rank int}
func feedScope(viewer string,r FeedRequest,p FeedPreference)string{
 b,_:=json.Marshal([]any{viewer,r.Mode,r.Query,p});sum:=sha256.Sum256(b);return hex.EncodeToString(sum[:])
}
func encodeFeedCursor(c feedCursor)string{b,_:=json.Marshal(c);return base64.RawURLEncoding.EncodeToString(b)}
func decodeFeedCursor(raw,scope string)(feedCursor,error){
 var c feedCursor
 if len(raw)>1024{return c,ErrSignalInput};b,e:=base64.RawURLEncoding.Strict().DecodeString(raw)
 if e!=nil||json.Unmarshal(b,&c)!=nil||c.Scope!=scope||!uuidRE.MatchString(c.ID)||c.At.IsZero()||c.AsOf.IsZero()||c.At.After(c.AsOf)||c.Rank<0||c.Rank>100{return c,ErrSignalInput};return c,nil
}
func(h *Handler) preferences(ctx context.Context,viewer string)(FeedPreference,error){
 p:=FeedPreference{Interests:[]string{}};if viewer==""{return p,nil}
 e:=h.db.QueryRowContext(ctx,"SELECT personalized,interests FROM smoke_signals.feed_preferences WHERE subject=$1",viewer).Scan(&p.Personalized,pq.Array(&p.Interests));if errors.Is(e,sql.ErrNoRows){e=nil};return p,e
}
func(h *Handler) setPreferences(ctx context.Context,viewer string,p FeedPreference)error{
 if !subjectRE.MatchString(viewer)||len(p.Interests)>12{return ErrSignalInput}
 terms:=[]string{};seen:=map[string]bool{};for _,v:=range p.Interests{t,ok:=normalizeTerm(v,"hashtag");if !ok||seen[t]{return ErrSignalInput};seen[t]=true;terms=append(terms,t)}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();status,e:=lockAuthor(ctx,tx,viewer);if e!=nil{return e};if status!="active"{return ErrSignalForbidden}
 r,e:=tx.ExecContext(ctx,`INSERT INTO smoke_signals.feed_preferences(subject,personalized,interests)
 SELECT subject,$2,$3 FROM smoke_signals.profiles WHERE subject=$1 AND status='active'
 ON CONFLICT(subject) DO UPDATE SET personalized=EXCLUDED.personalized,interests=EXCLUDED.interests`,viewer,p.Personalized,pq.Array(terms));if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return ErrSignalForbidden};return tx.Commit()
}
func feedSearchPattern(q string)string{return "%"+strings.NewReplacer("\\","\\\\","%","\\%","_","\\_").Replace(q)+"%"}
func validateFeed(r *FeedRequest)error{
 if r.Limit<1||r.Limit>50{return ErrSignalInput}
 r.Query=strings.TrimSpace(strings.ToLower(r.Query))
 switch r.Mode{
 case "latest","following","discover":if r.Query!=""{return ErrSignalInput}
 case "profile":if !handleRE.MatchString(r.Query){return ErrSignalInput}
 case "topic":t,ok:=normalizeTerm(r.Query,"hashtag");if !ok{return ErrSignalInput};r.Query=t
 case "search":if r.Query==""||!cleanText(r.Query,100,false){return ErrSignalInput}
 default:return ErrSignalInput
 };return nil
}
func(h *Handler) feed(ctx context.Context,viewer string,r FeedRequest)(FeedPage,error){
 out:=FeedPage{Items:[]FeedItem{}};if e:=validateFeed(&r);e!=nil{return out,e}
 if r.Mode=="following"&&viewer==""{return out,ErrSignalForbidden}
 p:=FeedPreference{Interests:[]string{}};var e error
 if r.Mode=="discover"{p,e=h.preferences(ctx,viewer);if e!=nil{return out,e}}
 scope:=feedScope(viewer,r,p);var c feedCursor
 if r.Cursor==""{
 if e=h.db.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&c.AsOf);e!=nil{return out,e}
 c.Scope=scope;c.At=c.AsOf;c.ID="ffffffff-ffff-4fff-bfff-ffffffffffff";c.Rank=100
 }else{c,e=decodeFeedCursor(r.Cursor,scope);if e!=nil{return out,e}}
 // All source rows (including reposts) are authorized in this statement.
 // Deduplicate originals before keyset pagination. No ranking scores leave API.
 rows,e:=h.db.QueryContext(ctx,`WITH candidates AS (
 SELECT p.id,p.published_at AS event_at,''::text AS reposter,0 AS source
 FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author
 WHERE p.state='published' AND p.published_at<=$4
 AND ($2 IN ('profile','search','topic') OR p.parent_id IS NULL)
 AND ($2<>'profile' OR a.handle=$3)
 AND ($2<>'following' OR p.author=$1 OR EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f WHERE f.author=p.author AND f.follower=$1))
 AND ($2<>'topic' OR smoke_signals.feed_tags(p.parts) @> ARRAY[$3]::text[])
 AND ($2<>'search' OR (smoke_signals.feed_search_text(p.parts) LIKE $11 AND EXISTS(SELECT 1 FROM unnest(p.parts) b(body) WHERE strpos(lower(b.body),$3)>0)))
 AND ($2<>'discover' OR p.published_at >= $4-interval '30 days')
 AND smoke_signals.feed_visible(p.id,$1)
 UNION ALL
 SELECT p.id,x.created_at,r.handle,1 FROM smoke_signals.engagement x JOIN smoke_signals.publications p ON p.id=x.publication_id JOIN smoke_signals.profiles r ON r.subject=x.actor
 WHERE x.kind='repost' AND $2 IN ('latest','following','profile') AND x.created_at<=$4 AND p.published_at<=$4
 AND ($2<>'profile' OR r.handle=$3)
 AND ($2<>'following' OR r.subject=$1 OR EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f WHERE f.author=r.subject AND f.follower=$1))
 AND smoke_signals.can_view_profile(r.subject,$1) AND smoke_signals.feed_visible(p.id,$1) AND smoke_signals.can_view_published(p.id,r.subject)
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.mutes m WHERE m.actor=$1 AND m.target=r.subject)
 ), dedup AS (SELECT DISTINCT ON(id) id,event_at,reposter FROM candidates ORDER BY id,event_at DESC,source,reposter),
 ranked AS (SELECT d.*,CASE WHEN $2='discover' AND $8 THEN
 (CASE WHEN smoke_signals.feed_tags(p.parts)&&$9::text[] THEN 4 ELSE 0 END)+(CASE WHEN EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f WHERE f.follower=$1 AND f.author=p.author) THEN 2 ELSE 0 END)
 ELSE 0 END AS rank FROM dedup d JOIN smoke_signals.publications p ON p.id=d.id)
 SELECT `+signalColumns+`,d.reposter,d.event_at,d.rank`+signalFrom+` JOIN ranked d ON d.id=p.id
 WHERE (d.rank,d.event_at,p.id)<($7,$5,$6::uuid)
 ORDER BY d.rank DESC,d.event_at DESC,p.id DESC LIMIT $10`,viewer,r.Mode,r.Query,c.AsOf,c.At,c.ID,c.Rank,p.Personalized,pq.Array(p.Interests),r.Limit+1,feedSearchPattern(r.Query))
 if e!=nil{return out,e};defer rows.Close()
 var last feedCursor
 for rows.Next(){var rep string;var at time.Time;var rank int;s,e:=readSignal(feedScanner{rows,&rep,&at,&rank},viewer);if e!=nil{return out,e}
 if len(out.Items)==r.Limit{out.Next=encodeFeedCursor(last);break}
 out.Items=append(out.Items,FeedItem{Signal:s.Signal,RepostedBy:rep,Kind:"organic"});last=feedCursor{Scope:scope,AsOf:c.AsOf,At:at,ID:s.ID,Rank:rank}
 };return out,rows.Err()
}
type feedScanner struct{scanner;rep *string;at *time.Time;rank *int}
func(s feedScanner)Scan(args ...any)error{return s.scanner.Scan(append(args,s.rep,s.at,s.rank)...)}
type FeedTopic struct{Tag string `json:"tag"`;Authors int `json:"authors"`}
type TopicPage struct{Topics []FeedTopic `json:"topics"`;Window string `json:"window"`;Limited bool `json:"limited"`}
// Aggregate only universally public, current visible organic publications.
// One vote per author/tag; identical normalized copy clusters (>=3 authors)
// are excluded entirely. Report only aggregate eligible topic names/counts.
func(h *Handler) topics(ctx context.Context,viewer,window,query string,minimum ...int)(TopicPage,error){
 out:=TopicPage{Topics:[]FeedTopic{},Window:window}
 min:=2;if len(minimum)==1&&minimum[0]==1{min=1}
 if window!="24h"&&window!="7d"{return out,ErrSignalInput}
 if query!=""{var ok bool;query,ok=normalizeTerm(query,"hashtag");if !ok{return out,ErrSignalInput}}
 rows,e:=h.db.QueryContext(ctx,`WITH sample AS MATERIALIZED(
 SELECT p.id,p.author,p.parts,lower(regexp_replace(array_to_string(p.parts,' '),'[[:space:]]+',' ','g')) AS fingerprint
 FROM smoke_signals.publications p WHERE p.state='published' AND p.published_at>=statement_timestamp()-CASE WHEN $2='24h' THEN interval '24 hours' ELSE interval '7 days' END
 AND smoke_signals.feed_visible(p.id,'') ORDER BY p.published_at DESC,p.id DESC LIMIT 5001
 ), copies AS (SELECT fingerprint FROM sample GROUP BY fingerprint HAVING count(DISTINCT author)>=3),
 eligible AS (SELECT s.* FROM sample s WHERE NOT EXISTS(SELECT 1 FROM copies c WHERE c.fingerprint=s.fingerprint) AND smoke_signals.feed_visible(s.id,$1)),
 tags AS (SELECT t.tag,count(DISTINCT e.author)::int AS n FROM eligible e CROSS JOIN LATERAL unnest(smoke_signals.feed_tags(e.parts)) t(tag) WHERE left(t.tag,length($3))=$3 GROUP BY t.tag HAVING count(DISTINCT e.author)>=$4)
 SELECT tag,n,(SELECT count(*)>5000 FROM sample) FROM tags ORDER BY n DESC,tag LIMIT 30`,viewer,window,query,min)
 if e!=nil{return out,e};defer rows.Close();for rows.Next(){var t FeedTopic;if e=rows.Scan(&t.Tag,&t.Authors,&out.Limited);e!=nil{return out,e};out.Topics=append(out.Topics,t)};return out,rows.Err()
}
type AccountPage struct{Accounts []SocialMember `json:"accounts"`;Next string `json:"next,omitempty"`}
func(h *Handler) feedAccounts(ctx context.Context,viewer,query,after string,suggest bool,limit int)(AccountPage,error){
 out:=AccountPage{Accounts:[]SocialMember{}};query=strings.ToLower(strings.TrimSpace(query))
 if !cleanText(query,100,false)||after!=""&&!handleRE.MatchString(after)||limit<1||limit>50{return out,ErrSignalInput}
 if !suggest&&query==""{return out,ErrSignalInput}
 pref:=FeedPreference{Interests:[]string{}};var e error;if suggest{pref,e=h.preferences(ctx,viewer);if e!=nil{return out,e}}
 rows,e:=h.db.QueryContext(ctx,`SELECT p.handle,p.display_name,p.public FROM smoke_signals.profiles p
 WHERE p.public AND p.status='active' AND p.handle>$3 AND smoke_signals.can_view_profile(p.subject,$1)
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.mutes m WHERE m.actor=$1 AND m.target=p.subject)
 AND ($4 OR strpos(p.handle,$2)>0 OR strpos(lower(p.display_name),$2)>0)
 AND (NOT $4 OR (p.subject<>$1 AND NOT EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f WHERE f.follower=$1 AND f.author=p.subject) AND NOT EXISTS(SELECT 1 FROM smoke_signals.follow_requests f WHERE f.follower=$1 AND f.author=p.subject)
 AND EXISTS(SELECT 1 FROM smoke_signals.publications s WHERE s.author=p.subject AND s.published_at>=statement_timestamp()-interval '30 days' AND smoke_signals.feed_visible(s.id,$1) AND (NOT $6 OR cardinality($7::text[])=0 OR smoke_signals.feed_tags(s.parts)&&$7::text[]))))
 ORDER BY p.handle LIMIT $5`,viewer,query,after,suggest,limit+1,pref.Personalized,pq.Array(pref.Interests))
 if e!=nil{return out,e};defer rows.Close();for rows.Next(){var a SocialMember;if e=rows.Scan(&a.Handle,&a.DisplayName,&a.Public);e!=nil{return out,e};if len(out.Accounts)==limit{out.Next=out.Accounts[len(out.Accounts)-1].Handle;break};out.Accounts=append(out.Accounts,a)};return out,rows.Err()
}
func FeedReady(ctx context.Context,db *sql.DB)error{
 var ok bool
 e:=db.QueryRowContext(ctx,`SELECT has_table_privilege(current_user,'smoke_signals.feed_preferences','SELECT') AND has_table_privilege(current_user,'smoke_signals.feed_preferences','INSERT') AND has_table_privilege(current_user,'smoke_signals.feed_preferences','DELETE')
 AND has_column_privilege(current_user,'smoke_signals.feed_preferences','personalized','UPDATE') AND has_column_privilege(current_user,'smoke_signals.feed_preferences','interests','UPDATE')
 AND NOT has_column_privilege(current_user,'smoke_signals.feed_preferences','subject','UPDATE') AND NOT has_table_privilege(current_user,'smoke_signals.feed_preferences','TRUNCATE')
 AND has_table_privilege(current_user,'smoke_signals.sponsored_publications','SELECT') AND NOT has_any_column_privilege(current_user,'smoke_signals.sponsored_publications','INSERT') AND NOT has_any_column_privilege(current_user,'smoke_signals.sponsored_publications','UPDATE')
 AND NOT has_table_privilege(current_user,'smoke_signals.sponsored_publications','DELETE') AND NOT has_table_privilege(current_user,'smoke_signals.sponsored_publications','TRUNCATE')`).Scan(&ok)
 if e!=nil{return e};if !ok{return fmt.Errorf("feed grants: %w",ErrSignalForbidden)};return nil
}
