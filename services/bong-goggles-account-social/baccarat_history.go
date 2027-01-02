package social

import("context";"database/sql";"encoding/json";"sort";"errors")
func bacTournamentComplete(s *bacState)bool{return s.TournamentRounds>0&&s.Round==int64(s.TournamentRounds)&&(s.Phase=="SETTLED"||s.Phase=="CLOSED")}
type bacStanding struct{Subject string `json:"subject"`; Rank int `json:"rank"`; Balance *int64 `json:"balanceMinor,omitempty"`}
func bacTournamentView(s *bacState,viewer string)map[string]any{
 seats:=append([]bacSeat(nil),s.Seats...)
 sort.Slice(seats,func(i,j int)bool{if seats[i].Balance==seats[j].Balance{return seats[i].Subject<seats[j].Subject};return seats[i].Balance>seats[j].Balance})
 rows:=[]bacStanding{};rank:=0
 for i,p:=range seats{if i==0||p.Balance!=seats[i-1].Balance{rank=i+1};row:=bacStanding{Subject:p.Subject,Rank:rank};if bacIndex(s,viewer)>=0{v:=p.Balance;row.Balance=&v};rows=append(rows,row)}
 completed:=s.Round;if s.Phase=="OPEN"{completed--}
 return map[string]any{"roundLimit":s.TournamentRounds,"completedRounds":completed,"startingBalanceMinor":bacStarting,"complete":bacTournamentComplete(s),"standings":rows}
}
type bacHistoryRow struct{RoundNo int64 `json:"roundNo"`; Generation int `json:"generation"`; SettledAtMs int64 `json:"settledAtMs"`; Player []map[string]string `json:"player"`; Banker []map[string]string `json:"banker"`; Result bacResult `json:"result"`; Own *bacHistoryOwn `json:"own,omitempty"`}
type bacHistoryOwn struct{Selection string `json:"selection"`; Stake int64 `json:"stakeMinor"`; Net int64 `json:"netMinor"`; Balance int64 `json:"balanceMinor"`}
func bacVisibleCards(cs []bacCard)[]map[string]string{out:=[]map[string]string{};for _,c:=range cs{out=append(out,map[string]string{"rank":c.Rank,"suit":c.Suit})};return out}
func(b *BaccaratTables)History(ctx context.Context,viewer,id string,after int64)(map[string]any,error){
 if after<0||after>9007199254740991{return nil,ErrInvalid}
 tx,e:=b.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 s,e:=bacRead(ctx,tx,id);if e!=nil{return nil,e};if e=bacLockMembers(ctx,tx,s,viewer,"");e!=nil{return nil,e};if e=bacAccess(ctx,tx,s,viewer);e!=nil{return nil,e}
 // Read settled history without changing the shoe, timer or revision.
 rows,e:=tx.QueryContext(ctx,"SELECT round_no,result,settled_at FROM bg_account_social.bac_rounds WHERE table_id=$1 AND round_no>$2 ORDER BY round_no LIMIT 101",id,after);if e!=nil{return nil,e};defer rows.Close()
 out:=[]bacHistoryRow{};next:=after;more:=false
 for rows.Next(){
  var n int64;var raw []byte;var atTime sql.NullTime
  if e=rows.Scan(&n,&raw,&atTime);e!=nil{return nil,e};if len(out)==100{more=true;break}
  var x struct{Round bacRound;Before []bacSeat;After []bacSeat;Generation int;TournamentRounds int}
  if json.Unmarshal(raw,&x)!=nil||!atTime.Valid||n<1||x.Generation<0||len(x.Round.Player)<2||len(x.Round.Player)>3||len(x.Round.Banker)<2||len(x.Round.Banker)>3{return nil,ErrUnavailable}
  // Re-derive the stored result from the actual dealt cards.
  cards:=[]bacCard{x.Round.Player[0],x.Round.Banker[0],x.Round.Player[1],x.Round.Banker[1]};cards=append(cards,x.Round.Player[2:]...);cards=append(cards,x.Round.Banker[2:]...)
  round,used,err:=bacDeal(cards);if err!=nil||used!=len(cards)||round.Result!=x.Round.Result||string(bacJSON(round))!=string(bacJSON(x.Round)){return nil,ErrUnavailable}
  row:=bacHistoryRow{RoundNo:n,Generation:x.Generation,SettledAtMs:atTime.Time.UnixMilli(),Player:bacVisibleCards(round.Player),Banker:bacVisibleCards(round.Banker),Result:round.Result}
  // Ordinary table balances and selections remain private. An invited or
  // public spectator cannot obtain another participant's accounting.
  if bacIndex(s,viewer)>=0{for _,p:=range x.Before{if p.Subject==viewer{for _,q:=range x.After{if q.Subject==viewer{v,e:=bacCredit(p.Balance,p.Stake,p.Selection,round.Result.Outcome);if e!=nil||v!=q.Balance{return nil,ErrUnavailable};row.Own=&bacHistoryOwn{p.Selection,p.Stake,q.Balance-p.Balance,q.Balance}}}}}}
  out=append(out,row);next=n
 }
 if e=rows.Err();e!=nil{return nil,e};if e=rows.Close();e!=nil{return nil,e}
 var tournament any;if s.TournamentRounds>0{tournament=bacTournamentView(s,viewer)}
 result:=map[string]any{"tableId":id,"rows":out,"nextAfter":next,"hasMore":more,"tournament":tournament}
 return result,tx.Commit()
}
// Include closed sessions in a participant's personal history index, without
// granting historical access to private tables they have left.
func(b *BaccaratTables)HistorySessions(ctx context.Context,viewer string)([]map[string]any,error){
 if !uuid.MatchString(viewer){return nil,ErrInvalid}
 rows,e:=b.Store.DB.QueryContext(ctx,"SELECT id FROM bg_account_social.bac_tables WHERE state->'seats' @> jsonb_build_array(jsonb_build_object('subject',$1::text)) ORDER BY created_at DESC LIMIT 100",viewer);if e!=nil{return nil,e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return nil,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return nil,e}
 out:=[]map[string]any{}
 for _,id:=range ids{
  v,e:=func()(map[string]any,error){tx,e:=b.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();s,e:=bacRead(ctx,tx,id);if e!=nil{return nil,e};if e=bacLockMembers(ctx,tx,s,viewer,"");e!=nil{return nil,e};if bacIndex(s,viewer)<0{return nil,ErrNotFound};if e=bacAccess(ctx,tx,s,viewer);e!=nil{return nil,e};return map[string]any{"id":id,"visibility":s.Visibility,"phase":s.Phase,"round":s.Round,"tournamentRounds":s.TournamentRounds},tx.Commit()}()
  if errors.Is(e,ErrNotFound){continue};if e!=nil{return nil,e};out=append(out,v)
 }
 return out,nil
}
