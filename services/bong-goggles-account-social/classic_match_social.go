package social

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "errors"
 "time"
)

// BC-1.6: a request creates a fresh *lobby*, never a match or forced seat.
// Request IDs are immutable and tied to the verified 420ID principal.
type ClassicHistoryMatch struct {
 ClassicSession
 ViewerSeat int `json:"viewerSeat"`
 Scores []int64 `json:"scores"`
 VariantID string `json:"variantId,omitempty"`
 ChessReason string `json:"chessReason,omitempty"`
 GoReason string `json:"goReason,omitempty"`
 Interrupted *bool `json:"interrupted,omitempty"`
}
type ClassicHistoryStats struct {
 SampleSize int `json:"sampleSize"`
 Completed int `json:"completed"`
 Wins int `json:"wins"`
 Losses int `json:"losses"`
 Draws *int `json:"draws,omitempty"`
 NoResults *int `json:"noResults,omitempty"`
}
type ClassicPendingInvitation struct {
 RoomID string `json:"roomId"`
 Seat int `json:"seat"`
 Inviter string `json:"inviter"`
 ExpiresAt string `json:"expiresAt"`
}
type ClassicHistory struct {
 Invitations []ClassicPendingInvitation `json:"invitations"`
 Matches []ClassicHistoryMatch `json:"matches"`
 Stats ClassicHistoryStats `json:"stats"`
}

// History is bounded, per-seat, block-filtered and uses the already-qualified
// full journal verification before extracting *public* scores. No engine
// state, private hands, seeds or journal contents leave the service.
func (s *ClassicSessions) History(ctx context.Context,viewer string)(ClassicHistory,error){
 return s.HistoryForGame(ctx,viewer,"cribbage")
}
// BC-2.6 retains the original Cribbage response exactly while deriving a
// separate 325-point account-only history and private invitation inbox.
func (s *ClassicSessions) HistoryForGame(ctx context.Context,viewer,game string)(ClassicHistory,error){
 out:=ClassicHistory{Matches:[]ClassicHistoryMatch{},Invitations:[]ClassicPendingInvitation{}}
 if !uuid.MatchString(viewer)||(game!="cribbage"&&game!="labyrinth-cribbage"&&game!="chess"&&game!=DominoesGameID&&game!=CrazyEightsGameID&&game!=EuchreGameID&&game!=RollinStonedGameID&&game!=GoFishGameID&&game!=HeartsGameID&&game!=FiveHundredGameID&&game!=TarabishGameID&&game!="go"){return out,ErrInvalid}
 var list []ClassicSession
 var e error
 if game=="go"{draws,noResults:=0,0;out.Stats.Draws=&draws;out.Stats.NoResults=&noResults;list,e=s.listGameHistory(ctx,viewer,game)}else if game==DominoesGameID||game==CrazyEightsGameID||game==EuchreGameID||game==RollinStonedGameID||game==GoFishGameID||game==HeartsGameID||(game==FiveHundredGameID||game==TarabishGameID){list,e=s.listGameHistory(ctx,viewer,game)}else if game=="chess"{
  draws:=0;out.Stats.Draws=&draws
  list,e=s.listChessHistory(ctx,viewer)
 }else{list,e=s.List(ctx,viewer)}
 if e!=nil{return out,e}
 for _,summary:=range list{
  if summary.GameID!=game{continue}
  if len(out.Matches)==20{break}
  v,e:=s.Get(ctx,viewer,summary.ID)
  if errors.Is(e,ErrNotFound){continue} // revoked/blocked between reads
  if e!=nil{return ClassicHistory{},e}
  var visible struct{
   Scores []int64 `json:"scores"`
   Variant string `json:"variant"`
   Reason string `json:"reason"`
   Config DominoesConfig `json:"config"`
  }
  if json.Unmarshal(v.PrivateView,&visible)!=nil||(game!=DominoesGameID&&game!=EuchreGameID&&game!=RollinStonedGameID&&game!=GoFishGameID&&game!=FiveHundredGameID&&game!=TarabishGameID&&len(visible.Scores)!=v.SeatCount){
   return ClassicHistory{},ErrUnavailable
  }
  scores:=append([]int64(nil),visible.Scores...)
  for _,score:=range scores{if game=="go"{if score<0||score>3000000{return ClassicHistory{},ErrUnavailable}}else if score<0||score>10000{return ClassicHistory{},ErrUnavailable}}
  if game==EuchreGameID||(game==FiveHundredGameID||game==TarabishGameID){if v.SeatCount!=4||len(scores)!=2{return ClassicHistory{},ErrUnavailable};scores=[]int64{scores[0],scores[1],scores[0],scores[1]}}
  variantID:=""
  if game==GoFishGameID{if gfFormat(visible.Variant)==0||len(scores)!=v.SeatCount{return ClassicHistory{},ErrUnavailable};variantID=visible.Variant}
  if game==DominoesGameID{var err error;variantID,err=visible.Config.Format();if err!=nil||visible.Config.SeatCount!=v.SeatCount||len(scores)!=dmTeamCount(visible.Config){return ClassicHistory{},ErrUnavailable};expanded:=make([]int64,v.SeatCount);for i:=range expanded{expanded[i]=scores[dmTeam(visible.Config,i)]};scores=expanded}
  if game=="labyrinth-cribbage"{
   switch visible.Variant{
   case "labyrinth-2p":if v.SeatCount!=2{return ClassicHistory{},ErrUnavailable}
   case "labyrinth-3p":if v.SeatCount!=3{return ClassicHistory{},ErrUnavailable}
   case "labyrinth-4p-partners","labyrinth-4p-individual":if v.SeatCount!=4{return ClassicHistory{},ErrUnavailable}
   default:return ClassicHistory{},ErrUnavailable
   }
   variantID=visible.Variant
  }
  reason:=""
  if game=="chess"{
   if v.SeatCount!=2||v.ViewerSeat<0||v.ViewerSeat>1||v.Status!="active"&&v.Status!="finished"{return ClassicHistory{},ErrUnavailable}
   reason=visible.Reason
   if v.Status=="finished"{
    if reason==""||len(reason)>40||v.TurnSeat!=nil{return ClassicHistory{},ErrUnavailable}
    expected,err:=chessResultScores(v.WinnerSeat);if err!=nil||len(expected)!=2||scores[0]!=expected[0]||scores[1]!=expected[1]{return ClassicHistory{},ErrUnavailable}
    if v.WinnerSeat==nil{*out.Stats.Draws++}
   }else if reason!=""||v.WinnerSeat!=nil||scores[0]!=0||scores[1]!=0{return ClassicHistory{},ErrUnavailable}
  }
  match:=ClassicHistoryMatch{ClassicSession:v.ClassicSession,ViewerSeat:v.ViewerSeat,Scores:scores,VariantID:variantID,ChessReason:reason}
  if game=="go"{
   if v.SeatCount!=2||v.ViewerSeat<0||v.ViewerSeat>1{return ClassicHistory{},ErrUnavailable}
   result,err:=goHistoryResult(v.ClassicSession,visible.Reason,scores);if err!=nil{return ClassicHistory{},err}
   match.GoReason=visible.Reason
   if v.Status=="active"{
    var interrupted bool
    if e=s.Store.DB.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p LEFT JOIN bg_account_social.classic_room_presence lease ON lease.room_id=p.room_id AND lease.subject=p.subject WHERE p.room_id=$1 AND p.controller='human' AND (lease.last_seen IS NULL OR lease.last_seen<=clock_timestamp()-interval '20 seconds'))`,v.RoomID).Scan(&interrupted);e!=nil{return ClassicHistory{},e}
    match.Interrupted=&interrupted
   }else if result=="draw"{*out.Stats.Draws++}else if result=="no-result"{*out.Stats.NoResults++}
  }
  out.Matches=append(out.Matches,match)
  if v.Status=="active"{continue}
  out.Stats.SampleSize++
  if v.Status=="finished" {out.Stats.Completed++}
  if v.WinnerSeat!=nil{
   // Four-player Labyrinth has two independent scoring formats; never
   // claim a free-for-all winner as a teammate of another participant.
   format:=""
   if game==DominoesGameID{format=variantID}
   if game=="labyrinth-cribbage"&&v.SeatCount==4{
    switch visible.Variant{
    case "labyrinth-4p-partners":format="partnerships"
    case "labyrinth-4p-individual":format="individual"
    default:return ClassicHistory{},ErrUnavailable
    }
   }
   if classicRoomTeam(v.GameID,v.SeatCount,*v.WinnerSeat,format)==classicRoomTeam(v.GameID,v.SeatCount,v.ViewerSeat,format){
    out.Stats.Wins++
   }else{out.Stats.Losses++}
  }
 }
 // Only current unexpired 420ID invitations appear; a block revokes
 // visibility even before the invite itself can be cancelled.
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT i.room_id,i.seat_index,i.inviter,i.expires_at "+
  "FROM bg_account_social.classic_room_invites i JOIN bg_account_social.classic_rooms r ON r.id=i.room_id "+
  "WHERE i.target=$1 AND i.status='pending' AND i.expires_at>clock_timestamp() "+
  "AND r.game_id=$2 AND r.status IN ('open','ready') "+
  "AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats rs "+
  "JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=rs.subject) "+
  "OR (b.blocked=$1 AND b.blocker=rs.subject) "+
  "WHERE rs.room_id=i.room_id AND rs.subject IS NOT NULL) "+
  "ORDER BY i.created_at DESC,i.id DESC LIMIT 20",viewer,game)
 if e!=nil{return ClassicHistory{},e}
 for rows.Next(){
  var v ClassicPendingInvitation
  var expires time.Time
  if e=rows.Scan(&v.RoomID,&v.Seat,&v.Inviter,&expires);e!=nil{rows.Close();return ClassicHistory{},e}
  v.ExpiresAt=expires.UTC().Format(time.RFC3339Nano)
  out.Invitations=append(out.Invitations,v)
 }
 e=rows.Err();rows.Close();if e!=nil{return ClassicHistory{},e}
 return out,nil
}

func (s *Store) ReadyClassicMatchRequests(ctx context.Context)error{
 var ok bool
 e:=s.DB.QueryRowContext(ctx,`SELECT
 COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_match_requests'),'SELECT'),false)
 AND COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_match_requests'),'INSERT'),false)
 AND NOT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_match_requests'),'UPDATE'),false)
 AND NOT COALESCE(has_any_column_privilege(current_user,to_regclass('bg_account_social.classic_match_requests'),'UPDATE'),false)
 AND NOT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_match_requests'),'DELETE'),false)
 AND NOT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_match_requests'),'TRUNCATE'),false)`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}

func matchRequestDigest(kind,subject string)[32]byte{
 return sha256.Sum256([]byte("bc-1.6:"+kind+":"+subject))
}
func previousMatchRequest(ctx context.Context,tx *sql.Tx,viewer,requestID string,digest [32]byte)(string,error){
 var roomID string
 var saved []byte
 e:=tx.QueryRowContext(ctx,"SELECT room_id,digest FROM bg_account_social.classic_match_requests WHERE actor=$1 AND request_id=$2",viewer,requestID).Scan(&roomID,&saved)
 if errors.Is(e,sql.ErrNoRows){return "",nil}
 if e!=nil{return "",e}
 if !bytes.Equal(saved,digest[:]){return "",ErrConflict}
 return roomID,nil
}
func newMatchLobby(ctx context.Context,tx *sql.Tx,viewer,requestID string,digest [32]byte,game string,seats []ClassicSeat,source any, matchFormat ...string)(string,error){
 if (game!="cribbage"&&game!="labyrinth-cribbage"&&game!="chess"&&game!="checkers"&&game!=BackgammonGameID&&game!=DominoesGameID&&game!=CrazyEightsGameID&&game!=EuchreGameID&&game!=RollinStonedGameID&&game!=GoFishGameID&&game!=HeartsGameID&&game!=FiveHundredGameID&&game!=TarabishGameID&&game!="go")||len(seats)<2||len(seats)>4{return "",ErrInvalid}
 hostIndex:=0;if game=="go"&&source!=nil&&len(seats)==2&&seats[1].Subject==viewer&&seats[1].Controller=="human"{hostIndex=1}
 if seats[hostIndex].Subject!=viewer||seats[hostIndex].Controller!="human"{return "",ErrInvalid}
 if (game=="go"||game=="chess"||game=="checkers"||game==BackgammonGameID)&&len(seats)!=2{return "",ErrInvalid}
 if (game==EuchreGameID||(game==FiveHundredGameID||game==TarabishGameID))&&len(seats)!=4{return "",ErrInvalid}
 format:=""
 if game=="labyrinth-cribbage"&&len(seats)==4&&seats[0].Team!=seats[2].Team{format="individual"}
 if game=="labyrinth-cribbage"&&len(seats)==4&&format==""{format="partnerships"}
 if game==TarabishGameID{if len(matchFormat)!=1||!tbValidFormat(matchFormat[0]){return "",ErrInvalid};format=matchFormat[0]}else if game=="go"{if len(matchFormat)>1{return "",ErrInvalid};if len(matchFormat)==1{format=matchFormat[0]};if _,e:=goVariant(format);e!=nil{return "",e}}else if game==BackgammonGameID{if len(matchFormat)!=1{return "",ErrInvalid};format=matchFormat[0];if _,e:=bgMatchTarget(format);e!=nil{return "",e}}else if game==DominoesGameID{if len(matchFormat)!=1{return "",ErrInvalid};format=matchFormat[0];if _,e:=ParseDominoesFormat(format,len(seats));e!=nil{return "",e}}else if game==GoFishGameID{if len(matchFormat)!=1||gfFormat(matchFormat[0])==0{return "",ErrInvalid};format=matchFormat[0]}else if game==RollinStonedGameID{if len(matchFormat)!=1||rsColumns(matchFormat[0])==0{return "",ErrInvalid};format=matchFormat[0]}else if len(matchFormat)!=0{return "",ErrInvalid}
 // Match ClassicRooms.Create: serialize the active-room quota across
 // challenge, ordinary create and rematch, even on concurrent workers.
 var host string
 e:=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",viewer).Scan(&host)
 if errors.Is(e,sql.ErrNoRows){return "",ErrNotFound};if e!=nil{return "",e}
 if e=reconcileClassicRoomCapacity(ctx,tx,viewer);e!=nil{return "",e}
 var active int
 e=tx.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE host=$1 AND status IN ('open','ready','in_game')",viewer).Scan(&active)
 if e!=nil{return "",e};if active>=10{return "",ErrConflict}
 id,e:=newID();if e!=nil{return "",e}
 _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_rooms(id,host,game_id,visibility,seat_count,format) VALUES($1,$2,$3,'private',$4,$5)",id,viewer,game,len(seats),func()string{if game==TarabishGameID||game=="go"||game==BackgammonGameID||game==DominoesGameID||game==RollinStonedGameID||game==GoFishGameID{return format};return ""}())
 if e!=nil{return "",e}
 for index,seat:=range seats{
  if seat.Index!=index||seat.Team!=classicRoomTeam(game,len(seats),index,format){return "",ErrInvalid}
  var subject,difficulty any
  if seat.Controller=="human"&&index==hostIndex&&seat.Subject==viewer{subject=viewer
  }else if seat.Controller=="invited"&&index!=hostIndex&&uuid.MatchString(seat.Subject)&&seat.Subject!=viewer{subject=seat.Subject
  }else if seat.Controller=="bot"&&index!=hostIndex&&map[string]bool{"easy":true,"medium":true,"hard":true}[seat.Difficulty]{
   difficulty=seat.Difficulty
  }else{return "",ErrInvalid}
  _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_seats(room_id,seat_index,controller,subject,difficulty,team) VALUES($1,$2,$3,$4,$5,$6)",
   id,index,seat.Controller,subject,difficulty,seat.Team)
  if e!=nil{return "",e}
  if seat.Controller=="invited"{
   invite,e:=newID();if e!=nil{return "",e}
   _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_invites(id,room_id,seat_index,inviter,target,status) VALUES($1,$2,$3,$4,$5,'pending')",
    invite,id,index,viewer,seat.Subject)
   if e!=nil{return "",e}
  }
 }
 // A rematch with only the human host plus qualified bots has no
 // outstanding consent, so it must be immediately startable.
 pending:=false
 for _,seat:=range seats{if seat.Controller=="invited"{pending=true}}
 if !pending{
  _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='ready',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id)
  if e!=nil{return "",e}
 }
 _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_match_requests(actor,request_id,room_id,digest,source_session_id) VALUES($1,$2,$3,$4,$5)",viewer,requestID,id,digest[:],source)
 if e!=nil{return "",e}
 return id,nil
}

func (s *ClassicSessions) Challenge(ctx context.Context,viewer,target,requestID string)(ClassicRoomView,error){
 return s.ChallengeForGame(ctx,viewer,target,requestID,"cribbage")
}
// A Labyrinth challenge uses the existing mutual-friend, block and 420ID
// peer locks, but a game-separated request digest and fresh consent lobby.
func (s *ClassicSessions) ChallengeForGame(ctx context.Context,viewer,target,requestID,game string)(ClassicRoomView,error){
 var empty ClassicRoomView
 if !uuid.MatchString(viewer)||!uuid.MatchString(target)||!uuid.MatchString(requestID)||viewer==target||
  (game!="cribbage"&&game!="labyrinth-cribbage"&&game!="chess"&&game!="go"){return empty,ErrInvalid}
 if _,e:=s.rule(game,"","");e!=nil{return empty,e}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback()
 kind:="challenge"
 if game=="labyrinth-cribbage"{kind="labyrinth-challenge"}
 if game=="chess"{kind="chess-challenge"}
 if game=="go"{kind="go-challenge"}
 digest:=matchRequestDigest(kind,target)
 // A reused request ID with changed intent must conflict even when the
 // newly supplied target no longer exists. Recheck after the peer lock to
 // serialize still-uncommitted concurrent first submissions.
 prior,e:=previousMatchRequest(ctx,tx,viewer,requestID,digest)
 if e!=nil{return empty,e}
 if prior!=""{_ = tx.Rollback();return s.Rooms.Get(ctx,viewer,prior)}
 if e=lockPeerPair(ctx,tx,viewer,target);e!=nil{return empty,e}
 prior,e=previousMatchRequest(ctx,tx,viewer,requestID,digest)
 if e!=nil{return empty,e}
 if prior!=""{_ = tx.Rollback();return s.Rooms.Get(ctx,viewer,prior)}
 blocked,e:=blockedBetween(ctx,tx,viewer,target)
 if e!=nil{return empty,e};if blocked{return empty,ErrForbidden}
 var mutual bool
 e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.follows a JOIN bg_account_social.follows b ON a.follower=b.followed AND a.followed=b.follower WHERE a.follower=$1 AND a.followed=$2)",viewer,target).Scan(&mutual)
 if e!=nil{return empty,e};if !mutual{return empty,ErrForbidden}
 seats:=[]ClassicSeat{
  {Index:0,Controller:"human",Subject:viewer,Team:0},
  {Index:1,Controller:"invited",Subject:target,Team:1},
 }
 id,e:=newMatchLobby(ctx,tx,viewer,requestID,digest,game,seats,nil)
 if e!=nil{return empty,e}
 if e=tx.Commit();e!=nil{return empty,e}
 return s.Rooms.Get(ctx,viewer,id)
}

func (s *ClassicSessions) Rematch(ctx context.Context,viewer,oldID,requestID string)(ClassicRoomView,error){
 var empty ClassicRoomView
 if !uuid.MatchString(viewer)||!uuid.MatchString(oldID)||!uuid.MatchString(requestID){return empty,ErrInvalid}
 previous,e:=s.Get(ctx,viewer,oldID)
 if e!=nil{return empty,e}
 if previous.GameID!="cribbage"&&previous.GameID!="labyrinth-cribbage"&&previous.GameID!="chess"&&previous.GameID!="checkers"&&previous.GameID!=BackgammonGameID&&previous.GameID!=DominoesGameID&&previous.GameID!=CrazyEightsGameID&&previous.GameID!=EuchreGameID&&previous.GameID!=RollinStonedGameID&&previous.GameID!=GoFishGameID&&previous.GameID!=HeartsGameID&&previous.GameID!=FiveHundredGameID&&previous.GameID!=TarabishGameID&&previous.GameID!="go"||previous.Status!="finished"&&previous.Status!="resigned"&&previous.Status!="timed_out"{
  return empty,ErrConflict
 }
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return empty,e};defer tx.Rollback()
 // Source room lock serializes competing participant rematch requests, and
 // retains the ordinary room -> session lock order.
 oldRoom,e:=scanClassicRoom(tx.QueryRowContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",previous.RoomID))
 if e!=nil{return empty,e}
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1 FOR UPDATE",oldID))
 if e!=nil{return empty,e}
 if oldRoom.Status!="completed"||rec.Status!=previous.Status||rec.RulesHash!=previous.RulesHash||
  rec.RulesVersion!=previous.RulesVersion||rec.SeatCount!=previous.SeatCount{return empty,ErrConflict}
 if _,e=s.participant(ctx,tx,rec.RoomID,viewer);e!=nil{return empty,e}
 digest:=matchRequestDigest("rematch",oldID)
 prior,e:=previousMatchRequest(ctx,tx,viewer,requestID,digest)
 if e!=nil{return empty,e}
 if prior!=""{_ = tx.Rollback();return s.Rooms.Get(ctx,viewer,prior)}
 var already bool
 e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_match_requests WHERE source_session_id=$1)",oldID).Scan(&already)
 if e!=nil{return empty,e};if already{return empty,ErrConflict}
 rows,e:=tx.QueryContext(ctx,"SELECT seat_index,controller,subject,difficulty,team FROM bg_account_social.classic_room_seats WHERE room_id=$1 ORDER BY seat_index",rec.RoomID)
 if e!=nil{return empty,e}
 old:=[]ClassicSeat{}
 for rows.Next(){
  var seat ClassicSeat;var sub,diff sql.NullString
  if e=rows.Scan(&seat.Index,&seat.Controller,&sub,&diff,&seat.Team);e!=nil{rows.Close();return empty,e}
  seat.Subject=sub.String;seat.Difficulty=diff.String;old=append(old,seat)
 }
 e=rows.Err();rows.Close();if e!=nil{return empty,e}
 if len(old)!=rec.SeatCount{return empty,ErrUnavailable}
 format:=""
 if rec.GameID==TarabishGameID{format=oldRoom.Format;if !tbValidFormat(format){return empty,ErrUnavailable}}
 if rec.GameID=="go"{format=oldRoom.Format;if _,e:=goVariant(format);e!=nil{return empty,ErrUnavailable}}
 if rec.GameID==GoFishGameID{format=oldRoom.Format;if gfFormat(format)==0{return empty,ErrUnavailable}}
 if rec.GameID==RollinStonedGameID{format=oldRoom.Format;if rsColumns(format)==0{return empty,ErrUnavailable}}
 if rec.GameID==DominoesGameID{format=oldRoom.Format;if _,e:=ParseDominoesFormat(format,rec.SeatCount);e!=nil{return empty,ErrUnavailable}}
 if rec.GameID=="labyrinth-cribbage"&&rec.SeatCount==4{
  if old[0].Team==old[2].Team{format="partnerships"}else{format="individual"}
 }
 index:=-1
 for i,seat:=range old{
  if seat.Index!=i||seat.Team!=classicRoomTeam(rec.GameID,rec.SeatCount,i,format){return empty,ErrUnavailable}
  if seat.Controller=="human"&&seat.Subject==viewer{index=i}
 }
 if index<0{return empty,ErrForbidden}
 seats:=make([]ClassicSeat,rec.SeatCount)
 human:=[]string{}
 for i:=range seats{
  orig:=old[(i+index)%len(old)]
  // Go rematches exchange actual colour seats, independently of requester.
  if rec.GameID=="go"{orig=old[1-i]}
  next:=ClassicSeat{Index:i,Team:classicRoomTeam(rec.GameID,rec.SeatCount,i,format),Difficulty:orig.Difficulty}
  if orig.Controller=="human"&&uuid.MatchString(orig.Subject){
   next.Subject=orig.Subject;next.Controller="invited"
   if (rec.GameID=="go"&&orig.Subject==viewer)||(rec.GameID!="go"&&i==0){next.Controller="human"}
   human=append(human,next.Subject)
  }else if orig.Controller=="bot"&&map[string]bool{"easy":true,"medium":true,"hard":true}[orig.Difficulty]{
   next.Controller="bot"
  }else{return empty,ErrUnavailable}
  seats[i]=next
 }
 // Preserve the original human roster only; a block created since the
 // first match revokes the right to send a new invitation.
 for i:=range human{for j:=0;j<i;j++{
  if e=lockPeerPair(ctx,tx,human[i],human[j]);e!=nil{return empty,e}
  blocked,err:=blockedBetween(ctx,tx,human[i],human[j])
  if err!=nil{return empty,err};if blocked{return empty,ErrForbidden}
 }}
 var matchFormat []string
 if rec.GameID==TarabishGameID{if _,e:=s.rule(TarabishGameID,"","");e!=nil{return empty,e};matchFormat=[]string{format}}
 if rec.GameID=="go"{if _,e:=s.rule("go","","");e!=nil{return empty,e};matchFormat=[]string{format}}
 if rec.GameID==CrazyEightsGameID||rec.GameID==EuchreGameID{if _,e:=s.rule(rec.GameID,"","");e!=nil{return empty,e}}
 if rec.GameID==HeartsGameID||(rec.GameID==FiveHundredGameID||rec.GameID==TarabishGameID){if _,e:=s.rule(rec.GameID,"","");e!=nil{return empty,e}}
 if rec.GameID==GoFishGameID||rec.GameID==RollinStonedGameID{if _,e:=s.rule(rec.GameID,"","");e!=nil{return empty,e};matchFormat=[]string{format}}
 if rec.GameID==DominoesGameID{if _,e:=s.rule(rec.GameID,"","");e!=nil{return empty,e};matchFormat=[]string{format}}
 if rec.GameID==BackgammonGameID{if _,e:=s.rule(rec.GameID,"","");e!=nil{return empty,e};if _,e:=bgMatchTarget(oldRoom.Format);e!=nil{return empty,ErrUnavailable};matchFormat=[]string{oldRoom.Format}}
 id,e:=newMatchLobby(ctx,tx,viewer,requestID,digest,rec.GameID,seats,oldID,matchFormat...)
 if e!=nil{return empty,e}
 if e=tx.Commit();e!=nil{return empty,e}
 return s.Rooms.Get(ctx,viewer,id)
}

 // Select Chess before applying the history bound, so unrelated games cannot
 // displace the authenticated account's recent Chess matches.
func (s *ClassicSessions) listChessHistory(ctx context.Context,viewer string)([]ClassicSession,error){
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions sess "+
 "WHERE sess.game_id='chess' AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats player WHERE player.room_id=sess.room_id "+
 "AND player.controller='human' AND player.subject=$1) "+
 "AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats opponent JOIN bg_account_social.blocks b "+
 "ON (b.blocker=$1 AND b.blocked=opponent.subject) OR (b.blocked=$1 AND b.blocker=opponent.subject) "+
 "WHERE opponent.room_id=sess.room_id AND opponent.subject IS NOT NULL) "+
 "ORDER BY sess.updated_at DESC,sess.id DESC LIMIT 20",viewer)
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]ClassicSession{}
 for rows.Next(){r,e:=scanClassicSession(rows);if e!=nil{return nil,e};out=append(out,r.ClassicSession)}
 return out,rows.Err()
}

func (s *ClassicSessions) listGameHistory(ctx context.Context,viewer,game string)([]ClassicSession,error){
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions sess WHERE sess.game_id=$2 AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p WHERE p.room_id=sess.room_id AND p.controller='human' AND p.subject=$1) AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats o JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=o.subject) OR (b.blocked=$1 AND b.blocker=o.subject) WHERE o.room_id=sess.room_id AND o.subject IS NOT NULL) ORDER BY sess.updated_at DESC,sess.id DESC LIMIT 20",viewer,game)
 if e!=nil{return nil,e};defer rows.Close();out:=[]ClassicSession{};for rows.Next(){r,e:=scanClassicSession(rows);if e!=nil{return nil,e};out=append(out,r.ClassicSession)};return out,rows.Err()
}
