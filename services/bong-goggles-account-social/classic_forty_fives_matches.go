package social

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "slices"
 "sort"
 "time"
 ff "github.com/420integrated/420-integrated/packages/forty-fives/rulesgo"
)

const ffGame="45s"
const ffMaxActions=10000
const ffDisconnectGrace=90*time.Second

type FortyFivesMatches struct{Store *Store}
type FFConfig struct {
 Preset string `json:"preset"`
 Options ff.Options `json:"options"`
 TurnSeconds int `json:"turnSeconds"`
}
type FFLobby struct{Revision int64 `json:"revision"`;Config FFConfig `json:"config"`;Ready []string `json:"ready"`}
type FFSeat struct{
 Seat int `json:"seat"`
 Subject string `json:"subject,omitempty"`
 Difficulty string `json:"difficulty,omitempty"`
 Team int `json:"team"`
}
type ffPresence struct{
 LastSeen int64 `json:"lastSeen"`
 DisconnectUntil int64 `json:"disconnectUntil"`
 Substituted bool `json:"substituted"`
}
type ffPrivate struct{
 Version int `json:"version"`
 ID string `json:"id"`
 Room string `json:"room"`
 Revision int64 `json:"revision"`
 Status string `json:"status"`
 Config FFConfig `json:"config"`
 Replay ff.AuthorityRecord `json:"replay"`
 Presence []ffPresence `json:"presence"`
 RosterDigest []byte `json:"rosterDigest"`
 Deadline int64 `json:"deadline"`
 WorkAt int64 `json:"workAt"`
}
type ffMatch struct{Private ffPrivate; Seats []FFSeat; Engine *ff.State; Digest []byte; Visibility string}
type FFView struct {
 ID string `json:"id"`
 RoomID string `json:"roomId"`
 Revision int64 `json:"revision"`
 AcceptedRevision int64 `json:"acceptedRevision,omitempty"`
 Seat int `json:"seat"`
 Status string `json:"status"`
 Config FFConfig `json:"config"`
 Seats []FFSeat `json:"seats"`
 State map[string]any `json:"state"`
}
type FFRequest struct{
 Version int `json:"version"`
 RequestID string `json:"requestId"`
 ExpectedRevision int64 `json:"expectedRevision"`
 Type string `json:"type"`
 Card string `json:"card,omitempty"`
}
func ffDefaultConfig()FFConfig{return FFConfig{"atlantic",ff.Options{Scoring:"trick-bonus",Finish:"hand-threshold",Robbing:true,Renege:true,VoluntaryTrump:true,DealPackets:[]int{3,2}},60}}
func ffRules(c FFConfig,n int)ff.Config{return ff.Config{Seats:n,Preset:c.Preset,Options:c.Options}}
func ffValidConfig(c FFConfig,n int)bool{return slices.Contains([]int{0,15,30,60,120,300},c.TurnSeconds)&&ff.ValidateConfig(ffRules(c,n))==nil}
func ffJSON(v any)[]byte{b,e:=json.Marshal(v);if e!=nil{panic("invalid internal Forty-Fives value")};return b}
func ffDigest(v any)[]byte{h:=sha256.Sum256(ffJSON(v));return h[:]}
func ffNow(ctx context.Context,tx *sql.Tx)(int64,error){var t time.Time;e:=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&t);return t.UnixMilli(),e}
func ffSeatIndex(seats []FFSeat,viewer string)int{for i,p:=range seats{if viewer!=""&&p.Subject==viewer{return i}};return -1}
// Acquire every involved member row in one consistent global order before
// checking relationships or inserting member-referencing result rows. Sorting
// pairs is insufficient: a spectator can otherwise lock a higher member
// before a lower one in a second pair, creating cross-match deadlocks.
func ffLockMembers(ctx context.Context,tx *sql.Tx,seats []FFSeat,viewer string)([]string,error){
 ids:=[]string{}
 for _,p:=range seats{if p.Subject!=""&&!slices.Contains(ids,p.Subject){ids=append(ids,p.Subject)}}
 if viewer!=""&&!slices.Contains(ids,viewer){ids=append(ids,viewer)}
 sort.Strings(ids)
 for _,id:=range ids{
  var locked string
  e:=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",id).Scan(&locked)
  if errors.Is(e,sql.ErrNoRows){return nil,ErrNotFound};if e!=nil{return nil,e}
 }
 return ids,nil
}
func ffPeerCheck(ctx context.Context,tx *sql.Tx,seats []FFSeat,viewer string,all bool)error{
 ids,e:=ffLockMembers(ctx,tx,seats,viewer);if e!=nil{return e}
 for i,a:=range ids{for _,b:=range ids[i+1:]{if !all&&a!=viewer&&b!=viewer{continue};blocked,e:=blockedBetween(ctx,tx,a,b);if e!=nil{return e};if blocked{return ErrForbidden}}}
 return nil
}
func ffRoom(ctx context.Context,tx *sql.Tx,viewer,id string)(ClassicRoom,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(id){return ClassicRoom{},ErrInvalid}
 r,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",id))
 if errors.Is(e,sql.ErrNoRows){return r,ErrNotFound};if e!=nil{return r,e};if r.GameID!=ffGame{return r,ErrNotFound}
 var member bool
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND subject=$2 AND controller='human')",id,viewer).Scan(&member);e!=nil{return r,e}
 if !member{return r,ErrNotFound}
 var blocked bool
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats s JOIN bg_account_social.blocks b ON (b.blocker=$2 AND b.blocked=s.subject) OR (b.blocked=$2 AND b.blocker=s.subject) WHERE s.room_id=$1)",id,viewer).Scan(&blocked);e!=nil{return r,e};if blocked{return r,ErrForbidden}
 return r,nil
}
func ffLobby(ctx context.Context,tx *sql.Tx,r ClassicRoom)(FFLobby,error){
 v:=FFLobby{r.Revision,ffDefaultConfig(),[]string{}}
 var raw []byte;var seconds int
 e:=tx.QueryRowContext(ctx,"SELECT rules,turn_seconds FROM bg_account_social.ff_config WHERE room_id=$1",r.ID).Scan(&raw,&seconds)
 if e==nil{if json.Unmarshal(raw,&v.Config)!=nil||v.Config.TurnSeconds!=seconds||!ffValidConfig(v.Config,r.SeatCount){return v,ErrUnavailable}}else if !errors.Is(e,sql.ErrNoRows){return v,e}
 rows,e:=tx.QueryContext(ctx,"SELECT s.subject FROM bg_account_social.classic_room_seats s JOIN bg_account_social.ff_ready a ON a.room_id=s.room_id AND a.subject=s.subject WHERE s.room_id=$1 AND s.controller='human' AND a.revision=$2 AND a.ready ORDER BY s.seat_index",r.ID,r.Revision);if e!=nil{return v,e};defer rows.Close()
 for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{return v,e};v.Ready=append(v.Ready,id)};return v,rows.Err()
}
func(s *FortyFivesMatches)Lobby(ctx context.Context,viewer,id string)(FFLobby,error){
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return FFLobby{},e};defer tx.Rollback();r,e:=ffRoom(ctx,tx,viewer,id);if e!=nil{return FFLobby{},e};return ffLobby(ctx,tx,r)
}
func(s *FortyFivesMatches)Configure(ctx context.Context,viewer,id string,rev int64,c FFConfig)(FFLobby,error){
 var v FFLobby;tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return v,e};defer tx.Rollback()
 r,e:=ffRoom(ctx,tx,viewer,id);if e!=nil{return v,e};if r.Host!=viewer{return v,ErrForbidden}
 if r.Revision!=rev||(r.Status!="open"&&r.Status!="ready"){return v,ErrConflict};if !ffValidConfig(c,r.SeatCount){return v,ErrInvalid}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_config(room_id,rules,turn_seconds) VALUES($1,$2,$3) ON CONFLICT(room_id) DO UPDATE SET rules=EXCLUDED.rules,turn_seconds=EXCLUDED.turn_seconds",id,string(ffJSON(c)),c.TurnSeconds);e!=nil{return v,e}
 if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id);e!=nil{return v,e};r.Revision++
 v,e=ffLobby(ctx,tx,r);if e!=nil{return v,e};return v,tx.Commit()
}
func(s *FortyFivesMatches)Ready(ctx context.Context,viewer,id string,rev int64,ready bool)(FFLobby,error){
 var v FFLobby;tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return v,e};defer tx.Rollback()
 r,e:=ffRoom(ctx,tx,viewer,id);if e!=nil{return v,e};if r.Status!="ready"||r.Revision!=rev{return v,ErrConflict}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_ready(room_id,subject,revision,ready) VALUES($1,$2,$3,$4) ON CONFLICT(room_id,subject) DO UPDATE SET revision=EXCLUDED.revision,ready=EXCLUDED.ready",id,viewer,rev,ready);e!=nil{return v,e}
 v,e=ffLobby(ctx,tx,r);if e!=nil{return v,e};return v,tx.Commit()
}
func ffReadSeats(ctx context.Context,tx *sql.Tx,id string,room bool)([]FFSeat,error){
 query:="SELECT seat,subject,difficulty,team FROM bg_account_social.ff_seats WHERE match_id=$1 ORDER BY seat"
 if room{query="SELECT seat_index,subject,difficulty,team FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND controller IN ('human','bot') ORDER BY seat_index"}
 rows,e:=tx.QueryContext(ctx,query,id);if e!=nil{return nil,e};defer rows.Close()
 out:=[]FFSeat{};for rows.Next(){var p FFSeat;var sub,diff sql.NullString;if e=rows.Scan(&p.Seat,&sub,&diff,&p.Team);e!=nil{return nil,e};p.Subject=sub.String;p.Difficulty=diff.String
 if p.Seat!=len(out)||((p.Subject=="")== (p.Difficulty==""))||p.Subject!=""&&!uuid.MatchString(p.Subject)||p.Difficulty!=""&&!slices.Contains([]string{"easy","medium","hard"},p.Difficulty){return nil,ErrUnavailable};out=append(out,p)}
 return out,rows.Err()
}
func ffSeatsOK(seats []FFSeat,n int)bool{teams,e:=ff.Seating(n);if e!=nil||len(seats)!=n{return false};for i,p:=range seats{if p.Seat!=i||p.Team!=teams[i]{return false}};return true}
func ffIsBot(m *ffMatch,seat int)bool{return m.Seats[seat].Difficulty!=""||m.Private.Presence[seat].Substituted}
func ffProject(m *ffMatch,viewer string,accepted int64)FFView{
 p,s:=m.Private,m.Engine;seat:=ffSeatIndex(m.Seats,viewer)
 own:=seat>=0&&!ffIsBot(m,seat)
 if !own{seat=-1}
 counts:=make([]int,len(s.Hands));for i,h:=range s.Hands{counts[i]=len(h)}
 // Explicit allowlist: never serialize authority record, seed, stock, dead cards,
 // hidden hands, private rob discard, or the raw event/command history.
 hand:=[]string{};legal:=[]ff.Action{};if own{hand=slices.Clone(s.Hands[seat]);if s.Active!=nil&&*s.Active==seat&&p.Status=="active"&&p.Presence[seat].DisconnectUntil==0{for _,a:=range ff.LegalActions(s){if a.Type=="play"||a.Type=="rob"||a.Type=="decline"{legal=append(legal,a)}}}}
 roster:=slices.Clone(m.Seats);presence:=make([]map[string]any,len(roster));for i:=range roster{if p.Presence[i].Substituted{roster[i].Subject="";roster[i].Difficulty="medium"};presence[i]=map[string]any{"seat":i,"connected":!ffIsBot(m,i)&&p.Presence[i].DisconnectUntil==0,"substituted":p.Presence[i].Substituted}}
 // The public turned card is already revealed by the deal; no rob discard.
 state:=map[string]any{"profile":s.Profile,"phase":s.Phase,"engineRevision":s.Revision,"active":s.Active,"dealer":s.Dealer,"handNo":s.HandNo,"trump":s.Trump,"turned":s.Turned,"hand":hand,"handCounts":counts,"current":s.Current,"tricks":s.Tricks,"scores":s.Scores,"winners":s.Winners,"teams":s.Teams,"ledger":s.Ledger,"legalActions":legal,"deadlineMs":p.Deadline,"presence":presence}
 // Robber identity and unresolved rob eligibility are not exposed to other seats.
 if s.Phase=="rob"{if own&&s.Active!=nil&&*s.Active==seat{state["mayRob"]=true}else{state["active"]=nil;state["deadlineMs"]=int64(0);state["phase"]="dealing"}}
 return FFView{p.ID,p.Room,p.Revision,accepted,seat,p.Status,p.Config,roster,state}
}
func ffAuthorized(ctx context.Context,tx *sql.Tx,m *ffMatch,viewer string,write bool)error{
 if !uuid.MatchString(viewer){return ErrInvalid};i:=ffSeatIndex(m.Seats,viewer)
 if i<0&&(write||m.Visibility!="public"){return ErrNotFound}
 if write&&ffIsBot(m,i){return ErrForbidden}
 return ffPeerCheck(ctx,tx,m.Seats,viewer,false)
}
func ffReadMatch(ctx context.Context,tx *sql.Tx,id string)(*ffMatch,error){
 if !uuid.MatchString(id){return nil,ErrInvalid}
 m:=&ffMatch{};var raw []byte;var rev int64;var status,room string;var work sql.NullTime
 e:=tx.QueryRowContext(ctx,"SELECT m.room_id,m.revision,m.status,m.state,m.digest,m.work_at,r.visibility FROM bg_account_social.ff_matches m JOIN bg_account_social.classic_rooms r ON r.id=m.room_id WHERE m.id=$1 AND r.game_id='45s' FOR UPDATE OF m",id).Scan(&room,&rev,&status,&raw,&m.Digest,&work,&m.Visibility)
 if errors.Is(e,sql.ErrNoRows){return nil,ErrNotFound};if e!=nil{return nil,e}
 p:=&m.Private
 if json.Unmarshal(raw,p)!=nil||p.Version!=1||p.ID!=id||p.Room!=room||p.Revision!=rev||p.Status!=status||!bytes.Equal(ffDigest(*p),m.Digest)||len(p.Replay.Steps)>ffMaxActions||p.WorkAt!=0&&(!work.Valid||work.Time.UnixMilli()!=p.WorkAt)||p.WorkAt==0&&work.Valid{return nil,ErrUnavailable}
 m.Seats,e=ffReadSeats(ctx,tx,id,false);if e!=nil{return nil,e};n:=p.Replay.Config.Seats
 if !ffSeatsOK(m.Seats,n)||!bytes.Equal(p.RosterDigest,ffDigest(m.Seats))||len(p.Presence)!=n||!ffValidConfig(p.Config,n)||!bytes.Equal(ffJSON(ffRules(p.Config,n).Options),ffJSON(p.Replay.Config.Options))||p.Config.Preset!=p.Replay.Config.Preset{return nil,ErrUnavailable}
 if e=ffVerifyJournal(ctx,tx,m);e!=nil{return nil,e}
 m.Engine,e=ff.ReplayAuthority(p.Replay);if e!=nil{return nil,ErrUnavailable}
 if (p.Status=="complete")!=(m.Engine.Phase=="complete")||p.Status!="active"&&p.WorkAt!=0{return nil,ErrUnavailable}
 return m,nil
}
func ffSchedule(m *ffMatch,now int64,reset bool){
 p,s:=&m.Private,m.Engine;priorWork:=p.WorkAt;p.WorkAt=0
 if p.Status!="active"||s.Active==nil{p.Deadline=0;return}
 i:=*s.Active
 if reset{p.Deadline=0;if p.Config.TurnSeconds>0&&!ffIsBot(m,i)&&(s.Phase=="rob"||s.Phase=="trick"){p.Deadline=now+int64(p.Config.TurnSeconds)*1000}}
 consider:=func(v int64){if v>0&&(p.WorkAt==0||v<p.WorkAt){p.WorkAt=v}}
 consider(p.Deadline)
 for seat,pr:=range p.Presence{if !ffIsBot(m,seat){if pr.DisconnectUntil>0{consider(pr.DisconnectUntil)}else{consider(pr.LastSeen+ffDisconnectGrace.Milliseconds())}}}
 if ffIsBot(m,i)||s.Phase=="setup"||s.Phase=="deal"||s.Phase=="hand-settlement"{due:=now+500;if !reset&&priorWork>0&&priorWork<due{due=priorWork};consider(due)}
}
func ffApply(m *ffMatch,a ff.Action,now int64)error{
 if len(m.Private.Replay.Steps)>=ffMaxActions{return ErrUnavailable}
 next,e:=ff.RecordAuthority(&m.Private.Replay,m.Engine,a);if e!=nil{return ErrConflict};m.Engine=next
 if next.Phase=="complete"{m.Private.Status="complete"}else if len(m.Private.Replay.Steps)>=ffMaxActions{m.Private.Status="abandoned"}
 ffSchedule(m,now,true);return nil
}
func ffWorkTime(p ffPrivate)any{if p.WorkAt==0{return nil};return time.UnixMilli(p.WorkAt)}
func ffEvent(ctx context.Context,tx *sql.Tx,m *ffMatch,kind string,before []byte,record any)error{
 _,e:=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_events(match_id,revision,kind,record,before_digest,after_digest) VALUES($1,$2,$3,$4,$5,$6)",m.Private.ID,m.Private.Revision,kind,string(ffJSON(record)),before,m.Digest);return e
}
func ffPersist(ctx context.Context,tx *sql.Tx,m *ffMatch,kind string,record any)error{
 p:=&m.Private;before:=m.Digest;p.Revision++;m.Digest=ffDigest(*p)
 res,e:=tx.ExecContext(ctx,"UPDATE bg_account_social.ff_matches SET revision=$2,status=$3,state=$4,digest=$5,work_at=$6,updated_at=clock_timestamp() WHERE id=$1 AND revision=$7",p.ID,p.Revision,p.Status,string(ffJSON(*p)),m.Digest,ffWorkTime(*p),p.Revision-1)
 if e!=nil{return e};n,e:=res.RowsAffected();if e!=nil||n!=1{return ErrConflict}
 if e=ffEvent(ctx,tx,m,kind,before,record);e!=nil{return e}
 if p.Status!="active"{
  if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_results(match_id,revision,status,result) VALUES($1,$2,$3,$4)",p.ID,p.Revision,p.Status,string(ffJSON(map[string]any{"scores":m.Engine.Scores,"winners":m.Engine.Winners,"teams":m.Engine.Teams,"hands":m.Engine.HandNo,"substitutions":ffSubstitutions(p.Presence)})));e!=nil{return e}
  if e=ffStorePlayerResults(ctx,tx,m);e!=nil{return e}
  if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='completed',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1 AND status='in_game'",p.Room);e!=nil{return e}
 };return nil
}
func ffSubstitutions(p []ffPresence)[]int{out:=[]int{};for i,x:=range p{if x.Substituted{out=append(out,i)}};return out}
func(s *FortyFivesMatches)Start(ctx context.Context,viewer,id string,expected int64)(FFView,error){
 var v FFView;tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return v,e};defer tx.Rollback()
 r,e:=ffRoom(ctx,tx,viewer,id);if e!=nil{return v,e};if r.Host!=viewer{return v,ErrForbidden}
 if r.Status=="in_game"||r.Status=="completed"{var existing string;if e=tx.QueryRowContext(ctx,"SELECT id FROM bg_account_social.ff_matches WHERE room_id=$1",id).Scan(&existing);e!=nil{return v,ErrConflict};tx.Rollback();return s.Get(ctx,viewer,existing)}
 if r.Status!="ready"||r.Revision!=expected{return v,ErrConflict}
 lobby,e:=ffLobby(ctx,tx,r);if e!=nil{return v,e};seats,e:=ffReadSeats(ctx,tx,id,true);if e!=nil{return v,e}
 if !ffSeatsOK(seats,r.SeatCount)||seats[0].Subject!=viewer{return v,ErrConflict}
 for _,p:=range seats{if p.Subject!=""&&!slices.Contains(lobby.Ready,p.Subject){return v,ErrConflict}}
 if e=ffPeerCheck(ctx,tx,seats,"",true);e!=nil{return v,e}
 now,e:=ffNow(ctx,tx);if e!=nil{return v,e};matchID,e:=newID();if e!=nil{return v,e}
 rec,engine,e:=ff.NewAuthority(ffRules(lobby.Config,r.SeatCount));if e!=nil{return v,ErrUnavailable}
 m:=&ffMatch{Private:ffPrivate{Version:1,ID:matchID,Room:id,Revision:1,Status:"active",Config:lobby.Config,Replay:rec,Presence:make([]ffPresence,len(seats)),RosterDigest:ffDigest(seats)},Seats:seats,Engine:engine,Visibility:r.Visibility}
 for i:=range seats{m.Private.Presence[i].LastSeen=now}
 if e=ffApply(m,ff.LegalActions(engine)[0],now);e!=nil{return v,e}
 p:=m.Private;m.Digest=ffDigest(p)
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_matches(id,room_id,revision,status,state,digest,work_at) VALUES($1,$2,$3,$4,$5,$6,$7)",p.ID,p.Room,p.Revision,p.Status,string(ffJSON(p)),m.Digest,ffWorkTime(p));e!=nil{return v,e}
 for _,seat:=range seats{var sub,diff any;if seat.Subject!=""{sub=seat.Subject}else{diff=seat.Difficulty};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_seats(match_id,seat,subject,difficulty,team) VALUES($1,$2,$3,$4,$5)",p.ID,seat.Seat,sub,diff,seat.Team);e!=nil{return v,e}}
 if e=ffEvent(ctx,tx,m,"started",nil,p.Replay.Steps[0]);e!=nil{return v,e}
 if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='in_game',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id);e!=nil{return v,e}
 v=ffProject(m,viewer,1);return v,tx.Commit()
}
func(s *FortyFivesMatches)Get(ctx context.Context,viewer,id string)(FFView,error){
 var v FFView;tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return v,e};defer tx.Rollback();m,e:=ffReadMatch(ctx,tx,id);if e!=nil{return v,e};if e=ffAuthorized(ctx,tx,m,viewer,false);e!=nil{return v,e};return ffProject(m,viewer,0),tx.Commit()
}
func ffValidRequest(x FFRequest)bool{
 if x.Version!=1||!uuid.MatchString(x.RequestID)||x.ExpectedRevision<1{return false}
 switch x.Type{case "play","rob":return slices.Contains(ff.Deck(),x.Card);case "decline","heartbeat","disconnect","reconnect","abandon":return x.Card==""};return false
}
func(s *FortyFivesMatches)Act(ctx context.Context,viewer,id string,x FFRequest)(FFView,error){
 var v FFView;if !ffValidRequest(x){return v,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return v,e};defer tx.Rollback();m,e:=ffReadMatch(ctx,tx,id);if e!=nil{return v,e}
 if e=ffAuthorized(ctx,tx,m,viewer,false);e!=nil{return v,e};seat:=ffSeatIndex(m.Seats,viewer);if seat<0{return v,ErrNotFound}
 fingerprint:=ffDigest(x);var prior []byte;var accepted int64
 e=tx.QueryRowContext(ctx,"SELECT fingerprint,revision FROM bg_account_social.ff_requests WHERE match_id=$1 AND subject=$2 AND request_id=$3",id,viewer,x.RequestID).Scan(&prior,&accepted)
 if e==nil{if !bytes.Equal(prior,fingerprint){return v,ErrConflict};return ffProject(m,viewer,accepted),tx.Commit()};if !errors.Is(e,sql.ErrNoRows){return v,e}
 p:=&m.Private;if ffIsBot(m,seat){return v,ErrForbidden};if p.Status!="active"||p.Revision!=x.ExpectedRevision{return v,ErrConflict}
 now,e:=ffNow(ctx,tx);if e!=nil{return v,e};pr:=&p.Presence[seat]
 // Expired control cannot be reclaimed even if the worker has not yet run.
 if pr.DisconnectUntil>0&&now>=pr.DisconnectUntil||pr.DisconnectUntil==0&&now>=pr.LastSeen+ffDisconnectGrace.Milliseconds(){return v,ErrConflict}
 var record any
 switch x.Type{
 case "heartbeat","reconnect":
  pr.LastSeen=now;pr.DisconnectUntil=0;record=map[string]any{"seat":seat,"at":now}
 case "disconnect":
  if pr.DisconnectUntil==0{pr.DisconnectUntil=now+ffDisconnectGrace.Milliseconds()};record=map[string]any{"seat":seat,"until":pr.DisconnectUntil}
 case "abandon":
  pr.Substituted=true;pr.DisconnectUntil=0;record=map[string]any{"seat":seat,"at":now}
 default:
  if pr.DisconnectUntil>0||m.Engine.Active==nil||*m.Engine.Active!=seat||p.Deadline>0&&now>=p.Deadline{return v,ErrConflict}
  a:=ff.Action{Type:x.Type,Seat:seat,Revision:m.Engine.Revision,Card:x.Card}
  pr.LastSeen=now
  if e=ffApply(m,a,now);e!=nil{return v,e};record=p.Replay.Steps[len(p.Replay.Steps)-1]
 }
 if x.Type=="abandon"{if m.Engine.Active!=nil&&*m.Engine.Active==seat{p.Deadline=0};if ffAllHumansGone(m){p.Status="abandoned"}}
 ffSchedule(m,now,false)
 if e=ffPersist(ctx,tx,m,x.Type,record);e!=nil{return v,e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_requests(match_id,subject,request_id,fingerprint,revision) VALUES($1,$2,$3,$4,$5)",id,viewer,x.RequestID,fingerprint,p.Revision);e!=nil{return v,e}
 v=ffProject(m,viewer,p.Revision);return v,tx.Commit()
}
func ffBotAction(m *ffMatch)(ff.Action,error){
 legal:=ff.LegalActions(m.Engine);if len(legal)==0{return ff.Action{},ErrUnavailable}
 seat:=legal[0].Seat;difficulty:=m.Seats[seat].Difficulty;if difficulty==""{difficulty="medium"}
 // Policy sees only its own legal cards and public trick/trump. No stock/opponent reads.
 if legal[0].Type=="deal"||legal[0].Type=="next-hand"{return legal[0],nil}
 if legal[0].Type=="decline"{if difficulty=="easy"||len(legal)==1{return legal[0],nil};for _,a:=range legal[1:]{if m.Engine.Trump!=nil&&ff.EffectiveSuit(a.Card,*m.Engine.Trump)!=*m.Engine.Trump{return a,nil}};return legal[0],nil}
 if difficulty=="easy"{return legal[0],nil}
 s:=m.Engine;chosen:=legal[0]
 if s.Trump==nil{return chosen,nil}
 order:=func(card string)int{r:=ff.RankOrder(ff.EffectiveSuit(card,*s.Trump),*s.Trump,s.Config.Options.AceHigh);return slices.Index(r,card)}
 if difficulty=="hard"&&len(s.Current)>0{
  cards:=[]string{};for _,p:=range s.Current{cards=append(cards,p.Card)}
  for _,a:=range legal{candidate:=append(slices.Clone(cards),a.Card);if ff.TrickWinner(candidate,*s.Trump,s.Config.Options.AceHigh)==len(cards){return a,nil}}
 }
 for _,a:=range legal{if order(a.Card)>order(chosen.Card){chosen=a}}
 return chosen,nil
}
func ffAllHumansGone(m *ffMatch)bool{for i:=range m.Seats{if !ffIsBot(m,i){return false}};return true}
func(s *FortyFivesMatches)work(ctx context.Context,id string)error{return s.workWithClock(ctx,id,ffNow)}
// Internal clock seam for isolated database qualification; production always uses PostgreSQL time.
func(s *FortyFivesMatches)workWithClock(ctx context.Context,id string,clock func(context.Context,*sql.Tx)(int64,error))error{
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();m,e:=ffReadMatch(ctx,tx,id);if e!=nil{return e}
 p:=&m.Private;if p.Status!="active"{return nil};now,e:=clock(ctx,tx);if e!=nil{return e};if p.WorkAt==0||p.WorkAt>now{return nil}
 // Workers can settle a match and insert results referencing multiple members.
 // Use the same member lock order as participant and spectator operations.
 if _,e=ffLockMembers(ctx,tx,m.Seats,"");e!=nil{return e}
 now,e=clock(ctx,tx);if e!=nil{return e}
 expired:=[]int{};for i,pr:=range p.Presence{if !ffIsBot(m,i)&&(pr.DisconnectUntil>0&&pr.DisconnectUntil<=now||pr.DisconnectUntil==0&&pr.LastSeen+ffDisconnectGrace.Milliseconds()<=now){expired=append(expired,i)}}
 if m.Engine.Active!=nil&&p.Deadline>0&&p.Deadline<=now&&!ffIsBot(m,*m.Engine.Active)&&!slices.Contains(expired,*m.Engine.Active){expired=append(expired,*m.Engine.Active)}
 if len(expired)>0{for _,i:=range expired{p.Presence[i].Substituted=true;p.Presence[i].DisconnectUntil=0};if ffAllHumansGone(m){p.Status="abandoned"};if m.Engine.Active!=nil&&ffIsBot(m,*m.Engine.Active){p.Deadline=0};ffSchedule(m,now,false);if e=ffPersist(ctx,tx,m,"substitution",map[string]any{"seats":expired,"at":now});e!=nil{return e};return tx.Commit()}
 if m.Engine.Active==nil{return ErrUnavailable}
 if len(p.Replay.Steps)>=ffMaxActions{p.Status="abandoned";ffSchedule(m,now,true);if e=ffPersist(ctx,tx,m,"action-limit",map[string]any{"at":now});e!=nil{return e};return tx.Commit()}
 if !ffIsBot(m,*m.Engine.Active)&&m.Engine.Phase!="setup"&&m.Engine.Phase!="deal"&&m.Engine.Phase!="hand-settlement"{return fmt.Errorf("unexpected due Forty-Fives turn")}
 a,e:=ffBotAction(m);if e!=nil{return e};if e=ffApply(m,a,now);e!=nil{return e}
 if e=ffPersist(ctx,tx,m,"server-action",p.Replay.Steps[len(p.Replay.Steps)-1]);e!=nil{return e};return tx.Commit()
}
func(s *FortyFivesMatches)Sweep(ctx context.Context)error{
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT id FROM bg_account_social.ff_matches WHERE status='active' AND work_at<=clock_timestamp() ORDER BY work_at,id LIMIT 16");if e!=nil{return e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 var combined error;for _,id:=range ids{if e=ctx.Err();e!=nil{return e};if e=s.work(ctx,id);e!=nil{combined=errors.Join(combined,e)}};return combined
}

func ffVerifyJournal(ctx context.Context,tx *sql.Tx,m *ffMatch)error{
 p:=m.Private
 rows,e:=tx.QueryContext(ctx,"SELECT revision,kind,record,before_digest,after_digest FROM bg_account_social.ff_events WHERE match_id=$1 ORDER BY revision",p.ID)
 if e!=nil{return e};defer rows.Close()
 var prev []byte;var count int64;steps:=0
 for rows.Next(){if e=ctx.Err();e!=nil{return e};var rev int64;var kind string;var raw,before,after []byte
  if e=rows.Scan(&rev,&kind,&raw,&before,&after);e!=nil{return e};count++
  if rev!=count||!bytes.Equal(before,prev)||len(after)!=32{return ErrUnavailable}
  switch kind{
  case "started","server-action","play","rob","decline":
   if steps>=len(p.Replay.Steps)||rev==1&&kind!="started"||rev>1&&kind=="started"{return ErrUnavailable}
   var step ff.AuthorityStep;if json.Unmarshal(raw,&step)!=nil||!bytes.Equal(ffJSON(step),ffJSON(p.Replay.Steps[steps])){return ErrUnavailable};steps++
  case "heartbeat","reconnect","disconnect","abandon","substitution","action-limit":
   if rev==1{return ErrUnavailable};var record map[string]any;if json.Unmarshal(raw,&record)!=nil||record==nil{return ErrUnavailable}
  default:return ErrUnavailable
  };prev=slices.Clone(after)
 }
 if e=rows.Err();e!=nil{return e};if count!=p.Revision||steps!=len(p.Replay.Steps)||!bytes.Equal(prev,m.Digest){return ErrUnavailable};return nil
}
func(s *FortyFivesMatches)ByRoom(ctx context.Context,viewer,room string)(FFView,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(room){return FFView{},ErrInvalid}
 var id string;e:=s.Store.DB.QueryRowContext(ctx,"SELECT id FROM bg_account_social.ff_matches WHERE room_id=$1",room).Scan(&id)
 if errors.Is(e,sql.ErrNoRows){return FFView{},ErrNotFound};if e!=nil{return FFView{},e};return s.Get(ctx,viewer,id)
}
