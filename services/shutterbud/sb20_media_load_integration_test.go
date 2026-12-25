//go:build sb20_integration

package shutterbud

import (
 "bytes"
 "context"
 "fmt"
 "image"
 "image/png"
 "math/rand"
 "net/http/httptest"
 "sort"
 "sync"
 "testing"
 "time"
)

func TestSB20ActualConcurrentMediaPublication(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 admin,db:=sb20DB(t)
 const actors=8
 const perActor=4
 h:=&Handler{db:db}
 for i:=1;i<=actors;i++{if _,e:=admin.ExecContext(ctx,"INSERT INTO shutterbud.profiles(subject,handle,display_name,public,discoverable) VALUES($1,$2,'SB20 media',true,true)",sb20ID(i),fmt.Sprintf("sb20_media_%02d",i));e!=nil{t.Fatal(e)}}
 rev:=func(id string)(int64,error){var r int64;e:=db.QueryRowContext(ctx,"SELECT revision FROM shutterbud.posts WHERE id=$1",id).Scan(&r);return r,e}
 publish:=func(i int)error{
  actor:=sb20ID(i)
  rng:=rand.New(rand.NewSource(int64(i)))
  for j:=0;j<perActor;j++{
   n:=i*100+j;id:=sb20ID(10000+n)
   if e:=applyPublication(ctx,db,actor,pubCommand{ID:id,Action:"create",Audience:"public",Caption:"media load"},nil);e!=nil{return e}
   im:=image.NewRGBA(image.Rect(0,0,256,256))
   for k:=0;k<len(im.Pix);k+=4{im.Pix[k]=byte(rng.Intn(256));im.Pix[k+1]=byte(rng.Intn(256));im.Pix[k+2]=byte(rng.Intn(256));im.Pix[k+3]=255}
   var photo bytes.Buffer;if e:=png.Encode(&photo,im);e!=nil{return e}
   r,e:=rev(id);if e!=nil{return e}
   req:=httptest.NewRequest("PUT",Origin+pubPrefix+"posts/"+id+"/image/1",bytes.NewReader(photo.Bytes()))
   req.Header.Set("Content-Type","image/png");req.Header.Set("If-Match",fmt.Sprint(r))
   w:=httptest.NewRecorder();h.postImage(w,req,ctx,actor,id,1);if w.Code!=200{return fmt.Errorf("upload %d: %d %s",n,w.Code,w.Body.String())}
   r,e=rev(id);if e!=nil{return e}
   if e=applyPublication(ctx,db,actor,pubCommand{ID:sb20ID(20000+n),Action:"alt",Post:id,Revision:r,Slot:1,Alt:"Generated qualification photograph"},nil);e!=nil{return e}
   r,e=rev(id);if e!=nil{return e}
   c:=pubCommand{ID:sb20ID(30000+n),Action:"publish",Post:id,Revision:r}
   if e=applyPublication(ctx,db,actor,c,nil);e!=nil{return e}
   if e=applyPublication(ctx,db,actor,c,nil);e!=nil{return fmt.Errorf("publish replay: %w",e)}
   if _,e=h.feed(ctx,actor,"latest","","",25);e!=nil{return e}
  }
  return nil
 }
 start:=time.Now();var wg sync.WaitGroup;errs:=make(chan error,actors)
 for i:=1;i<=actors;i++{wg.Add(1);go func(i int){defer wg.Done();errs<-publish(i)}(i)}
 wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal(e)}}
 elapsed:=time.Since(start);if elapsed>45*time.Second{t.Fatal("local fixture publish budget",elapsed)}
 var count int;if e:=admin.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.posts WHERE state='published'").Scan(&count);e!=nil||count!=actors*perActor{t.Fatal("publication count",count,e)}
 // A separate viewer verifies each normalized image and engages while peers read.
 durations:=make(chan time.Duration,actors*perActor*2);errs=make(chan error,actors)
 read:=func(i int)error{
  viewer:=sb20ID(i%actors+1)
  for j:=0;j<perActor;j++{
   n:=i*100+j;id:=sb20ID(10000+n)
   var digest string;if e:=admin.QueryRowContext(ctx,"SELECT normalized_sha256 FROM shutterbud.post_images WHERE post_id=$1 AND slot=1",id).Scan(&digest);e!=nil{return e}
   for k:=0;k<2;k++{begin:=time.Now();w:=httptest.NewRecorder();h.postImage(w,httptest.NewRequest("GET",Origin+pubPrefix+"posts/"+id+"/image/1",nil),ctx,viewer,id,1);durations<-time.Since(begin);if w.Code!=200||digestVisual(w.Body.Bytes())!=digest{return fmt.Errorf("media retrieval %d: %d",n,w.Code)}}
   if e:=applyPublication(ctx,db,viewer,pubCommand{ID:sb20ID(40000+n),Action:"like",Post:id},nil);e!=nil{return e}
  }
  return nil
 }
 for i:=1;i<=actors;i++{wg.Add(1);go func(i int){defer wg.Done();errs<-read(i)}(i)}
 wg.Wait();close(errs);close(durations);for e:=range errs{if e!=nil{t.Fatal(e)}}
 var times []time.Duration;for d:=range durations{times=append(times,d)}
 if len(times)!=actors*perActor*2{t.Fatal("media read count",len(times))}
 sort.Slice(times,func(i,j int)bool{return times[i]<times[j]});p95:=times[(95*len(times)+99)/100-1]
 if p95>5*time.Second{t.Fatal("local fixture media p95 budget",p95)}
 t.Logf("SB20 %d actual uploads and publications, %d verified media reads, %d engagement commands; publication elapsed=%s media p95=%s",count,len(times),count,elapsed,p95)
}
