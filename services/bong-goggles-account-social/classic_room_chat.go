package social

import (
 "context"
 "database/sql"
 "errors"
 "time"
)

const classicChatPage=50

// Require immutable message storage under the serving role, not an operator.
func (s *Store) ReadyClassicRoomChat(ctx context.Context)error{
 var allowed bool
 e:=s.DB.QueryRowContext(ctx,`SELECT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_room_messages'),'SELECT'),false)
 AND COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_room_messages'),'INSERT'),false)
 AND NOT COALESCE(has_any_column_privilege(current_user,to_regclass('bg_account_social.classic_room_messages'),'UPDATE'),false)
 AND NOT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_room_messages'),'DELETE'),false)
 AND NOT COALESCE(has_table_privilege(current_user,to_regclass('bg_account_social.classic_room_messages'),'TRUNCATE'),false)`).Scan(&allowed)
 if e!=nil{return e};if !allowed{return ErrUnavailable};return nil
}

type ClassicRoomMessage struct {
 Sequence int64 `json:"sequence"`
 Sender string `json:"sender"`
 DisplayName string `json:"displayName"`
 RequestID string `json:"requestId"`
 Body string `json:"body"`
 CreatedAt time.Time `json:"createdAt"`
}
type ClassicRoomChat struct {
 RoomID string `json:"roomId"`
 Messages []ClassicRoomMessage `json:"messages"`
 HasMore bool `json:"hasMore"`
}
func classicChatAuthorize(ctx context.Context,tx *sql.Tx,viewer,id string)error{
 // Serialize with seat mutation and room cancellation. A public lobby or
 // invitation alone is not authorization to access the room's conversation.
 var status string
 e:=tx.QueryRowContext(ctx,"SELECT status FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",id).Scan(&status)
 if errors.Is(e,sql.ErrNoRows){return ErrNotFound};if e!=nil{return e}
 if status=="cancelled"{return ErrNotFound}
 var allowed bool
 e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats own WHERE own.room_id=$1 AND own.subject=$2 AND own.controller='human')
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats other
 JOIN bg_account_social.blocks b ON (b.blocker=$2 AND b.blocked=other.subject) OR (b.blocked=$2 AND b.blocker=other.subject)
 WHERE other.room_id=$1 AND other.subject IS NOT NULL)`,id,viewer).Scan(&allowed)
 if e!=nil{return e};if !allowed{return ErrNotFound};return nil
}
func (c *ClassicRooms) Chat(ctx context.Context,viewer,id string,after int64,requestID,body string)(ClassicRoomChat,error){
 out:=ClassicRoomChat{RoomID:id,Messages:[]ClassicRoomMessage{}}
 if c==nil||c.Store==nil||!uuid.MatchString(viewer)||!uuid.MatchString(id)||after<0||after>9007199254740991{return out,ErrInvalid}
 if requestID!=""&&(!uuid.MatchString(requestID)||!safeText(body,500,false)){return out,ErrInvalid}
 if requestID==""&&body!=""{return out,ErrInvalid}
 tx,e:=c.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 if e=classicChatAuthorize(ctx,tx,viewer,id);e!=nil{return out,e}
 // Spades uses its dedicated moderated chat; the legacy room message API
 // must not expose an alternate unmoderated channel for that game.
 var game string;if e=tx.QueryRowContext(ctx,"SELECT game_id FROM bg_account_social.classic_rooms WHERE id=$1",id).Scan(&game);e!=nil{return out,e};if game=="spades"{return out,ErrNotFound}
 return classicChatTransaction(ctx,tx,viewer,id,after,requestID,body,game,"bg_account_social.classic_room_messages")
}

// Shared immutable, cursor-based classic communication protocol. Relation is a server-owned constant.
func classicChatTransaction(ctx context.Context,tx *sql.Tx,viewer,id string,after int64,requestID,body,game,relation string)(ClassicRoomChat,error){
 out:=ClassicRoomChat{RoomID:id,Messages:[]ClassicRoomMessage{}};var e error
 if relation!="bg_account_social.classic_room_messages"&&relation!="bg_account_social.classic_table_messages"{return out,ErrInvalid}
 if requestID!=""{
  var existing string
  e=tx.QueryRowContext(ctx,"SELECT body FROM "+relation+" WHERE room_id=$1 AND sender=$2 AND request_id=$3",id,viewer,requestID).Scan(&existing)
  if e==nil&&existing!=body{return out,ErrConflict}
  if errors.Is(e,sql.ErrNoRows){
   _,e=tx.ExecContext(ctx,`INSERT INTO `+relation+`(room_id,sequence,sender,request_id,body)
    SELECT $1,COALESCE(MAX(sequence),0)+1,$2,$3,$4 FROM `+relation+` WHERE room_id=$1`,id,viewer,requestID,body)
  }
  if e!=nil{return out,e}
 }
 // Tarabish mute policy is scoped to this participant and this table.
 // Other games retain their original query and do not depend on migration 032.
 muteFilter:=""
 if game==TarabishGameID{muteFilter=` AND NOT EXISTS(SELECT 1 FROM bg_account_social.tarabish_chat_mutes m0 WHERE m0.room_id=m.room_id AND m0.actor=$3 AND m0.target=m.sender AND m0.muted AND m0.sequence=(SELECT MAX(m1.sequence) FROM bg_account_social.tarabish_chat_mutes m1 WHERE m1.room_id=m0.room_id AND m1.actor=m0.actor AND m1.target=m0.target))`}
 rows,e:=tx.QueryContext(ctx,`SELECT m.sequence,m.sender,m.request_id,m.body,m.created_at,p.display_name
 FROM `+relation+` m JOIN bg_account_social.members p ON p.subject=m.sender
 WHERE m.room_id=$1 AND m.sequence>$2
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.blocks b WHERE (b.blocker=$3 AND b.blocked=m.sender) OR (b.blocked=$3 AND b.blocker=m.sender))
 `+muteFilter+` ORDER BY m.sequence LIMIT 51`,id,after,viewer)
 if e!=nil{return out,e}
 for rows.Next(){var m ClassicRoomMessage;if e=rows.Scan(&m.Sequence,&m.Sender,&m.RequestID,&m.Body,&m.CreatedAt,&m.DisplayName);e!=nil{rows.Close();return out,e};out.Messages=append(out.Messages,m)}
 e=rows.Err();rows.Close();if e!=nil{return out,e}
 if len(out.Messages)>classicChatPage{out.Messages=out.Messages[:classicChatPage];out.HasMore=true}
 if e=tx.Commit();e!=nil{return out,e};return out,nil
}
