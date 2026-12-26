package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "time"
 ca "github.com/420integrated/420-integrated/packages/canasta"
)

// CanastaHistoryEntry is a bounded completed-match projection. It never
// returns the journal, shuffled decks, private cards or client-reported scores.
type CanastaHistoryEntry struct {
 ID string `json:"id"`
 CompletedAt time.Time `json:"completedAt"`
 Players int `json:"players"`
 Participants []CanastaSeat `json:"participants"`
 Result string `json:"result"`
 Scores []int `json:"scores"`
 HandsPlayed int `json:"handsPlayed"`
 CleanCanastas int `json:"cleanCanastas"`
 DirtyCanastas int `json:"dirtyCanastas"`
 RedThrees int `json:"redThrees"`
 DiscardCaptures int `json:"discardCaptures"`
 LargestCapture int `json:"largestCapture"`
 ConcealedFinishes int `json:"concealedFinishes"`
 DurationSeconds int64 `json:"durationSeconds"`
 Achievements []string `json:"achievements"`
}

func canastaHistoryMetrics(ctx context.Context, final *ca.State, seat int) (CanastaHistoryEntry,error) {
 out:=CanastaHistoryEntry{Achievements:[]string{}}
 if final==nil||final.Phase!="match"||seat<0||seat>=final.Players||len(final.Events)==0{return out,ErrUnavailable}
 out.Players=final.Players;out.Scores=append([]int(nil),final.Scores...);out.HandsPlayed=len(final.History)
 won:=false;for _,v:=range final.Winners{if v==seat{won=true}}
 out.Result="loss";if won{out.Result="win";if len(final.Winners)>1&&!(final.Players==4&&len(final.Winners)==2&&final.Winners[0]%2==final.Winners[1]%2){out.Result="tie"}}
 earned:=map[string]bool{}
 var replay *ca.State
 trailing:=false
 for i,event:=range final.Events{
  if e:=ctx.Err();e!=nil{return out,e}
  raw,e:=json.Marshal(event);if e!=nil{return out,e}
  var deal struct{Dealer int `json:"dealer"`;Deck []string `json:"deck"`}
  if json.Unmarshal(raw,&deal)!=nil{return out,ErrUnavailable}
  beforeHands:=0
  if i==0{replay,e=ca.NewFixture(final.Players,deal.Dealer,deal.Deck);if e!=nil{return out,ErrUnavailable}}else{
   beforeHands=len(replay.History)
   var cmd ca.Command;if json.Unmarshal(raw,&cmd)!=nil{return out,ErrUnavailable}
   if cmd.Type=="capture"&&cmd.Seat==seat{
    out.DiscardCaptures++;if len(replay.Discard)>out.LargestCapture{out.LargestCapture=len(replay.Discard)}
    if len(replay.Discard)>=25{earned["Stash Collector"]=true}
    view,e:=ca.Project(replay,seat);if e!=nil{return out,e};if view["frozen"]==true{earned["Frozen Solid"]=true}
   }
   next:=ca.Apply(replay,cmd,deal.Deck);if !next.OK{return out,ErrUnavailable};replay=next.State
  }
  if len(replay.History)>beforeHands{
   if len(replay.History)!=beforeHands+1{return out,ErrUnavailable}
   h:=replay.History[beforeHands];if len(h.Entries)!=final.Players{return out,ErrUnavailable}
   entry:=h.Entries[seat];if entry.Seat!=seat{return out,ErrUnavailable}
   out.CleanCanastas+=entry.Clean/500;out.DirtyCanastas+=entry.Mixed/300
   reds:=len(replay.Reds[seat]);out.RedThrees+=reds
   if entry.Clean/500>=3{earned["Clean Sweep"]=true};if reds==4{earned["Four Red Roses"]=true}
   if h.Out==seat&&entry.Concealed>0{out.ConcealedFinishes++;earned["Undercover"]=true}
   bestOther:=false;soloWin:=true
   for j,other:=range h.Entries{if j==seat{continue};if other.Total-entry.Total>=1000{bestOther=true};if other.Delta>=entry.Delta{soloWin=false}}
   if bestOther{trailing=true}
   if final.Players==3&&h.Solo==seat&&soloWin{earned["Solo Operator"]=true}
  }
 }
 if replay==nil||ca.Hash(replay)!=ca.Hash(final){return out,ErrUnavailable}
 if out.CleanCanastas+out.DirtyCanastas>0{earned["First Canasta"]=true}
 if final.Players==4&&out.Result=="win"&&len(final.Winners)==2{earned["Perfect Partnership"]=true}
 if trailing&&out.Result=="win"{earned["Comeback"]=true}
 for _,name:=range []string{"First Canasta","Clean Sweep","Stash Collector","Frozen Solid","Four Red Roses","Undercover","Perfect Partnership","Comeback","Solo Operator"}{if earned[name]{out.Achievements=append(out.Achievements,name)}}
 return out,nil
}

type CanastaHistory struct {
 History []CanastaHistoryEntry `json:"history"`
 CompletedMatches int `json:"completedMatches"`
 Master bool `json:"master"`
}
func(s *CanastaMatches) History(ctx context.Context,viewer string)(CanastaHistory,error){
 out:=CanastaHistory{History:[]CanastaHistoryEntry{}}
 if !uuid.MatchString(viewer){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead});if e!=nil{return out,e};defer tx.Rollback()
 if e=tx.QueryRowContext(ctx,`SELECT count(*) FROM bg_account_social.canasta_results r JOIN bg_account_social.canasta_matches m ON m.id=r.match_id AND m.revision=r.revision JOIN bg_account_social.canasta_seats p ON p.match_id=m.id AND p.subject=$1 WHERE m.phase='match'`,viewer).Scan(&out.CompletedMatches);e!=nil{return out,e};out.Master=out.CompletedMatches>=100
 rows,e:=tx.QueryContext(ctx,`SELECT m.id FROM bg_account_social.canasta_matches m
 JOIN bg_account_social.canasta_results r ON r.match_id=m.id AND r.revision=m.revision
 JOIN bg_account_social.canasta_seats p ON p.match_id=m.id AND p.subject=$1
 WHERE m.phase='match' AND NOT EXISTS(SELECT 1 FROM bg_account_social.canasta_seats o JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=o.subject) OR (b.blocked=$1 AND b.blocker=o.subject) WHERE o.match_id=m.id)
 ORDER BY m.updated_at DESC,m.id DESC LIMIT 20`,viewer);if e!=nil{return out,e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return out,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,id:=range ids{
  r,e:=canastaRead(ctx,tx,id);if e!=nil{return out,e};if e=s.ensureVerified(ctx,tx,r);e!=nil{return out,e}
  v,e:=canastaHistoryMetrics(ctx,r.state,canastaSeat(r,viewer));if e!=nil{return out,e}
  var result []byte;var saved map[string]any
  if e=tx.QueryRowContext(ctx,`SELECT result FROM bg_account_social.canasta_results WHERE match_id=$1 AND revision=$2`,id,r.rev).Scan(&result);e!=nil{return out,e}
  if json.Unmarshal(result,&saved)!=nil||string(ca.Canonical(saved))!=string(ca.Canonical(map[string]any{"winners":r.state.Winners,"scores":r.state.Scores,"hands":r.state.Hand})){return out,ErrUnavailable}
  v.ID=id;v.Participants=r.seats
  var started time.Time
  if e=tx.QueryRowContext(ctx,`SELECT min(accepted_at),max(accepted_at) FROM bg_account_social.canasta_events WHERE match_id=$1`,id).Scan(&started,&v.CompletedAt);e!=nil{return out,e}
  v.DurationSeconds=int64(v.CompletedAt.Sub(started)/time.Second);if v.DurationSeconds<0{return out,ErrUnavailable}
  out.History=append(out.History,v)
 }
 if e=tx.Commit();e!=nil{return out,e};return out,nil
}
