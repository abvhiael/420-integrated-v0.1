package social
import("context";"database/sql";"errors";"time")
type PotopolyMessage struct{ Sequence int64 `json:"sequence"`; Sender string `json:"sender"`; Target string `json:"target,omitempty"`; Name string `json:"name"`; Body string `json:"body"`; CreatedAt time.Time `json:"createdAt"` }
type PotopolyChatAction struct{ Action string `json:"action"`; RequestID string `json:"requestId,omitempty"`; Body string `json:"body,omitempty"`; Target string `json:"target,omitempty"`; Sequence int64 `json:"sequence,omitempty"`; Reason string `json:"reason,omitempty"` }
func(p *PotopolyService) Chat(ctx context.Context,viewer,id string,a *PotopolyChatAction)([]PotopolyMessage,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(id){return nil,ErrInvalid}
 tx,e:=p.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 r,_,e:=ptRead(ctx,tx,id,true);if e!=nil{return nil,e};if ptSeat(&r,viewer)<0||r.Status=="cancelled"{return nil,ErrNotFound}
 if a!=nil{
  if a.Action=="send"{
   if !uuid.MatchString(a.RequestID)||!safeText(a.Body,500,false)||a.Sequence!=0||a.Reason!=""{return nil,ErrInvalid}
   var target,match any
   if a.Target!=""{if !uuid.MatchString(a.Target)||a.Target==viewer||ptSeat(&r,a.Target)<0||r.Status!="active"{return nil,ErrNotFound};if e=lockPeerPair(ctx,tx,viewer,a.Target);e!=nil{return nil,e};blocked,e:=blockedBetween(ctx,tx,viewer,a.Target);if e!=nil{return nil,e};if blocked{return nil,ErrNotFound};target=a.Target;match=r.MatchID}
   var oldBody,oldTarget,oldMatch string;e=tx.QueryRowContext(ctx,`SELECT body,COALESCE(target::text,''),COALESCE(match_id::text,'') FROM bg_account_social.potopoly_chat WHERE room_id=$1 AND sender=$2 AND request_id=$3`,id,viewer,a.RequestID).Scan(&oldBody,&oldTarget,&oldMatch)
   expectedMatch:="";if a.Target!=""{expectedMatch=r.MatchID}
   if e==nil&&(oldBody!=a.Body||oldTarget!=a.Target||oldMatch!=expectedMatch){return nil,ErrConflict}
   if errors.Is(e,sql.ErrNoRows){_,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.potopoly_chat(room_id,sequence,sender,target,match_id,request_id,body) SELECT $1,COALESCE(MAX(sequence),0)+1,$2,$3,$4,$5,$6 FROM bg_account_social.potopoly_chat WHERE room_id=$1`,id,viewer,target,match,a.RequestID,a.Body)};if e!=nil{return nil,e}
  }else{
   if a.Sequence<1||a.Body!=""||a.RequestID!=""||a.Target!=""{return nil,ErrInvalid}
   var sender,target string
   e=tx.QueryRowContext(ctx,`SELECT sender,COALESCE(target::text,'') FROM bg_account_social.potopoly_chat m WHERE room_id=$1 AND sequence=$2 AND (target IS NULL OR ((target=$3 OR sender=$3) AND match_id::text=$4)) AND NOT EXISTS(SELECT 1 FROM bg_account_social.potopoly_chat_hidden h WHERE h.room_id=m.room_id AND h.sequence=m.sequence AND (h.global_hide OR h.actor=$3))`,id,a.Sequence,viewer,r.MatchID).Scan(&sender,&target)
   if errors.Is(e,sql.ErrNoRows){return nil,ErrNotFound};if e!=nil{return nil,e};if sender!=viewer{if e=lockPeerPair(ctx,tx,viewer,sender);e!=nil{return nil,e};blocked,e:=blockedBetween(ctx,tx,viewer,sender);if e!=nil{return nil,e};if blocked{return nil,ErrNotFound}}
   switch a.Action{
   case "report":if sender==viewer||!map[string]bool{"spam":true,"harassment":true,"privacy":true,"other":true}[a.Reason]{return nil,ErrInvalid};_,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.potopoly_chat_reports(room_id,sequence,actor,reason) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING",id,a.Sequence,viewer,a.Reason)
   case "hide":if a.Reason!=""{return nil,ErrInvalid};global:=sender==viewer||target==""&&r.Host==viewer;_,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.potopoly_chat_hidden(room_id,sequence,actor,global_hide) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING",id,a.Sequence,viewer,global)
   default:return nil,ErrInvalid
   };if e!=nil{return nil,e}
  }
 }
 rows,e:=tx.QueryContext(ctx,`SELECT m.sequence,m.sender,COALESCE(m.target::text,''),p.display_name,m.body,m.created_at FROM bg_account_social.potopoly_chat m JOIN bg_account_social.members p ON p.subject=m.sender WHERE m.room_id=$1 AND (m.target IS NULL OR ((m.target=$2 OR m.sender=$2) AND m.match_id::text=$3)) AND NOT EXISTS(SELECT 1 FROM bg_account_social.potopoly_chat_hidden h WHERE h.room_id=m.room_id AND h.sequence=m.sequence AND (h.global_hide OR h.actor=$2)) AND NOT EXISTS(SELECT 1 FROM bg_account_social.blocks b WHERE (b.blocker=$2 AND b.blocked IN (m.sender,m.target)) OR (b.blocked=$2 AND b.blocker IN (m.sender,m.target))) ORDER BY m.sequence DESC LIMIT 50`,id,viewer,r.MatchID);if e!=nil{return nil,e};out:=[]PotopolyMessage{};for rows.Next(){var v PotopolyMessage;if e=rows.Scan(&v.Sequence,&v.Sender,&v.Target,&v.Name,&v.Body,&v.CreatedAt);e!=nil{rows.Close();return nil,e};out=append(out,v)};e=rows.Err();rows.Close();if e!=nil{return nil,e};for i,j:=0,len(out)-1;i<j;i,j=i+1,j-1{out[i],out[j]=out[j],out[i]};return out,tx.Commit()
}
func(s *Store) ReadyPotopolySocial(ctx context.Context)error{
 var ok bool;e:=s.DB.QueryRowContext(ctx,`SELECT (SELECT bool_and(COALESCE(has_table_privilege(current_user,to_regclass(t),'SELECT'),false) AND COALESCE(has_table_privilege(current_user,to_regclass(t),'INSERT'),false) AND NOT COALESCE(has_any_column_privilege(current_user,to_regclass(t),'UPDATE'),false) AND NOT COALESCE(has_table_privilege(current_user,to_regclass(t),'DELETE,TRUNCATE'),false)) FROM unnest(ARRAY['bg_account_social.potopoly_social_facts','bg_account_social.potopoly_results','bg_account_social.potopoly_chat','bg_account_social.potopoly_chat_reports','bg_account_social.potopoly_chat_hidden','bg_account_social.potopoly_shares']) t) AND has_table_privilege(current_user,'bg_account_social.potopoly_rank_consent','SELECT') AND has_table_privilege(current_user,'bg_account_social.potopoly_rank_consent','INSERT') AND has_column_privilege(current_user,'bg_account_social.potopoly_rank_consent','enabled','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.potopoly_rank_consent','subject','UPDATE') AND NOT has_table_privilege(current_user,'bg_account_social.potopoly_rank_consent','UPDATE,DELETE,TRUNCATE')`).Scan(&ok);if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}
