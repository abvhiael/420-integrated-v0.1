package social

// Scores are canonical integer half-points. Non-scored outcomes do not
// manufacture a score; draws and exceptional no-results are distinct.
func goHistoryResult(s ClassicSession,reason string,scores []int64)(string,error){
 if len(scores)!=2||scores[0]<0||scores[1]<0||scores[0]>3000000||scores[1]>3000000{return "",ErrUnavailable}
 if s.Status=="active"{if reason!=""||s.WinnerSeat!=nil||scores[0]!=0||scores[1]!=0{return "",ErrUnavailable};return "active",nil}
 if s.Status!="finished"||s.TurnSeat!=nil{return "",ErrUnavailable}
 w:=s.WinnerSeat
 switch reason{
 case "score":
  if scores[0]==scores[1]{if w!=nil{return "",ErrUnavailable};return "draw",nil}
  expected:=0;if scores[1]>scores[0]{expected=1};if w==nil||*w!=expected{return "",ErrUnavailable}
 case "resign","timeout":
  if w==nil||*w<0||*w>1||scores[0]!=0||scores[1]!=0{return "",ErrUnavailable}
 case "no-result","journal-capacity":
  if w!=nil||scores[0]!=0||scores[1]!=0{return "",ErrUnavailable};return "no-result",nil
 default:return "",ErrUnavailable
 }
 return "decisive",nil
}
