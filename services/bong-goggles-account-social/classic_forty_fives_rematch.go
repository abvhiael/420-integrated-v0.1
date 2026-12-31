package social
import ("context";"database/sql";"errors";"slices")
type FFRematch struct{
 Eligible int `json:"eligible"`
 Yes int `json:"yes"`
 Voted bool `json:"voted"`
 Vote bool `json:"vote"`
 RoomID string `json:"roomId,omitempty"`
}
// Serialize votes and creation on the terminal match lock. The old match
// remains immutable; unanimous consent creates exactly one new private room.
func(s *FortyFivesMatches)Rematch(ctx context.Context,viewer,id string,vote *bool)(FFRematch,error){
 var out FFRematch
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 m,e:=ffReadMatch(ctx,tx,id);if e!=nil{return out,e}
 if e=ffAuthorized(ctx,tx,m,viewer,true);e!=nil{return out,e}
 if m.Private.Status!="complete"{return out,ErrConflict}
 eligible:=[]string{};hostIndex:=-1
 for i,p:=range m.Seats{if p.Subject!=""&&!m.Private.Presence[i].Substituted{eligible=append(eligible,p.Subject);if hostIndex<0{hostIndex=i}}}
 if !slices.Contains(eligible,viewer){return out,ErrForbidden};out.Eligible=len(eligible)
 if e=ffPeerCheck(ctx,tx,m.Seats,"",true);e!=nil{return out,e}
 e=tx.QueryRowContext(ctx,"SELECT room_id FROM bg_account_social.ff_rematches WHERE match_id=$1",id).Scan(&out.RoomID)
 if e==nil{out.Yes=out.Eligible;out.Voted=true;out.Vote=true;return out,tx.Commit()};if !errors.Is(e,sql.ErrNoRows){return out,e}
 if vote!=nil{if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_rematch_votes(match_id,subject,vote) VALUES($1,$2,$3) ON CONFLICT(match_id,subject) DO UPDATE SET vote=EXCLUDED.vote",id,viewer,*vote);e!=nil{return out,e}}
 rows,e:=tx.QueryContext(ctx,"SELECT subject,vote FROM bg_account_social.ff_rematch_votes WHERE match_id=$1",id);if e!=nil{return out,e}
 for rows.Next(){var sub string;var yes bool;if e=rows.Scan(&sub,&yes);e!=nil{rows.Close();return out,e};if !slices.Contains(eligible,sub){rows.Close();return out,ErrUnavailable};if yes{out.Yes++};if sub==viewer{out.Voted=true;out.Vote=yes}}
 if e=rows.Err();e!=nil{rows.Close();return out,e};rows.Close()
 if vote==nil||out.Yes!=out.Eligible{return out,tx.Commit()}
 host:=m.Seats[hostIndex].Subject;var locked string
 if e=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",host).Scan(&locked);e!=nil{return out,e}
 var active int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE host=$1 AND status IN ('open','ready','in_game')",host).Scan(&active);e!=nil{return out,e};if active>=10{return out,ErrConflict}
 room,e:=newID();if e!=nil{return out,e};n:=len(m.Seats)
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_rooms(id,host,game_id,visibility,seat_count,format,status) VALUES($1,$2,'45s','private',$3,'','ready')",room,host,n);e!=nil{return out,e}
 // Every remaining human consented. Seat rotation preserves partnership
 // membership; substituted humans become bots. New ready-state is required.
 for i:=0;i<n;i++{old:=(hostIndex+i)%n;p:=m.Seats[old];controller:="human";var sub,diff any
  if p.Subject==""||m.Private.Presence[old].Substituted{controller="bot";d:=p.Difficulty;if d==""{d="medium"};diff=d}else{sub=p.Subject}
  if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_seats(room_id,seat_index,controller,subject,difficulty,team) VALUES($1,$2,$3,$4,$5,$6)",room,i,controller,sub,diff,classicTeam("45s",n,i));e!=nil{return out,e}
 }
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_config(room_id,rules,turn_seconds) VALUES($1,$2,$3)",room,string(ffJSON(m.Private.Config)),m.Private.Config.TurnSeconds);e!=nil{return out,e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.ff_rematches(match_id,room_id) VALUES($1,$2)",id,room);e!=nil{return out,e}
 out.RoomID=room;return out,tx.Commit()
}
