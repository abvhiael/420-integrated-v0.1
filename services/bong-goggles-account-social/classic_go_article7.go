package social

// Article 7 local proof. Established stones are independently living
// boundaries, never client assertions. Unknown is not a death verdict.
func goArticle7Proof(board []int, p int, established []bool) string {
 if !goPointValid(p)||board[p]==0{return "unknown"}
 if established[p]{return "alive"}
 color:=board[p];region:=[]int{p};seen:=map[int]bool{p:true}
 for i:=0;i<len(region);i++{for _,n:=range goAdj(region[i]){if !established[n]&&!seen[n]{seen[n]=true;region=append(region,n);if len(region)>8{return "unknown"}}}}
 for i:=1;i<len(region);i++{for j:=i;j>0&&region[j]<region[j-1];j--{region[j],region[j-1]=region[j-1],region[j]}}
 index:=map[int]int{};for i,x:=range region{index[x]=i}
 type edge struct{to,p int}
 type node struct{b []int;turn int;bans [2]uint16;edges []edge}
 nodes:=[]node{};ids:=map[string]int{};overflow:=false
 add:=func(b []int,turn int,bans [2]uint16)int{
  k:=make([]byte,0,len(region)+5);for _,x:=range region{k=append(k,byte(b[x]))};k=append(k,byte(turn),byte(bans[0]),byte(bans[0]>>8),byte(bans[1]),byte(bans[1]>>8))
  if id,ok:=ids[string(k)];ok{return id};if len(nodes)>=2048{overflow=true;return 0}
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
 N,L:=len(nodes),len(region);alive:=make([][]bool,L);for i:=range alive{alive[i]=make([]bool,N)}
 incoming:=make([][]int,N);for i,n:=range nodes{for _,e:=range n.edges{incoming[e.to]=append(incoming[e.to],i)}}
 legal:=func(b []int,p int)bool{s:=GoState{Board:b,Turn:color,Ko:-1,Captures:[]int{0,0}};return goPlace(&s,p)==nil}
 enabled:=func(before node,i int)bool{q:=region[i];if before.b[q]!=0{return before.b[q]==color};return !legal(before.b,q)}
 replacement:=func(before,after node,prior [][]bool)bool{if after.turn!=color{return false};for _,e:=range after.edges{if e.p>=0&&enabled(before,e.p)&&prior[e.p][e.to]{return true}};return false}
 attack:=func(i int,prior [][]bool,permanent bool)[]bool{
  p:=region[i];bad:=make([]bool,N);unsafe:=make([]int,N);queue:=[]int{}
  capture:=func(before,after node)bool{
   if !permanent{return !replacement(before,after,prior)}
   for _,e:=range after.edges{if e.p>=0{return false}}
   for _,q:=range region{if legal(after.b,q){return false}};return true
  }
  check:=func(id int){n:=nodes[id];if !bad[id]&&n.b[p]==color&&((n.turn!=color&&unsafe[id]>0)||(n.turn==color&&unsafe[id]==len(n.edges))){bad[id]=true;queue=append(queue,id)}}
  for id,n:=range nodes{if n.b[p]!=color{continue};for _,e:=range n.edges{if nodes[e.to].b[p]!=color&&capture(n,nodes[e.to]){unsafe[id]++}};check(id)}
  for q:=0;q<len(queue);q++{for _,id:=range incoming[queue[q]]{if nodes[id].b[p]==color{unsafe[id]++;check(id)}}};return bad
 }
 for round:=0;round<8;round++{
  next:=make([][]bool,L);changed:=false
  for i:=0;i<L;i++{next[i]=append([]bool{},alive[i]...);bad:=attack(i,alive,false);for id,n:=range nodes{if n.b[region[i]]==color&&!bad[id]&&!next[i][id]{next[i][id]=true;changed=true}}}
  alive=next;if alive[index[p]][0]{return "alive"};if !changed{break}
 }
 if attack(index[p],alive,true)[0]{return "dead"};return "unknown"
}

func goArticle7Status(board []int,p int)string{return goArticle7Proof(board,p,goUnconditionalAlive(board))}
