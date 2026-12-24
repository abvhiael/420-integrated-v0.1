package social

import("context";"net/http")
func(h *Handler)spadesSocialHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string,p []string)bool{
 s:=h.Spades
 respond:=func(key string,v any,e error){if e!=nil{classicRoomError(w,e)}else{writeJSON(w,200,map[string]any{key:v,"subject":viewer,"onChain":false,"wager":false})}}
 if len(p)==1&&p[0]=="statistics"&&r.Method=="GET"{v,e:=s.Statistics(ctx,viewer);respond("statistics",v,e);return true}
 if len(p)==1&&p[0]=="leaderboard"{
  if r.Method=="POST"{var a struct{Enabled *bool `json:"enabled"`};if strictJSON(r,&a)!=nil||a.Enabled==nil{deny(w,400);return true};if e:=s.RankConsent(ctx,viewer,*a.Enabled);e!=nil{classicRoomError(w,e);return true}}else if r.Method!="GET"{deny(w,405);return true}
  v,e:=s.Leaderboard(ctx,viewer);respond("leaderboard",v,e);return true
 }
 if len(p)==3&&p[0]=="rooms"&&uuid.MatchString(p[1])&&p[2]=="chat"{
  var a *SpadesChatAction
  if r.Method=="POST"{a=&SpadesChatAction{};if strictJSON(r,a)!=nil{deny(w,400);return true}}else if r.Method!="GET"{deny(w,405);return true}
  v,e:=s.Chat(ctx,viewer,p[1],a);respond("messages",v,e);return true
 }
 if len(p)!=2||!uuid.MatchString(p[0]){return false}
 switch p[1]{
 case "history":if r.Method!="GET"{deny(w,405);return true};v,e:=s.SocialHistory(ctx,viewer,p[0]);respond("history",v,e)
 case "rematch":if r.Method!="POST"||strictJSON(r,&struct{}{})!=nil{deny(w,400);return true};v,e:=s.RematchVote(ctx,viewer,p[0]);respond("history",v,e)
 case "share":if r.Method!="POST"||strictJSON(r,&struct{}{})!=nil{deny(w,400);return true};v,e:=s.Share(ctx,viewer,p[0],h.XP);respond("postId",v,e)
 default:return false
 };return true
}
