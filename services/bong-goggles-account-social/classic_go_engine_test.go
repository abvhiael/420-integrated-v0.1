package social
import("testing";"encoding/json";"os";"fmt";"reflect")
func TestGO3Parity(t *testing.T){var f struct{Cases []struct{Name string;Handicap,Komi,Clock int;Actions []GoAction;Captures []int;Phase string;Winner *int}};b,e:=os.ReadFile("../../docs/games/classics/GO-3-fixtures.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&f);e!=nil{t.Fatal(e)};states:=[]json.RawMessage{};for _,c:=range f.Cases{s,e:=ReplayGo(c.Handicap,c.Komi,c.Clock,c.Actions);if e!=nil||!reflect.DeepEqual(s.Captures,c.Captures)||s.Phase!=c.Phase||(c.Winner!=nil&&s.Winner!=*c.Winner){t.Fatalf("%s: %v %+v",c.Name,e,s)};raw,e:=CanonicalGo(s);if e!=nil{t.Fatal(e)};states=append(states,raw)};out,_:=json.Marshal(map[string]any{"hash":GoRulesHash(),"states":states});fmt.Println("GO3-PARITY "+string(out))}

func TestGO3ConfirmationKoPass(t *testing.T){p:=func(x int)*int{return &x};a:=[]GoAction{{Type:"place",Actor:1,Point:p(19)},{Type:"place",Actor:2,Point:p(0)},{Type:"place",Actor:1,Point:p(100)},{Type:"place",Actor:2,Point:p(2)},{Type:"place",Actor:1,Point:p(101)},{Type:"place",Actor:2,Point:p(20)},{Type:"pass",Actor:1},{Type:"pass",Actor:2},{Type:"confirm-start",Actor:2},{Type:"confirm-place",Actor:1,Point:p(1)}};s,e:=ReplayGo(0,13,0,a);if e!=nil{t.Fatal(e)};if _,e=ApplyGo(s,GoAction{Type:"confirm-place",Actor:2,Point:p(0)});e==nil{t.Fatal("immediate recapture")};s,e=ApplyGo(s,GoAction{Type:"confirm-pass",Actor:2});if e!=nil{t.Fatal(e)};s,e=ApplyGo(s,GoAction{Type:"confirm-pass",Actor:1});if e!=nil{t.Fatal(e)};if _,e=ApplyGo(s,GoAction{Type:"confirm-place",Actor:2,Point:p(0)});e==nil{t.Fatal("ordinary pass cleared ko")};s,e=ApplyGo(s,GoAction{Type:"confirm-ko-pass",Actor:2,Point:p(0)});if e!=nil{t.Fatal(e)};s,e=ApplyGo(s,GoAction{Type:"confirm-pass",Actor:1});if e!=nil{t.Fatal(e)};s,e=ApplyGo(s,GoAction{Type:"confirm-place",Actor:2,Point:p(0)});if e!=nil||s.Board[0]!=2||s.Board[1]!=0||s.Captures[0]!=0||s.Captures[1]!=0{t.Fatal("confirmation changed actual board",e)}}

func TestGO3MaximumLegalHistory(t *testing.T){
 h:=[]GoAction{{Type:"pass",Actor:1},{Type:"pass",Actor:2},{Type:"confirm-start",Actor:1}}
 for len(h)<goAdapterLimit{actor:=2;if (len(h)-3)%2==1{actor=1};h=append(h,GoAction{Type:"confirm-pass",Actor:actor})}
 s,e:=ReplayGo(0,13,0,h);if e!=nil||len(s.History)!=goAdapterLimit||s.Phase!="confirmation"{t.Fatal("legal history",e)}
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)};frame,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 frame,e=goAdapterFrame(frame,s);if e!=nil{t.Fatal(e)};raw,e=a.encode(frame);if e!=nil{t.Fatal(e)}
 decoded,e:=goAdapterDecode(frame);if e!=nil||!reflect.DeepEqual(s,decoded){t.Fatal("packed legal replay",e)}
 if _,e=ApplyGo(s,GoAction{Type:"confirm-end",Actor:1});e==nil{t.Fatal("history overflow accepted")}
}
