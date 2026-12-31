package rules

import (
 "crypto/rand"
 "encoding/binary"
 "fmt"
 "math/big"
 "slices"
)

// AuthorityRecord is private server storage, never a network response.
// Existing deterministic FF-07 replays remain unchanged. Multiplayer deals
// use fresh independent cryptographic entropy, not the local 32-bit PRNG.
type AuthorityStep struct {
 Action Action `json:"action"`
 Deck []string `json:"deck,omitempty"`
}
type AuthorityRecord struct {
 Version int `json:"version"`
 Config Config `json:"config"`
 Steps []AuthorityStep `json:"steps"`
}
func NewAuthority(c Config)(AuthorityRecord,*State,error){
 var seed [4]byte
 if _,e:=rand.Read(seed[:]);e!=nil{return AuthorityRecord{},nil,e}
 c.Seed=binary.LittleEndian.Uint32(seed[:])
 s,e:=CreateGame(c)
 return AuthorityRecord{1,c,[]AuthorityStep{}},s,e
}
func CryptoDeck()([]string,error){
 cards:=Deck()
 for i:=len(cards)-1;i>0;i--{
  n,e:=rand.Int(rand.Reader,big.NewInt(int64(i+1)));if e!=nil{return nil,e}
  j:=int(n.Int64());cards[i],cards[j]=cards[j],cards[i]
 }
 return cards,nil
}
func validPrivateDeck(cards []string)bool{
 expected:=Deck();actual:=slices.Clone(cards);slices.Sort(expected);slices.Sort(actual)
 return slices.Equal(expected,actual)
}
func ApplyAuthority(s *State,step AuthorityStep)(*State,error){
 if step.Action.Type=="rematch"||step.Action.Seed!=nil{return nil,fmt.Errorf("invalid authority action")}
 if step.Action.Type=="deal"{if !validPrivateDeck(step.Deck){return nil,fmt.Errorf("invalid private deck")}}else if step.Deck!=nil{return nil,fmt.Errorf("unexpected private deck")}
 return apply(s,step.Action,step.Deck)
}
func RecordAuthority(r *AuthorityRecord,s *State,a Action)(*State,error){
 step:=AuthorityStep{Action:a}
 if a.Type=="deal"{var e error;step.Deck,e=CryptoDeck();if e!=nil{return nil,e}}
 next,e:=ApplyAuthority(s,step);if e!=nil{return nil,e}
 r.Steps=append(r.Steps,step);return next,nil
}
func ReplayAuthority(r AuthorityRecord)(*State,error){
 if r.Version!=1||r.Steps==nil||len(r.Steps)>20000{return nil,fmt.Errorf("invalid authority record")}
 s,e:=CreateGame(r.Config);if e!=nil{return nil,e}
 for _,step:=range r.Steps{s,e=ApplyAuthority(s,step);if e!=nil{return nil,e}}
 return s,nil
}
