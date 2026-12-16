package social
import("encoding/json";"crypto/sha256";"encoding/binary")
type gfBot struct{level string}
func NewGoFishBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:gfBot{"easy"},Medium:gfBot{"medium"},Hard:gfBot{"hard"}}}
func(p gfBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0{return nil,ErrInvalid}
 var v struct{Seat,Revision,PondCount int;Hand []string;Sizes []int;Books [][]string}
 if json.Unmarshal(raw,&v)!=nil||v.Seat<0||v.Seat>=len(v.Sizes)||len(v.Sizes)<2||len(v.Sizes)>4{return nil,ErrInvalid}
 if e:=b.Charge(len(legal)*8);e!=nil{return nil,e}
 h:=sha256.Sum256(raw);offset:=int(binary.BigEndian.Uint32(h[:4])%uint32(len(legal)))
 if level=="easy"{return legal[offset],nil}
 counts:=map[string]int{};for _,c:=range v.Hand{counts[gfRank(c)]++}
 best,score:=-1,-1
 for k:=0;k<len(legal);k++{i:=(offset+k)%len(legal);var m gfMove;if !strictRuleJSON(legal[i],&m){return nil,ErrInvalid};if m.Type=="next-game"{return legal[i],nil};if m.Target==nil||*m.Target<0||*m.Target>=len(v.Sizes)||*m.Target==v.Seat||counts[m.Rank]==0{return nil,ErrInvalid};n:=counts[m.Rank]*64;if level=="hard"{n+=v.Sizes[*m.Target]*2;if counts[m.Rank]==3{n+=128};if v.PondCount==0{n+=len(v.Books[*m.Target])}};if n>score{best,score=i,n}}
 if best<0{return nil,ErrUnavailable};return legal[best],nil
}
