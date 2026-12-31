package social

import (
 "context"
 "errors"
 "net/http"
 "strings"
 "strconv"
)

// All routes use the existing 420ID session introspection, Origin/CSRF
// restrictions, strict JSON decoder and subject-keyed rate limits.
func (h *Handler) classicRoomsHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 if h.Rooms==nil{deny(w,404);return}
 path:=r.URL.Path
 if path=="/v1/classic-rooms"{
  if r.Method=="GET"{
   rooms,e:=h.Rooms.List(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
   writeJSON(w,200,map[string]any{"rooms":rooms,"onChain":false,"wager":false,"rewards":false,"playable":false});return
  }
  if r.Method=="POST"{
   var req struct{
    GameID string `json:"gameId"`
    Visibility string `json:"visibility"`
    SeatCount int `json:"seatCount"`
    Format string `json:"format,omitempty"`
   }
   if strictJSON(r,&req)!=nil{deny(w,400);return}
   if req.GameID=="45s"&&h.FortyFives==nil{deny(w,404);return}
   if req.GameID=="rummy"&&h.Rummy==nil{deny(w,404);return}
   room,e:=h.Rooms.CreateWithFormat(ctx,viewer,req.GameID,req.Visibility,req.SeatCount,req.Format)
   if e!=nil{classicRoomError(w,e);return}
   writeJSON(w,201,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
  }
  deny(w,405);return
 }
 if path=="/v1/classic-rooms/friends"{
  if r.Method!="GET"{deny(w,405);return}
  friends,e:=h.Rooms.Friends(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"friends":friends,"onChain":false});return
 }
 if !strings.HasPrefix(path,"/v1/classic-rooms/"){deny(w,404);return}
 parts:=strings.Split(strings.TrimPrefix(path,"/v1/classic-rooms/"),"/")
 if len(parts)<1||len(parts)>2||!uuid.MatchString(parts[0]){deny(w,404);return}
 id:=parts[0]
 if len(parts)==1&&r.Method=="GET"{
  room,e:=h.Rooms.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if len(parts)==2&&parts[1]=="chat-control"{
  if !h.ClassicCommunicationsEnabled{deny(w,404);return}
  if r.Method!="GET"&&r.Method!="POST"{deny(w,405);return}
  if !h.rate(ctx,"tb08-chat-control",viewer,40){deny(w,429);return}
  var action TBChatControl
  if r.Method=="POST"{if strictJSON(r,&action)!=nil||action.Action==""{deny(w,400);return}}
  if len(r.URL.Query())!=0{deny(w,400);return}
  state,e:=h.Rooms.TarabishChatControl(ctx,viewer,id,action);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"moderation":state,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="chat"{
  if !h.ClassicCommunicationsEnabled{deny(w,404);return}
  if r.Method!="GET"&&r.Method!="POST"{deny(w,405);return}
  var after int64;var req struct{RequestID string `json:"requestId"`;Body string `json:"body"`}
  if r.Method=="POST"{if strictJSON(r,&req)!=nil||!uuid.MatchString(req.RequestID){deny(w,400);return}}
  if q:=r.URL.Query();len(q)>0{v,ok:=q["after"];if len(q)!=1||!ok||len(v)!=1{deny(w,400);return};var e error;after,e=strconv.ParseInt(v[0],10,64);if e!=nil||after<0{deny(w,400);return}}
  page,e:=h.Rooms.Chat(ctx,viewer,id,after,req.RequestID,req.Body);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"chat":page,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if len(parts)==2&&parts[1]=="presence"{
  if !h.ClassicCommunicationsEnabled{deny(w,404);return}
  if r.Method!="GET"&&r.Method!="POST"{deny(w,405);return}
  if r.Method=="POST"&&strictJSON(r,&struct{}{})!=nil{deny(w,400);return}
  state,e:=h.Rooms.Presence(ctx,viewer,id,r.Method=="POST")
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"presence":state,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if len(parts)==2&&parts[1]=="change"&&r.Method=="POST"{
  var req RoomChange
  if strictJSON(r,&req)!=nil{deny(w,400);return}
  room,e:=h.Rooms.Change(ctx,viewer,id,req)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 deny(w,404)
}
func classicRoomError(w http.ResponseWriter,e error){
 switch{
 case errors.Is(e,ErrInvalid):deny(w,400)
 case errors.Is(e,ErrNotFound):deny(w,404)
 case errors.Is(e,ErrForbidden):deny(w,403)
 case errors.Is(e,ErrConflict):deny(w,409)
 default:deny(w,503)
 }
}
