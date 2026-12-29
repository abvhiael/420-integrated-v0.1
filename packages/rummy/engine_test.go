package rummy
import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "os"
 "testing"
 "fmt"
 "path/filepath"
)
func equal(t *testing.T,a,b any){t.Helper();if canonical(a)!=canonical(b){t.Fatalf("got %s want %s",canonical(a),canonical(b))}}
func decode[T any](t *testing.T,b []byte)T{t.Helper();var out T;if e:=json.Unmarshal(b,&out);e!=nil{t.Fatal(e)};return out}
func reverse(a []string)([]string,error){b:=cp(a);for i,j:=0,len(b)-1;i<j;i,j=i+1,j-1{b[i],b[j]=b[j],b[i]};return b,nil}
func result[T any](v T,e error)any{if e!=nil{return e.Error()};return v}
type fixture struct{ID,Op string;Input,Expected json.RawMessage}
func TestFrozenFixtures(t *testing.T){b,e:=os.ReadFile("../../docs/games/classics/rummy/v1/fixtures.json");if e!=nil{t.Fatal(e)};fs:=decode[struct{Cases []fixture}](t,b).Cases;if len(fs)!=81{t.Fatal(len(fs))};for _,f:=range fs{t.Run(f.ID,func(t *testing.T){var got any;switch f.Op{
 case"deal":i:=decode[struct{Variant string;Players,Dealer int;Deck []string}](t,f.Input);got=result(Deal(i.Variant,i.Players,i.Dealer,i.Deck))
 case"meld":i:=decode[struct{Variant,Kind string;Cards []Card}](t,f.Input);got=ValidMeld(i.Variant,i.Kind,i.Cards)
 case"layoff":i:=decode[struct{Variant,Kind string;Existing,Result []Card}](t,f.Input);got=ValidLayoff(i.Variant,i.Kind,i.Existing,i.Result)
 case"score":i:=decode[struct{Hands [][]string;Eligible bool;Reason string;Winner *int}](t,f.Input);got=Score(i.Hands,i.Eligible,i.Reason,i.Winner)
 case"match":i:=decode[struct{Config Config;Hand int;Scores []int}](t,f.Input);got=Match(i.Config,i.Hand,i.Scores)
 case"draw":i:=decode[struct{Stock,Discard,Permutation []string;Recycles int;Source string}](t,f.Input);got=result(DrawCards(i.Stock,i.Discard,i.Recycles,i.Source,func(_ []string)([]string,error){return i.Permutation,nil}))
 case"discard":i:=decode[struct{Hand []string;DrawnDiscard *string;CardID string}](t,f.Input);got=result(DiscardCard(i.Hand,i.DrawnDiscard,i.CardID))
 case"rotate":i:=decode[struct{Dealer,Players int}](t,f.Input);got=Rotate(i.Dealer,i.Players)
 case"expiry":i:=decode[struct{Now int64;Deadline *int64;Grace []*int64}](t,f.Input);got=Expiry(i.Now,i.Deadline,i.Grace)
 case"guard":got=Guard(decode[GuardInput](t,f.Input))
 case"projection":i:=decode[struct{State;Viewer int}](t,f.Input);got=ProjectSubset(i.State,i.Viewer)
 case"block":i:=decode[struct{TurnsCompleted,StockCount,DiscardCount,Recycles int}](t,f.Input);got=Blocked(i.TurnsCompleted,i.StockCount,i.DiscardCount,i.Recycles)
 case"rummy":i:=decode[struct{PlayedBeforeAtTurnStart,Empty bool}](t,f.Input);got=GoingRummy(i.PlayedBeforeAtTurnStart,i.Empty)
 default:t.Fatal(f.Op)}
 equal(t,got,decode[any](t,f.Expected))})}}
func hash(v any)string{sum:=sha256.Sum256([]byte(canonical(v)));return hex.EncodeToString(sum[:])}
type traceStep struct{Actor *int;Envelope Envelope;NowMs int64;Error *string;Receipt *Receipt;Digest string}
type trace struct{Settings Settings;Steps []traceStep;FinalDigest,FinalStatus string;Scores []int;Recycles,HandNumber int}
func TestSharedParity(t *testing.T){path:=os.Getenv("RUMMY_PARITY_OUTPUT");if path==""{t.Fatal("RUMMY_PARITY_OUTPUT must point to generated shared command traces")};b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};data:=decode[struct{Version string;Traces []trace}](t,b);if data.Version!=Version||len(data.Traces)!=33{t.Fatal("trace count/version")};commands:=0;for _,tr:=range data.Traces{t.Run(tr.Settings.MatchID,func(t *testing.T){a,e:=NewForTest(tr.Settings,reverse);if e!=nil{t.Fatal(e)};for i,step:=range tr.Steps{commands++;before:=a.PrivateState();got,e:=a.Apply(step.Actor,step.Envelope,step.NowMs);var code *string;var receipt *Receipt;if e!=nil{code=ptr(e.Error())}else{receipt=&got};if canonical(code)!=canonical(step.Error)||canonical(receipt)!=canonical(step.Receipt){t.Fatalf("step %d %s: got %v %s want %v %s",i,step.Envelope.Type,e,canonical(receipt),value(step.Error,""),canonical(step.Receipt))};s:=a.PrivateState();if e:=AssertConservation(s);e!=nil{t.Fatal(e)};if code!=nil&&s.Revision==before.Revision{equal(t,s,before)};pub:=a.PublicState();seats:=[]map[string]any{};for j:=0;j<s.PlayerCount;j++{p,e:=a.SeatState(j);if e!=nil{t.Fatal(e)};seats=append(seats,p);equal(t,p["hand"],s.Hands[j]);if s.Turn==nil||*s.Turn!=j{equal(t,p["legalActions"],[]Action{})}};for _,p:=range append([]map[string]any{pub},seats...){for _,k:=range []string{"stock","hands","discard","commandLedger","disconnectedUntil","playedBefore","rummyEligibleThisTurn"}{if _,ok:=p[k];ok{t.Fatal("private field",k)}}};digest:=hash(map[string]any{"state":s,"public":pub,"seats":seats});if digest!=step.Digest{t.Fatalf("step %d %s digest mismatch: %s != %s; state %s",i,step.Envelope.Type,digest,step.Digest,canonical(s))}};s:=a.PrivateState();equal(t,hash(s),tr.FinalDigest);equal(t,s.Status,tr.FinalStatus);equal(t,s.Scores,tr.Scores);equal(t,s.Recycles,tr.Recycles);equal(t,s.HandNumber,tr.HandNumber);transcript,e:=PrivateTranscript(s);if e!=nil{t.Fatal(e)};r,e:=Replay(transcript);if e!=nil{t.Fatal(e)};equal(t,r.PrivateState(),s)})};t.Logf("PARITY: %d shared scenarios, %d commands, all state/projection/receipt digests matched",len(data.Traces),commands)}
func TestSecureShuffleAndHostReplay(t *testing.T){for _,v:=range []string{"classic","joker"}{for i:=0;i<16;i++{d:=DeckFor(v);s,e:=SecureShuffle(d);if e!=nil||!Permutation(d,s){t.Fatal(e)}}};a,e:=New(Settings{"secure","classic","online",2,Config{"hands",1},[]string{"avatar-01","avatar-02"}});if e!=nil{t.Fatal(e)};r,e:=a.Start("start",100);if e!=nil{t.Fatal(e)};rr,e:=a.Start("start",101);if e!=nil{t.Fatal(e)};equal(t,r,rr);s:=a.PrivateState();tr,e:=PrivateTranscript(s);if e!=nil{t.Fatal(e)};re,e:=Replay(tr);if e!=nil{t.Fatal(e)};equal(t,re.PrivateState(),s)}
func TestProfileIdentity(t *testing.T){b,e:=os.ReadFile(filepath.Join("..","..","docs","games","classics","rummy","v1","profile.json"));if e!=nil{t.Fatal(e)};if string(b)!=string(profileBytes){t.Fatal("embedded profile differs from immutable v1")};if _,e:=DecodeEnvelope([]byte(fmt.Sprintf("{\"version\":\"%s\",\"matchId\":\"x\",\"commandId\":\"x\",\"expectedRevision\":0,\"type\":\"DRAW_STOCK\",\"payload\":{},\"seat\":0}",Version)));e==nil{t.Fatal("unknown envelope field accepted")}}

func TestReplayContinuesSecureRecycle(t *testing.T){
 settings:=Settings{"cold-recycle","classic","local",2,Config{"hands",1},[]string{"avatar-01","avatar-02"}}
 a,e:=New(settings);if e!=nil{t.Fatal(e)}
 var serial int
 step:=func(actor *int,kind string,p map[string]any){serial++;s:=a.PrivateState();_,e:=a.Apply(actor,Envelope{Version,s.MatchID,fmt.Sprintf("recycle-%d",serial),s.Revision,kind,marshal(p)},0);if e!=nil{t.Fatal(kind,e)}}
 step(nil,"START",map[string]any{"deck":DeckFor("classic"),"dealer":1})
 for len(a.PrivateState().Stock)>0{seat:=*a.PrivateState().Turn;step(&seat,"DRAW_STOCK",map[string]any{});s:=a.PrivateState();step(&seat,"DISCARD",map[string]any{"cardId":s.Hands[seat][0]})}
 s:=a.PrivateState();tr,e:=PrivateTranscript(s);if e!=nil{t.Fatal(e)};a,e=Replay(tr);if e!=nil{t.Fatal(e)};equal(t,a.PrivateState(),s);seat:=*s.Turn;step(&seat,"DRAW_STOCK",map[string]any{});after:=a.PrivateState();if after.Recycles!=1{t.Fatal("cold recycle not performed")};if e=AssertConservation(after);e!=nil{t.Fatal(e)};tr,e=PrivateTranscript(after);if e!=nil{t.Fatal(e)};cold,e:=Replay(tr);if e!=nil{t.Fatal(e)};equal(t,cold.PrivateState(),after)
}
