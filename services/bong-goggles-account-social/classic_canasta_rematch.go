package social

import (
 "context"
 "database/sql"
 "errors"
 "sort"
)

// Rematch retains the old result and rotates the roster so that the requester
// hosts seat zero. A fresh room revision and explicit consent are mandatory.
func(s *CanastaMatches) Rematch(ctx context.Context,viewer,id,requestID string)(ClassicRoomView,error){
 var out ClassicRoomView
 if !uuid.MatchString(viewer)||!uuid.MatchString(id)||!uuid.MatchString(requestID){return out,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 if e=canastaMember(ctx,tx,id,viewer);e!=nil{return out,e}
 r,e:=canastaRead(ctx,tx,id);if e!=nil{return out,e}
 if r.phase!="match"{return out,ErrConflict}
 if e=s.ensureVerified(ctx,tx,r);e!=nil{return out,e}
 index:=canastaSeat(r,viewer);if index<0{return out,ErrNotFound}
 humans:=[]string{};for _,seat:=range r.seats{if seat.Subject!=""{humans=append(humans,seat.Subject)}}
 sort.Strings(humans)
 for i,a:=range humans{for _,b:=range humans[i+1:]{if e=lockPeerPair(ctx,tx,a,b);e!=nil{return out,e};blocked,err:=blockedBetween(ctx,tx,a,b);if err!=nil{return out,err};if blocked{return out,ErrForbidden}}}
 var prior,source string
 e=tx.QueryRowContext(ctx,"SELECT room_id,source_match_id FROM bg_account_social.canasta_rematches WHERE actor=$1 AND request_id=$2",viewer,requestID).Scan(&prior,&source)
 if e==nil{if source!=id{return out,ErrConflict};tx.Rollback();return (&ClassicRooms{Store:s.Store}).Get(ctx,viewer,prior)}
 if !errors.Is(e,sql.ErrNoRows){return out,e}
 var exists bool
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.canasta_rematches WHERE source_match_id=$1)",id).Scan(&exists);e!=nil{return out,e};if exists{return out,ErrConflict}
 var host string
 if e=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",viewer).Scan(&host);e!=nil{return out,e}
 if e=reconcileClassicRoomCapacity(ctx,tx,viewer);e!=nil{return out,e}
 var active int
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE host=$1 AND status IN ('open','ready','in_game')",viewer).Scan(&active);e!=nil{return out,e};if active>=10{return out,ErrConflict}
 room,e:=newID();if e!=nil{return out,e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_rooms(id,host,game_id,visibility,seat_count,format) VALUES($1,$2,'canasta','private',$3,'')",room,viewer,len(r.seats));e!=nil{return out,e}
 for i:=range r.seats{
  a:=r.seats[(i+index)%len(r.seats)];controller:="bot";var subject,diff any
  if a.Subject!=""{subject=a.Subject;controller="invited";if i==0{controller="human"}}else{diff=a.Difficulty}
  if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_seats(room_id,seat_index,controller,subject,difficulty,team) VALUES($1,$2,$3,$4,$5,$6)",room,i,controller,subject,diff,classicTeam("canasta",len(r.seats),i));e!=nil{return out,e}
  if controller=="invited"{invite,e:=newID();if e!=nil{return out,e};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_invites(id,room_id,seat_index,inviter,target,status) VALUES($1,$2,$3,$4,$5,'pending')",invite,room,i,viewer,a.Subject);e!=nil{return out,e}}
 }
 if len(humans)==1{if _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='ready',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",room);e!=nil{return out,e}}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.canasta_rematches(source_match_id,room_id,actor,request_id) VALUES($1,$2,$3,$4)",id,room,viewer,requestID);e!=nil{return out,ErrConflict}
 if e=tx.Commit();e!=nil{return out,e};return (&ClassicRooms{Store:s.Store}).Get(ctx,viewer,room)
}
