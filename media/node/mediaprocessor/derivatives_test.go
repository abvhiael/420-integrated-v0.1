package mediaprocessor

import (
 "context"
 "io"
 "errors"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "testing"
 "time"

 "github.com/420integrated/420-integrated/media/security"
)

func derivativeFixture(t *testing.T)(*IsolatedExecutor,string,*dt09Scanner){
 t.Helper()
 image:=os.Getenv("DT09_CODEC_IMAGE")
 if image==""{t.Skip("requires immutable local codec image")}
 root:=t.TempDir()
 if err:=os.Chmod(root,0700);err!=nil{t.Fatal(err)}
 src:=filepath.Join(root,"source.mp4")
 cmd:=exec.Command("ffmpeg","-nostdin","-hide_banner","-loglevel","error","-f","lavfi","-i","color=c=green:s=160x120:r=10","-f","lavfi","-i","sine=frequency=440:sample_rate=44100","-t","2","-c:v","libx264","-c:a","aac","-pix_fmt","yuv420p","-y",src)
 if b,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("fixture: %v %s",err,b)}
 if err:=os.Chmod(src,0600);err!=nil{t.Fatal(err)}
 scanner:=&dt09Scanner{}
 e,err:=NewIsolatedExecutor(dt09Config(root,image,strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid())),scanner)
 if err!=nil{t.Fatal(err)}
 // Diagnostics are restricted to this generated, non-user fixture.
 run:=e.run
 e.run=func(ctx context.Context,bin string,args []string,out,stderr io.Writer)error{
  var diagnostic boundedProbe
  err:=run(ctx,bin,args,out,&diagnostic)
  if err!=nil{t.Logf("fixture codec failure: %v: %s",err,diagnostic.String())}
  return err
 }
 return e,src,scanner
}

func TestDT09ActualDerivatives(t *testing.T){
 e,src,scanner:=derivativeFixture(t)
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 set,err:=e.GenerateDerivatives(ctx,src)
 if err!=nil{t.Fatal(err)}
 if len(set.Items)!=3||len(set.EvidenceSHA256)!=64||scanner.seen!=4{t.Fatalf("invalid derivative receipt: %+v scans=%d",set,scanner.seen)}
 for i,kind:=range []string{"thumbnail","poster","preview"}{
  item:=set.Items[i]
  if item.Kind!=kind||item.Size==0||len(item.SHA256)!=64{t.Fatalf("invalid item: %+v",item)}
  st,err:=os.Stat(item.Path);if err!=nil||uint64(st.Size())!=item.Size||st.Mode().Perm()&0077!=0{t.Fatal("incorrect staged artifact")}
 }
 if set.Items[2].DurationSeconds<=0||set.Items[2].DurationSeconds>2.5{t.Fatal("preview duration mismatch")}
 scanner.reject=true
 if _,err=e.GenerateDerivatives(ctx,src);!errors.Is(err,security.ErrContentQuarantined){t.Fatalf("quarantine: %v",err)}
 entries,err:=os.ReadDir(e.cfg.Root);if err!=nil{t.Fatal(err)}
 count:=0;for _,entry:=range entries{if strings.HasPrefix(entry.Name(),"derivatives-"){count++}}
 if count!=1{t.Fatal("failed processing left staged derivatives")}
}

func TestDT09RemainingCodecMatrix(t *testing.T){
 e,src,_:=derivativeFixture(t)
 for _,container:=range []string{"mp4","webm","matroska","mpegts"}{
  for _,video:=range []string{"h264","h265","av1","vp9"}{
   for _,audio:=range []string{"aac","opus"}{
    p:=profile(id(1));p.Width=160;p.Height=120;p.VideoBitrate="128k";p.AudioBitrate="64k";p.Container=container;p.VideoCodec=video;p.AudioCodec=audio
    if !isolatedProfile(p)||(container=="mp4"&&video=="h264"&&audio=="aac")||(container=="webm"&&video=="vp9"&&audio=="opus"){continue}
    name:=container+"-"+video+"-"+audio
    t.Run(name,func(t *testing.T){
     _,args,err:=command(p,src,filepath.Join(e.cfg.Root,name));if err!=nil{t.Fatal(err)}
     ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
     evidence,err:=e.RunVerified(ctx,"ffmpeg",args)
     if err!=nil||evidence==([32]byte{}){t.Fatalf("codec qualification: %v",err)}
    })
   }
  }
 }
}
