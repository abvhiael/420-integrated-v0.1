//go:build ss04_integration

package smokesignals
import("bytes";"context";"errors";"sync";"testing")
func TestSS17ConcurrentRewardAndConsent(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);a,b:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 if e:=setRewardConsent(ctx,db,a,true);e!=nil{t.Fatal(e)}
 p:=ss04Publish(t,db,a,ss04Draft(t,db,a,"public","Original security qualification content"))
 if _,e:=db.Exec("UPDATE smoke_signals.publications SET published_at=clock_timestamp()-interval '25 hours' WHERE id=$1",p.ID);e!=nil{t.Fatal(e)}
 key:=bytes.Repeat([]byte{17},32)
 if _,e:=prepareReward(ctx,db,b,p.ID,key);!errors.Is(e,ErrSignalForbidden){t.Fatal("foreign reward candidate",e)}
 var wg sync.WaitGroup;results:=make(chan RewardSource,8)
 for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();v,e:=prepareReward(ctx,db,a,p.ID,key);if e!=nil{t.Error(e);return};results<-v}()};wg.Wait();close(results)
 source:="";count:=0;for v:=range results{count++;if source==""{source=v.Source};if v.Source!=source||v.Subject!=a{t.Fatal("duplicate or foreign reward source")}};if count!=8{t.Fatal("missing results",count)}
 var n int;if e:=db.QueryRow("SELECT count(*) FROM smoke_signals.reward_requests WHERE publication_id=$1",p.ID).Scan(&n);e!=nil||n!=1{t.Fatal("reward journal multiplicity",n,e)}
 if e:=setRewardConsent(ctx,db,a,false);e!=nil{t.Fatal(e)}
 if _,e:=prepareReward(ctx,db,a,p.ID,key);e==nil{t.Fatal("revoked source accepted")}
 if e:=setRewardConsent(ctx,db,a,true);e!=nil{t.Fatal(e)}
 v,e:=prepareReward(ctx,db,a,p.ID,key);if e!=nil||v.Source!=source{t.Fatal("consent change minted new source",e)}
}

func TestSS17RestrictedRewardRevocation(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 a,reporter,mod:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 if e:=setRewardConsent(ctx,db,a,true);e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("INSERT INTO smoke_signals.safety_staff(subject,role,expires_at) VALUES($1,'moderator',clock_timestamp()+interval '1 day')",mod);e!=nil{t.Fatal(e)}
 id,e:=h.applySafety(ctx,reporter,SafetyCommand{Action:"report",Kind:"account",Target:ss05Handle(a),Reason:"spam",Statement:"qualification restriction"});if e!=nil{t.Fatal(e)}
 if _,e=h.applySafety(ctx,mod,SafetyCommand{Action:"assign",Case:id});e!=nil{t.Fatal(e)}
 if _,e=h.applySafety(ctx,mod,SafetyCommand{Action:"decide",Case:id,Decision:"restrict",Hours:1,Statement:"qualification restriction"});e!=nil{t.Fatal(e)}
 if e=setRewardConsent(ctx,db,a,true);!errors.Is(e,ErrSignalForbidden){t.Fatal("restricted enable accepted",e)}
 if e=setRewardConsent(ctx,db,a,false);e!=nil{t.Fatal("restricted revocation denied",e)}
 var enabled bool;var revision int64;if e=db.QueryRow("SELECT enabled,revision FROM smoke_signals.reward_consent WHERE subject=$1",a).Scan(&enabled,&revision);e!=nil||enabled||revision!=2{t.Fatal("revocation journal",enabled,revision,e)}
}
