package social
import("context";"encoding/json";"net/http";"strings")
func(h *Handler)EnableRummy(ctx context.Context)error{if h==nil||h.Store==nil||h.Rooms==nil||h.Rooms.Store!=h.Store||h.Rummy!=nil{return ErrInvalid};if e:=h.Store.ReadyRummy(ctx);e!=nil{return e};h.Rummy=&RummyMatches{Store:h.Store};return nil}
func(s *Store)ReadyRummy(ctx context.Context)error{
 var ok bool;e:=s.DB.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid=to_regclass('bg_account_social.classic_rooms') AND conname='classic_rooms_game_id_check' AND convalidated AND position('rummy' in pg_get_constraintdef(oid))>0)").Scan(&ok);if e!=nil{return e};if !ok{return ErrUnavailable}
 for _,name:=range []string{"config","ready","matches","seats","events","requests","hands","results","statistics","rematches"}{
 table:="bg_account_social.rummy_"+name
 if e=s.DB.QueryRowContext(ctx,"SELECT COALESCE(has_table_privilege(current_user,to_regclass($1),'SELECT'),false) AND COALESCE(has_table_privilege(current_user,to_regclass($1),'INSERT'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass($1),'DELETE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass($1),'TRUNCATE'),false)",table).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}
 }
 for table,columns:=range map[string][]string{"config":{"variant","kind","target"},"ready":{"revision","ready","avatar"},"matches":{"revision","status","state","digest","work_at","updated_at"}}{for _,col:=range columns{if e=s.DB.QueryRowContext(ctx,"SELECT COALESCE(has_column_privilege(current_user,to_regclass($1),$2,'UPDATE'),false)","bg_account_social.rummy_"+table,col).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}}
 for table,cols:=range map[string][]string{"config":{"room_id"},"ready":{"room_id","subject"},"matches":{"id","room_id"}}{for _,col:=range cols{if e=s.DB.QueryRowContext(ctx,"SELECT NOT COALESCE(has_column_privilege(current_user,to_regclass($1),$2,'UPDATE'),false)","bg_account_social.rummy_"+table,col).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}}
 for _,table:=range []string{"seats","events","requests","hands","results","statistics","rematches"}{if e=s.DB.QueryRowContext(ctx,"SELECT NOT COALESCE(has_any_column_privilege(current_user,to_regclass($1),'UPDATE'),false)","bg_account_social.rummy_"+table).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}
 return nil
}
func(h *Handler)rummyHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 s:=h.Rummy;if s==nil{deny(w,404);return};const base="/v1/rummy-matches"
 respond:=func(v any,e error,code int){if e!=nil{classicRoomError(w,e);return};writeJSON(w,code,v)}
 if r.URL.Path==base{switch r.Method{case "GET":v,e:=s.List(ctx,viewer);respond(map[string]any{"matches":v},e,200);case "POST":var x struct{RoomID string `json:"roomId"`};if strictJSON(r,&x)!=nil{deny(w,400);return};v,e:=s.Start(ctx,viewer,x.RoomID);respond(map[string]any{"match":v},e,201);default:deny(w,405)};return}
 if r.URL.Path==base+"/history"&&r.Method=="GET"{v,e:=s.History(ctx,viewer);respond(v,e,200);return}
 p:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/")
 if len(p)==3&&p[0]=="rooms"&&uuid.MatchString(p[1]){
  if p[2]=="ready"&&r.Method=="GET"{v,e:=s.Lobby(ctx,viewer,p[1]);respond(v,e,200);return}
  if p[2]=="ready"&&r.Method=="POST"{var x struct{ExpectedRevision int64 `json:"expectedRevision"`;Ready *bool `json:"ready"`;Avatar string `json:"avatar"`};if strictJSON(r,&x)!=nil||x.Ready==nil{deny(w,400);return};v,e:=s.SetReady(ctx,viewer,p[1],x.ExpectedRevision,*x.Ready,x.Avatar);respond(v,e,200);return}
  if p[2]=="config"&&r.Method=="POST"{var x struct{ExpectedRevision int64 `json:"expectedRevision"`;Config json.RawMessage `json:"config"`};if strictJSON(r,&x)!=nil{deny(w,400);return};c,ok:=rummyWireConfig(x.Config);if !ok{deny(w,400);return};v,e:=s.Configure(ctx,viewer,p[1],x.ExpectedRevision,c);respond(v,e,200);return}
 }
 if len(p)==1&&uuid.MatchString(p[0])&&r.Method=="GET"{v,e:=s.Get(ctx,viewer,p[0]);respond(map[string]any{"match":v},e,200);return}
 if len(p)==2&&uuid.MatchString(p[0])&&p[1]=="rematch"&&r.Method=="POST"{var x struct{RequestID string `json:"requestId"`};if strictJSON(r,&x)!=nil{deny(w,400);return};v,e:=s.Rematch(ctx,viewer,p[0],x.RequestID);respond(map[string]any{"room":v},e,201);return}
 if len(p)==2&&uuid.MatchString(p[0])&&p[1]=="action"&&r.Method=="POST"{var raw map[string]json.RawMessage;var x RummyRequest;if strictJSON(r,&raw)!=nil||len(raw)!=5{deny(w,400);return};for _,k:=range []string{"version","requestId","expectedRevision","type","payload"}{if raw[k]==nil{deny(w,400);return}};if json.Unmarshal(rummyJSON(raw),&x)!=nil{deny(w,400);return};v,e:=s.Act(ctx,viewer,p[0],x);respond(map[string]any{"match":v},e,200);return}
 deny(w,404)
}

// Validate nested configuration keys before typed decoding; encoding/json otherwise
// accepts duplicate or case-insensitive aliases within the authorization-sensitive object.
func rummyWireConfig(raw json.RawMessage)(RummyConfig,bool){var c RummyConfig;var fields map[string]json.RawMessage;if !json.Valid(raw)||!noDuplicateJSON(raw)||json.Unmarshal(raw,&fields)!=nil||len(fields)!=3{return c,false};for _,k:=range []string{"variant","kind","target"}{if fields[k]==nil{return c,false}};if json.Unmarshal(raw,&c)!=nil||!rummyConfigOK(c){return c,false};return c,true}
