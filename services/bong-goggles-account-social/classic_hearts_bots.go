package social
import("encoding/json";"crypto/sha256";"encoding/binary")
type hrBot struct{level string}
func NewHeartsBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:hrBot{"easy"},Medium:hrBot{"medium"},Hard:hrBot{"hard"}}}
func(p hrBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0||len(legal)>286{return nil,ErrInvalid}
 var v struct{Seat int;Hand []string;Trick []hrCard;Broken bool}
 if json.Unmarshal(raw,&v)!=nil||v.Seat<0||v.Seat>3{return nil,ErrInvalid}
 if e:=b.Charge(len(legal)*3);e!=nil{return nil,e}
 h:=sha256.Sum256(raw);offset:=int(binary.BigEndian.Uint32(h[:4])%uint32(len(legal)));if level=="easy"{return legal[offset],nil}
 // The adapter has already canonicalized, deduplicated and validated every candidate twice.
 // Decode the trusted legal list once per candidate; final membership is still checked by the adapter.
 best,score:=-1,-100000
 for k:=0;k<len(legal);k++{i:=(offset+k)%len(legal);var m hrMove;if json.Unmarshal(legal[i],&m)!=nil{return nil,ErrInvalid};n:=0
 switch m.Type{case "next-round":return legal[i],nil
 case "pass":for _,c:=range m.Cards{n+=hrRank(c)+int(hrPenalty(c))*10;if hrSuit(c)=="spades"&&hrRank(c)>=12{n+=30}}
 case "play":n=-hrRank(m.Card);if len(v.Trick)>0{lead:=hrSuit(v.Trick[0].Card);high:=0;for _,c:=range v.Trick{if hrSuit(c.Card)==lead&&hrRank(c.Card)>high{high=hrRank(c.Card)}};if hrSuit(m.Card)!=lead{n=100+int(hrPenalty(m.Card))*20+hrRank(m.Card)}else if hrRank(m.Card)<high{n=50+hrRank(m.Card)};if level=="hard"&&n<0{for _,c:=range v.Trick{n-=int(hrPenalty(c.Card))*8}}}
 default:return nil,ErrInvalid};if n>score{best,score=i,n}}
 if best<0{return nil,ErrUnavailable};return legal[best],nil
}
