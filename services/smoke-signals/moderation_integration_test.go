//go:build ss04_integration
package smokesignals
import("context";"encoding/json";"errors";"strings";"testing";"time")
func TestSS14CaseLifecycleAndPrivacy(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 target,reporter,mod,appeal,emergency,outsider:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 for actor,role:=range map[string]string{mod:"moderator",appeal:"appeal",emergency:"emergency"}{if _,e:=db.Exec("INSERT INTO smoke_signals.safety_staff(subject,role,expires_at) VALUES($1,$2,clock_timestamp()+interval '1 day')",actor,role);e!=nil{t.Fatal(e)}}
 act:=func(actor string,c SafetyCommand,want bool)string{t.Helper();id,e:=h.applySafety(ctx,actor,c);if (e==nil)!=want{t.Fatalf("%s: %v",c.Action,e)};return id}
 signal:=ss04Publish(t,db,target,ss04Draft(t,db,target,"public","Evidence marker"))
 private:=ss04Publish(t,db,target,ss04Draft(t,db,target,"private","Secret marker"))
 act(reporter,SafetyCommand{Action:"report",Kind:"publication",Target:private.ID,Reason:"copyright",Statement:"private"},false)
 caseID:=act(reporter,SafetyCommand{Action:"report",Kind:"publication",Target:signal.ID,Reason:"copyright",Statement:"review copyright"},true)
 act(reporter,SafetyCommand{Action:"report",Kind:"publication",Target:signal.ID,Reason:"copyright",Statement:"duplicate"},false)
 act(outsider,SafetyCommand{Action:"assign",Case:caseID},false)
 if _,e:=h.safetyReadEvidence(ctx,reporter,caseID);!errors.Is(e,ErrSignalForbidden){t.Fatal("reporter evidence leak",e)}
 act(mod,SafetyCommand{Action:"assign",Case:caseID},true)
 evidence,e:=h.safetyReadEvidence(ctx,mod,caseID);if e!=nil||len(evidence)!=1||!strings.Contains(evidence[0].Body,"Evidence marker")||len(evidence[0].Digest)!=64{t.Fatal("evidence",e)}
 act(mod,SafetyCommand{Action:"decide",Case:caseID,Decision:"hide",Statement:"reviewed"},true)
 ss04Visible(t,h,"",signal.ID,false)
 act(target,SafetyCommand{Action:"appeal",Case:caseID,Statement:"appeal decision"},true)
 act(mod,SafetyCommand{Action:"resolve",Case:caseID,Decision:"reverse",Statement:"self review"},false)
 act(appeal,SafetyCommand{Action:"resolve",Case:caseID,Decision:"reverse",Statement:"independent reversal"},true)
 ss04Visible(t,h,"",signal.ID,true)
 var n int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.safety_audit WHERE case_id=$1",caseID).Scan(&n);e!=nil||n!=6{t.Fatal("audit",n,e)}
 export,e:=h.safetyExport(ctx,reporter);if e!=nil||len(export.Publications)!=0||len(export.Cases)!=1{t.Fatal("owner export",e)}
 if _,e=db.Exec("UPDATE smoke_signals.safety_cases SET changed_at=clock_timestamp()-interval '91 days' WHERE id=$1",caseID);e!=nil{t.Fatal(e)}
 if n,e:=PurgeSafetyEvidence(ctx,db);e!=nil||n<4{t.Fatal("retention",n,e)}
 if e=db.QueryRow("SELECT count(*) FROM smoke_signals.safety_evidence WHERE case_id=$1 AND body='' AND length(digest)=64",caseID).Scan(&n);e!=nil||n!=4{t.Fatal("retained commitments",n,e)}
 handle:="";if e=db.QueryRow("SELECT handle FROM smoke_signals.profiles WHERE subject=$1",target).Scan(&handle);e!=nil{t.Fatal(e)}
 accountCase:=act(reporter,SafetyCommand{Action:"report",Kind:"account",Target:handle,Reason:"impersonation",Statement:"review account"},true)
 act(mod,SafetyCommand{Action:"assign",Case:accountCase},true);act(mod,SafetyCommand{Action:"decide",Case:accountCase,Decision:"restrict",Hours:1,Statement:"temporary"},true)
 if _,e=applySignal(ctx,db,target,SignalCommand{CommandID:ss04ID(t),Action:"create",Audience:"public",Parts:[]string{"blocked"}});!errors.Is(e,ErrSignalForbidden){t.Fatal("restricted write",e)}
 if _,e=db.Exec("UPDATE smoke_signals.safety_actions SET expires_at=clock_timestamp()-interval '1 second' WHERE case_id=$1",accountCase);e!=nil{t.Fatal(e)}
 _=ss04Draft(t,db,target,"public","after expiry")
 emergencyCase:=act(reporter,SafetyCommand{Action:"report",Kind:"publication",Target:signal.ID,Reason:"unlawful",Statement:"urgent"},true)
 act(mod,SafetyCommand{Action:"emergency",Case:emergencyCase,Decision:"hide",Hours:2,Statement:"urgent"},false)
 act(emergency,SafetyCommand{Action:"emergency",Case:emergencyCase,Decision:"hide",Hours:2,Statement:"urgent"},true);ss04Visible(t,h,"",signal.ID,false)
 if _,e=db.Exec("UPDATE smoke_signals.safety_actions SET expires_at=clock_timestamp()-interval '1 second' WHERE case_id=$1",emergencyCase);e!=nil{t.Fatal(e)}
 ss04Visible(t,h,"",signal.ID,true)
 adultCase:=act(reporter,SafetyCommand{Action:"report",Kind:"publication",Target:signal.ID,Reason:"age",Statement:"adult content"},true);act(mod,SafetyCommand{Action:"assign",Case:adultCase},true);act(mod,SafetyCommand{Action:"decide",Case:adultCase,Decision:"adult",Statement:"reviewed"},true)
 ss04Visible(t,h,"",signal.ID,false);ss04Visible(t,h,outsider,signal.ID,false)
 if _,e=db.Exec("INSERT INTO smoke_signals.safety_adults(subject,expires_at,assertion_digest) VALUES($1,$2,$3)",outsider,time.Now().Add(time.Hour),strings.Repeat("a",64));e!=nil{t.Fatal(e)}
 got,e:=h.Signal(ctx,outsider,signal.ID);if e!=nil||got.ContentWarning==""{t.Fatal("adult warning",got,e)}
 campaign:="0x"+strings.Repeat("1",64);var ok bool
 if e=db.QueryRow("SELECT smoke_signals.safety_ad_allowed($1,$2)",outsider,campaign).Scan(&ok);e!=nil||ok{t.Fatal("unapproved campaign",e)}
 if _,e=db.Exec("INSERT INTO smoke_signals.safety_ad_policy(campaign,approval_digest,expires_at) VALUES($1,$2,$3)",campaign,strings.Repeat("b",64),time.Now().Add(time.Hour));e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT smoke_signals.safety_ad_allowed($1,$2)",outsider,campaign).Scan(&ok);e!=nil||!ok{t.Fatal("approved campaign",e)}
 if e=db.QueryRow("SELECT smoke_signals.safety_ad_allowed($1,$2)",reporter,campaign).Scan(&ok);e!=nil||ok{t.Fatal("unverified audience",e)}
}
func TestSS14CommunityAndAbuseReview(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};owner,viewer,mod:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 if _,e:=db.Exec("INSERT INTO smoke_signals.safety_staff(subject,role,expires_at) VALUES($1,'moderator',clock_timestamp()+interval '1 day')",mod);e!=nil{t.Fatal(e)}
 community,e:=h.applyCommunity(ctx,owner,CommunityCommand{Action:"create",Name:"Community",Visibility:"public"});if e!=nil{t.Fatal(e)}
 id,e:=h.applySafety(ctx,viewer,SafetyCommand{Action:"report",Kind:"community",Target:community,Reason:"harassment",Statement:"review"});if e!=nil{t.Fatal(e)}
 for _,c:=range []SafetyCommand{{Action:"assign",Case:id},{Action:"decide",Case:id,Decision:"hide",Statement:"confirmed"}}{if _,e=h.applySafety(ctx,mod,c);e!=nil{t.Fatal(e)}}
 if _,e=h.communityFeed(ctx,viewer,community);e==nil{t.Fatal("hidden community visible")}
 signal:=ss04Publish(t,db,owner,ss04Draft(t,db,owner,"public","Burst target"))
 for i:=0;i<5;i++{actor:=ss04Profile(t,db,true);if _,e=db.Exec("INSERT INTO smoke_signals.engagement(actor,publication_id,kind) VALUES($1,$2,'like')",actor,signal.ID);e!=nil{t.Fatal(e)}}
 if _,e=h.safetyAbuse(ctx,viewer);!errors.Is(e,ErrSignalForbidden){t.Fatal("abuse data leak",e)}
 list,e:=h.safetyAbuse(ctx,mod);if e!=nil||len(list)==0{t.Fatal("abuse candidate",e)}
 found:=false;for _,v:=range list{if v.Publication==signal.ID&&v.DistinctActors==5{found=true}};if !found{t.Fatal("missing burst")}
}

func TestSS14OperationalSafety(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 target,moderator,outsider:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 if _,e:=db.Exec("INSERT INTO smoke_signals.safety_staff(subject,role,expires_at) VALUES($1,'moderator',clock_timestamp()+interval '1 day')",moderator);e!=nil{t.Fatal(e)}
 var handle string;if e:=db.QueryRow("SELECT handle FROM smoke_signals.profiles WHERE subject=$1",target).Scan(&handle);e!=nil{t.Fatal(e)}
 subjects:=[]string{};cases:=[]string{}
 for i:=0;i<5;i++{reporter:=ss04Profile(t,db,true);subjects=append(subjects,reporter);id,e:=h.applySafety(ctx,reporter,SafetyCommand{Action:"report",Kind:"account",Target:handle,Reason:"spam",Statement:"private evidence marker"});if e!=nil{t.Fatal(e)};cases=append(cases,id)}
 metrics,e:=h.safetyMetrics(ctx,moderator);if e!=nil{t.Fatal(e)};found:=false;for _,m:=range metrics{if m.State=="open"&&m.Count>=5{found=true}};if !found{t.Fatal("aggregate threshold missing",metrics)}
 raw,_:=json.Marshal(metrics);for _,x:=range append(append(subjects,cases...),target,"private evidence marker"){if strings.Contains(string(raw),x){t.Fatal("private telemetry")}}
 if _,e=h.safetyMetrics(ctx,outsider);!errors.Is(e,ErrSignalForbidden){t.Fatal("unauthorized telemetry",e)}
 for _,id:=range cases[:2]{if _,e=h.applySafety(ctx,moderator,SafetyCommand{Action:"assign",Case:id});e!=nil{t.Fatal(e)};if _,e=h.applySafety(ctx,moderator,SafetyCommand{Action:"decide",Case:id,Decision:"dismiss",Statement:"reviewed"});e!=nil{t.Fatal(e)};if _,e=db.Exec("UPDATE smoke_signals.safety_cases SET changed_at=clock_timestamp()-interval '91 days' WHERE id=$1",id);e!=nil{t.Fatal(e)}}
 if _,e=db.Exec("INSERT INTO smoke_signals.safety_legal_hold(case_id,expires_at,commitment) VALUES($1,clock_timestamp()+interval '1 day',$2)",cases[0],strings.Repeat("c",64));e!=nil{t.Fatal(e)}
 if _,e=PurgeSafetyEvidence(ctx,db);e!=nil{t.Fatal(e)}
 var held,purged int;if e=db.QueryRow("SELECT count(*) FILTER(WHERE case_id=$1 AND body<>''),count(*) FILTER(WHERE case_id=$2 AND body='' AND length(digest)=64) FROM smoke_signals.safety_evidence",cases[0],cases[1]).Scan(&held,&purged);e!=nil||held!=2||purged!=2{t.Fatal("retention hold",held,purged,e)}
 signals:=[]Signal{};for i:=0;i<3;i++{s:=ss04Publish(t,db,target,ss04Draft(t,db,target,"public","cohort fixture"));signals=append(signals,s);for _,actor:=range subjects{if _,e=db.Exec("INSERT INTO smoke_signals.engagement(actor,publication_id,kind) VALUES($1,$2,'like')",actor,s.ID);e!=nil{t.Fatal(e)}}}
 list,e:=h.safetyAbuse(ctx,moderator);if e!=nil{t.Fatal(e)};n:=0;for _,v:=range list{for _,s:=range signals{if v.Publication==s.ID&&v.CohortPublications>=3&&v.DistinctActors==5{n++}}};if n!=3{t.Fatal("repeated engagement cohort",list)}
 id:=cases[2];if _,e=h.applySafety(ctx,moderator,SafetyCommand{Action:"assign",Case:id});e!=nil{t.Fatal(e)};if _,e=h.applySafety(ctx,moderator,SafetyCommand{Action:"decide",Case:id,Decision:"suspend",Statement:"reviewed"});e!=nil{t.Fatal(e)}
 ss04Visible(t,h,"",signals[0].ID,false)
 var otherHandle string;if e=db.QueryRow("SELECT handle FROM smoke_signals.profiles WHERE subject=$1",outsider).Scan(&otherHandle);e!=nil{t.Fatal(e)}
 if e=applySocial(ctx,db,target,SocialCommand{CommandID:ss04ID(t),Action:"block",Handle:otherHandle});e!=nil{t.Fatal("defensive block denied",e)}
 if e=applySocial(ctx,db,target,SocialCommand{CommandID:ss04ID(t),Action:"follow",Handle:otherHandle});!errors.Is(e,ErrSignalForbidden){t.Fatal("suspended follow",e)}
 if _,e=applySignal(ctx,db,target,SignalCommand{CommandID:ss04ID(t),Action:"delete",ID:signals[0].ID,Revision:signals[0].Revision});e!=nil{t.Fatal("owner deletion denied",e)}
 if _,e=db.Exec("UPDATE smoke_signals.safety_staff SET expires_at=clock_timestamp()-interval '1 second' WHERE subject=$1",moderator);e!=nil{t.Fatal(e)}
 if _,e=h.safetyMetrics(ctx,moderator);!errors.Is(e,ErrSignalForbidden){t.Fatal("expired staff telemetry",e)}
}

func TestSS14EngagementChurnRate(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);owner,actor:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 signal:=ss04Publish(t,db,owner,ss04Draft(t,db,owner,"public","churn fixture"))
 for i:=0;i<60;i++{action:="like";if i%2==1{action="unlike"};if e:=applySocial(ctx,db,actor,SocialCommand{CommandID:ss04ID(t),Action:action,SignalID:signal.ID});e!=nil{t.Fatal(i,e)}}
 if e:=applySocial(ctx,db,actor,SocialCommand{CommandID:ss04ID(t),Action:"like",SignalID:signal.ID});!errors.Is(e,ErrSignalForbidden){t.Fatal("churn circumvented rate limit",e)}
 if e:=applySocial(ctx,db,actor,SocialCommand{CommandID:ss04ID(t),Action:"unlike",SignalID:signal.ID});e!=nil{t.Fatal("withdrawal must remain available",e)}
}
