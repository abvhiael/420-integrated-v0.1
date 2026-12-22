package social

import (
 "context"
 "database/sql"
 "errors"
 "encoding/json"
 "net/http"
 "time"
 mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall"
)

type MahjongSocialSeat struct {
 Seat int `json:"seat"`
 Subject string `json:"subject,omitempty"`
 Name string `json:"name"`
 Avatar int `json:"avatar"`
 Difficulty string `json:"difficulty,omitempty"`
}
type MahjongSocialHistory struct {
 ID string `json:"id"`; RoomID string `json:"roomId"`; Status string `json:"status"`
 CreatedAt time.Time `json:"createdAt"`; UpdatedAt time.Time `json:"updatedAt"`; DurationSeconds int64 `json:"durationSeconds"`
 Participants []MahjongSocialSeat `json:"participants"`
 Hands []mj.PublicSettlement `json:"hands"`; Scores []int `json:"scores"`; Placements []mj.Placement `json:"placements"`
 AbandonVotes int `json:"abandonVotes"`; Voted bool `json:"voted"`
 RematchRoom string `json:"rematchRoom,omitempty"`
}
type MahjongStatistics struct {
 Completed int `json:"completed"`; Abandoned int `json:"abandoned"`; Wins int `json:"wins"`; Losses int `json:"losses"`; Draws int `json:"draws"`
 HandWins int `json:"handWins"`; HandDraws int `json:"handDraws"`; SpecialHands int `json:"specialHands"`; GreenGoddess int `json:"greenGoddess"`
 SpecialCounts map[string]int `json:"specialCounts"`
}
func(s *Store)ReadyMahjongSocial(ctx context.Context)error{
 var ok bool
 e:=s.DB.QueryRowContext(ctx,`SELECT
 has_table_privilege(current_user,'bg_account_social.mahjong_room_avatars','SELECT') AND
 has_table_privilege(current_user,'bg_account_social.mahjong_room_avatars','INSERT') AND
 has_column_privilege(current_user,'bg_account_social.mahjong_room_avatars','avatar','UPDATE') AND
 NOT has_column_privilege(current_user,'bg_account_social.mahjong_room_avatars','room_id','UPDATE') AND
 NOT has_column_privilege(current_user,'bg_account_social.mahjong_room_avatars','subject','UPDATE') AND
 NOT has_table_privilege(current_user,'bg_account_social.mahjong_room_avatars','DELETE,TRUNCATE') AND
 (SELECT bool_and(has_table_privilege(current_user,t,'SELECT') AND has_table_privilege(current_user,t,'INSERT') AND NOT has_any_column_privilege(current_user,t,'UPDATE') AND NOT has_table_privilege(current_user,t,'DELETE,TRUNCATE'))
 FROM unnest(ARRAY['bg_account_social.mahjong_abandon_votes','bg_account_social.mahjong_abandoned','bg_account_social.mahjong_rematches']) AS x(t))`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}
func mjSocialMember(ctx context.Context,tx *sql.Tx,viewer,id string)error{var yes bool;if e:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.mahjong_seats WHERE match_id=$1 AND subject=$2)",id,viewer).Scan(&yes);e!=nil{return e};if !yes{return ErrNotFound};return nil}
func mjAbandoned(ctx context.Context,tx *sql.Tx,id string)(bool,error){
 var yes bool;e:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.mahjong_abandoned WHERE match_id=$1)",id).Scan(&yes);return yes,e
}
func mjSocialSeats(ctx context.Context,tx *sql.Tx,room string)([]MahjongSocialSeat,error){
 out:=[]MahjongSocialSeat{}
 rows,e:=tx.QueryContext(ctx,`SELECT s.seat_index,COALESCE(s.subject::text,''),COALESCE(m.display_name,''),COALESCE(a.avatar,s.seat_index+1),COALESCE(s.difficulty,'')
 FROM bg_account_social.classic_room_seats s LEFT JOIN bg_account_social.members m ON m.subject=s.subject
 LEFT JOIN bg_account_social.mahjong_room_avatars a ON a.room_id=s.room_id AND a.subject=s.subject
 WHERE s.room_id=$1 AND s.controller IN ('human','bot') ORDER BY s.seat_index`,room)
 if e!=nil{return nil,e};defer rows.Close()
 for rows.Next(){var x MahjongSocialSeat;if e=rows.Scan(&x.Seat,&x.Subject,&x.Name,&x.Avatar,&x.Difficulty);e!=nil{return nil,e};out=append(out,x)}
 return out,rows.Err()
}
func(s *MahjongMatches) RoomPeople(ctx context.Context,viewer,room string,avatar int)([]MahjongSocialSeat,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(room)||avatar<0||avatar>16{return nil,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 var game,status string
 e=tx.QueryRowContext(ctx,"SELECT game_id,status FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",room).Scan(&game,&status)
 if errors.Is(e,sql.ErrNoRows){return nil,ErrNotFound};if e!=nil{return nil,e};if game!="mahjong"||status=="cancelled"{return nil,ErrNotFound}
 if e=classicChatAuthorize(ctx,tx,viewer,room);e!=nil{return nil,e}
 if avatar>0{if _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.mahjong_room_avatars(room_id,subject,avatar) VALUES($1,$2,$3)
 ON CONFLICT(room_id,subject) DO UPDATE SET avatar=EXCLUDED.avatar`,room,viewer,avatar);e!=nil{return nil,e}}
 out,e:=mjSocialSeats(ctx,tx,room);if e!=nil{return nil,e};if e=tx.Commit();e!=nil{return nil,e};return out,nil
}
func(s *MahjongMatches) SocialHistory(ctx context.Context,viewer,id string)(MahjongSocialHistory,error){
 var out MahjongSocialHistory;if !uuid.MatchString(viewer)||!uuid.MatchString(id){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 var member bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.mahjong_seats WHERE match_id=$1 AND subject=$2)",id,viewer).Scan(&member);e!=nil{return out,e};if !member{return out,ErrNotFound}
 r,e:=mjRead(ctx,tx,id);if e!=nil{return out,e};p,e:=mj.ProjectSeat(r.state,mjSeat(r,viewer));if e!=nil{return out,ErrUnavailable}
 out.ID=id;out.RoomID=r.room;out.Status=r.phase;out.Hands=p.History;out.Scores=append([]int{},r.state.Points...);out.Placements=p.Placements
 if e=tx.QueryRowContext(ctx,`SELECT m.created_at,COALESCE(a.created_at,CASE WHEN m.phase='complete' THEN m.updated_at ELSE clock_timestamp() END),a.match_id IS NOT NULL
 FROM bg_account_social.mahjong_matches m LEFT JOIN bg_account_social.mahjong_abandoned a ON a.match_id=m.id WHERE m.id=$1`,id).Scan(&out.CreatedAt,&out.UpdatedAt,&member);e!=nil{return out,e}
 if member{out.Status="abandoned"};out.DurationSeconds=int64(out.UpdatedAt.Sub(out.CreatedAt).Seconds())
 out.Participants,e=mjSocialSeats(ctx,tx,r.room);if e!=nil{return out,e};if len(out.Participants)!=4{return out,ErrUnavailable}
 if e=tx.QueryRowContext(ctx,`SELECT count(*),COALESCE(bool_or(subject=$2),false) FROM bg_account_social.mahjong_abandon_votes WHERE match_id=$1`,id,viewer).Scan(&out.AbandonVotes,&out.Voted);e!=nil{return out,e}
 e=tx.QueryRowContext(ctx,"SELECT room_id FROM bg_account_social.mahjong_rematches WHERE source_match_id=$1",id).Scan(&out.RematchRoom);if e!=nil&&!errors.Is(e,sql.ErrNoRows){return out,e}
 return out,nil
}
func mjSpecialID(id string)bool{switch id{case "seven-pairs","little-three-dragons","three-great-scholars","little-four-winds","great-four-winds","all-honours","all-terminals","jade-dragon","ruby-dragon","pearl-dragon","hidden-treasure","nine-gates","four-kongs","thirteen-orphans","heavenly-hand","earthly-hand","great-flowers","green-goddess":return true};return false}
func mjCountHistory(stats *MahjongStatistics,h MahjongSocialHistory,seat int){
 if h.Status=="abandoned"{stats.Abandoned++;return};if h.Status!="complete"{return}
 stats.Completed++;if len(h.Scores)==4&&seat>=0&&seat<4{
  top:=h.Scores[seat];for _,n:=range h.Scores{if n>top{top=n}}
  ties:=0;for _,n:=range h.Scores{if n==top{ties++}}
  if h.Scores[seat]<top{stats.Losses++}else if ties>1{stats.Draws++}else{stats.Wins++}
 }
 for _,hand:=range h.Hands{if hand.Winner==nil{stats.HandDraws++;continue};if *hand.Winner!=seat{continue};stats.HandWins++
  special:=map[string]bool{};for _,x:=range hand.Explanation.MatchedLimits{special[x.ID]=true};for _,x:=range hand.Explanation.Awards{if mjSpecialID(x.ID){special[x.ID]=true}}
  if len(special)>0{stats.SpecialHands++};for id:=range special{stats.SpecialCounts[id]++;if id=="green-goddess"{stats.GreenGoddess++}}
 }
}
func(s *MahjongMatches) Statistics(ctx context.Context,viewer string)(MahjongStatistics,error){
 stats:=MahjongStatistics{SpecialCounts:map[string]int{}};if !uuid.MatchString(viewer){return stats,ErrInvalid}
 // Read only terminal, participant-bound public settlement fields. No private wall or journal is loaded.
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT m.id,s.seat,m.phase,COALESCE(a.match_id IS NOT NULL,false),m.state->'points',
 COALESCE((SELECT jsonb_agg(jsonb_build_object('handNumber',h.hand_number,'winner',h.result->'result'->'winner','explanation',h.result->'explanation') ORDER BY h.hand_number) FROM bg_account_social.mahjong_settlements h WHERE h.match_id=m.id),'[]'::jsonb)
 FROM bg_account_social.mahjong_seats s JOIN bg_account_social.mahjong_matches m ON m.id=s.match_id
 LEFT JOIN bg_account_social.mahjong_abandoned a ON a.match_id=m.id WHERE s.subject=$1 AND (m.phase='complete' OR a.match_id IS NOT NULL)`,viewer)
 if e!=nil{return stats,e};defer rows.Close()
 for rows.Next(){var id,phase string;var seat int;var abandoned bool;var points,hands []byte
  if e=rows.Scan(&id,&seat,&phase,&abandoned,&points,&hands);e!=nil{return stats,e}
  h:=MahjongSocialHistory{Status:phase};if abandoned{h.Status="abandoned"};if json.Unmarshal(points,&h.Scores)!=nil||json.Unmarshal(hands,&h.Hands)!=nil{return stats,ErrUnavailable};mjCountHistory(&stats,h,seat)
 };return stats,rows.Err()
}
func(s *MahjongMatches) Abandon(ctx context.Context,viewer,id string)(MahjongSocialHistory,error){
 var out MahjongSocialHistory;if !uuid.MatchString(viewer)||!uuid.MatchString(id){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 if e=mjSocialMember(ctx,tx,viewer,id);e!=nil{return out,e};r,e:=mjRead(ctx,tx,id);if e!=nil{return out,e};if mjSeat(r,viewer)<0{return out,ErrNotFound}
 stopped,e:=mjAbandoned(ctx,tx,id);if e!=nil{return out,e};if stopped{tx.Rollback();return s.SocialHistory(ctx,viewer,id)};if r.phase=="complete"{return out,ErrConflict}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.mahjong_abandon_votes(match_id,subject) VALUES($1,$2) ON CONFLICT DO NOTHING",id,viewer);e!=nil{return out,e}
 var all bool
 if e=tx.QueryRowContext(ctx,`SELECT NOT EXISTS(SELECT 1 FROM bg_account_social.mahjong_seats s WHERE s.match_id=$1 AND s.subject IS NOT NULL AND NOT EXISTS(SELECT 1 FROM bg_account_social.mahjong_abandon_votes v WHERE v.match_id=s.match_id AND v.subject=s.subject))`,id).Scan(&all);e!=nil{return out,e}
 if all{
  if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.mahjong_abandoned(match_id) VALUES($1)",id);e!=nil{return out,e}
  if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.mahjong_matches SET work_at=NULL WHERE id=$1",id);e!=nil{return out,e}
  if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='completed',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1 AND status='in_game'",r.room);e!=nil{return out,e}
 }
 if e=tx.Commit();e!=nil{return out,e};return s.SocialHistory(ctx,viewer,id)
}
func(s *MahjongMatches) Rematch(ctx context.Context,viewer,id,requestID string)(ClassicRoomView,error){
 var out ClassicRoomView;if !uuid.MatchString(viewer)||!uuid.MatchString(id)||!uuid.MatchString(requestID){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 if e=mjSocialMember(ctx,tx,viewer,id);e!=nil{return out,e};r,e:=mjRead(ctx,tx,id);if e!=nil{return out,e};index:=mjSeat(r,viewer);if index<0{return out,ErrNotFound}
 stopped,e:=mjAbandoned(ctx,tx,id);if e!=nil{return out,e};if r.phase!="complete"&&!stopped{return out,ErrConflict}
 var prior,source string
 e=tx.QueryRowContext(ctx,"SELECT room_id,source_match_id FROM bg_account_social.mahjong_rematches WHERE actor=$1 AND request_id=$2",viewer,requestID).Scan(&prior,&source)
 if e==nil{if source!=id{return out,ErrConflict};tx.Rollback();return (&ClassicRooms{Store:s.Store}).Get(ctx,viewer,prior)};if !errors.Is(e,sql.ErrNoRows){return out,e}
 var exists bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.mahjong_rematches WHERE source_match_id=$1)",id).Scan(&exists);e!=nil{return out,e};if exists{return out,ErrConflict}
 var host string;if e=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",viewer).Scan(&host);e!=nil{return out,e}
 var active int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE host=$1 AND status IN ('open','ready','in_game')",viewer).Scan(&active);e!=nil{return out,e};if active>=10{return out,ErrConflict}
 for i,a:=range r.seats{if a.Subject==""{continue};for j:=0;j<i;j++{b:=r.seats[j];if b.Subject==""{continue};if e=lockPeerPair(ctx,tx,a.Subject,b.Subject);e!=nil{return out,e};blocked,err:=blockedBetween(ctx,tx,a.Subject,b.Subject);if err!=nil{return out,err};if blocked{return out,ErrForbidden}}}
 room,e:=newID();if e!=nil{return out,e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_rooms(id,host,game_id,visibility,seat_count,format) VALUES($1,$2,'mahjong','private',4,'')",room,viewer);e!=nil{return out,e}
 humans:=0
 for i:=0;i<4;i++{a:=r.seats[(i+index)%4];controller:="bot";var subject,diff any
  if a.Subject!=""{humans++;subject=a.Subject;controller="invited";if i==0{controller="human"}}else{diff=a.Difficulty}
  if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_seats(room_id,seat_index,controller,subject,difficulty,team) VALUES($1,$2,$3,$4,$5,$2)",room,i,controller,subject,diff);e!=nil{return out,e}
  if controller=="invited"{invite,e:=newID();if e!=nil{return out,e};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_invites(id,room_id,seat_index,inviter,target,status) VALUES($1,$2,$3,$4,$5,'pending')",invite,room,i,viewer,a.Subject);e!=nil{return out,e}}
 }
 if humans==1{if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='ready',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",room);e!=nil{return out,e}}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.mahjong_rematches(source_match_id,room_id,actor,request_id) VALUES($1,$2,$3,$4)",id,room,viewer,requestID);e!=nil{return out,ErrConflict}
 if e=tx.Commit();e!=nil{return out,e};return (&ClassicRooms{Store:s.Store}).Get(ctx,viewer,room)
}
func(h *Handler) mahjongSocialHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string,p []string)bool{
 s:=h.Mahjong
 if len(p)==1&&p[0]=="rooms"&&r.Method=="GET"{v,e:=(&ClassicRooms{Store:s.Store}).ListMahjong(ctx,viewer);if e!=nil{classicRoomError(w,e)}else{writeJSON(w,200,map[string]any{"rooms":v})};return true}
 if len(p)==1&&p[0]=="statistics"&&r.Method=="GET"{v,e:=s.Statistics(ctx,viewer);if e!=nil{classicRoomError(w,e)}else{writeJSON(w,200,map[string]any{"statistics":v})};return true}
 if len(p)==3&&p[0]=="rooms"&&uuid.MatchString(p[1])&&p[2]=="people"{
  avatar:=0;if r.Method=="POST"{var x struct{Avatar int `json:"avatar"`};if strictJSON(r,&x)!=nil||x.Avatar<1||x.Avatar>16{deny(w,400);return true};avatar=x.Avatar}else if r.Method!="GET"{deny(w,405);return true}
  v,e:=s.RoomPeople(ctx,viewer,p[1],avatar);if e!=nil{classicRoomError(w,e)}else{writeJSON(w,200,map[string]any{"people":v})};return true
 }
 if len(p)!=2||!uuid.MatchString(p[0]){return false}
 switch p[1]{
 case "history":if r.Method!="GET"{deny(w,405);return true};v,e:=s.SocialHistory(ctx,viewer,p[0]);if e!=nil{classicRoomError(w,e)}else{writeJSON(w,200,map[string]any{"history":v})}
 case "abandon":if r.Method!="POST"||strictJSON(r,&struct{}{})!=nil{deny(w,400);return true};v,e:=s.Abandon(ctx,viewer,p[0]);if e!=nil{classicRoomError(w,e)}else{writeJSON(w,200,map[string]any{"history":v})}
 case "rematch":var x struct{RequestID string `json:"requestId"`};if r.Method!="POST"||strictJSON(r,&x)!=nil{deny(w,400);return true};v,e:=s.Rematch(ctx,viewer,p[0],x.RequestID);if e!=nil{classicRoomError(w,e)}else{writeJSON(w,201,map[string]any{"room":v})}
 default:return false
 };return true
}
