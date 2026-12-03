//go:build account420_integration

package social

import (
 "testing"
 "encoding/json"
)

func TestBG81MatchLifecycle(t *testing.T) {
 _,h,a,b,broker:=bg73Fixture(t,"198.51.100.229")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.230")
 r:=bg73Room(t,h,a,"match-7","public")
 code,r:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil)
 if code!=200{t.Fatal("join",code)}
 s:=bc06Start(t,h,a,r.ID)
 path:="/v1/classic-sessions/"+s.ID+"/rematch"
 id:=bc06ActionID(t)
 payload:=body(map[string]any{"requestId":id})
 if w:=request(h,"POST",path,payload,a);w.Code!=409{t.Fatal("active rematch",w.Code,w.Body.String())}
 if w:=bc06Act(t,h,b,s.ID,"resign",s.Sequence+1,nil,bc06ActionID(t));w.Code!=200{t.Fatal("resign",w.Code,w.Body.String())}
 ended:=bg73Read(t,h,a,s.ID)
 if ended.Status!="resigned"||ended.WinnerSeat==nil||*ended.WinnerSeat!=0{t.Fatal("resignation outcome")}
 if w:=request(h,"POST",path,payload,outsider);w.Code!=404{t.Fatal("outsider rematch",w.Code)}
 w:=request(h,"POST",path,payload,a)
 if w.Code!=201{t.Fatal("rematch",w.Code,w.Body.String())}
 next:=bc05Read(t,w.Body.Bytes())
 if next.ID==r.ID||next.VariantID!="match-7"||next.Visibility!="private"||next.Seats[1].Controller!="invited"{t.Fatal("fresh consent lobby",next)}
 retry:=request(h,"POST",path,payload,a)
 if retry.Code!=201||bc05Read(t,retry.Body.Bytes()).ID!=next.ID{t.Fatal("idempotent retry",retry.Code)}
 if w:=request(h,"POST",path,body(map[string]any{"requestId":bc06ActionID(t)}),b);w.Code!=409{t.Fatal("duplicate rematch",w.Code)}
 code,next=bc05Change(t,h,b,next.ID,next.Revision,1,"accept",nil)
 if code!=200{t.Fatal("consent",code)}
 fresh:=bc06Start(t,h,a,next.ID)
 view:=bg73Read(t,h,a,fresh.ID)
 var v struct{Game,Target int;Scores []int;Crawford bool;Cube BackgammonCube;Results []BackgammonGameResult}
 if e:=json.Unmarshal(view.PrivateView,&v);e!=nil||v.Game!=1||v.Target!=7||len(v.Scores)!=2||v.Scores[0]!=0||v.Scores[1]!=0||v.Cube!=bgCenteredCube()||v.Crawford||len(v.Results)!=0||fresh.ID==s.ID{t.Fatal("fresh match state",e,v)}
}
