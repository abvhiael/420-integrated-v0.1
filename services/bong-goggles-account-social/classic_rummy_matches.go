package social

import(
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
 ru "github.com/420integrated/420-integrated/packages/rummy"
)

type RummyMatches struct{Store *Store; mu sync.Mutex; verified map[string]string; clockAnchor time.Time; clockUTC int64}
type RummySeat struct{Seat int `json:"seat"`;Subject string `json:"subject,omitempty"`;Difficulty string `json:"difficulty,omitempty"`;Avatar string `json:"avatar"`}
type RummyConfig struct{Variant string `json:"variant"`;Kind string `json:"kind"`;Target int `json:"target"`}
type RummyLobby struct{Revision int64 `json:"revision"`;Config RummyConfig `json:"config"`;Ready []string `json:"ready"`}
type RummyView struct{ID string `json:"id"`;RoomID string `json:"roomId"`;Seat int `json:"seat"`;Seats []RummySeat `json:"seats"`;State map[string]any `json:"state"`;AcceptedRevision int64 `json:"acceptedRevision,omitempty"`}
type RummyRequest struct{Version string `json:"version"`;RequestID string `json:"requestId"`;ExpectedRevision int64 `json:"expectedRevision"`;Type string `json:"type"`;Payload json.RawMessage `json:"payload"`}
type rummyRecord struct{id,room string;seats []RummySeat;state ru.State;digest []byte;work *time.Time}
func rummyJSON(v any)[]byte{b,e:=json.Marshal(v);if e!=nil{panic("invalid internal Rummy value")};return b}
func rummyCanonical(raw []byte)[]byte{var x any;if json.Unmarshal(raw,&x)!=nil{return nil};return rummyJSON(x)}
func rummyDigest(s ru.State)[]byte{h:=sha256.Sum256(rummyJSON(s));return h[:]}
func rummyAvatar(n int)string{return fmt.Sprintf("avatar-%02d",n)}
func rummyAvatarOK(a string)bool{for i:=1;i<=25;i++{if a==rummyAvatar(i){return true}};return false}
func rummyConfigOK(c RummyConfig)bool{if c.Variant!="classic"&&c.Variant!="joker"{return false};switch c.Kind{case "hands":return c.Target==1||c.Target==3||c.Target==5||c.Target==10;case "points":return c.Target==100||c.Target==250||c.Target==500};return false}
func rummySeat(r rummyRecord,viewer string)int{for _,s:=range r.seats{if s.Subject==viewer&&viewer!=""{return s.Seat}};return -1}
func rummyPeers(ctx context.Context,tx *sql.Tx,seats []RummySeat)error{peers:=[]string{};for _,s:=range seats{if s.Subject!=""{peers=append(peers,s.Subject)}};sort.Strings(peers);for i,a:=range peers{for _,b:=range peers[i+1:]{if e:=lockPeerPair(ctx,tx,a,b);e!=nil{return e};blocked,e:=blockedBetween(ctx,tx,a,b);if e!=nil{return e};if blocked{return ErrForbidden}}};return nil}
func rummyProject(r rummyRecord,viewer string,accepted int64)(RummyView,error){seat:=rummySeat(r,viewer);if seat<0{return RummyView{},ErrNotFound};p,e:=ru.SeatProjection(r.state,seat);if e!=nil{return RummyView{},ErrUnavailable};if !r.state.Connected[seat]{p["legalActions"]=[]ru.Action{}};return RummyView{r.id,r.room,seat,r.seats,p,accepted},nil}
func rummyRoom(ctx context.Context,tx *sql.Tx,viewer,id string)(ClassicRoom,error){
 var r ClassicRoom;if !uuid.MatchString(viewer)||!uuid.MatchString(id){return r,ErrInvalid}
 r,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",id));if errors.Is(e,sql.ErrNoRows)||e==nil&&r.GameID!="rummy"{return r,ErrNotFound};if e!=nil{return r,e}
 var member bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND subject=$2 AND controller='human')",id,viewer).Scan(&member);e!=nil{return r,e};if !member{return r,ErrNotFound};var blocked bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats s JOIN bg_account_social.blocks b ON (b.blocker=$2 AND b.blocked=s.subject) OR (b.blocked=$2 AND b.blocker=s.subject) WHERE s.room_id=$1)",id,viewer).Scan(&blocked);e!=nil{return r,e};if blocked{return r,ErrForbidden};return r,nil
}
func rummyLobby(ctx context.Context,tx *sql.Tx,r ClassicRoom)(RummyLobby,error){
 v:=RummyLobby{Revision:r.Revision,Config:RummyConfig{"classic","hands",5},Ready:[]string{}}
 e:=tx.QueryRowContext(ctx,"SELECT variant,kind,target FROM bg_account_social.rummy_config WHERE room_id=$1",r.ID).Scan(&v.Config.Variant,&v.Config.Kind,&v.Config.Target);if e!=nil&&!errors.Is(e,sql.ErrNoRows){return v,e}
 rows,e:=tx.QueryContext(ctx,"SELECT s.subject FROM bg_account_social.classic_room_seats s JOIN bg_account_social.rummy_ready a ON a.room_id=s.room_id AND a.subject=s.subject WHERE s.room_id=$1 AND s.controller='human' AND a.revision=$2 AND a.ready ORDER BY s.seat_index",r.ID,r.Revision);if e!=nil{return v,e};defer rows.Close();for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{return v,e};v.Ready=append(v.Ready,id)};return v,rows.Err()
}
func(s *RummyMatches)Lobby(ctx context.Context,viewer,id string)(RummyLobby,error){tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return RummyLobby{},e};defer tx.Rollback();r,e:=rummyRoom(ctx,tx,viewer,id);if e!=nil{return RummyLobby{},e};return rummyLobby(ctx,tx,r)}
func(s *RummyMatches)Configure(ctx context.Context,viewer,id string,rev int64,c RummyConfig)(RummyLobby,error){
 var out RummyLobby;if !rummyConfigOK(c){return out,ErrInvalid};tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback();r,e:=rummyRoom(ctx,tx,viewer,id);if e!=nil{return out,e};if r.Host!=viewer{return out,ErrForbidden};if r.Revision!=rev||(r.Status!="open"&&r.Status!="ready"){return out,ErrConflict}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_config(room_id,variant,kind,target) VALUES($1,$2,$3,$4) ON CONFLICT(room_id) DO UPDATE SET variant=EXCLUDED.variant,kind=EXCLUDED.kind,target=EXCLUDED.target",id,c.Variant,c.Kind,c.Target);e!=nil{return out,e}
 if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id);e!=nil{return out,e};r.Revision++;out,e=rummyLobby(ctx,tx,r);if e!=nil{return out,e};return out,tx.Commit()
}
func(s *RummyMatches)SetReady(ctx context.Context,viewer,id string,rev int64,ready bool,avatar string)(RummyLobby,error){
 var out RummyLobby;if !rummyAvatarOK(avatar){return out,ErrInvalid};tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback();r,e:=rummyRoom(ctx,tx,viewer,id);if e!=nil{return out,e};if r.Status!="ready"||r.Revision!=rev{return out,ErrConflict}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_ready(room_id,subject,revision,ready,avatar) VALUES($1,$2,$3,$4,$5) ON CONFLICT(room_id,subject) DO UPDATE SET revision=EXCLUDED.revision,ready=EXCLUDED.ready,avatar=EXCLUDED.avatar",id,viewer,rev,ready,avatar);e!=nil{return out,e};out,e=rummyLobby(ctx,tx,r);if e!=nil{return out,e};return out,tx.Commit()
}
func(s *RummyMatches) now(ctx context.Context,tx *sql.Tx)(int64,error){var db time.Time;if e:=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&db);e!=nil{return 0,e};s.mu.Lock();defer s.mu.Unlock();wall:=db.UnixMilli();if !s.clockAnchor.IsZero(){elapsed:=s.clockUTC+time.Since(s.clockAnchor).Milliseconds();if elapsed>wall{wall=elapsed}};s.clockAnchor=time.Now();s.clockUTC=wall;return wall,nil}
func rummySchedule(r *rummyRecord,now int64){
 r.work=nil;var at *int64;consider:=func(v *int64){if v!=nil&&(at==nil||*v<*at){n:=*v;at=&n}}
 if r.state.Status=="hand_complete"{n:=now+10000;consider(&n)}else if r.state.Status=="active"{consider(r.state.DeadlineMs);for _,d:=range r.state.DisconnectedUntil{consider(d)};if r.state.Turn!=nil&&r.seats[*r.state.Turn].Difficulty!=""{n:=now+500;consider(&n)}}
 if at!=nil{t:=time.UnixMilli(*at);r.work=&t}
}
func(s *RummyMatches)remember(r rummyRecord){s.mu.Lock();defer s.mu.Unlock();if s.verified==nil||len(s.verified)>=128{s.verified=map[string]string{}};s.verified[r.id]=string(r.digest)}
func(s *RummyMatches)read(ctx context.Context,tx *sql.Tx,id string)(rummyRecord,*ru.Authority,error){
 r:=rummyRecord{id:id};var raw []byte;var rev int64;var status string
 e:=tx.QueryRowContext(ctx,"SELECT room_id,revision,status,state,digest,work_at FROM bg_account_social.rummy_matches WHERE id=$1 FOR UPDATE",id).Scan(&r.room,&rev,&status,&raw,&r.digest,&r.work);if errors.Is(e,sql.ErrNoRows){return r,nil,ErrNotFound};if e!=nil{return r,nil,e}
 if json.Unmarshal(raw,&r.state)!=nil||r.state.MatchID!=id||r.state.Revision!=rev||r.state.Status!=status||r.state.PlayerCount<2||r.state.PlayerCount>4||len(r.state.Avatars)!=r.state.PlayerCount||len(r.state.Hands)!=r.state.PlayerCount||len(r.state.Connected)!=r.state.PlayerCount||len(r.state.DisconnectedUntil)!=r.state.PlayerCount||len(r.state.Scores)!=r.state.PlayerCount||len(r.state.PlayedBefore)!=r.state.PlayerCount||!bytes.Equal(rummyDigest(r.state),r.digest)||ru.AssertConservation(r.state)!=nil{return r,nil,ErrUnavailable}
 rows,e:=tx.QueryContext(ctx,"SELECT seat,subject,difficulty,avatar FROM bg_account_social.rummy_seats WHERE match_id=$1 ORDER BY seat",id);if e!=nil{return r,nil,e};for rows.Next(){var p RummySeat;var sub,diff sql.NullString;if e=rows.Scan(&p.Seat,&sub,&diff,&p.Avatar);e!=nil{rows.Close();return r,nil,e};p.Subject=sub.String;p.Difficulty=diff.String;if p.Seat!=len(r.seats)||p.Seat>=r.state.PlayerCount||p.Avatar!=r.state.Avatars[p.Seat]||((p.Subject=="")== (p.Difficulty=="")){rows.Close();return r,nil,ErrUnavailable};r.seats=append(r.seats,p)};e=rows.Err();rows.Close();if e!=nil{return r,nil,e};if len(r.seats)!=r.state.PlayerCount||len(r.seats)<2||len(r.seats)>4{return r,nil,ErrUnavailable}
 var tip []byte;if e=tx.QueryRowContext(ctx,"SELECT after_digest FROM bg_account_social.rummy_events WHERE match_id=$1 AND revision=$2",id,rev).Scan(&tip);e!=nil||!bytes.Equal(tip,r.digest){return r,nil,ErrUnavailable}
 s.mu.Lock();cached:=s.verified[id]==string(r.digest);s.mu.Unlock()
 if cached{a,e:=ru.RestoreVerifiedSnapshot(r.state);return r,a,e}
 transcript,e:=ru.PrivateTranscript(r.state);if e!=nil||int64(len(transcript.Records))!=rev{return r,nil,ErrUnavailable}
 rows,e=tx.QueryContext(ctx,"SELECT revision,record,before_digest,after_digest FROM bg_account_social.rummy_events WHERE match_id=$1 ORDER BY revision",id);if e!=nil{return r,nil,e}
 var last []byte;digests:=[][]byte{};idx:=0
 for rows.Next(){if e=ctx.Err();e!=nil{rows.Close();return r,nil,e};var n int64;var b,prev,next []byte;var rec ru.ReplayRecord;if e=rows.Scan(&n,&b,&prev,&next);e!=nil{rows.Close();return r,nil,e};if idx>=len(transcript.Records)||n!=int64(idx+1)||!bytes.Equal(last,prev)||len(next)!=32||json.Unmarshal(b,&rec)!=nil||!bytes.Equal(rummyCanonical(rummyJSON(rec)),rummyCanonical(rummyJSON(transcript.Records[idx]))){rows.Close();return r,nil,ErrUnavailable};last=next;digests=append(digests,append([]byte(nil),next...));idx++}
 e=rows.Err();rows.Close();if e!=nil{return r,nil,e};if idx!=len(transcript.Records)||!bytes.Equal(last,r.digest){return r,nil,ErrUnavailable};a,e:=ru.ReplayChecked(transcript,func(st ru.State)error{if st.Revision<1||st.Revision>int64(len(digests))||!bytes.Equal(rummyDigest(st),digests[st.Revision-1]){return ErrUnavailable};return nil});if e!=nil||!bytes.Equal(rummyDigest(a.PrivateState()),r.digest){return r,nil,ErrUnavailable};return r,a,nil
}
func rummyEvent(ctx context.Context,tx *sql.Tx,r rummyRecord,before []byte)error{
 t,e:=ru.PrivateTranscript(r.state);if e!=nil||len(t.Records)==0{return ErrUnavailable};rec:=t.Records[len(t.Records)-1];if rec.Revision!=r.state.Revision{return ErrUnavailable}
 _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_events(match_id,revision,record,before_digest,after_digest) VALUES($1,$2,$3,$4,$5)",r.id,r.state.Revision,string(rummyJSON(rec)),before,r.digest);return e
}
func(s *RummyMatches)Start(ctx context.Context,viewer,roomID string)(RummyView,error){
 var out RummyView;tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback();room,e:=rummyRoom(ctx,tx,viewer,roomID);if e!=nil{return out,e};if room.Host!=viewer{return out,ErrForbidden}
 if room.Status=="in_game"||room.Status=="completed"{var id string;if e=tx.QueryRowContext(ctx,"SELECT id FROM bg_account_social.rummy_matches WHERE room_id=$1",roomID).Scan(&id);e!=nil{return out,ErrConflict};tx.Rollback();return s.Get(ctx,viewer,id)}
 if room.Status!="ready"{return out,ErrConflict};lobby,e:=rummyLobby(ctx,tx,room);if e!=nil{return out,e};if !rummyConfigOK(lobby.Config){return out,ErrUnavailable}
 r:=rummyRecord{room:roomID};rows,e:=tx.QueryContext(ctx,"SELECT seat_index,controller,subject,difficulty,team FROM bg_account_social.classic_room_seats WHERE room_id=$1 ORDER BY seat_index",roomID);if e!=nil{return out,e}
 for rows.Next(){var p RummySeat;var ctl string;var sub,diff sql.NullString;var team int;if e=rows.Scan(&p.Seat,&ctl,&sub,&diff,&team);e!=nil{rows.Close();return out,e};p.Subject=sub.String;p.Difficulty=diff.String;p.Avatar=rummyAvatar(p.Seat+1);if p.Seat!=len(r.seats)||team!=p.Seat||ctl!="human"&&ctl!="bot"||((p.Subject=="")== (p.Difficulty=="")){rows.Close();return out,ErrConflict};r.seats=append(r.seats,p)};e=rows.Err();rows.Close();if e!=nil{return out,e};if len(r.seats)!=room.SeatCount||rummySeat(r,viewer)!=0{return out,ErrConflict}
 if e=rummyPeers(ctx,tx,r.seats);e!=nil{return out,e};avatars:=[]string{};used:=map[string]bool{};for i,p:=range r.seats{if p.Subject!=""{if e=tx.QueryRowContext(ctx,"SELECT avatar FROM bg_account_social.rummy_ready WHERE room_id=$1 AND subject=$2 AND revision=$3 AND ready",roomID,p.Subject,room.Revision).Scan(&p.Avatar);errors.Is(e,sql.ErrNoRows){return out,ErrConflict}else if e!=nil{return out,e};r.seats[i]=p;used[p.Avatar]=true}};for i,p:=range r.seats{if p.Subject==""{for n:=1;n<=25;n++{candidate:=rummyAvatar(n);if !used[candidate]{p.Avatar=candidate;used[candidate]=true;break}};r.seats[i]=p};avatars=append(avatars,p.Avatar)}
 r.id,e=newID();if e!=nil{return out,e};a,e:=ru.New(ru.Settings{MatchID:r.id,Variant:lobby.Config.Variant,Mode:"online",PlayerCount:room.SeatCount,Config:ru.Config{Kind:lobby.Config.Kind,Limit:lobby.Config.Target},Avatars:avatars});if e!=nil{return out,ErrInvalid};now,e:=s.now(ctx,tx);if e!=nil{return out,e};if _,e=a.Start("server-start",now);e!=nil{return out,ErrUnavailable};r.state=a.PrivateState();r.digest=rummyDigest(r.state);rummySchedule(&r,now)
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_matches(id,room_id,revision,status,state,digest,work_at) VALUES($1,$2,$3,$4,$5,$6,$7)",r.id,r.room,r.state.Revision,r.state.Status,string(rummyJSON(r.state)),r.digest,r.work);e!=nil{return out,e}
 for _,p:=range r.seats{var sub,diff any;if p.Subject!=""{sub=p.Subject}else{diff=p.Difficulty};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_seats(match_id,seat,subject,difficulty,avatar) VALUES($1,$2,$3,$4,$5)",r.id,p.Seat,sub,diff,p.Avatar);e!=nil{return out,e}}
 if e=rummyEvent(ctx,tx,r,nil);e!=nil{return out,e};if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='in_game',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",roomID);e!=nil{return out,e};out,e=rummyProject(r,viewer,0);if e!=nil{return out,e};if e=tx.Commit();e!=nil{return out,e};s.remember(r);return out,nil
}
func rummyMember(ctx context.Context,tx *sql.Tx,id,viewer string)error{if !uuid.MatchString(id)||!uuid.MatchString(viewer){return ErrInvalid};var ok bool;if e:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.rummy_seats WHERE match_id=$1 AND subject=$2)",id,viewer).Scan(&ok);e!=nil{return e};if !ok{return ErrNotFound};return nil}
func(s *RummyMatches)Get(ctx context.Context,viewer,id string)(RummyView,error){var out RummyView;tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback();if e=rummyMember(ctx,tx,id,viewer);e!=nil{return out,e};r,a,e:=s.read(ctx,tx,id);if e!=nil{return out,e};if e=rummyPeers(ctx,tx,r.seats);e!=nil{return out,e};now,e:=s.now(ctx,tx);if e!=nil{return out,e};if e=s.expire(ctx,tx,&r,a,now);e!=nil{return out,e};out,e=rummyProject(r,viewer,0);if e!=nil{return out,e};if e=tx.Commit();e!=nil{return out,e};s.remember(r);return out,nil}
func(s *RummyMatches)persist(ctx context.Context,tx *sql.Tx,r *rummyRecord,a *ru.Authority,now int64)error{
 old:=r.state;before:=r.digest;r.state=a.PrivateState();if r.state.Revision!=old.Revision+1{return ErrUnavailable};r.digest=rummyDigest(r.state);rummySchedule(r,now)
 if _,e:=tx.ExecContext(ctx,"UPDATE bg_account_social.rummy_matches SET revision=$2,status=$3,state=$4,digest=$5,work_at=$6,updated_at=clock_timestamp() WHERE id=$1",r.id,r.state.Revision,r.state.Status,string(rummyJSON(r.state)),r.digest,r.work);e!=nil{return e};if e:=rummyEvent(ctx,tx,*r,before);e!=nil{return e}
 if len(r.state.SettlementHistory)>len(old.SettlementHistory){if len(r.state.SettlementHistory)!=len(old.SettlementHistory)+1{return ErrUnavailable};if _,e:=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_hands(match_id,hand_number,revision,result) VALUES($1,$2,$3,$4)",r.id,len(r.state.SettlementHistory),r.state.Revision,string(rummyJSON(r.state.Settlement)));e!=nil{return e}}
 if r.state.Status=="complete"||r.state.Status=="abandoned"{summary:=map[string]any{"variant":r.state.Variant,"scores":r.state.Scores,"winners":r.state.MatchWinners,"hands":len(r.state.SettlementHistory),"abandonment":r.state.Abandonment};if _,e:=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_results(match_id,revision,status,result) VALUES($1,$2,$3,$4)",r.id,r.state.Revision,r.state.Status,string(rummyJSON(summary)));e!=nil{return e}
 for _,p:=range r.seats{if p.Subject==""{continue};result:="loss";if r.state.Status=="abandoned"{result="abandoned"}else{for _,winner:=range r.state.MatchWinners{if winner==p.Seat{result="win";if len(r.state.MatchWinners)>1{result="tie"}}}};if _,e:=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_statistics(match_id,subject,result,points,hands) VALUES($1,$2,$3,$4,$5)",r.id,p.Subject,result,r.state.Scores[p.Seat],len(r.state.SettlementHistory));e!=nil{return e}}
 if _,e:=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='completed',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",r.room);e!=nil{return e}}
 return nil
}
func rummyEnvelope(r rummyRecord,id,kind string,payload json.RawMessage)ru.Envelope{return ru.Envelope{Version:ru.Version,MatchID:r.id,CommandID:id,ExpectedRevision:r.state.Revision,Type:kind,Payload:payload}}
func(s *RummyMatches)expire(ctx context.Context,tx *sql.Tx,r *rummyRecord,a *ru.Authority,now int64)error{if r.state.Status!="active"||ru.Expiry(now,r.state.DeadlineMs,r.state.DisconnectedUntil)==nil{return nil};env:=rummyEnvelope(*r,fmt.Sprintf("expiry-%d",r.state.Revision),"EXPIRE",rummyJSON(map[string]int64{"nowMs":now}));if _,e:=a.Apply(nil,env,now);e!=nil{return ErrUnavailable};return s.persist(ctx,tx,r,a,now)}
func rummyRequestOK(x RummyRequest)bool{if x.Version!=ru.Version||!uuid.MatchString(x.RequestID)||x.ExpectedRevision<1||x.ExpectedRevision>100000||len(x.Payload)>3500||!noDuplicateJSON(x.Payload){return false};var p map[string]json.RawMessage;if json.Unmarshal(x.Payload,&p)!=nil||p==nil{return false};switch x.Type{case "DRAW_STOCK","DRAW_DISCARD","LEAVE","NEXT_HAND","DISCONNECT","RECONNECT":return len(p)==0;case "MELD","LAY_OFF","DISCARD":return true};return false}
func(s *RummyMatches)Act(ctx context.Context,viewer,id string,x RummyRequest)(RummyView,error){
 var out RummyView;if !rummyRequestOK(x){return out,ErrInvalid};tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback();if e=rummyMember(ctx,tx,id,viewer);e!=nil{return out,e};r,a,e:=s.read(ctx,tx,id);if e!=nil{return out,e};if e=rummyPeers(ctx,tx,r.seats);e!=nil{return out,e}
 seat:=rummySeat(r,viewer);var payload any;if json.Unmarshal(x.Payload,&payload)!=nil{return out,ErrInvalid};hash:=sha256.Sum256(rummyJSON(map[string]any{"version":x.Version,"expectedRevision":x.ExpectedRevision,"type":x.Type,"payload":payload}));var previous []byte;var accepted int64
 e=tx.QueryRowContext(ctx,"SELECT fingerprint,revision FROM bg_account_social.rummy_requests WHERE match_id=$1 AND subject=$2 AND request_id=$3",id,viewer,x.RequestID).Scan(&previous,&accepted)
 if e==nil{if !bytes.Equal(previous,hash[:]){return out,ErrConflict};return rummyProject(r,viewer,accepted)};if !errors.Is(e,sql.ErrNoRows){return out,e}
 now,e:=s.now(ctx,tx);if e!=nil{return out,e};rev:=r.state.Revision;if e=s.expire(ctx,tx,&r,a,now);e!=nil{return out,e};if r.state.Revision!=rev{if e=tx.Commit();e!=nil{return out,e};s.remember(r);return out,ErrConflict};if x.ExpectedRevision!=rev{return out,ErrConflict}
 var receipt ru.Receipt;cmdID:="human-"+x.RequestID
 switch x.Type{case "NEXT_HAND":if seat!=0{return out,ErrForbidden};receipt,e=a.NextHand(cmdID,now)
 case "DISCONNECT","RECONNECT":receipt,e=a.Apply(nil,rummyEnvelope(r,cmdID+"-"+fmt.Sprint(seat),x.Type,rummyJSON(map[string]any{"seat":seat,"nowMs":now})),now)
 default:receipt,e=a.Apply(&seat,rummyEnvelope(r,cmdID,x.Type,x.Payload),now)}
 if e!=nil{switch e.Error(){case "INVALID_COMMAND":return out,ErrInvalid;case "UNAUTHORIZED":return out,ErrForbidden;default:return out,ErrConflict}}
 if e=s.persist(ctx,tx,&r,a,now);e!=nil{return out,e};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.rummy_requests(match_id,subject,request_id,fingerprint,revision) VALUES($1,$2,$3,$4,$5)",id,viewer,x.RequestID,hash[:],receipt.Revision);e!=nil{return out,e}
 out,e=rummyProject(r,viewer,receipt.Revision);if e!=nil{return out,e};if e=tx.Commit();e!=nil{return out,e};s.remember(r);return out,nil
}
func(s *RummyMatches)List(ctx context.Context,viewer string)([]map[string]any,error){if !uuid.MatchString(viewer){return nil,ErrInvalid};rows,e:=s.Store.DB.QueryContext(ctx,"SELECT m.id,m.room_id,m.revision,m.status FROM bg_account_social.rummy_matches m JOIN bg_account_social.rummy_seats p ON p.match_id=m.id WHERE p.subject=$1 AND NOT EXISTS(SELECT 1 FROM bg_account_social.rummy_seats o JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=o.subject) OR (b.blocked=$1 AND b.blocker=o.subject) WHERE o.match_id=m.id) ORDER BY m.updated_at DESC,m.id LIMIT 100",viewer);if e!=nil{return nil,e};defer rows.Close();out:=[]map[string]any{};for rows.Next(){var id,room,status string;var rev int64;if e=rows.Scan(&id,&room,&rev,&status);e!=nil{return nil,e};out=append(out,map[string]any{"id":id,"roomId":room,"revision":rev,"status":status})};return out,rows.Err()}
func(s *RummyMatches)History(ctx context.Context,viewer string)(map[string]any,error){if !uuid.MatchString(viewer){return nil,ErrInvalid};tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead});if e!=nil{return nil,e};defer tx.Rollback();var games,wins,losses,ties,abandoned,points,hands int64
 if e=tx.QueryRowContext(ctx,"SELECT count(*),count(*) FILTER(WHERE result='win'),count(*) FILTER(WHERE result='loss'),count(*) FILTER(WHERE result='tie'),count(*) FILTER(WHERE result='abandoned'),COALESCE(sum(points),0),COALESCE(sum(hands),0) FROM bg_account_social.rummy_statistics WHERE subject=$1",viewer).Scan(&games,&wins,&losses,&ties,&abandoned,&points,&hands);e!=nil{return nil,e}
 rows,e:=tx.QueryContext(ctx,"SELECT r.match_id,r.status,r.result,r.completed_at,p.result,p.points,p.hands FROM bg_account_social.rummy_results r JOIN bg_account_social.rummy_statistics p ON p.match_id=r.match_id WHERE p.subject=$1 ORDER BY r.completed_at DESC,r.match_id LIMIT 100",viewer);if e!=nil{return nil,e};history:=[]map[string]any{};for rows.Next(){var id,status,result string;var at time.Time;var raw []byte;var p,h int;if e=rows.Scan(&id,&status,&raw,&at,&result,&p,&h);e!=nil{rows.Close();return nil,e};history=append(history,map[string]any{"id":id,"status":status,"summary":json.RawMessage(raw),"completedAt":at,"result":result,"points":p,"hands":h})};e=rows.Err();rows.Close();if e!=nil{return nil,e};if e=tx.Commit();e!=nil{return nil,e};return map[string]any{"history":history,"matches":games,"wins":wins,"losses":losses,"ties":ties,"abandoned":abandoned,"points":points,"hands":hands},nil}
func(s *RummyMatches)Sweep(ctx context.Context)error{tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};now,e:=s.now(ctx,tx);tx.Rollback();if e!=nil{return e};rows,e:=s.Store.DB.QueryContext(ctx,"SELECT id FROM bg_account_social.rummy_matches WHERE work_at<=$1 ORDER BY work_at,id LIMIT 16",time.UnixMilli(now));if e!=nil{return e};ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e};var failed error;for _,id:=range ids{if e=s.work(ctx,id);e!=nil{failed=e}};return failed}
func(s *RummyMatches)work(ctx context.Context,id string)error{tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();r,a,e:=s.read(ctx,tx,id);if e!=nil{return e};now,e:=s.now(ctx,tx);if e!=nil{return e};if r.work==nil||r.work.UnixMilli()>now{return nil};before:=r.state.Revision
 if e=s.expire(ctx,tx,&r,a,now);e!=nil{return e};if r.state.Revision==before{switch r.state.Status{case "hand_complete":if _,e=a.NextHand(fmt.Sprintf("next-%d",before),now);e!=nil{return e}
 case "active":seat:=*r.state.Turn;if r.seats[seat].Difficulty==""{return nil};v,e:=a.SeatState(seat);if e!=nil{return e};action,e:=rummyComputer(v,r.seats[seat].Difficulty);if e!=nil{return e};kind,ok:=action["type"].(string);if !ok{return ErrUnavailable};p:=map[string]any{};for k,x:=range action{if k!="type"{p[k]=x}};if _,e=a.Apply(&seat,rummyEnvelope(r,fmt.Sprintf("bot-%d",before),kind,rummyJSON(p)),now);e!=nil{return e}
 default:return nil};if e=s.persist(ctx,tx,&r,a,now);e!=nil{return e}}
 if e=tx.Commit();e!=nil{return e};s.remember(r);return nil
}
