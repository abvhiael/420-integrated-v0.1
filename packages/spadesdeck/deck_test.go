package spadesdeck

import (
 "encoding/json"
 "errors"
 "os"
 "reflect"
 "testing"
)
type rotationVector struct { PreviousDealer int `json:"previousDealer"`; Deal Deal `json:"deal"` }
type seedVector struct { Seed uint32; Deck []string; Deal Deal; Rotations []rotationVector }
type rejectionVector struct { Bound int; Words []uint32; Expected int; Consumed int }
type fixtureSet struct { Ruleset string; Revision string; Inventory []string; Ordered []Deal; Seeded []seedVector; Rejection []rejectionVector }
func readFixture(t *testing.T,name string,dst any){
 t.Helper()
 b,e:=os.ReadFile("../../docs/games/classics/spades/"+name);if e!=nil{t.Fatal(e)}
 if e=json.Unmarshal(b,dst);e!=nil{t.Fatal(e)}
}
func fixtures(t *testing.T) fixtureSet {t.Helper();var f fixtureSet;readFixture(t,"spades-v1-deal-vectors.json",&f);return f}
func equal(t *testing.T,got,want any){t.Helper();if !reflect.DeepEqual(got,want){t.Fatalf("got %#v, want %#v",got,want)}}
func TestCanonicalInventory(t *testing.T){
 var r struct{RulesetID string; Version string; Deck struct{Suits []string; RanksAscending []string; Cards int; CardsPerPlayer int; Jokers int}}
 readFixture(t,"partnership-spades-bonggoggles-v1.json",&r);f:=fixtures(t)
 equal(t,Ruleset,r.RulesetID);equal(t,Revision,r.Version);equal(t,f.Ruleset,Ruleset);equal(t,f.Revision,Revision);equal(t,CardCount,r.Deck.Cards);equal(t,HandSize,r.Deck.CardsPerPlayer);equal(t,r.Deck.Jokers,0)
 expected:=[]string{};for _,s:=range r.Deck.Suits{for _,rank:=range r.Deck.RanksAscending{expected=append(expected,s+"-"+rank)}}
 equal(t,CanonicalDeck(),expected);equal(t,CanonicalDeck(),f.Inventory)
 if e:=ValidateDeck(expected);e!=nil{t.Fatal(e)}
 c:=CanonicalDeck();c[0]="joker";if !IsCardID(CanonicalDeck()[0]){t.Fatal("inventory alias")}
}
func TestOrderedDeal(t *testing.T){
 f:=fixtures(t);deck:=CanonicalDeck()
 for _,want:=range f.Ordered{got,e:=DealFromFixtureDeck(deck,want.Dealer);if e!=nil{t.Fatal(e)};equal(t,got,want);if e:=ValidateDeal(got);e!=nil{t.Fatal(e)};got.Hands[0][0]="joker";equal(t,deck,CanonicalDeck())}
}
func TestSeededParity(t *testing.T){
 f:=fixtures(t);equal(t,len(f.Seeded),6)
 for _,v:=range f.Seeded{deck,e:=SeededFixtureDeck(v.Seed);if e!=nil{t.Fatal(e)};equal(t,deck,v.Deck);d,e:=NewSeededFixture(v.Seed);if e!=nil{t.Fatal(e)};equal(t,d,v.Deal);equal(t,len(v.Rotations),4);for _,rot:=range v.Rotations{d,e:=NextSeededFixture(v.Seed,rot.PreviousDealer);if e!=nil{t.Fatal(e)};equal(t,d,rot.Deal)}}
}
func TestUnbiasedSampling(t *testing.T){
 for _,v:=range fixtures(t).Rejection{i:=0;got,e:=uniformIndex(func()(uint32,error){if i>=len(v.Words){return 0,errors.New("fixture exhausted")};w:=v.Words[i];i++;return w,nil},v.Bound);if e!=nil{t.Fatal(e)};equal(t,got,v.Expected);equal(t,i,v.Consumed)}
 for _,b:=range []int{0,-1,53}{if _,e:=uniformIndex(secureWord,b);e==nil{t.Fatal("invalid bound")}}
 if _,e:=uniformIndex(nil,4);e==nil{t.Fatal("nil entropy source")}
 count:=0;if _,e:=uniformIndex(func()(uint32,error){count++;return ^uint32(0),nil},52);e==nil{t.Fatal("unbounded rejection")};equal(t,count,1024)
 if _,e:=shuffle(func()(uint32,error){return 0,errors.New("entropy failed")});e==nil{t.Fatal("entropy failure suppressed")}
}
func TestRejectInvalidDeckAndSeat(t *testing.T){
 d:=CanonicalDeck();long:=append(CanonicalDeck(),d[0]);dup:=CanonicalDeck();dup[0]=dup[1]
 bad:=[][]string{nil,d[1:],long,dup,make([]string,52)}
 for _,id:=range []string{"joker","spade-a","clubs-A","clubs-1","clubs-2-extra",""}{x:=CanonicalDeck();x[0]=id;bad=append(bad,x)}
 for _,x:=range bad{if ValidateDeck(x)==nil{t.Fatal("invalid deck accepted")};if _,e:=DealFromFixtureDeck(x,0);e==nil{t.Fatal("invalid deck dealt")}}
 for _,s:=range []int{-1,4,100}{if _,e:=NextDealer(s);e==nil{t.Fatal("invalid seat")};if _,e:=DealFromFixtureDeck(d,s);e==nil{t.Fatal("invalid dealer")};if _,e:=NextSecureDeal(s);e==nil{t.Fatal("invalid dealer secure")}}
}
func TestRejectMalformedDeals(t *testing.T){
 mutations:=[]func(*Deal){func(d *Deal){d.Hands[1][0]=d.Hands[0][0]},func(d *Deal){d.Hands[0][0]="joker"},func(d *Deal){d.Hands[1]=d.Hands[1][:12]},func(d *Deal){d.Hands[1][0]=""},func(d *Deal){d.Hands=d.Hands[:3]},func(d *Deal){d.Dealer=4},func(d *Deal){d.FirstSeat=0},func(d *Deal){d.Ruleset="foreign"},func(d *Deal){d.Revision="2.0.0"}}
 for _,mutate:=range mutations{d,e:=DealFromFixtureDeck(CanonicalDeck(),0);if e!=nil{t.Fatal(e)};mutate(&d);if ValidateDeal(d)==nil{t.Fatal("malformed deal accepted")}}
}
func TestSecureDealAndRotation(t *testing.T){
 for i:=0;i<32;i++{deck,e:=SecureShuffle();if e!=nil{t.Fatal(e)};if e=ValidateDeck(deck);e!=nil{t.Fatal(e)}}
 d,e:=NewSecureDeal();if e!=nil{t.Fatal(e)};if e=ValidateDeal(d);e!=nil{t.Fatal(e)};first:=d.Dealer
 for i:=1;i<=8;i++{d,e=NextSecureDeal(d.Dealer);if e!=nil{t.Fatal(e)};equal(t,d.Dealer,(first+i)%4);if e=ValidateDeal(d);e!=nil{t.Fatal(e)}}
}
