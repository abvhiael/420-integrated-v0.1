package social
import("crypto/rand";"math/big";"fmt")
type bacCard struct {Rank string `json:"rank"`; Suit string `json:"suit"`; Copy int `json:"copy"`}
type bacResult struct {PlayerTotal int `json:"playerTotal"`; BankerTotal int `json:"bankerTotal"`; Outcome string `json:"outcome"`; Natural bool `json:"natural"`; CardsDealt int `json:"cardsDealt"`}
type bacRound struct {Player []bacCard `json:"player"`; Banker []bacCard `json:"banker"`; Result bacResult `json:"result"`}
var bacRanks=[]string{"A","2","3","4","5","6","7","8","9","10","J","Q","K"}
func bacValue(c bacCard)int{for i,r:=range bacRanks{if r==c.Rank{if i<9{return i+1};return 0}};return -1}
func bacTotal(cards []bacCard)int{v:=0;for _,c:=range cards{v+=bacValue(c)};return v%10}
func bacDeal(cards []bacCard)(bacRound,int,error){
 var out bacRound
 if len(cards)<4{return out,0,ErrInvalid}
 for _,c:=range cards[:min(6,len(cards))]{if bacValue(c)<0{return out,0,ErrInvalid}}
 out.Player=[]bacCard{cards[0],cards[2]};out.Banker=[]bacCard{cards[1],cards[3]}
 n:=4;p,b:=bacTotal(out.Player),bacTotal(out.Banker);natural:=p>=8||b>=8
 if !natural{third:=-1;if p<=5{if n>=len(cards){return out,0,ErrInvalid};third=bacValue(cards[n]);out.Player=append(out.Player,cards[n]);n++}
 matrix:=[]string{"1111111111","1111111111","1111111111","1111111101","0011111100","0000111100","0000001100","0000000000"}
 if (third<0&&b<=5)||(third>=0&&b<8&&matrix[b][third]=='1'){if n>=len(cards){return out,0,ErrInvalid};out.Banker=append(out.Banker,cards[n]);n++}}
 p,b=bacTotal(out.Player),bacTotal(out.Banker);o:="TIE";if p>b{o="PLAYER"}else if b>p{o="BANKER"}
 out.Result=bacResult{p,b,o,natural,n};return out,n,nil
}
func bacNewShoe()([]bacCard,int,error){
 d:=make([]bacCard,0,416);for i:=0;i<8;i++{for _,s:=range []string{"C","D","H","S"}{for _,r:=range bacRanks{d=append(d,bacCard{r,s,i})}}}
 for i:=len(d)-1;i>0;i--{j,e:=rand.Int(rand.Reader,big.NewInt(int64(i+1)));if e!=nil{return nil,0,e};k:=int(j.Int64());d[i],d[k]=d[k],d[i]}
 b:=bacValue(d[0]);if b==0{b=10};return d,b+1,nil
}
func bacCredit(balance,stake int64,selection,outcome string)(int64,error){
 if balance<0||balance>9000000000000||stake<0||stake%100!=0||stake>balance{return 0,ErrInvalid}
 if stake==0{return balance,nil};if selection!="PLAYER"&&selection!="BANKER"&&selection!="TIE"{return 0,ErrInvalid}
 if selection==outcome{switch selection{case "PLAYER":balance+=stake;case "BANKER":balance+=stake*19/20;case "TIE":balance+=stake*8}}else if outcome!="TIE"||selection=="TIE"{balance-=stake}
 if balance>9000000000000{return 0,fmt.Errorf("balance limit: %w",ErrConflict)};return balance,nil
}
