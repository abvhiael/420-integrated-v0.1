package social

import (
 "bytes"
 "encoding/json"
 "crypto/sha256"
 "reflect"
 "testing"
)

func TestDominoesDM8ShuffleIntegrity(t *testing.T){
 fingerprints:=map[[32]byte]bool{}
 for i:=0;i<128;i++{
  seed:=sha256.Sum256([]byte{byte(i),0x42})
  for round:=1;round<=4;round++{
   deck:=dmSessionDeck(seed[:],round)
   if len(deck)!=28||!reflect.DeepEqual(deck,dmSessionDeck(seed[:],round)){t.Fatal("non-reproducible shuffle")}
   seen:=map[DominoesTile]bool{}
   for _,tile:=range deck{if !tile.Valid()||seen[tile]{t.Fatal("invalid permutation")};seen[tile]=true}
   raw,e:=json.Marshal(deck);if e!=nil{t.Fatal(e)}
   h:=sha256.Sum256(raw);if fingerprints[h]{t.Fatal("unexpected repeated seed/round deck")};fingerprints[h]=true
  }
 }
 t.Log("DM8 PASS 512 deterministic seed/round permutations")
}
func TestDominoesDM8InjectionAndScores(t *testing.T){
 a,e:=NewDominoesRulesAdapter();if e!=nil{t.Fatal(e)}
 for _,n:=range []int{2,3,4}{
  c:=DominoesConfig{Variant:"all-fives",SeatCount:n,Target:100,Partnerships:n==4}
  format,e:=c.Format();if e!=nil{t.Fatal(e)}
  seats:=make([]ClassicSeat,n);for i:=range seats{seats[i]=ClassicSeat{Index:i,Team:dmTeam(c,i),Controller:"human",Subject:[]string{"11111111-1111-4111-8111-111111111111","22222222-2222-4222-8222-222222222222","33333333-3333-4333-8333-333333333333","44444444-4444-4444-8444-444444444444"}[i]}}
  seed:=sha256.Sum256([]byte{byte(n),42})
  raw,turn,e:=a.InitialWithSeed(seed,ClassicRoom{GameID:DominoesGameID,SeatCount:n,Format:format},seats);if e!=nil{t.Fatal(e)}
  frame,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
  state,e:=dmSessionState(frame);if e!=nil{t.Fatal(e)}
  snapshot:=append([]byte(nil),raw...)
  opponent:=state.Hands[(turn+1)%n][0]
  badTile,_:=json.Marshal(DominoesMove{Kind:"place",Tile:&opponent,Endpoint:"opening"})
  legal,e:=a.LegalActions(raw,turn);if e!=nil||len(legal)!=1{t.Fatal("opening",e)}
  var injected map[string]any;if e=json.Unmarshal(legal[0],&injected);e!=nil{t.Fatal(e)}
  injected["scores"]=[]int{100,0};scoreMove,_:=json.Marshal(injected)
  for _,bad:=range []json.RawMessage{badTile,scoreMove,json.RawMessage(`{"kind":"place","tile":{"low":0,"high":7},"endpoint":"opening"}`),json.RawMessage(`{"kind":"next-round"}`)}{
   if _,_,_,_,e=a.Apply(raw,turn,bad);e==nil{t.Fatal("injection accepted",string(bad))}
   if !bytes.Equal(raw,snapshot){t.Fatal("rejected mutation")}
  }
  if _,_,_,_,e=a.Apply(raw,(turn+1)%n,legal[0]);e==nil{t.Fatal("wrong turn")}
  next,_,_,_,e:=a.Apply(raw,turn,legal[0]);if e!=nil{t.Fatal(e)}
  trace:=[]RuleTrace{{Sequence:2,Seat:turn,Action:legal[0],BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)}}
  replay,e:=a.ReplayConfigured(seed,n,format,trace);if e!=nil||!bytes.Equal(replay,next){t.Fatal("replay",e)}
  trace[0].AfterHash=RuleHash(raw)
  if _,e=a.ReplayConfigured(seed,n,format,trace);e==nil{t.Fatal("forged score/state trace accepted")}
  frame.Scores[0]++
  if (dominoesSessionRules{}).Validate(frame)==nil{t.Fatal("inconsistent score frame accepted")}
  state.Boneyard[0]=state.Hands[0][0];if state.Validate()==nil{t.Fatal("duplicate tile accepted")}
 }
 t.Log("DM8 PASS tile injection duplicate tile turn enforcement score and journal tampering")
}
