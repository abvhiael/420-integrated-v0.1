package rules

import (
 "encoding/json"
 "fmt"
 "hash/fnv"
 "os"
 "reflect"
 "slices"
 "testing"
)

func loadCases[T any](t *testing.T,name string)[]T{
 t.Helper();b,e:=os.ReadFile("../testdata/"+name+".json");if e!=nil{t.Fatal(e)}
 var f struct{SchemaVersion int;Profile string;Cases []T}
 if e=json.Unmarshal(b,&f);e!=nil||f.SchemaVersion!=1||f.Profile!="45s-atlantic-v1"||len(f.Cases)==0{t.Fatalf("%s invalid fixture %v",name,e)}
 return f.Cases
}
func sameJSON(a,b any)bool{x,_:=json.Marshal(a);y,_:=json.Marshal(b);var m,n any;_ =json.Unmarshal(x,&m);_ =json.Unmarshal(y,&n);return reflect.DeepEqual(m,n)}
func equal(t *testing.T,a,b any,label string){t.Helper();if !sameJSON(a,b){t.Fatalf("%s: got %v want %v",label,a,b)}}
func fingerprintState(s *State)string{
 b,_:=json.Marshal(map[string]any{"state":s,"legal":LegalActions(s)});var v any;_ =json.Unmarshal(b,&v);canonical,_:=json.Marshal(v);h:=fnv.New32a();_,_=h.Write(canonical);return fmt.Sprintf("%08x",h.Sum32())
}
func TestFF07RuleFixtures(t *testing.T){
 count:=0
 for _,c:=range loadCases[struct{Seed,State uint32;Deck,Cards []string}](t,"deck-and-shuffle"){cards,state:=Shuffle(c.Seed);equal(t,Deck(),c.Deck,"deck");equal(t,cards,c.Cards,"shuffle");equal(t,state,c.State,"rng");count++}
 for _,c:=range loadCases[struct{Seats int;Teams []int}](t,"player-configurations"){teams,e:=Seating(c.Seats);if e!=nil{t.Fatal(e)};equal(t,teams,c.Teams,"teams");count++}
 for _,name:=range []string{"trump-ranking","non-trump-ranking"}{for _,c:=range loadCases[struct{Trump,Suit string;AceHigh bool;Order []string}](t,name){if c.Suit==""{c.Suit=c.Trump};equal(t,RankOrder(c.Suit,c.Trump,c.AceHigh),c.Order,name);count++}}
 for _,c:=range loadCases[struct{Trump,Card,Effective string}](t,"effective-suits"){equal(t,EffectiveSuit(c.Card,c.Trump),c.Effective,"effective");count++}
 for _,c:=range loadCases[struct{Seats,Dealer int;Turned string;Hands [][]string;Stock,Discards []string;Eligible *int}](t,"robbing"){seat:=-1;if c.Eligible!=nil{seat=*c.Eligible};equal(t,Robber(c.Hands,c.Turned,c.Dealer,true),seat,"rob");equal(t,Robber(c.Hands,c.Turned,c.Dealer,false),-1,"disabled rob");for _,card:=range c.Discards{h,stock,dead,e:=Exchange(c.Hands[seat],c.Stock,c.Turned,card);if e!=nil{t.Fatal(e)};want:=slices.Clone(c.Hands[seat]);want[slices.Index(want,card)]=c.Turned;equal(t,h,want,"exchange");equal(t,stock,c.Stock[1:],"stock");equal(t,dead,[]string{card},"discard")};count++}
 for _,name:=range []string{"reneging","legal-plays"}{for _,c:=range loadCases[struct{Hand,Legal []string;Lead,Trump string;Renege,VoluntaryTrump bool}](t,name){equal(t,LegalCards(c.Hand,c.Lead,c.Trump,c.Renege,c.VoluntaryTrump),c.Legal,name);count++}}
 for _,c:=range loadCases[struct{Cards []string;Trump string;AceHigh bool;Winner int}](t,"trick-resolution"){equal(t,TrickWinner(c.Cards,c.Trump,c.AceHigh),c.Winner,"trick");count++}
 for _,c:=range loadCases[struct{Tricks []Trick;Trump string;Teams []int;Bonus *Bonus}](t,"highest-trump-bonus"){equal(t,HighestTrump(c.Tricks,c.Trump,c.Teams),c.Bonus,"bonus");count++}
 for _,c:=range loadCases[struct{Mode string;Counts,Award []int;BonusSide *int;DoubleSweep bool}](t,"hand-scoring"){bonus:=-1;if c.BonusSide!=nil{bonus=*c.BonusSide};equal(t,HandAwards(c.Mode,c.Counts,bonus,c.DoubleSweep),c.Award,"award");count++}
 for _,c:=range loadCases[struct{Finish string;Before,Award,Scores,Winners []int}](t,"game-completion"){scores,winners:=SettleScores(c.Finish,c.Before,c.Award);equal(t,scores,c.Scores,"scores");equal(t,winners,c.Winners,"winners");count++}
 for _,c:=range loadCases[struct{Config Config;Valid bool}](t,"house-rules"){_,e:=CreateGame(c.Config);equal(t,e==nil,c.Valid,"options");count++}
 t.Logf("FF07 rule fixture cases=%d",count)
}
type traceCase struct{ID string;Config Config;Actions [][]json.RawMessage;Hashes []string;Final struct{Scores,Winners []int;Revision int}}
func traceAction(t *testing.T,tuple []json.RawMessage,revision int)Action{
 t.Helper();if len(tuple)!=3{t.Fatal("tuple")};a:=Action{Revision:revision};if e:=json.Unmarshal(tuple[0],&a.Type);e!=nil{t.Fatal(e)};if e:=json.Unmarshal(tuple[1],&a.Seat);e!=nil{t.Fatal(e)};if e:=json.Unmarshal(tuple[2],&a.Card);e!=nil{t.Fatal(e)};return a
}
func TestFF07StateAndReplayParity(t *testing.T){
 traces:=loadCases[traceCase](t,"deterministic-replay")
 rotations:=loadCases[struct{ID string;Revision,Previous,Dealer,Seats int}](t,"dealer-rotation")
 saves:=loadCases[struct{ID,Phase,Hash string;Revision int}](t,"save-restore")
 actions,checkpoints,rotated:=0,0,0
 for _,c:=range traces{
  s,e:=CreateGame(c.Config);if e!=nil{t.Fatal(e)}
  equal(t,fingerprintState(s),c.Hashes[0],c.ID+" initial")
  for i,tuple:=range c.Actions{
   a:=traceAction(t,tuple,i);before:=fingerprintState(s);previous:=s
   bad:=a;bad.Revision++;if _,e=Apply(s,bad);e==nil{t.Fatal("stale accepted")}
   s,e=Apply(s,a);if e!=nil{t.Fatalf("%s action %d: %v",c.ID,i,e)};equal(t,fingerprintState(previous),before,"immutable prior")
   equal(t,fingerprintState(s),c.Hashes[i+1],fmt.Sprintf("%s revision %d",c.ID,i+1));actions++
   for _,r:=range rotations{if r.ID==c.ID&&r.Revision==s.Revision{equal(t,previous.Dealer,r.Previous,"previous dealer");equal(t,s.Dealer,r.Dealer,"rotated dealer");equal(t,s.Dealer,(previous.Dealer+1)%r.Seats,"clockwise");rotated++}}
   for _,r:=range saves{if r.ID==c.ID&&r.Revision==s.Revision{b,_:=json.Marshal(ExportReplay(s));restored,e:=DecodeReplay(b);if e!=nil{t.Fatal(e)};equal(t,restored.Phase,r.Phase,"restore phase");equal(t,fingerprintState(restored),r.Hash,"restore hash");equal(t,restored,s,"restore full state");checkpoints++}}
  }
  equal(t,s.Scores,c.Final.Scores,"final scores");equal(t,s.Winners,c.Final.Winners,"final winners");equal(t,s.Revision,c.Final.Revision,"revision")
  seed:=s.Config.Seed+1;rematch,e:=Apply(s,Action{Type:"rematch",Seat:0,Revision:s.Revision,Seed:&seed});if e!=nil{t.Fatal(e)};equal(t,rematch.Phase,"setup","rematch");equal(t,rematch.Revision,0,"new history")
 }
 equal(t,checkpoints,len(saves),"checkpoint coverage");equal(t,rotated,len(rotations),"rotation coverage")
 t.Logf("FF07 full-state parity matches=%d commands=%d recovery=%d rotations=%d",len(traces),actions,checkpoints,rotated)
}
