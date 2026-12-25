package fivehundred

import "errors"

// RestoreTrusted reconstructs a server-only snapshot. The caller must verify
// its immutable genesis/action journal; never accept snapshots from clients.
func RestoreTrusted(s State,p Provider)(*Match,error){
 if p==nil||s.Ruleset!=Ruleset||s.Revision!=Revision||s.Version<0||s.Version>8192||s.DealNumber<1||s.DealNumber>8193||s.CompletedHands<0||s.CompletedHands>s.DealNumber||!seatOK(s.Dealer)||s.Bidder< -1||s.Bidder>3||s.Inactive< -1||s.Inactive>3||len(s.Auction)>4||len(s.History)>10||len(s.Trick)>3||s.Winner< -1||s.Winner>1{return nil,errors.New("invalid persisted state")}
 if s.Phase=="match-complete"{if s.Turn!=-1||s.Winner<0||s.Scores[s.Winner]<1000{return nil,errors.New("invalid terminal state")}}else if !seatOK(s.Turn)||s.Winner!=-1||s.Scores[0]>=1000||s.Scores[1]>=1000{return nil,errors.New("invalid active state")}
 switch s.Phase{case "bidding":if len(s.Auction)>=4{return nil,errors.New("invalid auction")}
 case "kitty-discard","nullo-exchange","nullo-discard","playing","hand-complete","match-complete":
  if !seatOK(s.Bidder)||s.Trump!=trumpOf(s.Contract)||index(Contracts(),s.Contract)<0||len(s.Auction)!=4{return nil,errors.New("invalid contract")}
 default:return nil,errors.New("invalid phase")}
 if s.Contract=="nullo"&&s.Phase!="bidding"&&s.Inactive!=(s.Bidder+2)%4{return nil,errors.New("invalid inactive seat")}
 if s.Phase=="hand-complete"||s.Phase=="match-complete"{if s.LastSettlement==nil{return nil,errors.New("missing settlement")}}
 if s.Lead!=""&&index(suits,s.Lead)<0{return nil,errors.New("invalid lead")}
 for _,n:=range s.LeadSuits{if index(suits,n)<0{return nil,errors.New("invalid nomination")}}
 wins:=[4]int{};for _,t:=range s.History{if !seatOK(t.Winner)||index(suits,t.Lead)<0||len(t.Plays)<3||len(t.Plays)>4{return nil,errors.New("invalid trick")};for _,x:=range t.Plays{if !seatOK(x.Seat){return nil,errors.New("invalid seat")}};if TrickWinner(t.Plays,s.Trump,t.Lead)!=t.Winner{return nil,errors.New("invalid winner")};wins[t.Winner]++};if wins!=s.Wins{return nil,errors.New("invalid trick counts")}
 for _,x:=range s.Trick{if !seatOK(x.Seat){return nil,errors.New("invalid seat")}}
 if e:=verify(s);e!=nil{return nil,e};return &Match{clone(s),p},nil
}
