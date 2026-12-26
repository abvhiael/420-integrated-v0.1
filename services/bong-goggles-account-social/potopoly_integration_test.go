//go:build account420_integration

package social
import(
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "os/exec"
 "path/filepath"
 "reflect"
 "sync"
 "testing"
)
const pt11Base="/v1/potopoly-rooms"
type pt11View struct{
 ID string; Revision int64; Status string; Mode string; MatchID string `json:"matchId"`; Seat int; Actor int
 State json.RawMessage; Result json.RawMessage; Seats []PotopolySeat
 Actions []struct{Kind string; Amount int; Space int; Card int}
}
func pt11Decode(t *testing.T,v map[string]any)pt11View{t.Helper();raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};var out pt11View;if e=json.Unmarshal(raw,&out);e!=nil{t.Fatal(e)};return out}
func pt11ID(t *testing.T)string{t.Helper();id,e:=newID();if e!=nil{t.Fatal(e)};return id}
func pt11Intent(kind string,fields map[string]any)json.RawMessage{if fields==nil{fields=map[string]any{}};fields["kind"]=kind;b,_:=json.Marshal(fields);return b}
func pt11Fixture(t *testing.T)(*Store,*Handler,[]string,[]*http.Cookie){
 t.Helper();store,h,broker,ids,cookies:=mjFixture(t);for len(ids)<9{id:=pt11ID(t);ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",170+len(ids))))}
 node,e:=exec.LookPath("node");if e!=nil{t.Fatal(e)};node,e=filepath.Abs(node);if e!=nil{t.Fatal(e)};runner,e:=filepath.Abs("potopoly-engine-runner.mjs");if e!=nil{t.Fatal(e)}
 h.Potopoly=&PotopolyService{store,node,runner,make(chan struct{},4)}
 return store,h,ids,cookies
}
func pt11Cleanup(t *testing.T,s *Store,id string){t.Helper();t.Cleanup(func(){for _,table:=range []string{"potopoly_chat_reports","potopoly_chat_hidden","potopoly_chat","potopoly_social_facts","potopoly_results","potopoly_checkpoints"}{_,_=s.DB.Exec("DELETE FROM bg_account_social."+table+" WHERE room_id=$1",id)};_,_=s.DB.Exec("DELETE FROM bg_account_social.potopoly_events WHERE room_id=$1",id);_,_=s.DB.Exec("DELETE FROM bg_account_social.potopoly_rooms WHERE id=$1",id)})}
func pt11Change(t *testing.T,p *PotopolyService,viewer,id string,revision int64,action string,seat int,extra func(*PotopolyChange))pt11View{
 t.Helper();x:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:revision,Action:action,Seat:seat};if extra!=nil{extra(&x)};v,e:=p.Change(context.Background(),viewer,id,x);if e!=nil{t.Fatalf("%s %d: %v",action,revision,e)};return pt11Decode(t,v)
}
func pt11Get(t *testing.T,p *PotopolyService,viewer,id string)pt11View{t.Helper();v,e:=p.Get(context.Background(),viewer,id);if e!=nil{t.Fatal(e)};return pt11Decode(t,v)}
func TestPT11RoomMatrixAndConcurrentActions(t *testing.T){
 store,h,ids,cookies:=pt11Fixture(t);p:=h.Potopoly;ctx:=context.Background()
 if w:=request(h,"GET",pt11Base,"");w.Code!=401{t.Fatal("guest",w.Code)}
 if w:=request(h,"POST",pt11Base,body(map[string]any{"visibility":"public","mode":"Classic","count":9}),cookies[0]);w.Code!=400{t.Fatal("invalid count",w.Code)}
 for n:=2;n<=8;n++{t.Run(fmt.Sprint(n),func(t *testing.T){
  v,e:=p.Create(ctx,ids[0],"public","Classic",n);if e!=nil{t.Fatal(e)};r:=pt11Decode(t,v);pt11Cleanup(t,store,r.ID);id:=r.ID
  humans:=2;if n==8{humans=8}
  for i:=1;i<n;i++{if i<humans{r=pt11Change(t,p,ids[i],id,r.Revision,"join",i,nil)}else{r=pt11Change(t,p,ids[0],id,r.Revision,"bot",i,func(x *PotopolyChange){x.Level=[]string{"Easy","Medium","Hard"}[i%3]})}}
  token:=15;r=pt11Change(t,p,ids[0],id,r.Revision,"token",0,func(x *PotopolyChange){x.Token=&token})
  if _,e=p.Change(ctx,ids[0],id,PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"start"});e==nil{t.Fatal("start without readiness")}
  for i:=0;i<humans;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)}
  r=pt11Change(t,p,ids[0],id,r.Revision,"start",0,nil);if r.Status!="active"||r.Actor!=0||len(r.Seats)!=n{t.Fatal("start",r)}
  for i:=0;i<humans;i++{w:=request(h,"GET",pt11Base+"/"+id,"",cookies[i]);if w.Code!=200{t.Fatal(w.Code,w.Body.String())};var out struct{Room pt11View};if e=json.Unmarshal(w.Body.Bytes(),&out);e!=nil{t.Fatal(e)};if out.Room.Revision!=r.Revision||out.Room.Seat!=i||!reflect.DeepEqual(out.Room.State,r.State){t.Fatal("client divergence",i)};var state map[string]any;_ = json.Unmarshal(out.Room.State,&state);for _,k:=range []string{"decks","releaseOwners","payments"}{if _,ok:=state[k];ok{t.Fatal("private state exposed",k)}}}
  if w:=request(h,"GET",pt11Base+"/"+id,"",cookies[8]);w.Code!=404{t.Fatal("spectator state",w.Code)}
  // Two distinct concurrent requests at one revision: exactly one commits.
  x:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("offer-trade",map[string]any{"other":1,"giveCash":50})}
  y:=x;y.RequestID=pt11ID(t);y.Intent=pt11Intent("offer-trade",map[string]any{"other":1,"giveCash":60})
  var wg sync.WaitGroup;result:=make(chan error,2);for _,a:=range []PotopolyChange{x,y}{wg.Add(1);go func(a PotopolyChange){defer wg.Done();_,e:=p.Change(ctx,ids[0],id,a);result<-e}(a)};wg.Wait();close(result);success:=0;for e:=range result{if e==nil{success++}else if e!=ErrConflict{t.Fatal("race",e)}};if success!=1{t.Fatal("concurrent trade",success)}
  r=pt11Get(t,p,ids[1],id);if r.Actor!=1{t.Fatal("trade actor",r.Actor)}
  accept:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("accept-trade",nil)}
  before:=r.Revision;for i:=0;i<2;i++{v,e=p.Change(ctx,ids[1],id,accept);if e!=nil{t.Fatal(e)};r=pt11Decode(t,v);if r.Revision!=before+1{t.Fatal("duplicate settlement")}}
  var state struct{Players []struct{Cash int}};_ = json.Unmarshal(r.State,&state);if state.Players[0].Cash+state.Players[1].Cash!=3000||state.Players[0].Cash>=1500{t.Fatal("trade settlement")}
  // Fresh service instance restores exact revision and state after process restart.
  restarted:=&PotopolyService{store,p.Node,p.Runner,make(chan struct{},4)};if got:=pt11Get(t,restarted,ids[0],id);got.Revision!=r.Revision||!reflect.DeepEqual(got.State,r.State){t.Fatal("cold recovery")}
  if _,e=p.Change(ctx,ids[0],id,PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("roll",map[string]any{"d1":6,"d2":6})});e!=ErrInvalid{t.Fatal("client dice accepted",e)}
  // Real server rolls reach a property auction; use legitimate actions until then.
  for k:=0;k<60;k++{r=pt11Get(t,p,ids[0],id);var s struct{Phase string};_ = json.Unmarshal(r.State,&s);if s.Phase=="buy"{break}
   actor:=r.Actor;if actor>=humans{if _,e=store.DB.Exec("UPDATE bg_account_social.potopoly_rooms SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1",id);e!=nil{t.Fatal(e)};if e=p.Work(ctx);e!=nil{t.Fatal(e)};continue}
   av:=pt11Get(t,p,ids[actor],id);if len(av.Actions)==0{t.Fatal("missing action",s.Phase)};kind:=av.Actions[0].Kind;fields:=map[string]any{};if kind=="bid"{fields["amount"]=av.Actions[0].Amount};if kind=="use-release"{fields["card"]=av.Actions[0].Card};r=pt11Change(t,p,ids[actor],id,av.Revision,"act",0,func(x *PotopolyChange){x.Intent=pt11Intent(kind,fields)})
  }
  var s struct{Phase string};_ = json.Unmarshal(r.State,&s);if s.Phase!="buy"{t.Fatal("auction setup",s.Phase)}
  if r.Actor>=humans{return};r=pt11Change(t,p,ids[r.Actor],id,r.Revision,"act",0,func(x *PotopolyChange){x.Intent=pt11Intent("auction",nil)})
  if r.Actor<humans{actor:=r.Actor;av:=pt11Get(t,p,ids[actor],id);if len(av.Actions)==0||av.Actions[0].Kind!="bid"{t.Fatal("bid missing")};a:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("bid",map[string]any{"amount":av.Actions[0].Amount})};b:=a;b.RequestID=pt11ID(t);b.Intent=pt11Intent("bid",map[string]any{"amount":av.Actions[0].Amount+1});ch:=make(chan error,2);go func(){_,e:=p.Change(ctx,ids[actor],id,a);ch<-e}();go func(){_,e:=p.Change(ctx,ids[actor],id,b);ch<-e}();won:=0;for i:=0;i<2;i++{e:=<-ch;if e==nil{won++}else if e!=ErrConflict{t.Fatal(e)}};if won!=1{t.Fatal("concurrent bid",won)}}
 })}
}
func TestPT11PrivateTimeoutAndRematch(t *testing.T){
 store,h,ids,_:=pt11Fixture(t);p:=h.Potopoly;ctx:=context.Background()
 v,e:=p.Create(ctx,ids[0],"private","Quick Hit",2);if e!=nil{t.Fatal(e)};r:=pt11Decode(t,v);id:=r.ID;pt11Cleanup(t,store,id)
 if _,e=p.Get(ctx,ids[1],id);e!=ErrNotFound{t.Fatal("private disclosure",e)}
 if e=store.Relationship(ctx,ids[0],ids[1],"follow",true);e!=nil{t.Fatal(e)};if e=store.Relationship(ctx,ids[1],ids[0],"follow",true);e!=nil{t.Fatal(e)}
 r=pt11Change(t,p,ids[0],id,r.Revision,"invite",1,func(x *PotopolyChange){x.Target=ids[1]});if _,e=p.Get(ctx,ids[1],id);e!=nil{t.Fatal(e)}
 r=pt11Change(t,p,ids[1],id,r.Revision,"join",1,nil)
 for i:=0;i<2;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)};r=pt11Change(t,p,ids[0],id,r.Revision,"start",0,nil);first:=r.MatchID
 // Drive actual timeout worker through a complete legal Quick Hit match.
 for k:=0;k<500&&r.Status!="complete";k++{if _,e=store.DB.Exec("UPDATE bg_account_social.potopoly_rooms SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1",id);e!=nil{t.Fatal(e)};if e=p.Work(ctx);e!=nil{t.Fatal(e)};next:=pt11Get(t,p,ids[0],id);if next.Revision!=r.Revision+1{t.Fatal("worker did not commit")};r=next}
 if r.Status!="complete"||string(r.Result)=="null"{t.Fatal("timeout match not complete")}
 final:=r.Revision;for i:=0;i<2;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)};r=pt11Change(t,p,ids[0],id,r.Revision,"rematch",0,nil)
 if r.MatchID==first||r.Status!="active"{t.Fatal("rematch",r)}
 var count int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.potopoly_events WHERE room_id=$1 AND revision<=$2",id,final).Scan(&count);e!=nil||int64(count)!=final{t.Fatal("journal",count,e)}
}
