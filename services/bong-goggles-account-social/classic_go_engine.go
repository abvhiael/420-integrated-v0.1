// GO-3 v1 deterministic authoritative engine; no external state or clock reads.
package social
import("encoding/json";"errors";"sort";"strings";"crypto/sha256";"encoding/hex";"reflect";"sync")
const GoRulesSpecification="1989 Japanese rules foundation; 19x19; integer half points; fixed handicap 2-9; simple ko; repeated whole-board positions require bilateral no-result agreement; two passes stop play; separate hypothetical confirmation board with ko-specific passes; bilateral dead and seki agreement; clocks supplied by trusted authority; disconnected sessions retain state."
type GoAction struct{Type string `json:"type"`;Actor int `json:"actor"`;Point *int `json:"point,omitempty"`;Elapsed *int `json:"elapsed,omitempty"`}
type GoState struct{Confirmation []int `json:"confirmation"`; ConfirmationTurn int `json:"confirmationTurn"`; ConfirmationBans [][]int `json:"confirmationBans"`;Version string `json:"version"`;Handicap int `json:"handicap"`;Komi int `json:"komi"`;Clock int `json:"clock"`;Board []int `json:"board"`;Turn int `json:"turn"`;Phase string `json:"phase"`;Captures []int `json:"captures"`;Remaining []int `json:"remaining"`;Ko int `json:"ko"`;Passes int `json:"passes"`;Positions []string `json:"positions"`;Dead []int `json:"dead"`;Seki []int `json:"seki"`;Accepted []bool `json:"accepted"`;Cycle bool `json:"cycle"`;Winner int `json:"winner"`;Reason string `json:"reason"`;Scores []int `json:"scores"`;History []GoAction `json:"history"`}
var errGo=errors.New("invalid go action or state")
func goPointValid(p int)bool{return p>=0&&p<361}
func goAdj(p int)[]int{a:=[]int{};if p%19>0{a=append(a,p-1)};if p%19<18{a=append(a,p+1)};if p>=19{a=append(a,p-19)};if p<342{a=append(a,p+19)};return a}
func goHas(a []int,x int)bool{for _,n:=range a{if n==x{return true}};return false}
func goGroup(b []int,p int)([]int,[]int){q:=[]int{p};seen:=map[int]bool{p:true};lib:=map[int]bool{};for i:=0;i<len(q);i++{for _,n:=range goAdj(q[i]){if b[n]==0{lib[n]=true}else if b[n]==b[p]&&!seen[n]{seen[n]=true;q=append(q,n)}}};l:=[]int{};for n:=range lib{l=append(l,n)};sort.Ints(q);sort.Ints(l);return q,l}
func goKey(b []int)string{var s strings.Builder;for _,v:=range b{s.WriteByte(byte('0'+v))};return s.String()}
func GoRulesHash()string{h:=sha256.Sum256([]byte("go\nv1\n"+GoRulesSpecification));return hex.EncodeToString(h[:])}
func NewGoState(h,k,clock int)(GoState,error){s:=GoState{};if (h!=0&&(h<2||h>9))||k< -100||k>100||clock<0||clock>86400000{return s,errGo};s=GoState{Confirmation:[]int{},ConfirmationBans:[][]int{[]int{},[]int{}},Version:"v1",Handicap:h,Komi:k,Clock:clock,Board:make([]int,361),Turn:1,Phase:"active",Captures:[]int{0,0},Remaining:[]int{clock,clock},Ko:-1,Dead:[]int{},Seki:[]int{},Accepted:[]bool{false,false},Scores:[]int{0,0},History:[]GoAction{}};if h>0{s.Turn=2;stars:=[]int{60,300,72,288};for i:=0;i<h&&i<4;i++{s.Board[stars[i]]=1};if h==5||h==7||h==9{s.Board[180]=1};if h>=6{s.Board[174]=1;s.Board[186]=1};if h>=8{s.Board[66]=1;s.Board[294]=1}};s.Positions=[]string{goKey(s.Board)};return s,nil}
func goPlace(s *GoState,p int)error{if !goPointValid(p)||s.Board[p]!=0||p==s.Ko{return errGo};b:=append([]int{},s.Board...);c:=s.Turn;b[p]=c;removed:=[]int{};for _,n:=range goAdj(p){if b[n]==3-c{g,l:=goGroup(b,n);if len(l)==0{for _,x:=range g{b[x]=0};removed=append(removed,g...)}}};g,l:=goGroup(b,p);if len(l)==0{return errGo};s.Board=b;s.Captures[c-1]+=len(removed);s.Ko=-1;if len(removed)==1&&len(g)==1&&len(l)==1{s.Ko=removed[0]};return nil}
func goReset(s *GoState){s.Confirmation=[]int{};s.ConfirmationTurn=0;s.ConfirmationBans=[][]int{[]int{},[]int{}};s.Dead=[]int{};s.Seki=[]int{};s.Accepted=[]bool{false,false}}
func goEnd(s *GoState,w int,r string){s.Phase="finished";s.Winner=w;s.Reason=r;s.Turn=0}
// Article 8 classification is conditional on the players' agreed life/death
// marks. It is not an Article 7 perfect-play life/death solver.
// Cells: 1/2 living stones; 3/4 living in seki; 5/6 territory;
// 7 dame; 8/9 non-territorial seki eyes; 10/11 dead, not removable.
type GoTerritory struct{Cells []int;Removed []int;Scores []int}
type goRegion struct{points,border []int;owner int}
func classifyGoTerritory(s GoState)GoTerritory{
 dead:=make([]bool,361);removed:=make([]bool,361)
 for _,p:=range s.Dead{dead[p]=true;removed[p]=true}
 for{
  b:=append([]int{},s.Board...);for p,yes:=range removed{if yes{b[p]=0}}
  groups:=make([][]int,361);for p,c:=range b{if c!=0&&groups[p]==nil{g,_:=goGroup(b,p);for _,x:=range g{groups[x]=g}}}
  seki:=make([]bool,361)
  mark:=func(p int){if b[p]!=0&&!dead[p]{for _,x:=range groups[p]{if !dead[x]{seki[x]=true}}}}
  // Article 8 derives seki from dame; a proposed mark cannot alter territory.
  seen:=make([]bool,361);regions:=[]goRegion{}
  for p,c:=range b{if c!=0||seen[p]{continue}
   q:=[]int{p};seen[p]=true;border:=[]int{};boundary:=make([]bool,361);colors:=[3]bool{};invalid:=false
   for i:=0;i<len(q);i++{for _,n:=range goAdj(q[i]){if b[n]==0{if !seen[n]{seen[n]=true;q=append(q,n)}}else if !boundary[n]{boundary[n]=true;border=append(border,n);if dead[n]{invalid=true}else{colors[b[n]]=true}}}}
   owner:=0;if !invalid&&colors[1]!=colors[2]{if colors[1]{owner=1}else{owner=2}}
   if owner==0{for _,n:=range border{mark(n)}}
   regions=append(regions,goRegion{q,border,owner})
  }
  // Article 10: dead stones can be taken as prisoners only in territory.
  // Restore an ineligible group and recompute until no further restoration.
  changed:=false
  for _,reg:=range regions{
   territorial:=reg.owner!=0;for _,n:=range reg.border{if seki[n]{territorial=false}}
   for _,p:=range reg.points{if removed[p]&&(!territorial||reg.owner!=3-s.Board[p]){
    g,_:=goGroup(s.Board,p);for _,x:=range g{if removed[x]{removed[x]=false;changed=true}}
   }}
  }
  if changed{continue}
  out:=GoTerritory{Cells:make([]int,361),Removed:[]int{},Scores:[]int{s.Captures[0]*2,s.Captures[1]*2+s.Komi}}
  for p,c:=range b{if removed[p]{out.Removed=append(out.Removed,p);out.Scores[2-s.Board[p]]+=2};if c!=0{if dead[p]{out.Cells[p]=9+c}else if seki[p]{out.Cells[p]=2+c}else{out.Cells[p]=c}}}
  for _,reg:=range regions{kind:=7;if reg.owner!=0{kind=4+reg.owner;for _,n:=range reg.border{if seki[n]{kind=7+reg.owner;break}};if kind==4+reg.owner{out.Scores[reg.owner-1]+=2*len(reg.points)}};for _,p:=range reg.points{out.Cells[p]=kind}}
  return out
 }
}
func goScore(s GoState)[]int{return classifyGoTerritory(s).Scores}
// Conservative unconditional-life proof: a surviving string has two
// distinct empty regions vital to it, whose entire stone boundaries also
// survive the elimination. Unknown positions are not declared dead.
// This proves a subset of Article 7(1), not capturable-but-alive cases.
func goUnconditionalAlive(board []int)[]bool{
 alive:=make([]bool,361)
 for color:=1;color<=2;color++{
  block:=make([]int,361);for p:=range block{block[p]=-1}
  groups:=[][]int{}
  for p,c:=range board{if c==color&&block[p]<0{g,_:=goGroup(board,p);id:=len(groups);groups=append(groups,g);for _,x:=range g{block[x]=id}}}
  type region struct{points []int;boundary map[int]bool;vital map[int]bool}
  regions:=[]region{};seen:=make([]bool,361)
  for p,c:=range board{if c!=0||seen[p]{continue}
   q:=[]int{p};seen[p]=true;boundary:=map[int]bool{};valid:=true
   for i:=0;i<len(q);i++{for _,n:=range goAdj(q[i]){if board[n]==0{if !seen[n]{seen[n]=true;q=append(q,n)}}else if board[n]!=color{valid=false}else{boundary[block[n]]=true}}}
   if !valid||len(boundary)==0{continue}
   vital:=map[int]bool{};for id:=range boundary{all:=true;for _,x:=range q{adjacent:=false;for _,n:=range goAdj(x){if block[n]==id{adjacent=true;break}};if !adjacent{all=false;break}};if all{vital[id]=true}}
   regions=append(regions,region{q,boundary,vital})
  }
  active:=make([]bool,len(groups));for i:=range active{active[i]=true}
  for{count:=make([]int,len(groups));for _,reg:=range regions{valid:=true;for id:=range reg.boundary{if !active[id]{valid=false;break}};if valid{for id:=range reg.vital{count[id]++}}}
   changed:=false;for id,yes:=range active{if yes&&count[id]<2{active[id]=false;changed=true}};if !changed{break}
  }
  for id,yes:=range active{if yes{for _,p:=range groups[id]{alive[p]=true}}}
 }
 return alive
}

func goTransition(s *GoState,a GoAction)error{c,t:=a.Actor,a.Type;if s.Phase=="finished"||c<1||c>2||len(s.History)>=4096{return errGo};if a.Point!=nil&&t!="place"&&t!="dead"&&t!="seki"&&t!="confirm-place"&&t!="confirm-ko-pass"{return errGo};if a.Elapsed!=nil&&t!="place"&&t!="pass"&&t!="timeout"{return errGo};elapsed:=0;if a.Elapsed!=nil{elapsed=*a.Elapsed}
switch{case t=="resign":goEnd(s,3-c,"resign")
case t=="timeout":if s.Phase!="active"||c!=s.Turn||s.Clock==0||a.Elapsed==nil||elapsed<s.Remaining[c-1]||elapsed>86400000{return errGo};s.Remaining[c-1]=0;goEnd(s,3-c,"timeout")
case s.Phase=="active":if c!=s.Turn||(t!="place"&&t!="pass")||elapsed<0||elapsed>86400000||(s.Clock==0&&elapsed!=0)||(s.Clock>0&&elapsed>=s.Remaining[c-1]){return errGo};if s.Clock>0{s.Remaining[c-1]-=elapsed};if t=="pass"{s.Ko=-1;s.Passes++;s.Turn=3-c;if s.Passes==2{s.Phase="scoring";goReset(s)}}else{if a.Point==nil{return errGo};if e:=goPlace(s,*a.Point);e!=nil{return e};s.Passes=0;s.Turn=3-c;k:=goKey(s.Board);for _,old:=range s.Positions{if old==k{s.Phase="cycle";s.Cycle=true;goReset(s);break}};s.Positions=append(s.Positions,k)}
case s.Phase=="cycle":if t=="resume"{s.Phase="active";s.Cycle=false;goReset(s)}else if t=="noresult"{s.Accepted[c-1]=true;if s.Accepted[0]&&s.Accepted[1]{goEnd(s,0,"no-result")}}else{return errGo}
case s.Phase=="confirmation":switch t{case "confirm-end":s.Phase="scoring";goReset(s);case "confirm-place","confirm-pass","confirm-ko-pass":if e:=goConfirm(s,a);e!=nil{return e};default:return errGo}
case s.Phase=="scoring":switch t{case "confirm-start":s.Phase="confirmation";s.Confirmation=append([]int{},s.Board...);s.ConfirmationTurn=3-c;s.ConfirmationBans=[][]int{[]int{},[]int{}};s.Accepted=[]bool{false,false};case "resume":s.Phase="active";s.Turn=3-c;s.Passes=0;s.Ko=-1;goReset(s);case "accept":for _,review:=range goArticle7ScoringReview(*s){if review.Conflict{return errGo}};s.Accepted[c-1]=true;if s.Accepted[0]&&s.Accepted[1]{s.Scores=goScore(*s);w:=0;if s.Scores[0]>s.Scores[1]{w=1}else if s.Scores[1]>s.Scores[0]{w=2};goEnd(s,w,"score")};case "dead","seki":if a.Point==nil||!goPointValid(*a.Point)||s.Board[*a.Point]==0{return errGo};g,_:=goGroup(s.Board,*a.Point);status:=goArticle7Status(s.Board,g[0]);if (t=="dead"&&status=="alive")||(t=="seki"&&status=="dead"){return errGo};f,o:=&s.Dead,&s.Seki;if t=="seki"{f,o=o,f};on:=true;for _,p:=range g{on=on&&goHas(*f,p)};filter:=func(a []int)[]int{r:=[]int{};for _,p:=range a{if !goHas(g,p){r=append(r,p)}};return r};*f=filter(*f);*o=filter(*o);if !on{*f=append(*f,g...);sort.Ints(*f)};s.Accepted=[]bool{false,false};default:return errGo}
default:return errGo};s.History=append(s.History,a);if len(s.History)==4096&&s.Phase!="finished"{goEnd(s,0,"journal-capacity")};return nil}
func ReplayGo(h,k,clock int,actions []GoAction)(GoState,error){s,e:=NewGoState(h,k,clock);if e!=nil||len(actions)>4096{return s,errGo};for _,a:=range actions{if e=goTransition(&s,a);e!=nil{return GoState{},e}};return s,nil}
func ValidateGoState(s GoState)error{r,e:=ReplayGo(s.Handicap,s.Komi,s.Clock,s.History);if e!=nil||!reflect.DeepEqual(r,s){return errGo};return nil}
func ApplyGo(s GoState,a GoAction)(GoState,error){if e:=ValidateGoState(s);e!=nil{return GoState{},e};r,e:=ReplayGo(s.Handicap,s.Komi,s.Clock,s.History);if e!=nil{return GoState{},e};if e=goTransition(&r,a);e!=nil{return GoState{},e};return r,nil}
func CanonicalGo(s GoState)([]byte,error){if e:=ValidateGoState(s);e!=nil{return nil,e};b,e:=json.Marshal(s);if e!=nil{return nil,e};var v any;if e=json.Unmarshal(b,&v);e!=nil{return nil,e};return json.Marshal(v)}

// Article 7(2): hypothetical recapture requires a pass for that particular ko.
// Confirmation moves never change the actual position or prisoners.
func goConfirm(s *GoState,a GoAction)error{c:=a.Actor;if c!=s.ConfirmationTurn{return errGo};switch a.Type{case "confirm-pass":case "confirm-ko-pass":if a.Point==nil||!goHas(s.ConfirmationBans[c-1],*a.Point){return errGo};out:=[]int{};for _,p:=range s.ConfirmationBans[c-1]{if p!=*a.Point{out=append(out,p)}};s.ConfirmationBans[c-1]=out
case "confirm-place":if a.Point==nil{return errGo};trial,e:=goConfirmationPlacement(s.Confirmation,c,*a.Point,s.ConfirmationBans[c-1]);if e!=nil{return e};out:=[]int{};for _,p:=range s.ConfirmationBans[c-1]{if p!=*a.Point{out=append(out,p)}};s.ConfirmationBans[c-1]=out;s.Confirmation=trial.Board;if trial.Ko>=0&&!goHas(s.ConfirmationBans[2-c],trial.Ko){s.ConfirmationBans[2-c]=append(s.ConfirmationBans[2-c],trial.Ko);sort.Ints(s.ConfirmationBans[2-c])}
default:return errGo};s.ConfirmationTurn=3-c;return nil}

func goConfirmationPlacement(board []int,actor,p int,bans []int)(GoState,error){trial:=GoState{Board:board,Turn:actor,Ko:-1,Captures:[]int{0,0}};if e:=goPlace(&trial,p);e!=nil{return trial,e};if goHas(bans,p)&&trial.Ko>=0{return trial,errGo};return trial,nil}

// Review each complete string once using its canonical representative.
// Known contradictions cannot be accepted; an unproved status is not
// promoted to a proof and remains eligible for bilateral agreement.
type goArticle7Review struct{Point int;Status string;Conflict bool}
// GO-4: the proof depends only on the exact board and unconditional
// boundaries, not on score proposals. Reuse the identical bounded verdicts
// during bilateral acceptance, journal replay and legal projection.
// Four immutable board entries; no lock is held during the proof search.
var goScoringCache=struct{sync.Mutex;keys []string;values map[string][361]string}{values:map[string][361]string{}}
func goScoringStatuses(board []int)[361]string{
 key:=goKey(board);goScoringCache.Lock();cached,ok:=goScoringCache.values[key];goScoringCache.Unlock();if ok{return cached}
 fixed:=goUnconditionalAlive(board);var out [361]string;for p,c:=range board{if c==0{continue};g,_:=goGroup(board,p);if g[0]==p{out[p]=goArticle7Proof(board,p,fixed)}}
 goScoringCache.Lock();defer goScoringCache.Unlock();if _,ok:=goScoringCache.values[key];!ok{if len(goScoringCache.keys)>=4{delete(goScoringCache.values,goScoringCache.keys[0]);goScoringCache.keys=goScoringCache.keys[1:]};goScoringCache.keys=append(goScoringCache.keys,key);goScoringCache.values[key]=out};return out
}
func goArticle7ScoringReview(s GoState)[]goArticle7Review{
 statuses:=goScoringStatuses(s.Board);out:=[]goArticle7Review{};var cells []int
 if len(s.Seki)>0{cells=classifyGoTerritory(s).Cells}
 for p,c:=range s.Board{
  if c==0{continue};g,_:=goGroup(s.Board,p);if g[0]!=p{continue}
  status:=statuses[p];conflict:=false
  for _,q:=range g{if status=="dead"&&(!goHas(s.Dead,q)||goHas(s.Seki,q))||status=="alive"&&goHas(s.Dead,q)||cells!=nil&&goHas(s.Seki,q)&&cells[q]!=2+s.Board[q]{conflict=true;break}}
  out=append(out,goArticle7Review{p,status,conflict})
 }
 return out
}
