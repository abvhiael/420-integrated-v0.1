package social
import (
 ca "github.com/420integrated/420-integrated/packages/canasta"
)
// The policy receives only the actor projection and legal witnesses, never hidden zones.
func canastaComputer(s *ca.State,seat int,difficulty string)(ca.Command,error){
 p,e:=ca.Project(s,seat);if e!=nil{return ca.Command{},ErrUnavailable}
 return canastaChoose(p,ca.LegalMoves(s,seat),seat,s.Version,difficulty)
}
func canastaChoose(p map[string]any,moves []ca.Command,seat,version int,difficulty string)(ca.Command,error){
 hand,ok:=p["handCards"].([]string);if !ok{return ca.Command{},ErrUnavailable};cards:=map[string]ca.Card{};for _,c:=range ca.Deck(){cards[c.ID]=c}
 vals:=func(id string)int{switch cards[id].Rank{case "joker":return 50;case "a","2":return 20;case "8","9","10","j","q","k":return 10;default:return 5}}
 best:=-100000;var chosen ca.Command
 for _,c:=range moves{score:=0;switch c.Type{case "next","respond","out":score=10000;if c.Type=="respond"{yes:=true;c.Accept=&yes};case "capture":score=300+p["discardCount"].(int)*4;case "meld":score=50;for _,m:=range c.Melds{score+=len(m.Cards)*6;for _,id:=range m.Cards{if difficulty!="easy"&&(cards[id].Rank=="2"||cards[id].Rank=="joker"){score-=12}}};case "draw":score=200;case "ask":score=10;case "discard":for _,id:=range hand{v:=vals(id);r:=cards[id].Rank;if r=="2"||r=="joker"{v-=50};if r=="3"{v+=20};if difficulty!="easy"{for _,other:=range hand{if other!=id&&cards[other].Rank==r{v-=8}}};if difficulty=="hard"{for _,group:=range p["melds"].([][]ca.Meld){for _,m:=range group{if m.Rank==r{v-=15}}}};if v>best{best=v;chosen=ca.Command{Type:"discard",Seat:seat,Version:version,Card:id}}};continue;default:continue};if score>best{best=score;chosen=c}}
 if chosen.Type==""{return chosen,ErrUnavailable};return chosen,nil
}
