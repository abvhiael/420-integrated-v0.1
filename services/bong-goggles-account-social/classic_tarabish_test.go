package social

import (
 "bytes"
 "encoding/json"
 "os"
 "testing"
 "time"
 tb "github.com/420integrated/420-integrated/packages/tarabish"
)

func TestTB07AdapterReplayAndPrivacy(t *testing.T){
 a,e:=NewTarabishRulesAdapter();if e!=nil{t.Fatal(e)}
 seed:=[32]byte{17,29,42}
 seats:=make([]ClassicSeat,4);for i:=range seats{seats[i]=ClassicSeat{Index:i,Team:i%2,Controller:"bot",Difficulty:"hard"}}
 raw,_,e:=a.InitialWithSeed(seed,ClassicRoom{GameID:TarabishGameID,SeatCount:4,Format:"untimed"},seats);if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};initial,e:=tbRestore(f);if e!=nil{t.Fatal(e)}
 deck,e:=tbDeck(seed,1);if e!=nil{t.Fatal(e)}
 var steps []map[string]any
 phases:=map[string]bool{}
 for i:=0;i<2000;i++{
  f,e=a.decode(raw);if e!=nil{t.Fatal(e)};s,e:=tbRestore(f);if e!=nil{t.Fatal(e)}
  phases[s.Phase]=true
  for seat:=0;seat<4;seat++{
   view,e:=a.View(raw,seat);if e!=nil{t.Fatal("view",i,seat,e)}
   var v map[string]json.RawMessage;if json.Unmarshal(view,&v)!=nil{t.Fatal("view json")}
   for _,key:=range []string{"seed","hands","packets","claims","captured","history"}{if _,ok:=v[key];ok{t.Fatal("private leak",key)}}
   expected,_:=json.Marshal(s.Hands[seat]);if !bytes.Equal(v["ownCards"],expected){t.Fatal("hand mismatch")}
  }
  if f.Terminal{if s.WinnerTeam==nil||s.Scores[*s.WinnerTeam]<500{t.Fatal("bad terminal")};break}
  move,e:=a.ChooseMove(raw,f.Turn,"hard",tarabishBot{"hard"});if e!=nil{t.Fatal("bot",i,e)}
  if _,_,_,_,e=a.Apply(raw,(f.Turn+1)%4,move);e==nil{t.Fatal("wrong seat accepted")}
  if _,_,_,_,e=a.Apply(raw,f.Turn,json.RawMessage(`{"type":"advance_hand","deck":["H6"]}`));e==nil{t.Fatal("client deck accepted")}
  var m tarabishMove;if !strictRuleJSON(move,&m){t.Fatal("move")}
  cmd,actor,e:=tbCommand(s,m,seed);if e!=nil{t.Fatal(e)}
  next,_,_,_,e:=a.Apply(raw,f.Turn,move);if e!=nil{t.Fatal("apply",i,s.Phase,e)}
  nextFrame,e:=a.decode(next);if e!=nil{t.Fatal(e)}
  nextState,e:=tbRestore(nextFrame);if e!=nil{t.Fatal(e)}
  if nextState.Version!=s.Version+1{t.Fatal("version")}
  var views []map[string]any;for j:=0;j<4;j++{views=append(views,tb.Project(nextState,j))}
  steps=append(steps,map[string]any{"command":json.RawMessage(cmd),"actor":actor,"state":nextState,"views":views})
  raw=next
 }
 final,e:=a.decode(raw);if e!=nil||!final.Terminal||!phases["trick_complete"]||!phases["hand_complete"]||!phases["bidding"]{t.Fatal("incomplete match",e,phases)}
 if len(steps)<40{t.Fatal("insufficient trace")}
 if path:=os.Getenv("TB07_PARITY");path!=""{b,e:=json.Marshal(map[string]any{"profile":initial.Profile,"dealer":initial.Dealer,"deck":deck,"matchId":initial.MatchID,"steps":steps});if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,b,0600);e!=nil{t.Fatal(e)}}
 t.Logf("TB07 ADAPTER PASS commands=%d phases=%v scores=%v",len(steps),phases,final.Scores)
}
func TestTB07Timing(t *testing.T){
 now:=time.Unix(1000,0)
 for _,x:=range []struct{profile string;seconds int}{{"untimed",0},{"timed-120",120},{"timed-300",300}}{
  f:=RuleFrame{Variant:x.profile};d:=tbDeadline(f,now);if x.seconds==0{if d!=nil{t.Fatal("unexpected deadline")}}else if d==nil||!d.Equal(now.Add(time.Duration(x.seconds)*time.Second)){t.Fatal("deadline",x)}
 }
 if tbValidFormat("timed-1"){t.Fatal("invalid profile")}
}
