//go:build ss04_integration
package smokesignals
import("bytes";"context";"database/sql";"errors";"image";"image/color";"image/gif";"image/png";"os";"os/exec";"strings";"sync";"testing")
func ss07PNG(t *testing.T)[]byte{t.Helper();im:=image.NewNRGBA(image.Rect(0,0,64,32));im.Set(2,2,color.RGBA{0,200,20,255});var b bytes.Buffer;if e:=png.Encode(&b,im);e!=nil{t.Fatal(e)};return b.Bytes()}
func TestSS07ScannerGate(t *testing.T){
 ctx:=context.Background();id:=ss04ID(t);raw:=ss07PNG(t)
 if e:=scanRich(ctx,id,"image/png",raw);e!=nil{t.Fatal("clean fixture",e)}
 bad:=[]byte("SS07-QUALIFICATION-REJECT-MARKER-DO-NOT-ACCEPT")
 if e:=scanRich(ctx,id,"image/png",bad);!errors.Is(e,ErrSignalInput){t.Fatal("scanner did not reject fixture signature",e)}
 if e:=scanRich(ctx,id,"video/mp4",bad);!errors.Is(e,ErrSignalInput){t.Fatal("420Media quarantine gate did not reject fixture signature",e)}
 t.Setenv("SS_MEDIA_SCAN_DB",t.TempDir()+"/missing.ndb")
 if e:=scanRich(ctx,id,"image/png",raw);e==nil{t.Fatal("missing scanner definitions accepted")}
}
func TestSS07MediaSanitization(t *testing.T){
 ctx:=context.Background();raw:=ss07PNG(t)
 b,thumb,e:=sanitizeRich(ctx,"image/png",raw);if e!=nil||len(b)==0||len(thumb)==0{t.Fatal("PNG",e)}
 if _,_,e=sanitizeRich(ctx,"image/png",append(append([]byte{},raw...),[]byte("MZ executable")...));e==nil{t.Fatal("appended executable accepted")}
 if _,_,e=sanitizeRich(ctx,"image/jpeg",raw);e==nil{t.Fatal("wrong MIME")}
 if _,_,e=sanitizeRich(ctx,"image/svg+xml",[]byte("<svg onload='alert(1)'/>"));e==nil{t.Fatal("executable format")}
 p:=image.NewPaletted(image.Rect(0,0,10,10),color.Palette{color.Black,color.White})
 var g bytes.Buffer;if e=gif.EncodeAll(&g,&gif.GIF{Image:[]*image.Paletted{p,p},Delay:[]int{10,10}});e!=nil{t.Fatal(e)}
 b,thumb,e=sanitizeRich(ctx,"image/gif",g.Bytes());if e!=nil{t.Fatal("GIF",e)};decoded,e:=gif.DecodeAll(bytes.NewReader(b));if e!=nil||len(decoded.Image)!=2||len(thumb)==0{t.Fatal("GIF frames",e)}
 if _,_,e=sanitizeRich(ctx,"image/gif",append(g.Bytes(),1));e==nil{t.Fatal("trailing GIF data")}
 // Generate a real short seekable fast-start source using a fixed local fixture.
 dest:=t.TempDir()+"/source.mp4"
 cmd:=exec.Command("ffmpeg","-nostdin","-v","error","-f","lavfi","-i","color=c=green:s=64x64:r=24","-t","1","-c:v","libx264","-threads","1","-pix_fmt","yuv420p","-movflags","+faststart","-metadata","location=+12.0000+020.0000/","-y",dest)
 if out,e:=cmd.CombinedOutput();e!=nil{t.Fatal("video fixture",e,string(out))}
 raw,e=os.ReadFile(dest);if e!=nil{t.Fatal(e)}
 b,thumb,e=sanitizeRich(ctx,"video/mp4",raw);if e!=nil||len(b)==0||len(thumb)==0{t.Fatal("video transcode",e)}
 if bytes.Contains(b,[]byte("+12.0000+020.0000")){t.Fatal("location survived")}
 if _,_,e=sanitizeRich(ctx,"video/mp4",[]byte("https://example.org/evil.mp4"));e==nil{t.Fatal("remote reference")}
}
func TestSS07RichLifecycle(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};a,b,c:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 if !validParts([]string{strings.Repeat("🌿",420)},false)||validParts([]string{strings.Repeat("🌿",421)},false){t.Fatal("420 Unicode limit")}
 draft:=ss04Draft(t,db,a,"followers","")
 rich:=RichInput{Revision:draft.Revision,Title:"Article",Article:strings.Repeat("Long form ",120),Warning:"Sensitive content",PollOptions:[]string{"Yes","No"},PollSeconds:60}
 if e:=h.setRich(ctx,b,draft.ID,rich);!errors.Is(e,ErrSignalForbidden){t.Fatal("foreign edit",e)}
 if e:=h.setRich(ctx,a,draft.ID,rich);e!=nil{t.Fatal(e)}
 if e:=h.setRich(ctx,a,draft.ID,rich);!errors.Is(e,ErrSignalConflict){t.Fatal("stale rich edit",e)}
 if _,e:=h.richView(ctx,b,draft.ID);!errors.Is(e,sql.ErrNoRows){t.Fatal("draft leak",e)}
 raw:=ss07PNG(t);up:=UploadInput{ID:ss04ID(t),MIME:"image/png",Size:len(raw),SHA256:digestBytes(raw),Alt:"Green photograph"}
 if e:=h.startUpload(ctx,a,draft.ID,up);e!=nil{t.Fatal(e)}
 if e:=h.startUpload(ctx,a,draft.ID,up);e!=nil{t.Fatal("retry",e)}
 mid:=len(raw)/2;n,e:=h.uploadChunk(ctx,a,up.ID,0,raw[:mid]);if e!=nil||n!=mid{t.Fatal(n,e)}
 if _,e=h.uploadChunk(ctx,b,up.ID,mid,raw[mid:]);!errors.Is(e,ErrSignalForbidden){t.Fatal("foreign upload",e)}
 if _,e=h.uploadChunk(ctx,a,up.ID,mid+1,raw[mid:]);e==nil{t.Fatal("noncontiguous")}
 // Fresh DB handle simulates restart and persisted chunk receipt.
 fresh:=ss04DB(t);restarted:=&Handler{db:fresh};view,e:=restarted.richView(ctx,a,draft.ID);if e!=nil||len(view.Attachments)!=1||view.Attachments[0].Offset!=mid{t.Fatal("resume",view,e)}
 current,e:=h.Signal(ctx,a,draft.ID);if e!=nil{t.Fatal(e)}
 if _,e=applySignal(ctx,db,a,SignalCommand{CommandID:ss04ID(t),Action:"publish",ID:draft.ID,Revision:current.Revision});!errors.Is(e,ErrSignalConflict){t.Fatal("unfinished publish",e)}
 n,e=restarted.uploadChunk(ctx,a,up.ID,0,raw[:mid]);if e!=nil||n!=mid{t.Fatal("chunk retry",n,e)}
 if _,e=restarted.uploadChunk(ctx,a,up.ID,mid,raw[mid:]);e!=nil{t.Fatal(e)}
 if e=restarted.finishUpload(ctx,a,up.ID);e!=nil{t.Fatal(e)}
 if e=restarted.finishUpload(ctx,a,up.ID);e!=nil{t.Fatal("finish retry",e)}
 up2:=up;up2.ID=ss04ID(t);up2.Alt="Second photograph";if e=h.startUpload(ctx,a,draft.ID,up2);e!=nil{t.Fatal(e)}
 if _,e=h.uploadChunk(ctx,a,up2.ID,0,raw);e!=nil{t.Fatal(e)};if e=h.finishUpload(ctx,a,up2.ID);e!=nil{t.Fatal(e)}
 current,e=h.Signal(ctx,a,draft.ID);if e!=nil{t.Fatal(e)};published:=ss04Publish(t,db,a,current)
 if !published.HasRich||published.ContentWarning!=rich.Warning{t.Fatal("projection",published)}
 if _,e=h.richView(ctx,"",draft.ID);!errors.Is(e,sql.ErrNoRows){t.Fatal("restricted media guest",e)}
 ss05Apply(t,db,b,"follow",ss05Handle(a),"","")
 view,e=h.richView(ctx,b,draft.ID);if e!=nil||len(view.Attachments)!=2||view.Article!=rich.Article||!view.PollOpen{t.Fatal("rich view",view,e)}
 if e=h.vote(ctx,c,draft.ID,0);!errors.Is(e,ErrSignalForbidden){t.Fatal("unauthorized vote",e)}
 var wg sync.WaitGroup;results:=make(chan error,2)
 for i:=0;i<2;i++{wg.Add(1);go func(){defer wg.Done();results<-h.vote(ctx,b,draft.ID,0)}()};wg.Wait();close(results)
 ok,conflict:=0,0;for e=range results{if e==nil{ok++}else if errors.Is(e,ErrSignalConflict){conflict++}else{t.Fatal(e)}};if ok!=1||conflict!=1{t.Fatal("vote concurrency")}
 view,e=h.richView(ctx,b,draft.ID);if e!=nil||view.PollCounts[0]!=1||view.MyVote==nil||*view.MyVote!=0{t.Fatal("vote projection",view,e)}
 ss05Apply(t,db,a,"block",ss05Handle(b),"","");if _,e=h.richView(ctx,b,draft.ID);!errors.Is(e,sql.ErrNoRows){t.Fatal("blocked media",e)}
 if _,e=db.Exec("UPDATE smoke_signals.publications SET published_at=clock_timestamp()-interval '2 minutes' WHERE id=$1",draft.ID);e!=nil{t.Fatal(e)}
 if e=h.vote(ctx,a,draft.ID,1);!errors.Is(e,ErrSignalForbidden){t.Fatal("closed poll vote",e)}
 latest,e:=h.Signal(ctx,a,draft.ID);if e!=nil{t.Fatal(e)}
 _=ss04Command(t,db,a,SignalCommand{Action:"delete",ID:draft.ID,Revision:latest.Revision})
 for _,table:=range []string{"rich_content","rich_uploads","poll_votes"}{var count int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals."+table+" WHERE publication_id=$1",draft.ID).Scan(&count);e!=nil||count!=0{t.Fatal("erasure",table,count,e)}}
}
func TestSS07IntegrityAndRetention(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};a:=ss04Profile(t,db,true);s:=ss04Draft(t,db,a,"public","upload")
 raw:=ss07PNG(t);up:=UploadInput{ID:ss04ID(t),MIME:"image/png",Size:len(raw),SHA256:strings.Repeat("0",64),Alt:"Integrity"}
 if e:=h.startUpload(ctx,a,s.ID,up);e!=nil{t.Fatal(e)};if _,e:=h.uploadChunk(ctx,a,up.ID,0,raw);e!=nil{t.Fatal(e)}
 if e:=h.finishUpload(ctx,a,up.ID);!errors.Is(e,ErrSignalConflict){t.Fatal("hash mismatch",e)}
 if _,e:=db.Exec("UPDATE smoke_signals.rich_uploads SET created_at=clock_timestamp()-interval '25 hours' WHERE id=$1",up.ID);e!=nil{t.Fatal(e)}
 if e:=PurgeRichUploads(ctx,db);e!=nil{t.Fatal(e)}
 var count int;if e:=db.QueryRow("SELECT count(*) FROM smoke_signals.rich_uploads WHERE id=$1",up.ID).Scan(&count);e!=nil||count!=0{t.Fatal("expiry",e,count)}
}
