package mahjongwall

import (
 "sort"
 "strings"
 "fmt"
)
var faanPoints=[]int{10,20,40,80,160,240,320,480,640,960,1280,1920,2560,3840}
var winds=[]string{"east","south","west","north"}
var faceIndex=func()map[string]int{m:=map[string]int{};for _,t:=range inventory{if !t.Bonus{if _,ok:=m[t.Face];!ok{m[t.Face]=len(m)}}};return m}()
type Meld struct {Kind string `json:"kind"`; IDs []string `json:"ids"`; From *int `json:"from"`; DiscardIndex *int `json:"discardIndex"`}
type Score struct{Faan int `json:"faan"`;Points int `json:"points"`;Awards []string `json:"awards"`;MatchedLimits []string `json:"matchedLimits"`}
type scoreContext struct{hand []string;melds []Meld;bonuses []string;winningID,mode,seatWind,roundWind string;opening,earthly,last bool;kongChain int}
type scoringSet struct{kind string;i int;open bool}
type shape struct{kind string;pair int;sets []scoringSet}
type award struct{id string;faan int}
type interpretation struct{category int;score Score;decomposition string}
func suit(i int)int{if i>=0&&i<27{return i/9};return -1}
func isTerminal(i int)bool{return i>=0&&i<27&&(i%9==0||i%9==8)}
func isHonour(i int)bool{return i>=27&&i<34}
func windIndex(w string)int{for i,v:=range winds{if v==w{return i}};return -1}
func countFaces(ids []string)([34]int,bool){var c [34]int;for _,id:=range ids{t,ok:=byID[id];i,ok2:=faceIndex[t.Face];if !ok||!ok2{return c,false};c[i]++};return c,true}
func decompose(c [34]int,n int,sets []scoringSet,out *[][]scoringSet){i:=0;for i<34&&c[i]==0{i++};if i==34{if n==0{*out=append(*out,append([]scoringSet{},sets...))};return};if n==0{return};if c[i]>=3{a:=c;a[i]-=3;decompose(a,n-1,append(sets,scoringSet{"pung",i,false}),out)};if i<27&&i%9<=6&&c[i+1]>0&&c[i+2]>0{a:=c;a[i]--;a[i+1]--;a[i+2]--;decompose(a,n-1,append(sets,scoringSet{"chow",i,false}),out)}}
// Validate scoring inputs at the evaluator boundary, including declared melds.
func validScoreMeld(m Meld)bool{
 switch m.Kind{case "chow":return chowIDs(m.IDs);case "pung":return len(m.IDs)==3&&sameFace(m.IDs);case "concealed-kong","exposed-kong","added-kong":return len(m.IDs)==4&&sameFace(m.IDs)};return false
}
func shapeKey(sh shape)string{a:=[]string{};for _,m:=range sh.sets{o:=0;if m.open{o=1};a=append(a,fmt.Sprintf("%s:%02d:%d",m.kind,m.i,o))};sort.Strings(a);return strings.Join(append([]string{sh.kind,fmt.Sprintf("%02d",sh.pair+1)},a...),"|")}
func winningShapes(hand []string,melds []Meld)[]shape{
 c,ok:=countFaces(hand);n:=4-len(melds);out:=[]shape{};if !ok||n<0||len(hand)!=3*n+2{return out};for _,m:=range melds{if !validScoreMeld(m){return out}}
 fixed:=[]scoringSet{};for _,m:=range melds{low:=34;for _,id:=range m.IDs{v,ok:=faceIndex[byID[id].Face];if !ok{return out};if v<low{low=v}};k:="pung";if m.Kind=="chow"{k="chow"};fixed=append(fixed,scoringSet{k,low,m.Kind!="concealed-kong"})}
 for i:=0;i<34;i++{if c[i]>=2{a:=c;a[i]-=2;ss:=[][]scoringSet{};decompose(a,n,nil,&ss);for _,s:=range ss{out=append(out,shape{"standard",i,append(append([]scoringSet{},fixed...),s...)})}}}
 if len(melds)==0{pairs:=0;orphans:=true;for i,x:=range c{if x==2{pairs++};if isTerminal(i)||isHonour(i){if x<1||x>2{orphans=false}}else if x!=0{orphans=false}};if pairs==7{out=append(out,shape{"seven-pairs",-1,nil})};if orphans{out=append(out,shape{"thirteen-orphans",-1,nil})}}
 unique:=map[string]shape{};for _,sh:=range out{sort.Slice(sh.sets,func(i,j int)bool{a,b:=sh.sets[i],sh.sets[j];if a.kind!=b.kind{return a.kind<b.kind};if a.i!=b.i{return a.i<b.i};return !a.open&&b.open});unique[shapeKey(sh)]=sh};keys:=[]string{};for k:=range unique{keys=append(keys,k)};sort.Strings(keys);out=[]shape{};for _,k:=range keys{out=append(out,unique[k])};return out
}
func containsAll(set map[string]bool,ids []string)bool{for _,id:=range ids{if !set[id]{return false}};return true}
func intAll(a []int,p func(int)bool)bool{for _,x:=range a{if !p(x){return false}};return true}
func evaluateScore(c scoreContext,matched map[string]bool)*Score{
 if windIndex(c.seatWind)<0||windIndex(c.roundWind)<0||c.kongChain<0||c.kongChain>4||len(c.melds)>4{return nil};for _,m:=range c.melds{if !validScoreMeld(m){return nil}}
 seen:=map[string]bool{};ids:=append([]string{},c.hand...);for _,m:=range c.melds{ids=append(ids,m.IDs...)};allOrd:=[]int{};for _,id:=range ids{t,ok:=byID[id];v,ok2:=faceIndex[t.Face];if !ok||!ok2||seen[id]{return nil};seen[id]=true;allOrd=append(allOrd,v)}
 b:=map[string]bool{};for _,id:=range c.bonuses{t,ok:=byID[id];if !ok||!t.Bonus||seen[id]{return nil};seen[id]=true;b[t.Face]=true};fl,se:=containsAll(b,flowers),containsAll(b,seasons)
 if c.mode=="flowers"{if fl&&se{matched["great-flowers"]=true;return &Score{13,3840,[]string{"great-flowers"},[]string{"great-flowers"}}};return nil};if fl&&se{return nil}
 if c.mode!="self"&&c.mode!="discard"&&c.mode!="rob"||!has(c.hand,c.winningID){return nil}
 options:=winningShapes(c.hand,c.melds);if len(options)==0{return nil}
 suits:=map[int]bool{};hasHon:=false;for _,i:=range allOrd{if isHonour(i){hasHon=true}else{suits[suit(i)]=true}}
 closed:=true;for _,m:=range c.melds{if m.Kind!="concealed-kong"{closed=false}};wi:=faceIndex[byID[c.winningID].Face]
 wins:=[]interpretation{};limits:=map[string]bool{};event:=[]award{}
 if c.mode=="self"{event=append(event,award{"self-draw",1});if c.last{event=append(event,award{"last-wall-tile",1})};if c.kongChain>0{if c.kongChain>=2{event=append(event,award{"double-kong",8})}else{event=append(event,award{"kong-replacement",1})}}};if c.mode=="rob"{event=append(event,award{"robbing-added-kong",1})}
 decomposition:=shapeKey(options[0]);add:=func(cat int,a []award){f:=0;names:=[]string{};for _,x:=range a{f+=x.faan;names=append(names,x.id)};if f>13{f=13};if f>=3{sort.Strings(names);wins=append(wins,interpretation{cat,Score{f,faanPoints[f],names,nil},decomposition})}}
 limit:=func(id string){matched[id]=true;limits[id]=true;add(2,[]award{{id,13}})}
 exclusive:=func(id string){matched[id]=true;add(1,append([]award{{id,10}},event...))}
 if c.opening&&c.mode=="self"&&c.seatWind=="east"&&len(c.melds)==0&&c.kongChain==0{limit("heavenly-hand")};if c.earthly&&c.mode=="discard"&&c.seatWind!="east"&&len(c.melds)==0&&c.kongChain==0{limit("earthly-hand")}
 // Only the frozen winning methods and shapes qualify; declared tiles count.
 greenShape:=false;for _,sh:=range options{if sh.kind=="standard"||sh.kind=="seven-pairs"{greenShape=true;break}}
 if (c.mode=="self"||c.mode=="discard")&&greenShape&&intAll(allOrd,func(i int)bool{return suit(i)==1})&&containsAll(b,cannabis){limit("green-goddess")}
 if intAll(allOrd,isHonour){exclusive("all-honours")};if intAll(allOrd,isTerminal){exclusive("all-terminals")}
 if len(c.melds)==4{ok:=true;for _,m:=range c.melds{if len(m.IDs)!=4{ok=false}};if ok{limit("four-kongs")}}
 if len(c.melds)==0&&len(suits)==1&&!hasHon{pre:=[]string{};for _,id:=range c.hand{if id!=c.winningID{pre=append(pre,id)}};counts,_:=countFaces(pre);start:=0;for s:=range suits{start=s*9};ok:=true;for i,n:=range []int{3,1,1,1,1,1,1,1,3}{if counts[start+i]!=n{ok=false}};if ok{exclusive("nine-gates")}}
 for _,sh:=range options{
  decomposition=shapeKey(sh)
  if sh.kind=="thirteen-orphans"{limit("thirteen-orphans");continue}
  aw:=append([]award{},event...);a,p:=sh.sets,sh.pair;ts,drag,ws:=[]scoringSet{},[]scoringSet{},[]scoringSet{}
  for _,m:=range a{if m.kind!="chow"{ts=append(ts,m);if m.i>=31{drag=append(drag,m)};if m.i>=27&&m.i<=30{ws=append(ws,m)}}}
  if sh.kind=="seven-pairs"{matched["seven-pairs"]=true;aw=append(aw,award{"seven-pairs",4})}
  if sh.kind=="standard"{
   if len(ts)==0{aw=append(aw,award{"all-chows",1})};if len(ts)==4{aw=append(aw,award{"all-pungs",3})}
   hasTerm:=false;for _,i:=range allOrd{if isTerminal(i){hasTerm=true}};if hasTerm&&hasHon&&intAll(allOrd,func(i int)bool{return isTerminal(i)||isHonour(i)}){aw=append(aw,award{"mixed-terminals",1})}
   if len(drag)==3{matched["three-great-scholars"]=true;aw=append(aw,award{"three-great-scholars",8})}else if len(drag)==2&&p>=31{matched["little-three-dragons"]=true;aw=append(aw,award{"little-three-dragons",5})}else{for range drag{aw=append(aw,award{"dragon-set",1})}}
   if len(ws)==4{limit("great-four-winds")};if len(ws)==3&&p>=27&&p<=30{matched["little-four-winds"]=true;aw=append(aw,award{"little-four-winds",6})}else{for _,m:=range ws{if m.i==27+windIndex(c.seatWind){aw=append(aw,award{"seat-wind",1})};if m.i==27+windIndex(c.roundWind){aw=append(aw,award{"prevailing-wind",1})}}}
   concealed:=true;for _,m:=range a{if m.open{concealed=false}};if len(ts)==4&&concealed&&(c.mode=="self"||c.mode=="discard"&&p==wi){exclusive("hidden-treasure")}
   for j,name:=range []string{"ruby-dragon","jade-dragon","pearl-dragon"}{matched,n:=false,0;for _,m:=range ts{if m.i==31+j{matched=true};if suit(m.i)==j{n++}};if len(ts)==4&&matched&&n==3&&suit(p)==j{limit(name)}}
  }
  if len(suits)==1{if hasHon{aw=append(aw,award{"half-flush",3})}else{aw=append(aw,award{"full-flush",7})}};if closed{aw=append(aw,award{"concealed",1})}
  if fl{aw=append(aw,award{"all-flowers",2})}else if b[flowers[windIndex(c.seatWind)]]{aw=append(aw,award{"own-flower",1})}
  if se{aw=append(aw,award{"all-seasons",2})}else if b[seasons[windIndex(c.seatWind)]]{aw=append(aw,award{"own-season",1})}
  noTrad:=true;for x:=range b{if traditional[x]{noTrad=false}};if noTrad{aw=append(aw,award{"no-traditional-bonuses",1})};for _,x:=range cannabis{if b[x]{aw=append(aw,award{"cannabis-bonus",1})}};add(0,aw)
 }
 sort.SliceStable(wins,func(i,j int)bool{a,b:=wins[i],wins[j];if a.score.Faan!=b.score.Faan{return a.score.Faan>b.score.Faan};if a.category!=b.category{return a.category>b.category};ak,bk:=strings.Join(a.score.Awards,","),strings.Join(b.score.Awards,",");if ak!=bk{return ak<bk};return a.decomposition<b.decomposition})
 // Preserve every fixed-limit identity without adding another settlement.
 if len(wins)==0{return nil};s:=wins[0].score;s.MatchedLimits=[]string{};for l:=range limits{s.MatchedLimits=append(s.MatchedLimits,l)};sort.Strings(s.MatchedLimits);return &s
}
// Keep the settlement result stable; expose matched catalogue labels separately.
func scoreHand(c scoreContext)*Score{return evaluateScore(c,map[string]bool{})}
func recognizeSpecialHands(c scoreContext)(*Score,[]string){matched:=map[string]bool{};sc:=evaluateScore(c,matched);labels:=[]string{};for id:=range matched{labels=append(labels,id)};sort.Strings(labels);return sc,labels}
func SettleWin(sc *Score,winner int,payer *int)([]int,error){if sc==nil||sc.Faan<3||sc.Faan>13||sc.Points!=faanPoints[sc.Faan]||!validSeat(winner)||payer!=nil&&(!validSeat(*payer)||*payer==winner){return nil,errState};d:=[]int{0,0,0,0};if payer==nil{for i:=range d{d[i]=-sc.Points/2};d[winner]=3*sc.Points/2}else{d[winner]=sc.Points;d[*payer]=-sc.Points};return d,nil}
