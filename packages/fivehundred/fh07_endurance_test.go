package fivehundred

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "hash"
 "os"
 "reflect"
 "runtime"
 "strconv"
 "strings"
 "testing"
 "time"
)

// Independent frozen Canadian scoring table and trick oracle. The randomized
// driver deliberately varies contracts, not AI skill or production entropy.
var fh07Points=[5][5]int{{40,60,80,100,120},{140,160,180,200,220},{240,260,280,300,320},{340,360,380,400,420},{440,460,480,500,520}}
var fh07Suits=[]string{"spades","clubs","diamonds","hearts","no-trump"}
func fh07Point(c string)int{if c=="nullo"{return 500};n,s,_:=strings.Cut(c,"-");v,_:=strconv.Atoi(n);for i,k:=range fh07Suits{if s==k{return fh07Points[v-6][i]}};panic(c)}
func fh07Value(card,trump,lead string)int{
 if card=="joker-black"{return 1000};if card=="joker-red"{return 999}
 s,r,_:=strings.Cut(card,"-")
 paired:=map[string]string{"spades":"clubs","clubs":"spades","hearts":"diamonds","diamonds":"hearts"}
 if trump!="no-trump"&&r=="jack"{if s==trump{return 998};if s==paired[trump]{return 997}}
 power:=map[string]int{"4":1,"5":2,"6":3,"7":4,"8":5,"9":6,"10":7,"jack":8,"queen":9,"king":10,"ace":11}[r]
 if s==trump{return 100+power};if s==lead{return power};return 0
}
func fh07Winner(t Trick,trump string)int{best,value:=-1,-1;for _,p:=range t.Plays{v:=fh07Value(p.Card,trump,t.Lead);if v>value{best,value=p.Seat,v}};return best}
func fh07Score(t *testing.T,b,a State){
 t.Helper();z:=a.LastSettlement;if z==nil{t.Fatal("missing settlement")}
 team:=z.Bidder%2;made:=z.Wins[z.Bidder]==0
 if z.Contract!="nullo"{n,_,_:=strings.Cut(z.Contract,"-");target,_:=strconv.Atoi(n);made=z.Wins[team]+z.Wins[team+2]>=target}
 awarded:=team;if !made{awarded=1-team};want:=b.Scores;want[awarded]+=fh07Point(z.Contract)
 if z.Success!=made||z.Awarded!=awarded||z.Points!=fh07Point(z.Contract)||a.Scores!=want||a.CompletedHands!=b.CompletedHands+1{t.Fatalf("score oracle %+v %+v",z,a.Scores)}
 winner:=-1;if want[awarded]>=1000{winner=awarded};if a.Winner!=winner{t.Fatal("winner oracle")}
}
func TestFH07ExhaustiveSettlementBoundaries(t *testing.T){
 cases:=0
 for _,c:=range Contracts(){for seat:=0;seat<4;seat++{for tricks:=0;tricks<=10;tricks++{for _,near:=range []int{0,999}{
  b:=State{Contract:c,Bidder:seat,Dealer:0,Scores:[2]int{near,near},Winner:-1};b.Wins[seat]=tricks;b.Wins[(seat+1)%4]=10-tricks
  a:=b;settle(&a);fh07Score(t,b,a);cases++
 }}}}
 if cases!=2288{t.Fatal(cases)};t.Logf("FH07 SETTLEMENT PASS cases=%d contracts=26 synthetic=true",cases)
}
func fh07Rand(x *uint32,n int)int{*x^=*x<<13;*x^=*x>>17;*x^=*x<<5;return int(*x%uint32(n))}
func fh07Command(s State,seed uint32,rng *uint32)Command{
 c:=Command{Version:s.Version,Seat:s.Turn}
 switch s.Phase{
 case "bidding":c.Kind="bid";c.Contract="pass";if len(s.Auction)==0&&!(s.DealNumber==1&&seed%17==0){c.Contract=Contracts()[(int(seed)+s.DealNumber)%26]}
 case "kitty-discard","nullo-discard":c.Kind="discard";n:=1;if s.Phase=="kitty-discard"{n=6};h:=append([]string{},s.Hands[s.Turn]...);for i:=0;i<n;i++{j:=fh07Rand(rng,len(h));c.Cards=append(c.Cards,h[j]);h=append(h[:j],h[j+1:]...)}
 case "nullo-exchange":c.Kind="exchange";h:=s.Hands[s.Turn];c.Card=h[fh07Rand(rng,len(h))]
 case "playing":c.Kind="play";xs:=LegalCards(s);x:=xs[fh07Rand(rng,len(xs))];c.Card=x.Card;c.Nominate=x.Nominate
 case "hand-complete":c.Kind="advance"
 default:panic(s.Phase)}
 return c
}
func fh07Hash(h hash.Hash,s State){b,_:=json.Marshal(s);var v any;if json.Unmarshal(b,&v)!=nil{panic("json")};b,_=json.Marshal(v);h.Write(b);h.Write([]byte{10})}
func TestFH07SeededEndurance(t *testing.T){
 start,count:=1,2500
 if x:=os.Getenv("FH07_START");x!=""{start,_=strconv.Atoi(x)};if x:=os.Getenv("FH07_COUNT");x!=""{count,_=strconv.Atoi(x)}
 if start<1||count<1||start+count>10001{t.Fatal("invalid shard")}
 runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);began:=time.Now()
 cmds,hands,redeals,rejected,restores,nomination:=0,0,0,0,0,0;coverage:=map[string][2]int{};digests:=map[string]string{}
 for id:=start;id<start+count;id++{
  seed:=uint32(id);rng:=seed^0xa5a5a5a5;m,e:=NewFixtureMatch(seed,id%4,nil);ok(t,e);s:=m.Snapshot();h:=sha256.New();parity:=id<=128;if parity{fh07Hash(h,s)}
  for step:=0;s.Phase!="match-complete"&&step<8192;step++{
   c:=fh07Command(s,seed,&rng)
   if step%31==0{bad:=c;bad.Version++;if _,e=m.Apply(bad);e==nil||!reflect.DeepEqual(m.Snapshot(),s){t.Fatal("stale mutation",id,step)};rejected++;bad=c;bad.Seat=(s.Turn+1)%4;if _,e=m.Apply(bad);e==nil||!reflect.DeepEqual(m.Snapshot(),s){t.Fatal("wrong seat",id,step)};rejected++}
   if step%47==0{p,e:=m.Project(s.Turn);ok(t,e);for _,k:=range []string{"hands","kitty","discards","seed"}{if _,yes:=p[k];yes{t.Fatal("private field",k)}};eq(t,p["hand"],s.Hands[s.Turn]);m,e=RestoreTrusted(s,func(n int)([]string,error){return FixtureDeck(seed+uint32(n-1)),nil});ok(t,e);restores++}
   b:=s;s,e=m.Apply(c);if e!=nil{t.Fatalf("seed=%d step=%d: %v",id,step,e)};cmds++;if s.Version!=b.Version+1{t.Fatal("version")}
   if e=verify(s);e!=nil{t.Fatal(e)}
   if s.DealNumber!=b.DealNumber&&b.Phase=="bidding"{redeals++}
   if s.DealNumber==b.DealNumber&&len(s.History)>len(b.History){z:=s.History[len(s.History)-1];if fh07Winner(z,s.Trump)!=z.Winner{t.Fatal("trick oracle",id,step)}}
   if c.Nominate!=""{nomination++}
   if s.CompletedHands!=b.CompletedHands{fh07Score(t,b,s);hands++;v:=coverage[s.Contract];if s.LastSettlement.Success{v[0]++}else{v[1]++};coverage[s.Contract]=v}
   if parity{fh07Hash(h,s)}
  }
  if s.Phase!="match-complete"||s.Winner<0||s.Scores[s.Winner]<1000{t.Fatal("incomplete match",id)}
  if parity{digests[strconv.Itoa(id)]=hex.EncodeToString(h.Sum(nil))}
 }
 runtime.GC();runtime.ReadMemStats(&after);growth:=int64(after.HeapAlloc)-int64(before.HeapAlloc);if growth>64*1024*1024{t.Fatal("retained heap growth",growth)}
 if len(coverage)!=26||hands<count||redeals==0||nomination==0{t.Fatal("coverage",coverage,redeals,nomination)}
 result:=map[string]any{"start":start,"matches":count,"commands":cmds,"hands":hands,"redeals":redeals,"rejected":rejected,"restores":restores,"nominations":nomination,"coverage":coverage,"parity":digests,"heapGrowth":growth,"elapsedMs":time.Since(began).Milliseconds()}
 data,e:=json.Marshal(result);ok(t,e);if path:=os.Getenv("FH07_RESULT");path!=""{ok(t,os.WriteFile(path,data,0600))};fmt.Println("FH07 ENDURANCE PASS "+string(data))
}
