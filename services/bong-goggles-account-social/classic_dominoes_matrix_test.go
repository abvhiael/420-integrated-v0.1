//go:build dm6_matrix

package social

import (
 "bytes"
 "encoding/json"
 "testing"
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

