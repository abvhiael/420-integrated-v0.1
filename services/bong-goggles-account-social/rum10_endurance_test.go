package social

import (
 "encoding/json"
 "fmt"
 "math/rand"
 "os"
 "reflect"
 "strconv"
 "strings"
 "testing"
 "time"
 ru "github.com/420integrated/420-integrated/packages/rummy"
)

// Independent rules oracle: no calls to production scoring or conservation.
func rum10Value(id string) int {
 if strings.HasPrefix(id,"joker-"){return 25}
 p:=strings.Split(id,"-"); if len(p)!=2{return -1}
 switch p[1]{case "a":return 1;case "j","q","k":return 10}
 n,e:=strconv.Atoi(p[1]);if e!=nil||n<2||n>10{return -1};return n
}
func rum10Cards(t *testing.T,s ru.State,expected map[string]bool,seed int){
 t.Helper()
 seen:=map[string]int{};add:=func(id string){seen[id]++}
 for _,h:=range s.Hands{for _,id:=range h{add(id)}}
 for _,id:=range s.Stock{add(id)};for _,id:=range s.Discard{add(id)}
 for _,m:=range s.Melds{for _,c:=range m.Cards{add(c.ID)}}
 if len(seen)!=len(expected){t.Fatalf("seed=%d revision=%d physical inventory size %d",seed,s.Revision,len(seen))}
 for id,n:=range seen{if !expected[id]||n!=1{t.Fatalf("seed=%d revision=%d card=%s count=%d",seed,s.Revision,id,n)}}
 if e:=ru.AssertConservation(s);e!=nil{t.Fatalf("seed=%d revision=%d authority conservation: %v",seed,s.Revision,e)}
}
func rum10Settlement(t *testing.T,before,after ru.State,seed int){
 t.Helper()
 if after.Settlement==nil{t.Fatalf("seed=%d missing settlement",seed)}
 st:=after.Settlement;values:=make([]int,after.PlayerCount);awards:=make([]int,after.PlayerCount)
 for seat,h:=range after.Hands{for _,id:=range h{n:=rum10Value(id);if n<0{t.Fatalf("seed=%d invalid card %s",seed,id)};values[seat]+=n}}
 switch st.Reason{
 case "out":
  if st.Winner==nil||before.Turn==nil||*st.Winner!=*before.Turn||len(after.Hands[*st.Winner])!=0{t.Fatalf("seed=%d invalid winner",seed)}
  winner:=*st.Winner;for seat,v:=range values{if seat!=winner{awards[winner]+=v}}
  if st.Rummy!=before.RummyEligibleThisTurn{t.Fatalf("seed=%d rummy eligibility mismatch",seed)}
  if st.Rummy{awards[winner]*=2}
 case "blocked":
  if st.Winner!=nil||st.Rummy{t.Fatalf("seed=%d blocked winner",seed)}
 default:t.Fatalf("seed=%d unexpected settlement %s",seed,st.Reason)
 }
 if !reflect.DeepEqual(st.HandValues,values)||!reflect.DeepEqual(st.Awards,awards){t.Fatalf("seed=%d scoring mismatch got=%+v expected=%v %v",seed,st,values,awards)}
 for i,n:=range awards{if after.Scores[i]!=before.Scores[i]+n{t.Fatalf("seed=%d cumulative score mismatch",seed)}}
 if len(after.SettlementHistory)!=len(before.SettlementHistory)+1{t.Fatalf("seed=%d duplicate settlement",seed)}
}
type rum10Bucket struct{Matches,Commands,Hands,Blocked,Rummy,MaxCommands,MaxLedger,MaxStateBytes int; MaxDecisionMicros int64}
func TestRUM10Endurance(t *testing.T){
 if os.Getenv("RUM10_SHARD")==""{t.Skip("explicit endurance shard only")}; shard,e:=strconv.Atoi(os.Getenv("RUM10_SHARD"));if e!=nil||shard<0||shard>=10{t.Fatal("explicit RUM10_SHARD 0..9 required")}
 out:=os.Getenv("RUM10_EVIDENCE");if out==""{t.Fatal("RUM10_EVIDENCE required")}
 levels:=[]string{"easy","medium","hard"};variants:=[]string{"classic","joker"}
 counts:=map[string]*rum10Bucket{};total:=0;began:=time.Now()
 for seed:=shard*1000;seed<(shard+1)*1000;seed++{
  n:=2+(seed/2)%3;variant:=variants[seed%2];level:=levels[(seed/6)%3]
  key:=fmt.Sprintf("%s/%d/%s",variant,n,level);b:=counts[key];if b==nil{b=&rum10Bucket{};counts[key]=b}
  random:=rand.New(rand.NewSource(int64(seed)+42010001))
  shuffle:=func(cards []string)([]string,error){d:=append([]string(nil),cards...);random.Shuffle(len(d),func(i,j int){d[i],d[j]=d[j],d[i]});return d,nil}
  id:=fmt.Sprintf("rum10-%05d",seed);avatars:=[]string{};for i:=0;i<n;i++{avatars=append(avatars,fmt.Sprintf("avatar-%02d",i+1))}
  cfg:=ru.Config{Kind:"hands",Limit:1}
  // A small deterministic subset additionally exercises every multi-hand and
  // points target without replacing any of the 10,000 actual completed matches.
  if seed%250==0{switch (seed/250)%6{case 0:cfg.Limit=3;case 1:cfg.Limit=5;case 2:cfg.Limit=10;case 3:cfg=ru.Config{Kind:"points",Limit:100};case 4:cfg=ru.Config{Kind:"points",Limit:250};case 5:cfg=ru.Config{Kind:"points",Limit:500}}}
  a,e:=ru.NewForTest(ru.Settings{MatchID:id,Variant:variant,Mode:"local",PlayerCount:n,Config:cfg,Avatars:avatars},shuffle);if e!=nil{t.Fatal(seed,e)}
  deck,_:=shuffle(ru.DeckFor(variant));expected:=map[string]bool{};for _,s:=range []string{"clubs","diamonds","hearts","spades"}{for _,r:=range []string{"a","2","3","4","5","6","7","8","9","10","j","q","k"}{expected[s+"-"+r]=true}}
  if variant=="joker"{expected["joker-red"]=true;expected["joker-black"]=true}
  apply:=func(s ru.State,actor *int,kind string,payload any)ru.State{
   raw,e:=json.Marshal(payload);if e!=nil{t.Fatal(e)}
   next,e:=a.Apply(actor,ru.Envelope{Version:ru.Version,MatchID:id,CommandID:fmt.Sprintf("c-%d",s.Revision+1),ExpectedRevision:s.Revision,Type:kind,Payload:raw},0)
   if e!=nil{t.Fatalf("seed=%d variant=%s players=%d level=%s rev=%d action=%s payload=%s error=%v",seed,variant,n,level,s.Revision,kind,raw,e)}
   after:=a.PrivateState();if after.Revision!=s.Revision+1||next.Revision!=after.Revision||len(after.CommandLedger)!=int(after.Revision){t.Fatalf("seed=%d command ledger/revision invariant",seed)}
   rum10Cards(t,after,expected,seed);b.Commands++
   if len(after.CommandLedger)>b.MaxLedger{b.MaxLedger=len(after.CommandLedger)}
   if len(after.SettlementHistory)>len(s.SettlementHistory){rum10Settlement(t,s,after,seed);b.Hands++;if after.Settlement.Reason=="blocked"{b.Blocked++};if after.Settlement.Rummy{b.Rummy++}}
   return after
  }
  s:=apply(a.PrivateState(),nil,"START",map[string]any{"deck":deck,"dealer":seed%n})
  // Each hand is bounded by 200 turns and at most 54 physical cards in melds;
  // this bound is deliberately larger than the legal maximum, including draws.
  for s.Status!="complete"{
   if s.Revision>60000||s.HandNumber>100{t.Fatalf("seed=%d finite match bound exceeded rev=%d hand=%d",seed,s.Revision,s.HandNumber)}
   if s.Status=="hand_complete"{d,_:=shuffle(ru.DeckFor(variant));s=apply(s,nil,"NEXT_HAND",map[string]any{"deck":d});continue}
   if s.Status!="active"||s.Turn==nil{t.Fatalf("seed=%d unexpected status %s",seed,s.Status)}
   actor:=*s.Turn;v,e:=ru.SeatProjection(s,actor);if e!=nil{t.Fatal(seed,e)}
   for _,field:=range []string{"stock","hands","discard","commandLedger","playedBefore"}{if _,ok:=v[field];ok{t.Fatalf("seed=%d private field %s",seed,field)}}
   if v["revealedHands"]!=nil&&!reflect.ValueOf(v["revealedHands"]).IsNil(){t.Fatalf("seed=%d active reveal",seed)}
   start:=time.Now();action,e:=rummyComputer(v,level);elapsed:=time.Since(start).Microseconds();if elapsed>b.MaxDecisionMicros{b.MaxDecisionMicros=elapsed}
   if e!=nil||action==nil{t.Fatalf("seed=%d revision=%d AI failure %v",seed,s.Revision,e)}
   kind,ok:=action["type"].(string);if !ok{t.Fatal("missing action type")}
   p:=map[string]any{};for k,v:=range action{if k!="type"{p[k]=v}}
   s=apply(s,&actor,kind,p)
  }
  if s.Settlement==nil||s.Turn!=nil||len(s.SettlementHistory)!=s.HandNumber{t.Fatalf("seed=%d terminal state invalid",seed)}
  max:=0;for _,v:=range s.Scores{if v>max{max=v}};winners:=[]int{};for i,v:=range s.Scores{if v==max{winners=append(winners,i)}}
  if !reflect.DeepEqual(winners,s.MatchWinners){t.Fatalf("seed=%d match ranking",seed)}
  if cfg.Kind=="hands"&&s.HandNumber!=cfg.Limit||cfg.Kind=="points"&&max<cfg.Limit&&s.HandNumber!=100{t.Fatalf("seed=%d premature completion",seed)}
  if int(s.Revision)>b.MaxCommands{b.MaxCommands=int(s.Revision)}
  raw,_:=json.Marshal(s);if len(raw)>64*1024*1024||b.MaxDecisionMicros>3000000{t.Fatalf("seed=%d resource budget exceeded",seed)};if len(raw)>b.MaxStateBytes{b.MaxStateBytes=len(raw)}
  b.Matches++;total++
  if total%100==0{t.Logf("RUM10 shard=%d completed=%d elapsed=%s",shard,total,time.Since(began))}
 }
 if total!=1000||len(counts)!=18{t.Fatal("incomplete coverage",total,len(counts))}
 report:=map[string]any{"shard":shard,"startSeed":shard*1000,"endSeedExclusive":(shard+1)*1000,"completed":total,"buckets":counts,"elapsedMs":time.Since(began).Milliseconds(),"engine":"Go authoritative engine and server AI","invariantFailures":0,"scoringFailures":0,"seedOffset":42010001}
 raw,_:=json.MarshalIndent(report,"","  ");if e=os.WriteFile(out+"/endurance.json",append(raw,'\n'),0644);e!=nil{t.Fatal(e)}
 t.Log("RUM10 ENDURANCE PASS",string(raw))
}
