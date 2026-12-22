package social
import("testing";mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall")
func TestMJ7StatisticsClassification(t *testing.T){
 zero,one:=0,1
 h:=MahjongSocialHistory{Status:"complete",Scores:[]int{30000,30000,20000,20000},Hands:[]mj.PublicSettlement{
  {Winner:&zero,Explanation:mj.ScoreExplanation{Awards:[]mj.AwardExplanation{{ID:"green-goddess"},{ID:"seven-pairs"},{ID:"self-draw"}},MatchedLimits:[]mj.LimitExplanation{{ID:"green-goddess"}}}},
  {Winner:&one,Explanation:mj.ScoreExplanation{MatchedLimits:[]mj.LimitExplanation{{ID:"green-goddess"}}}},
  {Winner:nil},
 }}
 s:=MahjongStatistics{SpecialCounts:map[string]int{}};mjCountHistory(&s,h,0)
 if s.Completed!=1||s.Draws!=1||s.HandWins!=1||s.HandDraws!=1||s.SpecialHands!=1||s.GreenGoddess!=1||s.SpecialCounts["seven-pairs"]!=1||s.SpecialCounts["self-draw"]!=0{t.Fatal(s)}
 mjCountHistory(&s,MahjongSocialHistory{Status:"abandoned"},0);if s.Abandoned!=1||s.Completed!=1{t.Fatal(s)}
}
