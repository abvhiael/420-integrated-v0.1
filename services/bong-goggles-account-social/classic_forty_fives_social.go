package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "slices"
 "time"
 ff "github.com/420integrated/420-integrated/packages/forty-fives/rulesgo"
)

type ffFacts struct{Tricks int; Sweep,Heart,Robbery,Renege,Comeback bool}
func ffProtected(c,trump string)bool{return c=="5"+trump||c=="J"+trump||c=="AH"}
// Reconstruct facts from the private authoritative replay. Never accept a
// score, achievement claim or replay submitted by a browser.
func ffDeriveFacts(ctx context.Context,record ff.AuthorityRecord)([]ffFacts,*ff.State,error){
 if record.Version!=1||record.Steps==nil||len(record.Steps)>ffMaxActions{return nil,nil,ErrUnavailable}
 st,e:=ff.CreateGame(record.Config);if e!=nil{return nil,nil,ErrUnavailable}
 n:=record.Config.Seats;facts:=make([]ffFacts,n);handWins:=make([]int,n);trailing:=make([]bool,n)
 robbed:=make([]string,n);protected:=make([]map[string]bool,n)
 for i:=range protected{protected[i]=map[string]bool{}}
 for _,step:=range record.Steps{
  if e=ctx.Err();e!=nil{return nil,nil,e}
  a:=step.Action;if a.Seat<0||a.Seat>=n{return nil,nil,ErrUnavailable}
  if a.Type=="deal"{for i:=range facts{handWins[i]=0;robbed[i]="";clear(protected[i])}}
  if a.Type=="rob"&&st.Turned!=nil{robbed[a.Seat]=*st.Turned}
  if a.Type=="play"&&st.Trump!=nil&&len(st.Current)>0&&record.Config.Options.Renege{
   trump:=*st.Trump;lead:=st.Current[0].Card
   if ff.EffectiveSuit(lead,trump)==trump&&ff.EffectiveSuit(a.Card,trump)!=trump{
    for _,c:=range st.Hands[a.Seat]{if ff.EffectiveSuit(c,trump)==trump&&ffProtected(c,trump)&&ff.Strength(c,trump,false)<ff.Strength(lead,trump,false){protected[a.Seat][c]=true}}
   }
  }
  next,err:=ff.ApplyAuthority(st,step);if err!=nil{return nil,nil,ErrUnavailable}
  if a.Type=="play"&&len(next.Tricks)>len(st.Tricks){
   t:=next.Tricks[len(next.Tricks)-1];w:=t.Winner;facts[w].Tricks++;handWins[w]++
   if handWins[w]==5{facts[w].Sweep=true}
   for _,p:=range t.Plays{if p.Seat==w&&p.Card==robbed[w]{facts[w].Robbery=true};if p.Seat==w&&protected[w][p.Card]{facts[w].Renege=true};delete(protected[p.Seat],p.Card)}
   if len(next.Tricks)==5&&next.Config.Options.Scoring=="trick-bonus"&&next.Config.Options.Finish!="immediate"&&next.Trump!=nil{
    b:=ff.HighestTrump(next.Tricks,*next.Trump,next.Teams)
    if b!=nil&&b.Card=="AH"{for _,tr:=range next.Tricks{for _,p:=range tr.Plays{if p.Card=="AH"&&tr.Winner==p.Seat&&next.Teams[p.Seat]==b.Side{facts[p.Seat].Heart=true}}}}
   }
  }
  for i,side:=range next.Teams{for j,v:=range next.Scores{if j!=side&&v-next.Scores[side]>=30{trailing[i]=true}}}
  st=next
 }
 if st.Phase!="complete"{return nil,st,ErrConflict}
 for i,side:=range st.Teams{facts[i].Comeback=trailing[i]&&len(st.Winners)==1&&st.Winners[0]==side}
 return facts,st,nil
}
func ffOutcome(m *ffMatch,i int)string{
 if m.Private.Presence[i].Substituted{return "substituted"}
 if m.Private.Status!="complete"{return "abandoned"}
 if slices.Contains(m.Engine.Winners,m.Seats[i].Team){if len(m.Engine.Winners)>1{return "tie"};return "win"};return "loss"
}
func ffStorePlayerResults(ctx context.Context,tx *sql.Tx,m *ffMatch)error{
 n:=len(m.Seats);facts:=make([]ffFacts,n)
 if m.Private.Status=="complete"{var e error;var st *ff.State;facts,st,e=ffDeriveFacts(ctx,m.Private.Replay);if e!=nil{return e};if !slices.Equal(st.Scores,m.Engine.Scores)||!slices.Equal(st.Winners,m.Engine.Winners)||st.Revision!=m.Engine.Revision{return ErrUnavailable}}
 for i,p:=range m.Seats{if p.Subject==""{continue};f:=facts[i];outcome:=ffOutcome(m,i)
  if outcome=="abandoned"||outcome=="substituted"{f=ffFacts{}}
  if _,e:=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_player_results(match_id,subject,seat,outcome,seats,partnership,hands,tricks,sweep,heart_bonus,robbery,renege,comeback) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)",m.Private.ID,p.Subject,i,outcome,n,n>=4&&n%2==0,m.Engine.HandNo,f.Tricks,f.Sweep,f.Heart,f.Robbery,f.Renege,f.Comeback);e!=nil{return e}
 };return nil
}
type FFHistoryEntry struct{
 ID string `json:"id"`
 CompletedAt time.Time `json:"completedAt"`
 Players int `json:"players"`
 Outcome string `json:"outcome"`
 Partnership bool `json:"partnership"`
 Hands int `json:"hands"`
 Tricks int `json:"tricks"`
 Scores []int `json:"scores"`
}
type FFStats struct{
 Completed int64 `json:"completed"`
 Wins int64 `json:"wins"`
 Losses int64 `json:"losses"`
 Ties int64 `json:"ties"`
 Abandoned int64 `json:"abandoned"`
 PartnershipWins int64 `json:"partnershipWins"`
 Tricks int64 `json:"tricks"`
 Achievements []string `json:"achievements"`
}
type FFHistory struct{History []FFHistoryEntry `json:"history"`;Stats FFStats `json:"stats"`}
func ffAwards(st FFStats,sweep,heart,robbery,renege,kitchen,comeback bool)[]string{
 out:=[]string{}
 awards:=[]struct{name string;earned bool}{{"First Forty-Five",st.Wins>=1},{"The Big Five",sweep},{"Heart of the Maritimes",heart},{"Highway Robbery",robbery},{"Holding Your Own",renege},{"Kitchen Party",kitchen},{"Across the Table",st.PartnershipWins>=10},{"Maritime Master",st.Wins>=100},{"Come From Behind",comeback},{"Old Salt",st.Completed>=500}}
 for _,a:=range awards{if a.earned{out=append(out,a.name)}};return out
}
func(s *FortyFivesMatches)History(ctx context.Context,viewer string)(FFHistory,error){
 out:=FFHistory{History:[]FFHistoryEntry{},Stats:FFStats{Achievements:[]string{}}}
 if !uuid.MatchString(viewer){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return out,e};defer tx.Rollback()
 st:=&out.Stats;var sweep,heart,robbery,renege,kitchen,comeback bool
 e=tx.QueryRowContext(ctx,"SELECT count(*) FILTER(WHERE outcome IN ('win','loss','tie')),count(*) FILTER(WHERE outcome='win'),count(*) FILTER(WHERE outcome='loss'),count(*) FILTER(WHERE outcome='tie'),count(*) FILTER(WHERE outcome IN ('abandoned','substituted')),count(*) FILTER(WHERE outcome='win' AND partnership),COALESCE(sum(tricks),0),COALESCE(bool_or(sweep),false),COALESCE(bool_or(heart_bonus),false),COALESCE(bool_or(robbery),false),COALESCE(bool_or(renege),false),COALESCE(bool_or(seats=6 AND partnership AND outcome IN ('win','loss','tie')),false),COALESCE(bool_or(comeback),false) FROM bg_account_social.ff_player_results WHERE subject=$1",viewer).Scan(&st.Completed,&st.Wins,&st.Losses,&st.Ties,&st.Abandoned,&st.PartnershipWins,&st.Tricks,&sweep,&heart,&robbery,&renege,&kitchen,&comeback)
 if e!=nil{return out,e};st.Achievements=ffAwards(*st,sweep,heart,robbery,renege,kitchen,comeback)
 rows,e:=tx.QueryContext(ctx,"SELECT p.match_id,r.completed_at,p.seats,p.outcome,p.partnership,p.hands,p.tricks,r.result FROM bg_account_social.ff_player_results p JOIN bg_account_social.ff_results r ON r.match_id=p.match_id WHERE p.subject=$1 ORDER BY r.completed_at DESC,p.match_id DESC LIMIT 50",viewer);if e!=nil{return out,e};defer rows.Close()
 for rows.Next(){var v FFHistoryEntry;var raw []byte
  if e=rows.Scan(&v.ID,&v.CompletedAt,&v.Players,&v.Outcome,&v.Partnership,&v.Hands,&v.Tricks,&raw);e!=nil{return out,e}
  var scores struct{Scores []int `json:"scores"`};if json.Unmarshal(raw,&scores)!=nil||len(scores.Scores)<2||len(scores.Scores)>10{return out,ErrUnavailable};v.Scores=scores.Scores;out.History=append(out.History,v)
 };if e=rows.Err();e!=nil{return out,e};rows.Close();return out,tx.Commit()
}
