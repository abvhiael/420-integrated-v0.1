package mahjongwall

import (
 "encoding/json"
 "reflect"
 "sort"
)
type HandPlayer struct {
 Hand []string `json:"hand"`
 Bonuses []string `json:"bonuses"`
 Pending []string `json:"pending"`
 Melds []Meld `json:"melds"`
 Passed []string `json:"passed"`
}
type HandDiscard struct{Seat int `json:"seat"`; ID string `json:"id"`; ClaimedBy *int `json:"claimedBy"`}
type Choice struct{Kind string `json:"kind"`; IDs []string `json:"ids"`}
type ClaimWindow struct{
 Kind string `json:"kind"`;From int `json:"from"`;ID string `json:"id"`;Earthly bool `json:"earthly"`;MeldIndex *int `json:"meldIndex"`;Token int `json:"token"`
 Choices [][]Choice `json:"choices"`;Responses []*int `json:"responses"`
}
type Result struct{Mode string `json:"mode"`;Winner *int `json:"winner"`;Payer *int `json:"payer"`;WinningID *string `json:"winningId"`;Score *Score `json:"score"`;Deltas []int `json:"deltas"`}
type HandState struct{
 Ruleset string `json:"ruleset"`;Revision string `json:"revision"`;Wall []string `json:"wall"`
 Head int `json:"head"`;Tail int `json:"tail"`;Dealer int `json:"dealer"`;Turn int `json:"turn"`
 Phase string `json:"phase"`;Reason *string `json:"reason"`;Winner *int `json:"winner"`
 Players []HandPlayer `json:"players"`;Discards []HandDiscard `json:"discards"`;LastDraw *Draw `json:"lastDraw"`
 Points []int `json:"points"`;InitialPoints []int `json:"initialPoints"`;RoundWind string `json:"roundWind"`;Rev int `json:"rev"`;Opening bool `json:"opening"`;KongChain int `json:"kongChain"`;Window *ClaimWindow `json:"window"`;Result *Result `json:"result"`
}
type HandCommand struct{Type string `json:"type"`;Seat int `json:"seat"`;Rev *int `json:"rev,omitempty"`;Window *int `json:"window,omitempty"`;Choice *int `json:"choice,omitempty"`;ID string `json:"id,omitempty"`;IDs []string `json:"ids,omitempty"`;MeldIndex *int `json:"meldIndex,omitempty"`}
func ptr[T any](v T)*T{return &v}
func handRemaining(s HandState)int{return s.Tail-s.Head}
func sortedIDs(ids []string)[]string{x:=append([]string{},ids...);sort.Strings(x);return x}
func sameFace(ids []string)bool{if len(ids)==0{return false};t,ok:=byID[ids[0]];if !ok||t.Bonus{return false};for _,id:=range ids{if byID[id].Face!=t.Face{return false}};return true}
func chowIDs(ids []string)bool{if len(ids)!=3{return false};a:=[]int{};for _,id:=range ids{t,ok:=byID[id];v,ok2:=faceIndex[t.Face];if !ok||!ok2||v>=27{return false};a=append(a,v)};sort.Ints(a);return a[0]/9==a[2]/9&&a[1]==a[0]+1&&a[2]==a[1]+1}
func handScore(s HandState,seat int,mode,id string,earthly bool)*Score{p:=s.Players[seat];h:=p.Hand;if mode=="discard"||mode=="rob"{h=append(append([]string{},h...),id)};chain:=0;if mode=="self"{chain=s.KongChain};return scoreHand(scoreContext{hand:h,melds:p.Melds,bonuses:p.Bonuses,winningID:id,mode:mode,seatWind:winds[(seat-s.Dealer+4)%4],roundWind:s.RoundWind,opening:s.Opening&&seat==s.Dealer,earthly:earthly,last:mode=="self"&&handRemaining(s)==0,kongChain:chain})}
func choose(kind string,ids ...string)Choice{return Choice{kind,sortedIDs(ids)}}
func claimChoices(s HandState,seat int,w ClaimWindow)[]Choice{
 p:=s.Players[seat];out:=[]Choice{choose("pass")};mode:="discard";if w.Kind=="rob"{mode="rob"}
 if !has(p.Passed,byID[w.ID].Face)&&handScore(s,seat,mode,w.ID,w.Earthly)!=nil{out=append(out,choose("mahjong"))}
 if w.Kind=="rob"||handRemaining(s)==0{return out}
 m:=[]string{};h:=sortedIDs(p.Hand);for _,id:=range h{if byID[id].Face==byID[w.ID].Face{m=append(m,id)}}
 for i:=0;i<len(m);i++{for j:=i+1;j<len(m);j++{out=append(out,choose("pung",m[i],m[j]))}}
 if len(m)==3{out=append(out,choose("exposed-kong",m...))}
 if seat==(w.From+1)%4{for i:=0;i<len(h);i++{for j:=i+1;j<len(h);j++{if chowIDs([]string{h[i],h[j],w.ID}){out=append(out,choose("chow",h[i],h[j]))}}}}
 return out
}
func openWindow(s *HandState,kind string,from int,id string,earthly bool,index *int){w:=ClaimWindow{Kind:kind,From:from,ID:id,Earthly:earthly,MeldIndex:index,Token:s.Rev,Choices:make([][]Choice,4),Responses:make([]*int,4)};for i:=0;i<4;i++{if i!=from{w.Choices[i]=claimChoices(*s,i,w)}};s.Window=&w;s.Phase="claims";if kind=="rob"{s.Phase="rob-claims"}}
func finishHand(s *HandState,seat *int,mode string,id *string,payer *int,sc *Score)error{
 if s.Result!=nil{return errState};d:=[]int{0,0,0,0};if seat!=nil{var e error;d,e=SettleWin(sc,*seat,payer);if e!=nil{return e}}
 for i:=range s.Points{s.Points[i]+=d[i]};s.Result=&Result{mode,seat,payer,id,sc,d};s.Phase="terminal";s.Winner=seat;s.Window=nil;s.LastDraw=nil
 reason:="mahjong";if seat==nil{reason="wall-exhausted"}else if mode=="flowers"{reason="great-flowers"};s.Reason=&reason;return nil
}
func handTake(s *HandState,source string)string{if handRemaining(*s)==0{return ""};if source=="live"{v:=s.Wall[s.Head];s.Head++;return v};s.Tail--;return s.Wall[s.Tail]}
func isCannabisID(id string)bool{t,ok:=byID[id];return ok&&has(cannabis,t.Face)}
func cannabisIDs(p HandPlayer)[]string{out:=[]string{};for _,id:=range p.Bonuses{if isCannabisID(id){out=append(out,id)}};return out}
// CannabisCollection is a derived copy; the bonus zone remains authoritative.
func CannabisCollection(s HandState,seat int)([]string,error){if !validSeat(seat)||ValidateHand(s)!=nil{return nil,errState};return cannabisIDs(s.Players[seat]),nil}
// ValidateCannabisTransition prevents transfers, removal and fabricated acquisition.
func ValidateCannabisTransition(before,after HandState)error{
 if len(before.Players)!=4||len(after.Players)!=4||!reflect.DeepEqual(before.Wall,after.Wall)||after.Head<before.Head||after.Tail>before.Tail{return errState}
 for i,p:=range before.Players{old,next:=cannabisIDs(p),cannabisIDs(after.Players[i]);for _,id:=range old{if !has(next,id){return errState}};for _,id:=range next{if has(old,id){continue};j:=-1;for k,x:=range before.Wall{if x==id{j=k;break}};if j<before.Head||j>=before.Tail||!(j<after.Head||j>=after.Tail){return errState}}};return nil
}
func flowerCount(p HandPlayer)int{n:=0;for _,id:=range p.Bonuses{if traditional[byID[id].Face]{n++}};return n}
func handAcquire(s *HandState,seat int,source string)error{p:=&s.Players[seat];p.Passed=[]string{};for id:=handTake(s,source);id!="";id=handTake(s,source){if !byID[id].Bonus{p.Hand=append(p.Hand,id);s.Phase="discard";s.LastDraw=&Draw{seat,id,source,handRemaining(*s)==0};return nil};p.Bonuses=append(p.Bonuses,id);s.KongChain=0;if flowerCount(*p)==8{return finishHand(s,&seat,"flowers",nil,nil,handScore(*s,seat,"flowers","",false))};source="replacement"};return finishHand(s,nil,"draw",nil,nil,nil)}
func validPoints(p []int)bool{if len(p)!=4{return false};var n int64;for _,x:=range p{if int64(x)>9007199254740991||int64(x) < -9007199254740991{return false};n+=int64(x)};return n==100000}
func startHand(base State,round string,points []int)(HandState,error){
 if Validate(base)!=nil||windIndex(round)<0||!validPoints(points){return HandState{},errState}
 s:=HandState{Ruleset:base.Ruleset,Revision:base.Revision,Wall:append([]string{},base.Wall...),Head:base.Head,Tail:base.Tail,Dealer:base.Dealer,Turn:base.Turn,Phase:base.Phase,Reason:base.Reason,Winner:base.Winner,Players:make([]HandPlayer,4),Discards:[]HandDiscard{},Points:append([]int{},points...),InitialPoints:append([]int{},points...),RoundWind:round,Opening:true}
 for i,p:=range base.Players{s.Players[i]=HandPlayer{append([]string{},p.Hand...),append([]string{},p.Bonuses...),append([]string{},p.Pending...),[]Meld{},[]string{}}}
 if s.Phase=="terminal"{if s.Winner==nil{if e:=finishHand(&s,nil,"draw",nil,nil,nil);e!=nil{return HandState{},e}}else{if e:=finishHand(&s,s.Winner,"flowers",nil,nil,handScore(s,*s.Winner,"flowers","",false));e!=nil{return HandState{},e}}}
 return s,ValidateHand(s)
}
func NewSecureHand(round string,points []int)(HandState,error){s,e:=NewSecureGame();if e!=nil{return HandState{},e};return startHand(s,round,points)}
func NewSeededHand(seed uint32,round string,points []int)(HandState,error){s,e:=NewSeededFixture(seed);if e!=nil{return HandState{},e};return startHand(s,round,points)}
func HandFromFixtureWall(w []string,dealer int,round string,points []int)(HandState,error){s,e:=GameFromFixtureWall(w,dealer);if e!=nil{return HandState{},e};return startHand(s,round,points)}
type ownership struct{zone string;seat int}
func distinctFaces(a []string)bool{seen:=map[string]bool{};for _,x:=range a{if _,ok:=faceIndex[x];!ok||seen[x]{return false};seen[x]=true};return true}
func ValidateHand(s HandState)error{
 if s.Ruleset!=Ruleset||s.Revision!=Revision||windIndex(s.RoundWind)<0||!validSeat(s.Dealer)||!validSeat(s.Turn)||s.Rev<0||int64(s.Rev)>9007199254740991||s.KongChain<0||s.KongChain>4||!permutation(s.Wall)||s.Head<53||s.Head>s.Tail||s.Tail>148||len(s.Players)!=4||s.Discards==nil||!validPoints(s.Points)||!validPoints(s.InitialPoints){return errState}
 switch s.Phase{case "discard","called-discard","draw","claims","rob-claims","terminal":default:return errState}
 owners:=map[string]ownership{};indices:=map[string]int{};for i,id:=range s.Wall{indices[id]=i}
 own:=func(id,zone string,seat int)bool{t,ok:=byID[id];i:=indices[id];if !ok||owners[id].zone!=""||i>=s.Head&&i<s.Tail||zone!="pending"&&t.Bonus!=(zone=="bonus"){return false};owners[id]=ownership{zone,seat};return true}
 for i,p:=range s.Players{
  if p.Hand==nil||p.Bonuses==nil||p.Pending==nil||p.Melds==nil||p.Passed==nil||len(p.Melds)>4||!distinctFaces(p.Passed){return errState}
  for _,id:=range p.Hand{if !own(id,"hand",i){return errState}};for _,id:=range p.Bonuses{if !own(id,"bonus",i){return errState}};for _,id:=range p.Pending{if !own(id,"pending",i){return errState}}
  for _,m:=range p.Melds{switch m.Kind{case "chow":if !chowIDs(m.IDs){return errState};case "pung":if len(m.IDs)!=3||!sameFace(m.IDs){return errState};case "exposed-kong","concealed-kong","added-kong":if len(m.IDs)!=4||!sameFace(m.IDs){return errState};default:return errState};for _,id:=range m.IDs{if !own(id,"meld",i){return errState}}
   if m.Kind=="concealed-kong"{if m.From!=nil||m.DiscardIndex!=nil{return errState}}else{if m.From==nil||m.DiscardIndex==nil||*m.DiscardIndex<0||*m.DiscardIndex>=len(s.Discards){return errState};d:=s.Discards[*m.DiscardIndex];if d.Seat!=*m.From||d.Seat==i||d.ClaimedBy==nil||*d.ClaimedBy!=i||!has(m.IDs,d.ID)||m.Kind=="chow"&&i!=(d.Seat+1)%4{return errState}}}
  if s.Phase!="terminal"{n:=13-3*len(p.Melds);if i==s.Turn&&(s.Phase=="discard"||s.Phase=="called-discard"||s.Phase=="rob-claims"){n++};if len(p.Pending)!=0||flowerCount(p)>=8||len(p.Hand)!=n{return errState}}
 }
 history:=map[string]bool{};for _,d:=range s.Discards{t,ok:=byID[d.ID];if !validSeat(d.Seat)||!ok||t.Bonus||history[d.ID]{return errState};history[d.ID]=true;if d.ClaimedBy==nil{if !own(d.ID,"discard",d.Seat){return errState}}else{o,ok:=owners[d.ID];if !validSeat(*d.ClaimedBy)||*d.ClaimedBy==d.Seat||!ok||o.seat!=*d.ClaimedBy||!(o.zone=="meld"||s.Phase=="terminal"&&s.Result!=nil&&s.Result.WinningID!=nil&&*s.Result.WinningID==d.ID&&o.zone=="hand"){return errState}}}
 if len(owners)!=148-handRemaining(s){return errState}
 claiming:=s.Phase=="claims"||s.Phase=="rob-claims";if claiming!=(s.Window!=nil){return errState}
 if claiming{w:=s.Window;if !validSeat(w.From)||w.From!=s.Turn||w.Token<=0||w.Token>s.Rev||len(w.Choices)!=4||len(w.Responses)!=4||s.Phase=="claims"&&w.Kind!="discard"||s.Phase=="rob-claims"&&w.Kind!="rob"{return errState}
  if w.Kind=="discard"{if len(s.Discards)==0||w.MeldIndex!=nil{return errState};d:=s.Discards[len(s.Discards)-1];if d.ID!=w.ID||d.Seat!=w.From||d.ClaimedBy!=nil{return errState}}else{p:=s.Players[w.From];if w.MeldIndex==nil||*w.MeldIndex<0||*w.MeldIndex>=len(p.Melds)||w.Earthly||!has(p.Hand,w.ID){return errState};m:=p.Melds[*w.MeldIndex];if m.Kind!="pung"||!sameFace(append(append([]string{},m.IDs...),w.ID)){return errState}}
  for i:=0;i<4;i++{if i==w.From{if w.Choices[i]!=nil||w.Responses[i]!=nil{return errState};continue};if !reflect.DeepEqual(w.Choices[i],claimChoices(s,i,*w))||w.Responses[i]!=nil&&(*w.Responses[i]<0||*w.Responses[i]>=len(w.Choices[i])){return errState}}
 }
 if s.Phase=="terminal"{r:=s.Result;if r==nil||s.Reason==nil||!reflect.DeepEqual(r.Winner,s.Winner)||len(r.Deltas)!=4{return errState};for i,d:=range r.Deltas{if s.InitialPoints[i]+d!=s.Points[i]{return errState}}
  if r.Winner==nil{if r.Mode!="draw"||*s.Reason!="wall-exhausted"||handRemaining(s)!=0||r.Score!=nil||r.Payer!=nil||r.WinningID!=nil||!reflect.DeepEqual(r.Deltas,[]int{0,0,0,0}){return errState}}else{if !validSeat(*r.Winner){return errState};d,e:=SettleWin(r.Score,*r.Winner,r.Payer);if e!=nil||!reflect.DeepEqual(r.Deltas,d){return errState};if r.Mode=="flowers"{if *s.Reason!="great-flowers"||flowerCount(s.Players[*r.Winner])!=8||r.Score.Faan!=13||r.Payer!=nil{return errState}}else if *s.Reason!="mahjong"||r.WinningID==nil||!has(s.Players[*r.Winner].Hand,*r.WinningID){return errState}}
 }else if s.Result!=nil||s.Reason!=nil||s.Winner!=nil||!reflect.DeepEqual(s.Points,s.InitialPoints){return errState}
 if s.Phase=="draw"&&handRemaining(s)==0{return errState};if d:=s.LastDraw;d!=nil{if s.Phase!="discard"||d.Seat!=s.Turn||!has(s.Players[d.Seat].Hand,d.ID)||(d.Source!="live"&&d.Source!="replacement")||d.Exhausted!=(handRemaining(s)==0){return errState}}
 return nil
}
func copyHand(s HandState)(HandState,error){b,e:=json.Marshal(s);if e!=nil{return HandState{},e};var n HandState;e=json.Unmarshal(b,&n);return n,e}
func removeHand(p *HandPlayer,ids []string)error{set:=map[string]bool{};for _,id:=range ids{if set[id]||!has(p.Hand,id){return errState};set[id]=true};out:=[]string{};for _,id:=range p.Hand{if !set[id]{out=append(out,id)}};p.Hand=out;return nil}
func kongDraw(s *HandState,seat int)error{s.Turn=seat;s.Opening=false;s.Window=nil;s.LastDraw=nil;s.KongChain++;return handAcquire(s,seat,"replacement")}
func precedence(kind string)int{switch kind{case "mahjong":return 3;case "pung","exposed-kong":return 2;case "chow":return 1};return 0}
func allResponded(w *ClaimWindow)bool{for i,x:=range w.Responses{if i!=w.From&&x==nil{return false}};return true}
func resolveClaims(s *HandState)error{
 w:=s.Window;seat:=-1;best:=Choice{Kind:"pass"};for j:=1;j<4;j++{i:=(w.From+j)%4;o:=w.Choices[i][*w.Responses[i]];if o.Kind!="mahjong"{for _,x:=range w.Choices[i]{if x.Kind=="mahjong"&&!has(s.Players[i].Passed,byID[w.ID].Face){s.Players[i].Passed=append(s.Players[i].Passed,byID[w.ID].Face);break}}};if precedence(o.Kind)>precedence(best.Kind){best=o;seat=i}}
 s.Window=nil;s.LastDraw=nil
 if best.Kind=="mahjong"{mode:="discard";if w.Kind=="rob"{mode="rob"};sc:=handScore(*s,seat,mode,w.ID,w.Earthly);if sc==nil{return errState};if w.Kind=="rob"{if e:=removeHand(&s.Players[w.From],[]string{w.ID});e!=nil{return e}}else{s.Discards[len(s.Discards)-1].ClaimedBy=&seat};s.Players[seat].Hand=append(s.Players[seat].Hand,w.ID);return finishHand(s,&seat,mode,&w.ID,&w.From,sc)}
 if w.Kind=="rob"{p:=&s.Players[w.From];m:=&p.Melds[*w.MeldIndex];if e:=removeHand(p,[]string{w.ID});e!=nil{return e};m.IDs=sortedIDs(append(m.IDs,w.ID));m.Kind="added-kong";return kongDraw(s,w.From)}
 if seat>=0{p:=&s.Players[seat];if e:=removeHand(p,best.IDs);e!=nil{return e};index:=len(s.Discards)-1;s.Discards[index].ClaimedBy=&seat;p.Melds=append(p.Melds,Meld{best.Kind,sortedIDs(append(best.IDs,w.ID)),&w.From,&index});s.Turn=seat;s.KongChain=0;if best.Kind=="exposed-kong"{return kongDraw(s,seat)};s.Phase="called-discard";return nil}
 if handRemaining(*s)==0{return finishHand(s,nil,"draw",nil,nil,nil)};s.Turn=(w.From+1)%4;s.Phase="draw";s.KongChain=0;return nil
}
// ApplyHandCommand is a trusted state transition, not an authenticated service endpoint.
func ApplyHandCommand(state HandState,cmd HandCommand)(HandState,error){
 if ValidateHand(state)!=nil||state.Phase=="terminal"||!validSeat(cmd.Seat)||int64(state.Rev)>=9007199254740991{return HandState{},errState};s,e:=copyHand(state);if e!=nil{return HandState{},e};s.Rev++;seat:=cmd.Seat;p:=&s.Players[seat]
 if s.Phase=="claims"||s.Phase=="rob-claims"{w:=s.Window;if cmd.Type!="claim"||cmd.Window==nil||*cmd.Window!=w.Token||seat==w.From||w.Responses[seat]!=nil||cmd.Choice==nil||*cmd.Choice<0||*cmd.Choice>=len(w.Choices[seat]){return HandState{},errState};w.Responses[seat]=ptr(*cmd.Choice);if allResponded(w){e=resolveClaims(&s)}}else{
  if cmd.Rev==nil||*cmd.Rev!=state.Rev||seat!=s.Turn{return HandState{},errState}
  switch cmd.Type{
  case "draw":if s.Phase!="draw"{return HandState{},errState};s.KongChain=0;e=handAcquire(&s,seat,"live")
  case "discard":if s.Phase!="discard"&&s.Phase!="called-discard"||!has(p.Hand,cmd.ID){return HandState{},errState};earthly:=s.Opening&&seat==s.Dealer&&len(s.Discards)==0;if e=removeHand(p,[]string{cmd.ID});e!=nil{return HandState{},e};s.Opening=false;s.KongChain=0;s.LastDraw=nil;s.Discards=append(s.Discards,HandDiscard{seat,cmd.ID,nil});openWindow(&s,"discard",seat,cmd.ID,earthly,nil)
  case "mahjong":if s.Phase!="discard"{return HandState{},errState};id:="";if s.LastDraw!=nil{id=s.LastDraw.ID}else if s.Opening&&len(p.Hand)>0{id=p.Hand[len(p.Hand)-1]};sc:=handScore(s,seat,"self",id,false);if sc==nil{return HandState{},errState};e=finishHand(&s,&seat,"self",&id,nil,sc)
  case "concealed-kong":if s.Phase!="discard"||handRemaining(s)==0||len(cmd.IDs)!=4||!sameFace(cmd.IDs){return HandState{},errState};if e=removeHand(p,cmd.IDs);e!=nil{return HandState{},e};p.Melds=append(p.Melds,Meld{"concealed-kong",sortedIDs(cmd.IDs),nil,nil});e=kongDraw(&s,seat)
  case "added-kong":if s.Phase!="discard"||handRemaining(s)==0||cmd.MeldIndex==nil||*cmd.MeldIndex<0||*cmd.MeldIndex>=len(p.Melds)||p.Melds[*cmd.MeldIndex].Kind!="pung"||!has(p.Hand,cmd.ID)||!sameFace(append(append([]string{},p.Melds[*cmd.MeldIndex].IDs...),cmd.ID)){return HandState{},errState};s.Opening=false;s.LastDraw=nil;openWindow(&s,"rob",seat,cmd.ID,false,ptr(*cmd.MeldIndex))
  default:return HandState{},errState
  }
 }
 if e!=nil{return HandState{},e};if e=ValidateHand(s);e!=nil{return HandState{},e};if e=ValidateCannabisTransition(state,s);e!=nil{return HandState{},e};return s,nil
}
// ExpireClaimWindow is called only by the trusted scheduler after its deadline.
func ExpireClaimWindow(state HandState,token int)(HandState,error){if ValidateHand(state)!=nil||state.Window==nil||state.Window.Token!=token||int64(state.Rev)>=9007199254740991{return HandState{},errState};s,e:=copyHand(state);if e!=nil{return HandState{},e};s.Rev++;for i:=0;i<4;i++{if i!=s.Window.From&&s.Window.Responses[i]==nil{s.Window.Responses[i]=ptr(0)}};if e=resolveClaims(&s);e!=nil{return HandState{},e};if e=ValidateHand(s);e!=nil{return HandState{},e};if e=ValidateCannabisTransition(state,s);e!=nil{return HandState{},e};return s,nil}
