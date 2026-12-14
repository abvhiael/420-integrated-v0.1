package social
import("encoding/json";"time")
type rsBot struct{level string}
func NewRollinStonedBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:rsBot{"easy"},Medium:rsBot{"medium"},Hard:rsBot{"hard"}}}
func(p rsBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0{return nil,ErrInvalid};var v struct{Seat int;Rolls int;Dice [5]int;Held [5]bool;Cards [][]rsColumn};if json.Unmarshal(raw,&v)!=nil||v.Seat<0||v.Seat>=len(v.Cards){return nil,ErrInvalid};if e:=b.Charge(len(legal)*4);e!=nil{return nil,e}
 s:=rsState{Rolls:v.Rolls,Dice:v.Dice,Held:v.Held,Cards:v.Cards};best:=-1;value:=-1;roll:=-1;hold:=-1
 var counts [7]int;for _,d:=range v.Dice{if d>=1&&d<=6{counts[d]++}};face:=1;for i:=2;i<=6;i++{if counts[i]>counts[face]||counts[i]==counts[face]&&level!="easy"{face=i}}
 for i,r:=range legal{var m rsMove;if !strictRuleJSON(r,&m){return nil,ErrInvalid};switch m.Type{case "roll":roll=i;case "hold":if *m.Held==(v.Dice[*m.Index]==face){hold=i};case "score":for _,o:=range rsOptions(s,v.Seat){if o.Column==*m.Column&&o.Category==m.Category{n:=o.Score+o.RepeatBonus;if level!="easy"{n*=o.Column+1};if level=="hard"&&o.Category==rsCategories[face-1]{n+=counts[face]*2};if n>value{best=i;value=n}}}}}
 if v.Rolls==0&&roll>=0{return legal[roll],nil};threshold:=20;if level=="medium"{threshold=35};if level=="hard"{threshold=45};if best>=0&&(v.Rolls==3||value>=threshold||counts[face]==5){return legal[best],nil};if hold>=0{return legal[hold],nil};if roll>=0{return legal[roll],nil};if best>=0{return legal[best],nil};return nil,ErrUnavailable
}
func RollinStonedBotDelay()time.Duration{return 1500*time.Millisecond}
