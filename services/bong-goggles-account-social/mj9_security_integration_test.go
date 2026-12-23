//go:build account420_integration

package social

import (
 "bytes"
 "compress/gzip"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "os"
 "reflect"
 "strings"
 "sync"
 "testing"
 "time"

 mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall"
)

// The owner-only fixtures are isolated from production routes. Archived
// engine states are validated before seeding a new isolated test match.
func mj9ReadGzip(t *testing.T,name string,dst any){
 t.Helper();f,e:=os.Open("../../qualification/"+name);if e!=nil{t.Fatal(e)};defer f.Close()
 z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer z.Close();if e=json.NewDecoder(z).Decode(dst);e!=nil{t.Fatal(e)}
}
func mj9Initial(t *testing.T,name string)mj.MatchSnapshot{
 t.Helper();var traces []struct{Name string;Initial mj.HandState}
 mj9ReadGzip(t,"mj3-3/hand-traces.json.gz",&traces)
 for _,tr:=range traces{if tr.Name==name{
  h:=tr.Initial;round:=h.RoundWind
  s:=mj.MatchSnapshot{Ruleset:h.Ruleset,Revision:h.Revision,InitialDealer:h.Dealer,Dealer:h.Dealer,RoundWind:&round,HandNumber:1,Phase:"playing",Points:append([]int{},h.Points...),History:[]mj.MatchRecord{},Hand:h,Placements:[]mj.Placement{}}
  if _,e:=mj.RestoreMatch(s);e!=nil{t.Fatal("fixture restore",name,e)};return s
 }}
 t.Fatal("missing canonical hand",name);return mj.MatchSnapshot{}
}
func mj9Terminal(t *testing.T)mj.MatchSnapshot{
 t.Helper();var traces []struct{Name string;Steps []struct{Snapshot *mj.MatchSnapshot;Reject bool}}
 mj9ReadGzip(t,"mj3-8/match-traces.json.gz",&traces)
 for _,tr:=range traces{if tr.Name=="full-match"{for _,step:=range tr.Steps{if !step.Reject&&step.Snapshot!=nil&&step.Snapshot.Phase=="complete"{
  if _,e:=mj.RestoreMatch(*step.Snapshot);e!=nil{t.Fatal(e)};return *step.Snapshot
 }}}};t.Fatal("terminal fixture unavailable");return mj.MatchSnapshot{}
}
func mj9Seed(t *testing.T,store *Store,v MahjongView,s mj.MatchSnapshot){
 t.Helper();if _,e:=mj.RestoreMatch(s);e!=nil{t.Fatal(e)}
 ctx:=context.Background();tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 r,e:=mjRead(ctx,tx,v.ID);if e!=nil||r.rev!=1{t.Fatal("fixture only on new match",e)}
 raw,digest,e:=mjEncode(s);if e!=nil{t.Fatal(e)}
 previous:=r.state;r.state=s;r.phase=s.Phase;r.digest=digest;r.deadline=nil;r.work=nil
 var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{t.Fatal(e)}
 mjSchedule(&r,previous,now)
 if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.mahjong_matches SET state=$2,digest=$3,phase=$4,claim_deadline=$5,work_at=$6 WHERE id=$1",v.ID,string(raw),digest,s.Phase,r.deadline,r.work);e!=nil{t.Fatal(e)}
 genesis,_:=json.Marshal(map[string]any{"dealer":s.InitialDealer,"wall":s.Hand.Wall})
 if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.mahjong_commands SET command=$2,after_digest=$3 WHERE match_id=$1 AND revision=1",v.ID,string(genesis),digest);e!=nil{t.Fatal(e)}
 if _,e=tx.ExecContext(ctx,"DELETE FROM bg_account_social.mahjong_settlements WHERE match_id=$1",v.ID);e!=nil{t.Fatal(e)}
 for _,x:=range s.History{b,e:=json.Marshal(x);if e!=nil{t.Fatal(e)};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.mahjong_settlements(match_id,hand_number,revision,result) VALUES($1,$2,1,$3)",v.ID,x.HandNumber,string(b));e!=nil{t.Fatal(e)}}
 if s.Phase=="complete"{if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='completed' WHERE id=$1",v.RoomID);e!=nil{t.Fatal(e)}}
 if e=tx.Commit();e!=nil{t.Fatal(e)}
}
func mj9Probe(t *testing.T,h *Handler,method,path,payload string,c *http.Cookie,want int){
 t.Helper();var cookies []*http.Cookie;if c!=nil{cookies=append(cookies,c)}
 r:=request(h,method,path,payload,cookies...);if r.Code!=want{t.Fatalf("%s %s status=%d expected=%d: %s",method,path,r.Code,want,r.Body.String())}
}
func mj9Command(t *testing.T,v MahjongView,kind string)mj.HandCommand{
 t.Helper();for _,a:=range v.State.Actions{if a.Kind==kind{return a.Command}}
 t.Fatalf("missing %s at revision %d seat %d",kind,v.Revision,v.State.Seat);return mj.HandCommand{}
}
func mj9Choice(t *testing.T,s mj.MatchSnapshot,seat int,kind string)mj.HandCommand{
 t.Helper();p,e:=mj.ProjectSeat(s,seat);if e!=nil{t.Fatal(e)};return mj9Command(t,MahjongView{State:p},kind)
}
func mj9AssertLedger(t *testing.T,db *sql.DB,id string,rev int64){
 t.Helper();s:=mjReadRaw(t,db,id);if _,e:=mj.RestoreMatch(s);e!=nil{t.Fatal("invalid restored state",e)}
 sum:=0;for _,p:=range s.Points{sum+=p};if sum!=100000{t.Fatal("score divergence",sum)}
 var commands,settlements,broken int64
 if e:=db.QueryRow("SELECT count(*) FROM bg_account_social.mahjong_commands WHERE match_id=$1",id).Scan(&commands);e!=nil||commands!=rev{t.Fatal("command count",commands,rev,e)}
 if e:=db.QueryRow("SELECT count(*) FROM bg_account_social.mahjong_settlements WHERE match_id=$1",id).Scan(&settlements);e!=nil||settlements!=int64(len(s.History)){t.Fatal("settlements",settlements,len(s.History),e)}
 if e:=db.QueryRow(`SELECT count(*) FROM bg_account_social.mahjong_commands c LEFT JOIN bg_account_social.mahjong_commands p ON p.match_id=c.match_id AND p.revision=c.revision-1 WHERE c.match_id=$1 AND c.revision>1 AND (p.revision IS NULL OR c.before_digest IS DISTINCT FROM p.after_digest)`,id).Scan(&broken);e!=nil||broken!=0{t.Fatal("journal continuity",broken,e)}
}
func mj9Race(n int,fn func(int)error)[]error{
 gate:=make(chan struct{});var wg sync.WaitGroup;out:=make([]error,n)
 for i:=range out{wg.Add(1);go func(i int){defer wg.Done();<-gate;out[i]=fn(i)}(i)}
 close(gate);wg.Wait();return out
}
func mj9CAS(t *testing.T,results []error,wantSuccess int){
 t.Helper();n:=0;for _,e:=range results{if e==nil{n++}else if !errors.Is(e,ErrConflict){t.Fatalf("unexpected competing result: %v",e)}}
 if n!=wantSuccess{t.Fatal("accepted competing commands",n,wantSuccess)}
}
func mj9Act(t *testing.T,h *Handler,viewer,id string,a MahjongAction)MahjongView{
 t.Helper();v,e:=h.Mahjong.Act(context.Background(),viewer,id,a);if e!=nil{t.Fatal("authoritative action",e)};return v
}
func mj9View(t *testing.T,h *Handler,viewer,id string)MahjongView{
 t.Helper();v,e:=h.Mahjong.Get(context.Background(),viewer,id);if e!=nil{t.Fatal("authoritative read",e)};return v
}
func mj9Open(t *testing.T,store *Store,h *Handler,ids []string,cookies []*http.Cookie,humans int,fixture,face string)MahjongView{
 t.Helper();v:=mjStart(t,h,cookies,humans);s:=mj9Initial(t,fixture);mj9Seed(t,store,v,s);seat:=s.Hand.Turn
 if seat>=humans{t.Fatal("fixture dealer must be human")}
 view:=mj9View(t,h,ids[seat],v.ID);for _,a:=range view.State.Actions{if a.Kind=="discard"&&strings.HasPrefix(a.Command.ID,face+"#"){return mj9Act(t,h,ids[seat],v.ID,mjAction(t,view,a.Command))}}
 t.Fatal("fixture discard missing",fixture,face);return MahjongView{}
}

func TestMJ9AuthenticatedSecurity(t *testing.T){
 store,h,ids,c:=mj7Fixture(t)
 create:=body(map[string]any{"gameId":"mahjong","visibility":"private","seatCount":4})
 mj9Probe(t,h,"POST","/v1/classic-rooms",create,nil,401)
 mj9Probe(t,h,"POST","/v1/classic-rooms",create,&http.Cookie{Name:sessionCookieName,Value:"forged"},401)
 for _,key:=range []string{"host","subject","seat","wall","scores","winner","hand","bonus","wager"}{
  mj9Probe(t,h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"mahjong","visibility":"private","seatCount":4,key:ids[1]}),c[0],400)
 }
 private:=bc05Create(t,h,c[0],"mahjong","private",4);rp:="/v1/classic-rooms/"+private.ID
 for _,rev:=range []int64{private.Revision,private.Revision+1}{
  mj9Probe(t,h,"POST",rp+"/change",body(RoomChange{Action:"join",ExpectedRevision:rev,Seat:1}),c[4],404)
 }
 mj9Probe(t,h,"GET",rp,"",c[4],404);mj9Probe(t,h,"GET",rp+"/chat","",c[4],404)
 mj9Probe(t,h,"POST",mjTestBase,body(map[string]string{"roomId":private.ID}),c[0],409)
 room:=mjRoom(t,h,c,4)
 start:=body(map[string]string{"roomId":room.ID})
 mj9Probe(t,h,"POST",mjTestBase,start,nil,401);mj9Probe(t,h,"POST",mjTestBase,start,c[1],404)
 mj9Probe(t,h,"POST",mjTestBase,body(map[string]any{"roomId":room.ID,"wall":[]string{"fake"}}),c[0],400)
 v:=mjResponse(t,request(h,"POST",mjTestBase,start,c[0]),201)
 s:=mj9Initial(t,"pung-beats-chow");mj9Seed(t,store,v,s)
 path:=mjTestBase+"/"+v.ID;actor:=s.Hand.Turn
 current:=mjGet(t,h,v.ID,c[actor]);cmd:=mj9Command(t,current,"discard")
 for _,suffix:=range []string{"","/history"}{
  mj9Probe(t,h,"GET",path+suffix,"",nil,401);mj9Probe(t,h,"GET",path+suffix,"",c[4],404)
 }
 valid:=mjAction(t,current,cmd)
 mj9Probe(t,h,"POST",path+"/action",body(valid),nil,401);mj9Probe(t,h,"POST",path+"/action",body(valid),c[4],404)
 mj9Probe(t,h,"POST",path+"/history","{}",c[actor],405)
 for _,key:=range []string{"hand","wall","tiles","scores","points","winner","melds","flowers","seasons","cannabis","bonuses","greenGoddess","settlement"}{
  raw:=map[string]any{};if e:=json.Unmarshal(valid.Command,&raw);e!=nil{t.Fatal(e)};raw[key]=[]string{"fabricated"}
  a:=valid;a.RequestID=bc06ActionID(t);a.Command,_=json.Marshal(raw);mj9Probe(t,h,"POST",path+"/action",body(a),c[actor],400)
 }
 rev:=s.Hand.Rev
 invalid:=[]mj.HandCommand{
  {Type:"discard",Seat:actor,Rev:&rev,ID:"fabricated#1"},
  {Type:"discard",Seat:actor,Rev:&rev,ID:s.Hand.Wall[s.Hand.Head]},
  {Type:"draw",Seat:actor,Rev:&rev},
  {Type:"concealed-kong",Seat:actor,Rev:&rev,IDs:[]string{cmd.ID,cmd.ID,cmd.ID,cmd.ID}},
  {Type:"added-kong",Seat:actor,Rev:&rev,ID:cmd.ID},
  {Type:"claim",Seat:actor,Window:&rev,Choice:&rev},
  {Type:"green-goddess",Seat:actor,Rev:&rev},
 }
 for _,bad:=range invalid{mj9Probe(t,h,"POST",path+"/action",body(mjAction(t,current,bad)),c[actor],400)}
 other:=(actor+1)%4;badWin:=mj.HandCommand{Type:"mahjong",Seat:other,Rev:&rev}
 mj9Probe(t,h,"POST",path+"/action",body(mjAction(t,current,badWin)),c[other],400)
 mj9Probe(t,h,"POST",path+"/action",body(valid),c[other],403)
 for _,raw:=range []string{fmt.Sprintf(`{"type":"discard","seat":%d,"Seat":%d,"rev":%d,"id":%q}`,actor,actor,rev,cmd.ID),fmt.Sprintf(`{"type":"discard","seat":null,"rev":%d,"id":%q}`,rev,cmd.ID),fmt.Sprintf(`{"type":"discard","seat":%d,"rev":null,"id":%q}`,actor,cmd.ID)}{
  a:=valid;a.RequestID=bc06ActionID(t);a.Command=json.RawMessage(raw);mj9Probe(t,h,"POST",path+"/action",body(a),c[actor],400)
 }
 a:=valid;a.ExpectedRevision++;mj9Probe(t,h,"POST",path+"/action",body(a),c[actor],409)
 a=valid;a.HandNumber++;mj9Probe(t,h,"POST",path+"/action",body(a),c[actor],409)
 a=valid;a.RequestID="bad";mj9Probe(t,h,"POST",path+"/action",body(a),c[actor],400)
 mj9Probe(t,h,"POST",path+"/action",strings.Repeat("x",4097),c[actor],400)
 if !reflect.DeepEqual(s,mjReadRaw(t,store.DB,v.ID)){t.Fatal("denied actions mutated match")}
 for seat:=0;seat<4;seat++{
  response:=request(h,"GET",path,"",c[seat]);view:=mjResponse(t,response,200)
  if view.State.Seat!=seat||!reflect.DeepEqual(view.State.Hand,s.Hand.Players[seat].Hand){t.Fatal("wrong rack")}
  wire:=response.Body.Bytes()
  for _,id:=range s.Hand.Wall[s.Hand.Head:s.Hand.Tail]{if bytes.Contains(wire,[]byte(fmt.Sprintf("%q",id))){t.Fatal("wall identity leaked")}}
  for j,p:=range s.Hand.Players{if j!=seat{for _,id:=range p.Hand{if bytes.Contains(wire,[]byte(fmt.Sprintf("%q",id))){t.Fatal("opponent rack leaked")}}}}
  _=mj7History(t,h,v.ID,c[seat])
 }
 accepted:=mjResponse(t,request(h,"POST",path+"/action",body(valid),c[actor]),200)
 same:=mjResponse(t,request(h,"POST",path+"/action",body(valid),c[actor]),200)
 if accepted.Revision!=current.Revision+1||same.Revision!=accepted.Revision{t.Fatal("replay mutated state")}
 a=valid;a.ExpectedRevision++;mj9Probe(t,h,"POST",path+"/action",body(a),c[actor],409)
 mj9Probe(t,h,"POST",path+"/action",body(valid),c[other],409)
 // Owner-only fault: a durable journal digest mismatch is rejected, not projected.
 var digest []byte;if e:=store.DB.QueryRow("SELECT after_digest FROM bg_account_social.mahjong_commands WHERE match_id=$1 AND revision=$2",v.ID,accepted.Revision).Scan(&digest);e!=nil{t.Fatal(e)}
 if _,e:=store.DB.Exec("UPDATE bg_account_social.mahjong_commands SET after_digest=$3 WHERE match_id=$1 AND revision=$2",v.ID,accepted.Revision,bytes.Repeat([]byte{0},32));e!=nil{t.Fatal(e)}
 mj9Probe(t,h,"GET",path,"",c[actor],503)
 if _,e:=store.DB.Exec("UPDATE bg_account_social.mahjong_commands SET after_digest=$3 WHERE match_id=$1 AND revision=$2",v.ID,accepted.Revision,digest);e!=nil{t.Fatal(e)}
 mj9AssertLedger(t,store.DB,v.ID,accepted.Revision)
 terminal:=mjStart(t,h,c,4);complete:=mj9Terminal(t);mj9Seed(t,store,terminal,complete)
 tv:=mjGet(t,h,terminal.ID,c[0]);next:=MahjongAction{RequestID:bc06ActionID(t),ExpectedRevision:tv.Revision,HandNumber:tv.State.HandNumber,Action:"next"}
 mj9Probe(t,h,"POST",mjTestBase+"/"+terminal.ID+"/action",body(next),c[0],400)
 if !reflect.DeepEqual(complete,mjReadRaw(t,store.DB,terminal.ID)){t.Fatal("terminal changed")}
 t.Log("MJ9 SECURITY PASS authenticated ingress, private rooms, fabricated state/score/wins/bonus/Green Goddess, illegal commands, privacy, replay, immutable terminal and corrupt journal rejection")
}

func TestMJ9Concurrency(t *testing.T){
 store,h,ids,c:=mj7Fixture(t);ctx:=context.Background();store.DB.SetMaxOpenConns(12)
 r:=bc05Create(t,h,c[0],"mahjong","public",4)
 admission:=mj9Race(2,func(i int)error{_,e:=h.Rooms.Change(ctx,ids[i+1],r.ID,RoomChange{Action:"join",ExpectedRevision:r.Revision,Seat:1});return e})
 mj9CAS(t,admission,1)
 readyA:=mjRoom(t,h,c,4);reverse:=[]*http.Cookie{c[3],c[2],c[1],c[0],c[4]};readyB:=mjRoom(t,h,reverse,4)
 rooms:=[]string{readyA.ID,readyB.ID,readyA.ID};owners:=[]string{ids[0],ids[3],ids[0]};views:=make([]MahjongView,3)
 for _,e:=range mj9Race(3,func(i int)error{v,e:=h.Mahjong.Start(ctx,owners[i],rooms[i]);views[i]=v;return e}){if e!=nil{t.Fatal("parallel match creation",e)}}
 if views[0].ID!=views[2].ID||views[0].ID==views[1].ID{t.Fatal("parallel start isolation")}
 for _,m:=range views[:2]{mj9AssertLedger(t,store.DB,m.ID,1)}
 // Deterministic retained engine fixtures, actual simultaneous authenticated service writes.
 cases:=[]struct{name,face string;kinds [3]string;winner int;meld string}{
  {"mahjong-priority","wan-5",[3]string{"chow","pung","mahjong"},3,""},
  {"pung-beats-chow","wan-1",[3]string{"chow","pung","pass"},2,"pung"},
  {"exposed-kong","dragon-red",[3]string{"pass","exposed-kong","pass"},2,"exposed-kong"},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  v:=mj9Open(t,store,h,ids,c,4,tc.name,tc.face);opened:=mjReadRaw(t,store.DB,v.ID)
  if opened.Hand.Window==nil||opened.Hand.Window.From!=0{t.Fatal("claim fixture")}
  actions:=make([]MahjongAction,3);for i,kind:=range tc.kinds{view:=mj9View(t,h,ids[i+1],v.ID);actions[i]=mjAction(t,view,mj9Command(t,view,kind))}
  results:=mj9Race(3,func(i int)error{_,e:=h.Mahjong.Act(ctx,ids[i+1],v.ID,actions[i]);return e});mj9CAS(t,results,1)
  // Reconnect, reload current revision and retry only the rejected commands.
  retry:=[]int{};for i,e:=range results{if e!=nil{retry=append(retry,i)}}
  for j,i:=range retry{view:=mj9View(t,h,ids[i+1],v.ID);actions[i].ExpectedRevision=view.Revision
   if j==len(retry)-1{
    alternate:=actions[i];alternate.RequestID=bc06ActionID(t);candidates:=[]MahjongAction{actions[i],alternate}
    finalRace:=mj9Race(2,func(k int)error{_,e:=h.Mahjong.Act(ctx,ids[i+1],v.ID,candidates[k]);return e});mj9CAS(t,finalRace,1)
    if finalRace[1]==nil{actions[i]=alternate}
   }else{mj9Act(t,h,ids[i+1],v.ID,actions[i])}
  }
  final:=mjReadRaw(t,store.DB,v.ID);if final.Hand.Window!=nil{t.Fatal("unresolved claim")}
  if tc.meld==""{if final.Phase!="between-hands"||len(final.History)!=1||final.Hand.Result.Winner==nil||*final.Hand.Result.Winner!=tc.winner{t.Fatal("Mahjong did not win priority")}}else{
   melds:=final.Hand.Players[tc.winner].Melds;if final.Hand.Turn!=tc.winner||len(melds)!=1||melds[0].Kind!=tc.meld||len(final.History)!=0{t.Fatal("meld priority")}
  }
  want:=v.Revision+3;mj9AssertLedger(t,store.DB,v.ID,want)
  // Duplicate settlement/claim requests are idempotent under concurrency.
  for _,e:=range mj9Race(3,func(i int)error{_,e:=h.Mahjong.Act(ctx,ids[i+1],v.ID,actions[i]);return e}){if e!=nil{t.Fatal("exact duplicate",e)}}
  mj9AssertLedger(t,store.DB,v.ID,want)
  t.Log("MJ9 CLAIM RACE PASS",tc.name)
 })}
 v:=mj9Open(t,store,h,ids,c,4,"pung-beats-chow","wan-1")
 peer:=mj9View(t,h,ids[1],v.ID);claim:=mjAction(t,peer,mj9Command(t,peer,"pass"));mjDue(t,store.DB,v.ID,true)
 expires:=mj9Race(3,func(i int)error{if i==0{_,e:=h.Mahjong.Act(ctx,ids[1],v.ID,claim);return e};return (&MahjongMatches{store}).sweepOne(ctx,v.ID)})
 if !errors.Is(expires[0],ErrConflict)||expires[1]!=nil||expires[2]!=nil{t.Fatal("expiry race",expires)}
 final:=mj9View(t,h,ids[0],v.ID);if final.Revision!=v.Revision+1||final.State.Claim!=nil{t.Fatal("expiry applied more than once")}
 mj9AssertLedger(t,store.DB,v.ID,final.Revision)
 mixed:=mj9Open(t,store,h,ids,c,2,"pung-beats-chow","wan-1")
 peer=mj9View(t,h,ids[1],mixed.ID);human:=mjAction(t,peer,mj9Command(t,peer,"pass"));mjDue(t,store.DB,mixed.ID,false)
 race:=mj9Race(2,func(i int)error{if i==0{_,e:=h.Mahjong.Act(ctx,ids[1],mixed.ID,human);return e};return (&MahjongMatches{store}).sweepOne(ctx,mixed.ID)})
 if race[1]!=nil{t.Fatal("computer worker",race[1])}
 if race[0]!=nil{if !errors.Is(race[0],ErrConflict){t.Fatal(race[0])};cur:=mj9View(t,h,ids[1],mixed.ID);human.ExpectedRevision=cur.Revision;mj9Act(t,h,ids[1],mixed.ID,human)}
 state:=mjReadRaw(t,store.DB,mixed.ID);if state.Hand.Window==nil||state.Hand.Window.Responses[1]==nil{t.Fatal("human response lost")}
 // A human-first race can schedule the computer for the next tick.
 if state.Hand.Window.Responses[2]==nil{mjDue(t,store.DB,mixed.ID,false);if e:=h.Mahjong.sweepOne(ctx,mixed.ID);e!=nil{t.Fatal(e)}}
 state=mjReadRaw(t,store.DB,mixed.ID);if state.Hand.Window==nil||state.Hand.Window.Responses[2]==nil{t.Fatal("computer response lost")}
 mjDue(t,store.DB,mixed.ID,true);if e:=h.Mahjong.sweepOne(ctx,mixed.ID);e!=nil{t.Fatal(e)}
 mv:=mj9View(t,h,ids[0],mixed.ID);if mv.State.Claim!=nil{t.Fatal("mixed recovery")}
 mj9AssertLedger(t,store.DB,mixed.ID,mv.Revision)
 // Independent secure matches advance simultaneously; each remains isolated.
 for i,m:=range views[:2]{if now:=mj9View(t,h,owners[i],m.ID);now.Revision!=1{t.Fatal("cross-match mutation")}}
 t.Log("MJ9 CONCURRENCY PASS admission, duplicate starts, simultaneous claims, competing Mahjong/pung/kong/chow, settlement replay, expiry, computer/human races, independent active matches")
}

func TestMJ9InterruptedRecoveryAndGrants(t *testing.T){
 store,h,ids,c:=mj7Fixture(t);ctx:=context.Background()
 v:=mjStart(t,h,c,4);s:=mj9Initial(t,"pung-beats-chow");mj9Seed(t,store,v,s)
 seat:=s.Hand.Turn;view:=mj9View(t,h,ids[seat],v.ID);a:=mjAction(t,view,mj9Command(t,view,"discard"))
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 var locked string;if e=tx.QueryRow("SELECT id FROM bg_account_social.mahjong_matches WHERE id=$1 FOR UPDATE",v.ID).Scan(&locked);e!=nil{t.Fatal(e)}
 interrupted,cancel:=context.WithTimeout(ctx,200*time.Millisecond)
 _,e=h.Mahjong.Act(interrupted,ids[seat],v.ID,a);cancel();if e==nil{t.Fatal("interrupted database write accepted")}
 if e=tx.Rollback();e!=nil{t.Fatal(e)}
 if !reflect.DeepEqual(s,mjReadRaw(t,store.DB,v.ID)){t.Fatal("partial mutation after cancellation")}
 accepted:=mj9Act(t,h,ids[seat],v.ID,a)
 fresh:=&MahjongMatches{store};retry,e:=fresh.Act(ctx,ids[seat],v.ID,a)
 if e!=nil||retry.Revision!=accepted.Revision||!reflect.DeepEqual(retry.State,accepted.State){t.Fatal("interrupted response recovery",e)}
 mj9AssertLedger(t,store.DB,v.ID,accepted.Revision)
 // Use the exact production grant script and a least-privilege role.
 const role="mj9_runtime"
 if _,e=store.DB.Exec("CREATE ROLE "+role+" NOLOGIN");e!=nil{t.Fatal(e)};defer store.DB.Exec("DROP OWNED BY "+role+"; DROP ROLE "+role)
 grants,e:=os.ReadFile("../../deployments/bong-goggles-mahjong/runtime-grants.sql");if e!=nil{t.Fatal(e)}
 sqlText:=strings.ReplaceAll(string(grants),`:"runtime_role"`,role)
 if _,e=store.DB.Exec("GRANT USAGE ON SCHEMA bg_account_social TO "+role+";"+sqlText);e!=nil{t.Fatal(e)}
 roleDB,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer roleDB.Close();roleDB.SetMaxOpenConns(1);roleDB.SetMaxIdleConns(1)
 if _,e=roleDB.Exec("SET ROLE "+role);e!=nil{t.Fatal(e)};restricted,e:=NewStore(roleDB);if e!=nil{t.Fatal(e)}
 if e=restricted.ReadyMahjong(ctx);e!=nil{t.Fatal("runtime grants",e)};if e=restricted.ReadyMahjongSocial(ctx);e!=nil{t.Fatal("social grants",e)}
 for _,table:=range []string{"mahjong_seats","mahjong_commands","mahjong_settlements","mahjong_abandon_votes","mahjong_abandoned","mahjong_rematches"}{
  if _,e=roleDB.Exec("DELETE FROM bg_account_social."+table+" WHERE false");e==nil{t.Fatal("history deletion permission",table)}
  var mutable bool;if e=roleDB.QueryRow("SELECT has_any_column_privilege(current_user,$1,'UPDATE') OR has_table_privilege(current_user,$1,'TRUNCATE')","bg_account_social."+table).Scan(&mutable);e!=nil||mutable{t.Fatal("history mutation permission",table,e)}
 }
 t.Log("MJ9 RECOVERY PASS interrupted PostgreSQL transaction, lost response retry, fresh service recovery, immutable journal and exact deployment grant boundaries")
}
