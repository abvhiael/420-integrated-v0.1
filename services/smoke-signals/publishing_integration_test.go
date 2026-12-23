//go:build ss04_integration

package smokesignals

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "os"
 "strings"
 "sync"
 "testing"
 "time"
 "github.com/lib/pq"
)
func ss04DB(t *testing.T)*sql.DB{
 t.Helper();dsn:=os.Getenv("ACCOUNT420_TEST_DSN");if dsn==""{t.Fatal("disposable PostgreSQL required")}
 db,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)};t.Cleanup(func(){db.Close()})
 var name string;if e=db.QueryRow("SELECT current_database()").Scan(&name);e!=nil||name!="account420_test"{t.Fatal("unsafe test database",e)}
 if e=Migrate(context.Background(),db);e!=nil{t.Fatal(e)}
 return db
}
func ss04ID(t *testing.T)string{t.Helper();v,e:=newSignalID();if e!=nil{t.Fatal(e)};return v}
func ss04Profile(t *testing.T,db *sql.DB,public bool)string{
 t.Helper();id:=ss04ID(t);handle:="ss_"+strings.ReplaceAll(id,"-","")[:20]
 if _,e:=db.Exec("INSERT INTO smoke_signals.profiles(subject,handle,display_name,public) VALUES($1,$2,$3,$4)",id,handle,handle,public);e!=nil{t.Fatal(e)};return id
}
func ss04Command(t *testing.T,db *sql.DB,author string,c SignalCommand)Signal{
 t.Helper();if c.CommandID==""{c.CommandID=ss04ID(t)}
 s,e:=applySignal(context.Background(),db,author,c);if e!=nil{t.Fatal(c.Action,e)};return s
}
func ss04Draft(t *testing.T,db *sql.DB,a,visibility string,parts ...string)Signal{
 return ss04Command(t,db,a,SignalCommand{Action:"create",Audience:visibility,Parts:parts})
}
func ss04Publish(t *testing.T,db *sql.DB,a string,s Signal)Signal{
 return ss04Command(t,db,a,SignalCommand{Action:"publish",ID:s.ID,Revision:s.Revision})
}
func ss04Visible(t *testing.T,h *Handler,viewer,id string,want bool){
 t.Helper();_,e:=h.Signal(context.Background(),viewer,id);if want&&e!=nil||!want&&!errors.Is(e,sql.ErrNoRows){t.Fatalf("visibility %s %t %v",id,want,e)}
}
func TestSS04PostgreSQLPublicationsAndVisibility(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 a,b,c:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 command:=SignalCommand{CommandID:ss04ID(t),Action:"create",Audience:"public",Parts:[]string{"Hello #日本語 @friend_1 https://example.org 🌿","Second part"}}
 draft:=ss04Command(t,db,a,command)
 if draft.State!="draft"||draft.Revision!=1||draft.PublishedAt!=nil||len(draft.Parts)!=2||draft.Parts[0].ID==draft.Parts[1].ID{t.Fatal("draft invariants",draft)}
 if _,e:=applySignal(ctx,db,a,command);!errors.Is(e,ErrSignalConflict){t.Fatal("duplicate create",e)}
 ss04Visible(t,h,"",draft.ID,false);ss04Visible(t,h,b,draft.ID,false);ss04Visible(t,h,a,draft.ID,true)
 // New service instance and connection read the committed draft.
 reopened:=ss04DB(t);recovered,e:=(&Handler{db:reopened}).Signal(ctx,a,draft.ID);if e!=nil||recovered.Parts[0].Text!=command.Parts[0]{t.Fatal("draft restart",e)}
 before:=time.Now().Add(-2*time.Second)
 published:=ss04Publish(t,db,a,draft)
 if published.PublishedAt==nil||published.PublishedAt.Before(before)||published.ID!=draft.ID||published.Parts[1].ID!=draft.Parts[1].ID{t.Fatal("server timestamp or stable identity")}
 ss04Visible(t,h,"",published.ID,true)
 for _,actor:=range []string{b,c}{if _,e=applySignal(ctx,db,actor,SignalCommand{CommandID:ss04ID(t),Action:"delete",ID:published.ID,Revision:published.Revision});!errors.Is(e,ErrSignalForbidden){t.Fatal("cross-author mutation",e)}}
 if _,e=applySignal(ctx,db,a,SignalCommand{CommandID:ss04ID(t),Action:"edit",ID:published.ID,Revision:1,Audience:"public",Parts:command.Parts});!errors.Is(e,ErrSignalConflict){t.Fatal("stale edit",e)}
 if _,e=applySignal(ctx,db,a,SignalCommand{CommandID:ss04ID(t),Action:"edit",ID:published.ID,Revision:published.Revision,Audience:"public",Parts:[]string{"remove part"}});!errors.Is(e,ErrSignalInput){t.Fatal("unstable published part identifiers",e)}
 edited:=ss04Command(t,db,a,SignalCommand{Action:"edit",ID:published.ID,Revision:published.Revision,Audience:"followers",Parts:[]string{"edited", "second"}})
 if edited.PublishedAt==nil||!edited.PublishedAt.Equal(*published.PublishedAt){t.Fatal("edit reset publication time")}
 ss04Visible(t,h,"",edited.ID,false);ss04Visible(t,h,b,edited.ID,false)
 if _,e=db.Exec("INSERT INTO smoke_signals.accepted_followers(author,follower) VALUES($1,$2)",a,b);e!=nil{t.Fatal(e)}
 ss04Visible(t,h,b,edited.ID,true);ss04Visible(t,h,c,edited.ID,false)
 reply:=ss04Draft(t,db,b,"public","a public nested reply")
 // A root draft cannot be reparented; create the real reply with bound part.
 reply=ss04Command(t,db,b,SignalCommand{Action:"create",Audience:"public",ParentID:edited.ID,ParentPart:2,Parts:[]string{"reply"}})
 reply=ss04Publish(t,db,b,reply)
 nested:=ss04Command(t,db,b,SignalCommand{Action:"create",Audience:"public",ParentID:reply.ID,ParentPart:1,Parts:[]string{"nested"}})
 nested=ss04Publish(t,db,b,nested)
 ss04Visible(t,h,"",reply.ID,false);ss04Visible(t,h,c,nested.ID,false);ss04Visible(t,h,b,nested.ID,true);ss04Visible(t,h,a,nested.ID,true)
 if _,e=applySignal(ctx,db,c,SignalCommand{CommandID:ss04ID(t),Action:"create",Audience:"public",ParentID:reply.ID,ParentPart:1,Parts:[]string{"not permitted"}});!errors.Is(e,ErrSignalForbidden){t.Fatal("reply bypass",e)}
 list,e:=h.listSignals(ctx,b,"replies",edited.ID,30,0);if e!=nil||len(list)!=1||list[0].ID!=reply.ID{t.Fatal("nested list",e)}
 if _,e=db.Exec("DELETE FROM smoke_signals.accepted_followers WHERE author=$1 AND follower=$2",a,b);e!=nil{t.Fatal(e)}
 ss04Visible(t,h,b,edited.ID,false);ss04Visible(t,h,c,reply.ID,false)
 // Owner can still recover their own reply without exposing parent content.
 ss04Visible(t,h,b,reply.ID,true)
 if _,e=h.signalHistory(ctx,b,edited.ID,30,0);!errors.Is(e,sql.ErrNoRows){t.Fatal("cross-author history",e)}
 hist,e:=h.signalHistory(ctx,a,edited.ID,30,0);if e!=nil||len(hist)!=3||hist[2].Parts[0]!=command.Parts[0]{t.Fatal("version history",e)}
 private:=ss04Command(t,db,a,SignalCommand{Action:"edit",ID:edited.ID,Revision:edited.Revision,Audience:"private",Parts:[]string{"private","second"}})
 ss04Visible(t,h,b,private.ID,false);ss04Visible(t,h,a,private.ID,true)
 deleted:=ss04Command(t,db,a,SignalCommand{Action:"delete",ID:private.ID,Revision:private.Revision})
 if deleted.State!="deleted"||len(deleted.Parts)!=0{t.Fatal("delete projection")}
 ss04Visible(t,h,a,deleted.ID,false);ss04Visible(t,h,"",deleted.ID,false);ss04Visible(t,h,c,nested.ID,false)
 var bodies int
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publication_versions WHERE publication_id=$1 AND parts IS NOT NULL",deleted.ID).Scan(&bodies);e!=nil||bodies!=0{t.Fatal("retained erased versions",bodies,e)}
 var events,commands int
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publication_events WHERE publication_id=$1",deleted.ID).Scan(&events);e!=nil||events!=5{t.Fatal("journal count",events,e)}
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publication_commands WHERE publication_id=$1",deleted.ID).Scan(&commands);e!=nil||commands!=5{t.Fatal("command count",commands,e)}
 all,e:=ReadDownstreamEvents(ctx,db,0,100);if e!=nil{t.Fatal(e)}
 var count int;var prev int64
 for _,v:=range all{if v.Sequence<=prev{t.Fatal("outbox ordering")};prev=v.Sequence;if v.PublicationID==deleted.ID{count++}}
 if count!=4{t.Fatal("draft event leaked or downstream event missing",count)}
 raw,_:=json.Marshal(all);if strings.Contains(string(raw),"Hello")||strings.Contains(string(raw),a){t.Fatal("outbox private content or subject leaked")}
}
func TestSS04SchedulingConcurrencyAndLifecycle(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};a,b:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 draft:=ss04Draft(t,db,a,"public","Scheduled signal")
 future:=time.Now().Add(time.Hour)
 scheduled:=ss04Command(t,db,a,SignalCommand{Action:"schedule",ID:draft.ID,Revision:draft.Revision,ScheduledAt:&future})
 if scheduled.State!="scheduled"||scheduled.PublishedAt!=nil||scheduled.ScheduledAt==nil{t.Fatal("schedule state")}
 ss04Visible(t,h,"",draft.ID,false)
 if _,e:=RunScheduled(ctx,db,100);e!=nil{t.Fatal(e)}
 s,e:=h.Signal(ctx,a,draft.ID);if e!=nil||s.State!="scheduled"{t.Fatal("premature scheduler",e)}
 // Move the due boundary in the disposable database, not the API/client clock.
 if _,e=db.Exec("UPDATE smoke_signals.publications SET scheduled_at=clock_timestamp()-interval '1 second' WHERE id=$1",draft.ID);e!=nil{t.Fatal(e)}
 var wg sync.WaitGroup
 for i:=0;i<4;i++{wg.Add(1);go func(){defer wg.Done();if _,e:=RunScheduled(ctx,db,100);e!=nil{t.Error(e)}}()};wg.Wait()
 s,e=h.Signal(ctx,"",draft.ID);if e!=nil||s.State!="published"||s.Revision!=3||s.ScheduledAt!=nil||s.PublishedAt==nil{t.Fatal("scheduled publication once",s,e)}
 var n int
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publication_events WHERE publication_id=$1 AND kind='published'",draft.ID).Scan(&n);e!=nil||n!=1{t.Fatal("duplicate scheduler event",n,e)}
 // Simultaneous edits with the same expected revision must have one winner.
 commands:=make(chan error,2);for i:=0;i<2;i++{cmd:=SignalCommand{CommandID:ss04ID(t),Action:"edit",ID:s.ID,Revision:s.Revision,Audience:"public",Parts:[]string{"revision"}};go func(){_,e:=applySignal(ctx,db,a,cmd);commands<-e}()}
 success,conflict:=0,0;for i:=0;i<2;i++{e:=<-commands;if e==nil{success++}else if errors.Is(e,ErrSignalConflict){conflict++}else{t.Fatal(e)}};if success!=1||conflict!=1{t.Fatal("edit race",success,conflict)}
 parent:=ss04Publish(t,db,b,ss04Draft(t,db,b,"public","parent"))
 child:=ss04Command(t,db,a,SignalCommand{Action:"create",Audience:"public",ParentID:parent.ID,ParentPart:1,Parts:[]string{"scheduled reply"}})
 child=ss04Command(t,db,a,SignalCommand{Action:"schedule",ID:child.ID,Revision:child.Revision,ScheduledAt:&future})
 _=ss04Command(t,db,b,SignalCommand{Action:"edit",ID:parent.ID,Revision:parent.Revision,Audience:"private",Parts:[]string{"parent"}})
 if _,e=db.Exec("UPDATE smoke_signals.publications SET scheduled_at=clock_timestamp()-interval '1 second' WHERE id=$1",child.ID);e!=nil{t.Fatal(e)}
 if _,e=RunScheduled(ctx,db,100);e!=nil{t.Fatal(e)}
 blocked,e:=h.Signal(ctx,a,child.ID);if e!=nil||blocked.State!="draft"||blocked.ScheduledAt!=nil{t.Fatal("blocked schedule recovery",blocked,e)}
 cancel:=ss04Draft(t,db,a,"private","cancel schedule")
 cancel=ss04Command(t,db,a,SignalCommand{Action:"schedule",ID:cancel.ID,Revision:cancel.Revision,ScheduledAt:&future})
 cancel=ss04Command(t,db,a,SignalCommand{Action:"unschedule",ID:cancel.ID,Revision:cancel.Revision})
 if cancel.State!="draft"||cancel.ScheduledAt!=nil{t.Fatal("cancel")}
 if _,e=db.Exec("UPDATE smoke_signals.profiles SET status='deactivated',public=false WHERE subject=$1",a);e!=nil{t.Fatal(e)}
 ss04Visible(t,h,"",draft.ID,false);ss04Visible(t,h,a,draft.ID,false)
 if _,e=applySignal(ctx,db,a,SignalCommand{CommandID:ss04ID(t),Action:"create",Audience:"public",Parts:[]string{"not active"}});!errors.Is(e,ErrSignalForbidden){t.Fatal("inactive write",e)}
 if _,e=db.Exec("UPDATE smoke_signals.profiles SET status='deleted',display_name='',bio='',website='',public=false,avatar=NULL,banner=NULL WHERE subject=$1",a);e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publications WHERE author=$1 AND state<>'deleted'",a).Scan(&n);e!=nil||n!=0{t.Fatal("profile content not scrubbed",e,n)}
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publication_versions v JOIN smoke_signals.publications p ON p.id=v.publication_id WHERE p.author=$1 AND v.parts IS NOT NULL",a).Scan(&n);e!=nil||n!=0{t.Fatal("profile history not scrubbed",e,n)}
}
func TestSS04RestrictedRuntimeGrants(t *testing.T){
 ctx:=context.Background();admin:=ss04DB(t)
 author:=ss04Profile(t,admin,true)
 role:="ss04_"+strings.ReplaceAll(ss04ID(t),"-","")[:16];quoted:=pq.QuoteIdentifier(role)
 if _,e:=admin.Exec("CREATE ROLE "+quoted+" NOLOGIN");e!=nil{t.Fatal(e)}
 defer func(){_,_=admin.Exec("DROP OWNED BY "+quoted);_,_=admin.Exec("DROP ROLE "+quoted)}()
 grants:=[]string{
  "GRANT USAGE ON SCHEMA smoke_signals TO ",
  "GRANT SELECT,INSERT ON smoke_signals.profiles TO ",
  "GRANT UPDATE(handle,display_name,bio,website,public,status,avatar,banner,updated_at) ON smoke_signals.profiles TO ",
  "GRANT SELECT,INSERT,DELETE ON smoke_signals.accepted_followers,smoke_signals.follow_requests,smoke_signals.blocks,smoke_signals.mutes,smoke_signals.muted_terms,smoke_signals.engagement TO ",
  "GRANT SELECT,INSERT ON smoke_signals.social_commands TO ",
  "GRANT SELECT,INSERT,DELETE ON smoke_signals.feed_preferences TO ",
  "GRANT UPDATE(personalized,interests) ON smoke_signals.feed_preferences TO ",
  "GRANT SELECT ON smoke_signals.sponsored_publications,smoke_signals.sponsored_admissions TO ",
  "GRANT SELECT,INSERT ON smoke_signals.sponsored_opt_in TO ",
  "GRANT UPDATE(enabled,revision) ON smoke_signals.sponsored_opt_in TO ",
  "GRANT SELECT,INSERT,DELETE ON smoke_signals.sponsored_observations TO ",
  "GRANT UPDATE(finished_at) ON smoke_signals.sponsored_observations TO ",
  "GRANT SELECT,INSERT,DELETE ON smoke_signals.rich_content,smoke_signals.rich_uploads,smoke_signals.poll_votes TO ",
  "GRANT UPDATE(title,article,warning,poll_options,poll_seconds) ON smoke_signals.rich_content TO ",
  "GRANT UPDATE(received,content,thumbnail,content_sha,thumbnail_sha) ON smoke_signals.rich_uploads TO ",
  "GRANT SELECT,INSERT ON smoke_signals.reward_consent,smoke_signals.reward_requests,smoke_signals.reward_notice_reads,smoke_signals.reward_notice_events,smoke_signals.reward_notice_delivery,smoke_signals.reward_notice_scan TO ",
  "GRANT SELECT,INSERT,DELETE ON smoke_signals.reward_notice_preferences TO ",
  "GRANT UPDATE(status,attempts,next_attempt) ON smoke_signals.reward_notice_delivery TO ",
  "GRANT UPDATE(last_checked) ON smoke_signals.reward_notice_scan TO ",
  "GRANT UPDATE(enabled,revision,changed_at) ON smoke_signals.reward_consent TO ",
  "GRANT UPDATE(requested_at) ON smoke_signals.reward_requests TO ",
  "GRANT SELECT ON smoke_signals.safety_staff,smoke_signals.safety_adults,smoke_signals.safety_ad_policy,smoke_signals.safety_legal_hold TO ",
  "GRANT SELECT,INSERT ON smoke_signals.safety_cases,smoke_signals.safety_evidence,smoke_signals.safety_actions,smoke_signals.safety_audit TO ",
  "GRANT UPDATE(state,assigned,decision_by,decision,appeal_by,appeal_result,changed_at) ON smoke_signals.safety_cases TO ",
  "GRANT UPDATE(lifted) ON smoke_signals.safety_actions TO ",
  "GRANT SELECT,INSERT ON smoke_signals.communities,smoke_signals.community_members,smoke_signals.community_entries TO ",
  "GRANT UPDATE(name,rules) ON smoke_signals.communities TO ",
  "GRANT UPDATE(role,state) ON smoke_signals.community_members TO ",
  "GRANT UPDATE(body,pinned,hidden) ON smoke_signals.community_entries TO ",
  "GRANT SELECT,INSERT ON smoke_signals.studio_business,smoke_signals.studio_offers,smoke_signals.studio_premium,smoke_signals.studio_orders,smoke_signals.studio_collaborations TO ",
  "GRANT UPDATE(label,enabled) ON smoke_signals.studio_business TO ",
  "GRANT UPDATE(title,enabled) ON smoke_signals.studio_offers TO ",
  "GRANT UPDATE(title,body,enabled) ON smoke_signals.studio_premium TO ",
  "GRANT UPDATE(cancelled) ON smoke_signals.studio_orders TO ",
  "GRANT UPDATE(state) ON smoke_signals.studio_collaborations TO ",
  "GRANT SELECT,INSERT ON smoke_signals.dm_preferences,smoke_signals.dm_contexts,smoke_signals.dm_rate TO ",
  "GRANT UPDATE(mode) ON smoke_signals.dm_preferences TO ",
  "GRANT UPDATE(state) ON smoke_signals.dm_contexts TO ",
  "GRANT UPDATE(hour,attempts) ON smoke_signals.dm_rate TO ",
  "GRANT SELECT,INSERT ON smoke_signals.notification_events TO ",
  "GRANT SELECT,INSERT,DELETE ON smoke_signals.notification_preferences TO ",
  "GRANT SELECT,INSERT ON smoke_signals.notification_reads TO ",
  "GRANT SELECT,INSERT ON smoke_signals.notification_delivery TO ",
  "GRANT UPDATE(status,attempts,next_attempt) ON smoke_signals.notification_delivery TO ",
  "GRANT SELECT,INSERT ON smoke_signals.canonical_media TO ",
  "GRANT UPDATE(asset,stage,withdrawn) ON smoke_signals.canonical_media TO ",
  "GRANT SELECT,INSERT ON smoke_signals.publications,smoke_signals.publication_versions,smoke_signals.publication_commands,smoke_signals.publication_events,smoke_signals.publication_outbox TO ",
  "GRANT UPDATE(parts,audience,state,revision,updated_at,scheduled_at,published_at) ON smoke_signals.publications TO ",
  "GRANT UPDATE(parts) ON smoke_signals.publication_versions TO ",
  "GRANT USAGE ON SEQUENCE smoke_signals.publication_events_sequence_seq TO ",
 }
 for _,g:=range grants{if _,e:=admin.Exec(g+quoted);e!=nil{t.Fatal(e)}}
 runtime,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close();runtime.SetMaxOpenConns(1)
 if _,e=runtime.Exec("SET ROLE "+quoted);e!=nil{t.Fatal(e)}
 if e=Ready(ctx,runtime);e!=nil{t.Fatal("profile grants",e)}
 if e=PublishingReady(ctx,runtime);e!=nil{t.Fatal("publication grants",e)}
 if e=SocialReady(ctx,runtime);e!=nil{t.Fatal("social grants",e)}
 if e=FeedReady(ctx,runtime);e!=nil{t.Fatal("feed grants",e)}
 if e=RichReady(ctx,runtime);e!=nil{t.Fatal("rich grants",e)}
 if e=RewardsReady(ctx,runtime);e!=nil{t.Fatal("reward grants",e)}
 if e=SponsoredReady(ctx,runtime);e!=nil{t.Fatal("sponsored grants",e)}
 if e=SafetyReady(ctx,runtime);e!=nil{t.Fatal("safety grants",e)}
 if e=CommunitiesReady(ctx,runtime);e!=nil{t.Fatal("community grants",e)}
 if e=StudioReady(ctx,runtime);e!=nil{t.Fatal("studio grants",e)}
 if e=MessengerReady(ctx,runtime);e!=nil{t.Fatal("messenger grants",e)}
 if e=NotificationsReady(ctx,runtime);e!=nil{t.Fatal("notification grants",e)}
 s:=ss04Publish(t,runtime,author,ss04Draft(t,runtime,author,"public","under least privilege"))
 for _,q:=range []string{
  "UPDATE smoke_signals.publications SET author=author",
  "UPDATE smoke_signals.publication_events SET kind=kind",
  "DELETE FROM smoke_signals.publication_commands",
  "DELETE FROM smoke_signals.canonical_media",
  "UPDATE smoke_signals.canonical_media SET target_hash=target_hash",
  "UPDATE smoke_signals.canonical_media SET plan=plan",
  "DELETE FROM smoke_signals.publication_outbox",
  "UPDATE smoke_signals.accepted_followers SET author=author",
  "UPDATE smoke_signals.publications SET quote_id=quote_id",
  "DELETE FROM smoke_signals.social_commands",
  "UPDATE smoke_signals.engagement SET kind=kind",
  "UPDATE smoke_signals.sponsored_admissions SET approved_until=clock_timestamp()",
  "INSERT INTO smoke_signals.sponsored_admissions(subject,campaign,wallet,audience_key,approved_until) SELECT subject,campaign,wallet,audience_key,approved_until FROM smoke_signals.sponsored_admissions",
  "UPDATE smoke_signals.sponsored_observations SET engagement=engagement",
  "UPDATE smoke_signals.studio_orders SET amount=amount",
  "UPDATE smoke_signals.studio_offers SET price=price",
  "UPDATE smoke_signals.studio_business SET merchant=merchant",
  "DELETE FROM smoke_signals.studio_orders",
  "CREATE TABLE smoke_signals.forbidden(id int)",
 }{if _,e=runtime.Exec(q);e==nil{t.Fatal("runtime exceeded grants",q)}}
 if _,e=runtime.Exec("UPDATE smoke_signals.profiles SET status='deleted',display_name='',public=false WHERE subject=$1",author);e!=nil{t.Fatal("runtime lifecycle trigger",e)}
 ss04Visible(t,&Handler{db:runtime},"",s.ID,false)
 if _,e=admin.Exec("GRANT UPDATE ON smoke_signals.publication_events TO "+quoted);e!=nil{t.Fatal(e)}
 if e=PublishingReady(ctx,runtime);!errors.Is(e,ErrSignalForbidden){t.Fatal("overprivileged role accepted",e)}
 if _,e=admin.Exec("GRANT UPDATE ON smoke_signals.engagement TO "+quoted);e!=nil{t.Fatal(e)}
 if e=SocialReady(ctx,runtime);!errors.Is(e,ErrSignalForbidden){t.Fatal("overprivileged social role accepted",e)}
 if _,e=admin.Exec("GRANT INSERT ON smoke_signals.sponsored_publications TO "+quoted);e!=nil{t.Fatal(e)}
 if e=FeedReady(ctx,runtime);!errors.Is(e,ErrSignalForbidden){t.Fatal("runtime sponsored classification authority accepted",e)}
 if _,e=admin.Exec("GRANT UPDATE ON smoke_signals.sponsored_admissions TO "+quoted);e!=nil{t.Fatal(e)}
 if e=SponsoredReady(ctx,runtime);e==nil{t.Fatal("runtime audience approval authority accepted")}
 if _,e=admin.Exec("GRANT UPDATE ON smoke_signals.studio_orders TO "+quoted);e!=nil{t.Fatal(e)}
 if e=StudioReady(ctx,runtime);e==nil{t.Fatal("runtime commercial term mutation accepted")}
}
