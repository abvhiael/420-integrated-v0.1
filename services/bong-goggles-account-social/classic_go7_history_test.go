package social

import "testing"

func TestGO7ResultClassification(t *testing.T){
 black,white:=0,1
 for _,c:=range []struct{name,status,reason,want string;winner *int;scores []int64;bad bool}{
  {"black","finished","score","decisive",&black,[]int64{25,13},false},
  {"white","finished","score","decisive",&white,[]int64{0,13},false},
  {"draw","finished","score","draw",nil,[]int64{20,20},false},
  {"cycle","finished","no-result","no-result",nil,[]int64{0,0},false},
  {"capacity","finished","journal-capacity","no-result",nil,[]int64{0,0},false},
  {"resign","finished","resign","decisive",&white,[]int64{0,0},false},
  {"timeout","finished","timeout","decisive",&black,[]int64{0,0},false},
  {"ongoing","active","","active",nil,[]int64{0,0},false},
  {"forged-winner","finished","score","",&white,[]int64{25,13},true},
  {"forged-draw","finished","score","",nil,[]int64{25,13},true},
  {"forged-no-result","finished","no-result","",&black,[]int64{0,0},true},
  {"forged-resign","finished","resign","",&white,[]int64{25,13},true},
  {"unknown-reason","finished","unknown","",nil,[]int64{0,0},true},
 }{t.Run(c.name,func(t *testing.T){s:=ClassicSession{GameID:"go",SeatCount:2,Status:c.status,WinnerSeat:c.winner};got,e:=goHistoryResult(s,c.reason,c.scores);if (e!=nil)!=c.bad||got!=c.want{t.Fatal(got,e)}})}
}
