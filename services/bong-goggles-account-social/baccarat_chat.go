package social
import("context";"net/http";"strconv")
func (b *BaccaratTables) Chat(ctx context.Context,viewer,id string,after int64,requestID,body string)(ClassicRoomChat,error){
 out:=ClassicRoomChat{RoomID:id,Messages:[]ClassicRoomMessage{}}
 if !uuid.MatchString(viewer)||!uuid.MatchString(id)||after<0||after>9007199254740991||requestID!=""&&(!uuid.MatchString(requestID)||!safeText(body,500,false))||requestID==""&&body!=""{return out,ErrInvalid}
 tx,e:=b.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 s,e:=bacRead(ctx,tx,id);if e!=nil{return out,e};if e=bacLockMembers(ctx,tx,s,viewer,"");e!=nil{return out,e};if e=bacAccess(ctx,tx,s,viewer);e!=nil{return out,e};if s.Phase=="CLOSED"||bacIndex(s,viewer)<0{return out,ErrNotFound}
 return classicChatTransaction(ctx,tx,viewer,id,after,requestID,body,"baccarat","bg_account_social.classic_table_messages")
}
func(h *Handler) baccaratChatHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer,id string){
 q:=r.URL.Query();if len(q)!=1||len(q["after"])!=1{deny(w,400);return};after,e:=strconv.ParseInt(q.Get("after"),10,64);if e!=nil||after<0{deny(w,400);return}
 var in struct{RequestID string `json:"requestId"`;Body string `json:"body"`}
 if r.Method=="POST"{if strictJSON(r,&in)!=nil||in.RequestID==""{deny(w,400);return}}else if r.Method!="GET"{deny(w,405);return}
 v,e:=h.Baccarat.Chat(ctx,viewer,id,after,in.RequestID,in.Body);if e!=nil{classicRoomError(w,e);return};writeJSON(w,200,map[string]any{"chat":v,"onChain":false,"wager":false,"rewards":false,"playable":false})
}
