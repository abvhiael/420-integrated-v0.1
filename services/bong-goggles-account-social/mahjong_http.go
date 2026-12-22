package social

import (
 "bytes"
 "context"
 "net/http"
 "strings"
)

func newMahjongJSONRequest(raw []byte)(*http.Request,error){
 r,e:=http.NewRequest("POST","https://bonggoggles.420integrated.org/",bytes.NewReader(raw));if e!=nil{return nil,e};r.Header.Set("Content-Type","application/json");return r,nil
}
func(h *Handler)mahjongHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 s:=h.Mahjong;if s==nil{deny(w,404);return}
 const base="/v1/mahjong-matches"
 if r.URL.Path==base{
  switch r.Method{
  case "GET":a,e:=s.List(ctx,viewer);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"matches":a})
  case "POST":var a struct{RoomID string `json:"roomId"`};if strictJSON(r,&a)!=nil{deny(w,400);return};v,e:=s.Start(ctx,viewer,a.RoomID);if e!=nil{classicRoomError(w,e);return};writeJSON(w,201,map[string]any{"match":v})
  default:deny(w,405)
  };return
 }
 p:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/");
 if h.mahjongSocialHTTP(ctx,w,r,viewer,p){return}
 if len(p)<1||!uuid.MatchString(p[0]){deny(w,404);return}
 if len(p)==1&&r.Method=="GET"{v,e:=s.Get(ctx,viewer,p[0]);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"match":v});return}
 if len(p)==2&&p[1]=="action"&&r.Method=="POST"{var a MahjongAction;if strictJSON(r,&a)!=nil{deny(w,400);return};v,e:=s.Act(ctx,viewer,p[0],a);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"match":v});return}
 deny(w,404)
}
