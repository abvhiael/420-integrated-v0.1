package social

import (
 "encoding/binary"
 "encoding/json"
 "testing"
)

func TestBackgammonMoveHistoryProjection(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 covered:=map[string]bool{}
 for n:=uint64(0);n<32;n++{
  var seed [32]byte;binary.BigEndian.PutUint64(seed[:8],n)
  initial,e:=a.initialConfigured(seed,2,"match-7");if e!=nil{t.Fatal(e)}
  state:=initial;trace:=[]RuleTrace{}
  offered,taken:=false,false
  for i:=0;i<8192;i++{
   f,e:=a.decode(state);if e!=nil{t.Fatal(e)};if f.Terminal{break}
   d,e:=bgDiceDecode(f);if e!=nil{t.Fatal(e)}
   legal,e:=a.LegalActions(state,f.Turn);if e!=nil||len(legal)==0{t.Fatal("legal",e)}
   selected:=legal[0]
   for _,raw:=range legal{
    var m backgammonDiceAction;if json.Unmarshal(raw,&m)!=nil{t.Fatal("action")}
    if f.Phase=="roll"&&m.Type=="roll"{selected=raw}
    if f.Phase=="roll"&&m.Type=="double"&&(!offered||taken&&d.Game>1){selected=raw;offered=true;break}
    if f.Phase=="cube_response"&&((!taken&&m.Type=="take")||(taken&&m.Type=="drop")){selected=raw;break}
    if m.Type=="move"&&m.Move!=nil&&m.Move.To>=0&&d.Position.Points[m.Move.To]==-bgSign(f.Turn){selected=raw;break}
   }
   var cmd backgammonDiceAction;_ =json.Unmarshal(selected,&cmd)
   if cmd.Type=="take"{taken=true}
   next,_,_,_,e:=a.Apply(state,f.Turn,selected);if e!=nil{t.Fatal(e)}
   trace=append(trace,RuleTrace{Sequence:int64(i+2),Seat:f.Turn,Action:selected,BeforeHash:RuleHash(state),AfterHash:RuleHash(next)})
   state=next
  }
  entries,e:=bgMoveHistory(a,initial,trace);if e!=nil{t.Fatal(e)}
  var previous int64
  for _,r:=range entries{
   if r.Sequence<previous{t.Fatal("history order",r)};previous=r.Sequence
   covered[r.Kind]=true
   if r.Hit{covered["hit"]=true};if r.BarEntry{covered["bar-entry"]=true};if r.BearingOff{covered["bear-off"]=true}
   if r.Move!=nil{var action backgammonDiceAction;_ =json.Unmarshal(trace[r.Sequence-2].Action,&action);if action.Move==nil||*action.Move!=*r.Move{t.Fatal("journal divergence")}}
  }
  all:=true;for _,kind:=range []string{"opening-roll","opening-tie","roll","move","hit","bar-entry","bear-off","double","take","drop","pass","game-result"}{all=all&&covered[kind]}
  if all{
   trace[0].AfterHash="corrupt"
   if _,e:=bgMoveHistory(a,initial,trace);e==nil{t.Fatal("corrupt journal accepted")}
   return
  }
 }
 t.Fatal("missing authoritative event coverage",covered)
}
