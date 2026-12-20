package social

import ("sort";"strconv";"strings";mathbits "math/bits")

// Article 7 local proof. Established stones are independently living
// boundaries, never client assertions. Unknown is not a death verdict.
func goArticle7GraphProof(board []int, p int, established []bool) string {
 if !goPointValid(p)||board[p]==0{return "unknown"}
 if established[p]{return "alive"}
 color:=board[p];region:=[]int{p};seen:=map[int]bool{p:true}
 for i:=0;i<len(region);i++{for _,n:=range goAdj(region[i]){if !established[n]&&!seen[n]{seen[n]=true;region=append(region,n);if len(region)>10{return "unknown"}}}}
 for i:=1;i<len(region);i++{for j:=i;j>0&&region[j]<region[j-1];j--{region[j],region[j-1]=region[j-1],region[j]}}
 index:=map[int]int{};for i,x:=range region{index[x]=i}
 type edge struct{to,p int}
 type node struct{b []int;turn int;bans [2]uint16;edges []edge}
 nodes:=[]node{};ids:=map[string]int{};overflow:=false
 add:=func(b []int,turn int,bans [2]uint16)int{
  k:=make([]byte,0,len(region)+5);for _,x:=range region{k=append(k,byte(b[x]))};k=append(k,byte(turn),byte(bans[0]),byte(bans[0]>>8),byte(bans[1]),byte(bans[1]>>8))
  if id,ok:=ids[string(k)];ok{return id};if len(nodes)>=8192{overflow=true;return 0}
  id:=len(nodes);ids[string(k)]=id;nodes=append(nodes,node{b:b,turn:turn,bans:bans});return id
 }
 add(append([]int{},board...),3-color,[2]uint16{})
 for id:=0;id<len(nodes)&&!overflow;id++{
  n:=nodes[id];edges:=[]edge{{add(n.b,3-n.turn,n.bans),-1}}
  for i,p:=range region{
   bit:=uint16(1)<<i
   if n.bans[n.turn-1]&bit!=0{bans:=n.bans;bans[n.turn-1]&=^bit;edges=append(edges,edge{add(n.b,3-n.turn,bans),-1})}
   s:=GoState{Board:n.b,Turn:n.turn,Ko:-1,Captures:[]int{0,0}};if goPlace(&s,p)!=nil||(n.bans[n.turn-1]&bit!=0&&s.Ko>=0){continue}
   valid:=true;for x,fixed:=range established{if fixed&&s.Board[x]!=n.b[x]{valid=false;break}};if !valid{continue}
   bans:=n.bans;bans[n.turn-1]&=^bit;if s.Ko>=0{i,ok:=index[s.Ko];if !ok{continue};bans[2-n.turn]|=uint16(1)<<i}
   edges=append(edges,edge{add(s.Board,3-n.turn,bans),i})
  }
  nodes[id].edges=edges
 }
 if overflow{return "unknown"}
 N,L:=len(nodes),len(region)
 alive:=make([][]bool,L);for i:=range alive{alive[i]=make([]bool,N)}
 incoming:=make([][]int,N);masks:=make([]uint16,N)
 legal:=func(b []int,p int)bool{s:=GoState{Board:b,Turn:color,Ko:-1,Captures:[]int{0,0}};return goPlace(&s,p)==nil}
 for i,n:=range nodes{
  for _,e:=range n.edges{incoming[e.to]=append(incoming[e.to],i)}
  for j,p:=range region{if n.b[p]!=0||!legal(n.b,p){masks[i]|=uint16(1)<<j}}
 }
 work:=0;exhausted:=false
 charge:=func(n int)bool{work+=n;if work>3000000{exhausted=true};return !exhausted}
 replacementWin:=func(mask uint16,prior [][]bool)[]bool{
  win:=make([]bool,N);counts:=make([]int,N);q:=[]int{}
  mark:=func(id int){if !win[id]{win[id]=true;q=append(q,id)}}
  for id,n:=range nodes{
   if !charge(len(n.edges)){return win}
   if n.turn!=color{continue};for _,e:=range n.edges{if e.p>=0&&(mask&(uint16(1)<<e.p))!=0&&prior[e.p][e.to]{mark(id);break}}
  }
  for k:=0;k<len(q);k++{
   if !charge(len(incoming[q[k]])){return win}
   for _,id:=range incoming[q[k]]{n:=nodes[id];if n.turn==color{mark(id)}else{counts[id]++;if counts[id]==len(n.edges){mark(id)}}}
  }
  return win
 }
 attack:=func(i int,prior [][]bool,cache map[uint16][]bool)[]bool{
  p:=region[i];bad:=make([]bool,N);unsafe:=make([]int,N);q:=[]int{}
  check:=func(id int){n:=nodes[id];if !bad[id]&&n.b[p]==color&&((n.turn!=color&&unsafe[id]>0)||(n.turn==color&&unsafe[id]==len(n.edges))){bad[id]=true;q=append(q,id)}}
  for id,n:=range nodes{
   if n.b[p]!=color{continue};if !charge(len(n.edges)){return bad}
   for _,e:=range n.edges{if nodes[e.to].b[p]!=color{
    mask:=masks[id];w,ok:=cache[mask];if !ok{w=replacementWin(mask,prior);cache[mask]=w};if exhausted{return bad};if !w[e.to]{unsafe[id]++}
   }}
   check(id)
  }
  for k:=0;k<len(q);k++{
   if !charge(len(incoming[q[k]])){return bad}
   for _,id:=range incoming[q[k]]{if nodes[id].b[p]==color{unsafe[id]++;check(id)}}
  }
  return bad
 }
 // Constructive least fixed point for life and conservative upper
 // approximation for death. No verdict is emitted on exhausted work.
 for round:=0;round<12;round++{
  next:=make([][]bool,L);changed:=false;cache:=map[uint16][]bool{}
  for i:=0;i<L;i++{
   next[i]=append([]bool{},alive[i]...);bad:=attack(i,alive,cache);if exhausted{return "unknown"}
   for id,n:=range nodes{if n.b[region[i]]==color&&!bad[id]&&!next[i][id]{next[i][id]=true;changed=true}}
  }
  alive=next;if alive[index[p]][0]{return "alive"};if !changed{break}
 }
 upper:=make([][]bool,L);for i,p:=range region{upper[i]=make([]bool,N);for id,n:=range nodes{upper[i][id]=n.b[p]==color}}
 for round:=0;round<12;round++{
  next:=make([][]bool,L);changed:=false;cache:=map[uint16][]bool{}
  for i:=0;i<L;i++{next[i]=append([]bool{},upper[i]...);bad:=attack(i,upper,cache);if exhausted{return "unknown"};for id:=range nodes{if bad[id]&&next[i][id]{next[i][id]=false;changed=true}}}
  upper=next;if !upper[index[p]][0]{return "dead"};if !changed{break}
 }
 return "unknown"
}

func goArticle7Status(board []int,p int)string{return goArticle7Proof(board,p,goUnconditionalAlive(board))}

// Bounded finite tactical proof; all opponent responses are considered.
// Exhaustion and unresolved cycles remain unknown.
func goArticle7Proof(board []int,p int,fixed []bool)string{
 result:=goArticle7GraphProof(board,p,fixed)
 if result!="unknown"{return result}
 result=goArticle7TacticalProof(board,p,fixed)
 if result!="unknown"{return result}
 if goArticle7NoncaptureProof(board,p,fixed){return "alive"}
 result=goArticle7RecursiveLocalProof(board,p,fixed)
 if result!="unknown"{return result};result=goArticle7BestFirstProof(board,p,fixed)
 if result!="unknown"{return result};if goArticle7PermanentOccupationProof(board,p,fixed){return "dead"};if goArticle7SekiCollapseProof(board,p,fixed){return "dead"};return goArticle7BestFirstProofMode(board,p,fixed,true)
}
func goArticle7TacticalProof(board []int,p int,fixed []bool)string{
 if !goPointValid(p)||board[p]==0{return "unknown"}
 color:=board[p];region:=[]int{p};seen:=map[int]bool{p:true}
 for i:=0;i<len(region);i++{for _,n:=range goAdj(region[i]){if !fixed[n]&&!seen[n]{seen[n]=true;region=append(region,n);if len(region)>60{return "unknown"}}}}
 sort.Ints(region)
 stable:=func(b []int,p int)bool{
  if b[p]!=color{return false}
  stones,lib:=goGroup(b,p);set:=map[int]bool{}
  for _,x:=range stones{if fixed[x]{return true};set[x]=true}
  eyes:=0;for _,x:=range lib{all:=true;for _,n:=range goAdj(x){if !set[n]{all=false;break}};if all{eyes++;if eyes>=2{return true}}};return false
 }
 type moveResult struct{board []int;removed []int;ko int}
 tryPlace:=func(b []int,c,p int)*moveResult{
  s:=GoState{Board:b,Turn:c,Ko:-1,Captures:[]int{0,0}}
  if goPlace(&s,p)!=nil{return nil};removed:=[]int{}
  for _,x:=range region{if b[x]==3-c&&s.Board[x]==0{removed=append(removed,x)}}
  // Fixed groups cannot be captured under the closed-region assumptions.
  for x,v:=range fixed{if v&&s.Board[x]!=b[x]{return nil}}
  return &moveResult{s.Board,removed,s.Ko}
 }
 // The unavailable-point mask deliberately tests ordinary physical legality,
 // not the hypothetical ban or the fixed-boundary assumption.
 legal:=func(b []int,c,p int)bool{s:=GoState{Board:b,Turn:c,Ko:-1,Captures:[]int{0,0}};return goPlace(&s,p)==nil}
 type state struct{b []int;turn int;bans [2][]int}
 type move struct{s state;p,priority int}
 copyBans:=func(b [2][]int)[2][]int{return [2][]int{append([]int{},b[0]...),append([]int{},b[1]...)}}
 asList:=func(a []int)string{var b strings.Builder;for i,n:=range a{if i>0{b.WriteByte(',')};b.WriteString(strconv.Itoa(n))};return b.String()}
 stateKey:=func(s state)string{var b strings.Builder;for _,x:=range region{b.WriteByte(byte('0'+s.b[x]))};return b.String()+":"+strconv.Itoa(s.turn)+":"+asList(s.bans[0])+";"+asList(s.bans[1])}
 moves:=func(s state,target int,goal []int)[]move{
  out:=[]move{};lib:=[]int{};if target>=0&&s.b[target]==color{_,lib=goGroup(s.b,target)}
  for _,p:=range region{
   if goHas(s.bans[s.turn-1],p){bans:=copyBans(s.bans);bans[s.turn-1]=[]int{};for _,x:=range s.bans[s.turn-1]{if x!=p{bans[s.turn-1]=append(bans[s.turn-1],x)}};priority:=0;if goHas(lib,p){priority=4};out=append(out,move{state{s.b,3-s.turn,bans},-1,priority})}
   a:=tryPlace(s.b,s.turn,p);if a==nil||(goHas(s.bans[s.turn-1],p)&&a.ko>=0){continue}
   bans:=copyBans(s.bans);bans[s.turn-1]=[]int{};for _,x:=range s.bans[s.turn-1]{if x!=p{bans[s.turn-1]=append(bans[s.turn-1],x)}};if a.ko>=0&&!goHas(bans[2-s.turn],a.ko){bans[2-s.turn]=append(bans[2-s.turn],a.ko);sort.Ints(bans[2-s.turn])}
   priority:=len(a.removed)*10;if goHas(a.removed,target){priority+=100};if goHas(lib,p){priority+=8};if goHas(goal,p){priority+=5};if s.turn==color&&stable(a.board,p){priority+=50}
   out=append(out,move{state{a.board,3-s.turn,bans},p,priority})
  }
  out=append(out,move{state{s.b,3-s.turn,s.bans},-1,-1})
  sort.SliceStable(out,func(i,j int)bool{if out[i].priority!=out[j].priority{return out[i].priority>out[j].priority};return out[i].p<out[j].p})
  return out
 }
 work:=0;const limit=2048;memo:=map[string]int{};stack:=map[string]bool{}
 var read func(state,int,[]int,int)int
 read=func(s state,target int,goal []int,depth int)int{
  work++;if work>limit{return 0}
  if target>=0&&stable(s.b,target){return 1};if depth==0{return 0}
  k:=stateKey(s)+":"+strconv.Itoa(target)+":"+asList(goal);mk:=k+":"+strconv.Itoa(depth)
  if v,ok:=memo[mk];ok{return v};if stack[k]{return 0};stack[k]=true
  defer delete(stack,k)
  defender:=s.turn==color;result:=1;if defender{result=-1}
  next:=moves(s,target,goal)
  if target<0{possible:=false;for _,p:=range region{if tryPlace(s.b,color,p)!=nil{possible=true;break}};if !possible{memo[mk]=-1;return -1}}
  for _,e:=range next{
   v:=0
   if target>=0{
    if e.s.b[target]==color{v=read(e.s,target,nil,depth-1)}else{mask:=[]int{};for _,x:=range region{if s.b[x]!=0||!legal(s.b,color,x){mask=append(mask,x)}};v=read(e.s,-1,mask,depth-1)}
   }else if defender&&e.p>=0&&goHas(goal,e.p){
    if stable(e.s.b,e.p){v=1}else{v=read(e.s,e.p,nil,depth-1)}
    if v!=1{w:=read(e.s,-1,goal,depth-1);if w>v{v=w}}
   }else{v=read(e.s,-1,goal,depth-1)}
   if (defender&&v==1)||(!defender&&v == -1){result=v;break}
   if v==0{result=0};if work>limit{result=0;break}
  }
  memo[mk]=result;return result
 }
 for depth:=1;depth<=8&&work<limit;depth++{v:=read(state{b:board,turn:3-color},p,nil,depth);if v==1{return "alive"};if v == -1{return "dead"}}
 return "unknown"
}

// The compact closed-region proof certifies noncapture only. A cyclic
// safety strategy must discharge every opponent response; capture-only
// loss is not an Article 7 death verdict.
type goLocalPlacement struct{b [2]uint64;removed,ko uint64}
type goLocalModel struct{
 exactBoundary bool
 color int
 reg []int
 bits []uint64
 bound [2]uint64
 start [2]uint64
 target uint64
 spread func(uint64)uint64
 chain func(uint64,uint64)uint64
 move func([2]uint64,int,int)*goLocalPlacement
 stable func([2]uint64,uint64)bool
}
func goArticle7LocalModel(board []int,p int,fixed []bool)*goLocalModel{return goArticle7LocalModelMode(board,p,fixed,false)}
func goArticle7LocalModelMode(board []int,p int,fixed []bool,allowExactBoundary bool)*goLocalModel{return goArticle7LocalModelSupported(board,p,fixed,allowExactBoundary,nil)}
func goArticle7LocalModelSupported(board []int,p int,fixed []bool,allowExactBoundary bool,supported []bool)*goLocalModel{
 if !goPointValid(p)||board[p]==0||fixed[p]{return nil}
 color:=board[p]-1;reg:=[]int{p};seen:=map[int]bool{p:true}
 for i:=0;i<len(reg);i++{for _,y:=range goAdj(reg[i]){if !fixed[y]&&!seen[y]{seen[y]=true;reg=append(reg,y);if len(reg)>60{return nil}}}}
 sort.Ints(reg);checked:=map[int]bool{};exactBoundary:=false
 for _,x:=range reg{for _,q:=range goAdj(x){
  if !fixed[q]||checked[q]{continue};if board[q]==0{return nil}
  stones,lib:=goGroup(board,q)
  for _,n:=range stones{if !fixed[n]{return nil};checked[n]=true}
  outside:=false;for _,n:=range lib{if !seen[n]{outside=true;break}};if !outside&&(supported==nil||!supported[q]){if !allowExactBoundary{return nil};exactBoundary=true}
 }}
 ix:=map[int]int{};bits:=make([]uint64,len(reg));adjm:=make([]uint64,len(reg));bound,start:=[2]uint64{},[2]uint64{}
 for i,p:=range reg{ix[p]=i;bits[i]=uint64(1)<<i}
 for i,p:=range reg{if board[p]!=0{start[board[p]-1]|=bits[i]};for _,q:=range goAdj(p){if j,ok:=ix[q];ok{adjm[i]|=bits[j]}else if fixed[q]{bound[board[q]-1]|=bits[i]}}}
 target:=bits[ix[p]];var base []int;if exactBoundary{base=append([]int{},board...)}
 spread:=func(m uint64)uint64{var n uint64;for m!=0{j:=mathbits.TrailingZeros64(m);n|=adjm[j];m&=m-1};return n}
 chain:=func(s,p uint64)uint64{g:=p;for{n:=g|(spread(g)&s);if n==g{return g};g=n}}
 move:=func(s [2]uint64,t,i int)*goLocalPlacement{
  // Use canonical legality rather than assuming external liberties.
  if exactBoundary{
   b:=append([]int{},base...)
   for j,q:=range reg{b[q]=0;if s[0]&bits[j]!=0{b[q]=1}else if s[1]&bits[j]!=0{b[q]=2}}
   st:=GoState{Board:b,Turn:t+1,Ko:-1,Captures:[]int{0,0}}
   if goPlace(&st,reg[i])!=nil{return nil}
   for q,v:=range b{if _,ok:=ix[q];!ok&&st.Board[q]!=v{return nil}}
   out:=&goLocalPlacement{}
   for j,q:=range reg{v:=st.Board[q];if v!=0{out.b[v-1]|=bits[j]};if b[q]==2-t&&v==0{out.removed|=bits[j]}}
   if st.Ko>=0{j,ok:=ix[st.Ko];if !ok{return nil};out.ko=bits[j]}
   return out
  }
  bit:=bits[i];if (s[0]|s[1])&bit!=0{return nil}
  a,b,removed:=s[t]|bit,s[1-t],uint64(0)
  for m:=adjm[i];m!=0;m&=m-1{j:=mathbits.TrailingZeros64(m);if b&bits[j]==0{continue};g:=chain(b,bits[j]);if g&bound[1-t]==0&&spread(g)&^(a|b)==0{b&=^g;removed|=g}}
  g:=chain(a,bit);lib:=spread(g)&^(a|b)
  if g&bound[t]==0&&lib==0{return nil}
  out:=&goLocalPlacement{removed:removed};out.b[t]=a;out.b[1-t]=b
  if g&bound[t]==0&&mathbits.OnesCount64(removed)==1&&mathbits.OnesCount64(g)==1&&mathbits.OnesCount64(lib)==1{out.ko=removed}
  return out
 }
 stable:=func(b [2]uint64,target uint64)bool{
  if b[color]&target==0{return false}
  g:=chain(b[color],target);if g&bound[color]!=0{return true}
  eyes:=0;for i,bit:=range bits{if (b[0]|b[1])&bit==0&&adjm[i]&^g==0&&bit&bound[1-color]==0&&adjm[i]&g!=0{eyes++;if eyes>=2{return true}}};return false
 }
 return &goLocalModel{exactBoundary:exactBoundary,color:color,reg:reg,bits:bits,bound:bound,start:start,target:target,spread:spread,chain:chain,move:move,stable:stable}
}
func goArticle7NoncaptureProof(board []int,p int,fixed []bool)bool{
 m:=goArticle7LocalModel(board,p,fixed);if m==nil{return false}
 color,bits,start,target,spread,chain,move,stable,bound:=m.color,m.bits,m.start,m.target,m.spread,m.chain,m.move,m.stable,m.bound
 all:=(uint64(1)<<len(bits))-1
 type state struct{b,wall,k [2]uint64;t int}
 type depthKey struct{s state;depth int}
 type edge struct{b,k [2]uint64;rank int}
 type certificate struct{deps map[state]bool}
 stack,memo,failed:=map[state]bool{},map[state]bool{},map[depthKey]bool{}
 work:=0;budget,maxDepth:=25000,36;if len(bits)<=30{budget,maxDepth=60000,52}
 var read func([2]uint64,int,[2]uint64,int)*certificate
 read=func(b [2]uint64,t int,k [2]uint64,depth int)*certificate{
  work++;if work>budget||b[color]&target==0{return nil}
  if stable(b,target){return &certificate{map[state]bool{}}};if depth==0{return nil}
  // Exclude only components behind permanently boundary-connected
  // strings, never strings which might voluntarily fill their eyes.
  solid:=chain(b[0],b[0]&bound[0])|chain(b[1],b[1]&bound[1])
  area:=chain(all&^solid,target)
  key:=state{[2]uint64{b[0]&area,b[1]&area},[2]uint64{solid&b[0],solid&b[1]},[2]uint64{k[0]&area,k[1]&area},t};mk:=depthKey{key,depth}
  if memo[key]{return &certificate{map[state]bool{}}};if stack[key]{return &certificate{map[state]bool{key:true}}};if failed[mk]{return nil}
  stack[key]=true;defender:=t==color;lib:=spread(chain(b[color],target))&^(b[0]|b[1]);out:=[]edge{}
  for i,bit:=range bits{
   if area&bit==0{continue}
   if k[t]&bit!=0{bans:=k;bans[t]&=^bit;out=append(out,edge{b,bans,0});}
   a:=move(b,t,i);if a==nil||(k[t]&bit!=0&&a.ko!=0){continue};bans:=k;bans[t]&=^bit;bans[1-t]|=a.ko
   rank:=mathbits.OnesCount64(a.removed)*10;if a.removed&target!=0{rank+=1000};if lib&bit!=0{rank+=5};if defender&&stable(a.b,target){rank+=200};out=append(out,edge{a.b,bans,rank})
  }
  rank:=-1;if defender{rank=1};out=append(out,edge{b,k,rank});sort.SliceStable(out,func(i,j int)bool{return out[i].rank>out[j].rank})
  ok:=!defender;deps:=map[state]bool{}
  for _,e:=range out{
   res:=read(e.b,1-t,e.k,depth-1)
   if defender&&res!=nil{ok=true;deps=map[state]bool{};for d:=range res.deps{deps[d]=true};break}
   if !defender&&res==nil{ok=false;break}
   if res!=nil{for d:=range res.deps{deps[d]=true}};if work>budget{ok=false;break}
  }
  delete(stack,key);if !ok{failed[mk]=true;return nil};delete(deps,key);if len(deps)==0{memo[key]=true};return &certificate{deps}
 }
 for d:=4;d<=maxDepth&&work<budget;d+=4{res:=read(start,1-color,[2]uint64{},d);if res!=nil&&len(res.deps)==0{return true}}
 return false
}

func goArticle7RecursiveLocalProof(board []int,p int,fixed []bool)string{
 m:=goArticle7LocalModelMode(board,p,fixed,true);if m==nil{return "unknown"}
 color,bits,start,root,spread,chain,move,stable:=m.color,m.bits,m.start,m.target,m.spread,m.chain,m.move,m.stable
 type position struct{b,k [2]uint64;t int}
 type obligation struct{pos position;target,goal uint64}
 type depthKey struct{o obligation;depth int}
 type edge struct{b,k [2]uint64;bit,removed uint64}
 type ranked struct{edge;rank int}
 cache:=map[position][]edge{}
 moves:=func(b [2]uint64,t int,k [2]uint64)[]edge{
  key:=position{b,k,t};if x,ok:=cache[key];ok{return x}
  out:=[]edge{}
  for i,bit:=range bits{
   if k[t]&bit!=0{bans:=k;bans[t]&=^bit;out=append(out,edge{b,bans,0,0});}
   a:=move(b,t,i);if a==nil||(k[t]&bit!=0&&a.ko!=0){continue};bans:=k;bans[t]&=^bit;bans[1-t]|=a.ko;out=append(out,edge{a.b,bans,bit,a.removed})
  }
  out=append(out,edge{b,k,0,0});if len(cache)<5000{cache[key]=out};return out
 }
 type certificate struct{deps map[obligation]bool}
 empty:=func()*certificate{return &certificate{map[obligation]bool{}}}
 prove:=func(want int)bool{
  stack:=map[obligation]int{};phases:=[]bool{};memo:=map[obligation]bool{};failed:=map[depthKey]bool{}
  work:=0;budget,maxDepth:=15000,42;if len(bits)<=30{budget,maxDepth=40000,60}
  var read func([2]uint64,int,[2]uint64,uint64,uint64,int)*certificate
  read=func(b [2]uint64,t int,k [2]uint64,target,goal uint64,depth int)*certificate{
   work++;if work>budget{return nil};survival:=target!=0
   if survival&&stable(b,target){if want==1{return empty()};return nil}
   if !survival{possible:=false;if goal!=0{for i,bit:=range bits{if (b[0]|b[1])&bit==0&&move(b,color,i)!=nil{possible=true;break}}};if !possible{if want == -1{return empty()};return nil}}
   if depth==0{return nil}
   key:=obligation{position{b,k,t},target,goal};mk:=depthKey{key,depth};if memo[key]{return empty()}
   if j,ok:=stack[key];ok{
    same:=true;for _,phase:=range phases[j:]{if phase!=survival{same=false;break}}
    if same&&((survival&&want==1)||(!survival&&want == -1)){return &certificate{map[obligation]bool{key:true}}};return nil
   }
   if failed[mk]{return nil};stack[key]=len(phases);phases=append(phases,survival)
   defender:=t==color;existential:=(defender&&want==1)||(!defender&&want == -1);lib:=uint64(0);if survival{lib=spread(chain(b[color],target))&^(b[0]|b[1])}
   out:=[]ranked{}
   for _,e:=range moves(b,t,k){rank:=mathbits.OnesCount64(e.removed)*10;if e.removed&target!=0{rank+=1000};if lib&e.bit!=0{rank+=5};if defender&&survival&&stable(e.b,target){rank+=200};if !survival&&defender&&goal&e.bit!=0{rank+=200};if e.bit==0{if defender{rank++}else{rank--}};out=append(out,ranked{e,rank})}
   sort.SliceStable(out,func(i,j int)bool{return out[i].rank>out[j].rank})
   success:=!existential;deps:=map[obligation]bool{}
   for _,e:=range out{
    var res *certificate
    if survival{
     if e.b[color]&target!=0{res=read(e.b,1-t,e.k,target,0,depth-1)}else{
      mask:=b[0]|b[1];for i,bit:=range bits{if mask&bit==0&&move(b,color,i)==nil{mask|=bit}}
      res=read(e.b,1-t,e.k,0,mask,depth-1)
     }
    }else if defender&&e.bit!=0&&e.bit&goal!=0{
     a:=read(e.b,1-t,e.k,e.bit,0,depth-1)
     if want==1{res=a;if res==nil{res=read(e.b,1-t,e.k,0,goal,depth-1)}}else if a!=nil{
      z:=read(e.b,1-t,e.k,0,goal,depth-1);if z!=nil{res=empty();for d:=range a.deps{res.deps[d]=true};for d:=range z.deps{res.deps[d]=true}}
     }
    }else{res=read(e.b,1-t,e.k,0,goal,depth-1)}
    if existential&&res!=nil{success=true;deps=map[obligation]bool{};for d:=range res.deps{deps[d]=true};break}
    if !existential&&res==nil{success=false;break}
    if res!=nil{for d:=range res.deps{deps[d]=true}}
    if work>budget{success=false;break}
   }
   phases=phases[:len(phases)-1];delete(stack,key)
   if !success{failed[mk]=true;return nil};delete(deps,key);if len(deps)==0{memo[key]=true};return &certificate{deps}
  }
  for depth:=6;depth<=maxDepth&&work<budget;depth+=6{result:=read(start,1-color,[2]uint64{},root,0,depth);if result!=nil&&len(result.deps)==0{return true}}
  return false
 }
 if prove(1){return "alive"};if prove(-1){return "dead"};return "unknown"
}

// Best-first proof tree. Positive estimates only prioritize expansion.
// A verdict requires proof/disproof number zero, including the exact
// ancestor obligations of any homogeneous cycle.
func goArticle7BestFirstProof(board []int,p int,fixed []bool)string{return goArticle7BestFirstProofMode(board,p,fixed,false)}
func goArticle7BestFirstProofMode(board []int,p int,fixed []bool,strictReplacement bool)string{return goArticle7BestFirstProofWithLimit(board,p,fixed,strictReplacement,1024)}
type goArticle7ProofStats struct{Nodes,Expanded,Reused,ClosedCycles,Deferred int}
func goArticle7BestFirstProofWithLimit(board []int,p int,fixed []bool,strictReplacement bool,obligationLimit int)string{return goArticle7BestFirstProofGraph(board,p,fixed,strictReplacement,obligationLimit,nil)}
func goArticle7BestFirstProofGraph(board []int,p int,fixed []bool,strictReplacement bool,obligationLimit int,stats *goArticle7ProofStats)string{
 m:=goArticle7LocalModelMode(board,p,fixed,true);if m==nil||(strictReplacement&&len(m.bits)>30){return "unknown"}
 color,bits,start,root,spread,chain,move,stable,bound:=m.color,m.bits,m.start,m.target,m.spread,m.chain,m.move,m.stable,m.bound
 // A committed replacement capture introduces a recursive continuation.
 // The outer solver must close all such obligations before proving death.
 const committedReplacement=^uint64(0)
 const inf=1000000000;maxNodes,maxDepth,maxExpanded:=50000,100,10000;if len(bits)<=30{maxNodes,maxDepth,maxExpanded=100000,120,20000};if strictReplacement{maxNodes,maxExpanded=140000,28000}
 type position struct{b,k [2]uint64;t int}
 type obligation struct{pos position;target,goal uint64}
 type continuation struct{pos position;goal uint64}
 type proofKey struct{o obligation;choice bool}
 type certificate struct{cycles map[proofKey]bool;external bool}
 certified:=map[proofKey]int{}
 type proofResult struct{status string;deps []continuation;nodes int}
 type edge struct{b,k [2]uint64;bit,removed uint64}
 type ranked struct{edge;rank int}
 type node struct{
  b,k [2]uint64;t int;target,goal uint64
  parent *node;choice,or,terminal bool;pn,dn,depth int;key obligation;proof proofKey;cert certificate;children []*node;dep *continuation
 }
 solve:=func(initial *continuation)proofResult{
 nodes,expanded:=0,0;cache:=map[position][]edge{}
 min:=func(a,b int)int{if a<b{return a};return b};max:=func(a,b int)int{if a>b{return a};return b}
 newNode:=func(b [2]uint64,t int,k [2]uint64,target,goal uint64,parent *node,choice bool)*node{
  nodes++;if stats!=nil{stats.Nodes++};if target!=0&&!choice{g:=chain(b[color],target);if g!=0{target=g&-g}};if strictReplacement&&!choice&&target==0{goal&=^(chain(b[0],b[0]&bound[0])|chain(b[1],b[1]&bound[1]))};n:=&node{b:b,k:k,t:t,target:target,goal:goal,parent:parent,choice:choice,pn:1,dn:1,or:choice||t==color}
  if parent!=nil{n.depth=parent.depth+1}
  n.key=obligation{position{b,k,t},target,goal};n.proof=proofKey{n.key,choice};survival:=target!=0
  finish:=func(v int)*node{n.pn=inf;n.dn=inf;if v==1{n.pn=0}else if v == -1{n.dn=0};n.terminal=true;return n}
  if v,ok:=certified[n.proof];ok{if stats!=nil{stats.Reused++};return finish(v)};if n.depth>=maxDepth{return finish(0)};if choice{return n}
  if survival&&stable(b,target){certified[n.proof]=1;return finish(1)}
  if !survival{
   possible:=false;if goal!=0{for i,bit:=range bits{if (b[0]|b[1])&bit==0&&move(b,color,i)!=nil{possible=true;break}}};if !possible{if !strictReplacement||goal!=0{certified[n.proof]=-1};return finish(-1)}
  }
  same:=true
  for a:=parent;a!=nil;a=a.parent{if a.choice{continue};if (a.target!=0)!=survival{same=false};if a.key==n.key{v:=0;if same{v=-1;if survival{v=1};n.cert.cycles=map[proofKey]bool{a.proof:true}};return finish(v)}}
  if survival{libs:=mathbits.OnesCount64(spread(chain(b[color],target))&^(b[0]|b[1]));n.pn=max(1,4-libs);n.dn=max(1,libs)}else{n.pn=2;n.dn=1}
  return n
 }
 var rootNode *node;if initial==nil{rootNode=newNode(start,1-color,[2]uint64{},root,0,nil,false)}else{rootNode=newNode(initial.pos.b,initial.pos.t,initial.pos.k,0,initial.goal,nil,false)}
 update:=func(n *node){
  if n.children==nil{return};pn,dn:=0,inf;if n.or{pn,dn=inf,0}
  for _,c:=range n.children{if n.or{pn=min(pn,c.pn);dn=min(inf,dn+c.dn)}else{pn=min(inf,pn+c.pn);dn=min(dn,c.dn)}}
  n.pn,n.dn=pn,dn
  if pn!=0&&dn!=0{return}
  // A solved tree node is a reusable graph certificate only after all
  // ancestor-cycle dependencies in its winning strategy close. Strict
  // replacement continuations remain external proof obligations.
  want:=1;if dn==0{want=-1};cert:=certificate{cycles:map[proofKey]bool{}};existential:=n.or==(want==1)
  for _,c:=range n.children{if (want==1&&c.pn!=0)||(want == -1&&c.dn!=0){continue};for d:=range c.cert.cycles{cert.cycles[d]=true};if c.cert.external||c.dep!=nil&&c.dep.goal!=0{cert.external=true};if existential{break}}
  if cert.cycles[n.proof]&&stats!=nil{stats.ClosedCycles++};delete(cert.cycles,n.proof);n.cert=cert;if !cert.external&&len(cert.cycles)==0{certified[n.proof]=want}
 }
 moves:=func(b [2]uint64,t int,k [2]uint64)[]edge{
  s:=position{b,k,t};if x,ok:=cache[s];ok{return x};out:=[]edge{}
  for i,bit:=range bits{if k[t]&bit!=0{bans:=k;bans[t]&=^bit;out=append(out,edge{b,bans,0,0});};a:=move(b,t,i);if a==nil||(k[t]&bit!=0&&a.ko!=0){continue};bans:=k;bans[t]&=^bit;bans[1-t]|=a.ko;out=append(out,edge{a.b,bans,bit,a.removed})}
  out=append(out,edge{b,k,0,0});if len(cache)<5000{cache[s]=out};return out
 }
 expand:=func(n *node){
  expanded++;if stats!=nil{stats.Expanded++};b,t,k,target,goal:=n.b,n.t,n.k,n.target,n.goal;survival:=target!=0;defender:=t==color
  if n.choice{nextGoal:=uint64(0);if strictReplacement{nextGoal=committedReplacement};n.children=[]*node{newNode(b,t,k,target,nextGoal,n,false),newNode(b,t,k,0,goal,n,false)};update(n);return}
  lib:=uint64(0);if survival{lib=spread(chain(b[color],target))&^(b[0]|b[1])};out:=[]ranked{}
  for _,e:=range moves(b,t,k){rank:=mathbits.OnesCount64(e.removed)*10;if e.removed&target!=0{rank+=1000};if lib&e.bit!=0{rank+=5};if defender&&survival&&stable(e.b,target){rank+=200};if !survival&&defender&&goal&e.bit!=0{rank+=200};if e.bit==0{if defender{rank++}else{rank--}};out=append(out,ranked{e,rank})}
  sort.SliceStable(out,func(i,j int)bool{return out[i].rank>out[j].rank})
  mask:=uint64(0);maskReady:=false;n.children=[]*node{}
  for _,e:=range out{
   var child *node
   if survival{if e.b[color]&target!=0{child=newNode(e.b,1-t,e.k,target,goal,n,false)}else if strictReplacement&&goal==committedReplacement{
    child=newNode(e.b,1-t,e.k,0,0,n,false)
    next:=b[0]|b[1];for i,bit:=range bits{if next&bit==0&&move(b,color,i)==nil{next|=bit}}
    next&=^(chain(e.b[0],e.b[0]&bound[0])|chain(e.b[1],e.b[1]&bound[1]))
    child.dep=&continuation{position{e.b,e.k,1-t},next};child.cert.external=next!=0;if child.cert.external&&stats!=nil{stats.Deferred++}
   }else{
    if !maskReady{mask=b[0]|b[1];for i,bit:=range bits{if mask&bit==0&&move(b,color,i)==nil{mask|=bit}};maskReady=true};child=newNode(e.b,1-t,e.k,0,mask,n,false)
   }}else if defender&&e.bit!=0&&goal&e.bit!=0{child=newNode(e.b,1-t,e.k,e.bit,goal,n,true)}else{child=newNode(e.b,1-t,e.k,0,goal,n,false)}
   n.children=append(n.children,child);if (n.or&&child.pn==0)||(!n.or&&child.dn==0){break}
  }
  update(n)
 }
 for rootNode.pn!=0&&rootNode.dn!=0&&nodes<maxNodes&&expanded<maxExpanded{
  n:=rootNode;refreshed:=false
  for n.children!=nil{
   // Refresh exact transpositions that were independently discharged
   // after this tree edge was originally expanded.
   for _,c:=range n.children{if c.terminal||c.pn==0||c.dn==0{continue};if v,ok:=certified[c.proof];ok{if stats!=nil{stats.Reused++};c.pn,c.dn=inf,inf;if v==1{c.pn=0}else{c.dn=0};c.terminal=true;c.children=nil;c.cert=certificate{}}};update(n);if n.pn==0||n.dn==0{for a:=n.parent;a!=nil;a=a.parent{update(a)};refreshed=true;break}
   var best *node;for _,c:=range n.children{if c.pn==inf&&c.dn==inf{continue};if best==nil||(n.or&&c.pn<best.pn)||(!n.or&&c.dn<best.dn){best=c}};if best==nil{break};n=best
  }
  if refreshed{continue};if n.children!=nil||n.terminal{break};expand(n);for a:=n.parent;a!=nil;a=a.parent{update(a)}
 }
 status:="unknown";if rootNode.pn==0{status="alive"}else if rootNode.dn==0{status="dead"}
 if !strictReplacement||status!="dead"{return proofResult{status,nil,nodes}}
 deps:=[]continuation{};walk:=[]*node{rootNode}
 for i:=0;i<len(walk);i++{n:=walk[i];if n.dep!=nil{if n.dep.goal!=0{deps=append(deps,*n.dep)};continue};if n.children==nil{continue}
  if n.or{walk=append(walk,n.children...)}else{for _,c:=range n.children{if c.dn==0{walk=append(walk,c);break}}}
 }
 return proofResult{status,deps,nodes}
 }
 first:=solve(nil);if !strictReplacement||first.status!="dead"{return first.status}
 // Every continuation edge represents an actual replacement capture.
 // Goal subsumption is valid only at an identical board, turn and ko
 // state. Exhaustion or an open dependency fails closed as unknown.
 pending:=append([]continuation{},first.deps...);seen:=map[position][]uint64{};work,checked:=first.nodes,0
 occupation:=&goOccupationBudget{limit:300000,good:map[goOccupationState]bool{}}
 for i:=0;i<len(pending);i++{a:=pending[i];old:=seen[a.pos];covered:=false
  for _,g:=range old{if g&a.goal==a.goal{covered=true;break}};if covered{continue}
  checked++;if checked>obligationLimit||work>600000{return "unknown"}
  next:=[]uint64{};for _,g:=range old{if g&a.goal!=g{next=append(next,g)}};seen[a.pos]=append(next,a.goal)
  result:=solve(&a);work+=result.nodes;if work>600000{return "unknown"}
  if result.status!="dead"{if a.pos.b[color]==0&&result.status=="unknown"&&goArticle7OccupationFrom(m,a.pos.b,a.pos.t,a.pos.k,occupation){continue};return "unknown"}
  pending=append(pending,result.deps...)
 }
 return "dead"
}

// Certify independent exterior support before applying the official
// seki-collapse dependency rule. Only a region enclosed by this exact
// established string is admissible: another boundary could introduce a
// circular liberty dependency. The attacker must force two distinct
// true eyes on that boundary, considering every local defender reply.
func goArticle7ExteriorSupport(m *goLocalModel, board []int,boundary []int)bool{
 if m==nil||m.exactBoundary||len(m.reg)>18{return false}
 attacker:=1-m.color;walls:=make([]bool,361);for _,p:=range boundary{walls[p]=true}
 ix:=map[int]int{};for i,p:=range m.reg{ix[p]=i};var touch uint64;adjm:=make([]uint64,len(m.bits))
 for i,p:=range m.reg{for _,q:=range goAdj(p){if walls[q]{touch|=m.bits[i]}else if j,ok:=ix[q];ok{adjm[i]|=m.bits[j]}else{return false}}};if touch==0{return false}
 type state struct{b,k [2]uint64;t int};type edge struct{s state;rank int};type depthKey struct{s state;d int}
 good,stack:=map[state]bool{},map[state]bool{};bad:=map[depthKey]bool{};work:=0;const limit=800000
 secure:=func(b [2]uint64)(int,uint64){solid:=m.chain(b[attacker],b[attacker]&touch);eyes:=0;for i,bit:=range m.bits{if (b[0]|b[1])&bit==0&&adjm[i]&^solid==0&&(adjm[i]&solid!=0||touch&bit!=0){eyes++}};return eyes,solid}
 var read func(state,int)bool
 read=func(s state,d int)bool{
  work++;if work>limit{return false};eyes,solid:=secure(s.b);if eyes>=2{return true};if d==0||stack[s]||bad[depthKey{s,d}]{return false};if good[s]{return true};stack[s]=true;attack:=s.t==attacker;out:=[]edge{}
  for i,bit:=range m.bits{
   if s.k[s.t]&bit!=0{k:=s.k;k[s.t]&=^bit;out=append(out,edge{state{s.b,k,1-s.t},0})};a:=m.move(s.b,s.t,i);if a==nil||(s.k[s.t]&bit!=0&&a.ko!=0){continue};e,n:=secure(a.b)
   // Once an internal liberty exists, do not rely on the disputed
   // exterior component to legalize filling the last internal liberty.
   if attack{before:=(m.spread(solid)|touch)&^(s.b[0]|s.b[1]);after:=(m.spread(n)|touch)&^(a.b[0]|a.b[1]);if before!=0&&after==0{continue}}
   k:=s.k;k[s.t]&=^bit;k[1-s.t]|=a.ko;r:=e*500+mathbits.OnesCount64(a.removed)*50+mathbits.OnesCount64(n)*10-mathbits.OnesCount64(a.b[m.color]);if !attack{r=-r};out=append(out,edge{state{a.b,k,1-s.t},r})
  }
  out=append(out,edge{state{s.b,s.k,1-s.t},-1});sort.SliceStable(out,func(i,j int)bool{return out[i].rank>out[j].rank});ok:=!attack
  for _,e:=range out{v:=read(e.s,d-1);if attack&&v{ok=true;break};if !attack&&!v{ok=false;break};if work>limit{ok=false;break}}
  delete(stack,s);if ok{good[s]=true}else{bad[depthKey{s,d}]=true};return ok
 }
 for d:=4;d<=80&&work<limit;d+=4{if read(state{m.start,[2]uint64{},attacker},d){return true}};return false
}

// Adjudicate a dependent seki component only after an independent finite
// death certificate AND an exterior two-eye support certificate. Apply the
// collapse rule as a dependency between separate Article 7 confirmations,
// not as a move or removal on the real board. No unknown group is promoted
// to an established boundary, and no cyclic support assumption is allowed.
func goArticle7SekiCollapseProof(board []int,p int,fixed []bool)bool{
 m:=goArticle7LocalModelMode(board,p,fixed,true);if m==nil||!m.exactBoundary||len(m.reg)>30{return false}
 inside:=make([]bool,361);for _,q:=range m.reg{inside[q]=true};checked:=make([]bool,361);supported:=make([]bool,361);attempts,blocked:=0,0
 for _,x:=range m.reg{for _,q:=range goAdj(x){if !fixed[q]||checked[q]{continue};g,l:=goGroup(board,q);for _,n:=range g{checked[n]=true};outside:=false;for _,n:=range l{if !inside[n]{outside=true;break}};if outside{continue};if board[q]!=3-board[p]{return false};blocked++
  candidates:=make([]bool,361);for _,n:=range g{for _,y:=range goAdj(n){if !inside[y]&&!fixed[y]&&board[y]==board[p]{candidates[y]=true}}};seen:=make([]bool,361);proved:=false
  for y,v:=range candidates{if !v||seen[y]{continue};other:=goArticle7LocalModel(board,y,fixed);if other==nil{continue};for _,n:=range other.reg{seen[n]=true;if inside[n]{return false}};attempts++;if attempts>8{return false}
   // Supporting death must be independently proved on the original
   // board. A local two-eye strategy also rules out phantom liberties.
   if !goArticle7OccupationFrom(other,other.start,1-other.color,[2]uint64{},nil){continue};if !goArticle7ExteriorSupport(other,board,g){continue};proved=true;break
  };if !proved{return false};for _,n:=range g{supported[n]=true}
 }}
 if blocked==0{return false};dependent:=goArticle7LocalModelSupported(board,p,fixed,false,supported);if dependent==nil||len(dependent.reg)!=len(m.reg){return false};for i,q:=range m.reg{if dependent.reg[i]!=q{return false}}
 return goArticle7OccupationFrom(dependent,dependent.start,1-dependent.color,[2]uint64{},nil)
}

// Forced permanent occupation is a sufficient death certificate. Every
// opponent response must admit finite progress; exhaustion proves nothing.
type goOccupationState struct{b,k [2]uint64;t int}
type goOccupationBudget struct{work,limit int;good map[goOccupationState]bool}
func goArticle7PermanentOccupationProof(board []int,p int,fixed []bool)bool{
 m:=goArticle7LocalModel(board,p,fixed);if m==nil{return false}
 return goArticle7OccupationFrom(m,m.start,1-m.color,[2]uint64{},nil)
}
// Discharge a continuation using the actual board, actor and ko state.
// Only a finite permanent-occupation proof establishes death.
func goArticle7OccupationFrom(m *goLocalModel,initial [2]uint64,actor int,bans [2]uint64,shared *goOccupationBudget)bool{
 if m==nil||m.exactBoundary||len(m.bits)>30{return false}
 color,bits,start,spread,chain,move,bound:=m.color,m.bits,m.start,m.spread,m.chain,m.move,m.bound
 attacker:=1-color;all:=(uint64(1)<<len(bits))-1
 if bound[attacker]==0{return false};target:=start[color]&-start[color]
 type state=goOccupationState
 type depthKey struct{s state;depth int}
 type edge struct{b,k [2]uint64;rank int}
 // Permanently separated components with monotone completion need no
 // tactical reading. All remaining states still use full-board keys.
 activeArea:=func(b [2]uint64)uint64{
  solid:=chain(b[attacker],b[attacker]&bound[attacker]);remaining,active:=all&^solid,uint64(0);adjacent:=spread(solid)|bound[attacker]
  for remaining!=0{component:=chain(remaining,remaining&-remaining);remaining&=^component;if component&^adjacent!=0||component&bound[color]!=0{active|=component}}
  return active
 }
 prove:=func(style,limit int)bool{
  work:=0;good,stack:=map[state]bool{},map[state]bool{};if shared!=nil{good=shared.good};bad:=map[depthKey]bool{};cache:=map[state][]edge{}
  var read func([2]uint64,int,[2]uint64,int)bool
  read=func(b [2]uint64,t int,k [2]uint64,depth int)bool{
   work++;if work>limit{return false};if shared!=nil{shared.work++;if shared.work>shared.limit{return false}}
   solid:=chain(b[attacker],b[attacker]&bound[attacker])
   if solid==all{return true};if b[color]&bound[color]!=0{return false}
   remaining:=all&^solid
   // Monotone fill: each remaining point touches the fixed attacker
   // network and no remaining point touches a fixed defender string.
   if remaining&^(spread(solid)|bound[attacker])==0&&remaining&bound[color]==0{return true}
   active:=all;if style==2{active=activeArea(b)};if active==0{return true}
   if depth==0{return false}
   key:=state{b,k,t};dk:=depthKey{key,depth}
   if good[key]{return true};if bad[dk]||stack[key]{return false};stack[key]=true
   attack:=t==attacker;out,ok:=cache[key]
   if !ok{
    out=[]edge{}
    for i,bit:=range bits{
     if active&bit==0{continue}
     if k[t]&bit!=0{bans:=k;bans[t]&=^bit;out=append(out,edge{b,bans,0})}
     a:=move(b,t,i);if a==nil||(k[t]&bit!=0&&a.ko!=0){continue}
     bans:=k;bans[t]&=^bit;bans[1-t]|=a.ko
     nextSolid:=chain(a.b[attacker],a.b[attacker]&bound[attacker])
     rank:=0
     if attack{rank=mathbits.OnesCount64(nextSolid)*100+mathbits.OnesCount64(a.removed)*15-mathbits.OnesCount64(a.b[color])*2}else{
      rank=mathbits.OnesCount64(a.removed)*100+mathbits.OnesCount64(a.b[color])*2;if a.b[color]&bound[color]!=0{rank+=10000}
     }
     if style==2{
      next:=activeArea(a.b)
      if attack{rank=mathbits.OnesCount64(active&^next)*100+mathbits.OnesCount64(a.removed)*15-mathbits.OnesCount64(a.b[color]&next)*2}else{rank=mathbits.OnesCount64(a.removed)*100+mathbits.OnesCount64(a.b[color]&next)*2;if a.b[color]&bound[color]!=0{rank+=10000}}
     }else if style==1{
      occupied:=a.b[0]|a.b[1];libs:=0
      for stones:=a.b[color];stones!=0;{g:=chain(stones,stones&-stones);stones&=^g;libs+=mathbits.OnesCount64(spread(g)&^occupied)}
      targetLib:=0;if a.b[color]&target!=0{targetLib=mathbits.OnesCount64(spread(chain(a.b[color],target))&^occupied)}
      if attack{rank-=libs*30+targetLib*100}else{rank+=libs*30+targetLib*100}
     }
     out=append(out,edge{a.b,bans,rank})
    }
    out=append(out,edge{b,k,-1});sort.SliceStable(out,func(i,j int)bool{return out[i].rank>out[j].rank})
    if len(cache)<10000{cache[key]=out}
   }
   success:=!attack
   for _,e:=range out{
    v:=read(e.b,1-t,e.k,depth-1)
    if attack&&v{success=true;break};if !attack&&!v{success=false;break};if work>limit{success=false;break}
   }
   delete(stack,key);if success{good[key]=true}else{bad[dk]=true};return success
  }
  for d:=8;d<=100&&work<limit&&(shared==nil||shared.work<shared.limit);d+=8{if read(initial,actor,bans,d){return true}}
  return false
 }
 if shared!=nil{return prove(2,300000)};return prove(0,75000)||prove(1,100000)||prove(2,100000)
}
