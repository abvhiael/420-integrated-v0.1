package social

import ("sort";"strconv";"strings")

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
   if n.bans[n.turn-1]&bit!=0{bans:=n.bans;bans[n.turn-1]&=^bit;edges=append(edges,edge{add(n.b,3-n.turn,bans),-1});continue}
   s:=GoState{Board:n.b,Turn:n.turn,Ko:-1,Captures:[]int{0,0}};if goPlace(&s,p)!=nil{continue}
   valid:=true;for x,fixed:=range established{if fixed&&s.Board[x]!=n.b[x]{valid=false;break}};if !valid{continue}
   bans:=n.bans;if s.Ko>=0{i,ok:=index[s.Ko];if !ok{continue};bans[2-n.turn]|=uint16(1)<<i}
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
 return goArticle7TacticalProof(board,p,fixed)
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
   if goHas(s.bans[s.turn-1],p){bans:=copyBans(s.bans);bans[s.turn-1]=[]int{};for _,x:=range s.bans[s.turn-1]{if x!=p{bans[s.turn-1]=append(bans[s.turn-1],x)}};priority:=0;if goHas(lib,p){priority=4};out=append(out,move{state{s.b,3-s.turn,bans},-1,priority});continue}
   a:=tryPlace(s.b,s.turn,p);if a==nil{continue}
   bans:=copyBans(s.bans);if a.ko>=0&&!goHas(bans[2-s.turn],a.ko){bans[2-s.turn]=append(bans[2-s.turn],a.ko);sort.Ints(bans[2-s.turn])}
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
