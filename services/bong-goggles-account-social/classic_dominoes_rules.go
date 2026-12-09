package social

import (
 "crypto/rand"
 "encoding/json"
 "fmt"
 "math/big"
 "reflect"
)

const DominoesGameID = "dominoes"

func DominoesTiles() []DominoesTile {
 tiles:=make([]DominoesTile,0,28)
 for a:=0;a<=6;a++ {for b:=a;b<=6;b++ {tiles=append(tiles,DominoesTile{a,b})}}
 return tiles
}

func dominoesShuffle() ([]DominoesTile,error) {
 tiles:=DominoesTiles()
 for i:=len(tiles)-1;i>0;i-- {n,e:=rand.Int(rand.Reader,big.NewInt(int64(i+1)));if e!=nil{return nil,e};j:=int(n.Int64());tiles[i],tiles[j]=tiles[j],tiles[i]}
 return tiles,nil
}
func dmInt(n int)*int{return &n}
func dmTeam(c DominoesConfig,seat int)int{if c.Partnerships{return seat%2};return seat}
func dmTeamCount(c DominoesConfig)int{if c.Partnerships{return 2};return c.SeatCount}
func dmRepresentative(c DominoesConfig,team int)int{return team}
func dmOpeningRank(t DominoesTile)int{if t.Low==t.High{return 100+t.High};return (t.Low+t.High)*7+t.High}
func dmOpening(hands [][]DominoesTile)(int,DominoesTile){
 seat,best,rank:=0,DominoesTile{},-1
 for i,hand:=range hands{for _,t:=range hand{if r:=dmOpeningRank(t);r>rank{seat,best,rank=i,t,r}}}
 return seat,best
}
func dmSync(s *DominoesState){
 s.HandCounts=make([]int,len(s.Hands));for i,h:=range s.Hands{s.HandCounts[i]=len(h)}
 s.BoneyardCount=len(s.Boneyard)
}
func dmDeal(c DominoesConfig,round,opener int,scores []int,deck []DominoesTile)(DominoesState,error){
 if c.Validate()!=nil||round<1||len(deck)!=28||len(scores)!=dmTeamCount(c){return DominoesState{},ErrInvalid}
 s:=DominoesState{DominoesPublicState:DominoesPublicState{Config:c,Round:round,Phase:"playing",Board:[]DominoesPlacement{},Endpoints:[]DominoesEndpoint{},Scores:append([]int{},scores...)},Hands:make([][]DominoesTile,c.SeatCount)}
 count:=5;if c.SeatCount==2{count=7}
 for i:=0;i<count;i++{for seat:=0;seat<c.SeatCount;seat++{s.Hands[seat]=append(s.Hands[seat],deck[i*c.SeatCount+seat])}}
 s.Boneyard=append([]DominoesTile{},deck[count*c.SeatCount:]...)
 if round==1{opener,_=dmOpening(s.Hands)}
 s.Turn=dmInt(opener);dmSync(&s)
 if e:=s.Validate();e!=nil{return DominoesState{},e};return s,nil
}
func NewDominoesState(c DominoesConfig)(DominoesState,error){
 if c.Validate()!=nil{return DominoesState{},ErrInvalid}
 deck,e:=dominoesShuffle();if e!=nil{return DominoesState{},e}
 return dmDeal(c,1,0,make([]int,dmTeamCount(c)),deck)
}

// Endpoints derive exclusively from the placement journal. The first double
// in All Fives owns four ports. Unused spinner ports are legal attachments
// but contribute zero after two arms are occupied.
func dmBoard(c DominoesConfig,board []DominoesPlacement)([]DominoesEndpoint,error){
 ends:=[]DominoesEndpoint{}
 spinner:="";spinnerPip,occupied:=0,0
 for i,p:=range board{
  id:=fmt.Sprintf("p%d",i+1)
  if !p.Tile.Valid()||p.ID!=id{return nil,ErrInvalid}
  t:=p.Tile;in,out:=t.Low,t.High;if p.Reversed{in,out=out,in}
  double:=in==out
  makeSpinner:=c.Variant=="all-fives"&&double&&spinner==""
  if i==0{
   if p.Endpoint!="opening"||p.Reversed{return nil,ErrInvalid}
   if makeSpinner{spinner=id;spinnerPip=in;for j:=0;j<4;j++{ends=append(ends,DominoesEndpoint{fmt.Sprintf("%s:s%d",id,j),in,0})}}else{
    a,b:=in,out;if double{a,b=2*in,0}
    ends=append(ends,DominoesEndpoint{id+":a",in,a},DominoesEndpoint{id+":b",out,b})
   }
   continue
  }
  index:=-1
  for j,e:=range ends{if e.ID==p.Endpoint{index=j;break}}
  if index<0||ends[index].Pip!=in||double&&p.Reversed{return nil,ErrInvalid}
  old:=ends[index];ends=append(ends[:index:index],ends[index+1:]...)
  if spinner!=""&&len(old.ID)>len(spinner)+2&&old.ID[:len(spinner)+2]==spinner+":s"{occupied++}
  // If the opening double was not a spinner, its surviving end becomes
  // a full terminal double contribution once the other side is occupied.
  if i==1&&board[0].Tile.Low==board[0].Tile.High&&c.Variant!="all-fives"{for j:=range ends{if ends[j].ID=="p1:a"||ends[j].ID=="p1:b"{ends[j].Contribution=2*ends[j].Pip}}}
  if makeSpinner{spinner=id;spinnerPip=in;occupied=1;for j:=0;j<3;j++{ends=append(ends,DominoesEndpoint{fmt.Sprintf("%s:s%d",id,j),in,0})}}else{
   contribution:=out;if double{contribution*=2};ends=append(ends,DominoesEndpoint{id+":b",out,contribution})
  }
 }
 if spinner!=""{
  assigned:=false
  for i:=range ends{e:=&ends[i];if len(e.ID)>len(spinner)+2&&e.ID[:len(spinner)+2]==spinner+":s"{e.Contribution=0;if occupied<2&&!assigned{e.Contribution=2*spinnerPip;assigned=true}}}
 }
 return ends,nil
}

func(s DominoesState) Validate()error{
 c:=s.Config
 if c.Validate()!=nil||s.Round<1||len(s.Hands)!=c.SeatCount||len(s.HandCounts)!=c.SeatCount||len(s.Scores)!=dmTeamCount(c)||s.BoneyardCount!=len(s.Boneyard)||s.ConsecutivePasses<0||s.ConsecutivePasses>c.SeatCount{return ErrInvalid}
 seen:=map[DominoesTile]bool{}
 add:=func(t DominoesTile)bool{if !t.Valid()||seen[t]{return false};seen[t]=true;return true}
 for i,h:=range s.Hands{if len(h)!=s.HandCounts[i]{return ErrInvalid};for _,t:=range h{if !add(t){return ErrInvalid}}}
 for _,t:=range s.Boneyard{if !add(t){return ErrInvalid}}
 for _,p:=range s.Board{if !add(p.Tile){return ErrInvalid}}
 if len(seen)!=28{return ErrInvalid}
 ends,e:=dmBoard(c,s.Board);if e!=nil||len(ends)!=len(s.Endpoints){return ErrInvalid}
 for i:=range ends{if ends[i]!=s.Endpoints[i]{return ErrInvalid}}
 for i,n:=range s.Scores{if n<0||n>=c.Target&&(s.WinnerTeam==nil||*s.WinnerTeam!=i){return ErrInvalid}}
 validTeam:=func(p *int)bool{return p!=nil&&*p>=0&&*p<dmTeamCount(c)}
 validTurn:=s.Turn!=nil&&*s.Turn>=0&&*s.Turn<c.SeatCount
 switch s.Phase{
 case "playing":
  if !validTurn||s.WinnerTeam!=nil||s.RoundWinnerTeam!=nil||s.ConsecutivePasses>=c.SeatCount{return ErrInvalid}
  for _,h:=range s.Hands{if len(h)==0{return ErrInvalid}}
  if len(s.Board)==0&&s.Round==1{seat,_:=dmOpening(s.Hands);if *s.Turn!=seat{return ErrInvalid}}
 case "round-over":
  if !validTurn||s.WinnerTeam!=nil||!validTeam(s.RoundWinnerTeam)||*s.Turn!=dmRepresentative(c,*s.RoundWinnerTeam){return ErrInvalid}
  if s.ConsecutivePasses!=c.SeatCount{empty:=false;for _,h:=range s.Hands{if len(h)==0{empty=true}};if !empty{return ErrInvalid}}
 case "finished":
  if s.Turn!=nil||!validTeam(s.WinnerTeam)||s.Scores[*s.WinnerTeam]<c.Target{return ErrInvalid}
  if s.RoundWinnerTeam!=nil&&!validTeam(s.RoundWinnerTeam){return ErrInvalid}
 default:return ErrInvalid
 }
 return nil
}
func dmLegal(s DominoesState,seat int)[]DominoesMove{
 moves:=[]DominoesMove{}
 if s.Phase!="playing"||s.Turn==nil||*s.Turn!=seat{return moves}
 for _,t:=range s.Hands[seat]{
  if len(s.Board)==0{
   if s.Round==1{_,required:=dmOpening(s.Hands);if t!=required{continue}}
   tile:=t;moves=append(moves,DominoesMove{Kind:"place",Tile:&tile,Endpoint:"opening"});continue
  }
  for _,e:=range s.Endpoints{if t.Low==e.Pip||t.High==e.Pip{tile:=t;moves=append(moves,DominoesMove{Kind:"place",Tile:&tile,Endpoint:e.ID})}}
 }
 return moves
}
func LegalDominoesMoves(s DominoesState,seat int)([]DominoesMove,error){
 if s.Validate()!=nil||seat<0||seat>=s.Config.SeatCount||s.Turn==nil||*s.Turn!=seat{return nil,ErrInvalid}
 if s.Phase=="round-over"{return []DominoesMove{{Kind:"next-round"}},nil}
 moves:=dmLegal(s,seat)
 if len(moves)==0{kind:="pass";if s.Config.Variant!="block"&&len(s.Boneyard)>0{kind="draw"};moves=append(moves,DominoesMove{Kind:kind})}
 return moves,nil
}
func dmAward(s *DominoesState,team,points int){
 s.Scores[team]+=points
 if s.Scores[team]>=s.Config.Target{s.WinnerTeam=dmInt(team);s.Turn=nil;s.Phase="finished"}
}
func dmSettle(s *DominoesState,team int,blocked bool){
 totals:=make([]int,dmTeamCount(s.Config))
 for seat,h:=range s.Hands{for _,t:=range h{totals[dmTeam(s.Config,seat)]+=t.Low+t.High}}
 tied:=false
 if blocked{
  team=0
  for i:=1;i<len(totals);i++{if totals[i]<totals[team]{team=i}}
  for i,n:=range totals{if i!=team&&n==totals[team]{tied=true}}
 }
 points:=0
 if !tied{for i,n:=range totals{if i!=team{points+=n}};if blocked{points-=totals[team];if points<0{points=0}}}
 if s.Config.Variant=="all-fives"{points=((points+2)/5)*5}
 s.RoundWinnerTeam=dmInt(team);s.Phase="round-over";s.Turn=dmInt(dmRepresentative(s.Config,team));dmAward(s,team,points)
}

// ApplyDominoesMove is transactional: a rejected move never mutates its
// input slices, pointers or nested hands. Randomness is consumed only for a
// valid next-round transition.
func ApplyDominoesMove(s DominoesState,seat int,m DominoesMove)(DominoesState,error){
 if m.Validate()!=nil{return s,ErrInvalid}
 legal,e:=LegalDominoesMoves(s,seat);if e!=nil{return s,e}
 found:=false;for _,candidate:=range legal{if reflect.DeepEqual(m,candidate){found=true;break}}
 if !found{return s,ErrInvalid}
 if m.Kind=="next-round"{deck,e:=dominoesShuffle();if e!=nil{return s,e};next,e:=dmDeal(s.Config,s.Round+1,seat,s.Scores,deck);if e!=nil{return s,e};return next,nil}
 n:=s
 n.Hands=make([][]DominoesTile,len(s.Hands));for i,h:=range s.Hands{n.Hands[i]=append([]DominoesTile{},h...)}
 n.Board=append([]DominoesPlacement{},s.Board...);n.Endpoints=append([]DominoesEndpoint{},s.Endpoints...);n.Boneyard=append([]DominoesTile{},s.Boneyard...);n.Scores=append([]int{},s.Scores...)
 switch m.Kind{
 case "draw":
  n.Hands[seat]=append(n.Hands[seat],n.Boneyard[0]);n.Boneyard=n.Boneyard[1:];n.ConsecutivePasses=0
 case "pass":
  n.ConsecutivePasses++
  if n.ConsecutivePasses==n.Config.SeatCount{dmSettle(&n,0,true)}else{n.Turn=dmInt((seat+1)%n.Config.SeatCount)}
 case "place":
  tile:=*m.Tile
  reversed:=false
  if len(n.Board)>0{for _,e:=range n.Endpoints{if e.ID==m.Endpoint{reversed=e.Pip!=tile.Low;break}}}
  n.Board=append(n.Board,DominoesPlacement{Tile:tile,Reversed:reversed,Endpoint:m.Endpoint,ID:fmt.Sprintf("p%d",len(n.Board)+1)})
  for i,t:=range n.Hands[seat]{if t==tile{n.Hands[seat]=append(n.Hands[seat][:i],n.Hands[seat][i+1:]...);break}}
  ends,e:=dmBoard(n.Config,n.Board);if e!=nil{return s,e};n.Endpoints=ends;n.ConsecutivePasses=0
  team:=dmTeam(n.Config,seat)
  if n.Config.Variant=="all-fives"{total:=0;for _,e:=range ends{total+=e.Contribution};if total>0&&total%5==0{dmAward(&n,team,total)}}
  if n.Phase!="finished"{if len(n.Hands[seat])==0{dmSettle(&n,team,false)}else{n.Turn=dmInt((seat+1)%n.Config.SeatCount)}}
 }
 dmSync(&n);if e:=n.Validate();e!=nil{return s,e};return n,nil
}

// Marshal helper keeps the private ordered stock in persisted state and
// leaves seat projections to the established DM-1 contract.
func EncodeDominoesState(s DominoesState)(json.RawMessage,error){
 if e:=s.Validate();e!=nil{return nil,e};return json.Marshal(s)
}
