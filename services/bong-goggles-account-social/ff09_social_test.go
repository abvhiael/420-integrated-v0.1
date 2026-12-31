package social
import("context";"slices";"testing";ff "github.com/420integrated/420-integrated/packages/forty-fives/rulesgo")
func ff09Deck(s *ff.State,hands [][]string,turned string)[]string{
 cards:=[]string{};used:=map[string]bool{turned:true};k:=0
 for _,packet:=range s.Config.Options.DealPackets{for off:=1;off<=s.Config.Seats;off++{seat:=(s.Dealer+off)%s.Config.Seats;cards=append(cards,hands[seat][k:k+packet]...);for _,c:=range hands[seat][k:k+packet]{if used[c]{panic("duplicate fixture card")};used[c]=true}};k+=packet}
 cards=append(cards,turned);for _,c:=range ff.Deck(){if !used[c]{cards=append(cards,c)}};return cards
}
type ff09Deal struct{Hands [][]string;Turned string}
func ff09Replay(t *testing.T,deals []ff09Deal,choose func(*ff.State,[]ff.Action)ff.Action)(ff.AuthorityRecord,*ff.State){
 t.Helper();c:=ffRules(ffDefaultConfig(),2);c.Seed=1;s,e:=ff.CreateGame(c);if e!=nil{t.Fatal(e)}
 rec:=ff.AuthorityRecord{Version:1,Config:c,Steps:[]ff.AuthorityStep{}}
 for i:=0;i<500&&s.Phase!="complete";i++{legal:=ff.LegalActions(s);if len(legal)==0{t.Fatal("fixture deadlock")};a:=choose(s,legal);step:=ff.AuthorityStep{Action:a};if a.Type=="deal"{d:=deals[min(s.HandNo,len(deals)-1)];step.Deck=ff09Deck(s,d.Hands,d.Turned)}
  s,e=ff.ApplyAuthority(s,step);if e!=nil{t.Fatal("fixture",s.Phase,a,e)};rec.Steps=append(rec.Steps,step)
 };if s.Phase!="complete"{t.Fatal("fixture did not complete")};return rec,s
}
func TestFF09AuthoritativeAchievementFacts(t *testing.T){
 ctx:=context.Background()
 // Seat zero can sweep, legally rob 2S and win a trick with it.
 sweep:=ff09Deal{[][]string{{"5S","JS","AS","AH","KS"},{"2C","3C","4C","6C","7C"}},"2S"}
 choose:=func(s *ff.State,a []ff.Action)ff.Action{if s.Phase=="rob"&&*s.Active==0{for _,x:=range a{if x.Type=="rob"&&x.Card=="KS"{return x}}};return a[0]}
 r,final:=ff09Replay(t,[]ff09Deal{sweep},choose);facts,again,e:=ffDeriveFacts(ctx,r);if e!=nil||!slices.Equal(again.Scores,final.Scores)||!facts[0].Sweep||!facts[0].Robbery||facts[1].Sweep||facts[1].Robbery{t.Fatal("sweep/rob",facts,e)}
 // AH is the highest played trump and its owner wins the trick.
 heart:=ff09Deal{[][]string{{"AH","KH","QH","10H","9H"},{"2C","3C","4C","6C","7C"}},"2H"}
 r,_=ff09Replay(t,[]ff09Deal{heart},func(s *ff.State,a []ff.Action)ff.Action{return a[0]});facts,_,e=ffDeriveFacts(ctx,r);if e!=nil||!facts[0].Heart||facts[1].Heart{t.Fatal("heart bonus",facts,e)}
 // First hand opponent sweeps for 30; subsequent hands seat zero sweeps.
 first:=ff09Deal{[][]string{{"2C","3C","4C","6C","7C"},{"5S","JS","AS","AH","KS"}},"2S"}
 r,_=ff09Replay(t,[]ff09Deal{first,sweep},func(s *ff.State,a []ff.Action)ff.Action{return a[0]});facts,_,e=ffDeriveFacts(ctx,r);if e!=nil||!facts[0].Comeback||facts[1].Comeback{t.Fatal("comeback",facts,e)}
 // Hold 5S over a lower trump lead, then win a later trick with 5S.
 reneging:=ff09Deal{[][]string{{"2C","5S","KC","KD","KH"},{"2S","3S","4D","4H","4C"}},"6S"}
 r,_=ff09Replay(t,[]ff09Deal{reneging,sweep},func(s *ff.State,a []ff.Action)ff.Action{
  if s.Phase=="trick"&&s.HandNo==1&&*s.Active==0&&len(s.Current)>0&&s.Trump!=nil&&ff.EffectiveSuit(s.Current[0].Card,*s.Trump)==*s.Trump{
   if len(s.Tricks)==0{for _,x:=range a{if x.Card=="2C"{return x}}};for _,x:=range a{if x.Card=="5S"{return x}}
  };return a[0]
 });facts,_,e=ffDeriveFacts(ctx,r);if e!=nil||!facts[0].Renege||facts[1].Renege{t.Fatal("renege",facts,e)}
 r.Steps=r.Steps[:1];if _,_,e=ffDeriveFacts(ctx,r);e==nil{t.Fatal("incomplete replay awarded")}
 r.Steps[0].Deck[0]=r.Steps[0].Deck[1];if _,_,e=ffDeriveFacts(ctx,r);e==nil{t.Fatal("invalid replay awarded")}
}
func TestFF09AchievementThresholds(t *testing.T){
 empty:=ffAwards(FFStats{},false,false,false,false,false,false);if len(empty)!=0{t.Fatal(empty)}
 for _,x:=range []struct{wins,partners,games int64;want []string}{
 {1,0,1,[]string{"First Forty-Five"}},
 {99,9,499,[]string{"First Forty-Five"}},
 {100,10,500,[]string{"First Forty-Five","Across the Table","Maritime Master","Old Salt"}},
 }{got:=ffAwards(FFStats{Wins:x.wins,PartnershipWins:x.partners,Completed:x.games},false,false,false,false,false,false);if !slices.Equal(got,x.want){t.Fatal(got,x.want)}}
 if got:=ffAwards(FFStats{Wins:100,PartnershipWins:10,Completed:500},true,true,true,true,true,true);len(got)!=10{t.Fatal(got)}
}
