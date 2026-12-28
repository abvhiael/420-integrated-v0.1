package social

import (
 "context"
 "database/sql"
 "errors"
)

type TBChatControl struct{
 Action string `json:"action"`
 RequestID string `json:"requestId,omitempty"`
 Target string `json:"target,omitempty"`
 Sequence int64 `json:"sequence,omitempty"`
 Reason string `json:"reason,omitempty"`
}
type TBModerationView struct{
 Muted []string `json:"muted"`
 Reported []int64 `json:"reported"`
}

// Reports are moderation evidence, not rules-engine commands. The same
// participant, block and room locks used by existing room chat apply here.
func (c *ClassicRooms) TarabishChatControl(ctx context.Context,viewer,id string,a TBChatControl)(TBModerationView,error){
 out:=TBModerationView{Muted:[]string{},Reported:[]int64{}}
 if c==nil||c.Store==nil||!uuid.MatchString(viewer)||!uuid.MatchString(id){return out,ErrInvalid}
 tx,e:=c.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 if e=classicChatAuthorize(ctx,tx,viewer,id);e!=nil{return out,e}
 var game string
 if e=tx.QueryRowContext(ctx,"SELECT game_id FROM bg_account_social.classic_rooms WHERE id=$1",id).Scan(&game);e!=nil{return out,e}
 if game!=TarabishGameID{return out,ErrNotFound}
 switch a.Action {
 case "":
  if a.RequestID!=""||a.Target!=""||a.Sequence!=0||a.Reason!=""{return out,ErrInvalid}
 case "report":
  if a.Sequence<1||a.Sequence>9007199254740991||a.Target!=""||a.RequestID!=""||!map[string]bool{"table-talk":true,"harassment":true,"spam":true,"privacy":true,"other":true}[a.Reason]{return out,ErrInvalid}
  var sender string
  e=tx.QueryRowContext(ctx,"SELECT sender FROM bg_account_social.classic_room_messages WHERE room_id=$1 AND sequence=$2",id,a.Sequence).Scan(&sender)
  if errors.Is(e,sql.ErrNoRows){return out,ErrNotFound};if e!=nil{return out,e};if sender==viewer{return out,ErrInvalid}
  _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.tarabish_chat_reports(room_id,sequence,actor,reason) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING",id,a.Sequence,viewer,a.Reason)
  if e!=nil{return out,e}
 case "mute","unmute":
  if !uuid.MatchString(a.Target)||a.Target==viewer||!uuid.MatchString(a.RequestID)||a.Sequence!=0||a.Reason!=""{return out,ErrInvalid}
  var target string;var muted bool
  e=tx.QueryRowContext(ctx,"SELECT target,muted FROM bg_account_social.tarabish_chat_mutes WHERE room_id=$1 AND actor=$2 AND request_id=$3",id,viewer,a.RequestID).Scan(&target,&muted)
  if e==nil {if target!=a.Target||muted!=(a.Action=="mute"){return out,ErrConflict}} else if errors.Is(e,sql.ErrNoRows){
   var seated bool
   if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND subject=$2 AND controller='human')",id,a.Target).Scan(&seated);e!=nil{return out,e}
   if !seated{return out,ErrNotFound}
   _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.tarabish_chat_mutes(room_id,actor,target,sequence,request_id,muted)
    SELECT $1,$2,$3,COALESCE(MAX(sequence),0)+1,$4,$5 FROM bg_account_social.tarabish_chat_mutes WHERE room_id=$1 AND actor=$2`,id,viewer,a.Target,a.RequestID,a.Action=="mute")
   if e!=nil{return out,e}
  }else{return out,e}
 default:return out,ErrInvalid
 }
 rows,e:=tx.QueryContext(ctx,`SELECT target FROM (SELECT DISTINCT ON(target) target,muted FROM bg_account_social.tarabish_chat_mutes WHERE room_id=$1 AND actor=$2 ORDER BY target,sequence DESC) latest WHERE muted ORDER BY target`,id,viewer)
 if e!=nil{return out,e}
 for rows.Next(){var target string;if e=rows.Scan(&target);e!=nil{rows.Close();return out,e};out.Muted=append(out.Muted,target)}
 e=rows.Err();rows.Close();if e!=nil{return out,e}
 rows,e=tx.QueryContext(ctx,"SELECT sequence FROM bg_account_social.tarabish_chat_reports WHERE room_id=$1 AND actor=$2 ORDER BY sequence DESC LIMIT 200",id,viewer)
 if e!=nil{return out,e}
 for rows.Next(){var n int64;if e=rows.Scan(&n);e!=nil{rows.Close();return out,e};out.Reported=append(out.Reported,n)}
 e=rows.Err();rows.Close();if e!=nil{return out,e};if e=tx.Commit();e!=nil{return out,e};return out,nil
}

 // ReadyTarabishSocial rejects absent or overprivileged moderation storage.
func (s *Store) ReadyTarabishSocial(ctx context.Context) error {
 var allowed bool
 e:=s.DB.QueryRowContext(ctx,`SELECT bool_and(COALESCE(has_table_privilege(current_user,to_regclass(t),'SELECT'),false) AND COALESCE(has_table_privilege(current_user,to_regclass(t),'INSERT'),false) AND NOT COALESCE(has_any_column_privilege(current_user,to_regclass(t),'UPDATE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass(t),'DELETE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass(t),'TRUNCATE'),false)) FROM unnest(ARRAY['bg_account_social.tarabish_chat_reports','bg_account_social.tarabish_chat_mutes']) t`).Scan(&allowed)
 if e!=nil{return e};if !allowed{return ErrUnavailable};return nil
}
