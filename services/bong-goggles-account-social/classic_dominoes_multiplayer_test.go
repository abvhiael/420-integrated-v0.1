package social

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "os"
 "testing"
 _ "github.com/lib/pq"
)

func TestDM6AuthoritativeMatrix(t *testing.T) {
 a,e:=NewDominoesRulesAdapter();if e!=nil{t.Fatal(e)}
 policies:=NewDominoesBotPolicies()
 matches,actions:=0,0
 for _,variant:=range []string{"block","draw","all-fives"}{for _,n:=range []int{2,3,4}{for _,target:=range []int{50,100,150,200,250}{for _,partners:=range []bool{false,true}{
 if partners&&n!=4{continue}
 c:=DominoesConfig{Variant:variant,SeatCount:n,Target:target,Partnerships:partners};format,e:=c.Format();if e!=nil{t.Fatal(e)}
 seats:=make([]ClassicSeat,n);for i:=range seats{seats[i]=ClassicSeat{Index:i,Team:dmTeam(c,i),Controller:"bot",Difficulty:[]string{"easy","medium","hard"}[i%3]}}
 var seed [32]byte;seed[0]=byte(matches+1)
 room:=ClassicRoom{GameID:DominoesGameID,SeatCount:n,Format:format}
 raw,turn,e:=a.InitialWithSeed(seed,room,seats);if e!=nil{t.Fatal(format,n,e)}
 repeat,_,e:=a.InitialWithSeed(seed,room,seats);if e!=nil||!bytes.Equal(raw,repeat){t.Fatal("non-deterministic genesis",e)}
 trace:=[]RuleTrace{}
 for turn>=0{
 if len(trace)>=8192{t.Fatal("match exceeded replay capacity",format,n)}
 for seat:=0;seat<n;seat++{view,e:=a.View(raw,seat);if e!=nil{t.Fatal("view",e)};var v map[string]json.RawMessage;if json.Unmarshal(view,&v)!=nil{t.Fatal("invalid view")};for _,key:=range []string{"hands","boneyard","seed","engineState"}{if _,ok:=v[key];ok{t.Fatal("concealed state",key)}}}
 policy,e:=policies.policy(seats[turn].Difficulty);if e!=nil{t.Fatal(e)}
 move,e:=a.ChooseMove(raw,turn,seats[turn].Difficulty,policy);if e!=nil{t.Fatal("bot",format,n,e)}
 if _,_,_,_,e=a.Apply(raw,(turn+1)%n,move);e==nil{t.Fatal("wrong actor accepted")}
 next,nextTurn,terminal,winner,e:=a.Apply(raw,turn,move);if e!=nil{t.Fatal("apply",format,n,e)}
 trace=append(trace,RuleTrace{Sequence:int64(len(trace)+2),Seat:turn,Action:move,BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)})
 raw=next;turn=nextTurn;actions++
 if terminal{if winner==nil{t.Fatal("missing winner")};break}
 }
 replay,e:=a.ReplayConfigured(seed,n,format,trace);if e!=nil||!bytes.Equal(replay,raw){t.Fatal("replay mismatch",format,n,e)}
 matches++
 }}}}
 if matches!=60||actions==0{t.Fatal("incomplete matrix",matches,actions)}
 t.Logf("DM-6 authoritative matches=%d actions=%d",matches,actions)
}

func TestDM6PostgreSQLMultiplayer(t *testing.T){
 dsn:=os.Getenv("DM6_DATABASE_URL");if dsn==""{t.Skip("DM6_DATABASE_URL not configured")}
 ctx:=context.Background();db,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)};defer db.Close()
 if e=Migrate(ctx,db);e!=nil{t.Fatal("migration",e)};if e=Migrate(ctx,db);e!=nil{t.Fatal("idempotency",e)}
 store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)}
 a,e:=NewDominoesRulesAdapter();if e!=nil{t.Fatal(e)}
 sessions,e:=NewClassicSessions(store,rooms,func(game string)ClassicRule{if game==DominoesGameID{return a};return nil});if e!=nil{t.Fatal(e)}
 if e=sessions.EnableBots(map[string]ClassicBotPolicies{DominoesGameID:NewDominoesBotPolicies()});e!=nil{t.Fatal(e)}
 ids:=make([]string,5);for i:=range ids{ids[i],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,ids[i]);e!=nil{t.Fatal(e)}}
 for _,n:=range []int{2,3,4}{
 format:="draw:individual:50";if n==4{format="all-fives:partnerships:50"}
 room,e:=rooms.CreateWithFormat(ctx,ids[0],DominoesGameID,"public",n,format);if e!=nil{t.Fatal(e)}
 if room.VariantID!=format{t.Fatal("format lost")}
 for i:=1;i<n;i++{room,e=rooms.Change(ctx,ids[i],room.ID,RoomChange{Action:"join",Seat:i,ExpectedRevision:room.Revision});if e!=nil{t.Fatal("join",e)}}
 if _,e=sessions.Start(ctx,ids[1],room.ID);e==nil{t.Fatal("nonhost start accepted")}
 session,e:=sessions.Start(ctx,ids[0],room.ID);if e!=nil{t.Fatal("start",e)}
 if _,e=sessions.Get(ctx,ids[4],session.ID);e==nil{t.Fatal("outsider access accepted")}
 for i:=0;i<n;i++{v,e:=sessions.Get(ctx,ids[i],session.ID);if e!=nil||v.ViewerSeat!=i{t.Fatal("seat projection",e)}}
 if session.TurnSeat==nil{t.Fatal("missing turn")}
 seat:=*session.TurnSeat;v,e:=sessions.Get(ctx,ids[seat],session.ID);if e!=nil{t.Fatal(e)}
 var view DominoesView;if e=json.Unmarshal(v.PrivateView,&view);e!=nil{t.Fatal(e)}
 var raw json.RawMessage;if e=db.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",session.ID).Scan(&raw);e!=nil{t.Fatal(e)}
 legal,e:=a.LegalActions(raw,seat);if e!=nil||len(legal)==0{t.Fatal("legal",e)}
 request,e:=newID();if e!=nil{t.Fatal(e)}
 action:=ClassicSessionAction{RequestID:request,Action:"move",ExpectedSequence:session.Sequence+1,Move:legal[0]}
 if _,e=sessions.Act(ctx,ids[(seat+1)%n],session.ID,action);e==nil{t.Fatal("wrong actor accepted")}
 next,e:=sessions.Act(ctx,ids[seat],session.ID,action);if e!=nil{t.Fatal("move",e)}
 again,e:=sessions.Act(ctx,ids[seat],session.ID,action);if e!=nil||again.Sequence!=next.Sequence{t.Fatal("duplicate mutation",e)}
 for i:=0;i<n;i++{v,e:=sessions.Get(ctx,ids[i],session.ID);if e!=nil||v.Sequence!=next.Sequence{t.Fatal("synchronization",e)}}
 if e=Migrate(ctx,db);e!=nil{t.Fatal("populated database migration replay",e)}
 resumed,e:=sessions.Get(ctx,ids[seat],session.ID);if e!=nil||resumed.Sequence!=next.Sequence{t.Fatal("session lost after migration replay",e)}
 t.Logf("DM-6 PostgreSQL seats=%d format=%s sequence=%d",n,format,next.Sequence)
 }
 if _,e=rooms.CreateWithFormat(ctx,ids[0],DominoesGameID,"private",3,"draw:partnerships:50");e==nil{t.Fatal("invalid partnership accepted")}
 private,e:=rooms.CreateWithFormat(ctx,ids[0],DominoesGameID,"private",2,"block:individual:100");if e!=nil{t.Fatal(e)}
 if _,e=rooms.Get(ctx,ids[4],private.ID);e==nil{t.Fatal("private room disclosed")}
 for _,f:=range []string{"draw:partnerships:100","draw:individual:999","draw:individual:50x"}{
 if _,e=db.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET format=$1 WHERE id=$2",f,private.ID);e==nil{t.Fatal(fmt.Sprintf("invalid database format accepted: %s",f))}
 }
}
