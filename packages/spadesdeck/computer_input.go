package spadesdeck

// A computer choice is only permitted on a bounded, coherent seat projection.
// Reject malformed internal projections before card parsing, indexing or rollouts.
func computerBids(b []*int, complete bool)bool{
 if len(b)!=4{return false};for _,v:=range b{if v==nil{if complete{return false};continue};if !validBid(*v){return false}};return true
}
func computerCounts(counts []int,seat int,hand []string)bool{
 return scoreInts(counts,4,0,13)&&len(hand)>0&&validCards(hand,13)&&counts[seat]==len(hand)
}
func sp9BiddingInput(p BiddingView,seat int)bool{
 if p.Turn!=seat||!validSeat(p.FirstSeat)||!computerCounts(p.HandCounts,seat,p.Hand)||!computerBids(p.Bids,false)||p.Bids[seat]!=nil||len(p.LegalBids)!=14{return false}
 for i,b:=range p.LegalBids{if i!=b{return false}};for _,n:=range p.HandCounts{if n!=13{return false}};return true
}
func sp9TrickInput(p TrickView,seat int)bool{
 if p.Turn==nil||*p.Turn!=seat||!validSeat(p.FirstSeat)||!validSeat(p.Leader)||!computerCounts(p.HandCounts,seat,p.Hand)||!computerBids(p.Bids,true)||!scoreInts(p.Taken,4,0,13)||len(p.Tricks)>12||len(p.Current)>3||!validCards(p.LegalPlays,13)||len(p.LegalPlays)==0{return false}
 seen:=map[string]bool{};for _,c:=range p.Hand{seen[c]=true}
 counts:=[]int{13,13,13,13};taken:=[]int{0,0,0,0};leader:=p.FirstSeat;broken:=false
 record:=func(plays []CardPlay)bool{for i,q:=range plays{if q.Seat!=(leader+i)%4||!IsCardID(q.Card)||seen[q.Card]{return false};seen[q.Card]=true;counts[q.Seat]--;if counts[q.Seat]<0{return false};if cardSuit(q.Card)=="spades"{broken=true}};return true}
 for _,t:=range p.Tricks{
  if t.Leader!=leader||len(t.Plays)!=4||!record(t.Plays){return false}
  cards:=[]string{t.Plays[0].Card,t.Plays[1].Card,t.Plays[2].Card,t.Plays[3].Card};w,e:=TrickWinner(cards);if e!=nil||t.Winner!=t.Plays[w].Seat{return false};leader=t.Winner;taken[leader]++
 }
 if p.Leader!=leader||seat!=(leader+len(p.Current))%4||!record(p.Current)||!sameInts(counts,p.HandCounts)||!sameInts(taken,p.Taken)||broken!=p.Broken{return false}
 var led *string;if len(p.Current)>0{v:=cardSuit(p.Current[0].Card);led=&v}
 legal,e:=LegalCards(p.Hand,led,p.Broken);if e!=nil||len(legal)!=len(p.LegalPlays){return false};allowed:=map[string]bool{};for _,c:=range legal{allowed[c]=true};for _,c:=range p.LegalPlays{if !allowed[c]{return false}};return true
}
