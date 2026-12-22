package smokesignals

import (
 "context"
 "database/sql"
 _ "embed"
 "errors"
 "net/http"
 "strings"
 "time"
 "github.com/lib/pq"
)
//go:embed notifications.sql
var notificationSchema string
var noticeKinds=[]string{"follow","mention","like","reply","repost","quote"}
func noticeKind(k string)bool{for _,v:=range noticeKinds{if k==v{return true}};return false}
func noticeChannel(c string)bool{return c=="in_app"||c=="email"||c=="push"}
type NotificationPreference struct{Kind string `json:"kind"`;Channel string `json:"channel"`;Enabled bool `json:"enabled"`}
type Notification struct{ID string `json:"id"`;Kind string `json:"kind"`;Handle string `json:"handle"`;URL string `json:"url"`;CreatedAt time.Time `json:"createdAt"`;Read bool `json:"read"`}
func NotificationsReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"notification_events","notification_preferences","notification_reads","notification_delivery"}{
 var read,ins,del,upd,trunc bool
 e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_any_column_privilege(current_user,$1,'UPDATE'),has_table_privilege(current_user,$1,'TRUNCATE')","smoke_signals."+table).Scan(&read,&ins,&del,&upd,&trunc)
 if e!=nil{return e};if !read||!ins||trunc||del!=(table=="notification_preferences")||upd!=(table=="notification_delivery"){return ErrSignalForbidden}
 }
 for _,col:=range []string{"event_id","channel","status","attempts","next_attempt"}{var ok bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,'smoke_signals.notification_delivery',$1,'UPDATE')",col).Scan(&ok);e!=nil{return e};if ok!=(col=="status"||col=="attempts"||col=="next_attempt"){return ErrSignalForbidden}}
 return nil
}
func enqueuePublicationNotices(ctx context.Context,tx *sql.Tx,id string)error{
 var actor,parent,quote string;var parts []string
 if e:=tx.QueryRowContext(ctx,"SELECT author,COALESCE(parent_id::text,''),COALESCE(quote_id::text,''),parts FROM smoke_signals.publications WHERE id=$1 AND state='published'",id).Scan(&actor,&parent,&quote,pq.Array(&parts));e!=nil{return e}
 for _,edge:=range []struct{id,kind string}{{parent,"reply"},{quote,"quote"}}{if edge.id!=""{if _,e:=tx.ExecContext(ctx,"SELECT smoke_signals.enqueue_notice($1,author,$2,$3) FROM smoke_signals.publications WHERE id=$4",actor,edge.kind,id,edge.id);e!=nil{return e}}}
 seen:=map[string]bool{};for _,part:=range parts{_,mentions,_:=signalTokens(part);for _,h:=range mentions{if seen[h]{continue};if len(seen)>=20{return nil};seen[h]=true
 if _,e:=tx.ExecContext(ctx,"SELECT smoke_signals.enqueue_notice($1,subject,'mention',$2) FROM smoke_signals.profiles WHERE handle=$3",actor,id,h);e!=nil{return e}
 }}
 return nil
}
func activeNoticeSubject(ctx context.Context,db *sql.DB,subject string)error{
 if !subjectRE.MatchString(subject){return ErrSignalForbidden};var active bool
 if e:=db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=$1 AND status='active')",subject).Scan(&active);e!=nil{return e};if !active{return ErrSignalForbidden};return nil
}
func setNotificationPreference(ctx context.Context,db *sql.DB,subject string,p NotificationPreference)error{
 if !noticeKind(p.Kind)||!noticeChannel(p.Channel){return ErrSignalInput}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return e};status,e:=lockAuthor(ctx,tx,subject);if e!=nil{return e};if status!="active"{return ErrSignalForbidden}
 if p.Enabled{_,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.notification_preferences(recipient,kind,channel) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",subject,p.Kind,p.Channel)}else{_,e=tx.ExecContext(ctx,"DELETE FROM smoke_signals.notification_preferences WHERE recipient=$1 AND kind=$2 AND channel=$3",subject,p.Kind,p.Channel)
 if e==nil&&p.Channel!="in_app"{_,e=tx.ExecContext(ctx,"UPDATE smoke_signals.notification_delivery d SET status='suppressed' FROM smoke_signals.notification_events n WHERE n.id=d.event_id AND n.recipient=$1 AND n.kind=$2 AND d.channel=$3 AND d.status='pending'",subject,p.Kind,p.Channel)}}
 if e!=nil{return e};return tx.Commit()
}
func notificationPreferences(ctx context.Context,db *sql.DB,subject string)([]NotificationPreference,error){
 if e:=activeNoticeSubject(ctx,db,subject);e!=nil{return nil,e}
 rows,e:=db.QueryContext(ctx,"SELECT kind,channel FROM smoke_signals.notification_preferences WHERE recipient=$1",subject);if e!=nil{return nil,e};defer rows.Close();enabled:=map[string]bool{}
 for rows.Next(){var k,c string;if e=rows.Scan(&k,&c);e!=nil{return nil,e};enabled[k+":"+c]=true};if e=rows.Err();e!=nil{return nil,e}
 out:=[]NotificationPreference{};for _,k:=range noticeKinds{for _,c:=range []string{"in_app","email","push"}{out=append(out,NotificationPreference{k,c,enabled[k+":"+c]})}};return out,nil
}
const noticeVisible=`n.recipient=$1 AND EXISTS(SELECT 1 FROM smoke_signals.notification_preferences x WHERE x.recipient=n.recipient AND x.kind=n.kind AND x.channel='in_app') AND smoke_signals.notice_current(n.actor,n.recipient,n.kind,n.target)`
func hasMention(parts []string,handle string)bool{for _,p:=range parts{_,m,_:=signalTokens(p);for _,v:=range m{if v==handle{return true}}};return false}
func listNotifications(ctx context.Context,db *sql.DB,subject string)([]Notification,error){
 if e:=activeNoticeSubject(ctx,db,subject);e!=nil{return nil,e}
 rows,e:=db.QueryContext(ctx,`SELECT n.id::text,n.kind,a.handle,n.target::text,n.created_at,EXISTS(SELECT 1 FROM smoke_signals.notification_reads r WHERE r.event_id=n.id),COALESCE(p.parts,ARRAY[]::text[]),recipient.handle
 FROM smoke_signals.notification_events n JOIN smoke_signals.profiles a ON a.subject=n.actor JOIN smoke_signals.profiles recipient ON recipient.subject=n.recipient LEFT JOIN smoke_signals.publications p ON p.id=n.target WHERE `+noticeVisible+` ORDER BY n.created_at DESC,n.id LIMIT 100`,subject);if e!=nil{return nil,e};defer rows.Close();out:=[]Notification{}
 for rows.Next(){var n Notification;var target,handle string;var parts []string;if e=rows.Scan(&n.ID,&n.Kind,&n.Handle,&target,&n.CreatedAt,&n.Read,pq.Array(&parts),&handle);e!=nil{return nil,e};if n.Kind=="mention"&&!hasMention(parts,handle){continue}
 if n.Kind=="follow"{n.URL="account.html#/profile/"+n.Handle}else{n.URL="signals.html#/signal/"+target};out=append(out,n)};return out,rows.Err()
}
func markNotificationRead(ctx context.Context,db *sql.DB,subject,id string)error{
 if !uuidRE.MatchString(id){return ErrSignalInput}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return e};status,e:=lockAuthor(ctx,tx,subject);if e!=nil{return e};if status!="active"{return ErrSignalForbidden}
 var kind,handle string;var parts []string
 e=tx.QueryRowContext(ctx,`SELECT n.kind,r.handle,COALESCE(p.parts,ARRAY[]::text[]) FROM smoke_signals.notification_events n JOIN smoke_signals.profiles r ON r.subject=n.recipient LEFT JOIN smoke_signals.publications p ON p.id=n.target WHERE `+noticeVisible+" AND n.id=$2",subject,id).Scan(&kind,&handle,pq.Array(&parts))
 if e!=nil{return e};if kind=="mention"&&!hasMention(parts,handle){return sql.ErrNoRows}
 if _,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.notification_reads(event_id) VALUES($1) ON CONFLICT DO NOTHING",id);e!=nil{return e};return tx.Commit()
}
func(h *Handler) serveNotifications(w http.ResponseWriter,r *http.Request,path string){
 if r.URL.RawQuery!=""{deny(w,400);return};ctx:=r.Context();subject,e:=h.auth.Current(ctx,r);if e!=nil{deny(w,401);return}
 switch{
 case path=="notifications"&&r.Method=="GET":v,e:=listNotifications(ctx,h.db,subject);if e!=nil{signalError(w,e);return};reply(w,200,v)
 case path=="notifications/preferences"&&r.Method=="GET":v,e:=notificationPreferences(ctx,h.db,subject);if e!=nil{signalError(w,e);return};reply(w,200,v)
 case path=="notifications/preferences"&&r.Method=="PUT":var in struct{Kind string `json:"kind"`;Channel string `json:"channel"`;Enabled *bool `json:"enabled"`};if !strict(r,&in)||in.Enabled==nil{deny(w,400);return};e=setNotificationPreference(ctx,h.db,subject,NotificationPreference{in.Kind,in.Channel,*in.Enabled});if e!=nil{signalError(w,e);return};reply(w,200,map[string]bool{"applied":true})
 case strings.HasPrefix(path,"notifications/")&&strings.HasSuffix(path,"/read")&&r.Method=="POST":p:=strings.Split(path,"/");if len(p)!=3||r.ContentLength!=0{deny(w,400);return};e=markNotificationRead(ctx,h.db,subject,p[1]);if errors.Is(e,sql.ErrNoRows){deny(w,404);return};if e!=nil{signalError(w,e);return};reply(w,200,map[string]bool{"applied":true})
 default:deny(w,405)
 }
}
