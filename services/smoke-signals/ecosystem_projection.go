package smokesignals
import(
 "context"
 "net/http"
 "net/url"
 "strings"
 "time"
 "github.com/420integrated/420-integrated/internal/smokeprojection"
)
type EcosystemProjectionConfig struct{SearchCredential,AnalyticsCredential string}
func(h *Handler) ConfigureEcosystemProjection(c EcosystemProjectionConfig)error{
 if h==nil||h.ecosystemProjection!=nil||(c.SearchCredential==""&&c.AnalyticsCredential=="")||(c.SearchCredential!=""&&!smokeprojection.ValidCredential(c.SearchCredential))||(c.AnalyticsCredential!=""&&!smokeprojection.ValidCredential(c.AnalyticsCredential))||(c.SearchCredential!=""&&c.SearchCredential==c.AnalyticsCredential){return ErrInvalid}
 h.ecosystemProjection=&c;return nil
}
// Never use a logged-in viewer to select a projection. Only currently public,
// organic, warning-free, top-level text is eligible for external discovery.
const ecosystemPublic=`p.state='published' AND p.audience='public' AND p.parent_id IS NULL AND p.quote_id IS NULL AND a.public AND smoke_signals.feed_visible(p.id,'') AND smoke_signals.safety_warning(p.id)='' AND NOT EXISTS(SELECT 1 FROM smoke_signals.rich_content rc WHERE rc.publication_id=p.id AND rc.warning<>'') AND NOT EXISTS(SELECT 1 FROM smoke_signals.sponsored_publications sp WHERE sp.publication_id=p.id)`
func(h *Handler) ecosystemSearch(ctx context.Context,q string)(smokeprojection.Search,error){
 out:=smokeprojection.Search{Source:"SmokeSignals",Items:[]smokeprojection.Hit{}}
 rows,e:=h.db.QueryContext(ctx,`SELECT p.id::text,left(array_to_string(p.parts,' '),240) FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author WHERE `+ecosystemPublic+` AND strpos(lower(array_to_string(p.parts,' ')),lower($1))>0 ORDER BY p.published_at DESC,p.id LIMIT 20`,q);if e!=nil{return out,e};defer rows.Close()
 for rows.Next(){var hit smokeprojection.Hit;if e=rows.Scan(&hit.ID,&hit.Excerpt);e!=nil{return out,e};if strings.TrimSpace(hit.Excerpt)==""{continue};hit.Path="/signals.html#/signal/"+hit.ID;out.Items=append(out.Items,hit)}
 return out,rows.Err()
}
func(h *Handler) ecosystemAggregate(ctx context.Context)(smokeprojection.Aggregate,error){
 out:=smokeprojection.Aggregate{Source:"SmokeSignals"};var day time.Time;var publications,authors int
 e:=h.db.QueryRowContext(ctx,`WITH period AS (SELECT (statement_timestamp() AT TIME ZONE 'UTC')::date-1 AS day), counts AS (SELECT count(*) AS publications,count(DISTINCT p.author) AS authors FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author CROSS JOIN period w WHERE `+ecosystemPublic+` AND p.published_at>=w.day::timestamp AT TIME ZONE 'UTC' AND p.published_at<(w.day+1)::timestamp AT TIME ZONE 'UTC') SELECT w.day,c.publications,c.authors FROM period w CROSS JOIN counts c`).Scan(&day,&publications,&authors)
 if e!=nil{return out,e};out.Day=day.Format("2006-01-02");if authors>=5{publications=publications/5*5;authors=authors/5*5;out.Publications=&publications;out.Authors=&authors};return out,nil
}
func(h *Handler) serveEcosystemProjection(w http.ResponseWriter,r *http.Request,path string){
 c:=h.ecosystemProjection;if c==nil{deny(w,503);return}
 if r.Method!="GET"||r.Header.Get("Cookie")!=""{deny(w,403);return}
 ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
 switch path{
 case "internal/ecosystem/search":
  if c.SearchCredential==""{deny(w,503);return}
  if !smokeprojection.Authorized(r,c.SearchCredential){deny(w,401);return}
  q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil||len(q)!=1||len(q["q"])!=1||!smokeprojection.ValidQuery(q.Get("q")){deny(w,400);return}
  v,e:=h.ecosystemSearch(ctx,q.Get("q"));if e!=nil{deny(w,503);return};reply(w,200,v)
 case "internal/ecosystem/analytics":
  if c.AnalyticsCredential==""{deny(w,503);return}
  if !smokeprojection.Authorized(r,c.AnalyticsCredential){deny(w,401);return}
  if r.URL.RawQuery!=""{deny(w,400);return};v,e:=h.ecosystemAggregate(ctx);if e!=nil{deny(w,503);return};reply(w,200,v)
 default:deny(w,404)
 }
}
