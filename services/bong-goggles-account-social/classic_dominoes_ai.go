package social

import (
 "crypto/rand"
 "fmt"
 "math"
 "math/big"
 "reflect"
)

// The policy has no authoritative state, opponent hands, stock order or
// access to any service. Its sole game input is the same view a human sees.
// Public counts constrain hypothetical hands; no actual hidden tiles are read.
func dominoesAIView(v DominoesView,seat int)([]DominoesTile,error){
 c:=v.Config
 if c.Validate()!=nil||seat<0||seat>=c.SeatCount||v.Round<1||v.Turn==nil||*v.Turn!=seat||len(v.HandCounts)!=c.SeatCount||len(v.Scores)!=dmTeamCount(c)||v.HandCounts[seat]!=len(v.Hand)||v.BoneyardCount<0||v.BoneyardCount>28||v.WinnerTeam!=nil{return nil,ErrInvalid}
 if v.Phase!="playing"&&v.Phase!="round-over"{return nil,ErrInvalid}
 if v.ConsecutivePasses<0||v.ConsecutivePasses>c.SeatCount{return nil,ErrInvalid}
 for _,n:=range v.Scores{if n<0||n>=c.Target{return nil,ErrInvalid}}
 if v.Phase=="playing"{
  if v.RoundWinnerTeam!=nil||v.ConsecutivePasses>=c.SeatCount{return nil,ErrInvalid}
  for _,n:=range v.HandCounts{if n==0{return nil,ErrInvalid}}
 }else if v.RoundWinnerTeam==nil||*v.RoundWinnerTeam<0||*v.RoundWinnerTeam>=dmTeamCount(c)||seat!=dmRepresentative(c,*v.RoundWinnerTeam){return nil,ErrInvalid}
 seen:=map[DominoesTile]bool{}
 add:=func(t DominoesTile)bool{if !t.Valid()||seen[t]{return false};seen[t]=true;return true}
 for _,t:=range v.Hand{if !add(t){return nil,ErrInvalid}}
 for _,p:=range v.Board{if !add(p.Tile){return nil,ErrInvalid}}
 ends,e:=dmBoard(c,v.Board);if e!=nil||len(ends)!=len(v.Endpoints){return nil,ErrInvalid}
 for i:=range ends{if ends[i]!=v.Endpoints[i]{return nil,ErrInvalid}}
 total:=len(v.Board)+v.BoneyardCount
 for _,n:=range v.HandCounts{if n<0||n>28{return nil,ErrInvalid};total+=n}
 if total!=28{return nil,ErrInvalid}
 unknown:=[]DominoesTile{}
 for _,t:=range DominoesTiles(){if !seen[t]{unknown=append(unknown,t)}}
 return unknown,nil
}
func dmAIPlacements(c DominoesConfig,round int,board []DominoesPlacement,ends []DominoesEndpoint,hand []DominoesTile)[]DominoesMove{
 moves:=[]DominoesMove{}
 required:=DominoesTile{}
 if len(board)==0&&round==1{_,required=dmOpening([][]DominoesTile{hand})}
 for _,t:=range hand{
  if len(board)==0{
   if round==1&&t!=required{continue}
   tile:=t;moves=append(moves,DominoesMove{Kind:"place",Tile:&tile,Endpoint:"opening"});continue
  }
  for _,e:=range ends{if t.Low==e.Pip||t.High==e.Pip{tile:=t;moves=append(moves,DominoesMove{Kind:"place",Tile:&tile,Endpoint:e.ID})}}
 }
 return moves
}
func dmAIMoves(v DominoesView)[]DominoesMove{
 if v.Phase=="round-over"{return []DominoesMove{{Kind:"next-round"}}}
 moves:=dmAIPlacements(v.Config,v.Round,v.Board,v.Endpoints,v.Hand)
 if len(moves)==0{kind:="pass";if v.Config.Variant!="block"&&v.BoneyardCount>0{kind="draw"};return []DominoesMove{{Kind:kind}}}
 return moves
}
func dmAIAfter(c DominoesConfig,board []DominoesPlacement,ends []DominoesEndpoint,m DominoesMove)([]DominoesPlacement,[]DominoesEndpoint,error){
 reversed:=false
 for _,e:=range ends{if e.ID==m.Endpoint{reversed=e.Pip!=m.Tile.Low;break}}
 next:=append(append([]DominoesPlacement{},board...),DominoesPlacement{Tile:*m.Tile,Reversed:reversed,Endpoint:m.Endpoint,ID:fmt.Sprintf("p%d",len(board)+1)})
 out,e:=dmBoard(c,next);return next,out,e
}
func dmAIMatches(t DominoesTile,ends []DominoesEndpoint)bool{
 for _,e:=range ends{if t.Low==e.Pip||t.High==e.Pip{return true}}
 return false
}
func dmAIPoints(c DominoesConfig,ends []DominoesEndpoint)int{
 if c.Variant!="all-fives"{return 0}
 n:=0;for _,e:=range ends{n+=e.Contribution}
 if n>0&&n%5==0{return n};return 0
}
func dmAIHandAfter(hand []DominoesTile,t DominoesTile)[]DominoesTile{
 out:=make([]DominoesTile,0,len(hand)-1)
 for _,x:=range hand{if x!=t{out=append(out,x)}}
 return out
}
func dmAIMobility(hand []DominoesTile,ends []DominoesEndpoint)int{
 n:=0;for _,t:=range hand{if dmAIMatches(t,ends){n++}};return n
}
func dmAIPips(hand []DominoesTile)int{n:=0;for _,t:=range hand{n+=t.Low+t.High};return n}
func dmAIMedium(v DominoesView,m DominoesMove,ends []DominoesEndpoint,unknown []DominoesTile)float64{
 rest:=dmAIHandAfter(v.Hand,*m.Tile)
 if len(rest)==0{return 10000}
 points:=dmAIPoints(v.Config,ends)
 if v.Scores[dmTeam(v.Config,*v.Turn)]+points>=v.Config.Target{return 20000}
 score:=float64(m.Tile.Low+m.Tile.High)*1.5+float64(points)*3
 if m.Tile.Low==m.Tile.High{score+=4}
 score+=float64(dmAIMobility(rest,ends))*2.5
 score-=float64(dmAIMobility(unknown,ends))*0.6
 return score
}
// Exact hypergeometric probability of no matching tile in a uniformly
// sampled hand of the public size. Sampling without replacement.
func dmAINoMatch(pool,matches,count int)float64{
 if count==0{return 1}
 if count>pool-matches{return 0}
 p:=1.0
 for i:=0;i<count;i++{p*=float64(pool-matches-i)/float64(pool-i)}
 return p
}

// Deterministic local PRNG for hypothetical distributions only. The seed is
// fixed across candidates (common random numbers); it is unrelated to the
// authoritative cryptographic shuffle or any hidden state.
type dmAISampler uint64
func(r *dmAISampler) next(n int)int{
 x:=uint64(*r);x^=x<<13;x^=x>>7;x^=x<<17;*r=dmAISampler(x);return int(x%uint64(n))
}
func dmAIHypotheses(v DominoesView,seat int,unknown []DominoesTile)[][][]DominoesTile{
 const samples=64
 out:=make([][][]DominoesTile,0,samples)
 rng:=dmAISampler(0x6d4b17e34d20a91b)
 for i:=0;i<samples;i++{
  pool:=append([]DominoesTile{},unknown...)
  for j:=len(pool)-1;j>0;j--{k:=rng.next(j+1);pool[j],pool[k]=pool[k],pool[j]}
  hands:=make([][]DominoesTile,v.Config.SeatCount);at:=0
  for s:=range hands{if s==seat{continue};n:=v.HandCounts[s];hands[s]=pool[at:at+n];at+=n}
  out=append(out,hands)
 }
 return out
}
func dmAIHard(v DominoesView,seat int,m DominoesMove,board []DominoesPlacement,ends []DominoesEndpoint,unknown []DominoesTile,hypotheses [][][]DominoesTile)float64{
 rest:=dmAIHandAfter(v.Hand,*m.Tile)
 base:=dmAIMedium(v,m,ends,unknown)
 if base>=10000{return base}
 team:=dmTeam(v.Config,seat)
 next:=(seat+1)%v.Config.SeatCount
 matchCount:=dmAIMobility(unknown,ends)
 noMatch:=dmAINoMatch(len(unknown),matchCount,v.HandCounts[next])
 // Deny the next opponent a move, especially when the stock cannot be used.
 blockWeight:=18.0;if v.Config.Variant=="block"||v.BoneyardCount==0{blockWeight=38}
 score:=base+blockWeight*noMatch
 // Preserve future routes for our own hand, favoring low remainder in
 // close/blocked rounds; a terminal tile's pip burden is a liability.
 score+=float64(dmAIMobility(rest,ends))*4
 if len(rest)<=2{score-=float64(dmAIPips(rest))*1.5}
 risk:=0.0
 for _,hands:=range hypotheses{
  // Estimate each other seat's ability to go out, and the next actor's
  // best scoring or defensive response. A partner's success is ours.
  sample:=0.0
  for s,h:=range hands{
   if s==seat{continue}
   ally:=dmTeam(v.Config,s)==team
   responses:=dmAIPlacements(v.Config,v.Round,board,ends,h)
   if len(h)==1&&len(responses)>0{if ally{sample+=70}else{sample-=85}}
   if ally&&len(responses)>0{sample+=5}
   if s!=next{continue}
   best:=0.0
   for _,r:=range responses{
    _,after,e:=dmAIAfter(v.Config,board,ends,r);if e!=nil{continue}
    value:=float64(dmAIPoints(v.Config,after))*2.5
    if v.Scores[dmTeam(v.Config,s)]+dmAIPoints(v.Config,after)>=v.Config.Target{value+=150}
    value+=float64(r.Tile.Low+r.Tile.High)*0.5
    if !ally&&dmAIMobility(rest,after)==0{value+=12}
    if ally{value+=float64(dmAIMobility(rest,after))*2}
    if value>best{best=value}
   }
   if ally{sample+=best}else{sample-=best}
  }
  // Endgame planning under a blocked-stock scenario: compare combined
  // team pips in hypothetical hands, not real concealed pips.
  if v.Config.Variant=="block"||v.BoneyardCount==0{
   if matchCount==0{
    totals:=make([]int,dmTeamCount(v.Config));totals[team]=dmAIPips(rest)
    for s,h:=range hands{if s!=seat{totals[dmTeam(v.Config,s)]+=dmAIPips(h)}}
    lowest:=math.MaxInt
    for i,n:=range totals{if i!=team&&n<lowest{lowest=n}}
    sample+=float64(lowest-totals[team])*2
   }
  }
  risk+=sample
 }
 return score+risk/float64(len(hypotheses))
}

// ChooseDominoesMove deliberately accepts only the human-equivalent view.
// Difficulty names are canonical and invalid values are rejected.
func ChooseDominoesMove(v DominoesView,seat int,difficulty string)(DominoesMove,error){
 if difficulty!="easy"&&difficulty!="medium"&&difficulty!="hard"{return DominoesMove{},ErrInvalid}
 unknown,e:=dominoesAIView(v,seat);if e!=nil{return DominoesMove{},e}
 moves:=dmAIMoves(v)
 if len(moves)==1{return moves[0],nil}
 if difficulty=="easy"{n,e:=rand.Int(rand.Reader,big.NewInt(int64(len(moves))));if e!=nil{return DominoesMove{},e};return moves[n.Int64()],nil}
 var hypotheses [][][]DominoesTile
 if difficulty=="hard"{hypotheses=dmAIHypotheses(v,seat,unknown)}
 best:=math.Inf(-1);chosen:=moves[0]
 for _,m:=range moves{
  board,ends,e:=dmAIAfter(v.Config,v.Board,v.Endpoints,m);if e!=nil{return DominoesMove{},e}
  score:=dmAIMedium(v,m,ends,unknown)
  if difficulty=="hard"{score=dmAIHard(v,seat,m,board,ends,unknown,hypotheses)}
  // Stable tie break independent of the input hand order.
  if score>best||score==best&&dmAILess(m,chosen){best,chosen=score,m}
 }
 return chosen,nil
}
func dmAILess(a,b DominoesMove)bool{
 if a.Tile.Low!=b.Tile.Low{return a.Tile.Low<b.Tile.Low}
 if a.Tile.High!=b.Tile.High{return a.Tile.High<b.Tile.High}
 return a.Endpoint<b.Endpoint
}

// Authority boundary: project once, make the choice in the view-only
// policy, then use the same validation and transition as a human action.
func ApplyDominoesComputerTurn(s DominoesState,seat int,difficulty string)(DominoesState,DominoesMove,error){
 if s.Validate()!=nil{return s,DominoesMove{},ErrInvalid}
 v,e:=s.Project(seat);if e!=nil{return s,DominoesMove{},e}
 m,e:=ChooseDominoesMove(v,seat,difficulty);if e!=nil{return s,DominoesMove{},e}
 legal,e:=LegalDominoesMoves(s,seat);if e!=nil{return s,DominoesMove{},e}
 for _,candidate:=range legal{if reflect.DeepEqual(m,candidate){n,e:=ApplyDominoesMove(s,seat,m);return n,m,e}}
 return s,DominoesMove{},ErrInvalid
}
