package smokesignals
import("net/http";"net/url";"strconv";"strings";"time";"context")
func(h *Handler) serveFeed(w http.ResponseWriter,r *http.Request,path string){
 ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel()
 viewer,e:=h.viewer(r);if e!=nil{deny(w,503);return}
 if viewer!=""{var active bool;if e=h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=$1 AND status='active')",viewer).Scan(&active);e!=nil{deny(w,503);return};if !active{deny(w,403);return}}
 if path=="feed/preferences"{
 if viewer==""{deny(w,401);return};if r.URL.RawQuery!=""{deny(w,400);return}
 if r.Method=="PUT"{var p FeedPreference;if !strict(r,&p){deny(w,400);return};if e=h.setPreferences(ctx,viewer,p);e!=nil{signalError(w,e);return}}else if r.Method!="GET"{deny(w,405);return}
 p,e:=h.preferences(ctx,viewer);if e!=nil{signalError(w,e);return};reply(w,200,p);return
 }
 if r.Method!="GET"{deny(w,405);return}
 q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil{deny(w,400);return};for k,v:=range q{if len(v)!=1||!strings.Contains("|q|cursor|limit|window|","|"+k+"|"){deny(w,400);return}}
 limit:=20;if q.Has("limit"){limit,e=strconv.Atoi(q.Get("limit"));if e!=nil||limit<1||limit>50{deny(w,400);return}}
 mode:=strings.TrimPrefix(path,"feed/")
 var out any
 switch mode{
 case "trending","hashtags":
 if q.Has("cursor")||q.Has("limit")||mode=="trending"&&q.Has("q"){deny(w,400);return};window:=q.Get("window");if window==""{window="24h"};min:=2;if mode=="hashtags"{min=1};out,e=h.topics(ctx,viewer,window,q.Get("q"),min)
 case "accounts","suggested":
 if q.Has("window")||mode=="suggested"&&q.Has("q"){deny(w,400);return};out,e=h.feedAccounts(ctx,viewer,q.Get("q"),q.Get("cursor"),mode=="suggested",limit)
 case "latest","following","discover","profile","topic","search":
 if q.Has("window"){deny(w,400);return};out,e=h.feed(ctx,viewer,FeedRequest{Mode:mode,Query:q.Get("q"),Cursor:q.Get("cursor"),Limit:limit})
 case "sponsored":
 // Classification is separate from ranking. No campaign delivery is authorized
 // in SS-06; never expose marked publication content through this endpoint.
 if r.URL.RawQuery!=""{deny(w,400);return};out=map[string]any{"kind":"sponsored","active":false,"items":[]any{}}
 default:deny(w,404);return
 };if e!=nil{signalError(w,e);return};reply(w,200,out)
}
