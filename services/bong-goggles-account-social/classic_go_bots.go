package social

import("encoding/json";"math";"sort";"time";"hash/fnv")

// GO-4 uses only the seat projection and the authoritative legal list.
// Work counts placement evaluations; the wall deadline and the service's
// database lock independently bound execution. No model or remote API.
type goBot struct{level string}
func NewGoBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:goBot{"easy"},Medium:goBot{"medium"},Hard:goBot{"hard"}}}
type goBotConfig struct{beam,reply,depth,work,ladder int;duration time.Duration}
func goBotLevel(level string)(goBotConfig,bool){
 switch level{case "easy":return goBotConfig{0,0,1,361,0,250*time.Millisecond},true;case "medium":return goBotConfig{4,12,2,457,48,600*time.Millisecond},true;case "hard":return goBotConfig{6,16,3,633,128,1200*time.Millisecond},true};return goBotConfig{},false
}
type goBotView struct{Board []int;Turn,Ko,Revision,ConfirmationTurn int;Phase string;Dead,Seki []int;Accepted []bool}
type goBotGroup struct{color int;stones,lib []int}
type goBotInfo struct{ids,owner [361]int;groups []goBotGroup}
type goBotNear struct{p,d int}
var goBotAround=func()[361][]goBotNear{var out [361][]goBotNear;for p:=0;p<361;p++{x,y:=p%19,p/19;for dy:=-4;dy<=4;dy++{for dx:=-4;dx<=4;dx++{d:=goBotAbs(dx)+goBotAbs(dy);if d>0&&d<=4&&x+dx>=0&&x+dx<19&&y+dy>=0&&y+dy<19{out[p]=append(out[p],goBotNear{p+dy*19+dx,d})}}}};return out}()
func goBotAbs(x int)int{if x<0{return -x};return x}
func goBotMin(a,b int)int{if a<b{return a};return b}
func goBotMax(a,b int)int{if a>b{return a};return b}
func goBotMix(seed uint32,p int)uint32{x:=seed^uint32(p+1)*0x9e3779b1;x=(x^(x>>16))*0x85ebca6b;x=(x^(x>>13))*0xc2b2ae35;return x^(x>>16)}
func goBotAnalyze(b []int)goBotInfo{
 var out goBotInfo;for i:=range out.ids{out.ids[i]=-1}
 for p,c:=range b{if c==0||out.ids[p]>=0{continue};s,l:=goGroup(b,p);for _,q:=range s{out.ids[q]=len(out.groups)};out.groups=append(out.groups,goBotGroup{c,s,l})}
 var seen [361]bool;for p,c:=range b{if c!=0||seen[p]{continue};q:=[]int{p};seen[p]=true;mask:=0;for i:=0;i<len(q);i++{for _,n:=range goAdj(q[i]){if b[n]!=0{mask|=1<<b[n]}else if !seen[n]{seen[n]=true;q=append(q,n)}}};if len(q)<=24&&(mask==2||mask==4){owner:=1;if mask==4{owner=2};for _,x:=range q{out.owner[x]=owner}}}
 return out
}
type goBotCandidate struct{p,ko,tactical int;board []int;value float64}
func goBotPosition(b []int,c,p,ko int,info *goBotInfo,level string,revision int,seed uint32,budget *RuleBudget)(*goBotCandidate,error){
 if e:=budget.Charge(1);e!=nil{return nil,e}
 trial:=GoState{Board:b,Turn:c,Ko:ko,Captures:[]int{0,0}};if goPlace(&trial,p)!=nil{return nil,nil}
 removed:=trial.Captures[c-1];stones,libs:=goGroup(trial.Board,p);var visited [361]bool;saved,threat,links,own,enemy,near:=0,0,0,0,0,5;eye:=true
 for _,n:=range goAdj(p){if b[n]!=c{eye=false};id:=info.ids[n];if id<0||visited[id]{continue};visited[id]=true;old:=info.groups[id];if old.color==c{links++;if len(old.lib)==1{saved+=len(old.stones)}}else if trial.Board[n]==3-c{g,l:=goGroup(trial.Board,n);if len(l)==1{threat+=len(g)}}}
 for _,n:=range goBotAround[p]{if b[n.p]==0{continue};near=goBotMin(near,n.d);if b[n.p]==c{own+=5-n.d}else{enemy+=5-n.d}}
 x,y:=p%19,p/19;ex,ey:=goBotMin(x,18-x),goBotMin(y,18-y);edge,edge2:=goBotMin(ex,ey),goBotMax(ex,ey)
 captureWeight,saveWeight,threatWeight,atariWeight:=33,23,8,10;if level=="easy"{captureWeight,saveWeight,threatWeight,atariWeight=17,7,2,4}
 value:=4+float64(goBotMin(len(libs),5))*1.5+float64(removed*captureWeight+saved*saveWeight+threat*threatWeight+goBotMax(0,links-1)*5)
 if len(libs)==1{value-=float64(18+len(stones)*atariWeight)}
 if len(libs)==2&&level!="easy"{value-=2+float64(len(stones))*.7}
 if revision<50{value+=float64(goBotMax(0,10-goBotAbs(edge-3)*3)+goBotMax(0,5-goBotAbs(edge2-3)*2));if near>=3{value+=8}else{value-=float64(2*(3-near))}}else{value+=float64(goBotMin(8,enemy))*.65;if own>enemy+5{value-=math.Min(18,float64(own-enemy)*.9)};if near==5{value+=2}}
 if info.owner[p]==c&&removed==0&&saved==0{value-=40};if eye&&removed==0&&saved==0{value-=60}
 if revision>155&&removed==0&&saved==0&&threat==0{if revision>300{value-=14}else{value-=8};if own>enemy+2{value-=6}}
 if level=="easy"{value+=float64(int(goBotMix(seed,p)%13)-6)}else{value+=float64(goBotMix(seed,p)%1000)/10000}
 return &goBotCandidate{p,trial.Ko,removed+saved+threat,trial.Board,value},nil
}
func goBotSort(a []goBotCandidate){sort.Slice(a,func(i,j int)bool{if a[i].value!=a[j].value{return a[i].value>a[j].value};return a[i].p<a[j].p})}
func goBotReplies(b []int,c,ko,focus,limit,revision int,level string,seed uint32,budget *RuleBudget)([]goBotCandidate,error){
 info:=goBotAnalyze(b);var points,urgent [361]bool;for _,g:=range info.groups{if len(g.lib)==1{points[g.lib[0]]=true;urgent[g.lib[0]]=true}};for _,n:=range goBotAround[focus]{if n.d<=2{points[n.p]=true}}
 order:=[]int{};for p,v:=range points{if v&&b[p]==0&&p!=ko{order=append(order,p)}};sort.Slice(order,func(i,j int)bool{a,b:=order[i],order[j];if urgent[a]!=urgent[b]{return urgent[a]};return a<b});if len(order)>limit{order=order[:limit]}
 out:=[]goBotCandidate{};for _,p:=range order{v,e:=goBotPosition(b,c,p,ko,&info,level,revision,seed,budget);if e!=nil{return nil,e};if v!=nil{out=append(out,*v)}};goBotSort(out);return out,nil
}
// Bounded local forcing ladder, not an Article 7 status proof.
func goBotLadder(b []int,target,color,turn,ko,depth int,used *int,limit int,budget *RuleBudget)(bool,error){
 if b[target]!=color{return true,nil};stones,libs:=goGroup(b,target);if len(libs)>2||depth<=0||*used>=limit{return false,nil}
 var points [361]bool;for _,q:=range libs{points[q]=true};if turn==color{for _,p:=range stones{for _,n:=range goAdj(p){if b[n]==3-color{_,l:=goGroup(b,n);if len(l)==1{points[l[0]]=true}}}}}
 legal:=false;for p,yes:=range points{if !yes{continue};if *used>=limit{return false,nil};*used++;if e:=budget.Charge(1);e!=nil{return false,e}
  trial:=GoState{Board:b,Turn:turn,Ko:ko,Captures:[]int{0,0}};if goPlace(&trial,p)!=nil{continue};legal=true;if trial.Ko>=0{return false,nil}
  capture,e:=goBotLadder(trial.Board,target,color,3-turn,trial.Ko,depth-1,used,limit,budget);if e!=nil{return false,e};if turn!=color&&capture{return true,nil};if turn==color&&!capture{return false,nil}
 }
 if turn!=color{return false,nil};if !legal{return goBotLadder(b,target,color,3-turn,-1,depth-1,used,limit,budget)};return true,nil
}
func goBotLadderValue(x goBotCandidate,c int,level string,used *int,limit int,budget *RuleBudget)(float64,error){
 depth:=6;if level=="hard"{depth=10};value:=0.0;g,l:=goGroup(x.board,x.p);if len(l)<=2{capture,e:=goBotLadder(x.board,x.p,c,3-c,x.ko,depth,used,limit,budget);if e!=nil{return 0,e};if capture{value-=float64(20+len(g)*20)}}
 var seen [361]bool;for _,n:=range goAdj(x.p){if x.board[n]!=3-c||seen[n]{continue};enemy,lib:=goGroup(x.board,n);for _,q:=range enemy{seen[q]=true};if len(lib)==1{capture,e:=goBotLadder(x.board,n,3-c,3-c,x.ko,depth,used,limit,budget);if e!=nil{return 0,e};if capture{value+=float64(10+len(enemy)*15)}}};return value,nil
}
func goBotChoose(v goBotView,level string,seed uint32,budget *RuleBudget)(goSubmitted,error){
 cfg,ok:=goBotLevel(level);if !ok||v.Phase!="active"||len(v.Board)!=361||v.Turn<1||v.Turn>2||v.Ko< -1||v.Ko>=361||v.Revision<0||v.Revision>4096{return goSubmitted{},ErrInvalid};for _,c:=range v.Board{if c<0||c>2{return goSubmitted{},ErrInvalid}}
 start:=budget.spent;b,c,ko,r:=v.Board,v.Turn,v.Ko,v.Revision;seed^=uint32(r)^uint32(c*7919);info:=goBotAnalyze(b);root:=[]goBotCandidate{}
 for p,color:=range b{if color!=0||p==ko{continue};x,e:=goBotPosition(b,c,p,ko,&info,level,r,seed,budget);if e!=nil{return goSubmitted{},e};if x!=nil{root=append(root,*x)}};goBotSort(root)
 if len(root)==0{if budget.spent==start{if e:=budget.Charge(1);e!=nil{return goSubmitted{},e}};return goSubmitted{Type:"pass"},nil}
 best:=root[0];bestValue:=math.Inf(-1);ladderUsed:=0
 for i:=0;i<cfg.beam&&i<len(root);i++{x:=root[i];opp,e:=goBotReplies(x.board,3-c,x.ko,x.p,cfg.reply,r+1,level,seed,budget);if e!=nil{return goSubmitted{},e};ladder,e:=goBotLadderValue(x,c,level,&ladderUsed,cfg.ladder,budget);if e!=nil{return goSubmitted{},e};value:=x.value+ladder;worst:=0.0;count:=1;if cfg.depth==3{count=2}
  for j:=0;j<count&&j<len(opp);j++{y:=opp[j];reply:=math.Max(0,y.value);if cfg.depth==3{counter,e:=goBotReplies(y.board,c,y.ko,y.p,4,r+2,level,seed,budget);if e!=nil{return goSubmitted{},e};if len(counter)>0{reply-=math.Max(0,counter[0].value)*.55}};worst=math.Max(worst,reply)}
  weight:=.55;if level=="hard"{weight=.78};value-=worst*weight;if value>bestValue{best=x;bestValue=value}
 }
 if budget.spent-start>cfg.work{return goSubmitted{},ErrUnavailable}
 threshold:=22.0;if r<70{threshold=-10}else if r<170{threshold=0}else if r<300{threshold=6}else if r<500{threshold=13}
 if best.tactical==0&&(best.value<=threshold||r>=700){return goSubmitted{Type:"pass"},nil};p:=best.p;return goSubmitted{Type:"place",Point:&p},nil
}
func goBotSeats(s GoState)[]int{
 switch s.Phase{case "active":return []int{s.Turn-1};case "confirmation":return []int{s.ConfirmationTurn-1};case "scoring","cycle":out:=[]int{};for _,seat:=range []int{s.Turn-1,2-s.Turn}{if seat>=0&&seat<2&&!s.Accepted[seat]{out=append(out,seat)}};return out};return nil
}
func(p goBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0||len(legal)>730||b==nil{return nil,ErrInvalid};var v goBotView;if json.Unmarshal(raw,&v)!=nil||len(v.Board)!=361{return nil,ErrInvalid}
 actions:=map[string]json.RawMessage{};for _,item:=range legal{var a goSubmitted;if !strictRuleJSON(item,&a){return nil,ErrInvalid};k:=a.Type;if a.Point!=nil{if !goPointValid(*a.Point){return nil,ErrInvalid};k+=":"+string(rune(*a.Point+1))};actions[k]=item}
 lookup:=func(t string,p *int)json.RawMessage{k:=t;if p!=nil{k+=":"+string(rune(*p+1))};return actions[k]}
 if v.Phase=="active"{h:=fnv.New32a();for _,c:=range v.Board{if c<0||c>2{return nil,ErrInvalid};h.Write([]byte{byte(c)})};a,e:=goBotChoose(v,level,h.Sum32(),b);if e!=nil{return nil,e};m:=lookup(a.Type,a.Point);if m==nil{return nil,ErrUnavailable};return m,nil}
 if e:=b.Charge(1);e!=nil{return nil,e};for _,t:=range []string{"accept","noresult","confirm-pass"}{if a:=lookup(t,nil);a!=nil{return a,nil}}
 // Known contradictions are represented by the canonical legal list.
 // Correct only proven deaths or contradictory existing annotations;
 // never mark a group dead on a heuristic alone.
 for q,c:=range v.Board{if c==0{continue};g,_:=goGroup(v.Board,q);if g[0]!=q{continue};dead,seki:=lookup("dead",&q),lookup("seki",&q)
  if dead!=nil&&seki==nil&&!goHas(v.Dead,q){return dead,nil}
  if seki!=nil&&(goHas(v.Seki,q)||dead==nil&&goHas(v.Dead,q)){return seki,nil}
 }
 if a:=lookup("resume",nil);a!=nil{return a,nil};return nil,ErrUnavailable
}
