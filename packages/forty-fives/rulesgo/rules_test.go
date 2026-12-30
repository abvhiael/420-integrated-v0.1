package rules

import (
 "encoding/json"
 "fmt"
 "os"
 "reflect"
 "slices"
 "testing"
)
type fingerprint struct{Count int `json:"count"`;Digest string `json:"digest"`}
type exchangeCase struct{Discard string `json:"discard"`; Hands [][]string `json:"hands"`;Stock []string `json:"stock"`;Dead []string `json:"dead"`;Active int `json:"active"`}
type robCase struct{ID string `json:"id"`;Seats,Dealer int;Trump,Turned string;Eligible *int;Hands [][]string;Stock []string;Exchanges []exchangeCase}
type bonusCase struct{ID string;Record struct{Config struct{Seats int};Actions []struct{Type,Card string;Seat int}};Expected struct{Scores,Award []int;Highest *Bonus;Turned string;Discarded *string}}
type fixtures struct{Matrix map[string]fingerprint;RobCases []robCase;BonusCases []bonusCase}
func load(t *testing.T)fixtures{t.Helper();b,e:=os.ReadFile("../ff04-scenarios.json");if e!=nil{t.Fatal(e)};var f fixtures;if e=json.Unmarshal(b,&f);e!=nil{t.Fatal(e)};return f}
type hash struct{h,g uint32;n int}
func start()*hash{return &hash{h:2166136261,g:0x9e3779b9}}
func (h *hash)add(vals ...int){h.n++;for _,v:=range append(slices.Clone(vals),255){h.h=(h.h^uint32(v))*16777619;h.g=(h.g^uint32(v))*2246822519+3266489917}}
func (h *hash)result()fingerprint{return fingerprint{h.n,fmt.Sprintf("%08x%08x",h.h,h.g)}}
var bools=[]bool{false,true}
func TestScenarioMatrix(t *testing.T){
 f:=load(t);d:=Deck();m:=map[string]fingerprint{}
 h:=start()
 for _,tr:=range suits{for _,high:=range bools{for _,s:=range suits{a:=RankOrder(s,tr,high);v:=[]int{};for _,c:=range a{v=append(v,slices.Index(d,c))};h.add(v...)}}};m["rank"]=h.result()
 h=start();for _,tr:=range suits{for _,c:=range d{h.add(slices.Index(suits,EffectiveSuit(c,tr)))}};m["effective"]=h.result()
 h=start();for _,tr:=range suits{for _,high:=range bools{for _,a:=range d{for _,b:=range d{if a!=b{h.add(TrickWinner([]string{a,b},tr,high))}}}}};m["pairWinners"]=h.result()
 h=start();for _,tr:=range suits{for _,high:=range bools{for n:=3;n<=10;n++{for i:=0;i<52;i++{for j:=1;j<52;j+=5{cards:=[]string{};for k:=0;k<52&&len(cards)<n;k++{c:=d[(i+k*j)%52];if !slices.Contains(cards,c){cards=append(cards,c)}};if len(cards)==n{h.add(TrickWinner(cards,tr,high))}}}}}};m["longWinners"]=h.result()
 addLegal:=func(hand []string,lead,tr string,r,v bool){legal:=LegalCards(hand,lead,tr,r,v);mask:=0;for i,c:=range hand{if slices.Contains(legal,c){mask|=1<<i}};h.add(mask)}
 h=start();for _,tr:=range suits{for _,lead:=range d{pool:=[]string{};for _,c:=range d{if c!=lead{pool=append(pool,c)}};for _,r:=range bools{for _,v:=range bools{for i:=0;i<len(pool);i++{addLegal([]string{pool[i]},lead,tr,r,v);for j:=i+1;j<len(pool);j++{addLegal([]string{pool[i],pool[j]},lead,tr,r,v)}}}}}};m["legalSmall"]=h.result()
 h=start();for _,tr:=range suits{for _,lead:=range d{ls:=EffectiveSuit(lead,tr);b:=make([][]string,4);for _,c:=range d{if c==lead{continue};s:=EffectiveSuit(c,tr);i:=3;if s==tr{i=1;if ls==tr&&(c=="5"+tr||c=="J"+tr||c=="AH")&&Strength(c,tr,false)<Strength(lead,tr,false){i=0}}else if s==ls{i=2};b[i]=append(b[i],c)}
 for _,r:=range bools{for _,v:=range bools{for a:=0;a<=5;a++{for c:=0;c<=5-a;c++{for z:=0;z<=5-a-c;z++{for g:=0;g<=5-a-c-z;g++{counts:=[]int{a,c,z,g};if a+c+z+g<3{continue};valid:=true;hand:=[]string{};for i,n:=range counts{if n>len(b[i]){valid=false;break};hand=append(hand,b[i][:n]...)};if valid{addLegal(hand,lead,tr,r,v)}}}}};for n:=1;n<=5;n++{addLegal(d[:n],"",tr,r,v)}}}}};m["legalLarge"]=h.result()
 h=start();for _,n:=range []int{2,3,4,5,6,8,10}{for dealer:=0;dealer<n;dealer++{for _,turned:=range d{natural:="A"+PhysicalSuit(turned);for holder:=-1;holder<n;holder++{if turned==natural&&holder>=0{continue};for _,enabled:=range bools{hands:=make([][]string,n);if holder>=0{hands[holder]=[]string{natural}};a:=Robber(hands,turned,dealer,enabled);if a<0{a=254};h.add(a)}}}}};m["robEligibility"]=h.result()
 var comp func(int,int,[]int)[][]int
 comp=func(n,left int,p []int)[][]int{if n==1{return [][]int{append(slices.Clone(p),left)}};out:=[][]int{};for i:=0;i<=left;i++{out=append(out,comp(n-1,left-i,append(slices.Clone(p),i))...)};return out}
 h=start();for _,sides:=range []int{2,3,5}{for _,counts:=range comp(sides,5,nil){for _,mode:=range []string{"trick-bonus","tricks","majority","difference"}{if sides!=2&&(mode=="majority"||mode=="difference"){continue};for b:=-1;b<sides;b++{if b>=0&&counts[b]==0{continue};for _,double:=range bools{h.add(HandAwards(mode,counts,b,double)... )}}}}};m["awards"]=h.result()
 h=start();for _,mode:=range []string{"hand-threshold","exact","immediate"}{for x:=0;x<=40;x+=5{for y:=0;y<=40;y+=5{for a:=0;a<=60;a+=5{for b:=0;b<=60;b+=5{if mode=="immediate"&&a+b!=5{continue};scores,winners:=SettleScores(mode,[]int{x,y},[]int{a,b});h.add(append(append(scores,253),winners...)...)}}}}};m["endings"]=h.result()
 if !reflect.DeepEqual(m,f.Matrix){for k,v:=range m{if v!=f.Matrix[k]{t.Errorf("%s actual %+v expected %+v",k,v,f.Matrix[k])}};t.FailNow()}
 total:=0;for _,v:=range m{total+=v.Count};t.Logf("FF04 Go parity: %d cases across %d matrices",total,len(m))
}
func TestRobAndBonusFixtures(t *testing.T){
 f:=load(t);exchanges:=0
 for _,c:=range f.RobCases{
  want:=-1;if c.Eligible!=nil{want=*c.Eligible};if got:=Robber(c.Hands,c.Turned,c.Dealer,true);got!=want{t.Fatalf("%s robber=%d want=%d",c.ID,got,want)}
  if Robber(c.Hands,c.Turned,c.Dealer,false)!=-1{t.Fatal("disabled rob")}
  for _,x:=range c.Exchanges{h,stock,dead,e:=Exchange(c.Hands[want],c.Stock,c.Turned,x.Discard);if e!=nil||!slices.Equal(h,x.Hands[want])||!slices.Equal(stock,x.Stock)||!slices.Equal(dead,x.Dead){t.Fatalf("%s exchange %s",c.ID,x.Discard)}
   all:=append(slices.Clone(stock),dead...);for i,hand:=range c.Hands{if i==want{all=append(all,h...)}else{all=append(all,hand...)}}
   unique:=map[string]bool{};for _,card:=range all{unique[card]=true};if len(all)!=52||len(unique)!=52{t.Fatal("card conservation")}
   exchanges++
  }
 }
 for _,c:=range f.BonusCases{
  trump:=PhysicalSuit(c.Expected.Turned);n:=c.Record.Config.Seats;teams:=make([]int,n);for i:=range teams{teams[i]=i}
  tricks:=[]Trick{};current:=[]Play{}
  for _,a:=range c.Record.Actions{if a.Type!="play"{continue};current=append(current,Play{a.Seat,a.Card});if len(current)==n{cards:=[]string{};for _,p:=range current{cards=append(cards,p.Card)};w:=current[TrickWinner(cards,trump,false)].Seat;tricks=append(tricks,Trick{current,w});current=[]Play{}}}
  if len(tricks)!=5{t.Fatalf("%s expected complete hand",c.ID)}
  best:=HighestTrump(tricks,trump,teams);if !reflect.DeepEqual(best,c.Expected.Highest){t.Fatalf("%s wrong bonus %+v want %+v",c.ID,best,c.Expected.Highest)}
  counts:=make([]int,n);for _,tr:=range tricks{counts[teams[tr.Winner]]++};side:=-1;if best!=nil{side=best.Side}
  award:=HandAwards("trick-bonus",counts,side,false);if !slices.Equal(award,c.Expected.Award)||!slices.Equal(award,c.Expected.Scores){t.Fatalf("%s award mismatch",c.ID)}
 }
 if len(f.RobCases)!=84||exchanges!=280||len(f.BonusCases)!=3{t.Fatal("scenario coverage mismatch")}
 t.Logf("FF04 Go rob classes=%d exchanges=%d bonus exclusions=%d",len(f.RobCases),exchanges,len(f.BonusCases))
}
