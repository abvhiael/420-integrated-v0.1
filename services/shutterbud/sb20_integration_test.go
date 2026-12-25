//go:build sb20_integration

package shutterbud

import (
 "bytes"
 "image"
 "image/color"
 "image/png"
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "net/http/httptest"
 "os"
 "sync"
 "testing"
 "time"
)

func sb20ID(n int)string{return fmt.Sprintf("b0200000-0000-4000-8000-%012x",n)}
func sb20DB(t *testing.T)(*sql.DB,*sql.DB){
 t.Helper();admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)}
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)}
 t.Cleanup(func(){runtime.Close();admin.Close()});runtime.SetMaxOpenConns(12)
 ctx:=context.Background();if e=Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("grants.sql");if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(grants));e!=nil{t.Fatal(e)}
 if e=Ready(ctx,runtime);e!=nil{t.Fatal("restricted runtime readiness",e)};return admin,runtime
}

func TestSB20ActualPerformanceRecovery(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 admin,db:=sb20DB(t)
 exec:=func(q string,args ...any){t.Helper();if _,e:=admin.ExecContext(ctx,q,args...);e!=nil{t.Fatal(e)}}
 count:=func(q string,args ...any)int{t.Helper();var n int;if e:=admin.QueryRowContext(ctx,q,args...).Scan(&n);e!=nil{t.Fatal(e)};return n}
 // 12 accounts, 1,200 posts, 100-photo gallery, private and blocked content.
 for i:=1;i<=12;i++{exec("INSERT INTO shutterbud.profiles(subject,handle,display_name,public,discoverable) VALUES($1,$2,'SB20',true,true)",sb20ID(i),fmt.Sprintf("sb20_perf_%02d",i))}
 for i:=1;i<=1200;i++{
  owner:=sb20ID((i-1)/100+1);id:=sb20ID(10000+i)
  exec("INSERT INTO shutterbud.posts(id,owner,state,audience,caption,published_at) VALUES($1,$2,'published','public','performance fixture',clock_timestamp()-make_interval(secs=>$3))",id,owner,i)
 }
 owner,viewer:=sb20ID(1),sb20ID(2);gallery:=sb20ID(3000)
 exec("INSERT INTO shutterbud.galleries(id,owner,kind,title,audience) VALUES($1,$2,'contact-sheet','SB20 gallery','public')",gallery,owner)
 for i:=1;i<=100;i++{exec("INSERT INTO shutterbud.gallery_posts(gallery_id,post_id,position) VALUES($1,$2,$3)",gallery,sb20ID(10000+i),i)}
 h:=&Handler{db:db}
 type page struct{Posts []struct{ID string;Position int};NextPosition int}
 load:=func(actor string,after int,want int)page{t.Helper();path:=Origin+pubPrefix+"galleries/"+gallery;if after>0{path+=fmt.Sprintf("?afterPosition=%d",after)}
  w:=httptest.NewRecorder();r:=httptest.NewRequest("GET",path,nil)
  if !h.servePublishing(w,r,ctx,actor)||w.Code!=want{t.Fatalf("gallery status %d want %d: %s",w.Code,want,w.Body.String())}
  var p page;if want==200&&json.Unmarshal(w.Body.Bytes(),&p)!=nil{t.Fatal("invalid gallery response")};if len(p.Posts)>25{t.Fatal("unbounded gallery page")};return p}
 start:=time.Now();after:=0;seen:=map[string]bool{}
 for j:=0;j<4;j++{p:=load(viewer,after,200);if len(p.Posts)!=25{t.Fatal("gallery page count",len(p.Posts))};for _,x:=range p.Posts{if x.Position<=after||seen[x.ID]{t.Fatal("gallery duplicate or order")};seen[x.ID]=true};after=p.NextPosition}
 if len(seen)!=100||after!=0{t.Fatal("gallery coverage")}
 t.Logf("gallery 100 photos, four pages: %s",time.Since(start))
 exec("UPDATE shutterbud.posts SET audience='private' WHERE id=$1",sb20ID(10026))
 p:=load(viewer,25,200);if len(p.Posts)!=25||p.Posts[0].Position!=27{t.Fatal("stale gallery authorization")}
 exec("INSERT INTO shutterbud.controls(actor,target,kind) VALUES($1,$2,'block')",owner,viewer)
 load(viewer,25,404);exec("DELETE FROM shutterbud.controls WHERE actor=$1 AND target=$2",owner,viewer)
 for _,query:=range []string{"afterPosition=0","afterPosition=101","afterPosition=1&afterPosition=2","afterPosition=01","afterPosition=-1","unknown=1"}{w:=httptest.NewRecorder();h.servePublishing(w,httptest.NewRequest("GET",Origin+pubPrefix+"galleries/"+gallery+"?"+query,nil),ctx,viewer);if w.Code!=400{t.Fatal("invalid gallery cursor",query,w.Code)}}

 // Prove simultaneous read barriers; writes remain exclusive.
 one,e:=feedTx(ctx,db,owner);if e!=nil{t.Fatal(e)}
 short,done:=context.WithTimeout(ctx,2*time.Second)
 two,e:=feedTx(short,db,viewer);if e!=nil{one.Rollback();done();t.Fatal("independent feed reader serialized",e)}
 two.Rollback();done()
 short,done=context.WithTimeout(ctx,100*time.Millisecond)
 if tx,e:=socialTx(short,db);e==nil{tx.Rollback();one.Rollback();done();t.Fatal("privacy mutation bypassed barrier")};done();one.Rollback()
 // Concurrent feeds and real command-ledger-backed mutations.
 var wg sync.WaitGroup;errs:=make(chan error,24);start=time.Now()
 for i:=1;i<=12;i++{wg.Add(2);go func(i int){defer wg.Done();p,e:=h.feed(ctx,sb20ID(i),"latest","","",50);if e==nil&&(len(p.Items)!=50||p.Next==""){e=fmt.Errorf("feed page invalid")};errs<-e}(i)
  go func(i int){defer wg.Done();actor:=sb20ID(i);c:=pubCommand{ID:sb20ID(20000+i),Action:"create",Audience:"public",Caption:"concurrent publication"};e:=applyPublication(ctx,db,actor,c,nil);if e==nil{e=applyPublication(ctx,db,actor,c,nil)};if e==nil{e=applyPublication(ctx,db,actor,pubCommand{ID:sb20ID(21000+i),Action:"like",Post:sb20ID(10001+(i%12)*100)},nil)};errs<-e}(i)}
 wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal("concurrent workload",e)}}
 if count("SELECT count(*) FROM shutterbud.publication_commands WHERE id BETWEEN $1 AND $2",sb20ID(20001),sb20ID(21012))!=24{t.Fatal("command replay/accounting")}
 if elapsed:=time.Since(start);elapsed>45*time.Second{t.Fatal("performance budget",elapsed)}else{t.Logf("12 feed readers and 24 unique publication/engagement commands: %s",elapsed)}
 for i:=0;i<10;i++{p,e:=h.feed(ctx,owner,"latest","","",25);if e!=nil||len(p.Items)!=25{t.Fatal("snapshot",e)}}
 if n:=count("SELECT count(*) FROM shutterbud.feed_snapshots WHERE subject=$1",owner);n>8{t.Fatal("snapshot bound",n)}
 page1,e:=h.feed(ctx,viewer,"latest","","",25);if e!=nil{t.Fatal(e)}
 // A restarted handler must recover an unexpired durable cursor.
 h=&Handler{db:db};page2,e:=h.feed(ctx,viewer,"latest","",page1.Next,25);if e!=nil||len(page2.Items)!=25{t.Fatal("restart cursor",e)}
 exec("UPDATE shutterbud.feed_snapshots SET expires_at=clock_timestamp()-interval '1 second' WHERE subject=$1",owner)
 if e=h.PurgeExperience(ctx);e!=nil{t.Fatal(e)};if count("SELECT count(*) FROM shutterbud.feed_snapshots WHERE subject=$1",owner)!=0{t.Fatal("expired snapshots retained")}
 // Crash/rollback leaves due work durable. The restarted scheduler processes
 // the item once; failed publication is not manufactured as success.
 poison:=sb20ID(40001);exec("INSERT INTO shutterbud.posts(id,owner,state,audience,scheduled_at) VALUES($1,$2,'scheduled','public',clock_timestamp()-interval '2 minutes')",poison,owner)
 due:=sb20ID(40000);exec("INSERT INTO shutterbud.posts(id,owner,state,audience,scheduled_at) VALUES($1,$2,'scheduled','public',clock_timestamp()-interval '1 minute')",due,owner)
 var photo bytes.Buffer;im:=image.NewRGBA(image.Rect(0,0,64,64));im.Set(0,0,color.RGBA{R:128,A:255});if e:=png.Encode(&photo,im);e!=nil{t.Fatal(e)}
 exec("INSERT INTO shutterbud.post_images(post_id,slot,content,alt,original_sha256,normalized_sha256) VALUES($1,1,$2,'fixture',$3,$3)",due,photo.Bytes(),digestVisual(photo.Bytes()))
 tx,e:=socialTx(ctx,db);if e!=nil{t.Fatal(e)};if _,e=tx.ExecContext(ctx,"UPDATE shutterbud.posts SET state='published',scheduled_at=NULL,published_at=clock_timestamp() WHERE id=$1",due);e!=nil{t.Fatal(e)};tx.Rollback()
 if count("SELECT count(*) FROM shutterbud.posts WHERE id=$1 AND state='scheduled'",due)!=1{t.Fatal("lost scheduled item")}
 if e=RunDue(ctx,db);e==nil{t.Fatal("invalid due post silently accepted")};if e=RunDue(ctx,db);e!=nil{t.Fatal(e)}
 if count("SELECT count(*) FROM shutterbud.posts WHERE id=$1 AND state='scheduled' AND schedule_attempts=1 AND schedule_retry_at>clock_timestamp()",poison)!=1{t.Fatal("poison work was not durably deferred")}
 w:=httptest.NewRecorder();h.postImage(w,httptest.NewRequest("GET",Origin+pubPrefix+"posts/"+due+"/image/1",nil),ctx,viewer,due,1);if w.Code!=200||!bytes.Equal(w.Body.Bytes(),photo.Bytes()){t.Fatal("actual media readback",w.Code)}
 if count("SELECT count(*) FROM shutterbud.posts WHERE id=$1 AND state='published' AND revision=2",due)!=1{t.Fatal("scheduler restart/replay")}
 // Retain local durable journals through the actual dump/restore rehearsal.
 exec("INSERT INTO shutterbud.reward_requests(root_kind,publication_id,subject,source_key) VALUES('post',$1,$2,$3)",due,owner,"0x"+digestVisual(photo.Bytes()))
 exec("INSERT INTO shutterbud.canonical_media(id,subject,kind,source_id,slot,rendition,mime,sha256,size_bytes,source_sha256,scanner,staged) VALUES($1,$2,'post',$3,1,'main','image/png',$4,$5,$4,'SB20 fixture',$6)",sb20ID(50000),owner,due,digestVisual(photo.Bytes()),photo.Len(),photo.Bytes())
 exec("INSERT INTO shutterbud.notice_events(id,recipient,actor,kind,target) VALUES($1,$2,$3,'like',$4)",sb20ID(50001),owner,viewer,due)
 exec("INSERT INTO shutterbud.notice_delivery(event_id,channel) VALUES($1,'email')",sb20ID(50001))
 t.Log("SB20 bounded gallery, concurrent feed/publication, authorization, snapshot and scheduler recovery PASS")
}
func TestSB20RestoredDatabase(t *testing.T){
 ctx:=context.Background();admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 db,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer db.Close()
 if e=Ready(ctx,db);e!=nil{t.Fatal("restored grants or schema mismatch before migration/regrant",e)}
 var posts,commands,galleries int
 if e:=admin.QueryRow("SELECT (SELECT count(*) FROM shutterbud.posts),(SELECT count(*) FROM shutterbud.publication_commands),(SELECT count(*) FROM shutterbud.gallery_posts)").Scan(&posts,&commands,&galleries);e!=nil{t.Fatal(e)}
 if posts!=1214||commands!=24||galleries!=100{t.Fatalf("restored durable counts %d %d %d",posts,commands,galleries)}
 h:=&Handler{db:db};p,e:=h.feed(ctx,sb20ID(2),"latest","","",25);if e!=nil||len(p.Items)!=25{t.Fatal("restored feed unavailable",e)}
 if _,e=db.Exec("DELETE FROM shutterbud.publication_commands");e==nil{t.Fatal("restore widened grants")}
 var staged []byte;var digest,stage string
 if e=admin.QueryRow("SELECT staged,sha256,stage FROM shutterbud.canonical_media WHERE id=$1",sb20ID(50000)).Scan(&staged,&digest,&stage);e!=nil||digestVisual(staged)!=digest||stage!="STAGED"{t.Fatal("restored journal bytes",e)}
 var source,status string
 if e=admin.QueryRow("SELECT source_key FROM shutterbud.reward_requests WHERE publication_id=$1",sb20ID(40000)).Scan(&source);e!=nil||source!="0x"+digest{t.Fatal("restored reward request",e)}
 if e=admin.QueryRow("SELECT status FROM shutterbud.notice_delivery WHERE event_id=$1 AND channel='email'",sb20ID(50001)).Scan(&status);e!=nil||status!="pending"{t.Fatal("restored queue",e)}
 t.Log("SB20 restored runtime, durable publication ledger, media and gallery inventory PASS")
}

func TestSB20PrepareUpgrade(t *testing.T){
 ctx:=context.Background();db,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer db.Close()
 if e=migrateSchema(ctx,db,migrationFiles[:14]);e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO shutterbud.profiles(subject,handle,display_name) VALUES($1,'sb20_upgrade','pre-upgrade sentinel')",sb20ID(999));e!=nil{t.Fatal(e)}
 var n int;if e=db.QueryRow("SELECT max(version) FROM shutterbud.schema_versions").Scan(&n);e!=nil||n!=14{t.Fatal("migration baseline",n,e)}
}
func TestSB20Upgrade(t *testing.T){
 ctx:=context.Background();admin,db:=sb20DB(t)
 var s string;if e:=admin.QueryRow("SELECT display_name FROM shutterbud.profiles WHERE subject=$1",sb20ID(999)).Scan(&s);e!=nil||s!="pre-upgrade sentinel"{t.Fatal("migration lost previous data",s,e)}
 if e:=Ready(ctx,db);e!=nil{t.Fatal(e)}
 // A prior release must reject an upgraded schema rather than quietly
 // opening it with incompatible assumptions.
 if e:=migrateSchema(ctx,admin,migrationFiles[:14]);e==nil{t.Fatal("unsafe implicit downgrade")}
 var n int;if e:=admin.QueryRow("SELECT max(version) FROM shutterbud.schema_versions").Scan(&n);e!=nil||n!=15{t.Fatal("migration upgrade",n,e)}
}
