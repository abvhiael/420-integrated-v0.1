package social
import("context";"net/http";"strings")
func(h *Handler)potopolyHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 p:=h.Potopoly;if p==nil{deny(w,404);return};const base="/v1/potopoly-rooms"
 if r.URL.Path==base{
  if r.Method=="GET"{v,e:=p.List(ctx,viewer);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"rooms":v});return}
  if r.Method=="POST"{var x struct{Visibility string `json:"visibility"`;Mode string `json:"mode"`;Count int `json:"count"`};if strictJSON(r,&x)!=nil{deny(w,400);return};v,e:=p.Create(ctx,viewer,x.Visibility,x.Mode,x.Count);if e!=nil{classicRoomError(w,e);return};writeJSON(w,201,map[string]any{"room":v});return}
  deny(w,405);return
 }
 if h.potopolySocialHTTP(ctx,w,r,viewer){return}
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/");if len(parts)<1||!uuid.MatchString(parts[0]){deny(w,404);return}
 if len(parts)==1&&r.Method=="GET"{v,e:=p.Get(ctx,viewer,parts[0]);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"room":v});return}
 if len(parts)==2&&parts[1]=="change"&&r.Method=="POST"{var x PotopolyChange;if strictJSON(r,&x)!=nil{deny(w,400);return};v,e:=p.Change(ctx,viewer,parts[0],x);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"room":v});return}
 deny(w,404)
}
