package social

import (
 "crypto/sha256"
 "encoding/json"
 tb "github.com/420integrated/420-integrated/packages/tarabish"
)
type tarabishBot struct{level string}
func NewTarabishBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:tarabishBot{"easy"},Medium:tarabishBot{"medium"},Hard:tarabishBot{"hard"}}}
type tbBotProjection struct {
 ActiveSeat *int `json:"activeSeat"`
 Phase string `json:"phase"`
 Trump *string `json:"trump"`
 OwnCards []string `json:"ownCards"`
 CurrentTrick []tb.Play `json:"currentTrick"`
}
func (p tarabishBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0{return nil,ErrInvalid}
 if e:=b.Charge(64+len(legal)*4);e!=nil{return nil,e}
 var fields map[string]json.RawMessage
 if json.Unmarshal(raw,&fields)!=nil{return nil,ErrInvalid}
 for _,k:=range []string{"seed","packets","hands","claims","captured"}{if _,ok:=fields[k];ok{return nil,ErrInvalid}}
 var v tbBotProjection;if json.Unmarshal(raw,&v)!=nil{return nil,ErrInvalid}
 h:=sha256.Sum256(raw)
 best,bestScore:=0,-100000
 for i,option:=range legal{
  var m tarabishMove;if !strictRuleJSON(option,&m){return nil,ErrInvalid}
  score:=0
  switch m.Type{
  case "advance_trick","advance_hand":return option,nil
  case "pass":score=32;if level=="easy"{score=48}
  case "call":
   for _,c:=range v.OwnCards{if len(c)>0&&c[:1]==m.Suit{score+=5+tb.Points(c,m.Suit)}}
  case "play":
   if v.Trump==nil||v.ActiveSeat==nil{return nil,ErrInvalid}
   tr:=*v.Trump;seat:=*v.ActiveSeat;power:=tb.Rank(m.Card,tr)
   score=-tb.Points(m.Card,tr)-power
   if len(v.CurrentTrick)>0{
    cards:=[]string{};for _,x:=range v.CurrentTrick{cards=append(cards,x.Card)}
    winner:=v.CurrentTrick[tb.WinnerOffset(cards,tr)].Seat
    cards=append(cards,m.Card);wins:=tb.WinnerOffset(cards,tr)==len(cards)-1
    if wins&&winner%2!=seat%2{score+=50};if !wins&&winner%2==seat%2{score+=30+2*tb.Points(m.Card,tr)}
   }else if level=="hard"&&len(m.Card)>0&&m.Card[:1]==tr{score+=12}
   if m.AnnounceRun!=nil&&*m.AnnounceRun{score+=60}
   if m.Runs!=nil{score+=50}
   if m.Bella!=nil&&*m.Bella{score+=60}
  default:return nil,ErrInvalid
  }
  if level=="easy"{score+=int(h[i%32]%18)}else if level=="medium"{score+=int(h[i%32]%4)}
  if score>bestScore{best,bestScore=i,score}
 }
 return legal[best],nil
}
