package social

import (
 "encoding/json"
 "strings"
)

// CK-2.1: English draughts, with Black in the upper three rows.
// Seat 0 Black, seat 1 Red. Each action is one diagonal step or jump.
// Draw policy: mutual agreement, threefold repetition or 80 consecutive
// completed half-turns without a capture or movement of an uncrowned man.
// The latter two conditions are evaluated only at completed turn boundaries.
const checkersQuietLimit = 80
const checkersSpec = "english-draughts@1.1.0;black-seat-0-first-top;red-seat-1-bottom;forward-men;short-kings;mandatory-capture;same-piece-continuation;free-capture-choice;crowning-ends-turn;immobility-loss;resignation-either-seat;mutual-draw-offer-on-final-step;threefold;80-king-quiet-halfturns"

type checkersRules struct{}
type checkersData struct {
 Board [64]string `json:"board"`
 Continuation int `json:"continuation"`
 Revision int64 `json:"revision"`
 Quiet int `json:"quiet"`
 History []string `json:"history"`
 DrawOffer int `json:"drawOffer"`
 Reason string `json:"reason"`
}
type checkersMove struct {
 Type string `json:"type"`
 From *int `json:"from,omitempty"`
 To *int `json:"to,omitempty"`
}
func (checkersRules) Definition()RuleDefinition{return RuleDefinition{GameID:"checkers",Version:CheckersRulesVersion,Specification:checkersSpec}}
func NewCheckersRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(checkersRules{})}
func (checkersRules) MaxReplayActions()int{return 8192}
func (checkersRules) ValidateSeats(r ClassicRoom,seats []ClassicSeat)error{
 if r.GameID!="checkers"||r.SeatCount!=2||len(seats)!=2{return ErrInvalid}
 for i,s:=range seats{if s.Index!=i||s.Team!=i{return ErrInvalid}}
 return nil
}
func ckOwner(p string)int{switch p{case "b","B":return 0;case "r","R":return 1};return -1}
func ckColor(seat int)string{if seat==0{return "black"};return "red"}
func ckMan(p string)bool{return p=="b"||p=="r"}
func ckDark(i int)bool{return i>=0&&i<64&&(i/8+i%8)%2==1}
func ckKey(d checkersData,turn int)string{
 // Exactly 32 dark-square symbols plus side to move, lossless.
 var s strings.Builder
 for i,p:=range d.Board{if ckDark(i){if p==""{s.WriteByte('.')}else{s.WriteString(p)}}}
 s.WriteByte(byte('0'+turn));return s.String()
}
func ckMoves(d checkersData,seat int,capture bool)[]checkersMove{
 out:=[]checkersMove{}
 for i,p:=range d.Board{
  if ckOwner(p)!=seat||(d.Continuation>=0&&d.Continuation!=i){continue}
  for _,dr:=range []int{-1,1}{
   if ckMan(p)&&((seat==0&&dr<0)||(seat==1&&dr>0)){continue}
   for _,dc:=range []int{-1,1}{
    r,c:=i/8,i%8
    if capture{
     mr,mc:=r+dr,c+dc
     if mr<0||mr>=8||mc<0||mc>=8||ckOwner(d.Board[mr*8+mc])!=1-seat{continue}
     r+=2*dr;c+=2*dc
    }else{r+=dr;c+=dc}
    if r<0||r>=8||c<0||c>=8||d.Board[r*8+c]!=""{continue}
    from,to:=i,r*8+c
    out=append(out,checkersMove{Type:"move",From:&from,To:&to})
   }
  }
 }
 return out
}
func ckBoardMoves(d checkersData,seat int)[]checkersMove{
 jumps:=ckMoves(d,seat,true)
 if len(jumps)>0||d.Continuation>=0{return jumps}
 return ckMoves(d,seat,false)
}
func ckDecode(f RuleFrame)(checkersData,error){
 var d checkersData
 var fields map[string]json.RawMessage
 if !strictRuleJSON(f.Data,&d)||json.Unmarshal(f.Data,&fields)!=nil||len(fields)!=7{return d,ErrInvalid}
 for _,k:=range []string{"board","continuation","revision","quiet","history","drawOffer","reason"}{if v,ok:=fields[k];!ok||string(v)=="null"{return d,ErrInvalid}}
 var cells []json.RawMessage
 if json.Unmarshal(fields["board"],&cells)!=nil||len(cells)!=64{return d,ErrInvalid}
 for _,v:=range cells{if string(v)=="null"{return d,ErrInvalid}}
 return d,nil
}
func ckEncode(f RuleFrame,d checkersData)(RuleFrame,error){var e error;f.Data,e=json.Marshal(d);return f,e}
func (checkersRules) Initial(_ [32]byte,count int,b *RuleBudget)(RuleFrame,error){
 if count!=2{return RuleFrame{},ErrInvalid}
 if e:=b.Charge(64);e!=nil{return RuleFrame{},e}
 d:=checkersData{Continuation:-1,DrawOffer:-1}
 for i:=range d.Board{if ckDark(i){if i<24{d.Board[i]="b"}else if i>=40{d.Board[i]="r"}}}
 d.History=[]string{ckKey(d,0)}
 return ckEncode(RuleFrame{SeatCount:2,Round:1,Phase:"play",Turn:0,Scores:[]int64{0,0}},d)
}
func ckEndsTurn(d checkersData,seat int,m checkersMove)bool{
 from,to:=*m.From,*m.To
 if from/8-to/8!=2&&to/8-from/8!=2{return true}
 piece:=d.Board[from]
 if ckMan(piece)&&((seat==0&&to/8==7)||(seat==1&&to/8==0)){return true}
 d.Board[from]="";d.Board[to]=piece
 d.Board[((from/8+to/8)/2)*8+(from%8+to%8)/2]=""
 d.Continuation=to
 return len(ckMoves(d,seat,true))==0
}
func ckLegal(d checkersData,seat int)[]checkersMove{
 moves:=ckBoardMoves(d,seat)
 if len(moves)>0{
  if d.Continuation<0&&d.DrawOffer==1-seat{moves=append(moves,checkersMove{Type:"accept-draw"})}
  // Offer is attached to a completed move, rather than consuming a turn.
  for _,m:=range moves{if m.Type=="move"&&ckEndsTurn(d,seat,m){m.Type="move-offer-draw";moves=append(moves,m)}}
 }
 return append(moves,checkersMove{Type:"resign"})
}
func (checkersRules) Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(128);e!=nil{return nil,e}
 if f.Terminal||f.Turn!=seat||seat<0||seat>1{return nil,ErrForbidden}
 d,e:=ckDecode(f);if e!=nil{return nil,e}
 out:=[]json.RawMessage{}
 for _,m:=range ckLegal(d,seat){raw,e:=json.Marshal(m);if e!=nil{return nil,e};out=append(out,raw)}
 return out,nil
}
func ckEqual(a,b checkersMove)bool{
 if a.Type!=b.Type{return false}
 if a.From==nil||a.To==nil||b.From==nil||b.To==nil{return a.From==nil&&a.To==nil&&b.From==nil&&b.To==nil}
 return *a.From==*b.From&&*a.To==*b.To
}
func ckFinish(f *RuleFrame,d *checkersData,winner *int,reason string){
 f.Terminal=true;f.Turn=-1;f.Phase="finished";f.Winner=winner
 d.Continuation=-1;d.DrawOffer=-1;d.Reason=reason
 if winner!=nil{f.Scores[*winner]=1}
}
func ckRepetitions(history []string,key string)int{n:=0;for _,x:=range history{if x==key{n++}};return n}
func (checkersRules) Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(256);e!=nil{return f,e}
 if f.Terminal||seat<0||seat>1{return f,ErrForbidden}
 d,e:=ckDecode(f);if e!=nil{return f,e}
 var m checkersMove
 if !strictRuleJSON(raw,&m){return f,ErrInvalid}
 var fields map[string]json.RawMessage
 if json.Unmarshal(raw,&fields)!=nil{return f,ErrInvalid}
 if m.Type=="accept-draw"||m.Type=="resign"{if len(fields)!=1{return f,ErrInvalid}}else if len(fields)!=3||m.From==nil||m.To==nil{return f,ErrInvalid}
 if m.Type=="resign"{d.Revision++;winner:=1-seat;ckFinish(&f,&d,&winner,"resignation");return ckEncode(f,d)}
 if f.Turn!=seat{return f,ErrForbidden}
 allowed:=false
 for _,legal:=range ckLegal(d,seat){if ckEqual(m,legal){allowed=true;break}}
 if !allowed{return f,ErrInvalid}
 d.Revision++
 if m.Type=="accept-draw"{ckFinish(&f,&d,nil,"agreement");return ckEncode(f,d)}
 from,to:=*m.From,*m.To
 piece:=d.Board[from];man:=ckMan(piece)
 capture:=from/8-to/8==2||to/8-from/8==2
 d.Board[from]="";d.Board[to]=piece
 if capture{d.Board[((from/8+to/8)/2)*8+(from%8+to%8)/2]=""}
 promoted:=man&&((seat==0&&to/8==7)||(seat==1&&to/8==0))
 if promoted{d.Board[to]=strings.ToUpper(piece)}
 // A capture or man move is irreversible for repetition purposes.
 if capture||man{d.Quiet=0;d.History=[]string{}}
 d.DrawOffer=-1
 if capture&&!promoted{
  d.Continuation=to
  if len(ckMoves(d,seat,true))>0{return ckEncode(f,d)}
 }
 d.Continuation=-1
 f.Turn=1-seat
 f.Round++
 if !capture&&!man{d.Quiet++}
 key:=ckKey(d,f.Turn);d.History=append(d.History,key)
 if len(ckBoardMoves(d,f.Turn))==0{winner:=seat;ckFinish(&f,&d,&winner,"no-legal-moves")
 }else if ckRepetitions(d.History,key)>=3{ckFinish(&f,&d,nil,"threefold")
 }else if d.Quiet>=checkersQuietLimit{ckFinish(&f,&d,nil,"quiet-limit")
 }else if m.Type=="move-offer-draw"{d.DrawOffer=seat}
 return ckEncode(f,d)
}
func (checkersRules) Validate(f RuleFrame)error{
 d,e:=ckDecode(f);if e!=nil{return e}
 if f.SeatCount!=2||f.Round<1||len(f.Scores)!=2||d.Revision<0||d.Revision>8192||int64(f.Round)>d.Revision+1||
 d.Quiet<0||d.Quiet>checkersQuietLimit||d.Continuation< -1||d.Continuation>63||d.DrawOffer< -1||d.DrawOffer>1||
 len(d.History)>checkersQuietLimit+1||d.History==nil{return ErrInvalid}
 counts:=[2]int{}
 for i,p:=range d.Board{
  if p==""{continue};owner:=ckOwner(p)
  if owner<0||!ckDark(i)||(p=="b"&&i/8==7)||(p=="r"&&i/8==0){return ErrInvalid}
  counts[owner]++
 }
 if counts[0]>12||counts[1]>12{return ErrInvalid}
 for _,key:=range d.History{
  if len(key)!=33||(key[32]!='0'&&key[32]!='1'){return ErrInvalid}
  for _,p:=range key[:32]{if !strings.ContainsRune(".brBR",p){return ErrInvalid}}
 }
 if f.Terminal{
  if f.Phase!="finished"||f.Turn!=-1||d.Continuation!=-1||d.DrawOffer!=-1{return ErrInvalid}
  switch d.Reason{
  case "resignation":
   if f.Winner==nil||*f.Winner<0||*f.Winner>1||f.Scores[*f.Winner]!=1||f.Scores[1-*f.Winner]!=0||counts[0]==0||counts[1]==0{return ErrInvalid}
  case "no-legal-moves":
   if f.Winner==nil||*f.Winner<0||*f.Winner>1||len(ckBoardMoves(d,1-*f.Winner))!=0||counts[*f.Winner]==0||f.Scores[*f.Winner]!=1||f.Scores[1-*f.Winner]!=0{return ErrInvalid}
  case "agreement","threefold","quiet-limit":
   if f.Winner!=nil||f.Scores[0]!=0||f.Scores[1]!=0||counts[0]==0||counts[1]==0||len(d.History)==0{return ErrInvalid}
   key:=d.History[len(d.History)-1];turn:=int(key[32]-'0')
   if key!=ckKey(d,turn)||len(ckBoardMoves(d,turn))==0{return ErrInvalid}
   if d.Reason=="threefold"&&ckRepetitions(d.History,key)<3||d.Reason=="quiet-limit"&&d.Quiet!=checkersQuietLimit{return ErrInvalid}
  default:return ErrInvalid
  }
 }else{
  if f.Phase!="play"||f.Turn<0||f.Turn>1||f.Winner!=nil||f.Scores[0]!=0||f.Scores[1]!=0||d.Reason!=""||counts[0]==0||counts[1]==0||d.Quiet>=checkersQuietLimit||len(ckBoardMoves(d,f.Turn))==0{return ErrInvalid}
  if d.Continuation>=0{
   if ckOwner(d.Board[d.Continuation])!=f.Turn||len(ckMoves(d,f.Turn,true))==0||d.Quiet!=0||len(d.History)!=0||d.DrawOffer!=-1{return ErrInvalid}
  }else{
   key:=ckKey(d,f.Turn)
   if len(d.History)!=d.Quiet+1||d.History[len(d.History)-1]!=key||ckRepetitions(d.History,key)>=3||d.DrawOffer==f.Turn{return ErrInvalid}
  }
 }
 return nil
}
func (checkersRules) View(f RuleFrame,seat int)(json.RawMessage,error){
 if seat<0||seat>1{return nil,ErrForbidden}
 d,e:=ckDecode(f);if e!=nil{return nil,e}
 p:=CheckersProjection{Schema:CheckersStateProtocol,GameID:"checkers",RulesVersion:CheckersRulesVersion,Variant:CheckersVariant,Revision:d.Revision,Board:d.Board[:],Phase:"active"}
 if f.Terminal{p.Phase="finished";if f.Winner!=nil{c:=ckColor(*f.Winner);p.Winner=&c}
 }else{c:=ckColor(f.Turn);p.Turn=&c;if d.Continuation>=0{i:=d.Continuation;p.Continuation=&i}}
 raw,e:=json.Marshal(p);if e!=nil{return nil,e}
 if _,e=DecodeCheckersProjection(raw);e!=nil{return nil,e}
 return raw,nil
}
var _ RuleModule=checkersRules{}

// Non-turn commands are restricted to resignation; the adapter independently
// checks exact canonical action membership before invoking Step.
func (checkersRules) NonTurnLegal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(1);e!=nil{return nil,e}
 if f.Terminal||seat<0||seat>1||seat==f.Turn{return nil,ErrForbidden}
 return []json.RawMessage{json.RawMessage(`{"type":"resign"}`)},nil
}
