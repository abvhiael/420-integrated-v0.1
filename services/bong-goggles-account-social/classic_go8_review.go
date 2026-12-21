package social

import("context";"database/sql";"errors")

// Completed Go reviews are independent, participant-only read snapshots.
// Do not enlarge the shared 4 KiB action/private projection boundary.
type GoReviewRecord struct {
 SessionID string `json:"sessionId"`
 Sequence int64 `json:"sequence"`
 Journal string `json:"journal"`
}

func(s *ClassicSessions) GoReview(ctx context.Context,viewer,id string)(GoReviewRecord,error){
 var out GoReviewRecord
 if !uuid.MatchString(viewer)||!uuid.MatchString(id){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return out,e};defer tx.Rollback()
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1",id))
 if errors.Is(e,sql.ErrNoRows){return out,ErrNotFound};if e!=nil{return out,e}
 if _,e=s.participant(ctx,tx,rec.RoomID,viewer);e!=nil{return out,e}
 if rec.GameID!="go"||rec.Status!="finished"{return out,ErrNotFound}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return out,e}
 a,ok:=rule.(*RulesAdapter);if !ok||!isCanonicalGoModule(a.module){return out,ErrUnavailable}
 if e=s.verifyRulesTx(ctx,tx,rec,a);e!=nil{return out,ErrUnavailable}
 frame,e:=a.decode(rec.State);if e!=nil{return out,e};state,e:=goAdapterDecode(frame);if e!=nil{return out,e}
 if state.Phase!="finished"||int64(len(state.History))+1!=rec.Sequence{return out,ErrUnavailable}
 j,e:=goPack(state.History);if e!=nil{return out,e}
 if e=tx.Commit();e!=nil{return out,e}
 return GoReviewRecord{SessionID:id,Sequence:rec.Sequence,Journal:j},nil
}
