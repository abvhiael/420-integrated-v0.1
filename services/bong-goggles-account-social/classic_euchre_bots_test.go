package social
import("testing";"time";"encoding/json";"bytes")
func TestEuchreBotPacing(t *testing.T){
 now:=time.Unix(1000,0);l,e:=NewEuchreLocal([32]byte{4},[4]string{"easy","medium","hard","easy"},now);if e!=nil{t.Fatal(e)}
 counts:=map[time.Duration]int{};for i:=0;i<1500;i++{due,ok,e:=l.BotReadyAt();if e!=nil{t.Fatal(e)};if !ok{break};d:=due.Sub(now);counts[d]++
 before:=append([]byte(nil),l.state...);if moved,e:=l.Bot(due.Add(-time.Nanosecond));e!=nil||moved||!bytes.Equal(before,l.state){t.Fatal("early move",e)}
 if moved,e:=l.Bot(due);e!=nil||!moved{t.Fatal("due move",e)};now=due}
 f,e:=l.adapter.decode(l.state);if e!=nil||!f.Terminal{t.Fatal("incomplete match",e)};for _,d:=range []time.Duration{1500*time.Millisecond,2*time.Second,3*time.Second}{if counts[d]==0{t.Fatal("missing pacing",d)}}
}
func TestEuchreBotDifferentiation(t *testing.T){
 p:=NewEuchreBotPolicies();a,e:=NewEuchreRulesAdapter();if e!=nil{t.Fatal(e)}
 scores:=map[string]int64{};wins:=map[string]int{};diff:=0;headToHead:=map[string]int{}
 for trial:=0;trial<12;trial++{for _,pair:=range [][2]string{{"hard","easy"},{"medium","easy"},{"hard","medium"}}{
 levels:=[]string{pair[0],pair[1],pair[0],pair[1]};if trial%2==1{levels=[]string{pair[1],pair[0],pair[1],pair[0]}}
 seed:=[32]byte{byte(trial),byte(42)};match,e:=QualifyBotMatch(a,seed,levels,p);if e!=nil{t.Fatal(trial,levels,e)};if match.Winner==nil{t.Fatal("no winner")};wins[levels[*match.Winner]]++;if pair[0]=="hard"&&pair[1]=="medium"{headToHead[levels[*match.Winner]]++};scores[levels[0]]+=match.Scores[0];scores[levels[1]]+=match.Scores[1]
 // Observe strategy divergence on identical seat projections and legal lists.
 f,e:=a.initial(seed,4);if e!=nil{t.Fatal(e)};fr,_:=a.decode(f);view,e:=a.View(f,fr.Turn);if e!=nil{t.Fatal(e)};legal,e:=a.LegalActions(f,fr.Turn);if e!=nil{t.Fatal(e)}
 x,e:=p.Easy.ChooseMove(view,"easy",legal,NewRuleBudget(1000));if e!=nil{t.Fatal(e)};y,e:=p.Hard.ChooseMove(view,"hard",legal,NewRuleBudget(100000));if e!=nil{t.Fatal(e)};if !bytes.Equal(x,y){diff++}
 }}
 t.Logf("paired simulations wins=%v score totals=%v opening decision differences=%d",wins,scores,diff)
 t.Logf("hard-medium direct results=%v",headToHead)
 if headToHead["hard"]<=headToHead["medium"]{t.Fatal("Hard must outperform Medium in paired matches")}
 if diff==0{t.Fatal("no observed differentiation")}
 for _,l:=range []string{"easy","medium","hard"}{if scores[l]==0{t.Fatal(l)}}
}
func TestEuchreBotFullHandBudget(t *testing.T){
 v:=euBotView{Seat:0,Turn:0,Dealer:3,Maker:0,Phase:"play",Trump:"hearts",Hand:[]string{"J:hearts","J:diamonds","A:clubs","K:spades","9:hearts"},HandCounts:[4]int{5,5,5,5}}
 raw,_:=json.Marshal(v);legal:=[]json.RawMessage{};for _,c:=range v.Hand{m,_:=json.Marshal(euMove{Type:"play",Card:c});legal=append(legal,m)}
 for _,level:=range []string{"easy","medium","hard"}{p,_:=NewEuchreBotPolicies().policy(level);n,_,_:=botLimits(level);if _,e:=p.ChooseMove(raw,level,legal,NewRuleBudget(n));e!=nil{t.Fatal(level,e)}}
}
func TestEuchreBotSeatPrivacy(t *testing.T){
 a,e:=NewEuchreRulesAdapter();if e!=nil{t.Fatal(e)};raw,e:=a.initial([32]byte{5},4);if e!=nil{t.Fatal(e)};f,_:=a.decode(raw);v,e:=a.View(raw,f.Turn);if e!=nil{t.Fatal(e)};var obj map[string]json.RawMessage;json.Unmarshal(v,&obj);for _,k:=range []string{"seed","hands","kitty","journal"}{if _,ok:=obj[k];ok{t.Fatal(k)}}
 legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)};for _,level:=range []string{"easy","medium","hard"}{p,_:=NewEuchreBotPolicies().policy(level);n,_,_:=botLimits(level);m,e:=p.ChooseMove(v,level,legal,NewRuleBudget(n));if e!=nil{t.Fatal(e)};found:=false;for _,x:=range legal{if bytes.Equal(m,x){found=true}};if !found{t.Fatal("illegal",level)}}
}
