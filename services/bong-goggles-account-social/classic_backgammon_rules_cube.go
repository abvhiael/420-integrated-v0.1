package social

// Owner and Offer are seat indices, with -1 denoting centered/no offer.
// The effective value does not change until the opponent accepts.
type BackgammonCube struct {
 Value int `json:"value"`
 Owner int `json:"owner"`
 Offer int `json:"offer"`
}
func bgCenteredCube()BackgammonCube{return BackgammonCube{Value:1,Owner:-1,Offer:-1}}
func bgCubeValue(v int)bool{return v>=1&&v<=64&&v&(v-1)==0}
func bgCanDouble(d backgammonDiceState,seat int)bool{
 return seat>=0&&seat<=1&&!d.Crawford&&d.Cube.Offer==-1&&d.Cube.Value<64&&(d.Cube.Owner==-1||d.Cube.Owner==seat)
}
// Crawford occurs only in the first game starting with either player one
// point away. The history, not a client flag, determines its consumption.
func bgCrawfordForGame(target int,results []BackgammonGameResult)bool{
 if target<=0{return false}
 scores:=[2]int{}
 for _,r:=range results{
  if scores[0]==target-1||scores[1]==target-1{return false}
  if r.Winner<0||r.Winner>1{return false}
  scores[r.Winner]+=r.Points
 }
 return scores[0]==target-1||scores[1]==target-1
}
func bgValidateCube(f RuleFrame,d backgammonDiceState)error{
 c:=d.Cube
 if !bgCubeValue(c.Value)||c.Owner< -1||c.Owner>1||c.Offer< -1||c.Offer>1||(c.Value==1)!=(c.Owner==-1){return ErrInvalid}
 prior:=len(d.Results)
 if (f.Terminal||f.Phase=="next_game")&&prior>0{prior--}
 if d.Crawford!=bgCrawfordForGame(d.Target,d.Results[:prior]){return ErrInvalid}
 if d.Crawford&&(c.Value!=1||c.Offer!=-1){return ErrInvalid}
 if f.Phase=="cube_response"{
  if c.Offer<0||f.Turn!=1-c.Offer||c.Value==64||(c.Owner!=-1&&c.Owner!=c.Offer)||f.Terminal{return ErrInvalid}
 }else if c.Offer!=-1{return ErrInvalid}
 return nil
}
func bgAwardGame(f *RuleFrame,d *backgammonDiceState,r BackgammonGameResult){
 d.Results=append(d.Results,r);f.Scores=append([]int64(nil),f.Scores...);f.Scores[r.Winner]+=int64(r.Points)
 if d.Target==0||f.Scores[r.Winner]>=int64(d.Target){f.Terminal=true;f.Turn=-1;f.Phase="finished";winner:=r.Winner;f.Winner=&winner}else{f.Phase="next_game";f.Turn=r.Winner}
}
