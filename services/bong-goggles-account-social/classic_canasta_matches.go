package social

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "sort"
 "sync"
 "time"
 "unicode/utf8"
 ca "github.com/420integrated/420-integrated/packages/canasta"
)
type CanastaMatches struct{Store *Store;verifiedMu sync.Mutex;verified map[string]canastaVerified}
type canastaVerified struct{revision int64;digest string}
type CanastaSeat struct{Seat int `json:"seat"`;Subject string `json:"subject,omitempty"`;Difficulty string `json:"difficulty,omitempty"`;Avatar string `json:"avatar"`}
type CanastaView struct{ID string `json:"id"`;RoomID string `json:"roomId"`;Revision int64 `json:"revision"`;Seat int `json:"seat"`;Seats []CanastaSeat `json:"seats"`;State map[string]any `json:"state"`; Deadline *time.Time `json:"deadline,omitempty"`}
type CanastaAction struct{RequestID string `json:"requestId"`;ExpectedRevision int64 `json:"expectedRevision"`;Command json.RawMessage `json:"command"`}
type canastaRecord struct{id,room,phase string;rev int64;state *ca.State;digest []byte;seats []CanastaSeat;work *time.Time}

func(h *Handler) EnableCanasta(ctx context.Context)error{
 if h==nil||h.Store==nil||h.Rooms==nil||h.Rooms.Store!=h.Store||h.Canasta!=nil{return ErrInvalid}
 if e:=h.Store.ReadyCanasta(ctx);e!=nil{return e};h.Canasta=&CanastaMatches{Store:h.Store};return nil
}
func(s *Store)ReadyCanasta(ctx context.Context)error{
 var ok bool
 e:=s.DB.QueryRowContext(ctx,`SELECT
 has_table_privilege(current_user,'bg_account_social.canasta_matches','SELECT') AND has_table_privilege(current_user,'bg_account_social.canasta_matches','INSERT') AND
 (SELECT bool_and(has_column_privilege(current_user,'bg_account_social.canasta_matches',c,'UPDATE')) FROM unnest(ARRAY['revision','phase','state','digest','work_at','updated_at']) c) AND
 NOT has_table_privilege(current_user,'bg_account_social.canasta_matches','UPDATE,DELETE,TRUNCATE') AND
 has_table_privilege(current_user,'bg_account_social.canasta_ready','SELECT') AND has_table_privilege(current_user,'bg_account_social.canasta_ready','INSERT') AND has_column_privilege(current_user,'bg_account_social.canasta_ready','revision','UPDATE') AND has_column_privilege(current_user,'bg_account_social.canasta_ready','ready','UPDATE') AND has_column_privilege(current_user,'bg_account_social.canasta_ready','avatar','UPDATE') AND NOT has_table_privilege(current_user,'bg_account_social.canasta_ready','UPDATE,DELETE,TRUNCATE') AND NOT has_column_privilege(current_user,'bg_account_social.canasta_ready','room_id','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.canasta_ready','subject','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.canasta_matches','id','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.canasta_matches','room_id','UPDATE') AND
 (SELECT bool_and(has_table_privilege(current_user,t,'SELECT') AND has_table_privilege(current_user,t,'INSERT') AND NOT has_any_column_privilege(current_user,t,'UPDATE') AND NOT has_table_privilege(current_user,t,'DELETE,TRUNCATE')) FROM unnest(ARRAY['bg_account_social.canasta_seats','bg_account_social.canasta_events','bg_account_social.canasta_hands','bg_account_social.canasta_results','bg_account_social.canasta_rematches']) t)`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}
func canastaEncode(s *ca.State)([]byte,[]byte,error){b,e:=json.Marshal(s);if e!=nil{return nil,nil,e};h:=sha256.Sum256(b);return b,h[:],nil}
func canastaSeat(r canastaRecord,viewer string)int{for _,s:=range r.seats{if viewer!=""&&s.Subject==viewer{return s.Seat}};return -1}
func validCanastaSeats(seats []CanastaSeat)bool{
 if len(seats)<2||len(seats)>4{return false};seen:=map[string]bool{};for i,s:=range seats{if i!=s.Seat||!validCanastaAvatar(s.Avatar){return false};if s.Subject!=""{if !uuid.MatchString(s.Subject)||seen[s.Subject]||s.Difficulty!=""{return false};seen[s.Subject]=true}else if s.Difficulty!="easy"&&s.Difficulty!="medium"&&s.Difficulty!="hard"{return false}}
 return len(seen)>0
}
func canastaProject(r canastaRecord,viewer string)(CanastaView,error){
 seat:=canastaSeat(r,viewer);if seat<0{return CanastaView{},ErrNotFound}
 v,e:=ca.Project(r.state,seat);if e!=nil{return CanastaView{},ErrUnavailable}
 v["legalWitnesses"]=ca.LegalMoves(r.state,seat);v["actingSeat"]=canastaTurn(r.state);return CanastaView{ID:r.id,RoomID:r.room,Revision:r.rev,Seat:seat,Seats:r.seats,State:v,Deadline:r.work},nil
}
// Only the permission respondent acts during the permission phase.
func canastaTurn(s *ca.State)int{if s.Phase=="match"{return -1};if s.Phase=="permission"{for i:=0;i<s.Players;i++{if len(ca.LegalMoves(s,i))>0{return i}};return -1};return s.Turn}
func canastaSchedule(r *canastaRecord,now time.Time)error{seat:=canastaTurn(r.state);r.work=nil;if seat<0{if r.state.Phase!="match"{return ErrUnavailable};return nil};if r.seats[seat].Difficulty!=""{d:=now.Add(500*time.Millisecond);r.work=&d}else if r.state.Phase=="permission"{d:=now.Add(30*time.Second);r.work=&d};return nil}
func canastaRead(ctx context.Context,tx *sql.Tx,id string)(canastaRecord,error){return canastaReadMode(ctx,tx,id,false)}
// Only the trusted bot worker may skip a contended match; human mutations retain row-lock serialization.
func canastaReadMode(ctx context.Context,tx *sql.Tx,id string,skipLocked bool)(canastaRecord,error){
 var r canastaRecord;var raw []byte
 q:="SELECT id,room_id,revision,phase,state,digest,work_at FROM bg_account_social.canasta_matches WHERE id=$1 FOR UPDATE"
 if skipLocked{q+=" SKIP LOCKED"}
 e:=tx.QueryRowContext(ctx,q,id).Scan(&r.id,&r.room,&r.rev,&r.phase,&raw,&r.digest,&r.work)
 if errors.Is(e,sql.ErrNoRows){return r,ErrNotFound};if e!=nil{return r,e}
 if len(raw)>8<<20||json.Unmarshal(raw,&r.state)!=nil||r.state==nil||int64(r.state.Version)+1!=r.rev||r.state.Phase!=r.phase||len(r.state.Events)!=int(r.rev)||ca.Validate(r.state)!=nil{return r,ErrUnavailable}
 _,digest,e:=canastaEncode(r.state);if e!=nil||!bytes.Equal(digest,r.digest){return r,ErrUnavailable}
 
 var last []byte;var event []byte;if e=tx.QueryRowContext(ctx,`SELECT after_digest,command FROM bg_account_social.canasta_events WHERE match_id=$1 AND revision=$2`,id,r.rev).Scan(&last,&event);e!=nil||!bytes.Equal(last,r.digest){return r,ErrUnavailable};var stored map[string]any;if json.Unmarshal(event,&stored)!=nil||!bytes.Equal(ca.Canonical(stored),ca.Canonical(r.state.Events[len(r.state.Events)-1])){return r,ErrUnavailable}
 rows,e:=tx.QueryContext(ctx,`SELECT seat,subject,difficulty,avatar FROM bg_account_social.canasta_seats WHERE match_id=$1 ORDER BY seat`,id);if e!=nil{return r,e}
 for rows.Next(){var s CanastaSeat;var sub,diff sql.NullString;if e=rows.Scan(&s.Seat,&sub,&diff,&s.Avatar);e!=nil{rows.Close();return r,e};s.Subject=sub.String;s.Difficulty=diff.String;r.seats=append(r.seats,s)};e=rows.Err();rows.Close();if e!=nil{return r,e};if !validCanastaSeats(r.seats){return r,ErrUnavailable}
 if len(r.seats)!=r.state.Players{return r,ErrUnavailable};turn:=canastaTurn(r.state);if (r.work!=nil)!=(turn>=0&&(r.seats[turn].Difficulty!=""||r.state.Phase=="permission")){return r,ErrUnavailable};return r,nil
}
func canastaMember(ctx context.Context,tx *sql.Tx,id,viewer string)error{var member bool;e:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.canasta_seats WHERE match_id=$1 AND subject=$2)`,id,viewer).Scan(&member);if e!=nil{return e};if !member{return ErrNotFound};return nil}
func canastaEvent(ctx context.Context,tx *sql.Tx,r canastaRecord,request,kind string,seat int,command []byte,hash,before []byte)error{
 _,e:=tx.ExecContext(ctx,`INSERT INTO bg_account_social.canasta_events(match_id,revision,request_id,actor_seat,kind,command,request_digest,before_digest,after_digest) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,r.id,r.rev,request,seat,kind,string(command),hash,before,r.digest);return e
}
func(s *CanastaMatches) Start(ctx context.Context,viewer,roomID string)(CanastaView,error){return s.startWithFactory(ctx,viewer,roomID,ca.New)}
// The production factory is crypto-random. Tests may supply deterministic decks through this unexported seam.
func(s *CanastaMatches) startWithFactory(ctx context.Context,viewer,roomID string,factory func(int)(*ca.State,error))(CanastaView,error){
 var empty CanastaView;if !uuid.MatchString(viewer)||!uuid.MatchString(roomID){return empty,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback()
 room,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",roomID))
 if errors.Is(e,sql.ErrNoRows){return empty,ErrNotFound};if e!=nil{return empty,e};if room.Host!=viewer||room.GameID!="canasta"{return empty,ErrNotFound}
 if room.Status=="in_game"||room.Status=="completed"{var id string;if e=tx.QueryRowContext(ctx,`SELECT id FROM bg_account_social.canasta_matches WHERE room_id=$1`,roomID).Scan(&id);e!=nil{return empty,ErrConflict};tx.Rollback();return s.Get(ctx,viewer,id)}
 if room.Status!="ready"||(room.SeatCount<2||room.SeatCount>4){return empty,ErrConflict}
 r:=canastaRecord{room:roomID,rev:1}
 rows,e:=tx.QueryContext(ctx,`SELECT seat_index,controller,subject,difficulty,team FROM bg_account_social.classic_room_seats WHERE room_id=$1 ORDER BY seat_index`,roomID);if e!=nil{return empty,e}
 for rows.Next(){var a CanastaSeat;var ctl string;var sub,diff sql.NullString;var team int;if e=rows.Scan(&a.Seat,&ctl,&sub,&diff,&team);e!=nil{rows.Close();return empty,e};a.Subject=sub.String;a.Difficulty=diff.String;a.Avatar=canastaAvatar(a.Seat+1);if team!=classicTeam("canasta",room.SeatCount,a.Seat)||(ctl!="human"&&ctl!="bot")||(ctl=="human")!=(a.Subject!=""){rows.Close();return empty,ErrConflict};r.seats=append(r.seats,a)};e=rows.Err();rows.Close();if e!=nil{return empty,e};if len(r.seats)!=room.SeatCount||!validCanastaSeats(r.seats)||canastaSeat(r,viewer)<0{return empty,ErrConflict}
 var consent int;if e=tx.QueryRowContext(ctx,`SELECT count(*) FROM bg_account_social.classic_room_seats s JOIN bg_account_social.canasta_ready a ON a.room_id=s.room_id AND a.subject=s.subject WHERE s.room_id=$1 AND s.controller='human' AND a.revision=$2 AND a.ready`,roomID,room.Revision).Scan(&consent);e!=nil{return empty,e}
 peers:=[]string{};for _,a:=range r.seats{if a.Subject!=""{peers=append(peers,a.Subject)}};sort.Strings(peers);if consent!=len(peers){return empty,ErrConflict}
 for i,a:=range peers{for _,b:=range peers[i+1:]{if e=lockPeerPair(ctx,tx,a,b);e!=nil{return empty,e};blocked,e:=blockedBetween(ctx,tx,a,b);if e!=nil{return empty,e};if blocked{return empty,ErrForbidden}}}
 r.id,e=newID();if e!=nil{return empty,e};r.state,e=factory(room.SeatCount);if e!=nil{return empty,e};if r.state==nil||r.state.Players!=room.SeatCount||r.state.Version!=0||len(r.state.Events)!=1||ca.Validate(r.state)!=nil{return empty,ErrUnavailable};r.phase=r.state.Phase
 raw,digest,e:=canastaEncode(r.state);if e!=nil{return empty,e};r.digest=digest;var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return empty,e};if e=canastaSchedule(&r,now);e!=nil{return empty,e}
 if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.canasta_matches(id,room_id,revision,phase,state,digest,work_at) VALUES($1,$2,1,$3,$4,$5,$6)`,r.id,r.room,r.phase,string(raw),r.digest,r.work);e!=nil{return empty,e}
 for i,a:=range r.seats{var sub,diff any;if a.Subject!=""{sub=a.Subject;if e=tx.QueryRowContext(ctx,`SELECT avatar FROM bg_account_social.canasta_ready WHERE room_id=$1 AND subject=$2 AND revision=$3`,roomID,a.Subject,room.Revision).Scan(&a.Avatar);e!=nil{return empty,e}}else{diff=a.Difficulty};r.seats[i]=a;if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.canasta_seats(match_id,seat,subject,difficulty,avatar) VALUES($1,$2,$3,$4,$5)`,r.id,a.Seat,sub,diff,a.Avatar);e!=nil{return empty,e}}
 rid,e:=newID();if e!=nil{return empty,e};hash:=sha256.Sum256([]byte("start"));genesis,e:=json.Marshal(r.state.Events[0]);if e!=nil{return empty,e};if e=canastaEvent(ctx,tx,r,rid,"start",canastaSeat(r,viewer),genesis,hash[:],nil);e!=nil{return empty,e}
 if _,e=tx.ExecContext(ctx,`UPDATE bg_account_social.classic_rooms SET status='in_game',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`,r.room);e!=nil{return empty,e}
 v,e:=canastaProject(r,viewer);if e!=nil{return empty,e};if e=tx.Commit();e!=nil{return empty,e};s.remember(r);return v,nil
}
func(s *CanastaMatches)Get(ctx context.Context,viewer,id string)(CanastaView,error){
 var empty CanastaView;if !uuid.MatchString(viewer)||!uuid.MatchString(id){return empty,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback();if e=canastaMember(ctx,tx,id,viewer);e!=nil{return empty,e};r,e:=canastaRead(ctx,tx,id);if e!=nil{return empty,e};if e=s.ensureVerified(ctx,tx,r);e!=nil{return empty,e};return canastaProject(r,viewer)
}
func(s *CanastaMatches)List(ctx context.Context,viewer string)([]map[string]any,error){
 if !uuid.MatchString(viewer){return nil,ErrInvalid}
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT m.id,m.room_id,m.revision,m.phase FROM bg_account_social.canasta_matches m JOIN bg_account_social.canasta_seats s ON s.match_id=m.id WHERE s.subject=$1 ORDER BY m.updated_at DESC,m.id LIMIT 100`,viewer);if e!=nil{return nil,e};defer rows.Close();out:=[]map[string]any{}
 for rows.Next(){var id,room,phase string;var rev int64;if e=rows.Scan(&id,&room,&rev,&phase);e!=nil{return nil,e};out=append(out,map[string]any{"id":id,"roomId":room,"revision":rev,"phase":phase})};return out,rows.Err()
}
func canastaAvatar(n int)string{return fmt.Sprintf("avatar-%02d.png",n)}
func validCanastaAvatar(s string)bool{for i:=1;i<=12;i++{if s==canastaAvatar(i){return true}};return false}
func validCanastaAction(a CanastaAction)bool{return uuid.MatchString(a.RequestID)&&a.ExpectedRevision>=1&&a.ExpectedRevision<=12001&&len(a.Command)>0&&len(a.Command)<=3500&&utf8.Valid(a.Command)&&noDuplicateJSON(a.Command)}
func canastaCommand(raw []byte)(ca.Command,error){
 if len(raw)==0||len(raw)>3500||!utf8.Valid(raw)||!noDuplicateJSON(raw){return ca.Command{},ErrInvalid};c,e:=ca.DecodeCommand(raw);if e!=nil{return c,ErrInvalid};var fields map[string]json.RawMessage;if json.Unmarshal(raw,&fields)!=nil{return c,ErrInvalid}
 allowed:=map[string]bool{"type":true,"seat":true,"version":true}
 switch c.Type{case "draw","next":case "discard":allowed["card"]=true;if c.Card==""{return c,ErrInvalid}
 case "capture","meld":allowed["melds"]=true
 case "out","ask":allowed["melds"]=true;allowed["discard"]=true;allowed["concealed"]=true
 case "respond":allowed["accept"]=true;if c.Accept==nil{return c,ErrInvalid}
 default:return c,ErrInvalid}
 for k,v:=range fields{if !allowed[k]||bytes.Equal(bytes.TrimSpace(v),[]byte("null")){return c,ErrInvalid}};if rawMelds,ok:=fields["melds"];ok{var groups []map[string]json.RawMessage;if json.Unmarshal(rawMelds,&groups)!=nil{return c,ErrInvalid};for _,g:=range groups{if len(g)!=2||g["rank"]==nil||g["cards"]==nil||bytes.Equal(bytes.TrimSpace(g["rank"]),[]byte("null"))||bytes.Equal(bytes.TrimSpace(g["cards"]),[]byte("null")){return c,ErrInvalid};var ids []json.RawMessage;if json.Unmarshal(g["cards"],&ids)!=nil{return c,ErrInvalid};for _,id:=range ids{if bytes.Equal(bytes.TrimSpace(id),[]byte("null")){return c,ErrInvalid}}}}
 // Reject forged identities and repeated references before acquiring a database lock.
 seen:=map[string]bool{};add:=func(id string)bool{if !canastaWireCards[id]||seen[id]{return false};seen[id]=true;return true}
 for _,m:=range c.Melds{for _,id:=range m.Cards{if !add(id){return c,ErrInvalid}}};for _,id:=range []string{c.Card,c.Discard}{if id!=""&&!add(id){return c,ErrInvalid}}
 return c,nil
}
var canastaWireCards=func()map[string]bool{out:=map[string]bool{};for _,id:=range ca.IDs(){out[id]=true};return out}()
func canastaAdvance(ctx context.Context,tx *sql.Tx,r *canastaRecord,a CanastaAction,seat int,kind string,hash []byte)error{
 if r.rev!=a.ExpectedRevision||r.rev>=12001||r.state.Hand>200{return ErrConflict}
 c,e:=canastaCommand(a.Command);if e!=nil{return e};if c.Seat!=seat{return ErrForbidden};if c.Version!=r.state.Version||canastaTurn(r.state)!=seat||c.Type=="next"&&r.state.Hand>=200{return ErrConflict}
 var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return e}
 if kind=="human"&&r.state.Phase=="permission"&&r.work!=nil&&!now.Before(*r.work){return ErrConflict}
 before:=r.digest;previous:=len(r.state.History);res:=ca.Apply(r.state,c,nil);if !res.OK{return ErrConflict}
 r.state=res.State;r.phase=r.state.Phase;r.rev++
 data,digest,e:=canastaEncode(r.state);if e!=nil||len(data)>8<<20{return ErrUnavailable};r.digest=digest
 if e=canastaSchedule(r,now);e!=nil{return e}
 result,e:=tx.ExecContext(ctx,`UPDATE bg_account_social.canasta_matches SET revision=$2,phase=$3,state=$4,digest=$5,work_at=$6,updated_at=clock_timestamp() WHERE id=$1 AND revision=$7`,r.id,r.rev,r.phase,string(data),r.digest,r.work,r.rev-1);if e!=nil{return e};if n,e:=result.RowsAffected();e!=nil||n!=1{return ErrConflict}
 command,e:=json.Marshal(r.state.Events[len(r.state.Events)-1]);if e!=nil{return e}
 if e=canastaEvent(ctx,tx,*r,a.RequestID,kind,seat,command,hash,before);e!=nil{return e}
 if len(r.state.History)>previous{if len(r.state.History)!=previous+1{return ErrUnavailable};entry:=r.state.History[previous];b,e:=json.Marshal(entry);if e!=nil{return e};if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.canasta_hands(match_id,hand_number,revision,result) VALUES($1,$2,$3,$4)`,r.id,entry.Hand,r.rev,string(b));e!=nil{return e}}
 if r.phase=="match"{b,e:=json.Marshal(map[string]any{"winners":r.state.Winners,"scores":r.state.Scores,"hands":r.state.Hand});if e!=nil||len(r.state.Winners)==0{return ErrUnavailable};if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.canasta_results(match_id,revision,result) VALUES($1,$2,$3)`,r.id,r.rev,string(b));e!=nil{return e};if _,e=tx.ExecContext(ctx,`UPDATE bg_account_social.classic_rooms SET status='completed',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`,r.room);e!=nil{return e}}
 return nil
}
func(s *CanastaMatches)Act(ctx context.Context,viewer,id string,a CanastaAction)(CanastaView,error){
 var empty CanastaView;if !uuid.MatchString(viewer)||!uuid.MatchString(id)||!validCanastaAction(a){return empty,ErrInvalid}
 if _,e:=canastaCommand(a.Command);e!=nil{return empty,e};envelope,e:=json.Marshal(struct{Viewer string;Action CanastaAction}{viewer,a});if e!=nil{return empty,e};hash:=sha256.Sum256(envelope)
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback();if e=canastaMember(ctx,tx,id,viewer);e!=nil{return empty,e}
 r,e:=canastaRead(ctx,tx,id);if e!=nil{return empty,e};if e=s.ensureVerified(ctx,tx,r);e!=nil{return empty,e};seat:=canastaSeat(r,viewer)
 var old []byte;var actor int;e=tx.QueryRowContext(ctx,`SELECT request_digest,actor_seat FROM bg_account_social.canasta_events WHERE match_id=$1 AND request_id=$2`,id,a.RequestID).Scan(&old,&actor)
 if e==nil{if actor!=seat||!bytes.Equal(old,hash[:]){return empty,ErrConflict};return canastaProject(r,viewer)};if !errors.Is(e,sql.ErrNoRows){return empty,e}
 if e=canastaAdvance(ctx,tx,&r,a,seat,"human",hash[:]);e!=nil{return empty,e};v,e:=canastaProject(r,viewer);if e!=nil{return empty,e};if e=tx.Commit();e!=nil{return empty,e};s.remember(r);return v,nil
}
func(s *CanastaMatches)Sweep(ctx context.Context)error{
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT id FROM bg_account_social.canasta_matches WHERE work_at<=clock_timestamp() ORDER BY work_at,id LIMIT 32`);if e!=nil{return e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 var failed bool;for _,id:=range ids{if ctx.Err()!=nil{return ctx.Err()};if e=s.sweepOne(ctx,id);e!=nil{failed=true}};if failed{return ErrUnavailable};return nil
}
func(s *CanastaMatches)sweepOne(ctx context.Context,id string)error{
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 r,e:=canastaReadMode(ctx,tx,id,true);if errors.Is(e,ErrNotFound){return nil};if e!=nil{return e};var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return e};if r.work==nil||now.Before(*r.work){return nil};if e=s.ensureVerified(ctx,tx,r);e!=nil{return e}
 seat:=canastaTurn(r.state);if seat<0{return ErrUnavailable};kind:="computer";var c ca.Command
 if r.seats[seat].Difficulty==""{if r.state.Phase!="permission"{return ErrUnavailable};no:=false;c=ca.Command{Type:"respond",Seat:seat,Version:r.state.Version,Accept:&no};kind="timeout"}else{c,e=canastaComputer(r.state,seat,r.seats[seat].Difficulty);if e!=nil{return e}}
 rid,e:=newID();if e!=nil{return e};raw,e:=json.Marshal(c);if e!=nil{return e};a:=CanastaAction{RequestID:rid,ExpectedRevision:r.rev,Command:raw};hash:=sha256.Sum256(raw);if e=canastaAdvance(ctx,tx,&r,a,seat,kind,hash[:]);e!=nil{return e};if e=tx.Commit();e!=nil{return e};s.remember(r);return nil
}

func canastaReadyRoom(ctx context.Context,tx *sql.Tx,viewer,id string)(ClassicRoom,error){
 var room ClassicRoom;if !uuid.MatchString(viewer)||!uuid.MatchString(id){return room,ErrInvalid}
 room,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",id))
 if errors.Is(e,sql.ErrNoRows){return room,ErrNotFound};if e!=nil{return room,e};if room.GameID!="canasta"{return room,ErrNotFound}
 var member bool;if e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND subject=$2 AND controller='human')`,id,viewer).Scan(&member);e!=nil{return room,e};if !member{return room,ErrNotFound};return room,nil
}
func canastaReadyList(ctx context.Context,tx *sql.Tx,room ClassicRoom)([]string,error){
 rows,e:=tx.QueryContext(ctx,`SELECT s.subject FROM bg_account_social.classic_room_seats s JOIN bg_account_social.canasta_ready a ON a.room_id=s.room_id AND a.subject=s.subject WHERE s.room_id=$1 AND s.controller='human' AND a.revision=$2 AND a.ready ORDER BY s.seat_index`,room.ID,room.Revision);if e!=nil{return nil,e};defer rows.Close();out:=[]string{};for rows.Next(){var subject string;if e=rows.Scan(&subject);e!=nil{return nil,e};out=append(out,subject)};return out,rows.Err()
}
func(s *CanastaMatches)Ready(ctx context.Context,viewer,id string)([]string,error){
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();r,e:=canastaReadyRoom(ctx,tx,viewer,id);if e!=nil{return nil,e};return canastaReadyList(ctx,tx,r)
}
func(s *CanastaMatches)SetReady(ctx context.Context,viewer,id string,rev int64,ready bool,avatar string)([]string,error){
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();r,e:=canastaReadyRoom(ctx,tx,viewer,id);if e!=nil{return nil,e};if r.Status!="ready"||r.Revision!=rev{return nil,ErrConflict};if !validCanastaAvatar(avatar){return nil,ErrInvalid}
 if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.canasta_ready(room_id,subject,revision,ready,avatar) VALUES($1,$2,$3,$4,$5) ON CONFLICT(room_id,subject) DO UPDATE SET revision=EXCLUDED.revision,ready=EXCLUDED.ready,avatar=EXCLUDED.avatar`,id,viewer,rev,ready,avatar);e!=nil{return nil,e}
 out,e:=canastaReadyList(ctx,tx,r);if e!=nil{return nil,e};if e=tx.Commit();e!=nil{return nil,e};return out,nil
}

// A bounded per-process verified-tip cache is an optimization only. Cold
// recovery and externally changed tips validate the immutable journal.
func(s *CanastaMatches) remember(r canastaRecord){
 s.verifiedMu.Lock();defer s.verifiedMu.Unlock()
 if s.verified==nil||len(s.verified)>=128{s.verified=make(map[string]canastaVerified)}
 if s.verified[r.id].revision<=r.rev{s.verified[r.id]=canastaVerified{r.rev,string(r.digest)}}
}
func(s *CanastaMatches) ensureVerified(ctx context.Context,tx *sql.Tx,r canastaRecord)error{
 s.verifiedMu.Lock();v:=s.verified[r.id];s.verifiedMu.Unlock()
 if v.revision==r.rev&&v.digest==string(r.digest){return nil}
 if e:=verifyCanastaJournal(ctx,tx,r);e!=nil{return e};s.remember(r);return nil
}
// Verify every event's before/after digest against its replayed canonical
// state, not merely the final digest chain. Never expose the journal.
func verifyCanastaJournal(ctx context.Context,tx *sql.Tx,r canastaRecord)error{
 rows,e:=tx.QueryContext(ctx,`SELECT revision,command,before_digest,after_digest,actor_seat,kind FROM bg_account_social.canasta_events WHERE match_id=$1 ORDER BY revision`,r.id);if e!=nil{return e};defer rows.Close()
 var prev []byte;var replay *ca.State;var n int64
 for rows.Next(){if e=ctx.Err();e!=nil{return e};var rev int64;var raw,before,after []byte;var actor int;var kind string
  if e=rows.Scan(&rev,&raw,&before,&after,&actor,&kind);e!=nil{return e};n++;if rev!=n||!bytes.Equal(before,prev)||len(after)!=32||actor<0||actor>=r.state.Players||n>r.rev{return ErrUnavailable}
  var event map[string]any;if json.Unmarshal(raw,&event)!=nil||!bytes.Equal(ca.Canonical(event),ca.Canonical(r.state.Events[n-1])){return ErrUnavailable}
  var deal struct{Dealer int `json:"dealer"`;Deck []string `json:"deck"`};if json.Unmarshal(raw,&deal)!=nil{return ErrUnavailable}
  if n==1{if kind!="start"||event["type"]!="start"||r.seats[actor].Subject==""{return ErrUnavailable};replay,e=ca.NewFixture(r.state.Players,deal.Dealer,deal.Deck);if e!=nil{return ErrUnavailable}
  }else{var c ca.Command;if json.Unmarshal(raw,&c)!=nil||c.Seat!=actor{return ErrUnavailable}
   if kind=="human"&&r.seats[actor].Subject==""||kind=="computer"&&r.seats[actor].Difficulty==""||kind=="timeout"&&(c.Type!="respond"||c.Accept==nil||*c.Accept||r.seats[actor].Subject=="")||kind=="start"{return ErrUnavailable}
   if c.Type=="next"&&len(deal.Deck)!=108{return ErrUnavailable}
   result:=ca.Apply(replay,c,deal.Deck);if !result.OK{return ErrUnavailable};replay=result.State
  }
  _,digest,e:=canastaEncode(replay);if e!=nil||!bytes.Equal(after,digest){return ErrUnavailable};prev=after
 }
 if e=rows.Err();e!=nil{return e};if n!=r.rev||!bytes.Equal(prev,r.digest)||replay==nil||!bytes.Equal(ca.Canonical(replay),ca.Canonical(r.state)){return ErrUnavailable};return nil
}
func(s *CanastaMatches) Verify(ctx context.Context,id string)error{
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();r,e:=canastaRead(ctx,tx,id);if e!=nil{return e};return verifyCanastaJournal(ctx,tx,r)
}
