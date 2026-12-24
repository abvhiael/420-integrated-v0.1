package shutterbud
import(
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "strconv"
 "strings"
 "time"
 livestream "github.com/420integrated/420-integrated/media/livestream"
)
const livePath="/api/v1/live"
var liveReaders=make(chan struct{},24)
var liveCalls=make(chan struct{},32)
type liveRoom struct{
 ID,Host,Ref,Controller,Title,Audience,State string
 Recording,Scoring bool
 Tip string
 Next,Total,Peak int
 Deadline time.Time
}
const liveCols="id::text,host,stream_ref,controller,title,audience,state,recording,scoring_consent,COALESCE(tip_offer::text,''),next_seq,total_ms,peak,deadline"
func liveGet(ctx context.Context,db canonicalDB,id string)(liveRoom,error){
 var r liveRoom;e:=db.QueryRowContext(ctx,"SELECT "+liveCols+" FROM shutterbud.live_rooms WHERE id=$1",id).Scan(&r.ID,&r.Host,&r.Ref,&r.Controller,&r.Title,&r.Audience,&r.State,&r.Recording,&r.Scoring,&r.Tip,&r.Next,&r.Total,&r.Peak,&r.Deadline);return r,e
}
func liveReady(ctx context.Context,db *sql.DB)error{
 for _,t:=range []string{"live_rooms","live_viewers","live_roles","live_chat","live_segments","live_reports","live_audit","live_reviews"}{
  var read,insert,update,del,trunc bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'UPDATE'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+t).Scan(&read,&insert,&update,&del,&trunc)
  if e!=nil{return e};if !read||trunc||(t=="live_reviews"&&(insert||update||del))||(t!="live_reviews"&&!insert){return ErrInvalid}
 }
 for table,cols:=range map[string][]string{"live_rooms":{"id","host","stream_ref","controller","title","audience","recording","scoring_consent","tip_offer","created_at","deadline"},"live_segments":{"room","seq","source_hash","digest","bytes","duration_ms"},"live_chat":{"room","id","actor","message"},"live_reports":{"room","actor","reason"},"live_audit":{"room","actor","action","object"},"live_roles":{"room","subject"},"live_viewers":{"room","subject"}}{
  for _,col:=range cols{var ok bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+table,col).Scan(&ok);e!=nil{return e};if ok{return ErrInvalid}}
 };return nil
}
func liveVisible(ctx context.Context,db canonicalDB,id,actor string)error{
 var ok bool;if e:=db.QueryRowContext(ctx,"SELECT shutterbud.live_visible($1,$2)",id,actor).Scan(&ok);e!=nil{return e};if !ok{return errMissing};return nil
}
func liveLease(ctx context.Context,db canonicalDB,id,actor string)error{
 var ok bool;if e:=db.QueryRowContext(ctx,"SELECT shutterbud.live_visible($1,$2) AND EXISTS(SELECT 1 FROM shutterbud.live_viewers WHERE room=$1 AND subject=$2 AND lease_until>clock_timestamp())",id,actor).Scan(&ok);e!=nil{return e};if !ok{return errDenied};return nil
}
func liveRole(ctx context.Context,db canonicalDB,r liveRoom,actor string)(string,error){
 if r.Host==actor{return "host",nil};var role string;e:=db.QueryRowContext(ctx,"SELECT COALESCE((SELECT role FROM shutterbud.live_roles WHERE room=$1 AND subject=$2),'member')",r.ID,actor).Scan(&role);return role,e
}
func liveToken(r *http.Request)string{v:=r.Header.Values("X-Media-Session");if len(v)!=1||len(v[0])>4096{return ""};return v[0]}
func(h *Handler) liveCreate(ctx context.Context,r *http.Request,actor string,in liveCommand)error{
 if !subjectRE.MatchString(in.Room)||!rewardHash.MatchString(in.Ref)||!studioText(in.Title,100,false)||!drEnum(in.Audience,"public","followers")||!in.Rights||(in.Scoring&&!in.Recording)||(in.Tip!=""&&!subjectRE.MatchString(in.Tip)){return ErrInvalid}
 wallet,e:=h.live.publisher(ctx,liveToken(r),actor,in.Ref,"");if e!=nil{return e}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 if e=execPub(ctx,tx,"UPDATE shutterbud.live_rooms SET state='expired',ended_at=clock_timestamp() WHERE state='live' AND (deadline<=clock_timestamp() OR heartbeat<=clock_timestamp()-interval '60 seconds')");e!=nil{return e}
 if existing,e:=liveGet(ctx,tx,in.Room);e==nil{if existing.Host==actor&&existing.Ref==in.Ref&&existing.Controller==wallet&&existing.Title==in.Title&&existing.Audience==in.Audience&&existing.Recording==in.Recording&&existing.Scoring==in.Scoring&&existing.Tip==in.Tip&&existing.State=="live"{return tx.Commit()};return errConflict}else if e!=sql.ErrNoRows{return e}
 var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_rooms WHERE state='live'").Scan(&n);e!=nil{return e};if n>=h.live.MaxRooms{return errDenied}
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_rooms WHERE NOT purged").Scan(&n);e!=nil{return e};if n>=32{return errDenied}
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_rooms").Scan(&n);e!=nil{return e};if n>=10000{return errDenied}
 if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.live_rooms WHERE host=$1",actor,200);e!=nil{return e}
 var tip any;if in.Tip!=""{if h.commerce==nil{return errDenied};var ok bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.studio_offers o JOIN shutterbud.studio_business b ON b.subject=o.creator WHERE o.id=$1 AND o.creator=$2 AND o.kind='tip' AND o.enabled AND b.enabled)",in.Tip,actor).Scan(&ok);if e!=nil||!ok{return errDenied};tip=in.Tip}
 if e=execPub(ctx,tx,"INSERT INTO shutterbud.live_rooms(id,host,stream_ref,controller,title,audience,recording,scoring_consent,tip_offer) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)",in.Room,actor,in.Ref,wallet,in.Title,in.Audience,in.Recording,in.Scoring,tip);e!=nil{return e};return tx.Commit()
}
type liveCommand struct{
 Action,Room,Ref,Title,Audience,Tip,Handle,Message,Reason string
 Rights,Recording,Scoring bool
 ChatID int64
}
func(h *Handler) liveCommand(ctx context.Context,req *http.Request,actor string,in liveCommand)error{
 if !subjectRE.MatchString(in.Room){return ErrInvalid}
 if in.Action=="start"{return h.liveCreate(ctx,req,actor,in)}
 before,e:=liveGet(ctx,h.db,in.Room);if e!=nil{return e}
 // Emergency termination and normal end remain available on authority outage.
 local:=drEnum(in.Action,"end","terminate","report","leave","mute","ban","unmute","unban","hide-chat","moderator","remove-moderator")
 if !local{if in.Action=="heartbeat"{if before.Host!=actor{return errDenied};if _,e=h.live.publisher(ctx,liveToken(req),actor,before.Ref,before.Controller);e!=nil{return e}}else if e=h.live.canonical(ctx,before.Ref,before.Controller,before.State=="live");e!=nil{return e}}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback();if e=active(ctx,tx,actor);e!=nil{return e}
 r,e:=liveGet(ctx,tx,in.Room);if e!=nil{return e};role,e:=liveRole(ctx,tx,r,actor);if e!=nil{return e};mod:=role=="host"||role=="moderator"
 switch in.Action{
 case "heartbeat":
  if role!="host"||r.State!="live"{return errDenied}
  e=changedPub(ctx,tx,"UPDATE shutterbud.live_rooms SET heartbeat=clock_timestamp() WHERE id=$1 AND state='live' AND deadline>clock_timestamp() AND heartbeat>clock_timestamp()-interval '60 seconds'",r.ID)
 case "join":
  if e=liveVisible(ctx,tx,r.ID,actor);e!=nil{return e}
  var existing bool;var n int
  if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.live_viewers WHERE room=$1 AND subject=$2 AND lease_until>clock_timestamp())",r.ID,actor).Scan(&existing);e!=nil{return e}
  if !existing{
   if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_viewers WHERE room=$1 AND lease_until>clock_timestamp() AND shutterbud.live_visible(room,subject)",r.ID).Scan(&n);e!=nil{return e};if n>=h.live.MaxAudience{return errConflict}
   if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_viewers WHERE subject=$1 AND lease_until>clock_timestamp() AND room<>$2",actor,r.ID).Scan(&n);e!=nil{return e};if n>=3{return errDenied}
   if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_viewers WHERE room=$1",r.ID).Scan(&n);e!=nil{return e};if n>=500{return errDenied}
  }
  e=execPub(ctx,tx,"INSERT INTO shutterbud.live_viewers(room,subject,lease_until) VALUES($1,$2,clock_timestamp()+interval '15 seconds') ON CONFLICT(room,subject) DO UPDATE SET lease_until=EXCLUDED.lease_until,last_seen=clock_timestamp()",r.ID,actor);if e!=nil{return e}
  e=execPub(ctx,tx,"UPDATE shutterbud.live_rooms SET peak=GREATEST(peak,(SELECT count(*) FROM shutterbud.live_viewers WHERE room=$1 AND subject<>$2 AND lease_until>clock_timestamp() AND shutterbud.live_visible(room,subject))) WHERE id=$1 AND state='live'",r.ID,r.Host)
 case "leave":
  e=execPub(ctx,tx,"UPDATE shutterbud.live_viewers SET lease_until=clock_timestamp() WHERE room=$1 AND subject=$2",r.ID,actor)
 case "chat":
  if r.State!="live"||role=="muted"||!studioText(in.Message,500,false){return errDenied};if e=liveLease(ctx,tx,r.ID,actor);e!=nil{return e}
  var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_chat WHERE room=$1",r.ID).Scan(&n);e!=nil{return e};if n>=2000{return errDenied}
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.live_chat WHERE actor=$1 AND room=$2 AND created_at>clock_timestamp()-interval '10 seconds'",actor,3,r.ID);e!=nil{return e}
  e=execPub(ctx,tx,"INSERT INTO shutterbud.live_chat(room,actor,message) VALUES($1,$2,$3)",r.ID,actor,in.Message)
 case "report":
  if !drEnum(in.Reason,"harassment","unsafe","rights","spam","other"){return ErrInvalid}
  if e=liveVisible(ctx,tx,r.ID,actor);e!=nil{return e};if r.Host==actor{return errDenied}
  e=execPub(ctx,tx,"INSERT INTO shutterbud.live_reports(room,actor,reason) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",r.ID,actor,in.Reason)
 case "end","terminate":
  if !mod||in.Action=="end"&&role!="host"||r.State!="live"&&!(in.Action=="terminate"&&r.State=="ended"){return errDenied};if role!="host"{if e=liveVisible(ctx,tx,r.ID,actor);e!=nil{return e}}
  state:="ended";if in.Action=="terminate"{state="terminated"}
  if e=changedPub(ctx,tx,"UPDATE shutterbud.live_rooms SET state=$2,ended_at=clock_timestamp() WHERE id=$1",r.ID,state);e!=nil{return e};e=execPub(ctx,tx,"UPDATE shutterbud.live_viewers SET lease_until=clock_timestamp() WHERE room=$1",r.ID)
 case "moderator","remove-moderator","mute","unmute","ban","unban":
  if !mod||r.State!="live"||!handleRE.MatchString(in.Handle)||(in.Action=="moderator"||in.Action=="remove-moderator")&&role!="host"{return errDenied};if e=liveVisible(ctx,tx,r.ID,actor);e!=nil{return e}
  var target string;if e=tx.QueryRowContext(ctx,"SELECT subject FROM shutterbud.profiles WHERE handle=$1 AND status='active'",in.Handle).Scan(&target);e!=nil{return e};if target==r.Host||target==actor{return errDenied}
  old,e:=liveRole(ctx,tx,r,target);if e!=nil{return e};if old=="moderator"&&role!="host"{return errDenied}
  var next string;switch in.Action{case "moderator":if old!="member"{return errDenied};if e=liveLease(ctx,tx,r.ID,target);e!=nil{return e};next="moderator";case "remove-moderator":if old!="moderator"{return errDenied};next="member";case "mute":if old!="member"{return errDenied};next="muted";case "unmute":if old!="muted"{return errDenied};next="member";case "ban":next="banned";case "unban":if old!="banned"{return errDenied};next="member"}
  var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_roles WHERE room=$1",r.ID).Scan(&n);e!=nil{return e};if n>=500{return errDenied}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.live_roles(room,subject,role) VALUES($1,$2,$3) ON CONFLICT(room,subject) DO UPDATE SET role=EXCLUDED.role",r.ID,target,next);e!=nil{return e};if next=="banned"{e=execPub(ctx,tx,"UPDATE shutterbud.live_viewers SET lease_until=clock_timestamp() WHERE room=$1 AND subject=$2",r.ID,target)}
 case "hide-chat":
  if !mod||in.ChatID<1{return errDenied};if e=liveVisible(ctx,tx,r.ID,actor);e!=nil{return e};e=changedPub(ctx,tx,"UPDATE shutterbud.live_chat SET hidden=true WHERE room=$1 AND id=$2 AND NOT hidden",r.ID,in.ChatID)
 default:return ErrInvalid
 }
 if e!=nil{return e}
 if drEnum(in.Action,"end","terminate","moderator","remove-moderator","mute","unmute","ban","unban","hide-chat"){var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.live_audit WHERE room=$1",r.ID).Scan(&n);e!=nil{return e};if n>=2000&&in.Action!="end"&&in.Action!="terminate"{return errDenied};object:=in.Handle;if in.ChatID>0{object=strconv.FormatInt(in.ChatID,10)};if e=execPub(ctx,tx,"INSERT INTO shutterbud.live_audit(room,actor,action,object) VALUES($1,$2,$3,$4)",r.ID,actor,in.Action,object);e!=nil{return e}}
 return tx.Commit()
}
func(h *Handler) liveUpload(w http.ResponseWriter,req *http.Request,ctx context.Context,actor,id string,seq int){
 if seq<1||seq>livestream.SegmentMaxCount||req.Header.Get("Content-Type")!="video/webm"||req.Header.Get("Content-Encoding")!=""{deny(w,400);return}
 r,e:=liveGet(ctx,h.db,id);if e!=nil{pubError(w,e);return};if r.Host!=actor||r.State!="live"||liveVisible(ctx,h.db,id,actor)!=nil{deny(w,403);return}
 if _,e=h.live.publisher(ctx,liveToken(req),actor,r.Ref,r.Controller);e!=nil{deny(w,403);return}
 select{case decoderSlots<-struct{}{}:defer func(){<-decoderSlots}();default:deny(w,503);return}
 if req.ContentLength>livestream.SegmentMaxBytes{deny(w,413);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,req.Body,livestream.SegmentMaxBytes));if e!=nil||len(raw)==0{deny(w,400);return};source:=livestream.SegmentDigest(raw)
 if seq<r.Next{var old string;e=h.db.QueryRowContext(ctx,"SELECT source_hash FROM shutterbud.live_segments WHERE room=$1 AND seq=$2",id,seq).Scan(&old);if e!=nil||old!=source{deny(w,409);return};reply(w,200,map[string]int{"next":r.Next});return}
 if seq!=r.Next{deny(w,409);return}
 if e=h.live.scanner.scan(ctx,raw);e!=nil{deny(w,403);return}
 data,duration,e:=liveNormalize(ctx,raw);if e!=nil{deny(w,400);return};if e=h.live.scanner.scan(ctx,data);e!=nil{deny(w,403);return}
 if _,e=h.live.publisher(ctx,liveToken(req),actor,r.Ref,r.Controller);e!=nil{deny(w,403);return}
 digest:=livestream.SegmentDigest(data)
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 r,e=liveGet(ctx,tx,id);if e!=nil||r.Host!=actor||r.State!="live"||liveVisible(ctx,tx,id,actor)!=nil{deny(w,403);return}
 if r.Next!=seq{deny(w,409);return};if r.Total+duration>1200000{deny(w,409);return}
 // Any spool entry without a corresponding committed journal row is an
 // interrupted write. Remove it under the same serialized lock, then retry.
 if e=h.live.spool.Remove(id,seq);e!=nil{deny(w,503);return};if e=h.live.spool.Put(id,seq,data);e!=nil{deny(w,503);return}
 if e=execPub(ctx,tx,"INSERT INTO shutterbud.live_segments(room,seq,source_hash,digest,bytes,duration_ms) VALUES($1,$2,$3,$4,$5,$6)",id,seq,source,digest,len(data),duration);e!=nil{dbError(w,e);return}
 if e=changedPub(ctx,tx,"UPDATE shutterbud.live_rooms SET next_seq=next_seq+1,total_ms=total_ms+$2,heartbeat=clock_timestamp() WHERE id=$1 AND next_seq=$3 AND state='live'",id,duration,seq);e!=nil{pubError(w,e);return}
 if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]int{"next":seq+1})
}
func(h *Handler) liveRead(w http.ResponseWriter,req *http.Request,ctx context.Context,actor,id string,seq int){
 if seq<1||seq>120{deny(w,404);return};select{case liveReaders<-struct{}{}:defer func(){<-liveReaders}();default:deny(w,503);return}
 r,e:=liveGet(ctx,h.db,id);if e!=nil{pubError(w,e);return};if e=liveLease(ctx,h.db,id,actor);e!=nil{pubError(w,e);return}
 if h.live.canonical(ctx,r.Ref,r.Controller,r.State=="live")!=nil{deny(w,403);return}
 var digest string;e=h.db.QueryRowContext(ctx,"SELECT digest FROM shutterbud.live_segments WHERE room=$1 AND seq=$2",id,seq).Scan(&digest);if e!=nil{dbError(w,e);return}
 data,e:=h.live.spool.Read(id,seq,digest);if e!=nil{deny(w,503);return};if e=liveLease(ctx,h.db,id,actor);e!=nil{pubError(w,e);return}
 w.Header().Set("Content-Type","video/webm");w.Header().Set("Cross-Origin-Resource-Policy","same-origin");http.ServeContent(w,req,"",time.Time{},bytes.NewReader(data))
}
func(h *Handler) liveDetail(w http.ResponseWriter,ctx context.Context,actor,id string){
 r,e:=liveGet(ctx,h.db,id);if e!=nil{pubError(w,e);return};role,e:=liveRole(ctx,h.db,r,actor);if e!=nil{dbError(w,e);return}
 if e=liveVisible(ctx,h.db,id,actor);e!=nil{if role=="host"{reply(w,200,map[string]any{"id":id,"role":role,"state":r.State,"available":false,"next":r.Next});return};pubError(w,e);return}
 if h.live.canonical(ctx,r.Ref,r.Controller,r.State=="live")!=nil{if role=="host"||role=="moderator"{reply(w,200,map[string]any{"id":id,"role":role,"state":r.State,"available":false,"next":r.Next});return};deny(w,403);return}
 var online,unique int
 e=h.db.QueryRowContext(ctx,"SELECT count(*) FILTER(WHERE lease_until>clock_timestamp() AND shutterbud.live_visible(room,subject)),count(*) FROM shutterbud.live_viewers WHERE room=$1 AND subject<>$2",id,r.Host).Scan(&online,&unique);if e!=nil{dbError(w,e);return}
 out:=map[string]any{"id":id,"title":r.Title,"state":r.State,"role":role,"available":true,"next":r.Next,"recording":r.Recording,"tip":r.Tip,"online":online,"peak":r.Peak,"durationMs":r.Total}
 if role=="host"{out["distinctViewers"]=unique}
 if liveLease(ctx,h.db,id,actor)==nil{
  var chat json.RawMessage;e=h.db.QueryRowContext(ctx,`SELECT COALESCE(jsonb_agg(x ORDER BY id),'[]'::jsonb) FROM (SELECT c.id,jsonb_build_object('id',c.id,'handle',p.handle,'message',c.message) x FROM shutterbud.live_chat c JOIN shutterbud.profiles p ON p.subject=c.actor WHERE c.room=$1 AND NOT c.hidden AND NOT shutterbud.safety_hidden('account',c.actor) AND p.status='active' AND NOT shutterbud.blocked(c.actor,$2) ORDER BY c.id DESC LIMIT 100) t`,id,actor).Scan(&chat);if e!=nil{dbError(w,e);return};out["chat"]=chat
 }
 if role=="host"||role=="moderator"{
  var reports json.RawMessage;e=h.db.QueryRowContext(ctx,"SELECT COALESCE(jsonb_agg(jsonb_build_object('reason',reason,'count',n)),'[]'::jsonb) FROM (SELECT reason,count(*) n FROM shutterbud.live_reports WHERE room=$1 GROUP BY reason) q",id).Scan(&reports);if e!=nil{dbError(w,e);return};out["reports"]=reports
 }
 // Approval is independent and bound to the exact ordered recording manifest.
 // No wallet balance, payout, or independently invented contribution award.
 if role=="host"&&r.State=="ended"&&r.Recording&&r.Scoring&&r.Next>1{
  var score int;var digest,policy string
  if e=h.db.QueryRowContext(ctx,"SELECT score,recording_hash,policy_hash FROM shutterbud.live_reviews WHERE room=$1 AND approved",id).Scan(&score,&digest,&policy);e==nil&&policy==h.live.ScorePolicy{
   if actual,e:=h.liveManifest(ctx,id);e==nil&&actual==digest{out["approvedScore"]=score;out["scorePolicy"]=policy}
  }
  if actual,e:=h.liveManifest(ctx,id);e==nil{out["recordingHash"]=actual}
 }
 reply(w,200,out)
}
func(h *Handler) liveManifest(ctx context.Context,id string)(string,error){
 rows,e:=h.db.QueryContext(ctx,"SELECT seq,digest,duration_ms FROM shutterbud.live_segments WHERE room=$1 ORDER BY seq",id);if e!=nil{return "",e};defer rows.Close();hash:=sha256.New();fmt.Fprintf(hash,"420/SHUTTERBUD/LIVE_RECORDING/V1\n%s\n",id)
 for rows.Next(){var seq,duration int;var digest string;if e=rows.Scan(&seq,&digest,&duration);e!=nil{return "",e};fmt.Fprintf(hash,"%d:%s:%d\n",seq,digest,duration)};if e=rows.Err();e!=nil{return "",e};return hex.EncodeToString(hash.Sum(nil)),nil
}
func(h *Handler) serveLive(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string){
 if r.URL.RawQuery!=""{deny(w,400);return};if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return}
 path:=strings.TrimPrefix(r.URL.Path,livePath)
 if path==""&&r.Method=="GET"{
  if h.live==nil{reply(w,200,map[string]any{"available":false,"rooms":[]any{}});return}
  var rooms json.RawMessage;e:=h.db.QueryRowContext(ctx,`SELECT COALESCE(jsonb_agg(v),'[]'::jsonb) FROM(SELECT jsonb_build_object('id',r.id,'title',r.title,'host',p.handle,'state',r.state,'owned',r.host=$1) v FROM shutterbud.live_rooms r JOIN shutterbud.profiles p ON p.subject=r.host WHERE shutterbud.live_visible(r.id,$1) OR (r.host=$1 AND r.state='live') ORDER BY r.created_at DESC LIMIT 32) x`,actor).Scan(&rooms);if e!=nil{dbError(w,e);return};reply(w,200,map[string]any{"available":true,"rooms":rooms,"maxAudience":h.live.MaxAudience});return
 }
 if h.live==nil{deny(w,503);return}
 select{case liveCalls<-struct{}{}:defer func(){<-liveCalls}();default:deny(w,503);return}
 if path=="/commands"&&r.Method=="POST"{var in liveCommand;if !strict(w,r,&in){deny(w,400);return};if e:=h.liveCommand(ctx,r,actor,in);e!=nil{pubError(w,e);return};reply(w,200,map[string]bool{"updated":true});return}
 if path=="/tip"&&r.Method=="POST"{var in struct{Room string};if !strict(w,r,&in)||!subjectRE.MatchString(in.Room){deny(w,400);return};room,e:=liveGet(ctx,h.db,in.Room);if e!=nil||room.State!="live"||room.Tip==""||room.Host==actor||h.commerce==nil||liveLease(ctx,h.db,room.ID,actor)!=nil||h.live.canonical(ctx,room.Ref,room.Controller,true)!=nil{deny(w,403);return};order,e:=h.createStudioOrder(ctx,actor,room.Tip);if e!=nil{pubError(w,e);return};reply(w,200,map[string]any{"order":order.ID,"amountKief":order.Amount,"state":"awaiting-invoice"});return}
 parts:=strings.Split(strings.TrimPrefix(path,"/"),"/");if len(parts)<1||!subjectRE.MatchString(parts[0]){deny(w,404);return}
 if len(parts)==1&&r.Method=="GET"{h.liveDetail(w,ctx,actor,parts[0]);return}
 if len(parts)==3&&parts[1]=="segments"{seq,e:=strconv.Atoi(parts[2]);if e!=nil||strconv.Itoa(seq)!=parts[2]{deny(w,400);return};if r.Method=="PUT"{h.liveUpload(w,r,ctx,actor,parts[0],seq);return};if r.Method=="GET"||r.Method=="HEAD"{h.liveRead(w,r,ctx,actor,parts[0],seq);return}}
 deny(w,405)
}
func liveLifecycle(ctx context.Context,tx *sql.Tx,actor string)error{
 if e:=execPub(ctx,tx,"UPDATE shutterbud.live_rooms SET state='terminated',ended_at=clock_timestamp() WHERE host=$1 AND state IN ('live','ended')",actor);e!=nil{return e};return execPub(ctx,tx,"UPDATE shutterbud.live_viewers SET lease_until=clock_timestamp() WHERE subject=$1",actor)
}
// Expiration revokes access even if the host never returns. Spool deletion is
// idempotent; journal rows and tombstone identity remain for audit.
func(h *Handler) RunLiveRetention(ctx context.Context)error{
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 if e=execPub(ctx,tx,"UPDATE shutterbud.live_rooms SET state='expired',ended_at=clock_timestamp() WHERE state='live' AND (deadline<=clock_timestamp() OR heartbeat<=clock_timestamp()-interval '60 seconds')");e!=nil{return e}
 if e=execPub(ctx,tx,"UPDATE shutterbud.live_rooms SET state='expired',ended_at=clock_timestamp() WHERE state='ended' AND ended_at<=clock_timestamp()-interval '7 days'");e!=nil{return e}
 if h.live!=nil{
  rows,e:=tx.QueryContext(ctx,"SELECT id::text,next_seq FROM shutterbud.live_rooms WHERE NOT purged AND (state IN ('terminated','expired') OR (state='ended' AND NOT recording))");if e!=nil{return e};type item struct{id string;next int};var items []item;for rows.Next(){var v item;if e=rows.Scan(&v.id,&v.next);e!=nil{rows.Close();return e};items=append(items,v)};e=rows.Err();rows.Close();if e!=nil{return e}
  for _,v:=range items{for i:=1;i<=v.next&&i<=120;i++{if e=h.live.spool.Remove(v.id,i);e!=nil{return e}};if e=execPub(ctx,tx,"UPDATE shutterbud.live_rooms SET purged=true WHERE id=$1",v.id);e!=nil{return e}}
 }
 return tx.Commit()
}
