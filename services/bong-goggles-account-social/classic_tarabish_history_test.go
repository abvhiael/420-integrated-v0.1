package social

import (
 "testing"
 tb "github.com/420integrated/420-integrated/packages/tarabish"
)

func TestTB08SettledStatistics(t *testing.T) {
 caller,winner:=0,0
 v:=tb.State{HandNumber:1,CallerSeat:&caller,RunWinner:&winner,RunAward:[2]int{70,0},BellaDeclared:[4]bool{true,false,false,false},LastHandResult:&tb.HandResult{HandNumber:1,Award:[2]int{252,0},Outcome:"made",CallerTeam:0}}
 v.Claims[0]=[]tb.Run{{Points:20},{Points:50}}
 for i:=0;i<9;i++{v.CompletedTricks=append(v.CompletedTricks,tb.Trick{Winner:2})}
 var a,b TBHistoryStats
 if _,e:=a.settled(v,0);e!=nil{t.Fatal(e)}
 if _,e:=b.settled(v,2);e!=nil{t.Fatal(e)}
 if a.HandsPlayed!=1||a.CallsMade!=1||a.SuccessfulCalls!=1||a.Twenties!=1||a.Fifties!=1||a.Bella!=1||a.Sweeps!=1||a.HighestHand!=252{t.Fatal(a)}
 if b.CallsMade!=0||b.Bella!=0||b.Twenties!=0||b.Sweeps!=1||b.HighestHand!=252{t.Fatal(b)}
 v.LastHandResult.Outcome="bate";v.LastHandResult.Award=[2]int{0,252}
 if _,e:=a.settled(v,0);e!=nil||a.Bates!=1{t.Fatal(a,e)}
 v.LastHandResult.Outcome="half-bate"
 if _,e:=a.settled(v,0);e!=nil||a.HalfBates!=1||a.CallsMade!=3{t.Fatal(a,e)}
 v.CompletedTricks=nil
 if _,e:=a.settled(v,0);e==nil{t.Fatal("incomplete hand counted")}
}
