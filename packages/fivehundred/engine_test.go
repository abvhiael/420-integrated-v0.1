package fivehundred

import (
 "bytes"
 "encoding/json"
 "errors"
 "os"
 "reflect"
 "strconv"
 "strings"
 "testing"
)

type caseVector struct{
 ID string
 Seed uint32
 Dealer int
 Contract string
 AllPass bool
 Match bool
 Policy string
 Deck []string
 Auction []string
 ExpectSuccess *bool
 ExpectedScores []int
}
type trickVector struct{Trump,Lead string;Cards []string;Winner int}
type legalVector struct{ID,Trump,Lead string;Hand,LeadSuits []string;Choices []Choice}
type vectorsFile struct{Cases []caseVector;Scoring [][]int;Tricks []trickVector;Legal []legalVector}
func loadVectors(t *testing.T)vectorsFile{t.Helper();b,e:=os.ReadFile("testdata/fh02-vectors.json");if e!=nil{t.Fatal(e)};var v vectorsFile;if e=json.Unmarshal(b,&v);e!=nil{t.Fatal(e)};return v}
func eq(t *testing.T,a,b any){t.Helper();if !reflect.DeepEqual(a,b){t.Fatalf("mismatch: got %#v want %#v",a,b)}}
func ok(t *testing.T,e error){t.Helper();if e!=nil{t.Fatal(e)}}
func TestFrozenDeckAndSecureEntropy(t *testing.T){
 d:=CanonicalDeck();ok(t,ValidateDeck(d));eq(t,len(d),46);eq(t,len(Contracts()),26)
 eq(t,FixtureDeck(0),FixtureDeck(0));if reflect.DeepEqual(FixtureDeck(1),FixtureDeck(2)){t.Fatal("seed ignored")}
 for dealer:=0;dealer<4;dealer++{h,k,e:=DealDeck(d,dealer);ok(t,e);eq(t,len(k),6);eq(t,h[(dealer+1)%4][0],d[0]);for _,x:=range h{eq(t,len(x),10)}}
 wrong:=append([]string{},d...);wrong[0]=wrong[1];if ValidateDeck(wrong)==nil{t.Fatal("duplicate accepted")};if _,_,e:=DealDeck(d,4);e==nil{t.Fatal("invalid dealer")}
 words:=[]uint32{0xffffffff,9};x,e:=uniform(func()(uint32,error){v:=words[0];words=words[1:];return v,nil},10);ok(t,e);eq(t,x,uint32(9))
 if _,e=uniform(func()(uint32,error){return 0,nil},0);e==nil{t.Fatal("invalid bound")}
 sd,e:=SecureDeck();ok(t,e);ok(t,ValidateDeck(sd));m,e:=NewMatch();ok(t,e);eq(t,m.Snapshot().Phase,"bidding");s:=m.Snapshot();s.Hands[0][0]="mutated";if m.Snapshot().Hands[0][0]=="mutated"{t.Fatal("snapshot aliases state")};if _,e=m.Project(-1);e==nil{t.Fatal("invalid seat")}
}
func TestIndependentScoringTricksAndLegalChoices(t *testing.T){
 v:=loadVectors(t);strains:=append(append([]string{},suits...),"no-trump")
 for n:=6;n<=10;n++{for i,s:=range strains{p,e:=ContractPoints(strconv.Itoa(n)+"-"+s);ok(t,e);eq(t,p,v.Scoring[n-6][i])}}
 p,e:=ContractPoints("nullo");ok(t,e);eq(t,p,500);for _,c:=range []string{"misere","open-misere","5-hearts","11-hearts","06-hearts","6-spades\n","pass",""}{if _,e=ContractPoints(c);e==nil{t.Fatalf("invalid contract %q",c)}}
 eq(t,EffectiveSuit("diamonds-jack","hearts"),"hearts");eq(t,EffectiveSuit("clubs-jack","spades"),"spades");eq(t,EffectiveSuit("joker-black","no-trump"),"")
 for _,x:=range v.Tricks{ps:=[]Play{};for i,c:=range x.Cards{ps=append(ps,Play{Seat:i,Card:c})};eq(t,TrickWinner(ps,x.Trump,x.Lead),x.Winner)}
 for _,x:=range v.Legal{s:=State{Phase:"playing",Turn:0,Hands:[4][]string{x.Hand,{},{},{}},Lead:x.Lead,Trump:x.Trump,LeadSuits:x.LeadSuits};eq(t,LegalCards(s),x.Choices)}
}
func cmd(s State,kind string)Command{return Command{Kind:kind,Version:s.Version,Seat:s.Turn}}
func TestFailedDealProviderIsAtomic(t *testing.T){
 m,e:=NewMatchFromDeck(0,CanonicalDeck(),func(int)([]string,error){return nil,errors.New("entropy unavailable")});ok(t,e)
 for i:=0;i<3;i++{c:=cmd(m.Snapshot(),"bid");c.Contract="pass";_,e=m.Apply(c);ok(t,e)}
 s:=m.Snapshot();c:=cmd(s,"bid");c.Contract="pass";if _,e=m.Apply(c);e==nil{t.Fatal("provider failure accepted")};eq(t,m.Snapshot(),s)
}
func TestSharedScenarioReplay(t *testing.T){
 v:=loadVectors(t);var buf bytes.Buffer;enc:=json.NewEncoder(&buf);accepted,rejected,nomination,completed,fullMatches,redeals,records:=0,0,0,0,0,0,0
 phases:=map[string]bool{}
 emit:=func(x any){ok(t,enc.Encode(x));records++}
 for _,x:=range v.Cases{
  m,e:=NewFixtureMatch(x.Seed,x.Dealer,x.Deck);ok(t,e);s:=m.Snapshot();caseAccepted,caseRejected:=0,0
  record:=func(){ps:=[]map[string]any{};for seat:=0;seat<4;seat++{p,e:=m.Project(seat);ok(t,e);eq(t,p["hand"],s.Hands[seat]);counts:=[4]int{};for i,h:=range s.Hands{counts[i]=len(h)};eq(t,p["handCounts"],counts);for _,k:=range []string{"hands","kitty","discards"}{if _,ok:=p[k];ok{t.Fatalf("private leak %s",k)}};if seat!=s.Turn{eq(t,p["legalCards"],[]Choice{});eq(t,p["legalBids"],[]string{})};ps=append(ps,p)};emit(map[string]any{"case":x.ID,"state":s,"bids":LegalBids(s),"cards":LegalCards(s),"projections":ps})}
  reject:=func(c Command){_,e:=m.Apply(c);if e==nil{t.Fatalf("%s illegal command accepted %+v",x.ID,c)};eq(t,m.Snapshot(),s);caseRejected++}
  record()
  for step:=0;step<6000;step++{
   phases[s.Phase]=true
   if s.Phase=="match-complete"{reject(Command{Kind:"advance",Seat:0,Version:s.Version});fullMatches++;break}
   if s.Phase=="hand-complete"&&!x.Match{break}
   var c Command
   switch s.Phase{
   case "bidding":
    c=cmd(s,"bid");c.Contract="pass";if !(x.AllPass&&s.DealNumber==1){if len(x.Auction)>0&&s.DealNumber==1{c.Contract=x.Auction[len(s.Auction)]}else if len(s.Auction)==0{c.Contract=x.Contract}}
    for _,b:=range append(Contracts(),"misere","5-hearts"){if index(LegalBids(s),b)<0{bad:=cmd(s,"bid");bad.Contract=b;reject(bad)}}
   case "kitty-discard","nullo-discard":
    n:=1;if s.Phase=="kitty-discard"{n=6};h:=s.Hands[s.Turn];eq(t,len(h),n+10);c=cmd(s,"discard");c.Cards=append([]string{},h[len(h)-n:]...)
    bad:=cmd(s,"discard");bad.Cards=[]string{};reject(bad);bad.Cards=make([]string,n);for i:=range bad.Cards{bad.Cards[i]="not-a-card"};reject(bad);if n>1{for i:=range bad.Cards{bad.Cards[i]=h[0]};reject(bad)}
   case "nullo-exchange":
    eq(t,s.Turn,(s.Bidder+2)%4);eq(t,len(s.Kitty),6);c=cmd(s,"exchange");h:=s.Hands[s.Turn];c.Card=h[len(h)-1];bad:=cmd(s,"exchange");bad.Card="not-a-card";reject(bad)
   case "playing":
    choices:=LegalCards(s);if len(choices)==0{t.Fatalf("%s no legal choice",x.ID)};choice:=choices[0];if x.Policy=="last"{choice=choices[len(choices)-1]};for _,p:=range choices{if p.Nominate!=""{choice=p;break}};c=cmd(s,"play");c.Card=choice.Card;c.Nominate=choice.Nominate
    for _,card:=range s.Hands[s.Turn]{for _,n:=range append([]string{""},suits...){found:=false;for _,p:=range choices{if p==(Choice{card,n}){found=true}};if !found{bad:=cmd(s,"play");bad.Card=card;bad.Nominate=n;reject(bad)}}}
    for _,card:=range CanonicalDeck(){if index(s.Hands[s.Turn],card)<0{bad:=cmd(s,"play");bad.Card=card;reject(bad);break}};if choice.Nominate!=""{nomination++}
   case "hand-complete":c=cmd(s,"advance")
   default:t.Fatalf("unexpected phase %s",s.Phase)
   }
   bad:=c;bad.Version++;reject(bad);bad=c;bad.Seat=(c.Seat+1)%4;reject(bad);if s.Phase=="hand-complete"{bad=cmd(s,"bid");bad.Contract="pass"}else{bad=cmd(s,"advance")};reject(bad)
   before:=s;s,e=m.Apply(c);if e!=nil{t.Fatalf("%s command %+v: %v",x.ID,c,e)};caseAccepted++;eq(t,s.Version,before.Version+1)
   if s.DealNumber!=before.DealNumber{eq(t,s.Dealer,(before.Dealer+1)%4);eq(t,s.Scores,before.Scores);eq(t,s.CompletedHands,before.CompletedHands);eq(t,len(s.Auction),0);if before.Phase=="bidding"{redeals++}}
   if s.CompletedHands!=before.CompletedHands{completed++;z:=s.LastSettlement;p,e:=ContractPoints(z.Contract);ok(t,e);team:=z.Bidder%2;success:=s.Wins[z.Bidder]==0;if z.Contract!="nullo"{a,_,_:=strings.Cut(z.Contract,"-");n,_:=strconv.Atoi(a);success=s.Wins[team]+s.Wins[team+2]>=n};eq(t,z.Success,success);eq(t,z.Points,p);awarded:=team;if !success{awarded=1-team};eq(t,z.Awarded,awarded);scores:=before.Scores;scores[awarded]+=p;eq(t,s.Scores,scores);if z.Contract=="nullo"&&!success{eq(t,s.History[len(s.History)-1].Winner,z.Bidder)}else{eq(t,len(s.History),10)};phase:="hand-complete";if scores[0]>=1000||scores[1]>=1000{phase="match-complete"};eq(t,s.Phase,phase)}
   record()
  }
  final:="hand-complete";if x.Match{final="match-complete"};eq(t,s.Phase,final);if x.ExpectSuccess!=nil{eq(t,s.LastSettlement.Success,*x.ExpectSuccess)};if x.ExpectedScores!=nil{eq(t,s.Scores[:],x.ExpectedScores)}
  emit(map[string]any{"case":x.ID,"accepted":caseAccepted,"rejected":caseRejected});accepted+=caseAccepted;rejected+=caseRejected
 }
 if redeals<1||nomination<1||fullMatches<2||completed<len(v.Cases)||rejected<=accepted||len(phases)!=7{t.Fatal("incomplete scenario coverage")}
 if path:=os.Getenv("FH02_GO_TRACE");path!=""{ok(t,os.WriteFile(path,buf.Bytes(),0600))}
 t.Logf("cases=%d accepted=%d rejected=%d nomination=%d completed=%d fullMatches=%d redeals=%d records=%d",len(v.Cases),accepted,rejected,nomination,completed,fullMatches,redeals,records)
}
