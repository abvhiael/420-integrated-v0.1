package social

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "errors"
 "sort"
 "time"
 mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall"
)

type MahjongMatches struct{Store *Store}
type MahjongSeat struct{Seat int `json:"seat"`;Subject string `json:"subject,omitempty"`;Difficulty string `json:"difficulty,omitempty"`}
type MahjongView struct{
 ID string `json:"id"`;RoomID string `json:"roomId"`;Revision int64 `json:"revision"`;RulesetBlob string `json:"rulesetBlob"`;Seats []MahjongSeat `json:"seats"`;ClaimDeadline *time.Time `json:"claimDeadline"`;State mj.SeatProjection `json:"state"`
}
type mahjongRecord struct{id,room,phase,rule string;rev int64;state mj.MatchSnapshot;digest []byte;deadline,work *time.Time;seats []MahjongSeat}
type MahjongAction struct{RequestID string `json:"requestId"`;ExpectedRevision int64 `json:"expectedRevision"`;HandNumber int `json:"handNumber"`;Action string `json:"action"`;Command json.RawMessage `json:"command,omitempty"`}
const mjMaxRevision int64=9007199254740991
const mjClaimDuration=30*time.Second

func (h *Handler) EnableMahjong(ctx context.Context)error{
 if h==nil||h.Store==nil||h.Rooms==nil||h.Rooms.Store!=h.Store||h.Mahjong!=nil{return ErrInvalid}
 if e:=h.Store.ReadyMahjong(ctx);e!=nil{return e};if e:=h.Store.ReadyMahjongSocial(ctx);e!=nil{return e};h.Mahjong=&MahjongMatches{h.Store};return nil
}
func(s *Store)ReadyMahjong(ctx context.Context)error{
 // Never grant deletion or mutation of seats, commands or settlements.
 var ok bool
 e:=s.DB.QueryRowContext(ctx,`SELECT
 has_table_privilege(current_user,'bg_account_social.mahjong_matches','SELECT') AND
 has_table_privilege(current_user,'bg_account_social.mahjong_matches','INSERT') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_matches','revision','UPDATE') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_matches','phase','UPDATE') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_matches','state','UPDATE') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_matches','digest','UPDATE') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_matches','claim_deadline','UPDATE') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_matches','work_at','UPDATE') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_matches','updated_at','UPDATE') AND
 NOT has_table_privilege(current_user,'bg_account_social.mahjong_matches','UPDATE,DELETE,TRUNCATE') AND
 NOT has_column_privilege(current_user,'bg_account_social.mahjong_matches','room_id','UPDATE') AND
 NOT has_column_privilege(current_user,'bg_account_social.mahjong_matches','ruleset_blob','UPDATE') AND
 NOT has_column_privilege(current_user,'bg_account_social.mahjong_matches','id','UPDATE') AND
 NOT has_column_privilege(current_user,'bg_account_social.mahjong_matches','created_at','UPDATE') AND
 (SELECT bool_and(has_table_privilege(current_user,t,'SELECT') AND has_table_privilege(current_user,t,'INSERT') AND NOT has_any_column_privilege(current_user,t,'UPDATE') AND NOT has_table_privilege(current_user,t,'DELETE,TRUNCATE'))
 FROM unnest(ARRAY['bg_account_social.mahjong_seats','bg_account_social.mahjong_commands','bg_account_social.mahjong_settlements']) AS x(t))`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}
func mjEncode(s mj.MatchSnapshot)([]byte,[]byte,error){b,e:=mj.CanonicalEngineJSON(s);if e!=nil{return nil,nil,e};d:=sha256.Sum256(b);return b,d[:],nil}
func mjSeat(r mahjongRecord,viewer string)int{for _,s:=range r.seats{if s.Subject==viewer&&viewer!=""{return s.Seat}};return -1}
func mjView(r mahjongRecord,viewer string)(MahjongView,error){
 seat:=mjSeat(r,viewer);if seat<0{return MahjongView{},ErrNotFound}
 v,e:=mj.ProjectSeat(r.state,seat);if e!=nil{return MahjongView{},ErrUnavailable}
 return MahjongView{r.id,r.room,r.rev,r.rule,r.seats,r.deadline,v},nil
}
func mjSeatsValid(seats []MahjongSeat)bool{
 if len(seats)!=4{return false};seen:=map[string]bool{};human:=0
 for i,s:=range seats{if s.Seat!=i{return false};if s.Subject!=""{if !uuid.MatchString(s.Subject)||s.Difficulty!=""||seen[s.Subject]{return false};seen[s.Subject]=true;human++}else if s.Difficulty!="easy"&&s.Difficulty!="medium"&&s.Difficulty!="hard"{return false}}
 return human>0
}
func mjRead(ctx context.Context,tx *sql.Tx,id string)(mahjongRecord,error){
 var r mahjongRecord;var raw []byte
 e:=tx.QueryRowContext(ctx,`SELECT id,room_id,phase,ruleset_blob,revision,state,digest,claim_deadline,work_at FROM bg_account_social.mahjong_matches WHERE id=$1 FOR UPDATE`,id).Scan(&r.id,&r.room,&r.phase,&r.rule,&r.rev,&raw,&r.digest,&r.deadline,&r.work)
 if errors.Is(e,sql.ErrNoRows){return r,ErrNotFound};if e!=nil{return r,e}
 if r.rule!=mj.RulesetBlob||json.Unmarshal(raw,&r.state)!=nil||r.phase!=r.state.Phase{return r,ErrUnavailable}
 _,digest,e:=mjEncode(r.state);if e!=nil||!bytes.Equal(digest,r.digest){return r,ErrUnavailable}
 if _,e=mj.RestoreMatch(r.state);e!=nil{return r,ErrUnavailable}
 var last []byte
 if e=tx.QueryRowContext(ctx,`SELECT after_digest FROM bg_account_social.mahjong_commands WHERE match_id=$1 AND revision=$2`,id,r.rev).Scan(&last);e!=nil||!bytes.Equal(last,digest){return r,ErrUnavailable}
 rows,e:=tx.QueryContext(ctx,`SELECT seat,subject,difficulty FROM bg_account_social.mahjong_seats WHERE match_id=$1 ORDER BY seat`,id);if e!=nil{return r,e}
 for rows.Next(){var s MahjongSeat;var a,b sql.NullString;if e=rows.Scan(&s.Seat,&a,&b);e!=nil{rows.Close();return r,e};s.Subject=a.String;s.Difficulty=b.String;r.seats=append(r.seats,s)}
 e=rows.Err();rows.Close();if e!=nil{return r,e};if !mjSeatsValid(r.seats){return r,ErrUnavailable}
 if (r.state.Hand.Window!=nil)!=(r.deadline!=nil){return r,ErrUnavailable}
 return r,nil
}
func mjBotSeat(r mahjongRecord)int{
 if r.state.Phase!="playing"{return -1};h:=r.state.Hand
 if h.Window!=nil{for n:=1;n<4;n++{i:=(h.Window.From+n)%4;if r.seats[i].Difficulty!=""&&h.Window.Responses[i]==nil{return i}};return -1}
 if r.seats[h.Turn].Difficulty!=""{return h.Turn};return -1
}
func mjSchedule(r *mahjongRecord,previous mj.MatchSnapshot,now time.Time){
 if r.state.Hand.Window==nil{r.deadline=nil}else if previous.Hand.Window==nil||previous.HandNumber!=r.state.HandNumber||previous.Hand.Window.Token!=r.state.Hand.Window.Token{d:=now.Add(mjClaimDuration);r.deadline=&d}
 r.work=r.deadline
 if mjBotSeat(*r)>=0{d:=now.Add(150*time.Millisecond);if r.work==nil||d.Before(*r.work){r.work=&d}}
}
func mjJournal(ctx context.Context,tx *sql.Tx,r mahjongRecord,requestID,kind string,seat *int,raw []byte,requestDigest,before []byte)error{
 _,e:=tx.ExecContext(ctx,`INSERT INTO bg_account_social.mahjong_commands(match_id,revision,request_id,actor_seat,kind,command,request_digest,before_digest,after_digest) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,r.id,r.rev,requestID,seat,kind,string(raw),requestDigest,before,r.digest);return e
}
func mjSettlement(ctx context.Context,tx *sql.Tx,r mahjongRecord,previous int)error{
 if len(r.state.History)==previous{return nil};if len(r.state.History)!=previous+1{return ErrUnavailable}
 h:=r.state.History[previous];raw,e:=json.Marshal(h);if e!=nil{return e}
 _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.mahjong_settlements(match_id,hand_number,revision,result) VALUES($1,$2,$3,$4)`,r.id,h.HandNumber,r.rev,string(raw));return e
}
func (s *MahjongMatches) Start(ctx context.Context,viewer,roomID string)(MahjongView,error){
 var empty MahjongView;if !uuid.MatchString(viewer)||!uuid.MatchString(roomID){return empty,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback()
 room,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",roomID))
 if errors.Is(e,sql.ErrNoRows){return empty,ErrNotFound};if e!=nil{return empty,e};if room.Host!=viewer||room.GameID!="mahjong"{return empty,ErrNotFound}
 if room.Status=="in_game"||room.Status=="completed"{var id string;if e=tx.QueryRowContext(ctx,"SELECT id FROM bg_account_social.mahjong_matches WHERE room_id=$1",roomID).Scan(&id);e!=nil{return empty,ErrConflict};tx.Rollback();return s.Get(ctx,viewer,id)}
 if room.Status!="ready"||room.SeatCount!=4{return empty,ErrConflict}
 rows,e:=tx.QueryContext(ctx,"SELECT seat_index,controller,subject,difficulty FROM bg_account_social.classic_room_seats WHERE room_id=$1 ORDER BY seat_index",roomID);if e!=nil{return empty,e}
 r:=mahjongRecord{room:roomID,rule:mj.RulesetBlob,rev:1}
 for rows.Next(){var seat MahjongSeat;var controller string;var sub,diff sql.NullString;if e=rows.Scan(&seat.Seat,&controller,&sub,&diff);e!=nil{rows.Close();return empty,e};seat.Subject=sub.String;seat.Difficulty=diff.String;if controller!="human"&&controller!="bot"{rows.Close();return empty,ErrConflict};if (controller=="human")!=(seat.Subject!=""){rows.Close();return empty,ErrConflict};r.seats=append(r.seats,seat)}
 e=rows.Err();rows.Close();if e!=nil{return empty,e};if !mjSeatsValid(r.seats)||mjSeat(r,viewer)<0{return empty,ErrConflict}
 // Take every participant-pair lock in globally consistent subject order, not seat order.
 peers:=[]string{};for _,seat:=range r.seats{if seat.Subject!=""{peers=append(peers,seat.Subject)}};sort.Strings(peers)
 for i,a:=range peers{for _,b:=range peers[i+1:]{if e=lockPeerPair(ctx,tx,a,b);e!=nil{return empty,e};blocked,e:=blockedBetween(ctx,tx,a,b);if e!=nil{return empty,e};if blocked{return empty,ErrForbidden}}}
 m,e:=mj.NewSecureMatch();if e!=nil{return empty,e};r.state,e=m.Snapshot();if e!=nil{return empty,e};r.phase=r.state.Phase;r.id,e=newID();if e!=nil{return empty,e}
 data,digest,e:=mjEncode(r.state);if e!=nil{return empty,e};r.digest=digest
 var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return empty,e};mjSchedule(&r,mj.MatchSnapshot{},now)
 _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.mahjong_matches(id,room_id,ruleset_blob,revision,phase,state,digest,claim_deadline,work_at) VALUES($1,$2,$3,1,$4,$5,$6,$7,$8)`,r.id,r.room,r.rule,r.phase,string(data),r.digest,r.deadline,r.work);if e!=nil{return empty,e}
 for _,a:=range r.seats{var sub,diff any;if a.Subject!=""{sub=a.Subject}else{diff=a.Difficulty};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.mahjong_seats(match_id,seat,subject,difficulty) VALUES($1,$2,$3,$4)",r.id,a.Seat,sub,diff);e!=nil{return empty,e}}
 startID,e:=newID();if e!=nil{return empty,e};d:=sha256.Sum256([]byte("start"));seat:=mjSeat(r,viewer)
 genesis,e:=json.Marshal(map[string]any{"dealer":r.state.InitialDealer,"wall":r.state.Hand.Wall});if e!=nil{return empty,e}
 if e=mjJournal(ctx,tx,r,startID,"start",&seat,genesis,d[:],nil);e!=nil{return empty,e};if e=mjSettlement(ctx,tx,r,0);e!=nil{return empty,e}
 status:="in_game";if r.phase=="complete"{status="completed"}
 if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status=$2,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",roomID,status);e!=nil{return empty,e}
 v,e:=mjView(r,viewer);if e!=nil{return empty,e};if e=tx.Commit();e!=nil{return empty,e};return v,nil
}
func(s *MahjongMatches)Get(ctx context.Context,viewer,id string)(MahjongView,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(id){return MahjongView{},ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return MahjongView{},e};defer tx.Rollback()
 // Membership before loading any private snapshot.
 var member bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.mahjong_seats WHERE match_id=$1 AND subject=$2)",id,viewer).Scan(&member);e!=nil{return MahjongView{},e};if !member{return MahjongView{},ErrNotFound}
 r,e:=mjRead(ctx,tx,id);if e!=nil{return MahjongView{},e};return mjView(r,viewer)
}
func(s *MahjongMatches)List(ctx context.Context,viewer string)([]map[string]any,error){
 out:=[]map[string]any{};if !uuid.MatchString(viewer){return nil,ErrInvalid}
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT m.id,m.room_id,m.revision,CASE WHEN EXISTS(SELECT 1 FROM bg_account_social.mahjong_abandoned a WHERE a.match_id=m.id) THEN 'abandoned' ELSE m.phase END FROM bg_account_social.mahjong_matches m JOIN bg_account_social.mahjong_seats s ON s.match_id=m.id WHERE s.subject=$1 ORDER BY m.updated_at DESC,m.id LIMIT 100`,viewer);if e!=nil{return nil,e};defer rows.Close()
 for rows.Next(){var id,room,phase string;var rev int64;if e=rows.Scan(&id,&room,&rev,&phase);e!=nil{return nil,e};out=append(out,map[string]any{"id":id,"roomId":room,"revision":rev,"phase":phase})};return out,rows.Err()
}
func mjStrictCommand(raw []byte)(mj.HandCommand,error){
 var c mj.HandCommand
 // The same ingress duplicate-key and field policy used by the service.
 req,err:=newMahjongJSONRequest(raw);if err!=nil{return c,ErrInvalid}
 if strictJSON(req,&c)!=nil{return c,ErrInvalid}
 var obj map[string]json.RawMessage;if json.Unmarshal(raw,&obj)!=nil||obj["seat"]==nil||string(obj["seat"])=="null"{return c,ErrInvalid}
 canonical,e:=json.Marshal(c);if e!=nil{return c,ErrInvalid};var expected map[string]json.RawMessage;_ =json.Unmarshal(canonical,&expected)
 if len(obj)!=len(expected){return c,ErrInvalid};for k:=range obj{if _,ok:=expected[k];!ok{return c,ErrInvalid}}
 return c,nil
}
func mjLegal(s mj.MatchSnapshot,c mj.HandCommand)bool{
 a,e:=mj.LegalMatchActions(s,c.Seat);if e!=nil{return false};x,e:=mj.CanonicalEngineJSON(c);if e!=nil{return false}
 for _,b:=range a{y,e:=mj.CanonicalEngineJSON(b);if e==nil&&bytes.Equal(x,y){return true}};return false
}
func mjAdvance(ctx context.Context,tx *sql.Tx,r *mahjongRecord,kind string,seat *int,raw []byte,requestID string,requestDigest []byte,now time.Time)error{
 if r.rev>=mjMaxRevision{return ErrConflict}
 prev:=r.state;before:=r.digest;m,e:=mj.RestoreMatch(prev);if e!=nil{return ErrUnavailable}
 switch kind{
 case "next":r.state,e=m.Next(prev.HandNumber)
 case "expire":if prev.Hand.Window==nil||r.deadline==nil||now.Before(*r.deadline){return ErrConflict};r.state,e=m.Expire(prev.HandNumber,prev.Hand.Window.Token)
 case "human","computer":
  c,err:=mjStrictCommand(raw);if err!=nil||seat==nil||c.Seat!=*seat||!mjLegal(prev,c){return ErrInvalid};r.state,e=m.Apply(prev.HandNumber,c)
 default:return ErrInvalid
 }
 if e!=nil{return ErrInvalid};if _,e=mj.RestoreMatch(r.state);e!=nil{return ErrUnavailable}
 data,digest,e:=mjEncode(r.state);if e!=nil{return e};r.rev++;r.digest=digest;r.phase=r.state.Phase;mjSchedule(r,prev,now)
 result,e:=tx.ExecContext(ctx,`UPDATE bg_account_social.mahjong_matches SET revision=$2,phase=$3,state=$4,digest=$5,claim_deadline=$6,work_at=$7,updated_at=clock_timestamp() WHERE id=$1 AND revision=$8`,r.id,r.rev,r.phase,string(data),r.digest,r.deadline,r.work,r.rev-1);if e!=nil{return e};if n,e:=result.RowsAffected();e!=nil||n!=1{return ErrConflict}
 journal:=raw;if kind=="next"{journal,e=json.Marshal(map[string]any{"wall":r.state.Hand.Wall,"handNumber":r.state.HandNumber});if e!=nil{return e}}else if kind=="expire"{journal,e=json.Marshal(map[string]any{"window":prev.Hand.Window.Token,"handNumber":prev.HandNumber});if e!=nil{return e}}
 if e=mjJournal(ctx,tx,*r,requestID,kind,seat,journal,requestDigest,before);e!=nil{return e};if e=mjSettlement(ctx,tx,*r,len(prev.History));e!=nil{return e}
 if r.phase=="complete"{if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='completed',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",r.room);e!=nil{return e}}
 return nil
}
func(s *MahjongMatches)Act(ctx context.Context,viewer,id string,a MahjongAction)(MahjongView,error){
 var empty MahjongView;if !uuid.MatchString(viewer)||!uuid.MatchString(id)||!uuid.MatchString(a.RequestID)||a.ExpectedRevision<1||a.ExpectedRevision>mjMaxRevision||a.HandNumber<1||(a.Action!="move"&&a.Action!="next"){return empty,ErrInvalid}
 var c mj.HandCommand;var e error;if a.Action=="move"{c,e=mjStrictCommand(a.Command);if e!=nil{return empty,e}}else if len(a.Command)!=0{return empty,ErrInvalid}
 // Digest a canonical request; retries cannot alter actor, command or revision.
 envelope,_:=json.Marshal(struct{Viewer string;Revision int64;Number int;Action string;Command mj.HandCommand}{viewer,a.ExpectedRevision,a.HandNumber,a.Action,c});hash:=sha256.Sum256(envelope)
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback()
 var member bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.mahjong_seats WHERE match_id=$1 AND subject=$2)",id,viewer).Scan(&member);e!=nil{return empty,e};if !member{return empty,ErrNotFound}
 r,e:=mjRead(ctx,tx,id);if e!=nil{return empty,e};seat:=mjSeat(r,viewer);if seat<0{return empty,ErrNotFound}
 var old []byte;var actor sql.NullInt64
 e=tx.QueryRowContext(ctx,"SELECT request_digest,actor_seat FROM bg_account_social.mahjong_commands WHERE match_id=$1 AND request_id=$2",id,a.RequestID).Scan(&old,&actor)
 if e==nil{if !actor.Valid||int(actor.Int64)!=seat||!bytes.Equal(old,hash[:]){return empty,ErrConflict};return mjView(r,viewer)}
 if !errors.Is(e,sql.ErrNoRows){return empty,e}
 if stopped,e:=mjAbandoned(ctx,tx,id);e!=nil{return empty,e}else if stopped{return empty,ErrConflict}
 if r.rev!=a.ExpectedRevision||r.state.HandNumber!=a.HandNumber{return empty,ErrConflict}
 var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return empty,e}
 if r.deadline!=nil&&!now.Before(*r.deadline){return empty,ErrConflict}
 kind:="human";raw:=[]byte(a.Command);if a.Action=="next"{kind="next";raw=[]byte("{}")}else if c.Seat!=seat{return empty,ErrForbidden}
 if e=mjAdvance(ctx,tx,&r,kind,&seat,raw,a.RequestID,hash[:],now);e!=nil{return empty,e}
 v,e:=mjView(r,viewer);if e!=nil{return empty,e};if e=tx.Commit();e!=nil{return empty,e};return v,nil
}
func(s *MahjongMatches)Sweep(ctx context.Context)error{
 // Durable due index; one locked transition per table per sweep. No private
 // state is logged and simultaneous workers serialize through row locks.
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT id FROM bg_account_social.mahjong_matches WHERE work_at<=clock_timestamp() ORDER BY work_at,id LIMIT 32");if e!=nil{return e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 var failed bool;for _,id:=range ids{if ctx.Err()!=nil{return ctx.Err()};if e=s.sweepOne(ctx,id);e!=nil{failed=true}};if failed{return ErrUnavailable};return nil
}
func(s *MahjongMatches)sweepOne(ctx context.Context,id string)error{
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 r,e:=mjRead(ctx,tx,id);if e!=nil{return e};if stopped,e:=mjAbandoned(ctx,tx,id);e!=nil{return e}else if stopped{return nil};var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return e};if r.work==nil||now.Before(*r.work){return nil}
 kind:="expire";var seat *int;raw:=[]byte("{}")
 if r.deadline==nil||now.Before(*r.deadline){i:=mjBotSeat(r);if i<0{return ErrUnavailable};p,e:=mj.ProjectSeat(r.state,i);if e!=nil{return e};c,e:=mj.ChooseComputer(p,r.seats[i].Difficulty);if e!=nil{return e};raw,e=json.Marshal(c);if e!=nil{return e};kind="computer";seat=&i}
 rid,e:=newID();if e!=nil{return e};digest:=sha256.Sum256(append([]byte(kind+":"),raw...))
 if e=mjAdvance(ctx,tx,&r,kind,seat,raw,rid,digest[:],now);e!=nil{return e};return tx.Commit()
}
