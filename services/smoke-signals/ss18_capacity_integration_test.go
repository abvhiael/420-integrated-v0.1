//go:build ss04_integration

package smokesignals

import(
 "bytes"
 "context"
 "fmt"
 "image"
 "image/png"
 "math/rand"
 "net/http/httptest"
 "sort"
 "strings"
 "sync"
 "testing"
 "time"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)

func ss18P95(v []time.Duration)time.Duration{sort.Slice(v,func(i,j int)bool{return v[i]<v[j]});return v[(len(v)*95+99)/100-1]}
func TestSS18ConcurrentCapacity(t *testing.T){
 db:=ss04DB(t);db.SetMaxOpenConns(12);db.SetMaxIdleConns(4)
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 h:=&Handler{db:db}
 actors:=make([]string,12);for i:=range actors{actors[i]=ss04Profile(t,db,true)}
 tag:="ss18"+strings.ReplaceAll(actors[0],"-","")[:12]
 // A coherent historical corpus, separate from the measured live commands.
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,`CREATE TEMP TABLE ss18_corpus ON COMMIT DROP AS SELECT gen_random_uuid() AS id,g FROM generate_series(1,1000) g`);e!=nil{t.Fatal(e)}
 if _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.publications(id,author,depth,parts,audience,state,revision,created_at,updated_at,published_at)
 SELECT id,$1,0,ARRAY['Historical capacity fixture '||g||' #archive'],'public','published',2,clock_timestamp()-interval '2 days',clock_timestamp()-interval '2 days',clock_timestamp()-interval '2 days' FROM ss18_corpus`,actors[0]);e!=nil{t.Fatal(e)}
 if _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.publication_versions(publication_id,revision,parts,audience,state)
 SELECT p.id,v,p.parts,p.audience,CASE WHEN v=1 THEN 'draft' ELSE 'published' END FROM smoke_signals.publications p JOIN ss18_corpus c ON c.id=p.id CROSS JOIN generate_series(1,2) v`);e!=nil{t.Fatal(e)}
 if _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.publication_commands(author,command_id,publication_id) SELECT $1,gen_random_uuid(),id FROM ss18_corpus CROSS JOIN generate_series(1,2)`,actors[0]);e!=nil{t.Fatal(e)}
 if _,e=tx.ExecContext(ctx,`WITH events AS (INSERT INTO smoke_signals.publication_events(publication_id,revision,kind) SELECT id,v,CASE WHEN v=1 THEN 'draft_created' ELSE 'published' END FROM ss18_corpus CROSS JOIN generate_series(1,2) v RETURNING sequence,revision) INSERT INTO smoke_signals.publication_outbox(sequence) SELECT sequence FROM events WHERE revision=2`);e!=nil{t.Fatal(e)}
 if e=tx.Commit();e!=nil{t.Fatal(e)}
 if _,e=db.ExecContext(ctx,"ANALYZE smoke_signals.publications");e!=nil{t.Fatal(e)}
 // Use actual application transactions, not synthetic success counters.
 var wg sync.WaitGroup;var mu sync.Mutex;var writes,reads []time.Duration
 errs:=make(chan error,16);start:=make(chan struct{})
 for _,actor:=range actors{wg.Add(1);go func(actor string){defer wg.Done();<-start
  for j:=0;j<8;j++{begin:=time.Now();id,e:=newSignalID();if e!=nil{errs<-e;return}
   d,e:=h.ApplySignal(ctx,actor,SignalCommand{CommandID:id,Action:"create",Audience:"public",Parts:[]string{fmt.Sprintf("capacity live %d #%s",j,tag)}});if e!=nil{errs<-e;return}
   id,e=newSignalID();if e!=nil{errs<-e;return};p,e:=h.ApplySignal(ctx,actor,SignalCommand{CommandID:id,Action:"publish",ID:d.ID,Revision:d.Revision});if e!=nil||p.State!="published"{errs<-fmt.Errorf("publish: %v %s",e,p.State);return}
   mu.Lock();writes=append(writes,time.Since(begin));mu.Unlock()
  }
 }(actor)}
 for i:=0;i<4;i++{wg.Add(1);go func(actor string){defer wg.Done();<-start
  for j:=0;j<6;j++{mode,q:="latest","";if j%3==1{mode,q="search","capacity live"}else if j%3==2{mode,q="topic",tag}
   begin:=time.Now();qctx,done:=context.WithTimeout(ctx,8*time.Second);p,e:=h.feed(qctx,actor,FeedRequest{Mode:mode,Query:q,Limit:20});done();if e!=nil||len(p.Items)>20{errs<-fmt.Errorf("feed %s: %v",mode,e);return}
   mu.Lock();reads=append(reads,time.Since(begin));mu.Unlock()
  }
 }(actors[i])}
 close(start);wg.Wait();close(errs);for e:=range errs{t.Error(e)}
 if t.Failed(){return}
 if len(writes)!=96||len(reads)!=24{t.Fatal("workload incomplete",len(writes),len(reads))}
 wp,rp:=ss18P95(writes),ss18P95(reads);t.Logf("SS18_CAPACITY writers=12 concurrent_readers=4 historical_rows=1000 live_publications=%d feed_reads=%d publication_pair_p95_ms=%d feed_p95_ms=%d",len(writes),len(reads),wp.Milliseconds(),rp.Milliseconds())
 if wp>5*time.Second||rp>5*time.Second{t.Fatal("capacity p95 target exceeded",wp,rp)}
 for _,mode:=range []string{"topic","search"}{q:=tag;seen:=map[string]bool{};cursor:=""
  for page:=0;page<12;page++{p,e:=h.feed(ctx,actors[0],FeedRequest{Mode:mode,Query:q,Cursor:cursor,Limit:13});if e!=nil{t.Fatal(e)}
   for _,item:=range p.Items{if seen[item.Signal.ID]{t.Fatal("duplicate page item")};seen[item.Signal.ID]=true}
   cursor=p.Next;if cursor==""{break}
  };if len(seen)!=96||cursor!=""{t.Fatal("incomplete keyset pagination",mode,len(seen),cursor)}
 }
 literal:=ss06Post(t,db,actors[1],"public","literal %_ needle #uniquess18index "+tag);_=ss06Post(t,db,actors[2],"public","literal ab needle "+tag)
 p,e:=h.feed(ctx,actors[0],FeedRequest{Mode:"search",Query:"%_",Limit:50});if e!=nil||!containsFeed(p,literal.ID){t.Fatal("literal search",e)}
 for _,v:=range p.Items{if !strings.Contains(v.Signal.Parts[0].Text,"%_"){t.Fatal("wildcard interpreted as syntax")}}
 // Flush GIN pending lists and refresh statistics before testing selective
 // index paths. A planner may legitimately avoid GIN for a common tag.
 if _,e=db.ExecContext(ctx,"VACUUM (ANALYZE) smoke_signals.publications");e!=nil{t.Fatal(e)}
 // The index access paths must be usable; privacy is still checked by the
 // original visibility predicate in the real feed queries above.
 tx,e=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();if _,e=tx.ExecContext(ctx,"SET LOCAL enable_seqscan=off");e!=nil{t.Fatal(e)}
 for _,v:=range []struct{query,index string}{
  {`EXPLAIN (FORMAT JSON) SELECT id FROM smoke_signals.publications WHERE state='published' AND smoke_signals.feed_search_text(parts) LIKE '%uniquess18index%'`,"ss_feed_search_trgm"},
  {`EXPLAIN (FORMAT JSON) SELECT id FROM smoke_signals.publications WHERE state='published' AND smoke_signals.feed_tags(parts) @> ARRAY['uniquess18index']::text[]`,"ss_feed_tags_gin"},
 }{var plan string;if e=tx.QueryRowContext(ctx,v.query).Scan(&plan);e!=nil||!strings.Contains(plan,v.index){t.Fatal("index access path",v.index,plan,e)};t.Logf("SS18_INDEX %s available",v.index)}
}

func TestSS18MediaCapacity(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 db:=ss04DB(t);g,e:=gateway.New(gateway.Config{AppID:AppID,DB:db,ClientSecret:bytes.Repeat([]byte{7},32),SessionKey:bytes.Repeat([]byte{8},32),TrustedTLSProxy:true});if e!=nil{t.Fatal(e)}
 h,e:=New(db,g);if e!=nil{t.Fatal(e)}
 // Incompressible, deterministic fixture exercises multiple persisted chunks.
 im:=image.NewNRGBA(image.Rect(0,0,512,512));rng:=rand.New(rand.NewSource(420));if _,e=rng.Read(im.Pix);e!=nil{t.Fatal(e)};for i:=3;i<len(im.Pix);i+=4{im.Pix[i]=255};var encoded bytes.Buffer;if e=png.Encode(&encoded,im);e!=nil{t.Fatal(e)};raw:=encoded.Bytes();if len(raw)<=3*256*1024{t.Fatal("fixture does not span four chunks",len(raw))};type asset struct{a,id,p string};items:=make([]asset,4)
 for i:=range items{a:=ss04Profile(t,db,true);p:=ss04Draft(t,db,a,"public","media capacity");id:=ss04ID(t);if e=h.startUpload(ctx,a,p.ID,UploadInput{ID:id,MIME:"image/png",Size:len(raw),SHA256:digestBytes(raw),Alt:"capacity fixture"});e!=nil{t.Fatal(e)};items[i]=asset{a,id,p.ID}}
 var wg sync.WaitGroup;errs:=make(chan error,4)
 for _,v:=range items{wg.Add(1);go func(v asset){defer wg.Done();for offset:=0;offset<len(raw);{end:=offset+256*1024;if end>len(raw){end=len(raw)};n,e:=h.uploadChunk(ctx,v.a,v.id,offset,raw[offset:end]);if e!=nil||n!=end{errs<-fmt.Errorf("chunk %d: %v",n,e);return};offset=n}}(v)};wg.Wait();close(errs);for e:=range errs{t.Error(e)};if t.Failed(){return}
 // Two scanners at a time is the existing explicit sanitizer envelope.
 for i:=0;i<len(items);i+=2{errs:=make(chan error,2);begin:=time.Now();for _,v:=range items[i:i+2]{wg.Add(1);go func(v asset){defer wg.Done();errs<-h.finishUpload(ctx,v.a,v.id)}(v)};wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal(e)}};if time.Since(begin)>45*time.Second{t.Fatal("media processing target exceeded")}}
 for _,v:=range items{s,e:=h.Signal(ctx,v.a,v.p);if e!=nil{t.Fatal(e)};ss04Publish(t,db,v.a,s)}
 errs=make(chan error,4);begin:=time.Now();for _,v:=range items{wg.Add(1);go func(v asset){defer wg.Done()
  w:=httptest.NewRecorder();r:=httptest.NewRequest("GET",Origin+"/api/v1/rich/uploads/"+v.id+"/content",nil);h.ServeHTTP(w,r)
  var hash string;if e:=db.QueryRowContext(ctx,"SELECT content_sha FROM smoke_signals.rich_uploads WHERE id=$1",v.id).Scan(&hash);e!=nil||w.Code!=200||digestBytes(w.Body.Bytes())!=hash{errs<-fmt.Errorf("media read %d: %v",w.Code,e)}
 }(v)};wg.Wait();close(errs);for e:=range errs{t.Error(e)};if time.Since(begin)>5*time.Second{t.Fatal("media retrieval target exceeded")}
 t.Logf("SS18_MEDIA concurrent_uploads=4 concurrent_scanners=2 concurrent_retrievals=4 input_bytes_per_asset=%d aggregate_input_bytes=%d retrieval_batch_ms=%d",len(raw),4*len(raw),time.Since(begin).Milliseconds())
}
