package social
import("bytes";"context";"crypto/sha256";"database/sql";"encoding/json";"errors";"time";"sort")
const bacStarting int64=500000
type BaccaratTables struct{Store *Store}
type bacSeat struct{Subject string `json:"subject"`; Balance int64 `json:"balanceMinor"`; Selection string `json:"selection"`; Stake int64 `json:"stakeMinor"`; Seen int64 `json:"seen"`; Ready bool `json:"ready,omitempty"`; Avatar int `json:"avatar,omitempty"`}
type bacState struct{Version int `json:"version"`; ID string `json:"id"`; Host string `json:"host"`; Visibility string `json:"visibility"`; Capacity int `json:"capacity"`; Seconds int `json:"seconds"`; Revision int64 `json:"revision"`; Round int64 `json:"round"`; Phase string `json:"phase"`; Deadline int64 `json:"deadlineMs"`; Seats []bacSeat `json:"seats"`; Invited []string `json:"invited"`; Shoe []bacCard `json:"shoe"`; Cursor int `json:"cursor"`; Generation int `json:"generation"`; Final bool `json:"final"`; Replace bool `json:"replace"`; Last *bacRound `json:"last"`; SettledAt int64 `json:"settledAtMs,omitempty"`; TournamentRounds int `json:"tournamentRounds,omitempty"`}
type BACCommand struct{RequestID string `json:"requestId"`; ExpectedRevision int64 `json:"expectedRevision"`; Type string `json:"type"`; Target string `json:"target,omitempty"`; Selection string `json:"selection,omitempty"`; Stake int64 `json:"stakeMinor,omitempty"`}
func bacJSON(x any)[]byte{b,e:=json.Marshal(x);if e!=nil{panic(e)};return b}
func bacIndex(s *bacState,id string)int{for i,p:=range s.Seats{if p.Subject==id{return i}};return -1}
func bacInvited(s *bacState,id string)bool{for _,x:=range s.Invited{if x==id{return true}};return false}
func bacView(s *bacState,viewer string,now int64)map[string]any{
 seats:=[]map[string]any{};for i,p:=range s.Seats{v:=map[string]any{"seat":i,"subject":p.Subject,"connected":p.Seen>now-90000,"ready":p.Ready,"avatar":max(1,p.Avatar)};if p.Subject==viewer{v["balanceMinor"]=p.Balance;v["stakeMinor"]=p.Stake;v["selection"]=p.Selection};seats=append(seats,v)}
 var result any
 if s.Last!=nil{pub:=func(cs []bacCard)[]map[string]string{a:=[]map[string]string{};for _,c:=range cs{a=append(a,map[string]string{"rank":c.Rank,"suit":c.Suit})};return a};result=map[string]any{"player":pub(s.Last.Player),"banker":pub(s.Last.Banker),"result":s.Last.Result}}
 v:=map[string]any{"id":s.ID,"host":s.Host,"visibility":s.Visibility,"capacity":s.Capacity,"revision":s.Revision,"round":s.Round,"phase":s.Phase,"deadlineMs":s.Deadline,"serverTimeMs":now,"seats":seats,"seat":bacIndex(s,viewer),"generation":s.Generation,"remaining":len(s.Shoe)-s.Cursor,"last":result,"walletRequired":false,"invited":bacInvited(s,viewer),"settledAtMs":s.SettledAt}
 if s.TournamentRounds>0{v["tournament"]=bacTournamentView(s,viewer)}
 return v
}
func bacRead(ctx context.Context,tx *sql.Tx,id string)(*bacState,error){
 if !uuid.MatchString(id){return nil,ErrInvalid};var raw []byte;var rev int64;var host,visibility string;var due sql.NullTime
 e:=tx.QueryRowContext(ctx,"SELECT state,revision,host,visibility,due_at FROM bg_account_social.bac_tables WHERE id=$1 FOR UPDATE",id).Scan(&raw,&rev,&host,&visibility,&due)
 if errors.Is(e,sql.ErrNoRows){return nil,ErrNotFound};if e!=nil{return nil,e};s:=&bacState{}
 if json.Unmarshal(raw,s)!=nil||s.Version!=1||s.ID!=id||s.Host!=host||s.Visibility!=visibility||s.Revision!=rev||s.Capacity<1||s.Capacity>7||len(s.Seats)<1||len(s.Seats)>s.Capacity||len(s.Shoe)!=416||s.Cursor<2||s.Cursor>416||bacIndex(s,host)<0{return nil,ErrUnavailable}
 if !bacValidState(s)||s.Phase=="OPEN"&&(!due.Valid||due.Time.UnixMilli()!=s.Deadline)||s.Phase!="OPEN"&&due.Valid{return nil,ErrUnavailable};return s,nil
}
func bacNow(ctx context.Context,tx *sql.Tx)(int64,error){var now time.Time;e:=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);return now.UnixMilli(),e}
func bacSave(ctx context.Context,tx *sql.Tx,s *bacState)error{var due any;if s.Phase=="OPEN"{due=time.UnixMilli(s.Deadline)};_,e:=tx.ExecContext(ctx,"UPDATE bg_account_social.bac_tables SET state=$2,revision=$3,due_at=$4 WHERE id=$1",s.ID,string(bacJSON(s)),s.Revision,due);return e}
func bacLockMembers(ctx context.Context,tx *sql.Tx,s *bacState,viewer,target string)error{
 ids:=map[string]bool{viewer:true};for _,p:=range s.Seats{ids[p.Subject]=true};if target!=""{ids[target]=true};keys:=[]string{};for id:=range ids{keys=append(keys,id)};sort.Strings(keys)
 for _,id:=range keys{var sub string;e:=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",id).Scan(&sub);if errors.Is(e,sql.ErrNoRows){return ErrNotFound};if e!=nil{return e}}
 return nil
}
func bacAccess(ctx context.Context,tx *sql.Tx,s *bacState,viewer string)error{
 if !uuid.MatchString(viewer){return ErrInvalid};if s.Visibility=="private"&&bacIndex(s,viewer)<0&&!bacInvited(s,viewer){return ErrNotFound}
 for _,p:=range s.Seats{if viewer==p.Subject{continue};b,e:=blockedBetween(ctx,tx,viewer,p.Subject);if e!=nil{return e};if b{return ErrNotFound}};return nil
}
func(b *BaccaratTables)Create(ctx context.Context,viewer,visibility string,capacity,seconds int)(map[string]any,error){return b.CreateConfigured(ctx,viewer,visibility,capacity,seconds,0)}
func(b *BaccaratTables)CreateConfigured(ctx context.Context,viewer,visibility string,capacity,seconds,rounds int)(map[string]any,error){
 if !uuid.MatchString(viewer)||(visibility!="public"&&visibility!="private")||capacity<1||capacity>7||seconds<10||seconds>120||rounds<0||rounds>100||rounds>0&&(rounds<2||capacity<2){return nil,ErrInvalid}
 id,e:=newID();if e!=nil{return nil,e};shoe,cursor,e:=bacNewShoe();if e!=nil{return nil,e};tx,e:=b.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();now,e:=bacNow(ctx,tx);if e!=nil{return nil,e}
 s:=&bacState{Version:1,ID:id,Host:viewer,Visibility:visibility,Capacity:capacity,Seconds:seconds,Revision:1,Phase:"LOBBY",Seats:[]bacSeat{{Subject:viewer,Balance:bacStarting,Seen:now}},Shoe:shoe,Cursor:cursor,Generation:1,TournamentRounds:rounds}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.bac_tables(id,host,visibility,revision,state) VALUES($1,$2,$3,$4,$5)",id,viewer,visibility,s.Revision,string(bacJSON(s)));e!=nil{return nil,e};return bacCommitView(ctx,tx,s,viewer,now)
}
func bacSettle(ctx context.Context,tx *sql.Tx,s *bacState,now int64)error{
 if s.Phase!="OPEN"||now<s.Deadline{return nil}
 round,n,e:=bacDeal(s.Shoe[s.Cursor:]);if e!=nil{return e};before:=append([]bacSeat(nil),s.Seats...);for i,p:=range s.Seats{v,e:=bacCredit(p.Balance,p.Stake,p.Selection,round.Result.Outcome);if e!=nil{return e};s.Seats[i].Balance=v;s.Seats[i].Stake=0;s.Seats[i].Selection="";s.Seats[i].Ready=false}
 s.Cursor+=n;if s.Final||416-s.Cursor<6{s.Replace=true}else if 416-s.Cursor<=14{s.Final=true}
 s.Last=&round;s.SettledAt=now;s.Phase="SETTLED";s.Deadline=0;s.Revision++
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.bac_rounds(table_id,round_no,result) VALUES($1,$2,$3)",s.ID,s.Round,string(bacJSON(struct{Round bacRound;Before []bacSeat;After []bacSeat;Generation int;TournamentRounds int}{round,before,s.Seats,s.Generation,s.TournamentRounds})));e!=nil{return e};return bacSave(ctx,tx,s)
}
func(b *BaccaratTables)Get(ctx context.Context,viewer,id string)(map[string]any,error){
 tx,e:=b.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();s,e:=bacRead(ctx,tx,id);if e!=nil{return nil,e};if e=bacLockMembers(ctx,tx,s,viewer,"");e!=nil{return nil,e};if e=bacAccess(ctx,tx,s,viewer);e!=nil{return nil,e};now,e:=bacNow(ctx,tx);if e!=nil{return nil,e};if e=bacSettle(ctx,tx,s,now);e!=nil{return nil,e};return bacCommitView(ctx,tx,s,viewer,now)
}
func(b *BaccaratTables)List(ctx context.Context,viewer string)([]map[string]any,error){
 rows,e:=b.Store.DB.QueryContext(ctx,"SELECT id FROM bg_account_social.bac_tables WHERE (visibility='public' OR state->'invited' @> jsonb_build_array($1::text) OR state->'seats' @> jsonb_build_array(jsonb_build_object('subject',$1::text))) AND state->>'phase' <> 'CLOSED' ORDER BY created_at DESC LIMIT 100",viewer);if e!=nil{return nil,e};ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return nil,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return nil,e}
 out:=[]map[string]any{};for _,id:=range ids{v,e:=b.Get(ctx,viewer,id);if errors.Is(e,ErrNotFound){continue};if e!=nil{return nil,e};out=append(out,v)};return out,nil
}
func(b *BaccaratTables)Act(ctx context.Context,viewer,id string,c BACCommand)(map[string]any,error){
 if !uuid.MatchString(c.RequestID)||c.ExpectedRevision<1{return nil,ErrInvalid}
 if (c.Type!="invite"&&c.Target!="")||(c.Type!="select"&&c.Type!="avatar"&&(c.Selection!=""||c.Stake!=0)){return nil,ErrInvalid}
 tx,e:=b.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();s,e:=bacRead(ctx,tx,id);if e!=nil{return nil,e};if c.Target!=""&&!uuid.MatchString(c.Target){return nil,ErrInvalid};if !uuid.MatchString(viewer){return nil,ErrInvalid};if e=bacLockMembers(ctx,tx,s,viewer,c.Target);e!=nil{return nil,e};if e=bacAccess(ctx,tx,s,viewer);e!=nil{return nil,e};now,e:=bacNow(ctx,tx);if e!=nil{return nil,e}
 hash:=sha256.Sum256(bacJSON(c));var old []byte
 e=tx.QueryRowContext(ctx,"SELECT fingerprint FROM bg_account_social.bac_requests WHERE table_id=$1 AND subject=$2 AND request_id=$3",id,viewer,c.RequestID).Scan(&old)
 if e==nil{if !bytes.Equal(old,hash[:]){return nil,ErrConflict};if e=bacSettle(ctx,tx,s,now);e!=nil{return nil,e};return bacCommitView(ctx,tx,s,viewer,now)};if !errors.Is(e,sql.ErrNoRows){return nil,e}
 if e=bacSettle(ctx,tx,s,now);e!=nil{return nil,e}
 if s.Revision!=c.ExpectedRevision{if e=tx.Commit();e!=nil{return nil,e};return nil,ErrConflict}
 i:=bacIndex(s,viewer);if c.Type!="join"&&c.Type!="decline"&&i<0{return nil,ErrNotFound};if s.Phase=="CLOSED"{return nil,ErrConflict}
 switch c.Type{
 case "invite":
  if viewer!=s.Host{return nil,ErrForbidden};if s.Phase!="LOBBY"||!uuid.MatchString(c.Target)||len(s.Invited)>=64{return nil,ErrInvalid};if bacIndex(s,c.Target)>=0||bacInvited(s,c.Target){return nil,ErrConflict}
  var mutual bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM bg_account_social.follows a JOIN bg_account_social.follows b ON a.follower=b.followed AND a.followed=b.follower WHERE a.follower=$1 AND a.followed=$2)",viewer,c.Target).Scan(&mutual);e!=nil{return nil,e};if !mutual{return nil,ErrForbidden};if e=bacAccess(ctx,tx,s,viewer);e!=nil{return nil,e}
  for _,p:=range s.Seats{blocked,e:=blockedBetween(ctx,tx,c.Target,p.Subject);if e!=nil{return nil,e};if blocked{return nil,ErrForbidden}};s.Invited=append(s.Invited,c.Target)
 case "join":
  if i>=0||s.Phase!="LOBBY"||len(s.Seats)>=s.Capacity{return nil,ErrConflict};s.Seats=append(s.Seats,bacSeat{Subject:viewer,Balance:bacStarting,Seen:now});s.Invited=bacRemoveInvite(s.Invited,viewer)
 case "decline":
  if i>=0||!bacInvited(s,viewer){return nil,ErrNotFound};s.Invited=bacRemoveInvite(s.Invited,viewer)
 case "ready","unready":
  if bacTournamentComplete(s){return nil,ErrConflict}
  if s.Phase!="LOBBY"&&s.Phase!="SETTLED"{return nil,ErrConflict};s.Seats[i].Ready=c.Type=="ready";s.Seats[i].Seen=now
 case "avatar":
  if c.Selection!=""||c.Stake<1||c.Stake>25{return nil,ErrInvalid};s.Seats[i].Avatar=int(c.Stake)
 case "leave":
  if s.TournamentRounds>0&&s.Round>0{return nil,ErrConflict}
  if viewer==s.Host{return nil,ErrForbidden};if s.Phase!="LOBBY"&&s.Phase!="SETTLED"{return nil,ErrConflict};s.Seats=append(s.Seats[:i],s.Seats[i+1:]...)
 case "start":
  if s.TournamentRounds>0&&(bacTournamentComplete(s)||len(s.Seats)!=s.Capacity){return nil,ErrConflict}
  if viewer!=s.Host{return nil,ErrForbidden};if s.Phase!="LOBBY"&&s.Phase!="SETTLED"{return nil,ErrConflict}
  for _,p:=range s.Seats{if (s.TournamentRounds==0||s.Round==0||p.Seen>now-90000)&&(!p.Ready||p.Seen<=now-90000){return nil,ErrConflict}};if s.TournamentRounds>0&&!s.Seats[i].Ready{return nil,ErrConflict};if s.Replace{shoe,cursor,e:=bacNewShoe();if e!=nil{return nil,e};s.Shoe=shoe;s.Cursor=cursor;s.Generation++;s.Final=false;s.Replace=false}
  s.Round++;s.Phase="OPEN";s.Deadline=now+int64(s.Seconds)*1000;s.Last=nil;s.SettledAt=0
 case "select":
  if s.Phase!="OPEN"||now>=s.Deadline{return nil,ErrConflict};p:=&s.Seats[i];if c.Stake<0||c.Stake%100!=0||c.Stake>p.Balance||(c.Stake>0&&c.Selection!="PLAYER"&&c.Selection!="BANKER"&&c.Selection!="TIE")||(c.Stake==0&&c.Selection!=""){return nil,ErrInvalid};if c.Stake>0{if _,e=bacCredit(p.Balance,c.Stake,c.Selection,c.Selection);e!=nil{return nil,e}};p.Stake=c.Stake;p.Selection=c.Selection;p.Seen=now
 case "heartbeat","reconnect":s.Seats[i].Seen=now
 case "disconnect":s.Seats[i].Seen=0
 case "reset":if s.TournamentRounds>0||s.Phase=="OPEN"{return nil,ErrConflict};s.Seats[i].Balance=bacStarting
 case "close":if viewer!=s.Host{return nil,ErrForbidden};if s.Phase=="OPEN"||s.TournamentRounds>0&&s.Round>0&&!bacTournamentComplete(s){return nil,ErrConflict};s.Phase="CLOSED"
 default:return nil,ErrInvalid}
 s.Revision++;if e=bacSave(ctx,tx,s);e!=nil{return nil,e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.bac_requests(table_id,subject,request_id,fingerprint,revision) VALUES($1,$2,$3,$4,$5)",id,viewer,c.RequestID,hash[:],s.Revision);e!=nil{return nil,e}
 return bacCommitView(ctx,tx,s,viewer,now)
}
func(b *BaccaratTables)Sweep(ctx context.Context)error{
 rows,e:=b.Store.DB.QueryContext(ctx,"SELECT id FROM bg_account_social.bac_tables WHERE due_at<=clock_timestamp() ORDER BY due_at LIMIT 32");if e!=nil{return e};ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 for _,id:=range ids{e=func()error{tx,e:=b.Store.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();s,e:=bacRead(ctx,tx,id);if e!=nil{return e};now,e:=bacNow(ctx,tx);if e!=nil{return e};if e=bacSettle(ctx,tx,s,now);e!=nil{return e};return tx.Commit()}();if e!=nil{return e}};return nil
}

func bacValidState(s *bacState)bool{
 if s.TournamentRounds<0||s.TournamentRounds>100||s.TournamentRounds>0&&(s.TournamentRounds<2||s.Capacity<2||s.Round>int64(s.TournamentRounds)||s.Round>0&&len(s.Seats)!=s.Capacity||s.Phase=="CLOSED"&&s.Round>0&&s.Round!=int64(s.TournamentRounds)){return false}
 if s.Seconds<10||s.Seconds>120||s.Generation<1||s.Round<0||s.Revision<1||s.Visibility!="private"&&s.Visibility!="public"{return false}
 switch s.Phase{case "LOBBY":if s.Round!=0||s.Deadline!=0{return false};case "OPEN":if s.Round<1||s.Deadline<=0||416-s.Cursor<6||s.Last!=nil{return false};case "SETTLED":if s.Round<1||s.Deadline!=0||s.Last==nil{return false};case "CLOSED":if s.Deadline!=0{return false};default:return false}
 ids:=map[string]bool{};for _,p:=range s.Seats{if !uuid.MatchString(p.Subject)||ids[p.Subject]||p.Avatar<0||p.Avatar>25||p.Balance<0||p.Balance>9000000000000||p.Stake<0||p.Stake>p.Balance||p.Stake%100!=0||p.Stake==0&&p.Selection!=""||p.Stake>0&&(s.Phase!="OPEN"||p.Selection!="PLAYER"&&p.Selection!="BANKER"&&p.Selection!="TIE"){return false};ids[p.Subject]=true}
 cards:=map[bacCard]bool{};for _,c:=range s.Shoe{if c.Copy<0||c.Copy>7||bacValue(c)<0||c.Suit!="C"&&c.Suit!="D"&&c.Suit!="H"&&c.Suit!="S"||cards[c]{return false};cards[c]=true}
 return true
}

func bacRemoveInvite(ids []string,id string)[]string{out:=[]string{};for _,x:=range ids{if x!=id{out=append(out,x)}};return out}

func bacCommitView(ctx context.Context,tx *sql.Tx,s *bacState,viewer string,now int64)(map[string]any,error){
 v:=bacView(s,viewer,now);for _,seat:=range v["seats"].([]map[string]any){var name string;if e:=tx.QueryRowContext(ctx,"SELECT display_name FROM bg_account_social.members WHERE subject=$1",seat["subject"]).Scan(&name);e!=nil{return nil,e};seat["displayName"]=name};return v,tx.Commit()
}
