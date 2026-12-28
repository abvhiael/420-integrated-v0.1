package social

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	tb "github.com/420integrated/420-integrated/packages/tarabish"
)

// Statistics are derived from verified settled hands, never client reports.
// Calls, declarations and Bella are individual; wins, sweeps and points are
// partnership measures. The bounded sample is explicitly labelled in the UI.
type TBHistoryStats struct {
	MatchesPlayed int `json:"matchesPlayed"`
	MatchesWon int `json:"matchesWon"`
	WinPercentage float64 `json:"winPercentage"`
	HandsPlayed int `json:"handsPlayed"`
	CallsMade int `json:"callsMade"`
	SuccessfulCalls int `json:"successfulCalls"`
	Bates int `json:"bates"`
	HalfBates int `json:"halfBates"`
	Twenties int `json:"twenties"`
	Fifties int `json:"fifties"`
	Bella int `json:"bella"`
	Sweeps int `json:"sweeps"`
	HighestHand int `json:"highestHand"`
	LargestVictory int `json:"largestVictory"`
}

type TBHandSummary struct {
	HandNumber int `json:"handNumber"`
	CallerSeat int `json:"callerSeat"`
	Outcome string `json:"outcome"`
	Award [2]int `json:"award"`
}
type TBHistoryMatch struct {
	ClassicSession
	ViewerSeat int `json:"viewerSeat"`
	Scores [2]int `json:"scores"`
	Hands []TBHandSummary `json:"hands"`
}
type TBHistory struct {
	Matches []TBHistoryMatch `json:"matches"`
	Invitations []ClassicPendingInvitation `json:"invitations"`
	Stats TBHistoryStats `json:"stats"`
	Limit int `json:"limit"`
}

func (s *TBHistoryStats) settled(v tb.State, seat int) (TBHandSummary,error) {
	h:=v.LastHandResult
	if h==nil || v.CallerSeat==nil || *v.CallerSeat<0 || *v.CallerSeat>3 || seat<0 || seat>3 || len(v.CompletedTricks)!=9 || h.HandNumber!=v.HandNumber || h.CallerTeam!=*v.CallerSeat%2 {return TBHandSummary{},ErrUnavailable}
	if h.Outcome!="made" && h.Outcome!="bate" && h.Outcome!="half-bate" {return TBHandSummary{},ErrUnavailable}
	s.HandsPlayed++
	if *v.CallerSeat==seat {
		s.CallsMade++
		switch h.Outcome {case "made":s.SuccessfulCalls++;case "bate":s.Bates++;case "half-bate":s.HalfBates++}
	}
	// Winning run partnership scores its valid claims. Only this seat's
	// actual claims count toward personal declaration statistics.
	if v.RunWinner!=nil && *v.RunWinner%2==seat%2 && v.RunAward[seat%2]>0 {
		for _,r:=range v.Claims[seat] {switch r.Points {case 20:s.Twenties++;case 50:s.Fifties++}}
	}
	if v.BellaDeclared[seat] {s.Bella++}
	sweep:=true
	for _,t:=range v.CompletedTricks {if t.Winner%2!=seat%2 {sweep=false}}
	if sweep {s.Sweeps++}
	if h.Award[seat%2]>s.HighestHand {s.HighestHand=h.Award[seat%2]}
	return TBHandSummary{h.HandNumber,*v.CallerSeat,h.Outcome,h.Award},nil
}

func (s *ClassicSessions) TarabishHistory(ctx context.Context,viewer string)(TBHistory,error) {
	out:=TBHistory{Matches:[]TBHistoryMatch{},Invitations:[]ClassicPendingInvitation{},Limit:20}
	if !uuid.MatchString(viewer){return out,ErrInvalid}
	tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead})
	if e!=nil{return out,e};defer tx.Rollback()
	rows,e:=tx.QueryContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions sess WHERE sess.game_id=$2 AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p WHERE p.room_id=sess.room_id AND p.controller='human' AND p.subject=$1) AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats o JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=o.subject) OR (b.blocked=$1 AND b.blocker=o.subject) WHERE o.room_id=sess.room_id AND o.subject IS NOT NULL) ORDER BY sess.updated_at DESC,sess.id DESC LIMIT 20",viewer,TarabishGameID)
	if e!=nil{return out,e}
	records:=[]classicSessionRecord{}
	for rows.Next(){r,err:=scanClassicSession(rows);if err!=nil{rows.Close();return out,err};records=append(records,r)}
	e=rows.Err();rows.Close();if e!=nil{return out,e}
	for _,r:=range records{
		seat,err:=s.participant(ctx,tx,r.RoomID,viewer);if err!=nil{return TBHistory{},err}
		rule,err:=s.rule(r.GameID,r.RulesVersion,r.RulesHash);if err!=nil{return TBHistory{},err}
		a,ok:=rule.(*RulesAdapter);if !ok||!isCanonicalTarabishModule(a.module){return TBHistory{},ErrUnavailable}
		m:=TBHistoryMatch{ClassicSession:r.ClassicSession,ViewerSeat:seat,Hands:[]TBHandSummary{}}
		err=s.verifyRulesTraceTx(ctx,tx,r,a,func(initial json.RawMessage,trace []RuleTrace)error{
			state:=initial;last:=0
			for _,step:=range trace{
				if err:=ctx.Err();err!=nil{return err}
				next,err:=a.replayFromVerified(state,step.Sequence-1,[]RuleTrace{step});if err!=nil{return err}
				f,err:=a.decode(next);if err!=nil{return err};v,err:=tbRestore(f);if err!=nil{return err}
				if v.LastHandResult!=nil && v.LastHandResult.HandNumber>last {
					h,err:=out.Stats.settled(v,seat);if err!=nil{return err};m.Hands=append(m.Hands,h);last=h.HandNumber
				}
				state=next
			}
			return nil
		})
		if err!=nil{return TBHistory{},err}
		f,err:=a.decode(r.State);if err!=nil{return TBHistory{},err};v,err:=tbRestore(f);if err!=nil{return TBHistory{},err}
		m.Scores=v.Scores
		if r.Status=="finished"{
			if v.WinnerTeam==nil||!f.Terminal{return TBHistory{},ErrUnavailable}
			out.Stats.MatchesPlayed++
			if *v.WinnerTeam==seat%2{out.Stats.MatchesWon++;diff:=v.Scores[seat%2]-v.Scores[1-seat%2];if diff>out.Stats.LargestVictory{out.Stats.LargestVictory=diff}}
		}
		out.Matches=append(out.Matches,m)
	}
	if out.Stats.MatchesPlayed>0{out.Stats.WinPercentage=100*float64(out.Stats.MatchesWon)/float64(out.Stats.MatchesPlayed)}
	rows,e=tx.QueryContext(ctx,`SELECT i.room_id,i.seat_index,i.inviter,i.expires_at FROM bg_account_social.classic_room_invites i JOIN bg_account_social.classic_rooms r ON r.id=i.room_id WHERE i.target=$1 AND i.status='pending' AND i.expires_at>clock_timestamp() AND r.game_id=$2 AND r.status IN ('open','ready') AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats rs JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=rs.subject) OR (b.blocked=$1 AND b.blocker=rs.subject) WHERE rs.room_id=i.room_id AND rs.subject IS NOT NULL) ORDER BY i.created_at DESC,i.id DESC LIMIT 20`,viewer,TarabishGameID)
	if e!=nil{return TBHistory{},e}
	for rows.Next(){var i ClassicPendingInvitation;var expires time.Time;if e=rows.Scan(&i.RoomID,&i.Seat,&i.Inviter,&expires);e!=nil{rows.Close();return TBHistory{},e};i.ExpiresAt=expires.UTC().Format(time.RFC3339Nano);out.Invitations=append(out.Invitations,i)}
	e=rows.Err();rows.Close();if e!=nil{return TBHistory{},e}
	if e=tx.Commit();e!=nil{return TBHistory{},e};return out,nil
}
