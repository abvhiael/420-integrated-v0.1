//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "net/http/httptest"
 "net/http"
 "reflect"
 "testing"
 "os"
 "time"
)

// Every scorecard is produced through the authoritative action API, never
// inserted as a fabricated terminal snapshot. Independently recompute the
// viewer's totals from the final verified projection.
func TestRS7CompletedMatchStatistics(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 ctx:=context.Background()
 store,h,host,peer,broker:=bc06FixtureWithBroker(t,"198.51.100.221")
 a,e:=NewRollinStonedRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==RollinStonedGameID{return a};return nil}
 outsiderID,e:=newID();if e!=nil{t.Fatal(e)}
 outsider:=bc05Login(t,h,broker,outsiderID,"198.51.100.220")
 who:=[]string{}
 for _,cookie:=range []*http.Cookie{host,peer}{id,err:=h.SignOn.Verify(ctx,cookie.Value);if err!=nil{t.Fatal(err)};who=append(who,id)}
 history:=func(cookie *http.Cookie)RSHistory{
  started:=time.Now()
  req:=httptest.NewRequest("GET","https://bonggoggles.420integrated.org/v1/classic-sessions/history-rollin-stoned",nil)
  req.AddCookie(cookie);w:=httptest.NewRecorder();h.ServeHTTP(w,req)
  if w.Code!=200{t.Fatalf("history %d after %s: %s",w.Code,time.Since(started),w.Body.String())}
  t.Logf("RS7 history latency=%s",time.Since(started))
  var r struct{History RSHistory};if err:=json.Unmarshal(w.Body.Bytes(),&r);err!=nil{t.Fatal(err)};return r.History
 }
 expected:=map[string]map[string]any{}
 for _,variant:=range []string{"classic","double","triple","deluxe"}{
  var totals,highest,wins,losses,ties,five,full,small,large,bonus int64
  for match:=0;match<2;match++{
   room,err:=h.Sessions.Rooms.CreateWithFormat(ctx,who[0],RollinStonedGameID,"public",2,variant);if err!=nil{t.Fatal(err)}
   room,err=h.Sessions.Rooms.Change(ctx,who[1],room.ID,RoomChange{Action:"join",Seat:1,ExpectedRevision:room.Revision});if err!=nil{t.Fatal(err)}
   s,err:=h.Sessions.Start(ctx,who[0],room.ID);if err!=nil{t.Fatal(err)}
   var last ClassicSessionAction
   var actor int
   for step:=0;s.Status=="active";step++{
    if step>=4*13*rsColumns(variant)+1||s.TurnSeat==nil{t.Fatal("match did not terminate")}
    actor=*s.TurnSeat
    var raw json.RawMessage
    if err=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",s.ID).Scan(&raw);err!=nil{t.Fatal(err)}
    legal,err:=a.LegalActions(raw,actor);if err!=nil||len(legal)==0{t.Fatal("legal",err)}
    chosen:=legal[0]
    // Prefer a scoring action after one roll, choosing the highest available
    // category value without changing the server-owned randomness.
    f,err:=a.decode(raw);if err!=nil{t.Fatal(err)}
    state,err:=rsDecode(f);if err!=nil{t.Fatal(err)}
    if state.Rolls>0{
     best:=-1
     for _,opt:=range rsOptions(state,actor){if opt.Score+opt.RepeatBonus>best{best=opt.Score+opt.RepeatBonus;col:=opt.Column;chosen,_=json.Marshal(rsMove{Type:"score",Revision:state.Revision,Column:&col,Category:opt.Category})}}
    }
    last=ClassicSessionAction{RequestID:bc06ActionID(t),ExpectedSequence:s.Sequence+1,Action:"move",Move:chosen}
    s,err=h.Sessions.Act(ctx,who[actor],s.ID,last);if err!=nil{t.Fatalf("%s step %d: %v",variant,step,err)}
   }
   if s.Status!="finished"{t.Fatal("not naturally finished",s.Status)}
   retry,err:=h.Sessions.Act(ctx,who[actor],s.ID,last);if err!=nil||retry.Sequence!=s.Sequence{t.Fatal("terminal retry",err)}
   if err=h.Sessions.VerifyRules(ctx,s.ID);err!=nil{t.Fatal(err)}
   view,err:=h.Sessions.Get(ctx,who[0],s.ID);if err!=nil{t.Fatal(err)}
   var final struct{Cards [][]rsColumn;Scores []int64;Variant string}
   if err=json.Unmarshal(view.PrivateView,&final);err!=nil||final.Variant!=variant||len(final.Cards)!=2||len(final.Scores)!=2{t.Fatal("final view",err)}
   score:=final.Scores[0];totals+=score;if score>highest{highest=score}
   switch{case score>final.Scores[1]:wins++;case score<final.Scores[1]:losses++;default:ties++}
   var independent int64
   for col,c:=range final.Cards[0]{upper,sum:=0,0;for i,p:=range c.Cells{if p==nil{t.Fatal("incomplete scorecard")};sum+=*p;if i<6{upper+=*p};if *p>0{switch i{case 8:full++;case 9:small++;case 10:large++;case 12:five++}}};if upper>=63{bonus++;sum+=35};five+=int64(c.Repeats);sum+=100*c.Repeats;independent+=int64(sum*(col+1))}
   if independent!=score{t.Fatal("score mismatch",independent,score)}
   got:=history(host);found:=false
   for _,m:=range got.Matches{if m.ID==s.ID{found=true;if m.Status!="finished"||m.VariantID!=variant||m.ViewerSeat!=0||!reflect.DeepEqual(m.Cards,final.Cards)||!reflect.DeepEqual(m.Scores,final.Scores){t.Fatal("history projection mismatch")}}}
   if !found{t.Fatal("completed record missing")}
  }
  expected[variant]=map[string]any{"gamesPlayed":float64(2),"wins":float64(wins),"losses":float64(losses),"ties":float64(ties),"highestScore":float64(highest),"averageScore":float64(totals)/2,"winPercentage":float64(wins)*50,"fiveOfAKind":float64(five),"fullHouses":float64(full),"smallStraights":float64(small),"largeStraights":float64(large),"upperBonuses":float64(bonus)}
  t.Logf("RS7 COMPLETED variant=%s matches=2",variant)
 }
 verify:=func(got RSHistory){
  if len(got.Matches)!=8{t.Fatal("history count",len(got.Matches))}
  for variant,want:=range expected{raw,err:=json.Marshal(got.Variants[variant]);if err!=nil{t.Fatal(err)};var actual map[string]any;if err=json.Unmarshal(raw,&actual);err!=nil||!reflect.DeepEqual(actual,want){t.Fatalf("%s got %v want %v",variant,actual,want)}}
 }
 verify(history(host));verify(history(host))
 if len(history(outsider).Matches)!=0{t.Fatal("outsider history leak")}
 for _,s:=range history(outsider).Variants{if s.GamesPlayed!=0{t.Fatal("outsider statistics leak")}}
 restarted,err:=NewClassicSessions(store,h.Sessions.Rooms,h.Sessions.Rules);if err!=nil{t.Fatal(err)}
 h.Sessions=restarted
 t.Log("RS7 cold service: reverify all eight durable journals via authenticated HTTP")
 verify(history(host))
 t.Log("RS7 COLD HISTORY PASS matches=8 variants=4")
}
