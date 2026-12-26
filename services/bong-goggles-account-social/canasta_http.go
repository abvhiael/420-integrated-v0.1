package social

import("context";"net/http";"strings")

// Invoked only after the established same-origin 420ID session and CSRF checks.
func(h *Handler)canastaHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 s:=h.Canasta;if s==nil{deny(w,404);return};const base="/v1/canasta-matches"
 if r.URL.Path==base{
  switch r.Method{case "GET":v,e:=s.List(ctx,viewer);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"matches":v})
  case "POST":var a struct{RoomID string `json:"roomId"`};if strictJSON(r,&a)!=nil{deny(w,400);return};v,e:=s.Start(ctx,viewer,a.RoomID);if e!=nil{classicRoomError(w,e);return};writeJSON(w,201,map[string]any{"match":v})
  default:deny(w,405)};return
 }
 if r.URL.Path==base+"/history"&&r.Method=="GET"{if !h.rate(ctx,"canasta-history",viewer,20){deny(w,429);return};v,e:=s.History(ctx,viewer);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,v);return}
 if r.URL.Path==base+"/rooms"&&r.Method=="GET"{v,e:=h.Rooms.ListCanasta(ctx,viewer);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"rooms":v});return}
 p:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/")
 if len(p)==3&&p[0]=="rooms"&&uuid.MatchString(p[1])&&p[2]=="ready"{
  if r.Method=="GET"{v,e:=s.Ready(ctx,viewer,p[1]);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"ready":v});return}
  if r.Method=="POST"{var a struct{ExpectedRevision int64 `json:"expectedRevision"`;Ready *bool `json:"ready"`;Avatar string `json:"avatar"`};if strictJSON(r,&a)!=nil||a.Ready==nil{deny(w,400);return};v,e:=s.SetReady(ctx,viewer,p[1],a.ExpectedRevision,*a.Ready,a.Avatar);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"ready":v});return}
 }
 if len(p)<1||!uuid.MatchString(p[0]){deny(w,404);return}
 if len(p)==1&&r.Method=="GET"{v,e:=s.Get(ctx,viewer,p[0]);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"match":v});return}
 if len(p)==2&&p[1]=="rematch"&&r.Method=="POST"{var a struct{RequestID string `json:"requestId"`};if strictJSON(r,&a)!=nil{deny(w,400);return};v,e:=s.Rematch(ctx,viewer,p[0],a.RequestID);if e!=nil{classicRoomError(w,e);return};writeJSON(w,201,map[string]any{"room":v});return}
 if len(p)==2&&p[1]=="action"&&r.Method=="POST"{var a CanastaAction;if strictJSON(r,&a)!=nil{deny(w,400);return};v,e:=s.Act(ctx,viewer,p[0],a);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"match":v});return}
 deny(w,404)
}
