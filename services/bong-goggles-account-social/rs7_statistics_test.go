package social

import "testing"

func TestRS7VariantStatistics(t *testing.T){
 for _,variant:=range []string{"classic","double","triple","deluxe"}{
  stats:=RSVariantStatistics{}
  state:=rsState{Cards:make([][]rsColumn,2)}
  for seat:=range state.Cards{state.Cards[seat]=make([]rsColumn,rsColumns(variant))}
  for i:=range state.Cards[0]{c:=&state.Cards[0][i];for j:=range c.Cells{v:=0;switch j{case 0,1,2,3,4,5:v=5*(j+1);case 8:v=25;case 9:v=30;case 10:v=40;case 12:v=50};c.Cells[j]=&v};c.Repeats=1}
  f:=RuleFrame{Scores:[]int64{600,300}}
  stats.record(f,state,0)
  f.Scores=[]int64{600,600};stats.record(f,state,0)
  f.Scores=[]int64{300,600};stats.record(f,state,0)
  n:=int64(rsColumns(variant))
  if stats.GamesPlayed!=3||stats.Wins!=1||stats.Ties!=1||stats.Losses!=1||stats.HighestScore!=600||stats.AverageScore!=500||stats.FiveOfAKind!=6*n||stats.FullHouses!=3*n||stats.SmallStraights!=3*n||stats.LargeStraights!=3*n||stats.UpperBonuses!=3*n{t.Fatalf("%s: %+v",variant,stats)}
 }
}
