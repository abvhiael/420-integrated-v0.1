package potopoly

import (
 "errors"
 "fmt"
)

const maxMoney=9007199254740991
var denominations=[6]int{500,100,25,10,5,1}
func Denominations()[6]int{return denominations}
func validMatchID(id string)bool{if len(id)<1||len(id)>64{return false};for _,c:=range id{if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='_'||c=='-'){return false}};return true}
type JackpotEntry struct {
 ID string `json:"id"`
 Seq int `json:"seq"`
 Origin int `json:"origin"`
 Actor int `json:"actor"`
 Reason string `json:"reason"`
 Source int `json:"source"`
 Amount int `json:"amount"`
 Due int `json:"due"`
 WriteOff int `json:"writeOff"`
 Balance int `json:"balance"`
 Bills [6]int `json:"bills"`
 Status string `json:"status"`
}
func BillCounts(amount int)([6]int,error){var counts [6]int;if !between(amount,0,maxMoney){return counts,errors.New("AMOUNT")};for i,n:=range denominations{counts[i]=amount/n;amount%=n};return counts,nil}
func billValue(counts [6]int)int{sum:=0;for i,n:=range counts{if n<0||n>(maxMoney-sum)/denominations[i]{return -1};sum+=n*denominations[i]};return sum}
func entryID(s *State,origin int,reason string,source int)string{return fmt.Sprintf("%s:%d:%s:%d",s.MatchID,origin,reason,source)}
func makeDebt(s *State,from,to,amount int,resume string,move int,override string)Debt{
 d:=Debt{Amount:amount,From:from,To:to,Resume:resume,Move:move};if to==Pot{d.Origin=s.Seq+1
 if override=="bail"||move>0{d.Reason="bail";d.Source=rules.Lockup}else if resume=="cards"{d.Reason="high-risk";d.Source=s.LastCard}else{d.Source=s.Players[from].Position;d.Reason="tax";if d.Source==2{d.Reason="licensing"}}};return d
}
func validCause(reason string,source,due int)bool{
 if !between(due,1,1000000)||!between(source,0,64){return false}
 if reason=="bail"{return source==rules.Lockup&&due==rules.Bail}
 if reason=="tax"||reason=="licensing"{return source<len(rules.Board)&&rules.Board[source].Kind=="tax"&&(source==2)==(reason=="licensing")&&rules.Board[source].Fee==due}
 if reason!="high-risk"||source<33{return false};c:=cards[source-1]
 switch c.Effect{case "pay":return due==c.Amount;case "pay-property":return due%c.Amount==0&&due<=23*c.Amount;case "pay-development":for complexes:=0;complexes<=23;complexes++{rest:=due-complexes*c.Complex;if rest>=0&&rest%c.Amount==0&&rest/c.Amount<=3*(23-complexes){return true}}};return false
}
func hasEntry(s *State,id string)bool{for _,e:=range s.Ledger{if e.ID==id{return true}};return false}
func settleTransfer(s *State,d Debt,paid int,insolvent bool){
 must(between(paid,0,d.Amount)&&((paid<d.Amount)==insolvent),"LEDGER");cash(s,d.From,paid)
 if d.To!=Pot{credit(s,d.To,paid);return}
 must(validCause(d.Reason,d.Source,d.Amount)&&between(d.Origin,1,s.Seq+1)&&paid<=maxMoney-s.Pot,"LEDGER")
 bills,_:=BillCounts(paid);id:=entryID(s,d.Origin,d.Reason,d.Source);must(!hasEntry(s,id),"LEDGER")
 s.Pot+=paid;for i,n:=range bills{s.PotBills[i]+=n};status:="paid";if insolvent{status="bankrupt"}
 s.Ledger=append(s.Ledger,JackpotEntry{ID:id,Seq:s.Seq+1,Origin:d.Origin,Actor:d.From,Reason:d.Reason,Source:d.Source,Amount:paid,Due:d.Amount,WriteOff:d.Amount-paid,Balance:s.Pot,Bills:bills,Status:status})
}
func collectJackpot(s *State){
 i:=s.Turn;p:=&s.Players[i];amount,origin:=s.Pot,s.Seq+1;id:=entryID(s,origin,"chill",rules.Start)
 must(p.Position==rules.Start&&amount<=maxMoney-p.Cash&&!hasEntry(s,id),"LEDGER")
 p.Cash+=amount;s.Ledger=append(s.Ledger,JackpotEntry{ID:id,Seq:origin,Origin:origin,Actor:i,Reason:"chill",Source:rules.Start,Amount:amount,Due:amount,Balance:0,Bills:s.PotBills,Status:"collected"});s.Pot=0;s.PotBills=[6]int{}
}
// ValidateLedger independently reconciles the full immutable-by-transition journal.
func ValidateLedger(s State)error{
 invalid:=errors.New("LEDGER");if !validMatchID(s.MatchID)||!between(s.Seq,0,maxMoney)||!between(s.Pot,0,maxMoney)||s.Ledger==nil||len(s.Ledger)>2*s.Seq{return invalid}
 balance,last,perSeq:=0,0,0;var bills [6]int;ids:=map[string]bool{}
 for _,e:=range s.Ledger{
  if !between(e.Seq,1,s.Seq)||e.Seq<last||!between(e.Origin,1,e.Seq)||!between(e.Actor,0,len(s.Players)-1)||!between(e.Amount,0,maxMoney)||!between(e.Due,0,maxMoney)||e.Amount>e.Due||e.WriteOff!=e.Due-e.Amount||e.ID!=entryID(&s,e.Origin,e.Reason,e.Source)||ids[e.ID]{return invalid}
  if e.Seq==last{perSeq++}else{perSeq=1};if perSeq>2{return invalid};last=e.Seq;ids[e.ID]=true
  if e.Reason=="chill"{if e.Source!=rules.Start||e.Seq!=e.Origin||e.Status!="collected"||e.Amount!=balance||e.Due!=balance||e.Bills!=bills{return invalid};balance=0;bills=[6]int{}}else{
   expected,_:=BillCounts(e.Amount);status:="paid";if e.Amount<e.Due{status="bankrupt"};if !validCause(e.Reason,e.Source,e.Due)||e.Status!=status||e.Bills!=expected||e.Amount>maxMoney-balance{return invalid};balance+=e.Amount;for i,n:=range e.Bills{bills[i]+=n}
  };if e.Balance!=balance||billValue(bills)!=balance{return invalid}
 };if s.Pot!=balance||s.PotBills!=bills{return invalid}
 d:=s.Debt;if s.Phase=="debt"&&d.To==Pot{
  if !between(d.From,0,len(s.Players)-1)||!between(d.Origin,1,s.Seq)||!validCause(d.Reason,d.Source,d.Amount)||ids[entryID(&s,d.Origin,d.Reason,d.Source)]{return invalid}
  if d.Resume=="cards"{if d.Reason!="high-risk"||d.Source!=s.LastCard{return invalid}}else if d.Move>0{if d.Reason!="bail"||!s.Players[d.From].Locked{return invalid}}else if (d.Reason!="tax"&&d.Reason!="licensing")||d.Source!=s.Players[d.From].Position{return invalid}
 }else if d.Origin!=0||d.Reason!=""||d.Source!=0{return invalid};return nil
}
func finalize(s State)State{s.Seq++;must(ValidateLedger(s)==nil,"LEDGER");return s}
