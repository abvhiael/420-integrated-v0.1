//go:build ss04_integration

package smokesignals
import("bytes";"context";"encoding/json";"errors";"os";"testing";"time";"database/sql")

type ss18Fixture struct{Author,Recipient,Publication,Command,Schedule,Upload,MediaDraft,RewardSource,RewardEvidence string;Offset int}
func TestSS18PrepareRecovery(t *testing.T){
 path:=os.Getenv("SS18_FIXTURE");if path==""{t.Fatal("fixture path required")}
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 f:=ss18Fixture{Author:ss04Profile(t,db,true),Recipient:ss04Profile(t,db,true),Command:ss04ID(t)}
 if e:=setNotificationPreference(ctx,db,f.Recipient,NotificationPreference{"mention","in_app",true});e!=nil{t.Fatal(e)}
 if e:=setNotificationPreference(ctx,db,f.Recipient,NotificationPreference{"mention","push",true});e!=nil{t.Fatal(e)}
 draft:=ss04Draft(t,db,f.Author,"public","Durable original @"+ss05Handle(f.Recipient))
 p:=ss04Command(t,db,f.Author,SignalCommand{CommandID:f.Command,Action:"publish",ID:draft.ID,Revision:draft.Revision});f.Publication=p.ID
 if e:=setRewardConsent(ctx,db,f.Author,true);e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("UPDATE smoke_signals.publications SET published_at=clock_timestamp()-interval '2 days' WHERE id=$1",p.ID);e!=nil{t.Fatal(e)}
 reward,e:=prepareReward(ctx,db,f.Author,p.ID,bytes.Repeat([]byte{17},32));if e!=nil{t.Fatal(e)};f.RewardSource=reward.Source;f.RewardEvidence=reward.Evidence
 d:=ss04Draft(t,db,f.Author,"public","Scheduled after restart");future:=time.Now().Add(time.Hour)
 d=ss04Command(t,db,f.Author,SignalCommand{Action:"schedule",ID:d.ID,Revision:d.Revision,ScheduledAt:&future});f.Schedule=d.ID
 if _,e=db.Exec("UPDATE smoke_signals.publications SET scheduled_at=clock_timestamp()-interval '1 minute' WHERE id=$1",d.ID);e!=nil{t.Fatal(e)}
 media:=ss04Draft(t,db,f.Author,"private","Partial media fixture");f.MediaDraft=media.ID;f.Upload=ss04ID(t);raw:=ss07PNG(t);f.Offset=len(raw)/2
 if e=h.startUpload(ctx,f.Author,media.ID,UploadInput{ID:f.Upload,MIME:"image/png",Size:len(raw),SHA256:digestBytes(raw),Alt:"Recovery fixture"});e!=nil{t.Fatal(e)}
 if n,e:=h.uploadChunk(ctx,f.Author,f.Upload,0,raw[:f.Offset]);e!=nil||n!=f.Offset{t.Fatal(n,e)}
 // Force an interrupted publication transaction while its locks are held.
 // Cancel its context; PostgreSQL must release locks and not journal a command.
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};if e=socialLock(ctx,tx);e!=nil{t.Fatal(e)}
 interrupted:=ss04ID(t);blocked,cancel:=context.WithTimeout(ctx,100*time.Millisecond)
 _,e=h.ApplySignal(blocked,f.Author,SignalCommand{CommandID:interrupted,Action:"create",Audience:"public",Parts:[]string{"must not commit"}});cancel();_ =tx.Rollback()
 if e==nil{t.Fatal("interrupted command committed")};var n int
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publication_commands WHERE command_id=$1",interrupted).Scan(&n);e!=nil||n!=0{t.Fatal("partial journal",n,e)}
 b,e:=json.Marshal(f);if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,b,0600);e!=nil{t.Fatal(e)}
}
func TestSS18RecoverAfterRestart(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 raw,e:=os.ReadFile(os.Getenv("SS18_FIXTURE"));if e!=nil{t.Fatal(e)};var f ss18Fixture;if e=json.Unmarshal(raw,&f);e!=nil{t.Fatal(e)}
 db:=ss04DB(t);h:=&Handler{db:db}
 receipt,e:=h.mobileCommandReceipt(ctx,f.Author,f.Command);if e!=nil||!receipt.Applied||receipt.ID!=f.Publication||receipt.State!="published"{t.Fatal("receipt",receipt,e)}
 if _,e=h.mobileCommandReceipt(ctx,f.Recipient,f.Command);!errors.Is(e,sql.ErrNoRows){t.Fatal("foreign receipt",e)}
 p,e:=h.Signal(ctx,f.Author,f.Publication);if e!=nil{t.Fatal(e)}
 if _,e=h.ApplySignal(ctx,f.Author,SignalCommand{CommandID:f.Command,Action:"publish",ID:p.ID,Revision:p.Revision});!errors.Is(e,ErrSignalConflict){t.Fatal("replayed commit",e)}
 view,e:=h.richView(ctx,f.Author,f.MediaDraft);if e!=nil||len(view.Attachments)!=1||view.Attachments[0].Offset!=f.Offset{t.Fatal("durable chunk offset",view,e)}
 image:=ss07PNG(t);if n,e:=h.uploadChunk(ctx,f.Author,f.Upload,f.Offset,image[f.Offset:]);e!=nil||n!=len(image){t.Fatal("resume",n,e)}
 if e=h.finishUpload(ctx,f.Author,f.Upload);e!=nil{t.Fatal(e)}
 if e=h.finishUpload(ctx,f.Author,f.Upload);e!=nil{t.Fatal("idempotent finish",e)}
 n,e:=RunScheduled(ctx,db,50);if e!=nil||n!=1{t.Fatal("scheduled recovery",n,e)}
 if n,e=RunScheduled(ctx,db,50);e!=nil||n!=0{t.Fatal("duplicate schedule",n,e)}
 s,e:=h.Signal(ctx,"",f.Schedule);if e!=nil||s.State!="published"{t.Fatal("scheduled projection",e)}
 notices,e:=listNotifications(ctx,db,f.Recipient);if e!=nil||len(notices)!=1||notices[0].Kind!="mention"{t.Fatal("durable notification",notices,e)}
 if e=markNotificationRead(ctx,db,f.Recipient,notices[0].ID);e!=nil{t.Fatal(e)}
 var pending int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.notification_delivery d JOIN smoke_signals.notification_events n ON n.id=d.event_id WHERE n.recipient=$1 AND d.status='pending'",f.Recipient).Scan(&pending);e!=nil||pending!=1{t.Fatal("durable outbox",pending,e)}
 reward,e:=prepareReward(ctx,db,f.Author,f.Publication,bytes.Repeat([]byte{17},32));if e!=nil||reward.Source!=f.RewardSource||reward.Evidence!=f.RewardEvidence{t.Fatal("reward source changed across recovery",e)}
 for _,index:=range []string{"ss_feed_search_trgm","ss_feed_tags_gin","ss_publication_public"}{if _,e=db.ExecContext(ctx,"REINDEX INDEX smoke_signals."+index);e!=nil{t.Fatal(index,e)}}
 page,e:=h.feed(ctx,f.Recipient,FeedRequest{Mode:"search",Query:"durable original",Limit:50});if e!=nil||!containsFeed(page,f.Publication){t.Fatal("reindexed feed",e)}
 t.Log("SS18_RECOVERY receipts, rollback, schedule, media resume, inbox/outbox, reward source and reindexed projection verified")
}
