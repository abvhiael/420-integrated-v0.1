package mediaprocessor

import (
 "context"
 "errors"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "testing"
 "time"

 "github.com/420integrated/420-integrated/media/security"
)

type dt09Scanner struct{reject bool;seen int}
func(s *dt09Scanner)Scan(_ context.Context,i security.Inspection)(security.ScanResult,error){
 s.seen++
 if i.SizeBytes==0||len(i.SHA256)!=64{return security.ScanResult{},security.ErrInvalidMedia}
 if s.reject{return security.ScanResult{Verdict:security.ScanQuarantine,ScannerID:"fixture"},nil}
 return security.ScanResult{Verdict:security.ScanClean,ScannerID:"fixture"},nil
}
func dt09Config(root,image,user string)IsolatedConfig{return IsolatedConfig{Root:root,Image:image,User:user,CPUs:1,Pids:64,MemoryBytes:512<<20,TempBytes:16<<20,MaxInputBytes:16<<20,MaxOutputBytes:16<<20,MaxMediaSeconds:30}}

func TestDT09IsolatedPolicyAndQuarantineBeforeParser(t *testing.T){
 root:=t.TempDir();if err:=os.Chmod(root,0700);err!=nil{t.Fatal(err)};scanner:=&dt09Scanner{reject:true};cfg:=dt09Config(root,"sha256:"+strings.Repeat("a",64),"65532:65532")
 e,err:=NewIsolatedExecutor(cfg,scanner);if err!=nil{t.Fatal(err)}
 e.run=func(context.Context,string,[]string,io.Writer,io.Writer)error{t.Fatal("quarantined source reached codec");return nil}
 in,out:=filepath.Join(root,"in"),filepath.Join(root,"out")
 if err=os.WriteFile(in,[]byte("unsafe fixture"),0600);err!=nil{t.Fatal(err)}
 p:=profile(id(1));_,args,err:=command(p,in,out);if err!=nil{t.Fatal(err)}
 if _,err=e.RunVerified(context.Background(),"ffmpeg",args);!errors.Is(err,security.ErrContentQuarantined){t.Fatalf("unexpected %v",err)}
 cfg.User="0:0";if _,err=NewIsolatedExecutor(cfg,scanner);!errors.Is(err,ErrIsolationPolicy){t.Fatal("root accepted")}
 cfg.User="65532:65532";cfg.Image="latest";if _,err=NewIsolatedExecutor(cfg,scanner);!errors.Is(err,ErrIsolationPolicy){t.Fatal("mutable image accepted")}
 p.Container="webm";if isolatedProfile(p){t.Fatal("H264/AAC webm accepted")}
}
func TestDT09IsolatedRejectsRemoteAndSymlinkInput(t *testing.T){
 root:=t.TempDir();if err:=os.Chmod(root,0700);err!=nil{t.Fatal(err)};e,err:=NewIsolatedExecutor(dt09Config(root,"sha256:"+strings.Repeat("b",64),"65532:65532"),&dt09Scanner{});if err!=nil{t.Fatal(err)}
 if _,err=e.path("https://example.org/a.mp4",false);err==nil{t.Fatal("network input accepted")}
 outside:=filepath.Join(t.TempDir(),"outside");if err=os.WriteFile(outside,[]byte("x"),0600);err!=nil{t.Fatal(err)}
 link:=filepath.Join(root,"link");if err=os.Symlink(outside,link);err!=nil{t.Fatal(err)}
 if _,err=e.path(link,false);err==nil{t.Fatal("symlink accepted")}
}

func TestDT09ActualIsolatedCodecs(t *testing.T){
 image:=os.Getenv("DT09_CODEC_IMAGE");if image==""{t.Skip("requires a locally built immutable codec image")}
 if os.Getuid()==0||os.Getgid()==0{t.Fatal("qualification requires non-root host user")}
 root:=t.TempDir();if err:=os.Chmod(root,0700);err!=nil{t.Fatal(err)};source:=filepath.Join(root,"source.mp4")
 cmd:=exec.Command("ffmpeg","-nostdin","-hide_banner","-loglevel","error","-f","lavfi","-i","color=c=green:s=160x120:r=10","-f","lavfi","-i","sine=frequency=440:sample_rate=44100","-t","1","-c:v","libx264","-c:a","aac","-pix_fmt","yuv420p","-y",source)
 if output,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("fixture encode: %v %s",err,output)}
 if err:=os.Chmod(source,0600);err!=nil{t.Fatal(err)}
 scanner:=&dt09Scanner{};e,err:=NewIsolatedExecutor(dt09Config(root,image,strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid())),scanner);if err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{name,video,audio,container string}{{"mp4","h264","aac","mp4"},{"webm","vp9","opus","webm"}}{
  t.Run(tc.name,func(t *testing.T){
   p:=profile(id(1));p.Width=160;p.Height=120;p.VideoBitrate="128k";p.AudioBitrate="64k";p.VideoCodec=tc.video;p.AudioCodec=tc.audio;p.Container=tc.container
   dest:=filepath.Join(root,"out."+tc.name);_,args,err:=command(p,source,dest);if err!=nil{t.Fatal(err)}
   ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
   evidence,err:=e.RunVerified(ctx,"ffmpeg",args);if err!=nil{t.Fatal(err)}
   if evidence==([32]byte{}){t.Fatal("no processing evidence")}
  })
 }
 if scanner.seen!=4{t.Fatalf("expected source and output scans per codec; got %d",scanner.seen)}
}
