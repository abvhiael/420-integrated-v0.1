package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "time"
)

// PT-12 observes only already-accepted canonical state transitions, inside
// the same database transaction as the room/event write. No client counters.
type pt12State struct {
 Players []struct{ Cash int64; Bankrupt bool }
 Assets []struct{ Owner, Level int }
 Ledger []struct{ Actor int; Amount int64; Reason, Status string }
 Debt struct{ To int }
 Trade struct{ From, To int; GiveCash, TakeCash int64 }
}
type pt12Fact struct {
 Purchases, GrowRooms, Complexes, Jackpots, Trades, Eliminations int
 JackpotCash, Fees, TradeGiven, TradeReceived int64
 Networks, Utilities, LowCash bool
}
func pt12Observe(before,after pt12State,kind string) ([]pt12Fact,error) {
 n:=len(after.Players)
 if n<2||n>8||len(after.Assets)!=40||len(before.Players)!=n||len(before.Assets)!=40||len(before.Ledger)>len(after.Ledger){return nil,ErrUnavailable}
 out:=make([]pt12Fact,n)
 for i,p:=range after.Players{
  if p.Cash<0{return nil,ErrUnavailable}
  f:=&out[i];f.LowCash=p.Cash<100&&before.Players[i].Cash>=100
  f.Networks=true;previousNetworks:=true;for _,k:=range []int{1,12,28,39}{f.Networks=f.Networks&&after.Assets[k].Owner==i;previousNetworks=previousNetworks&&before.Assets[k].Owner==i};f.Networks=f.Networks&&!previousNetworks
  f.Utilities=after.Assets[6].Owner==i&&after.Assets[35].Owner==i&&!(before.Assets[6].Owner==i&&before.Assets[35].Owner==i)
  for k,a:=range after.Assets{b:=before.Assets[k];if a.Owner!=i{continue};if b.Owner==-1&&(kind=="buy"||before.Assets[k].Owner!=a.Owner&&(kind=="bid"||kind=="pass")){f.Purchases++};if kind=="develop"&&b.Owner==i&&a.Level>b.Level{if a.Level==4{f.Complexes++}else{f.GrowRooms++}}}
  if !before.Players[i].Bankrupt&&p.Bankrupt&&kind=="bankrupt"&&before.Debt.To>=0&&before.Debt.To<n&&before.Debt.To!=i{out[before.Debt.To].Eliminations++}
 }
 for _,e:=range after.Ledger[len(before.Ledger):]{if e.Actor<0||e.Actor>=n||e.Amount<0{return nil,ErrUnavailable};f:=&out[e.Actor];if e.Reason=="chill"&&e.Status=="collected"{if e.Amount>0{f.Jackpots++;f.JackpotCash+=e.Amount}}else{f.Fees+=e.Amount}}
 if kind=="accept-trade"{t:=before.Trade;if t.From<0||t.From>=n||t.To<0||t.To>=n||t.From==t.To||t.GiveCash<0||t.TakeCash<0{return nil,ErrUnavailable};a,b:=&out[t.From],&out[t.To];a.Trades++;b.Trades++;a.TradeGiven+=t.GiveCash;a.TradeReceived+=t.TakeCash;b.TradeGiven+=t.TakeCash;b.TradeReceived+=t.GiveCash}
 return out,nil
}
func pt12Record(ctx context.Context,tx *sql.Tx,r potopolyRoom,prior json.RawMessage,command json.RawMessage)error{
 if len(prior)==0||len(command)==0||string(command)=="null"{return nil}
 var b,a pt12State;var cmd struct{Kind string}
 if json.Unmarshal(prior,&b)!=nil||json.Unmarshal(r.State,&a)!=nil||json.Unmarshal(command,&cmd)!=nil||cmd.Kind==""||len(a.Players)!=len(r.Seats){return ErrUnavailable}
 facts,e:=pt12Observe(b,a,cmd.Kind);if e!=nil{return e}
 for i,s:=range r.Seats{
  if s.Subject==""{continue};f:=facts[i]
  if f==(pt12Fact{}){continue}
  _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.potopoly_social_facts(room_id,revision,match_id,subject,seat,purchases,grow_rooms,complexes,networks,utilities,jackpots,jackpot_cash,fees,trades,trade_given,trade_received,low_cash,eliminations) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`,r.ID,r.Revision,r.MatchID,s.Subject,i,f.Purchases,f.GrowRooms,f.Complexes,f.Networks,f.Utilities,f.Jackpots,f.JackpotCash,f.Fees,f.Trades,f.TradeGiven,f.TradeReceived,f.LowCash,f.Eliminations);if e!=nil{return e}
 }
 if r.Status!="complete"{return nil}
 var result struct{Reason string; Winners []int; Worth []int64}
 if r.View==nil||json.Unmarshal(r.View.Result,&result)!=nil||len(result.Worth)!=len(r.Seats)||len(result.Winners)==0{return ErrUnavailable}
 winners:=map[int]bool{};for _,i:=range result.Winners{if i<0||i>=len(r.Seats)||a.Players[i].Bankrupt||winners[i]{return ErrUnavailable};winners[i]=true}
 humans:=0;for _,s:=range r.Seats{if s.Subject!=""{humans++}}
 for i,s:=range r.Seats{if s.Subject==""{continue};won:=winners[i]
  var low bool;var eliminations int
  if e=tx.QueryRowContext(ctx,`SELECT COALESCE(bool_or(low_cash),false),COALESCE(sum(eliminations),0) FROM bg_account_social.potopoly_social_facts WHERE match_id=$1 AND subject=$2`,r.MatchID,s.Subject).Scan(&low,&eliminations);e!=nil{return e}
  hard:=won&&len(r.Seats)==8&&humans==1;allBankrupt:=true
  for j,peer:=range r.Seats{if j!=i{hard=hard&&peer.Level=="Hard";allBankrupt=allBankrupt&&a.Players[j].Bankrupt}}
  _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.potopoly_results(match_id,subject,room_id,revision,seat,mode,visibility,seats,humans,won,cash,worth,reason,hard_seven,comeback,corporate,pacifist) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,r.MatchID,s.Subject,r.ID,r.Revision,i,r.Mode,r.Visibility,len(r.Seats),humans,won,a.Players[i].Cash,result.Worth[i],result.Reason,hard,won&&low,won&&allBankrupt&&eliminations>=len(r.Seats)-1,won&&r.Mode=="Quick Hit"&&eliminations==0);if e!=nil{return e}
 }
 return nil
}

type PotopolyStats struct {
 Completed int64 `json:"completed"`; Wins int64 `json:"wins"`; Losses int64 `json:"losses"`; Multiplayer int64 `json:"multiplayer"`
 Purchases int64 `json:"purchases"`; GrowRooms int64 `json:"growRooms"`; Complexes int64 `json:"complexes"`
 Jackpots int64 `json:"jackpots"`; JackpotCash int64 `json:"jackpotCash"`; Fees int64 `json:"fees"`; Trades int64 `json:"trades"`
 TradeGiven int64 `json:"tradeGiven"`; TradeReceived int64 `json:"tradeReceived"`; Eliminations int64 `json:"eliminations"`
 FinalWorth int64 `json:"finalWorth"`; FinalCash int64 `json:"finalCash"`; WinPercentage float64 `json:"winPercentage"`
 Networks bool `json:"networks"`; Utilities bool `json:"utilities"`; Comeback bool `json:"comeback"`; HardSeven bool `json:"hardSeven"`; Corporate bool `json:"corporate"`; Pacifist bool `json:"pacifist"`
 LeaderboardOptIn bool `json:"leaderboardOptIn"`; Achievements []string `json:"achievements"`
}
func pt12Achievements(s PotopolyStats)[]string{
 out:=[]string{};for _,a:=range []struct{id string; earned bool}{
 {"First Harvest",s.Purchases>=1},{"Bud Baron",s.Wins>=1},{"Green Thumb",s.GrowRooms>=1},{"Cannabis Mogul",s.Complexes>=1},{"Distribution King",s.Networks},{"Power and Water",s.Utilities},{"Chill Zone Millionaire",s.JackpotCash>=10000},{"Jackpot Junkie",s.Jackpots>=10},{"The Negotiator",s.Trades>=50},{"From Seeds to Riches",s.Comeback},{"Dank Dynasty",s.Wins>=25},{"OG Tycoon",s.HardSeven},{"Corporate Overlord",s.Corporate},{"The Pacifist",s.Pacifist},{"Social Stoner",s.Multiplayer>=50},
 }{if a.earned{out=append(out,a.id)}};return out
}
func(p *PotopolyService) Statistics(ctx context.Context,viewer string)(PotopolyStats,error){
 var s PotopolyStats;if !uuid.MatchString(viewer){return s,ErrInvalid}
 tx,e:=p.Store.DB.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return s,e};defer tx.Rollback()
 e=tx.QueryRowContext(ctx,`SELECT COALESCE(sum(purchases),0),COALESCE(sum(grow_rooms),0),COALESCE(sum(complexes),0),COALESCE(bool_or(networks),false),COALESCE(bool_or(utilities),false),COALESCE(sum(jackpots),0),COALESCE(sum(jackpot_cash),0),COALESCE(sum(fees),0),COALESCE(sum(trades),0),COALESCE(sum(trade_given),0),COALESCE(sum(trade_received),0),COALESCE(sum(eliminations),0) FROM bg_account_social.potopoly_social_facts WHERE subject=$1`,viewer).Scan(&s.Purchases,&s.GrowRooms,&s.Complexes,&s.Networks,&s.Utilities,&s.Jackpots,&s.JackpotCash,&s.Fees,&s.Trades,&s.TradeGiven,&s.TradeReceived,&s.Eliminations);if e!=nil{return s,e}
 e=tx.QueryRowContext(ctx,`SELECT count(*),count(*) FILTER(WHERE won),count(*) FILTER(WHERE NOT won),count(*) FILTER(WHERE humans>=2),COALESCE(sum(worth),0),COALESCE(sum(cash),0),COALESCE(bool_or(comeback),false),COALESCE(bool_or(hard_seven),false),COALESCE(bool_or(corporate),false),COALESCE(bool_or(pacifist),false) FROM bg_account_social.potopoly_results WHERE subject=$1`,viewer).Scan(&s.Completed,&s.Wins,&s.Losses,&s.Multiplayer,&s.FinalWorth,&s.FinalCash,&s.Comeback,&s.HardSeven,&s.Corporate,&s.Pacifist);if e!=nil{return s,e}
 e=tx.QueryRowContext(ctx,`SELECT COALESCE((SELECT enabled FROM bg_account_social.potopoly_rank_consent WHERE subject=$1),false)`,viewer).Scan(&s.LeaderboardOptIn);if e!=nil{return s,e};if s.Completed>0{s.WinPercentage=100*float64(s.Wins)/float64(s.Completed)};s.Achievements=pt12Achievements(s);return s,tx.Commit()
}
type PotopolyHistory struct{ MatchID string `json:"matchId"`; Mode string `json:"mode"`; Seats int `json:"seats"`; Humans int `json:"humans"`; Won bool `json:"won"`; Cash int64 `json:"cash"`; Worth int64 `json:"worth"`; Reason string `json:"reason"`; CompletedAt time.Time `json:"completedAt"` }
func(p *PotopolyService) History(ctx context.Context,viewer string)([]PotopolyHistory,error){
 if !uuid.MatchString(viewer){return nil,ErrInvalid};rows,e:=p.Store.DB.QueryContext(ctx,`SELECT match_id,mode,seats,humans,won,cash,worth,reason,completed_at FROM bg_account_social.potopoly_results WHERE subject=$1 ORDER BY completed_at DESC,match_id LIMIT 50`,viewer);if e!=nil{return nil,e};defer rows.Close();out:=[]PotopolyHistory{};for rows.Next(){var v PotopolyHistory;if e=rows.Scan(&v.MatchID,&v.Mode,&v.Seats,&v.Humans,&v.Won,&v.Cash,&v.Worth,&v.Reason,&v.CompletedAt);e!=nil{return nil,e};out=append(out,v)};return out,rows.Err()
}
type PotopolyRank struct{ Subject string `json:"subject"`; Name string `json:"name"`; Games int64 `json:"games"`; Wins int64 `json:"wins"`; WinPercentage float64 `json:"winPercentage"` }
func(p *PotopolyService) RankConsent(ctx context.Context,viewer string,enabled bool)error{
 if !uuid.MatchString(viewer){return ErrInvalid};_,e:=p.Store.DB.ExecContext(ctx,`INSERT INTO bg_account_social.potopoly_rank_consent(subject,enabled) VALUES($1,$2) ON CONFLICT(subject) DO UPDATE SET enabled=EXCLUDED.enabled`,viewer,enabled);return e
}
func(p *PotopolyService) Leaderboard(ctx context.Context,viewer string)([]PotopolyRank,error){
 if !uuid.MatchString(viewer){return nil,ErrInvalid};rows,e:=p.Store.DB.QueryContext(ctx,`SELECT r.subject,m.display_name,count(*),count(*) FILTER(WHERE won) FROM bg_account_social.potopoly_results r JOIN bg_account_social.potopoly_rank_consent c ON c.subject=r.subject AND c.enabled JOIN bg_account_social.members m ON m.subject=r.subject WHERE r.visibility='public' AND r.humans=r.seats AND NOT EXISTS(SELECT 1 FROM bg_account_social.blocks b WHERE (b.blocker=$1 AND b.blocked=r.subject) OR (b.blocked=$1 AND b.blocker=r.subject)) GROUP BY r.subject,m.display_name HAVING count(*)>=5 ORDER BY count(*) FILTER(WHERE won) DESC,(count(*) FILTER(WHERE won))::numeric/count(*) DESC,r.subject LIMIT 50`,viewer);if e!=nil{return nil,e};defer rows.Close();out:=[]PotopolyRank{};for rows.Next(){var v PotopolyRank;if e=rows.Scan(&v.Subject,&v.Name,&v.Games,&v.Wins);e!=nil{return nil,e};v.WinPercentage=100*float64(v.Wins)/float64(v.Games);out=append(out,v)};return out,rows.Err()
}
// Only an explicit authenticated share creates a canonical feed contribution.
// Existing XP policy/caps apply; gameplay, chat and badges never grant XP.
func(p *PotopolyService) Share(ctx context.Context,viewer,id string,xp *Contributions)(string,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(id){return "",ErrInvalid}
 tx,e:=p.Store.DB.BeginTx(ctx,nil);if e!=nil{return "",e};defer tx.Rollback()
 var locked string;if e=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",viewer).Scan(&locked);e!=nil{return "",e}
 var won bool;var mode string;var worth int64
 e=tx.QueryRowContext(ctx,"SELECT won,mode,worth FROM bg_account_social.potopoly_results WHERE match_id=$1 AND subject=$2",id,viewer).Scan(&won,&mode,&worth);if errors.Is(e,sql.ErrNoRows){return "",ErrNotFound};if e!=nil{return "",e}
 var prior string;e=tx.QueryRowContext(ctx,"SELECT post_id FROM bg_account_social.potopoly_shares WHERE match_id=$1 AND subject=$2",id,viewer).Scan(&prior);if e==nil{return prior,tx.Commit()};if !errors.Is(e,sql.ErrNoRows){return "",e}
 post,e:=newID();if e!=nil{return "",e};result:="completed";if won{result="won"}
 body:=fmt.Sprintf("I %s a BongGoggles Potopoly %s match with a fictional net worth of $%d. Play Potopoly on BongGoggles!",result,mode,worth)
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.posts(id,author,body) VALUES($1,$2,$3)",post,viewer,body);e!=nil{return "",e};if xp!=nil{if e=xp.grant(ctx,tx,viewer,"post",post,body,false);e!=nil{return "",e}}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.potopoly_shares(match_id,subject,post_id) VALUES($1,$2,$3)",id,viewer,post);e!=nil{return "",e};return post,tx.Commit()
}
