package social
import(
 "context"
 "encoding/json"
 "net/http"
 "strings"
)
func(h *Handler)EnableFortyFives(ctx context.Context)error{
 if h==nil||h.Store==nil||h.Rooms==nil||h.Rooms.Store!=h.Store||h.FortyFives!=nil{return ErrInvalid}
 if e:=h.Store.ReadyFortyFives(ctx);e!=nil{return e}
 h.FortyFives=&FortyFivesMatches{Store:h.Store};return nil
}
func(s *Store)ReadyFortyFives(ctx context.Context)error{
 var ok bool
 for _,name:=range []string{"config","ready","matches","seats","events","requests","results","player_results","rematch_votes","rematches","appearance"}{
  if e:=s.DB.QueryRowContext(ctx,"SELECT COALESCE(has_table_privilege(current_user,to_regclass($1),'SELECT'),false) AND COALESCE(has_table_privilege(current_user,to_regclass($1),'INSERT'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass($1),'DELETE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass($1),'TRUNCATE'),false)","bg_account_social.ff_"+name).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}
 }
 for table,cols:=range map[string][]string{"config":{"rules","turn_seconds"},"ready":{"revision","ready"},"matches":{"revision","status","state","digest","work_at","updated_at"},"rematch_votes":{"vote"},"appearance":{"avatar","frame"}}{for _,col:=range cols{if e:=s.DB.QueryRowContext(ctx,"SELECT COALESCE(has_column_privilege(current_user,to_regclass($1),$2,'UPDATE'),false)","bg_account_social.ff_"+table,col).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}}
 for table,cols:=range map[string][]string{"config":{"room_id"},"ready":{"room_id","subject"},"matches":{"id","room_id"},"rematch_votes":{"match_id","subject"},"appearance":{"subject"}}{for _,col:=range cols{if e:=s.DB.QueryRowContext(ctx,"SELECT NOT COALESCE(has_column_privilege(current_user,to_regclass($1),$2,'UPDATE'),false)","bg_account_social.ff_"+table,col).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}}
 for _,table:=range []string{"seats","events","requests","results","player_results","rematches"}{if e:=s.DB.QueryRowContext(ctx,"SELECT NOT COALESCE(has_any_column_privilege(current_user,to_regclass($1),'UPDATE'),false)","bg_account_social.ff_"+table).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}
 if e:=s.DB.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid=to_regclass('bg_account_social.classic_rooms') AND conname='classic_rooms_seat_count_check' AND convalidated AND position('45s' in pg_get_constraintdef(oid))>0)").Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}
 return nil
}
func ffExactFields(raw json.RawMessage,keys ...string)bool{
 var m map[string]json.RawMessage;if !noDuplicateJSON(raw)||json.Unmarshal(raw,&m)!=nil||len(m)!=len(keys){return false}
 for _,k:=range keys{v,ok:=m[k];if !ok||string(v)=="null"{return false}};return true
}
func ffWireConfig(raw json.RawMessage)(FFConfig,bool){
 var c FFConfig;if !ffExactFields(raw,"preset","options","turnSeconds"){return c,false}
 var m map[string]json.RawMessage;_ =json.Unmarshal(raw,&m)
 if !ffExactFields(m["options"],"scoring","finish","robbing","renege","voluntaryTrump","aceHigh","doubleSweep","dealPackets"){return c,false}
 if json.Unmarshal(raw,&c)!=nil{return c,false};return c,true
}
func ffWireRequest(r *http.Request)(FFRequest,bool){
 var x FFRequest;var m map[string]json.RawMessage
 if strictJSON(r,&m)!=nil{return x,false}
 if len(m)!=4&&len(m)!=5{return x,false}
 for _,k:=range []string{"version","requestId","expectedRevision","type"}{if m[k]==nil||string(m[k])=="null"{return x,false}}
 if len(m)==5&&(m["card"]==nil||string(m["card"])=="null"){return x,false}
 b,e:=json.Marshal(m);if e!=nil||json.Unmarshal(b,&x)!=nil||!ffValidRequest(x){return x,false}
 if (x.Type=="play"||x.Type=="rob")!=(len(m)==5){return x,false}
 return x,true
}
func(h *Handler)fortyFivesHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 s:=h.FortyFives;if s==nil{deny(w,404);return};const base="/v1/forty-fives-matches"
 if len(r.URL.Query())!=0{deny(w,400);return}
 respond:=func(v any,e error,code int){if e!=nil{classicRoomError(w,e);return};writeJSON(w,code,v)}
 if r.URL.Path==base+"/rooms"&&r.Method=="GET"{v,e:=s.Rooms(ctx,viewer);respond(map[string]any{"rooms":v},e,200);return}
 if r.URL.Path==base+"/appearance"{
  if r.Method=="GET"{v,e:=s.Appearance(ctx,viewer,nil);respond(v,e,200);return}
  if r.Method=="POST"{var x struct{Avatar *int `json:"avatar"`;Frame *int `json:"frame"`};if strictJSON(r,&x)!=nil||x.Avatar==nil||x.Frame==nil{deny(w,400);return};v,e:=s.Appearance(ctx,viewer,&FFAppearance{*x.Avatar,*x.Frame});respond(v,e,200);return}
 }
 if r.URL.Path==base+"/history"&&r.Method=="GET"{v,e:=s.History(ctx,viewer);respond(v,e,200);return}
 if r.URL.Path==base{
  if r.Method!="POST"{deny(w,405);return}
  var x struct{RoomID string `json:"roomId"`;ExpectedRevision int64 `json:"expectedRevision"`}
  if strictJSON(r,&x)!=nil||!uuid.MatchString(x.RoomID)||x.ExpectedRevision<1{deny(w,400);return}
  v,e:=s.Start(ctx,viewer,x.RoomID,x.ExpectedRevision);respond(map[string]any{"match":v},e,201);return
 }
 p:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/")
 if len(p)==3&&p[0]=="rooms"&&uuid.MatchString(p[1]){
  if p[2]=="match"&&r.Method=="GET"{v,e:=s.ByRoom(ctx,viewer,p[1]);respond(map[string]any{"match":v},e,200);return}
  if p[2]=="ready"&&r.Method=="GET"{v,e:=s.Lobby(ctx,viewer,p[1]);respond(v,e,200);return}
  if p[2]=="ready"&&r.Method=="POST"{var x struct{ExpectedRevision int64 `json:"expectedRevision"`;Ready *bool `json:"ready"`};if strictJSON(r,&x)!=nil||x.ExpectedRevision<1||x.Ready==nil{deny(w,400);return};v,e:=s.Ready(ctx,viewer,p[1],x.ExpectedRevision,*x.Ready);respond(v,e,200);return}
  if p[2]=="config"&&r.Method=="POST"{var x struct{ExpectedRevision int64 `json:"expectedRevision"`;Config json.RawMessage `json:"config"`};if strictJSON(r,&x)!=nil||x.ExpectedRevision<1{deny(w,400);return};c,ok:=ffWireConfig(x.Config);if !ok{deny(w,400);return};v,e:=s.Configure(ctx,viewer,p[1],x.ExpectedRevision,c);respond(v,e,200);return}
 }
 if len(p)==2&&uuid.MatchString(p[0])&&p[1]=="appearance"&&r.Method=="GET"{v,e:=s.MatchAppearance(ctx,viewer,p[0]);respond(map[string]any{"appearance":v},e,200);return}
 if len(p)==2&&uuid.MatchString(p[0])&&p[1]=="rematch"{
  if r.Method=="GET"{v,e:=s.Rematch(ctx,viewer,p[0],nil);respond(v,e,200);return}
  if r.Method=="POST"{var x struct{Vote *bool `json:"vote"`};if strictJSON(r,&x)!=nil||x.Vote==nil{deny(w,400);return};v,e:=s.Rematch(ctx,viewer,p[0],x.Vote);respond(v,e,200);return}
 }
 if len(p)==1&&uuid.MatchString(p[0])&&r.Method=="GET"{v,e:=s.Get(ctx,viewer,p[0]);respond(map[string]any{"match":v},e,200);return}
 if len(p)==2&&uuid.MatchString(p[0])&&p[1]=="action"&&r.Method=="POST"{x,ok:=ffWireRequest(r);if !ok{deny(w,400);return};v,e:=s.Act(ctx,viewer,p[0],x);respond(map[string]any{"match":v},e,200);return}
 deny(w,404)
}
