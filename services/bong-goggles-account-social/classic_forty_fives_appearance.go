package social
import("context";"database/sql";"errors")
type FFAppearance struct{
 Avatar int `json:"avatar"`
 Frame int `json:"frame"`
}
func ffValidAppearance(a FFAppearance)bool{return a.Avatar>=0&&a.Avatar<20&&a.Frame>=0&&a.Frame<10}
func ffReadAppearance(ctx context.Context,tx *sql.Tx,subject string)(FFAppearance,error){
 a:=FFAppearance{}
 e:=tx.QueryRowContext(ctx,"SELECT avatar,frame FROM bg_account_social.ff_appearance WHERE subject=$1",subject).Scan(&a.Avatar,&a.Frame)
 if errors.Is(e,sql.ErrNoRows){return a,nil};if e!=nil{return a,e};if !ffValidAppearance(a){return a,ErrUnavailable};return a,nil
}
func(s *FortyFivesMatches)Appearance(ctx context.Context,viewer string,a *FFAppearance)(FFAppearance,error){
 var out FFAppearance;if !uuid.MatchString(viewer)||a!=nil&&!ffValidAppearance(*a){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 if a!=nil{if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_appearance(subject,avatar,frame) VALUES($1,$2,$3) ON CONFLICT(subject) DO UPDATE SET avatar=EXCLUDED.avatar,frame=EXCLUDED.frame",viewer,a.Avatar,a.Frame);e!=nil{return out,e}}
 out,e=ffReadAppearance(ctx,tx,viewer);if e!=nil{return out,e};return out,tx.Commit()
}
func(s *FortyFivesMatches)MatchAppearance(ctx context.Context,viewer,id string)(map[string]FFAppearance,error){
 out:=map[string]FFAppearance{};tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 m,e:=ffReadMatch(ctx,tx,id);if e!=nil{return nil,e};if e=ffAuthorized(ctx,tx,m,viewer,false);e!=nil{return nil,e}
 for i,p:=range m.Seats{if p.Subject!=""&&!ffIsBot(m,i){a,e:=ffReadAppearance(ctx,tx,p.Subject);if e!=nil{return nil,e};out[p.Subject]=a}}
 return out,tx.Commit()
}
// Scope the existing room visibility semantics to Forty-Fives before applying
// the 50-room limit, so unrelated games cannot crowd out the game's lobby.
func(s *FortyFivesMatches)Rooms(ctx context.Context,viewer string)([]ClassicRoom,error){
 if !uuid.MatchString(viewer){return nil,ErrInvalid}
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT "+classicRoomColumns+" FROM bg_account_social.classic_rooms r WHERE r.game_id='45s' AND (r.status<>'cancelled' OR r.host=$1) AND (r.visibility='public' OR r.host=$1 OR EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats s WHERE s.room_id=r.id AND s.subject=$1) OR EXISTS(SELECT 1 FROM bg_account_social.classic_room_invites i WHERE i.room_id=r.id AND i.target=$1 AND i.status='pending' AND i.expires_at>clock_timestamp())) AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats s JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=s.subject) OR (b.blocked=$1 AND b.blocker=s.subject) WHERE s.room_id=r.id AND s.subject IS NOT NULL) ORDER BY r.updated_at DESC,r.id DESC LIMIT 50",viewer)
 if e!=nil{return nil,e};defer rows.Close();out:=[]ClassicRoom{}
 for rows.Next(){r,e:=scanClassicRoom(rows);if e!=nil{return nil,e};out=append(out,r)};return out,rows.Err()
}
