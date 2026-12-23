//go:build ss04_integration
package smokesignals
import("context";"errors";"strings";"testing";"time")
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
