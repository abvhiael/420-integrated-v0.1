package social

import (
 "encoding/json"
 "encoding/hex"
 "fmt"
 "sort"
 "reflect"
)
const RollinStonedGameID="rollin-stoned"
var rsCategories=[]string{"ones","twos","threes","fours","fives","sixes","three-kind","four-kind","full-house","small-straight","large-straight","chance","rollin-stoned"}
func rsColumns(v string)int{return map[string]int{"classic":1,"double":2,"triple":3,"deluxe":6}[v]}
type rsRules struct{}
type rsColumn struct{Cells [13]*int `json:"cells"`;Repeats int `json:"repeats"`}
type rsState struct{Revision int `json:"revision"`;Rolls int `json:"rolls"`;Dice [5]int `json:"dice"`;Held [5]bool `json:"held"`;Cards [][]rsColumn `json:"cards"`}
type rsMove struct{Type string `json:"type"`;Revision int `json:"revision"`;Index *int `json:"index,omitempty"`;Held *bool `json:"held,omitempty"`;Column *int `json:"column,omitempty"`;Category string `json:"category,omitempty"`}
type rsOption struct{Column int `json:"column"`;Category string `json:"category"`;Score int `json:"score"`;RepeatBonus int `json:"repeatBonus"`}
type rsRank struct{Seat int `json:"seat"`;Total int64 `json:"total"`;Rank int `json:"rank"`}
func NewRollinStonedRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(rsRules{})}
func(rsRules)Definition()RuleDefinition{return RuleDefinition{RollinStonedGameID,"v1","RS-1 frozen scoring: 13 categories, three rolls, column-local repeat and joker, upper bonus 35 at 63, column multipliers 1 through 6, deterministic server-only dice."}}
func(rsRules)MaxReplayActions()int{return 8192}
func(rsRules)DefaultVariant(n int)(string,error){if n<2||n>4{return "",ErrInvalid};return "classic",nil}
func(rsRules)VariantForSeats(r ClassicRoom,s []ClassicSeat)(string,error){v:=r.Format;if v==""{v="classic"};if rsColumns(v)==0||len(s)<2||len(s)>4{return "",ErrInvalid};return v,nil}
func(rsRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){return rsRules{}.InitialVariant(seed,n,"classic",b)}
func(rsRules)InitialVariant(seed [32]byte,n int,v string,b *RuleBudget)(RuleFrame,error){
 if n<2||n>4||rsColumns(v)==0{return RuleFrame{},ErrInvalid};if e:=b.Charge(1);e!=nil{return RuleFrame{},e}
 s:=rsState{Cards:make([][]rsColumn,n)};for i:=range s.Cards{s.Cards[i]=make([]rsColumn,rsColumns(v))}
 return rsFrame(RuleFrame{SeatCount:n,Variant:v,Seed:hex.EncodeToString(seed[:]),Turn:0,Round:1},s)
}
func rsRaw(d [5]int,i int)int{var c [6]int;sum,max:=0,0;for _,v:=range d{if v<1||v>6{return 0};c[v-1]++;sum+=v;if c[v-1]>max{max=c[v-1]}}
 if i<6{return c[i]*(i+1)};switch i{case 6:if max>=3{return sum};case 7:if max>=4{return sum};case 8:a,b:=false,false;for _,n:=range c{a=a||n==3;b=b||n==2};if a&&b{return 25};case 9,10:length:=4;if i==10{length=5};for j:=0;j<=6-length;j++{ok:=true;for k:=j;k<j+length;k++{ok=ok&&c[k]>0};if ok{return 30+10*(i-9)}};case 11:return sum;case 12:if max==5{return 50}};return 0}
func rsFull(cols []rsColumn)bool{for _,c:=range cols{for _,v:=range c.Cells{if v==nil{return false}}};return true}
func rsFilled(cols []rsColumn)int{n:=0;for _,c:=range cols{for _,v:=range c.Cells{if v!=nil{n++}}};return n}
func rsTotal(c rsColumn)int{upper,total:=0,0;for i,v:=range c.Cells{if v!=nil{total+=*v;if i<6{upper+=*v}}};if upper>=63{total+=35};return total+100*c.Repeats}
func rsOptions(s rsState,seat int)[]rsOption{out:=[]rsOption{};if s.Rolls==0{return out};face:=s.Dice[0];five:=rsRaw(s.Dice,12)==50;bonusUnlocked:=true;for _,c:=range s.Cards[seat]{bonusUnlocked=bonusUnlocked&&c.Cells[12]!=nil};for col,c:=range s.Cards[seat]{repeat:=five&&c.Cells[12]!=nil&&*c.Cells[12]==50;lower:=false;for i:=6;i<13;i++{lower=lower||c.Cells[i]==nil};for i,v:=range c.Cells{if v!=nil{continue};if repeat&&c.Cells[face-1]==nil&&i!=face-1{continue};if repeat&&c.Cells[face-1]!=nil&&lower&&i<6{continue};score:=rsRaw(s.Dice,i);bonus:=0;if repeat{if bonusUnlocked{bonus=100};if c.Cells[face-1]!=nil&&!lower{score=0}else if i>=8&&i<=10{score=map[int]int{8:25,9:30,10:40}[i]}};out=append(out,rsOption{col,rsCategories[i],score,bonus})}};return out}
func rsFrame(f RuleFrame,s rsState)(RuleFrame,error){f.Scores=make([]int64,len(s.Cards));all:=true;for i,c:=range s.Cards{all=all&&rsFull(c);for j,x:=range c{f.Scores[i]+=int64(rsTotal(x)*(j+1))}};f.Terminal=all;f.Phase="active";f.Winner=nil;if all{f.Phase="finished";f.Turn=-1;rank:=rsStandings(f.Scores);if len(rank)>1&&rank[0].Total>rank[1].Total{w:=rank[0].Seat;f.Winner=&w}};var e error;f.Data,e=json.Marshal(s);return f,e}
func rsStandings(scores []int64)[]rsRank{r:=make([]rsRank,len(scores));for i,v:=range scores{r[i]=rsRank{i,v,1}};sort.SliceStable(r,func(i,j int)bool{return r[i].Total>r[j].Total});for i:=range r{if i>0{r[i].Rank=r[i-1].Rank;if r[i].Total<r[i-1].Total{r[i].Rank=i+1}}};return r}
func rsDecode(f RuleFrame)(rsState,error){var s rsState;if !strictRuleJSON(f.Data,&s)||rsColumns(f.Variant)==0||len(s.Cards)!=f.SeatCount||f.SeatCount<2||f.SeatCount>4||s.Revision<0||s.Revision>8192||s.Rolls<0||s.Rolls>3{return s,ErrInvalid};for _,d:=range s.Dice{if s.Rolls==0&&d!=0||s.Rolls>0&&(d<1||d>6){return s,ErrInvalid}};for _,h:=range s.Held{if s.Rolls==0&&h{return s,ErrInvalid}};min,max:=1000,0;for _,cols:=range s.Cards{if len(cols)!=rsColumns(f.Variant){return s,ErrInvalid};n:=rsFilled(cols);if n<min{min=n};if n>max{max=n};for _,c:=range cols{if c.Repeats<0||c.Repeats>12||c.Repeats>0&&(c.Cells[12]==nil||*c.Cells[12]!=50){return s,ErrInvalid};for i,v:=range c.Cells{if v==nil{continue};if *v<0||*v>50{return s,ErrInvalid};if i<6&&(*v>5*(i+1)||*v%(i+1)!=0){return s,ErrInvalid};if (i==6||i==7||i==11)&&*v>30{return s,ErrInvalid};if i>=8&&i<=10&&*v!=0&&*v!=map[int]int{8:25,9:30,10:40}[i]{return s,ErrInvalid};if i==12&&*v!=0&&*v!=50{return s,ErrInvalid}}}};if max-min>1||f.Round!=min+1{return s,ErrInvalid};derived,e:=rsFrame(f,s);if e!=nil||!reflect.DeepEqual(derived.Scores,f.Scores)||derived.Terminal!=f.Terminal||derived.Phase!=f.Phase||!reflect.DeepEqual(derived.Winner,f.Winner)||derived.Turn!=f.Turn{return s,ErrInvalid};if !f.Terminal&&(f.Turn<0||f.Turn>=len(s.Cards)||rsFull(s.Cards[f.Turn])||rsFilled(s.Cards[f.Turn])!=min){return s,ErrInvalid};return s,nil}
func(rsRules)Validate(f RuleFrame)error{_,e:=rsDecode(f);return e}
func rsLegal(f RuleFrame,s rsState,seat int)[]rsMove{out:=[]rsMove{};if f.Terminal||seat!=f.Turn{return out};unheld:=false;for _,h:=range s.Held{unheld=unheld||!h};if s.Rolls<3&&unheld{out=append(out,rsMove{Type:"roll",Revision:s.Revision})};if s.Rolls>0&&s.Rolls<3{for i,h:=range s.Held{idx,held:=i,!h;out=append(out,rsMove{Type:"hold",Revision:s.Revision,Index:&idx,Held:&held})}};for _,o:=range rsOptions(s,seat){col:=o.Column;out=append(out,rsMove{Type:"score",Revision:s.Revision,Column:&col,Category:o.Category})};return out}
func(rsRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){if e:=b.Charge(1);e!=nil{return nil,e};s,e:=rsDecode(f);if e!=nil{return nil,e};out:=[]json.RawMessage{};for _,m:=range rsLegal(f,s,seat){r,_:=json.Marshal(m);out=append(out,r)};return out,nil}
func(rsRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){if e:=b.Charge(1);e!=nil{return f,e};s,e:=rsDecode(f);if e!=nil{return f,e};var m rsMove;if !strictRuleJSON(raw,&m){return f,ErrInvalid};ok:=false;for _,a:=range rsLegal(f,s,seat){if reflect.DeepEqual(a,m){ok=true;break}};if !ok{return f,ErrInvalid};switch m.Type{case "roll":var seed [32]byte;decoded,e:=hex.DecodeString(f.Seed);if e!=nil||len(decoded)!=32{return f,ErrInvalid};copy(seed[:],decoded);rng:=RuleRandom{Seed:seed,Domain:fmt.Sprintf("rollin-stoned-v1-%d",s.Revision)};for i,h:=range s.Held{if !h{v,e:=rng.Intn(6);if e!=nil{return f,e};s.Dice[i]=int(v)+1}};s.Rolls++
 case "hold":s.Held[*m.Index]=*m.Held
 case "score":for _,o:=range rsOptions(s,seat){if o.Column==*m.Column&&o.Category==m.Category{c:=&s.Cards[seat][o.Column];for i,k:=range rsCategories{if k==o.Category{v:=o.Score;c.Cells[i]=&v;break}};c.Repeats+=o.RepeatBonus/100;break}};s.Rolls=0;s.Dice=[5]int{};s.Held=[5]bool{};f.Turn=(seat+1)%f.SeatCount;if f.Turn==0{f.Round++}
 };s.Revision++;return rsFrame(f,s)}
func(rsRules)View(f RuleFrame,seat int)(json.RawMessage,error){s,e:=rsDecode(f);if e!=nil||seat<0||seat>=f.SeatCount{return nil,ErrInvalid};return json.Marshal(map[string]any{"seat":seat,"variant":f.Variant,"players":f.SeatCount,"revision":s.Revision,"round":f.Round,"phase":f.Phase,"turn":f.Turn,"rolls":s.Rolls,"dice":s.Dice,"held":s.Held,"cards":s.Cards,"scores":f.Scores,"standings":rsStandings(f.Scores),"winner":f.Winner})}
