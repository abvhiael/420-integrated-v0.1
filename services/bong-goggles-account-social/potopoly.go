package social

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "log"
 "os/exec"
 "path/filepath"
 "sort"
 "time"
)

// PT-11 is gated independently of local gameplay and other Classics.
type PotopolyService struct { Store *Store; Node, Runner string; slots chan struct{} }
type PotopolySeat struct { Subject string `json:"subject,omitempty"`; Invite string `json:"invite,omitempty"`; Level string `json:"level,omitempty"`; Token int `json:"token"`; Ready bool `json:"ready"` }
type potopolyProjection struct {
 State json.RawMessage `json:"state"`; Actor int `json:"actor"`; Result json.RawMessage `json:"result"`; Rounds int `json:"rounds"`
 Actions json.RawMessage `json:"actions"`; Management json.RawMessage `json:"management"`; TradeOptions json.RawMessage `json:"tradeOptions"`
 Held []struct{Owner int `json:"owner"`;Card int `json:"card"`} `json:"held"`
}
type potopolyRoom struct {
 ID string `json:"id"`; Host string `json:"host"`; Visibility string `json:"visibility"`; Revision int64 `json:"revision"`; Status string `json:"status"`; Mode string `json:"mode"`
 Seats []PotopolySeat `json:"seats"`; MatchID string `json:"matchId,omitempty"`; State json.RawMessage `json:"state,omitempty"`; View *potopolyProjection `json:"view,omitempty"`
 Management int `json:"management"`; Offered bool `json:"offered"`; Deadline *time.Time `json:"deadline,omitempty"`
}
type PotopolyChange struct {
 RequestID string `json:"requestId"`; ExpectedRevision int64 `json:"expectedRevision"`; Action string `json:"action"`
 Seat int `json:"seat,omitempty"`; Token *int `json:"token,omitempty"`; Target string `json:"target,omitempty"`; Level string `json:"level,omitempty"`
 ExpectedSubject string `json:"expectedSubject,omitempty"`
 Intent json.RawMessage `json:"intent,omitempty"`
}
type potopolyEngineResult struct { OK bool `json:"ok"`; State json.RawMessage `json:"state"`; Command json.RawMessage `json:"command"`; Management int `json:"management"`; Offered bool `json:"offered"`; View *potopolyProjection `json:"view"` }
func (p *PotopolyService) engine(ctx context.Context,input any)(potopolyEngineResult,error){
 var out potopolyEngineResult
 select{case p.slots<-struct{}{}:defer func(){<-p.slots}();case <-ctx.Done():return out,ErrUnavailable}
 ctx,cancel:=context.WithTimeout(ctx,3*time.Second);defer cancel()
 raw,e:=json.Marshal(input);if e!=nil||len(raw)>4<<20{return out,ErrUnavailable}
 cmd:=exec.CommandContext(ctx,p.Node,"--max-old-space-size=96",p.Runner)
 cmd.Env=[]string{"NODE_ENV=production"};cmd.Stdin=bytes.NewReader(raw)
 pipe,e:=cmd.StdoutPipe();if e!=nil{return out,ErrUnavailable}
 if e=cmd.Start();e!=nil{return out,ErrUnavailable}
 b,e:=io.ReadAll(io.LimitReader(pipe,(4<<20)+1));if len(b)>4<<20{_ = cmd.Process.Kill()}
 wait:=cmd.Wait();if e!=nil||wait!=nil||len(b)>4<<20||json.Unmarshal(b,&out)!=nil{return out,ErrUnavailable}
 if !out.OK{return out,ErrInvalid};return out,nil
}
func (h *Handler) EnablePotopoly(ctx context.Context,node,runner string)error{
 if h==nil||h.Store==nil||h.Potopoly!=nil||!filepath.IsAbs(node)||!filepath.IsAbs(runner){return ErrInvalid}
 var ready bool
 e:=h.Store.DB.QueryRowContext(ctx,`SELECT
 has_table_privilege(current_user,'bg_account_social.potopoly_rooms','SELECT') AND has_table_privilege(current_user,'bg_account_social.potopoly_rooms','INSERT') AND
 (SELECT bool_and(has_column_privilege(current_user,'bg_account_social.potopoly_rooms',c,'UPDATE')) FROM unnest(ARRAY['revision','status','document','digest','work_at','updated_at']) c) AND
 NOT has_table_privilege(current_user,'bg_account_social.potopoly_rooms','UPDATE,DELETE,TRUNCATE') AND
 NOT has_column_privilege(current_user,'bg_account_social.potopoly_rooms','host','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.potopoly_rooms','id','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.potopoly_rooms','visibility','UPDATE') AND
 has_table_privilege(current_user,'bg_account_social.potopoly_events','SELECT') AND has_table_privilege(current_user,'bg_account_social.potopoly_events','INSERT') AND NOT has_any_column_privilege(current_user,'bg_account_social.potopoly_events','UPDATE') AND NOT has_table_privilege(current_user,'bg_account_social.potopoly_events','DELETE,TRUNCATE')`).Scan(&ready)
 if e!=nil||!ready{return ErrUnavailable}
 if e=h.Store.ReadyPotopolySocial(ctx);e!=nil{return e}
 if e=h.Store.ReadyPotopolyRecovery(ctx);e!=nil{return e}
 p:=&PotopolyService{h.Store,node,runner,make(chan struct{},4)}
 if _,e=p.engine(ctx,map[string]string{"op":"probe"});e!=nil{return e};h.Potopoly=p;return nil
}
func ptSeat(r *potopolyRoom,viewer string)int{for i,s:=range r.Seats{if viewer!=""&&s.Subject==viewer{return i}};return -1}
func ptInvited(r *potopolyRoom,viewer string)bool{for _,s:=range r.Seats{if viewer!=""&&s.Invite==viewer{return true}};return false}
func ptView(r potopolyRoom,viewer string) map[string]any{
 seat:=ptSeat(&r,viewer); roster:=append([]PotopolySeat(nil),r.Seats...)
 for i:=range roster{if roster[i].Invite!=viewer&&viewer!=r.Host{roster[i].Invite=""}}
 v:=map[string]any{"id":r.ID,"host":r.Host,"visibility":r.Visibility,"revision":r.Revision,"status":r.Status,"mode":r.Mode,"seats":roster,"seat":seat,"matchId":r.MatchID,"deadline":r.Deadline}
 if seat>=0&&r.View!=nil{
  p:=r.View;v["state"]=p.State;v["actor"]=p.Actor;v["result"]=p.Result;v["rounds"]=p.Rounds;v["tradeOptions"]=p.TradeOptions
  held:=[]int{};for _,c:=range p.Held{if c.Owner==seat{held=append(held,c.Card)}};v["releaseCards"]=held
  if seat==p.Actor{v["actions"]=p.Actions;v["management"]=p.Management}else{v["actions"]=[]any{};v["management"]=[]any{}}
 }
 return v
}
func ptDigest(raw []byte)[]byte{h:=sha256.Sum256(raw);return h[:]}
func ptRead(ctx context.Context,tx *sql.Tx,id string,lock bool)(potopolyRoom,[]byte,error){
 var r potopolyRoom;var raw,digest,last []byte;var revision int64;var host,visibility,status string
 q:=`SELECT document,digest,revision,host,visibility,status FROM bg_account_social.potopoly_rooms WHERE id=$1`;if lock{q+=" FOR UPDATE"}
 e:=tx.QueryRowContext(ctx,q,id).Scan(&raw,&digest,&revision,&host,&visibility,&status)
 if errors.Is(e,sql.ErrNoRows){return r,nil,ErrNotFound};if e!=nil{return r,nil,e}
 if e=tx.QueryRowContext(ctx,`SELECT after_digest FROM bg_account_social.potopoly_events WHERE room_id=$1 AND revision=$2`,id,revision).Scan(&last);e!=nil||!bytes.Equal(last,digest){return r,nil,ErrUnavailable}
 raw,e=pt13Checkpoint(ctx,tx,id,revision,digest,raw);if e!=nil{return r,nil,e}
 if json.Unmarshal(raw,&r)!=nil||r.ID!=id||r.Revision!=revision||r.Host!=host||r.Visibility!=visibility||r.Status!=status||len(r.Seats)<2||len(r.Seats)>8{return r,nil,ErrUnavailable}
 return r,digest,nil
}
func ptAllowed(ctx context.Context,tx *sql.Tx,r *potopolyRoom,viewer string,lock bool)error{
 // In-game membership is immutable; blocks do not prevent existing participants from finishing.
 if ptSeat(r,viewer)>=0&&r.Status!="open"{return nil}
 if r.Status!="open"&&ptSeat(r,viewer)<0{return ErrNotFound}
 if r.Visibility=="private"&&ptSeat(r,viewer)<0&&!ptInvited(r,viewer){return ErrNotFound}
 peers:=[]string{};for _,s:=range r.Seats{if s.Subject!=""&&s.Subject!=viewer{peers=append(peers,s.Subject)}};sort.Strings(peers)
 for _,peer:=range peers{if lock{if e:=lockPeerPair(ctx,tx,peer,viewer);e!=nil{return e}};b,e:=blockedBetween(ctx,tx,peer,viewer);if e!=nil{return e};if b{return ErrNotFound}}
 return nil
}
func ptWrite(ctx context.Context,tx *sql.Tx,r potopolyRoom,prior []byte,request,viewer string,reqDigest,event []byte,previous json.RawMessage)error{
 raw,e:=json.Marshal(r);if e!=nil||len(raw)>4<<20{return ErrUnavailable};digest:=ptDigest(raw)
 if prior==nil{_,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.potopoly_rooms(id,host,visibility,revision,status,document,digest,work_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,r.ID,r.Host,r.Visibility,r.Revision,r.Status,raw,digest,r.Deadline)
 }else{_,e=tx.ExecContext(ctx,`UPDATE bg_account_social.potopoly_rooms SET revision=$2,status=$3,document=$4,digest=$5,work_at=$6,updated_at=clock_timestamp() WHERE id=$1`,r.ID,r.Revision,r.Status,raw,digest,r.Deadline)}
 if e!=nil{return e};var subject any;if viewer!=""{subject=viewer}
 _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.potopoly_events(room_id,revision,request_id,subject,request_digest,before_digest,after_digest,event) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,r.ID,r.Revision,request,subject,reqDigest,prior,digest,event);if e!=nil{return e};return pt13Write(ctx,tx,r,raw,digest,previous)
}
func (p *PotopolyService) Create(ctx context.Context,viewer,visibility,mode string,count int)(map[string]any,error){
 if !uuid.MatchString(viewer)||count<2||count>8||(visibility!="public"&&visibility!="private")||(mode!="Classic"&&mode!="Quick Hit"){return nil,ErrInvalid}
 id,e:=newID();if e!=nil{return nil,e};request,e:=newID();if e!=nil{return nil,e}
 tx,e:=p.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 // Serialize host creation and enforce bounded open/active rooms.
 if _,e=tx.ExecContext(ctx,`SELECT pg_advisory_xact_lock(hashtextextended($1,420011))`,viewer);e!=nil{return nil,e}
 var n int;if e=tx.QueryRowContext(ctx,`SELECT count(*) FROM bg_account_social.potopoly_rooms WHERE host=$1 AND status IN ('open','active')`,viewer).Scan(&n);e!=nil{return nil,e};if n>=5{return nil,ErrConflict}
 r:=potopolyRoom{ID:id,Host:viewer,Visibility:visibility,Revision:1,Status:"open",Mode:mode,Seats:make([]PotopolySeat,count)}
 for i:=range r.Seats{r.Seats[i].Token=i};r.Seats[0].Subject=viewer
 event:=[]byte(`{"kind":"create"}`);if e=ptWrite(ctx,tx,r,nil,request,viewer,ptDigest(event),event,nil);e!=nil{return nil,e};if e=tx.Commit();e!=nil{return nil,e};return ptView(r,viewer),nil
}
func (p *PotopolyService) Get(ctx context.Context,viewer,id string)(map[string]any,error){
 tx,e:=p.Store.DB.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return nil,e};defer tx.Rollback()
 r,_,e:=ptRead(ctx,tx,id,false);if e!=nil{return nil,e};if e=ptAllowed(ctx,tx,&r,viewer,false);e!=nil{return nil,e};return ptView(r,viewer),tx.Commit()
}
func (p *PotopolyService) List(ctx context.Context,viewer string)([]map[string]any,error){
 tx,e:=p.Store.DB.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return nil,e};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,`SELECT r.id FROM bg_account_social.potopoly_rooms r JOIN bg_account_social.potopoly_checkpoints c ON c.room_id=r.id AND c.revision=r.revision WHERE (r.status='open' AND r.visibility='public') OR r.host=$1 OR c.roster @> jsonb_build_array(jsonb_build_object('subject',$1::text)) OR (r.status='open' AND c.roster @> jsonb_build_array(jsonb_build_object('invite',$1::text))) ORDER BY CASE WHEN r.status='active' AND c.roster @> jsonb_build_array(jsonb_build_object('subject',$1::text)) THEN 0 ELSE 1 END,r.updated_at DESC LIMIT 100`,viewer);if e!=nil{return nil,e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return nil,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return nil,e}
 out:=[]map[string]any{};for _,id:=range ids{r,_,e:=ptRead(ctx,tx,id,false);if e!=nil{return nil,e};if e=ptAllowed(ctx,tx,&r,viewer,false);e==nil{out=append(out,ptView(r,viewer))}else if !errors.Is(e,ErrNotFound){return nil,e}}
 return out,tx.Commit()
}
func ptSchedule(r *potopolyRoom,now time.Time){
 r.Deadline=nil
 if r.View!=nil&&r.View.Actor>=0&&r.View.Actor<len(r.Seats){d:=90*time.Second;if r.Seats[r.View.Actor].Level!=""{d=250*time.Millisecond};at:=now.Add(d);r.Deadline=&at}
}
func (p *PotopolyService) transition(ctx context.Context,r *potopolyRoom,op string,intent json.RawMessage)(json.RawMessage,error){
 input:=map[string]any{"op":op,"mode":r.Mode,"count":len(r.Seats),"matchId":r.MatchID}
 if op!="new"{if r.View==nil||r.View.Actor<0||r.View.Actor>=len(r.Seats){return nil,ErrConflict};input["state"]=r.State;input["actor"]=r.View.Actor;input["rounds"]=r.View.Rounds;input["management"]=r.Management;input["offered"]=r.Offered;input["level"]=r.Seats[r.View.Actor].Level;if op=="human"{input["intent"]=intent}}
 out,e:=p.engine(ctx,input);if e!=nil{return nil,e};if out.View==nil||len(out.State)==0{return nil,ErrUnavailable}
 r.State,r.View,r.Management,r.Offered=out.State,out.View,out.Management,out.Offered
 r.Status="active";if out.View.Actor<0{r.Status="complete"};ptSchedule(r,time.Now().UTC());return out.Command,nil
}
func (p *PotopolyService) Change(ctx context.Context,viewer,id string,x PotopolyChange)(map[string]any,error){
 if !uuid.MatchString(id)||!uuid.MatchString(x.RequestID)||x.ExpectedRevision<1{return nil,ErrInvalid}
 if x.ExpectedSubject!=""&&x.ExpectedSubject!=viewer{return nil,ErrForbidden}
 if x.Action=="act"&&!pt15ValidIntent(x.Intent){return nil,ErrInvalid}
 req,_:=json.Marshal(x);digest:=ptDigest(req);tx,e:=p.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 r,prior,e:=ptRead(ctx,tx,id,true);if e!=nil{return nil,e};if e=ptAllowed(ctx,tx,&r,viewer,true);e!=nil{return nil,e}
 var existing []byte;var subject sql.NullString
 e=tx.QueryRowContext(ctx,`SELECT request_digest,subject FROM bg_account_social.potopoly_events WHERE room_id=$1 AND request_id=$2`,id,x.RequestID).Scan(&existing,&subject)
 if e==nil{if subject.String!=viewer||!bytes.Equal(existing,digest){return nil,ErrConflict};return ptView(r,viewer),tx.Commit()};if !errors.Is(e,sql.ErrNoRows){return nil,e}
 if r.Revision!=x.ExpectedRevision{return nil,ErrConflict}
 seat:=ptSeat(&r,viewer);host:=r.Host==viewer
 previousState:=r.State
 var command json.RawMessage
 if x.Action=="act"{
  if r.Status!="active"||seat<0||r.View==nil||r.View.Actor!=seat||r.Deadline==nil||!time.Now().Before(*r.Deadline){return nil,ErrConflict}
  command,e=p.transition(ctx,&r,"human",x.Intent);if e!=nil{return nil,e}
 }else if x.Action=="start"||x.Action=="rematch"{
  if !host||x.Action=="start"&&r.Status!="open"||x.Action=="rematch"&&r.Status!="complete"{return nil,ErrForbidden}
  for _,s:=range r.Seats{if s.Subject==""&&s.Level==""||s.Subject!=""&&!s.Ready{return nil,ErrConflict}}
  if x.Action=="rematch"{peers:=[]string{};for _,s:=range r.Seats{if s.Subject!=""{peers=append(peers,s.Subject)}};sort.Strings(peers);for i,a:=range peers{for _,b:=range peers[i+1:]{if e=lockPeerPair(ctx,tx,a,b);e!=nil{return nil,e};blocked,err:=blockedBetween(ctx,tx,a,b);if err!=nil{return nil,err};if blocked{return nil,ErrForbidden}}}}
  r.MatchID,e=newID();if e!=nil{return nil,e};command,e=p.transition(ctx,&r,"new",nil);if e!=nil{return nil,e}
  for i:=range r.Seats{r.Seats[i].Ready=false}
 }else if x.Action=="ready"&&r.Status=="complete"&&seat>=0{r.Seats[seat].Ready=true
 }else{
  if r.Status!="open"||x.Seat<0||x.Seat>=len(r.Seats){return nil,ErrConflict}
  s:=&r.Seats[x.Seat]
  switch x.Action{
  case "join":
   if seat>=0||s.Subject!=""||s.Level!=""||(s.Invite!=""&&s.Invite!=viewer)||r.Visibility=="private"&&s.Invite!=viewer{return nil,ErrForbidden}
   s.Subject=viewer;s.Invite=""
  case "invite":
   if !host||x.Seat==0||s.Subject!=""||s.Level!=""||!uuid.MatchString(x.Target)||ptSeat(&r,x.Target)>=0||ptInvited(&r,x.Target){return nil,ErrForbidden}
   var mutual bool;e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.follows a JOIN bg_account_social.follows b ON a.follower=b.followed AND a.followed=b.follower WHERE a.follower=$1 AND a.followed=$2)`,viewer,x.Target).Scan(&mutual);if e!=nil{return nil,e};if !mutual{return nil,ErrForbidden}
   peers:=[]string{};for _,other:=range r.Seats{if other.Subject!=""{peers=append(peers,other.Subject)}};sort.Strings(peers);for _,peer:=range peers{if e=lockPeerPair(ctx,tx,peer,x.Target);e!=nil{return nil,e};blocked,err:=blockedBetween(ctx,tx,peer,x.Target);if err!=nil{return nil,err};if blocked{return nil,ErrForbidden}}
   s.Invite=x.Target
  case "bot":
   if !host||x.Seat==0||s.Subject!=""||s.Invite!=""||(x.Level!="Easy"&&x.Level!="Medium"&&x.Level!="Hard"){return nil,ErrForbidden};s.Level=x.Level
  case "clear":
   if x.Seat==0||(!host&&s.Subject!=viewer&&s.Invite!=viewer){return nil,ErrForbidden};*s=PotopolySeat{Token:s.Token}
  case "token":
   if (s.Subject!=viewer&&!(host&&s.Level!=""))||x.Token==nil||*x.Token<0||*x.Token>=16{return nil,ErrInvalid};for i,other:=range r.Seats{if i!=x.Seat&&other.Token==*x.Token{return nil,ErrConflict}};s.Token=*x.Token
  case "ready":
   if s.Subject!=viewer{return nil,ErrForbidden};s.Ready=true
  case "cancel":
   if !host{return nil,ErrForbidden};r.Status="cancelled"
  default:return nil,ErrInvalid
  }
  if x.Action!="ready"{for i:=range r.Seats{r.Seats[i].Ready=false}}
 }
 r.Revision++;event,_:=json.Marshal(map[string]any{"action":x.Action,"request":x,"command":command})
 if e=ptWrite(ctx,tx,r,prior,x.RequestID,viewer,digest,event,previousState);e!=nil{return nil,e};if x.Action=="act"{if e=pt12Record(ctx,tx,r,previousState,command);e!=nil{return nil,e}};if e=tx.Commit();e!=nil{return nil,e};return ptView(r,viewer),nil
}
// A durable deadline belongs to the acting seat. A disconnected human uses
// conservative legal timeout actions; bots use the public-state policy.
func (p *PotopolyService) Work(ctx context.Context)error{
 tx,e:=p.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var id string;var scheduled time.Time;e=tx.QueryRowContext(ctx,`SELECT id,work_at FROM bg_account_social.potopoly_rooms WHERE status='active' AND work_at<=clock_timestamp() ORDER BY work_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id,&scheduled);if errors.Is(e,sql.ErrNoRows){return nil};if e!=nil{return e}
 r,prior,e:=ptRead(ctx,tx,id,true);if e!=nil{return e};previousState:=r.State
 var now time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return e}
 var command json.RawMessage
 action:="worker"
 // A substantially overdue human deadline gets a recovery window, not an immediate timeout action.
 if r.Deadline!=nil&&r.View!=nil&&r.View.Actor>=0&&r.View.Actor<len(r.Seats)&&r.Seats[r.View.Actor].Subject!=""&&now.Sub(scheduled)>15*time.Second{ptSchedule(&r,now);action="recovery-grace"}else{command,e=p.transition(ctx,&r,"worker",nil);if e!=nil{return e}};r.Revision++
 request,e:=newID();if e!=nil{return e};event,_:=json.Marshal(map[string]any{"action":action,"command":command})
 if e=ptWrite(ctx,tx,r,prior,request,"",ptDigest(event),event,previousState);e!=nil{return e};if action=="worker"{if e=pt12Record(ctx,tx,r,previousState,command);e!=nil{return e}};return tx.Commit()
}
func (p *PotopolyService) Run(ctx context.Context){ticker:=time.NewTicker(250*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:step,cancel:=context.WithTimeout(ctx,6*time.Second);if e:=p.Work(step);e!=nil&&ctx.Err()==nil{log.Printf("potopoly worker: %v",e)};cancel()}}}

