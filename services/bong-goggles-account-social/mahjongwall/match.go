package mahjongwall

import (
 "bytes"
 "encoding/json"
 "io"
 "reflect"
 "fmt"
 "sync"
)

type AwardExplanation struct{ID string `json:"id"`;Label string `json:"label"`;Faan int `json:"faan"`}
type LimitExplanation struct{ID string `json:"id"`;Label string `json:"label"`}
var awardCatalogue=map[string]AwardExplanation{
"all-chows":{"all-chows","All Chows",1},
"all-pungs":{"all-pungs","All Pungs",3},
"half-flush":{"half-flush","Half Flush",3},
"full-flush":{"full-flush","Full Flush",7},
"mixed-terminals":{"mixed-terminals","Mixed Terminals",1},
"dragon-set":{"dragon-set","Dragon Set",1},
"seat-wind":{"seat-wind","Seat Wind",1},
"prevailing-wind":{"prevailing-wind","Prevailing Wind",1},
"concealed":{"concealed","Concealed",1},
"self-draw":{"self-draw","Self Draw",1},
"last-wall-tile":{"last-wall-tile","Last Wall Tile",1},
"kong-replacement":{"kong-replacement","Kong Replacement",1},
"double-kong":{"double-kong","Double Kong",8},
"robbing-added-kong":{"robbing-added-kong","Robbing Added Kong",1},
"own-flower":{"own-flower","Own Flower",1},
"own-season":{"own-season","Own Season",1},
"no-traditional-bonuses":{"no-traditional-bonuses","No Traditional Bonuses",1},
"all-flowers":{"all-flowers","All Flowers",2},
"all-seasons":{"all-seasons","All Seasons",2},
"cannabis-bonus":{"cannabis-bonus","Cannabis Bonus",1},
"seven-pairs":{"seven-pairs","Seven Pairs",4},
"little-three-dragons":{"little-three-dragons","Little Three Dragons",5},
"three-great-scholars":{"three-great-scholars","Three Great Scholars",8},
"little-four-winds":{"little-four-winds","Little Four Winds",6},
"great-four-winds":{"great-four-winds","Great Four Winds",13},
"all-honours":{"all-honours","All Honours",10},
"all-terminals":{"all-terminals","All Terminals",10},
"jade-dragon":{"jade-dragon","Jade Dragon",13},
"ruby-dragon":{"ruby-dragon","Ruby Dragon",13},
"pearl-dragon":{"pearl-dragon","Pearl Dragon",13},
"hidden-treasure":{"hidden-treasure","Hidden Treasure",10},
"nine-gates":{"nine-gates","Nine Gates",10},
"four-kongs":{"four-kongs","Four Kongs",13},
"thirteen-orphans":{"thirteen-orphans","Thirteen Orphans",13},
"heavenly-hand":{"heavenly-hand","Heavenly Hand",13},
"earthly-hand":{"earthly-hand","Earthly Hand",13},
"great-flowers":{"great-flowers","Great Flowers",13},
"green-goddess":{"green-goddess","Green Goddess",13},
}
type ScoreExplanation struct{Outcome string `json:"outcome"`;Awards []AwardExplanation `json:"awards"`;MatchedLimits []LimitExplanation `json:"matchedLimits"`;UncappedFaan int `json:"uncappedFaan"`;Faan int `json:"faan"`;CapReduction int `json:"capReduction"`;Points int `json:"points"`;DealerMultiplier int `json:"dealerMultiplier"`;Deltas []int `json:"deltas"`;Summary string `json:"summary"`}
func explainResult(r *Result)(ScoreExplanation,error){
 e:=ScoreExplanation{Awards:[]AwardExplanation{},MatchedLimits:[]LimitExplanation{},DealerMultiplier:1};if r==nil{return e,errState}
 e.Deltas=append([]int{},r.Deltas...);e.Outcome=map[string]string{"self":"Self-draw","discard":"Discard win","rob":"Robbed added kong","flowers":"Great Flowers","draw":"Draw"}[r.Mode];if e.Outcome==""{return e,errState}
 if r.Mode=="draw"{if r.Score!=nil||r.Winner!=nil||r.Payer!=nil||!reflect.DeepEqual(r.Deltas,[]int{0,0,0,0}){return e,errState};e.Summary="Draw: no qualifying victory. No points exchanged.";return e,nil}
 if r.Score==nil||r.Winner==nil||!validSeat(*r.Winner){return e,errState}
 for _,id:=range r.Score.Awards{a,ok:=awardCatalogue[id];if !ok{return e,errState};e.Awards=append(e.Awards,a);e.UncappedFaan+=a.Faan}
 for _,id:=range r.Score.MatchedLimits{a,ok:=awardCatalogue[id];if !ok{return e,errState};e.MatchedLimits=append(e.MatchedLimits,LimitExplanation{id,a.Label})}
 e.Faan=r.Score.Faan;e.Points=r.Score.Points;e.CapReduction=e.UncappedFaan-e.Faan
 capped:=e.UncappedFaan;if capped>13{capped=13};if capped!=e.Faan{return e,errState}
 d,err:=SettleWin(r.Score,*r.Winner,r.Payer);if err!=nil||!reflect.DeepEqual(d,r.Deltas){return e,errState}
 payment:=fmt.Sprintf("Payer transfers %d to the winner; other players pay zero.",e.Points);if r.Payer==nil{payment=fmt.Sprintf("Each opponent pays %d; winner receives %d.",e.Points/2,3*e.Points/2)}
 e.Summary=fmt.Sprintf("%s: %d faan, %d base virtual points. %s Dealer multiplier: 1.",e.Outcome,e.Faan,e.Points,payment);return e,nil
}
type MatchRecord struct{HandNumber int `json:"handNumber"`;Dealer int `json:"dealer"`;RoundWind string `json:"roundWind"`;Result *Result `json:"result"`;Points []int `json:"points"`;Explanation ScoreExplanation `json:"explanation"`}
type Placement struct{Seat int `json:"seat"`;Points int `json:"points"`;Place int `json:"place"`}
type MatchSnapshot struct{Ruleset string `json:"ruleset"`;Revision string `json:"revision"`;InitialDealer int `json:"initialDealer"`;Dealer int `json:"dealer"`;RoundWind *string `json:"roundWind"`;Rotations int `json:"rotations"`;HandNumber int `json:"handNumber"`;Phase string `json:"phase"`;Points []int `json:"points"`;History []MatchRecord `json:"history"`;Hand HandState `json:"hand"`;Placements []Placement `json:"placements"`}
// Match owns authoritative state. Only trusted service code may construct or advance it.
// Snapshots contain hidden information and must never be returned as client projections.
type Match struct{mu sync.Mutex;s MatchSnapshot;nextWall func()([]string,error)}
func matchInitialPoints()[]int{return []int{25000,25000,25000,25000}}
func newMatch(h HandState,next func()([]string,error))(*Match,error){
 m:=&Match{s:MatchSnapshot{Ruleset:Ruleset,Revision:Revision,InitialDealer:h.Dealer,Dealer:h.Dealer,RoundWind:ptr("east"),HandNumber:1,Phase:"playing",Points:matchInitialPoints(),History:[]MatchRecord{},Placements:[]Placement{}},nextWall:next};if e:=m.accept(h);e!=nil{return nil,e};return m,nil
}
func NewSecureMatch()(*Match,error){h,e:=NewSecureHand("east",matchInitialPoints());if e!=nil{return nil,e};return newMatch(h,SecureWall)}
func matchFromFixtureWalls(walls [][]string,dealer int)(*Match,error){if len(walls)==0{return nil,errState};q:=make([][]string,len(walls));for i,w:=range walls{q[i]=append([]string{},w...)};h,e:=HandFromFixtureWall(q[0],dealer,"east",matchInitialPoints());if e!=nil{return nil,e};q=q[1:];return newMatch(h,func()([]string,error){if len(q)==0{return nil,errState};w:=q[0];q=q[1:];return w,nil})}
func (m *Match)accept(h HandState)error{
 s:=&m.s;if !validPoints(h.Points)||!reflect.DeepEqual(h.InitialPoints,s.Points){return errState}
 if h.Phase!="terminal"{s.Hand=h;return nil}
 r:=h.Result;e,err:=explainResult(r);if err!=nil{return err};for i,x:=range s.Points{if h.Points[i]!=x+r.Deltas[i]{return errState}}
 s.Hand=h;s.History=append(s.History,MatchRecord{s.HandNumber,h.Dealer,h.RoundWind,r,append([]int{},h.Points...),e});s.Points=append([]int{},h.Points...)
 if r.Winner!=nil&&*r.Winner!=h.Dealer{s.Rotations++;s.Dealer=(h.Dealer+1)%4}
 s.Phase="between-hands";if s.Rotations==16{s.Phase="complete";s.RoundWind=nil;for i,x:=range s.Points{rank:=1;for _,y:=range s.Points{if y>x{rank++}};s.Placements=append(s.Placements,Placement{i,x,rank})}}else{s.RoundWind=ptr(winds[s.Rotations/4])}
 return nil
}
func (m *Match)snapshot()(MatchSnapshot,error){b,e:=json.Marshal(m.s);if e!=nil{return MatchSnapshot{},e};var s MatchSnapshot;e=json.Unmarshal(b,&s);return s,e}
func (m *Match)Snapshot()(MatchSnapshot,error){m.mu.Lock();defer m.mu.Unlock();return m.snapshot()}
func (m *Match)Apply(number int,c HandCommand)(MatchSnapshot,error){m.mu.Lock();defer m.mu.Unlock();if m.s.Phase!="playing"||number!=m.s.HandNumber{return MatchSnapshot{},errState};h,e:=ApplyHandCommand(m.s.Hand,c);if e!=nil{return MatchSnapshot{},e};if e=m.accept(h);e!=nil{return MatchSnapshot{},e};return m.snapshot()}
// ApplyJSON is the strict command ingress. Unknown fields, including score,
// points and result, are rejected before any authoritative transition.
func (m *Match)ApplyJSON(number int,raw []byte)(MatchSnapshot,error){
 var c HandCommand;dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields();if e:=dec.Decode(&c);e!=nil{return MatchSnapshot{},e};var extra any;if e:=dec.Decode(&extra);e!=io.EOF{return MatchSnapshot{},errState}
 var fields map[string]json.RawMessage;if e:=json.Unmarshal(raw,&fields);e!=nil{return MatchSnapshot{},e}
 allowed:=map[string][]string{"draw":{"type","seat","rev"},"discard":{"type","seat","rev","id"},"mahjong":{"type","seat","rev"},"concealed-kong":{"type","seat","rev","ids"},"added-kong":{"type","seat","rev","id","meldIndex"},"claim":{"type","seat","window","choice","rev"}}[c.Type];if allowed==nil||fields["seat"]==nil||string(fields["seat"])=="null"{return MatchSnapshot{},errState};for k:=range fields{if !has(allowed,k){return MatchSnapshot{},errState}}
 return m.Apply(number,c)
}
func (m *Match)Expire(number,token int)(MatchSnapshot,error){m.mu.Lock();defer m.mu.Unlock();if m.s.Phase!="playing"||number!=m.s.HandNumber{return MatchSnapshot{},errState};h,e:=ExpireClaimWindow(m.s.Hand,token);if e!=nil{return MatchSnapshot{},e};if e=m.accept(h);e!=nil{return MatchSnapshot{},e};return m.snapshot()}
func (m *Match)Next(number int)(MatchSnapshot,error){m.mu.Lock();defer m.mu.Unlock();s:=&m.s;if s.Phase!="between-hands"||number!=s.HandNumber||int64(s.HandNumber)>=9007199254740991{return MatchSnapshot{},errState}
 w,e:=m.nextWall();if e!=nil{return MatchSnapshot{},e};h,e:=HandFromFixtureWall(w,s.Dealer,*s.RoundWind,s.Points);if e!=nil{return MatchSnapshot{},e}
 oldNumber,oldPhase:=s.HandNumber,s.Phase;s.HandNumber++;s.Phase="playing";if e=m.accept(h);e!=nil{s.HandNumber=oldNumber;s.Phase=oldPhase;return MatchSnapshot{},e};return m.snapshot()
}
