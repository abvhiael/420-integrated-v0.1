//go:build account420_integration

package social

import (
 "encoding/json"
 "net/http"
 "reflect"
 "strings"
 "testing"
 "context"
 "fmt"
)

func TestBG83MoveHistory(t *testing.T){
 _,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.233")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.234")
 room:=bg73Room(t,h,a,"match-7","public")
 code,room:=bc05Change(t,h,b,room.ID,room.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
 s:=bc06Start(t,h,a,room.ID)
 path:="/v1/classic-sessions/"+s.ID+"/backgammon-history"
 cookies:=[]*http.Cookie{a,b}
 read:=func(handler *Handler,c *http.Cookie,high int64)[]BackgammonHistoryEntry{
  t.Helper()
  var after int64
  out:=[]BackgammonHistoryEntry{}
  for after<high{
   w:=request(handler,"GET",fmt.Sprintf("%s?after=%d",path,after),"",c)
   if w.Code!=200{t.Fatal("history",w.Code,w.Body.String())}
   if strings.Contains(w.Body.String(),"\"seed\"")||strings.Contains(w.Body.String(),"\"counter\""){t.Fatal("private entropy exposed")}
   var p struct{SessionID string;Entries []BackgammonHistoryEntry;Next,Sequence int64;OnChain,Wager,Rewards bool}
   if e:=json.Unmarshal(w.Body.Bytes(),&p);e!=nil||p.SessionID!=s.ID||p.Sequence!=high||p.Next<=after||p.Next>high||p.Next-after>50||p.OnChain||p.Wager||p.Rewards{t.Fatal("history envelope",e,p)}
   for _,entry:=range p.Entries{if entry.Sequence<=after||entry.Sequence>p.Next{t.Fatal("page boundary",entry)}}
   out=append(out,p.Entries...);after=p.Next
  }
  return out
 }
 for _,query:=range []string{"?after=-1","?after=0&after=1","?after=0&other=1","?after="}{if w:=request(h,"GET",path+query,"",a);w.Code!=400{t.Fatal("invalid cursor",query,w.Code)}}
 opening:=read(h,a,1)
 if len(opening)==0||opening[len(opening)-1].Kind!="opening-roll"{t.Fatal("opening",opening)}
 for i:=0;i<55&&s.Status=="active";i++{
  actor:=cookies[*s.TurnSeat];legal:=bg73Actions(t,h,actor,s)
  move:=legal[0]
  for _,raw:=range legal{var command backgammonDiceAction;_ =json.Unmarshal(raw,&command);if command.Type!="double"&&command.Type!="drop"{move=raw;break}}
  s=bg73Move(t,h,actor,s,move)
  if i%25==24{bg73AdvanceWindow(t,h)}
 }
 if s.Status!="active"||s.Sequence<=50{t.Fatal("pagination fixture did not reach active revision",s.Sequence,s.Status)}
 before:=read(h,a,s.Sequence)
 if !reflect.DeepEqual(before,read(h,b,s.Sequence)){t.Fatal("participant history divergence")}
 seen:=map[string]bool{}
 for _,entry:=range before{seen[entry.Kind]=true}
 if !seen["move"]||!seen["roll"]{t.Fatal("missing committed moves or rolls",seen)}
 if w:=request(h,"GET",path,"",outsider);w.Code!=404{t.Fatal("outsider",w.Code)}
 if w:=request(h,"GET",path,"");w.Code!=401{t.Fatal("anonymous",w.Code)}
 if w:=request(h,"GET",path+"?after=999999","",a);w.Code!=409{t.Fatal("future cursor",w.Code)}
 if w:=bc06Act(t,h,b,s.ID,"resign",s.Sequence+1,nil,bc06ActionID(t));w.Code!=200{t.Fatal("resign",w.Code,w.Body.String())}
 s=bg73Read(t,h,a,s.ID)
 fresh:=*h;fresh.Sessions=&ClassicSessions{Store:h.Sessions.Store,Rooms:h.Sessions.Rooms,Rules:h.Sessions.Rules}
 if e:=fresh.Sessions.VerifyRules(context.Background(),s.ID);e!=nil{t.Fatal(e)}
 after:=read(&fresh,a,s.Sequence)
 if len(after)!=len(before)+1||!reflect.DeepEqual(after[:len(before)],before){t.Fatal("cold history changed")}
 last:=after[len(after)-1]
 if last.Kind!="resigned"||last.Seat!=1||last.Winner==nil||*last.Winner!=0{t.Fatal("resignation",last)}
}
