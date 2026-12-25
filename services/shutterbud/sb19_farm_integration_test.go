//go:build sb19_integration

package shutterbud

import (
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "os"
 "strings"
 "sync"
 "testing"
)

func TestSB19ActualObservationFarmAndConsent(t *testing.T){
 ctx:=context.Background()
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 db,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer db.Close()
 if e=Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("grants.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.Exec(string(grants));e!=nil{t.Fatal(e)}
 a,b:="11111111-1111-4111-8111-111111111111","22222222-2222-4222-8222-222222222222"
 campaign,other,stable,policy:="0x"+strings.Repeat("a",64),"0x"+strings.Repeat("b",64),"0x"+strings.Repeat("c",64),"0x"+strings.Repeat("d",64)
 wallet,rotated:="0x"+strings.Repeat("1",40),"0x"+strings.Repeat("2",40)
 exec:=func(q string,args ...any){t.Helper();if _,e:=admin.Exec(q,args...);e!=nil{t.Fatal(e)}}
 for i,subject:=range []string{a,b}{
  exec("INSERT INTO shutterbud.profiles(subject,handle,display_name) VALUES($1,$2,'SB19 farm fixture')",subject,fmt.Sprintf("sb19_farm_%d",i))
  w:=wallet;if i==1{w=rotated}
  for _,id:=range []string{campaign,other}{
   exec("INSERT INTO shutterbud.sponsored_admissions(subject,campaign,wallet,audience_key,approved_until,policy,adult_verified,jurisdiction_approved) VALUES($1,$2,$3,$4,clock_timestamp()+interval '1 hour',$5,true,true)",subject,id,w,stable,policy)
   exec("INSERT INTO shutterbud.sponsored_opt_in(subject,scope,enabled,revision) VALUES($1,$2,true,1)",subject,id)
  }
  exec("INSERT INTO shutterbud.sponsored_opt_in(subject,scope,enabled,revision) VALUES($1,'all',true,1)",subject)
 }
 h:=&Handler{db:db,sponsored:&SponsoredConfig{EngagementKey:bytes.Repeat([]byte{31},32)}}
 rev:=sponsoredRevision{Audience:stable,Admission:1,Local:1,Specific:1}
 // Eight simultaneous starts from linked aliases must admit exactly one.
 var wg sync.WaitGroup;ids:=make(chan string,8)
 for i:=0;i<8;i++{wg.Add(1);go func(i int){defer wg.Done();subject,w,id:=a,wallet,campaign;if i%2==1{subject,w,id=b,rotated,other};if key,e:=h.startSponsored(ctx,subject,id,w,rev);e==nil{ids<-key}}(i)}
 wg.Wait();close(ids);var winners []string;for key:=range ids{winners=append(winners,key)}
 if len(winners)!=1{t.Fatalf("concurrent linked starts: %d",len(winners))}
 key:=winners[0];var owner,id,w string
 if e=admin.QueryRow("SELECT subject,campaign,wallet FROM shutterbud.sponsored_observations WHERE engagement=$1",key).Scan(&owner,&id,&w);e!=nil{t.Fatal(e)}
 if e=h.finishSponsored(ctx,owner,id,w,key,rev,1);e==nil{t.Fatal("instant finish accepted")}
 // Set controlled server-side elapsed time, then withdraw current consent.
 exec("UPDATE shutterbud.sponsored_observations SET started_at=clock_timestamp()-interval '20 seconds',last_sample_at=clock_timestamp(),foreground_ms=16000,seen_mask=1 WHERE engagement=$1",key)
 exec("UPDATE shutterbud.sponsored_opt_in SET enabled=false,revision=2 WHERE subject=$1 AND scope='all'",owner)
 if e=h.finishSponsored(ctx,owner,id,w,key,rev,1);e==nil{t.Fatal("withdrawn consent accepted")}
 exec("UPDATE shutterbud.sponsored_opt_in SET enabled=true,revision=3 WHERE subject=$1 AND scope='all'",owner)
 if e=h.finishSponsored(ctx,owner,id,w,key,rev,1);e==nil{t.Fatal("stale consent accepted")}
 exec("UPDATE shutterbud.sponsored_observations SET cancelled=true WHERE engagement=$1",key)
 // Repeated cancel/restart cannot reset the daily admission budget.
 for i:=0;i<11;i++{
  subject,w,id:=a,wallet,campaign;if i%2==1{subject,w,id=b,rotated,other}
  current:=rev;if subject==owner{current.Local=3}
  k,e:=h.startSponsored(ctx,subject,id,w,current);if e!=nil{t.Fatalf("start %d: %v",i,e)}
  exec("UPDATE shutterbud.sponsored_observations SET cancelled=true WHERE engagement=$1",k)
 }
 current:=rev;if a==owner{current.Local=3}
 if _,e=h.startSponsored(ctx,a,campaign,wallet,current);e==nil{t.Fatal("cancel/restart farm bypassed cap")}
 // A genuine elapsed observation can finish exactly once, even concurrently.
 exec("UPDATE shutterbud.sponsored_observations SET started_at=clock_timestamp()-interval '25 hours' WHERE cancelled")
 k,e:=h.startSponsored(ctx,a,campaign,wallet,current);if e!=nil{t.Fatal(e)}
 exec("UPDATE shutterbud.sponsored_observations SET started_at=clock_timestamp()-interval '20 seconds',last_sample_at=clock_timestamp(),foreground_ms=16000,seen_mask=1 WHERE engagement=$1",k)
 done:=make(chan bool,8)
 for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();done<-h.finishSponsored(ctx,a,campaign,wallet,k,current,1)==nil}()}
 wg.Wait();close(done);n:=0;for ok:=range done{if ok{n++}};if n!=1{t.Fatalf("concurrent finish successes: %d",n)}
}
