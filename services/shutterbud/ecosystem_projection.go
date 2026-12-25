package shutterbud
import(
 "context"
 "net/http"
 "net/url"
 "strings"
 "time"
 projectionSB "github.com/420integrated/420-integrated/internal/shutterprojection"
)
const sb17Public="p.state='published' AND p.audience='public' AND p.sponsorship='' AND a.status='active' AND a.public AND a.discoverable AND shutterbud.safety_visible('account',a.subject,'') AND shutterbud.safety_visible('post',p.id::text,'')"
func(h *Handler) ecosystemSearch(ctx context.Context,q string)(projectionSB.Search,error){
 out:=projectionSB.Search{Source:"ShutterBud",Items:[]projectionSB.Hit{}}
 rows,e:=h.db.QueryContext(ctx,"SELECT p.id::text,left(CASE WHEN btrim(p.caption)='' THEN a.handle ELSE p.caption END,240) FROM shutterbud.posts p JOIN shutterbud.profiles a ON a.subject=p.owner WHERE "+sb17Public+" AND EXISTS(SELECT 1 FROM shutterbud.ecosystem_exports e WHERE e.post=p.id AND e.destination='search' AND shutterbud.ecosystem_export_current(e.id,'search')) AND (strpos(lower(p.caption),lower($1))>0 OR strpos(lower(a.handle),lower($1))>0) ORDER BY p.published_at DESC,p.id LIMIT 20",q)
 if e!=nil{return out,e};defer rows.Close()
 for rows.Next(){var v projectionSB.Hit;if e=rows.Scan(&v.ID,&v.Excerpt);e!=nil{return out,e};if strings.TrimSpace(v.Excerpt)==""{continue};v.Path="/account#post="+v.ID;out.Items=append(out.Items,v)}
 return out,rows.Err()
}
func(h *Handler) ecosystemAggregate(ctx context.Context)(projectionSB.Aggregate,error){
 out:=projectionSB.Aggregate{Source:"ShutterBud"};var day time.Time;var posts,authors int
 e:=h.db.QueryRowContext(ctx,"WITH period AS (SELECT (statement_timestamp() AT TIME ZONE 'UTC')::date-1 AS day),counts AS (SELECT count(*) publications,count(DISTINCT p.owner) authors FROM shutterbud.posts p JOIN shutterbud.profiles a ON a.subject=p.owner CROSS JOIN period w WHERE "+sb17Public+" AND p.published_at>=w.day::timestamp AT TIME ZONE 'UTC' AND p.published_at<(w.day+1)::timestamp AT TIME ZONE 'UTC') SELECT w.day,c.publications,c.authors FROM period w CROSS JOIN counts c").Scan(&day,&posts,&authors)
 if e!=nil{return out,e};out.Day=day.Format("2006-01-02");if authors>=5{posts=posts/5*5;authors=authors/5*5;out.Publications=&posts;out.Authors=&authors};return out,nil
}
func(h *Handler) serveEcosystemProjection(w http.ResponseWriter,r *http.Request){
 c:=h.ecosystemShares;if c==nil||r.Method!="GET"||r.Header.Get("Cookie")!=""||r.Header.Get("Origin")!=""{deny(w,403);return}
 ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
 switch r.URL.Path{
 case "/api/v1/internal/ecosystem/search":
  if !projectionSB.Authorized(r,c.SearchCredential){deny(w,401);return}
  q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil||len(q)!=1||len(q["q"])!=1||!projectionSB.ValidQuery(q.Get("q")){deny(w,400);return}
  v,e:=h.ecosystemSearch(ctx,q.Get("q"));if e!=nil{deny(w,503);return};reply(w,200,v)
 case "/api/v1/internal/ecosystem/analytics":
  if !projectionSB.Authorized(r,c.AnalyticsCredential){deny(w,401);return}
  if r.URL.RawQuery!=""{deny(w,400);return};v,e:=h.ecosystemAggregate(ctx);if e!=nil{deny(w,503);return};reply(w,200,v)
 default:deny(w,404)
 }
}
