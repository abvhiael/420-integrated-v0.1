package social
import("context";"net/http";"strings")
func(h *Handler) potopolySocialHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string)bool{
 p:=h.Potopoly;parts:=strings.Split(strings.TrimPrefix(r.URL.Path,"/v1/potopoly-rooms/"),"/")
 respond:=func(key string,v any,e error){if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{key:v,"subject":viewer,"onChain":false,"wager":false,"redeemable":false})}
 if len(parts)==2&&parts[0]=="social"{
  switch parts[1]{
  case "statistics":if r.Method!="GET"{deny(w,405);return true};v,e:=p.Statistics(ctx,viewer);respond("statistics",v,e)
  case "history":if r.Method!="GET"{deny(w,405);return true};v,e:=p.History(ctx,viewer);respond("history",v,e)
  case "leaderboard":if r.Method=="POST"{var x struct{Enabled *bool `json:"enabled"`};if strictJSON(r,&x)!=nil||x.Enabled==nil{deny(w,400);return true};if e:=p.RankConsent(ctx,viewer,*x.Enabled);e!=nil{classicRoomError(w,e);return true}}else if r.Method!="GET"{deny(w,405);return true};v,e:=p.Leaderboard(ctx,viewer);respond("leaderboard",v,e)
  default:return false
  };return true
 }
 if len(parts)==2&&uuid.MatchString(parts[0])&&parts[1]=="chat"{var x *PotopolyChatAction;if r.Method=="POST"{x=&PotopolyChatAction{};if strictJSON(r,x)!=nil{deny(w,400);return true}}else if r.Method!="GET"{deny(w,405);return true};v,e:=p.Chat(ctx,viewer,parts[0],x);respond("messages",v,e);return true}
 if len(parts)==3&&parts[0]=="social"&&parts[1]=="share"&&uuid.MatchString(parts[2]){if r.Method!="POST"||strictJSON(r,&struct{}{})!=nil{deny(w,400);return true};v,e:=p.Share(ctx,viewer,parts[2],h.XP);respond("postId",v,e);return true}
 return false
}
