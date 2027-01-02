package social
import("context";"net/http";"strings";"strconv")
func(h *Handler)EnableBaccarat(ctx context.Context)error{
 if h==nil||h.Store==nil||h.Baccarat!=nil{return ErrInvalid}
 var ok bool
 for _,table:=range []string{"bac_tables","bac_requests","bac_rounds"}{if e:=h.Store.DB.QueryRowContext(ctx,"SELECT COALESCE(has_table_privilege(current_user,to_regclass($1),'SELECT'),false) AND COALESCE(has_table_privilege(current_user,to_regclass($1),'INSERT'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass($1),'DELETE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass($1),'TRUNCATE'),false)","bg_account_social."+table).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}
 for _,column:=range []string{"state","revision","due_at"}{if e:=h.Store.DB.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,'bg_account_social.bac_tables',$1,'UPDATE')",column).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}
 for _,table:=range []string{"bac_requests","bac_rounds"}{if e:=h.Store.DB.QueryRowContext(ctx,"SELECT NOT COALESCE(has_any_column_privilege(current_user,to_regclass($1),'UPDATE'),false)","bg_account_social."+table).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}
 for _,column:=range []string{"id","host","visibility","created_at"}{if e:=h.Store.DB.QueryRowContext(ctx,"SELECT NOT has_column_privilege(current_user,'bg_account_social.bac_tables',$1,'UPDATE')",column).Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable}}
 if e:=h.Store.DB.QueryRowContext(ctx,"SELECT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_table_messages'),'SELECT'),false) AND COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_table_messages'),'INSERT'),false) AND NOT COALESCE(has_any_column_privilege(current_user,to_regclass('bg_account_social.classic_table_messages'),'UPDATE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_table_messages'),'DELETE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_table_messages'),'TRUNCATE'),false)").Scan(&ok);e!=nil{return e};if !ok{return ErrUnavailable};h.Baccarat=&BaccaratTables{Store:h.Store};return nil
}
func(h *Handler)baccaratHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 b:=h.Baccarat;if b==nil{deny(w,404);return};const base="/v1/baccarat-tables"
 if strings.HasSuffix(r.URL.Path,"/chat"){p:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/");if len(p)==2&&uuid.MatchString(p[0]){h.baccaratChatHTTP(ctx,w,r,viewer,p[0]);return}};if strings.HasSuffix(r.URL.Path,"/history")&&r.Method=="GET"{parts:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/");if len(parts)==2&&uuid.MatchString(parts[0]){q:=r.URL.Query();if len(q)!=1||len(q["after"])!=1{deny(w,400);return};after,e:=strconv.ParseInt(q.Get("after"),10,64);if e!=nil||after<0||strconv.FormatInt(after,10)!=q.Get("after"){deny(w,400);return};v,e:=b.History(ctx,viewer,parts[0],after);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,v);return}};if len(r.URL.Query())!=0{deny(w,400);return}
 respond:=func(v any,e error,code int){if e!=nil{classicRoomError(w,e);return};writeJSON(w,code,v)}
 if r.URL.Path==base+"/history"&&r.Method=="GET"{v,e:=b.HistorySessions(ctx,viewer);respond(map[string]any{"sessions":v},e,200);return}
 if r.URL.Path==base+"/friends"&&r.Method=="GET"{v,e:=(&ClassicRooms{Store:b.Store}).Friends(ctx,viewer);respond(map[string]any{"friends":v},e,200);return}
 if r.URL.Path==base{
 if r.Method=="GET"{v,e:=b.List(ctx,viewer);respond(map[string]any{"tables":v},e,200);return}
 if r.Method=="POST"{var x struct{Visibility string `json:"visibility"`;Capacity int `json:"capacity"`;Seconds int `json:"selectionSeconds"`;TournamentRounds int `json:"tournamentRounds,omitempty"`};if strictJSON(r,&x)!=nil{deny(w,400);return};v,e:=b.CreateConfigured(ctx,viewer,x.Visibility,x.Capacity,x.Seconds,x.TournamentRounds);respond(map[string]any{"table":v},e,201);return}
 deny(w,405);return}
 p:=strings.Split(strings.TrimPrefix(r.URL.Path,base+"/"),"/")
 if len(p)==1&&uuid.MatchString(p[0])&&r.Method=="GET"{v,e:=b.Get(ctx,viewer,p[0]);respond(map[string]any{"table":v},e,200);return}
 if len(p)==2&&uuid.MatchString(p[0])&&p[1]=="action"&&r.Method=="POST"{var c BACCommand;if strictJSON(r,&c)!=nil{deny(w,400);return};v,e:=b.Act(ctx,viewer,p[0],c);respond(map[string]any{"table":v},e,200);return};deny(w,404)
}
