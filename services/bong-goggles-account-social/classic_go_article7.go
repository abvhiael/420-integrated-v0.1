package social

// Article 7 local proof. Established stones are independently living
// boundaries, never client assertions. Unknown is not a death verdict.
func goArticle7Proof(board []int, p int, established []bool) string {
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
