//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "fmt"
 "reflect"
 "sync"
 "testing"
 "time"

 mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall"
)

// Actual authenticated HTTP commands across four simultaneously active
// PostgreSQL matches. Each independent reference engine must agree with the
// durable state after every accepted command. No production fixture endpoint.
func TestMJ9IndependentConcurrentGameplay(t *testing.T){
 store,h,ids,cookies:=mj7Fixture(t)
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 store.DB.SetMaxOpenConns(12)
 names:=[]string{"pung-beats-chow","mahjong-priority","exposed-kong","chow"}
 type game struct {id string;initial mj.MatchSnapshot;expected mj.MatchSnapshot;revision int64;commands int}
 games:=make([]game,len(names))
 for i,name:=range names{
  v:=mjStart(t,h,cookies,4);s:=mj9Initial(t,name);mj9Seed(t,store,v,s)
  games[i]=game{id:v.ID,initial:s,expected:s,revision:v.Revision}
 }
 // The fifth authenticated user has no seat in any of these matches.
 for _,g:=range games{mj9Probe(t,h,"GET",mjTestBase+"/"+g.id,"",cookies[4],404)}
 gate:=make(chan struct{});var wg sync.WaitGroup;errs:=make([]error,len(games))
 started:=time.Now()
 for i:=range games{wg.Add(1);go func(i int){defer wg.Done();<-gate
  g:=&games[i];engine,e:=mj.RestoreMatch(g.initial);if e!=nil{errs[i]=e;return}
  for n:=0;n<24;n++{
   if ctx.Err()!=nil{errs[i]=ctx.Err();return}
   s:=g.expected;if s.Phase!="playing"{errs[i]=fmt.Errorf("match %d ended early",i);return}
   seat:=s.Hand.Turn
   if w:=s.Hand.Window;w!=nil{seat=-1;for j:=1;j<4;j++{k:=(w.From+j)%4;if w.Responses[k]==nil{seat=k;break}}}
   if seat<0{errs[i]=fmt.Errorf("missing claimant");return}
   view,e:=h.Mahjong.Get(ctx,ids[seat],g.id);if e!=nil{errs[i]=e;return}
   if view.ID!=g.id||view.State.Seat!=seat||view.Revision!=g.revision||!reflect.DeepEqual(view.State.Hand,s.Hand.Players[seat].Hand){errs[i]=fmt.Errorf("private projection/revision mismatch match=%d step=%d",i,n);return}
   var cmd mj.HandCommand
   for _,a:=range view.State.Actions{if a.Kind=="discard"||a.Kind=="pass"||a.Kind=="draw"{cmd=a.Command;break}}
   if cmd.Type==""{errs[i]=fmt.Errorf("missing legal action match=%d step=%d",i,n);return}
   raw,e:=json.Marshal(cmd);if e!=nil{errs[i]=e;return};rid,e:=newID();if e!=nil{errs[i]=e;return}
   a:=MahjongAction{RequestID:rid,ExpectedRevision:g.revision,HandNumber:s.HandNumber,Action:"move",Command:raw}
   response:=request(h,"POST",mjTestBase+"/"+g.id+"/action",body(a),cookies[seat])
   if response.Code!=200{errs[i]=fmt.Errorf("authenticated move match=%d step=%d HTTP=%d %s",i,n,response.Code,response.Body.String());return}
   var result struct{Match MahjongView};if e=json.Unmarshal(response.Body.Bytes(),&result);e!=nil{errs[i]=e;return}
   want,e:=engine.Apply(s.HandNumber,cmd);if e!=nil{errs[i]=e;return}
   var stored []byte;if e=store.DB.QueryRowContext(ctx,"SELECT state FROM bg_account_social.mahjong_matches WHERE id=$1",g.id).Scan(&stored);e!=nil{errs[i]=e;return}
   var got mj.MatchSnapshot;if e=json.Unmarshal(stored,&got);e!=nil{errs[i]=e;return}
   projection,e:=mj.ProjectSeat(want,seat);if e!=nil{errs[i]=e;return}
   if !reflect.DeepEqual(got,want)||!reflect.DeepEqual(result.Match.State,projection)||result.Match.ID!=g.id||result.Match.Revision!=g.revision+1{errs[i]=fmt.Errorf("authoritative state divergence match=%d step=%d",i,n);return}
   g.expected=want;g.revision++;g.commands++
  }
 }(i)}
 close(gate);wg.Wait()
 for i,e:=range errs{if e!=nil{t.Fatalf("independent match %d: %v",i,e)}}
 total:=0
 for i,g:=range games{
  if g.commands!=24||g.revision!=25||!reflect.DeepEqual(g.expected,mjReadRaw(t,store.DB,g.id)){t.Fatal("incomplete isolated gameplay",i)}
  mj9AssertLedger(t,store.DB,g.id,g.revision)
  _=mj7History(t,h,g.id,cookies[0])
  total+=g.commands
 }
 if total!=96||time.Since(started)>2*time.Minute{t.Fatal("capacity",total,time.Since(started))}
 t.Logf("MJ9 INDEPENDENT GAMEPLAY PASS matches=%d actions=%d elapsedMs=%d",len(games),total,time.Since(started).Milliseconds())
}
