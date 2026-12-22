//go:build ss04_integration

package smokesignals
import("context";"database/sql";"testing";"errors";"strings")
func TestSS08NotificationJournal(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);a,b,c:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 for _,kind:=range noticeKinds{if e:=setNotificationPreference(ctx,db,b,NotificationPreference{kind,"in_app",true});e!=nil{t.Fatal(e)}}
 if e:=setNotificationPreference(ctx,db,b,NotificationPreference{"like","push",true});e!=nil{t.Fatal(e)}
 ss05Apply(t,db,a,"follow",ss05Handle(b),"","")
 ss05Apply(t,db,a,"follow",ss05Handle(b),"","")
 parent:=ss04Publish(t,db,b,ss04Draft(t,db,b,"public","parent"))
 ss05Apply(t,db,a,"like","",parent.ID,"");ss05Apply(t,db,a,"like","",parent.ID,"")
 ss05Apply(t,db,a,"repost","",parent.ID,"")
 s:=ss04Command(t,db,a,SignalCommand{Action:"create",Audience:"public",Parts:[]string{"@"+ss05Handle(b)+" @"+ss05Handle(b)},ParentID:parent.ID,ParentPart:1});s=ss04Publish(t,db,a,s)
 q:=ss04Command(t,db,a,SignalCommand{Action:"create",Audience:"public",Parts:[]string{"quote"},QuoteID:parent.ID});q=ss04Publish(t,db,a,q)
 reopened:=ss04DB(t);got,e:=listNotifications(ctx,reopened,b);if e!=nil||len(got)!=6{t.Fatal("six kinds",got,e)}
 seen:=map[string]bool{};for _,n:=range got{seen[n.Kind]=true;if strings.Contains(n.URL,a)||strings.Contains(n.URL,b){t.Fatal("private identity leak")};if e=markNotificationRead(ctx,reopened,b,n.ID);e!=nil{t.Fatal(e)};if e=markNotificationRead(ctx,reopened,c,n.ID);!errors.Is(e,sql.ErrNoRows){t.Fatal("foreign read",e)}}
 if len(seen)!=6{t.Fatal(seen)}
 got,e=listNotifications(ctx,reopened,b);if e!=nil{t.Fatal(e)};for _,n:=range got{if !n.Read{t.Fatal("read not durable")}}
 var pending int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.notification_delivery d JOIN smoke_signals.notification_events n ON n.id=d.event_id WHERE n.recipient=$1 AND d.status='pending'",b).Scan(&pending);e!=nil||pending!=1{t.Fatal("outbox",pending,e)}
 if e=setNotificationPreference(ctx,db,b,NotificationPreference{"like","push",false});e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.notification_delivery d JOIN smoke_signals.notification_events n ON n.id=d.event_id WHERE n.recipient=$1 AND d.status='suppressed'",b).Scan(&pending);e!=nil||pending!=1{t.Fatal("consent cancellation",pending,e)}
 ss05Apply(t,db,b,"block",ss05Handle(a),"","")
 got,e=listNotifications(ctx,db,b);if e!=nil||len(got)!=0{t.Fatal("blocked notices",got,e)}
 if got,e=listNotifications(ctx,db,c);e!=nil||len(got)!=0{t.Fatal("foreign inbox",got,e)}
}
