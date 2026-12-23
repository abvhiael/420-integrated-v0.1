// Package spadesdeck implements SP-3.2 canonical card identities and trusted dealing.
// Seeded functions are deterministic qualification/replay helpers, not online authority.
package spadesdeck

import (
 "crypto/rand"
 "encoding/binary"
 "errors"
)

const Ruleset = "partnership-spades-bonggoggles-v1"
const Revision = "1.0.0"
const CardCount = 52
const SeatCount = 4
const HandSize = 13

var suits = [...]string{"clubs","diamonds","hearts","spades"}
var ranks = [...]string{"2","3","4","5","6","7","8","9","10","j","q","k","a"}
var inventory, identities = makeInventory()
func makeInventory() ([]string,map[string]bool) {
 deck:=make([]string,0,CardCount)
 ids:=make(map[string]bool,CardCount)
 for _,s:=range suits { for _,r:=range ranks { id:=s+"-"+r; deck=append(deck,id);ids[id]=true } }
 return deck,ids
}
func CanonicalDeck() []string { return append([]string(nil),inventory...) }
func IsCardID(id string) bool { return identities[id] }
func ValidateDeck(deck []string) error {
 if len(deck)!=CardCount { return errors.New("expected exactly 52 canonical cards") }
 seen:=make(map[string]bool,CardCount)
 for _,id:=range deck { if !IsCardID(id)||seen[id] { return errors.New("invalid or duplicate card identity") };seen[id]=true }
 return nil
}
func validSeat(s int) bool {return s>=0&&s<SeatCount}
func NextDealer(dealer int) (int,error) {
 if !validSeat(dealer) {return 0,errors.New("invalid dealer seat")}
 return (dealer+1)%SeatCount,nil
}
type Deal struct {
 Ruleset string    `json:"ruleset"`
 Revision string   `json:"revision"`
 Dealer int        `json:"dealer"`
 FirstSeat int     `json:"firstSeat"`
 Hands [][]string  `json:"hands"`
}
func ValidateDeal(d Deal) error {
 first,e:=NextDealer(d.Dealer)
 if e!=nil||d.Ruleset!=Ruleset||d.Revision!=Revision||d.FirstSeat!=first||len(d.Hands)!=SeatCount {return errors.New("invalid deal metadata")}
 cards:=make([]string,0,CardCount)
 for _,h:=range d.Hands {if len(h)!=HandSize{return errors.New("invalid hand length")};cards=append(cards,h...)}
 return ValidateDeck(cards)
}
type wordSource func()(uint32,error)
func secureWord()(uint32,error){
 var b [4]byte
 if _,e:=rand.Read(b[:]);e!=nil{return 0,e}
 return binary.LittleEndian.Uint32(b[:]),nil
}
func fixtureWord(seed uint32)wordSource{
 x:=seed
 if x==0{x=0x6d2b79f5}
 return func()(uint32,error){x^=x<<13;x^=x>>17;x^=x<<5;return x,nil}
}
func uniformIndex(next wordSource,bound int)(int,error){
 if next==nil||bound<1||bound>CardCount{return 0,errors.New("invalid random bound/source")}
 const size uint64=1<<32
 n:=uint64(bound);limit:=size-size%n
 for attempt:=0;attempt<1024;attempt++{
  x,e:=next();if e!=nil{return 0,e}
  if uint64(x)<limit{return int(uint64(x)%n),nil}
 }
 return 0,errors.New("entropy rejection limit exceeded")
}
func shuffle(next wordSource)([]string,error){
 deck:=CanonicalDeck()
 for i:=len(deck)-1;i>0;i--{j,e:=uniformIndex(next,i+1);if e!=nil{return nil,e};deck[i],deck[j]=deck[j],deck[i]}
 if e:=ValidateDeck(deck);e!=nil{return nil,e};return deck,nil
}
func dealDeck(deck []string,dealer int)(Deal,error){
 if e:=ValidateDeck(deck);e!=nil{return Deal{},e}
 first,e:=NextDealer(dealer);if e!=nil{return Deal{},e}
 d:=Deal{Ruleset:Ruleset,Revision:Revision,Dealer:dealer,FirstSeat:first,Hands:make([][]string,SeatCount)}
 for i:=range d.Hands{d.Hands[i]=make([]string,0,HandSize)}
 for i,id:=range deck{s:=(first+i)%SeatCount;d.Hands[s]=append(d.Hands[s],id)}
 if e:=ValidateDeal(d);e!=nil{return Deal{},e};return d,nil
}
func SecureShuffle()([]string,error){return shuffle(secureWord)}
func NewSecureDeal()(Deal,error){
 deck,e:=SecureShuffle();if e!=nil{return Deal{},e}
 dealer,e:=uniformIndex(secureWord,SeatCount);if e!=nil{return Deal{},e}
 return dealDeck(deck,dealer)
}
func NextSecureDeal(previousDealer int)(Deal,error){
 dealer,e:=NextDealer(previousDealer);if e!=nil{return Deal{},e}
 deck,e:=SecureShuffle();if e!=nil{return Deal{},e};return dealDeck(deck,dealer)
}
func SeededFixtureDeck(seed uint32)([]string,error){return shuffle(fixtureWord(seed))}
func NewSeededFixture(seed uint32)(Deal,error){
 next:=fixtureWord(seed);deck,e:=shuffle(next);if e!=nil{return Deal{},e}
 dealer,e:=uniformIndex(next,SeatCount);if e!=nil{return Deal{},e};return dealDeck(deck,dealer)
}
func DealFromFixtureDeck(deck []string,dealer int)(Deal,error){return dealDeck(deck,dealer)}
func NextSeededFixture(seed uint32,previousDealer int)(Deal,error){
 dealer,e:=NextDealer(previousDealer);if e!=nil{return Deal{},e}
 deck,e:=SeededFixtureDeck(seed);if e!=nil{return Deal{},e};return dealDeck(deck,dealer)
}
