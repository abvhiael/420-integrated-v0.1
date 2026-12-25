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
 sp "github.com/420integrated/420-integrated/packages/spadesdeck"
)
type SpadesMatches struct{Store *Store}
type SpadesSeat struct{Seat int `json:"seat"`;Subject string `json:"subject,omitempty"`;Difficulty string `json:"difficulty,omitempty"`}
type SpadesView struct{ID string `json:"id"`;RoomID string `json:"roomId"`;Revision int64 `json:"revision"`;Seat int `json:"seat"`;Seats []SpadesSeat `json:"seats"`;State sp.MatchView `json:"state"`}
type SpadesAction struct{RequestID string `json:"requestId"`;ExpectedRevision int64 `json:"expectedRevision"`;HandNumber int `json:"handNumber"`;Action string `json:"action"`;Bid *int `json:"bid,omitempty"`;Card string `json:"card,omitempty"`}
type spadesRecord struct{id,room,phase string;rev int64;state sp.DurableSnapshot;digest []byte;seats []SpadesSeat;work *time.Time;engine *sp.Match}

func(h *Handler) EnableSpades(ctx context.Context)error{
 if h==nil||h.Store==nil||h.Rooms==nil||h.Rooms.Store!=h.Store||h.Spades!=nil{return ErrInvalid}
 if e:=h.Store.ReadySpades(ctx);e!=nil{return e};if e:=h.Store.ReadySpadesSocial(ctx);e!=nil{return e};h.Spades=&SpadesMatches{h.Store};return nil
}
func(s *Store)ReadySpades(ctx context.Context)error{
 var ok bool
 e:=s.DB.QueryRowContext(ctx,`SELECT
 has_table_privilege(current_user,'bg_account_social.spades_matches','SELECT') AND has_table_privilege(current_user,'bg_account_social.spades_matches','INSERT') AND
 (SELECT bool_and(has_column_privilege(current_user,'bg_account_social.spades_matches',c,'UPDATE')) FROM unnest(ARRAY['revision','phase','state','digest','work_at','updated_at']) c) AND
 NOT has_table_privilege(current_user,'bg_account_social.spades_matches','UPDATE,DELETE,TRUNCATE') AND
 has_table_privilege(current_user,'bg_account_social.spades_ready','SELECT') AND has_table_privilege(current_user,'bg_account_social.spades_ready','INSERT') AND has_column_privilege(current_user,'bg_account_social.spades_ready','revision','UPDATE') AND has_column_privilege(current_user,'bg_account_social.spades_ready','ready','UPDATE') AND NOT has_table_privilege(current_user,'bg_account_social.spades_ready','UPDATE,DELETE,TRUNCATE') AND NOT has_column_privilege(current_user,'bg_account_social.spades_ready','room_id','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.spades_ready','subject','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.spades_matches','id','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.spades_matches','room_id','UPDATE') AND
 (SELECT bool_and(has_table_privilege(current_user,t,'SELECT') AND has_table_privilege(current_user,t,'INSERT') AND NOT has_any_column_privilege(current_user,t,'UPDATE') AND NOT has_table_privilege(current_user,t,'DELETE,TRUNCATE')) FROM unnest(ARRAY['bg_account_social.spades_seats','bg_account_social.spades_events','bg_account_social.spades_hands','bg_account_social.spades_results']) t)`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}
func spadesEncode(s sp.DurableSnapshot)([]byte,[]byte,error){b,e:=json.Marshal(s);if e!=nil{return nil,nil,e};h:=sha256.Sum256(b);return b,h[:],nil}
func spadesSeat(r spadesRecord,viewer string)int{for _,s:=range r.seats{if viewer!=""&&s.Subject==viewer{return s.Seat}};return -1}
func validSpadesSeats(seats []SpadesSeat)bool{
 if len(seats)!=4{return false};seen:=map[string]bool{};for i,s:=range seats{if i!=s.Seat{return false};if s.Subject!=""{if !uuid.MatchString(s.Subject)||seen[s.Subject]||s.Difficulty!=""{return false};seen[s.Subject]=true}else if s.Difficulty!="easy"&&s.Difficulty!="medium"&&s.Difficulty!="hard"{return false}}
 return len(seen)>0
}
func spadesProject(r spadesRecord,viewer string)(SpadesView,error){
 seat:=spadesSeat(r,viewer);if seat<0{return SpadesView{},ErrNotFound}
 v,e:=r.engine.Project(seat);if e!=nil{return SpadesView{},ErrUnavailable}
 return SpadesView{r.id,r.room,r.rev,seat,r.seats,v},nil
}
func spadesTurn(m *sp.Match)(int,error){v,e:=m.Project(0);if e!=nil{return -1,e};switch a:=v.Active.(type){case sp.BiddingView:return a.Turn,nil;case sp.TrickView:if a.Turn!=nil{return *a.Turn,nil}};return -1,nil}
func spadesSchedule(r *spadesRecord,now time.Time)error{seat,e:=spadesTurn(r.engine);if e!=nil{return e};r.work=nil;if seat>=0&&r.seats[seat].Difficulty!=""{d:=now.Add(150*time.Millisecond);r.work=&d};return nil}
func spadesRead(ctx context.Context,tx *sql.Tx,id string)(spadesRecord,error){return spadesReadMode(ctx,tx,id,false)}
// Only the trusted bot worker may skip a contended match; human mutations retain row-lock serialization.
func spadesReadMode(ctx context.Context,tx *sql.Tx,id string,skipLocked bool)(spadesRecord,error){
 var r spadesRecord;var raw []byte
 q:="SELECT id,room_id,revision,phase,state,digest,work_at FROM bg_account_social.spades_matches WHERE id=$1 FOR UPDATE"
 if skipLocked{q+=" SKIP LOCKED"}
 e:=tx.QueryRowContext(ctx,q,id).Scan(&r.id,&r.room,&r.rev,&r.phase,&raw,&r.digest,&r.work)
 if errors.Is(e,sql.ErrNoRows){return r,ErrNotFound};if e!=nil{return r,e}
 if len(raw)>2<<20||json.Unmarshal(raw,&r.state)!=nil||r.state.ID!=id||r.state.Version+1!=r.rev||r.state.Phase!=r.phase{return r,ErrUnavailable}
 _,digest,e:=spadesEncode(r.state);if e!=nil||!bytes.Equal(digest,r.digest){return r,ErrUnavailable}
 r.engine,e=sp.RestoreDurableMatch(r.state);if e!=nil{return r,ErrUnavailable}
 var last []byte;if e=tx.QueryRowContext(ctx,`SELECT after_digest FROM bg_account_social.spades_events WHERE match_id=$1 AND revision=$2`,id,r.rev).Scan(&last);e!=nil||!bytes.Equal(last,r.digest){return r,ErrUnavailable}
 rows,e:=tx.QueryContext(ctx,`SELECT seat,subject,difficulty FROM bg_account_social.spades_seats WHERE match_id=$1 ORDER BY seat`,id);if e!=nil{return r,e}
 for rows.Next(){var s SpadesSeat;var sub,diff sql.NullString;if e=rows.Scan(&s.Seat,&sub,&diff);e!=nil{rows.Close();return r,e};s.Subject=sub.String;s.Difficulty=diff.String;r.seats=append(r.seats,s)};e=rows.Err();rows.Close();if e!=nil{return r,e};if !validSpadesSeats(r.seats){return r,ErrUnavailable}
 turn,e:=spadesTurn(r.engine);if e!=nil||(r.work!=nil)!=(turn>=0&&r.seats[turn].Difficulty!=""){return r,ErrUnavailable};return r,nil
}
func spadesMember(ctx context.Context,tx *sql.Tx,id,viewer string)error{var member bool;e:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.spades_seats WHERE match_id=$1 AND subject=$2)`,id,viewer).Scan(&member);if e!=nil{return e};if !member{return ErrNotFound};return nil}
func spadesEvent(ctx context.Context,tx *sql.Tx,r spadesRecord,request,kind string,seat int,command []byte,hash,before []byte)error{
 _,e:=tx.ExecContext(ctx,`INSERT INTO bg_account_social.spades_events(match_id,revision,request_id,actor_seat,kind,command,request_digest,before_digest,after_digest) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,r.id,r.rev,request,seat,kind,string(command),hash,before,r.digest);return e
}
func(s *SpadesMatches) Start(ctx context.Context,viewer,roomID string)(SpadesView,error){
 var empty SpadesView;if !uuid.MatchString(viewer)||!uuid.MatchString(roomID){return empty,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback()
 room,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",roomID))
 if errors.Is(e,sql.ErrNoRows){return empty,ErrNotFound};if e!=nil{return empty,e};if room.Host!=viewer||room.GameID!="spades"{return empty,ErrNotFound}
 if room.Status=="in_game"||room.Status=="completed"{var id string;if e=tx.QueryRowContext(ctx,`SELECT id FROM bg_account_social.spades_matches WHERE room_id=$1`,roomID).Scan(&id);e!=nil{return empty,ErrConflict};tx.Rollback();return s.Get(ctx,viewer,id)}
 if room.Status!="ready"||room.SeatCount!=4{return empty,ErrConflict}
 r:=spadesRecord{room:roomID,rev:1}
 rows,e:=tx.QueryContext(ctx,`SELECT seat_index,controller,subject,difficulty,team FROM bg_account_social.classic_room_seats WHERE room_id=$1 ORDER BY seat_index`,roomID);if e!=nil{return empty,e}
 for rows.Next(){var a SpadesSeat;var ctl string;var sub,diff sql.NullString;var team int;if e=rows.Scan(&a.Seat,&ctl,&sub,&diff,&team);e!=nil{rows.Close();return empty,e};a.Subject=sub.String;a.Difficulty=diff.String;if team!=a.Seat%2||(ctl!="human"&&ctl!="bot")||(ctl=="human")!=(a.Subject!=""){rows.Close();return empty,ErrConflict};r.seats=append(r.seats,a)};e=rows.Err();rows.Close();if e!=nil{return empty,e};if !validSpadesSeats(r.seats)||spadesSeat(r,viewer)<0{return empty,ErrConflict}
 var consent int;if e=tx.QueryRowContext(ctx,`SELECT count(*) FROM bg_account_social.classic_room_seats s JOIN bg_account_social.spades_ready a ON a.room_id=s.room_id AND a.subject=s.subject WHERE s.room_id=$1 AND s.controller='human' AND a.revision=$2 AND a.ready`,roomID,room.Revision).Scan(&consent);e!=nil{return empty,e}
 peers:=[]string{};for _,a:=range r.seats{if a.Subject!=""{peers=append(peers,a.Subject)}};sort.Strings(peers);if consent!=len(peers){return empty,ErrConflict}
 for i,a:=range peers{for _,b:=range peers[i+1:]{if e=lockPeerPair(ctx,tx,a,b);e!=nil{return empty,e};blocked,e:=blockedBetween(ctx,tx,a,b);if e!=nil{return empty,e};if blocked{return empty,ErrForbidden}}}
 r.id,e=newID();if e!=nil{return empty,e};r.engine,e=sp.NewMatch(r.id);if e!=nil{return empty,e};r.state,e=r.engine.DurableSnapshot();if e!=nil{return empty,e};r.phase=r.state.Phase
 raw,digest,e:=spadesEncode(r.state);if e!=nil{return empty,e};r.digest=digest;var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return empty,e};if e=spadesSchedule(&r,now);e!=nil{return empty,e}
 if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.spades_matches(id,room_id,revision,phase,state,digest,work_at) VALUES($1,$2,1,$3,$4,$5,$6)`,r.id,r.room,r.phase,string(raw),r.digest,r.work);e!=nil{return empty,e}
 for _,a:=range r.seats{var sub,diff any;if a.Subject!=""{sub=a.Subject}else{diff=a.Difficulty};if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.spades_seats(match_id,seat,subject,difficulty) VALUES($1,$2,$3,$4)`,r.id,a.Seat,sub,diff);e!=nil{return empty,e}}
 rid,e:=newID();if e!=nil{return empty,e};hash:=sha256.Sum256([]byte("start"));genesis,e:=json.Marshal(r.state.Bidding.Deal);if e!=nil{return empty,e};if e=spadesEvent(ctx,tx,r,rid,"start",spadesSeat(r,viewer),genesis,hash[:],nil);e!=nil{return empty,e}
 if _,e=tx.ExecContext(ctx,`UPDATE bg_account_social.classic_rooms SET status='in_game',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`,r.room);e!=nil{return empty,e}
 v,e:=spadesProject(r,viewer);if e!=nil{return empty,e};if e=tx.Commit();e!=nil{return empty,e};return v,nil
}
func(s *SpadesMatches)Get(ctx context.Context,viewer,id string)(SpadesView,error){
 var empty SpadesView;if !uuid.MatchString(viewer)||!uuid.MatchString(id){return empty,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback();if e=spadesMember(ctx,tx,id,viewer);e!=nil{return empty,e};r,e:=spadesRead(ctx,tx,id);if e!=nil{return empty,e};return spadesProject(r,viewer)
}
func(s *SpadesMatches)List(ctx context.Context,viewer string)([]map[string]any,error){
 if !uuid.MatchString(viewer){return nil,ErrInvalid}
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT m.id,m.room_id,m.revision,m.phase FROM bg_account_social.spades_matches m JOIN bg_account_social.spades_seats s ON s.match_id=m.id WHERE s.subject=$1 ORDER BY m.updated_at DESC,m.id LIMIT 100`,viewer);if e!=nil{return nil,e};defer rows.Close();out:=[]map[string]any{}
 for rows.Next(){var id,room,phase string;var rev int64;if e=rows.Scan(&id,&room,&rev,&phase);e!=nil{return nil,e};out=append(out,map[string]any{"id":id,"roomId":room,"revision":rev,"phase":phase})};return out,rows.Err()
}
func validSpadesAction(a SpadesAction)bool{
 if !uuid.MatchString(a.RequestID)||a.ExpectedRevision<1||a.ExpectedRevision>9007199254740991||a.HandNumber<1||a.HandNumber>200{return false}
 switch a.Action{case "bid":return a.Bid!=nil&&*a.Bid>=0&&*a.Bid<=13&&a.Card=="";case "play":return a.Bid==nil&&sp.IsCardID(a.Card);case "advance":return a.Bid==nil&&a.Card==""};return false
}
func spadesAdvance(ctx context.Context,tx *sql.Tx,r *spadesRecord,a SpadesAction,seat int,kind string,hash []byte)error{
 if r.rev!=a.ExpectedRevision||r.state.Ordinal!=a.HandNumber{return ErrConflict}
 before:=r.digest;previous:=len(r.state.Ledger.Entries);var e error
 switch a.Action{case "bid":e=r.engine.Bid(r.id,r.state.Version,seat,*a.Bid);case "play":e=r.engine.Play(r.id,r.state.Version,seat,a.Card);case "advance":if r.state.Ordinal>=200{return ErrConflict};e=r.engine.Advance(r.id,r.state.Version);default:return ErrInvalid}
 if e!=nil{return ErrConflict}
 r.state,e=r.engine.DurableSnapshot();if e!=nil{return e};r.phase=r.state.Phase;r.rev++
 data,digest,e:=spadesEncode(r.state);if e!=nil{return e};r.digest=digest
 var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return e};if e=spadesSchedule(r,now);e!=nil{return e}
 result,e:=tx.ExecContext(ctx,`UPDATE bg_account_social.spades_matches SET revision=$2,phase=$3,state=$4,digest=$5,work_at=$6,updated_at=clock_timestamp() WHERE id=$1 AND revision=$7`,r.id,r.rev,r.phase,string(data),r.digest,r.work,r.rev-1);if e!=nil{return e};if n,e:=result.RowsAffected();e!=nil||n!=1{return ErrConflict}
 command,e:=json.Marshal(a);if e!=nil{return e};if a.Action=="advance"{command,e=json.Marshal(struct{Action SpadesAction `json:"action"`;Deal sp.Deal `json:"deal"`}{a,r.state.Bidding.Deal});if e!=nil{return e}}
 if e=spadesEvent(ctx,tx,*r,a.RequestID,kind,seat,command,hash,before);e!=nil{return e}
 if len(r.state.Ledger.Entries)>previous{if len(r.state.Ledger.Entries)!=previous+1||r.state.Review==nil{return ErrUnavailable};b,e:=json.Marshal(r.state.Review);if e!=nil{return e};if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.spades_hands(match_id,hand_number,revision,result) VALUES($1,$2,$3,$4)`,r.id,r.state.Ordinal,r.rev,string(b));e!=nil{return e}}
 if r.phase=="match-complete"{v,e:=r.engine.Project(seat);if e!=nil||v.Summary==nil||v.WinnerTeam==nil{return ErrUnavailable};b,e:=json.Marshal(v.Summary);if e!=nil{return e};if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.spades_results(match_id,revision,winner_team,result) VALUES($1,$2,$3,$4)`,r.id,r.rev,*v.WinnerTeam,string(b));e!=nil{return e};if _,e=tx.ExecContext(ctx,`UPDATE bg_account_social.classic_rooms SET status='completed',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`,r.room);e!=nil{return e}}
 return nil
}
func(s *SpadesMatches)Act(ctx context.Context,viewer,id string,a SpadesAction)(SpadesView,error){
 var empty SpadesView;if !uuid.MatchString(viewer)||!uuid.MatchString(id)||!validSpadesAction(a){return empty,ErrInvalid}
 envelope,e:=json.Marshal(struct{Viewer string;Action SpadesAction}{viewer,a});if e!=nil{return empty,e};hash:=sha256.Sum256(envelope)
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback();if e=spadesMember(ctx,tx,id,viewer);e!=nil{return empty,e}
 r,e:=spadesRead(ctx,tx,id);if e!=nil{return empty,e};seat:=spadesSeat(r,viewer)
 var old []byte;var actor int;e=tx.QueryRowContext(ctx,`SELECT request_digest,actor_seat FROM bg_account_social.spades_events WHERE match_id=$1 AND request_id=$2`,id,a.RequestID).Scan(&old,&actor)
 if e==nil{if actor!=seat||!bytes.Equal(old,hash[:]){return empty,ErrConflict};return spadesProject(r,viewer)};if !errors.Is(e,sql.ErrNoRows){return empty,e}
 if e=spadesAdvance(ctx,tx,&r,a,seat,"human",hash[:]);e!=nil{return empty,e};v,e:=spadesProject(r,viewer);if e!=nil{return empty,e};if e=tx.Commit();e!=nil{return empty,e};return v,nil
}
func(s *SpadesMatches)Sweep(ctx context.Context)error{
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT id FROM bg_account_social.spades_matches WHERE work_at<=clock_timestamp() ORDER BY work_at,id LIMIT 32`);if e!=nil{return e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 var failed bool;for _,id:=range ids{if ctx.Err()!=nil{return ctx.Err()};if e=s.sweepOne(ctx,id);e!=nil{failed=true}};if failed{return ErrUnavailable};return nil
}
func(s *SpadesMatches)sweepOne(ctx context.Context,id string)error{
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 r,e:=spadesReadMode(ctx,tx,id,true);if errors.Is(e,ErrNotFound){return nil};if e!=nil{return e};var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return e};if r.work==nil||now.Before(*r.work){return nil}
 seat,e:=spadesTurn(r.engine);if e!=nil||seat<0||r.seats[seat].Difficulty==""{return ErrUnavailable};v,e:=r.engine.Project(seat);if e!=nil{return e};c,e:=sp.ChooseComputer(v,seat,r.seats[seat].Difficulty);if e!=nil{return e}
 rid,e:=newID();if e!=nil{return e};a:=SpadesAction{RequestID:rid,ExpectedRevision:r.rev,HandNumber:r.state.Ordinal,Action:"play",Card:c.Card,Bid:c.Bid};if c.Bid!=nil{a.Action="bid"};if !validSpadesAction(a){return ErrUnavailable}
 raw,e:=json.Marshal(a);if e!=nil{return e};hash:=sha256.Sum256(raw);if e=spadesAdvance(ctx,tx,&r,a,seat,"computer",hash[:]);e!=nil{return e};return tx.Commit()
}

func spadesReadyRoom(ctx context.Context,tx *sql.Tx,viewer,id string)(ClassicRoom,error){
 var room ClassicRoom;if !uuid.MatchString(viewer)||!uuid.MatchString(id){return room,ErrInvalid}
 room,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",id))
 if errors.Is(e,sql.ErrNoRows){return room,ErrNotFound};if e!=nil{return room,e};if room.GameID!="spades"{return room,ErrNotFound}
 var member bool;if e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND subject=$2 AND controller='human')`,id,viewer).Scan(&member);e!=nil{return room,e};if !member{return room,ErrNotFound};return room,nil
}
func spadesReadyList(ctx context.Context,tx *sql.Tx,room ClassicRoom)([]string,error){
 rows,e:=tx.QueryContext(ctx,`SELECT s.subject FROM bg_account_social.classic_room_seats s JOIN bg_account_social.spades_ready a ON a.room_id=s.room_id AND a.subject=s.subject WHERE s.room_id=$1 AND s.controller='human' AND a.revision=$2 AND a.ready ORDER BY s.seat_index`,room.ID,room.Revision);if e!=nil{return nil,e};defer rows.Close();out:=[]string{};for rows.Next(){var subject string;if e=rows.Scan(&subject);e!=nil{return nil,e};out=append(out,subject)};return out,rows.Err()
}
func(s *SpadesMatches)Ready(ctx context.Context,viewer,id string)([]string,error){
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();r,e:=spadesReadyRoom(ctx,tx,viewer,id);if e!=nil{return nil,e};return spadesReadyList(ctx,tx,r)
}
func(s *SpadesMatches)SetReady(ctx context.Context,viewer,id string,rev int64,ready bool)([]string,error){
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();r,e:=spadesReadyRoom(ctx,tx,viewer,id);if e!=nil{return nil,e};if r.Status!="ready"||r.Revision!=rev{return nil,ErrConflict}
 if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.spades_ready(room_id,subject,revision,ready) VALUES($1,$2,$3,$4) ON CONFLICT(room_id,subject) DO UPDATE SET revision=EXCLUDED.revision,ready=EXCLUDED.ready`,id,viewer,rev,ready);e!=nil{return nil,e}
 out,e:=spadesReadyList(ctx,tx,r);if e!=nil{return nil,e};if e=tx.Commit();e!=nil{return nil,e};return out,nil
}
