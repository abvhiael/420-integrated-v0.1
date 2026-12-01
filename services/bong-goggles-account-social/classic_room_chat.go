package social

import (
 "context"
 "database/sql"
 "errors"
 "strings"
 "time"
 "unicode/utf8"
)

type ClassicChatMessage struct {
 ID string `json:"id"`
 Seat int `json:"seat"`
 Text string `json:"text"`
 CreatedAt time.Time `json:"createdAt"`
}

func(c *ClassicRooms) Chat(ctx context.Context,viewer,id string,send bool,body,requestID string)([]ClassicChatMessage,error){
 if c==nil||c.Store==nil||!uuid.MatchString(viewer)||!uuid.MatchString(id){return nil,ErrInvalid}
 body=strings.TrimSpace(body)
 if send&&(!uuid.MatchString(requestID)||!utf8.ValidString(body)||utf8.RuneCountInString(body)<1||utf8.RuneCountInString(body)>280||strings.ContainsRune(body,0)){return nil,ErrInvalid}
 tx,e:=c.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 var seat int
 // Lock the occupied seat; public lobby viewers and bots cannot read or write.
 e=tx.QueryRowContext(ctx,`SELECT own.seat_index FROM bg_account_social.classic_room_seats own
 JOIN bg_account_social.classic_rooms room ON room.id=own.room_id
 WHERE own.room_id=$1 AND own.subject=$2 AND own.controller='human' AND room.status<>'cancelled'
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats other
 JOIN bg_account_social.blocks blocked ON
 (blocked.blocker=$2 AND blocked.blocked=other.subject) OR (blocked.blocked=$2 AND blocked.blocker=other.subject)
 WHERE other.room_id=$1 AND other.subject IS NOT NULL)
 FOR SHARE OF own,room`,id,viewer).Scan(&seat)
 if errors.Is(e,sql.ErrNoRows){return nil,ErrNotFound};if e!=nil{return nil,e}
 if send{
  _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.classic_room_chat(room_id,author,request_id,body)
 VALUES($1,$2,$3,$4) ON CONFLICT(room_id,author,request_id) DO NOTHING`,id,viewer,requestID,body)
  if e!=nil{return nil,e}
  var stored string
  if e=tx.QueryRowContext(ctx,`SELECT body FROM bg_account_social.classic_room_chat WHERE room_id=$1 AND author=$2 AND request_id=$3`,id,viewer,requestID).Scan(&stored);e!=nil{return nil,e}
  if stored!=body{return nil,ErrConflict}
 }
 // Exclude departed authors and blocked participants. Bound every response.
 rows,e:=tx.QueryContext(ctx,`SELECT m.request_id::text,s.seat_index,m.body,m.created_at FROM bg_account_social.classic_room_chat m
 JOIN bg_account_social.classic_room_seats s ON s.room_id=m.room_id AND s.subject=m.author AND s.controller='human'
 WHERE m.room_id=$1 ORDER BY m.created_at DESC,m.request_id DESC LIMIT 80`,id)
 if e!=nil{return nil,e}
 out:=[]ClassicChatMessage{}
 for rows.Next(){var m ClassicChatMessage;if e=rows.Scan(&m.ID,&m.Seat,&m.Text,&m.CreatedAt);e!=nil{rows.Close();return nil,e};out=append(out,m)}
 e=rows.Err();rows.Close();if e!=nil{return nil,e}
 if e=tx.Commit();e!=nil{return nil,e}
 for i,j:=0,len(out)-1;i<j;i,j=i+1,j-1{out[i],out[j]=out[j],out[i]}
 return out,nil
}
