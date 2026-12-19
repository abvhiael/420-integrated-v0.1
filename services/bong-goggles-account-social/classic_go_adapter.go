package social
import("encoding/json";"encoding/base64";"encoding/binary";"reflect";"strconv")
type goRules struct{}
const goAdapterLimit=4096
func NewGoRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(goRules{})}
func(goRules)Definition()RuleDefinition{return RuleDefinition{"go","v1",GoRulesSpecification}}
func(goRules)MaxReplayActions()int{return goAdapterLimit}
type goPacked struct{Journal string `json:"journal"`}
var goActionNames=[]string{"place","pass","resign","dead","seki","accept","resume","noresult"}
func goPack(h []GoAction)(string,error){if len(h)>goAdapterLimit{return "",ErrInvalid};b:=make([]byte,2*len(h));for i,a:=range h{kind:=-1;for j,t:=range goActionNames{if t==a.Type{kind=j}};if kind<0||a.Actor<1||a.Actor>2||a.Elapsed!=nil{return "",ErrInvalid};p:=0;if a.Point!=nil{if !goPointValid(*a.Point){return "",ErrInvalid};p=*a.Point+1};if (kind==0||kind==3||kind==4)!=(p>0){return "",ErrInvalid};binary.BigEndian.PutUint16(b[i*2:],uint16(p|(kind<<9)|((a.Actor-1)<<12)))};return base64.StdEncoding.EncodeToString(b),nil}
func goUnpack(j string)([]GoAction,error){if len(j)>10924{return nil,ErrInvalid};b,e:=base64.StdEncoding.Strict().DecodeString(j);if e!=nil||len(b)%2!=0||len(b)/2>goAdapterLimit{return nil,ErrInvalid};out:=[]GoAction{};for i:=0;i<len(b);i+=2{v:=int(binary.BigEndian.Uint16(b[i:]));if v>>13!=0{return nil,ErrInvalid};k,p:=(v>>9)&7,v&511;a:=GoAction{Type:goActionNames[k],Actor:1+((v>>12)&1)};if p>0{x:=p-1;a.Point=&x};out=append(out,a)};canon,e:=goPack(out);if e!=nil||canon!=j{return nil,ErrInvalid};return out,nil}
func goAdapterFrame(f RuleFrame,s GoState)(RuleFrame,error){j,e:=goPack(s.History);if e!=nil{return f,e};f.Data,_=json.Marshal(goPacked{j});f.Round=1;f.SeatCount=2;f.Phase=s.Phase;f.Turn=s.Turn-1;f.Terminal=s.Phase=="finished";f.Winner=nil;if f.Terminal&&s.Winner>0{x:=s.Winner-1;f.Winner=&x};f.Scores=[]int64{int64(s.Scores[0]),int64(s.Scores[1])};return f,nil}
func goAdapterDecode(f RuleFrame)(GoState,error){var p goPacked;if f.SeatCount!=2||!strictRuleJSON(f.Data,&p){return GoState{},ErrInvalid};h,e:=goUnpack(p.Journal);if e!=nil{return GoState{},e};handicap,e:=goVariant(f.Variant);if e!=nil{return GoState{},e};komi:=13;if handicap>0{komi=1};s,e:=ReplayGo(handicap,komi,0,h);if e!=nil{return s,e};d,e:=goAdapterFrame(f,s);if e!=nil||d.Phase!=f.Phase||d.Turn!=f.Turn||d.Terminal!=f.Terminal||d.Round!=f.Round||!reflect.DeepEqual(d.Winner,f.Winner)||!reflect.DeepEqual(d.Scores,f.Scores){return s,ErrInvalid};return s,nil}
func(g goRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){return g.InitialVariant(seed,n,"",b)}
func(goRules)InitialVariant(seed [32]byte,n int,v string,b *RuleBudget)(RuleFrame,error){if n!=2{return RuleFrame{},ErrInvalid};if e:=b.Charge(1);e!=nil{return RuleFrame{},e};handicap,e:=goVariant(v);if e!=nil{return RuleFrame{},e};komi:=13;if handicap>0{komi=1};s,e:=NewGoState(handicap,komi,0);if e!=nil{return RuleFrame{},e};return goAdapterFrame(RuleFrame{Variant:v},s)}
func(goRules)Validate(f RuleFrame)error{_,e:=goAdapterDecode(f);return e}
type goSubmitted struct{Type string `json:"type"`;Point *int `json:"point,omitempty"`}
func goAdapterAction(seat int,raw json.RawMessage)(GoAction,error){var m goSubmitted;if seat<0||seat>1||!strictRuleJSON(raw,&m){return GoAction{},ErrInvalid};a:=GoAction{Type:m.Type,Actor:seat+1,Point:m.Point};if _,e:=goPack([]GoAction{a});e!=nil{return a,e};return a,nil}
func(goRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){s,e:=goAdapterDecode(f);if e!=nil{return f,e};if e=b.Charge(1+len(s.History));e!=nil{return f,e};a,e:=goAdapterAction(seat,raw);if e!=nil{return f,e};if e=goTransition(&s,a);e!=nil{return f,e};return goAdapterFrame(f,s)}
func(g goRules)ValidateSubmitted(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)error{_,e:=g.Step(f,seat,raw,b);return e}
func(goRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){s,e:=goAdapterDecode(f);if e!=nil{return nil,e};if e=b.Charge(1+len(s.History));e!=nil{return nil,e};out:=[]json.RawMessage{};if s.Phase=="finished"||seat<0||seat>1{return out,nil};add:=func(t string,p *int){raw,_:=json.Marshal(goSubmitted{t,p});out=append(out,raw)};add("resign",nil);switch s.Phase{case "active":if seat+1==s.Turn{add("pass",nil);for p,v:=range s.Board{if v==0&&p!=s.Ko{copy:=s;if goPlace(&copy,p)==nil{x:=p;add("place",&x)}}}};case "scoring":add("accept",nil);add("resume",nil);for p,v:=range s.Board{if v!=0{g,_:=goGroup(s.Board,p);if g[0]==p{x:=p;add("dead",&x);add("seki",&x)}}};case "cycle":add("noresult",nil);add("resume",nil)};return out,nil}
func(goRules)View(f RuleFrame,seat int)(json.RawMessage,error){s,e:=goAdapterDecode(f);if e!=nil{return nil,e};return json.Marshal(map[string]any{"board":s.Board,"turn":s.Turn,"phase":s.Phase,"captures":s.Captures,"ko":s.Ko,"passes":s.Passes,"dead":s.Dead,"seki":s.Seki,"accepted":s.Accepted,"winner":s.Winner,"reason":s.Reason,"scores":s.Scores,"komi":s.Komi,"handicap":s.Handicap,"revision":len(s.History)})}
var _ RuleModule=goRules{}

func goVariant(v string)(int,error){if v==""{return 0,nil};for n:=2;n<=9;n++{if v=="handicap-"+strconv.Itoa(n){return n,nil}};return 0,ErrInvalid}
func(goRules)DefaultVariant(n int)(string,error){if n!=2{return "",ErrInvalid};return "",nil}
func(goRules)VariantForSeats(room ClassicRoom,seats []ClassicSeat)(string,error){if len(seats)!=2{return "",ErrInvalid};_,e:=goVariant(room.Format);return room.Format,e}
func isClassicGo(rule ClassicRule)bool{a,ok:=rule.(*RulesAdapter);return ok&&isCanonicalGoModule(a.module)}
