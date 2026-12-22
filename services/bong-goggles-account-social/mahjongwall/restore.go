package mahjongwall

import (
 "encoding/json"
 "reflect"
)

// RestoreMatch accepts only a trusted, durable server snapshot. Callers must
// verify its stored journal digest before restoring it. It never accepts a
// client snapshot. The qualified transition engine remains unchanged.
func RestoreMatch(s MatchSnapshot)(*Match,error){
 if s.Ruleset!=Ruleset||s.Revision!=Revision||!validSeat(s.InitialDealer)||!validSeat(s.Dealer)||s.HandNumber<1||s.Rotations<0||s.Rotations>16||!validPoints(s.Points)||s.History==nil||s.Placements==nil||ValidateHand(s.Hand)!=nil{return nil,errState}
 points:=matchInitialPoints();dealer:=s.InitialDealer;rot:=0
 for i,h:=range s.History{
  if rot>=16||h.HandNumber!=i+1||h.Dealer!=dealer||h.RoundWind!=winds[rot/4]||h.Result==nil||!validPoints(h.Points){return nil,errState}
  ex,e:=explainResult(h.Result);if e!=nil||!reflect.DeepEqual(ex,h.Explanation)||len(h.Result.Deltas)!=4{return nil,errState}
  for j,d:=range h.Result.Deltas{points[j]+=d}
  if !reflect.DeepEqual(points,h.Points){return nil,errState}
  if h.Result.Winner!=nil&&*h.Result.Winner!=dealer{dealer=(dealer+1)%4;rot++}
 }
 if s.Dealer!=dealer||s.Rotations!=rot||!reflect.DeepEqual(points,s.Points){return nil,errState}
 if s.Phase=="playing"{
  if rot>=16||s.HandNumber!=len(s.History)+1||s.Hand.Phase=="terminal"||s.Hand.Dealer!=dealer||s.Hand.RoundWind!=winds[rot/4]||!reflect.DeepEqual(s.Hand.Points,points){return nil,errState}
 }else{
  if len(s.History)==0||s.HandNumber!=len(s.History)||s.Hand.Phase!="terminal"{return nil,errState}
  h:=s.History[len(s.History)-1];if h.Dealer!=s.Hand.Dealer||h.RoundWind!=s.Hand.RoundWind||!reflect.DeepEqual(h.Result,s.Hand.Result)||!reflect.DeepEqual(h.Points,s.Hand.Points){return nil,errState}
  for i,d:=range h.Result.Deltas{if s.Hand.InitialPoints[i]+d!=points[i]{return nil,errState}}
 }
 if rot==16{
  if s.Phase!="complete"||s.RoundWind!=nil||len(s.Placements)!=4{return nil,errState}
  for i,p:=range s.Placements{rank:=1;for _,v:=range points{if v>points[i]{rank++}};if p.Seat!=i||p.Points!=points[i]||p.Place!=rank{return nil,errState}}
 }else if (s.Phase!="playing"&&s.Phase!="between-hands")||s.RoundWind==nil||*s.RoundWind!=winds[rot/4]||len(s.Placements)!=0{return nil,errState}
 b,e:=json.Marshal(s);if e!=nil{return nil,e};var detached MatchSnapshot;if e=json.Unmarshal(b,&detached);e!=nil{return nil,e}
 return &Match{s:detached,nextWall:SecureWall},nil
}
