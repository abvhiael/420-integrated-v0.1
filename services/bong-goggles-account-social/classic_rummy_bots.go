package social
import("encoding/json";"strings";"strconv";"math";ru "github.com/420integrated/420-integrated/packages/rummy")
func rummyCardValue(id string)int{if strings.HasPrefix(id,"joker-"){return 25};p:=strings.Split(id,"-");if len(p)!=2{return 0};switch p[1]{case "a":return 1;case "j","q","k":return 10};n,_:=strconv.Atoi(p[1]);return n}
func rummyRank(id string)int{p:=strings.Split(id,"-");if len(p)!=2{return 0};switch p[1]{case "a":return 1;case "j":return 11;case "q":return 12;case "k":return 13};n,_:=strconv.Atoi(p[1]);return n}
func rummyRelated(a,b string)bool{if a==b||strings.HasPrefix(a,"joker-")||strings.HasPrefix(b,"joker-"){return false};x,y:=rummyRank(a),rummyRank(b);return x==y||strings.Split(a,"-")[0]==strings.Split(b,"-")[0]&&math.Abs(float64(x-y))<=2}
// Only the seat projection crosses this policy boundary. No stock or opponent hand.
func rummyComputer(view map[string]any,level string)(ru.Action,error){
 var v struct{Hand []string; LegalActions []ru.Action; Phase string; DiscardTop string; Seat int; HandCounts []int; Melds []struct{Cards []ru.Card; Kind string}}
 if json.Unmarshal(rummyJSON(view),&v)!=nil||len(v.LegalActions)==0{return nil,ErrUnavailable}
 if v.Phase=="draw"{var stock,discard ru.Action;for _,a:=range v.LegalActions{if a["type"]=="DRAW_STOCK"{stock=a}else if a["type"]=="DRAW_DISCARD"{discard=a}};if stock==nil{return discard,nil};if discard==nil{return stock,nil};n:=0;for _,id:=range v.Hand{if rummyRelated(id,v.DiscardTop){n++}};threshold:=2;if level=="hard"{threshold=1};if strings.HasPrefix(v.DiscardTop,"joker-")||n>=threshold{return discard,nil};return stock,nil}
 var best ru.Action;score:=-1e9
 for _,a:=range v.LegalActions{var cards []ru.Card;if a["cards"]!=nil{if json.Unmarshal(rummyJSON(a["cards"]),&cards)!=nil{return nil,ErrUnavailable}};if len(cards)==len(v.Hand)||len(v.Hand)==1&&a["type"]=="DISCARD"{return a,nil};value:=0.0
 if len(cards)>0{value=100+float64(len(cards))*12;for _,c:=range cards{value+=float64(rummyCardValue(c.ID))*.2;if c.As!=nil&&level=="hard"{value-=3}}}else{id,ok:=a["cardId"].(string);if !ok{return nil,ErrUnavailable};value=float64(rummyCardValue(id));if strings.HasPrefix(id,"joker-"){value-=40};for _,other:=range v.Hand{if rummyRelated(id,other){if level=="easy"{value-=1}else{value-=3}}};if level=="hard"{for _,m:=range v.Melds{for _,c:=range m.Cards{r:=c.ID;if c.As!=nil{r=*c.As};if rummyRelated(id,r){value-=1.5}}};for i,n:=range v.HandCounts{if i!=v.Seat&&n<=3{for _,other:=range v.Hand{if rummyRelated(id,other){value+=.4}}}}}}
 if value>score{best=a;score=value}}
 if best==nil{return nil,ErrUnavailable};return best,nil
}
