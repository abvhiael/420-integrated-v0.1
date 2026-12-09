package social
import "strconv"

type BackgammonGameResult struct {
 Winner int `json:"winner"`
 Kind string `json:"kind"`
 Base int `json:"base"`
 Cube int `json:"cube"`
 Points int `json:"points"`
}
func BackgammonScoreGame(p BackgammonPosition,cube int)(BackgammonGameResult,error){
 var out BackgammonGameResult
 w:=p.Winner()
 if p.Validate()!=nil||w<0||p.Off[1-w]==15||cube<1||cube>64||cube&(cube-1)!=0{return out,ErrInvalid}
 out=BackgammonGameResult{Winner:w,Kind:"normal",Base:1,Cube:cube}
 if p.Off[1-w]==0{
  out.Kind="gammon";out.Base=2
  back:=p.Bar[1-w]>0
  for i,n:=range p.Points{if n*bgSign(1-w)>0&&bgRelative(w,i)<6{back=true}}
  if back{out.Kind="backgammon";out.Base=3}
 }
 out.Points=out.Base*cube
 return out,nil
}
func bgMatchTarget(v string)(int,error){
 if v=="single"||v==""{return 0,nil}
 for _,n:=range []int{1,3,5,7,9,11,15}{if v=="match-"+strconv.Itoa(n){return n,nil}}
 return 0,ErrInvalid
}
func (backgammonDiceRules) DefaultVariant(count int)(string,error){if count!=2{return "",ErrInvalid};return "single",nil}
func (backgammonDiceRules) VariantForSeats(room ClassicRoom,seats []ClassicSeat)(string,error){
 if room.GameID!=BackgammonGameID||room.SeatCount!=2||len(seats)!=2{return "",ErrInvalid}
 v:=room.Format;if v==""{v="single"};_,e:=bgMatchTarget(v);return v,e
}
func bgValidateMatch(f RuleFrame,d backgammonDiceState)error{
 target,e:=bgMatchTarget(f.Variant);if e!=nil||target!=d.Target||d.Game<1||d.Game>30||d.Results==nil{return ErrInvalid}
 done:=f.Terminal||f.Phase=="next_game"
 expected:=d.Game-1;if done{expected++}
 if len(d.Results)!=expected||target==0&&d.Game!=1{return ErrInvalid}
 sums:=[2]int64{}
 for i,r:=range d.Results{
  if r.Winner<0||r.Winner>1||!bgCubeValue(r.Cube)||r.Base<1||r.Base>3||r.Points!=r.Base*r.Cube||(r.Kind!="drop"&&r.Kind!=[]string{"normal","gammon","backgammon"}[r.Base-1])||(r.Kind=="drop"&&r.Base!=1){return ErrInvalid}
  if bgCrawfordForGame(target,d.Results[:i])&&(r.Cube!=1||r.Kind=="drop"){return ErrInvalid}
  sums[r.Winner]+=int64(r.Points)
  if i<len(d.Results)-1&&(target==0||sums[r.Winner]>=int64(target)){return ErrInvalid}
 }
 if f.Scores[0]!=sums[0]||f.Scores[1]!=sums[1]{return ErrInvalid}
 if done{
  r:=d.Results[len(d.Results)-1];if r.Cube!=d.Cube.Value{return ErrInvalid};if r.Kind!="drop"{actual,e:=BackgammonScoreGame(d.Position,d.Cube.Value);if e!=nil||actual!=r{return ErrInvalid}}
  terminal:=target==0||sums[r.Winner]>=int64(target)
  if terminal!=f.Terminal{return ErrInvalid}
  if terminal{if f.Phase!="finished"||f.Turn!=-1||f.Winner==nil||*f.Winner!=r.Winner{return ErrInvalid}}else if f.Turn!=r.Winner||f.Winner!=nil{return ErrInvalid}
 }else if target>0&&(sums[0]>=int64(target)||sums[1]>=int64(target)){return ErrInvalid}
 return nil
}
var _ RuleVariantModule=backgammonDiceRules{}
