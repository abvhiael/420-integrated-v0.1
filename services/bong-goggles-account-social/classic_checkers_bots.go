package social

import (
 "context"
 "encoding/json"
 "sort"
 "bytes"
)

type checkersBotPolicy struct{ level string }

func NewCheckersBotPolicies() ClassicBotPolicies {
 return ClassicBotPolicies{Easy:checkersBotPolicy{"easy"},Medium:checkersBotPolicy{"medium"},Hard:checkersBotPolicy{"hard"}}
}

func ckBotLimits(level string)(depth,nodes int){
 switch level{case "easy":return 1,128;case "medium":return 3,900;case "hard":return 5,3500};return 0,0
}
func ckBotAbs(n int)int{if n<0{return -n};return n}

// Evaluation is always from the specified seat, independent of turn.
func ckBotEval(d checkersData,seat int)int{
 score:=0
 for i,p:=range d.Board{
  owner:=ckOwner(p);if owner<0{continue}
  center:=14-ckBotAbs(2*(i/8)-7)-ckBotAbs(2*(i%8)-7)
  v:=100+center*2
  if ckMan(p){advance:=i/8;if owner==1{advance=7-advance};v+=advance*6;if advance==6{v+=12}}else{v+=80+center}
  if owner==seat{score+=v}else{score-=v}
 }
 return score
}

// At most five completed turns, each with at most twelve jumps. No cache,
// transposition table or retained search tree is allocated.
const ckBotMaxStack = 61
var ckBotSearchSlots = make(chan struct{},1)
type ckBotSlotKey struct{}
type ckBotSearch struct{ctx context.Context; budget *RuleBudget; nodes int; stack int}
func (s *ckBotSearch) charge()bool{
 if s.ctx.Err()!=nil||s.nodes<=0||s.budget.Charge(1)!=nil{return false};s.nodes--;return true
}

// Simulate only the board-visible rules; hidden repetition history and draw
// offers are deliberately unavailable to the policy. The authoritative adapter
// remains responsible for actual termination and journal persistence.
func ckBotAdvance(d checkersData,seat int,m checkersMove)(checkersData,int){
 from,to:=*m.From,*m.To;p:=d.Board[from];d.Board[from]="";d.Board[to]=p
 capture:=ckBotAbs(from/8-to/8)==2
 if capture{d.Board[(from+to)/2]=""}
 crown:=ckMan(p)&&((seat==0&&to/8==7)||(seat==1&&to/8==0))
 if crown{if seat==0{d.Board[to]="B"}else{d.Board[to]="R"}}
 d.Continuation=-1
 if capture&&!crown{d.Continuation=to;if len(ckMoves(d,seat,true))>0{return d,seat};d.Continuation=-1}
 return d,1-seat
}

// Depth counts completed turns, not jumps. At the horizon a compulsory
// capture is still completed before evaluating, so partial paths cannot
// artificially inflate the score. Every visited jump consumes budget.
func (s *ckBotSearch) search(d checkersData,turn,root,depth,alpha,beta int)(int,bool){
 if s.stack>=ckBotMaxStack||!s.charge(){return 0,false}
 s.stack++;defer func(){s.stack--}()
 moves:=ckBoardMoves(d,turn)
 if len(moves)==0{if turn==root{return -100000-depth,true};return 100000+depth,true}
 if depth<=0&&d.Continuation<0{return ckBotEval(d,root),true}
 best:=1000000;if turn==root{best=-1000000}
 for _,m:=range moves{
  next,who:=ckBotAdvance(d,turn,m);remaining:=depth;if who!=turn{remaining--}
  value,ok:=s.search(next,who,root,remaining,alpha,beta);if !ok{return 0,false}
  if turn==root{if value>best{best=value};if best>alpha{alpha=best}}else{if value<best{best=value};if best<beta{beta=best}}
  if alpha>=beta{break}
 }
 return best,true
}

// Fallback is selected solely from canonical board moves, never resignation
// or draw commands. Sorting makes it independent of caller list order.
func ckBotFallback(legal []json.RawMessage)json.RawMessage{
 var best json.RawMessage
 for _,raw:=range legal{var m checkersMove;if strictRuleJSON(raw,&m)&&m.Type=="move"&&m.From!=nil&&m.To!=nil&&(best==nil||bytes.Compare(raw,best)<0){best=raw}}
 return append(json.RawMessage(nil),best...)
}

func (p checkersBotPolicy) ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 return p.choose(context.Background(),raw,level,legal,b)
}
func (p checkersBotPolicy) choose(ctx context.Context,raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 depth,nodes:=ckBotLimits(level)
 if p.level!=level||depth==0||b==nil||len(legal)==0||len(legal)>128{return nil,ErrInvalid}
 v,e:=DecodeCheckersProjection(raw);if e!=nil||v.Phase!="active"{return nil,ErrInvalid}
 seat:=0;if *v.Turn=="red"{seat=1}
 d:=checkersData{Continuation:-1};copy(d.Board[:],v.Board);if v.Continuation!=nil{d.Continuation=*v.Continuation}
 expected:=map[[2]int]bool{};for _,m:=range ckBoardMoves(d,seat){expected[[2]int{*m.From,*m.To}]=true}
 type candidate struct{m checkersMove;raw json.RawMessage}
 candidates:=[]candidate{};seen:=map[[2]int]bool{}
 for _,a:=range legal{
  var m checkersMove;if !strictRuleJSON(a,&m){return nil,ErrInvalid}
  switch m.Type{
  case "move","move-offer-draw":
   if m.From==nil||m.To==nil{return nil,ErrInvalid};key:=[2]int{*m.From,*m.To};if !expected[key]{return nil,ErrInvalid}
   if m.Type=="move"{if seen[key]{return nil,ErrInvalid};seen[key]=true;candidates=append(candidates,candidate{m,a})}
  case "resign","accept-draw":if m.From!=nil||m.To!=nil{return nil,ErrInvalid}
  default:return nil,ErrInvalid
  }
 }
 if len(candidates)==0||len(seen)!=len(expected){return nil,ErrInvalid}
 sort.Slice(candidates,func(i,j int)bool{return bytes.Compare(candidates[i].raw,candidates[j].raw)<0})
 chosen:=candidates[0].raw
 result:=func()json.RawMessage{return append(json.RawMessage(nil),chosen...)}
 if ctx.Err()!=nil{return result(),ctx.Err()}
 // Enforce an intrinsic deadline even for callers that supply no deadline.
 // Do not mutate the caller's deadline: the adapter checks its own shared
 // deadline across both deterministic invocations.
 _,duration,_:=botLimits(level)
 ctx,cancel:=context.WithTimeout(ctx,duration);defer cancel()
 if b.Charge(1)!=nil{return result(),nil}
 if ctx.Value(ckBotSlotKey{})!=true{select{case ckBotSearchSlots<-struct{}{}:defer func(){<-ckBotSearchSlots}();default:return result(),nil}}

 s:=ckBotSearch{ctx:ctx,budget:b,nodes:nodes}
 for horizon:=1;horizon<=depth;horizon++{
  best:=-1000000;round:=chosen;complete:=true
  for _,c:=range candidates{
   if !s.charge(){complete=false;break}
   next,who:=ckBotAdvance(d,seat,c.m);remaining:=horizon;if who!=seat{remaining--}
   value,ok:=s.search(next,who,seat,remaining,best,1000000)
   if !ok{complete=false;break};if value>best{best=value;round=c.raw}
  }
  if !complete{break};chosen=round
 }
 if ctx.Err()==context.DeadlineExceeded{return append(json.RawMessage(nil),candidates[0].raw...),nil}
 if ctx.Err()!=nil{return result(),ctx.Err()}
 return result(),nil
}
var _ RuleDecisionPolicy=checkersBotPolicy{}
