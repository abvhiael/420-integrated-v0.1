package mediaprocessor

import (
 "context"
 "bytes"
 "os"
 "path/filepath"
 "time"
)

// NormalizeBroadcastClip accepts an independent short browser WebM recording.
// MediaRecorder may omit a duration field; the isolated decoder produces
// a bounded, independently playable MP4. No external media URI is accepted.
func(e *IsolatedExecutor) NormalizeBroadcastClip(ctx context.Context,raw []byte)([]byte,error){
 if e==nil||len(raw)<32||len(raw)>48<<10||!bytes.Equal(raw[:4],[]byte{0x1a,0x45,0xdf,0xa3})||e.cfg.MaxInputBytes<uint64(len(raw)){return nil,ErrUnsafeArtifact}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 dir,err:=os.MkdirTemp(e.cfg.Root,"broadcast-");if err!=nil{return nil,err};defer os.RemoveAll(dir)
 in,out:=filepath.Join(dir,"clip.webm"),filepath.Join(dir,"clip.mp4")
 if err=os.WriteFile(in,raw,0600);err!=nil{return nil,err}
 if _,err=e.path(out,true);err!=nil{return nil,err}
 digest,n,err:=hashArtifact(ctx,in,48<<10);if err!=nil{return nil,err}
 if err=e.scan(ctx,in,digest,n);err!=nil{return nil,err}
 if current,_,err:=hashArtifact(ctx,in,48<<10);err!=nil||current!=digest{return nil,ErrUnsafeArtifact}
 // Fixed argv, no shell, no network, unprivileged resource-bounded container.
 args:=[]string{"-nostdin","-hide_banner","-loglevel","error","-xerror","-y","-protocol_whitelist","file","-err_detect","explode","-f","webm","-i","/input","-map","0:v:0","-map","0:a:0?","-sn","-dn","-map_metadata","-1","-map_chapters","-1","-t","4","-vf","scale=320:180","-r","15","-threads","1","-pix_fmt","yuv420p","-c:v","libx264","-preset","ultrafast","-b:v","180k","-maxrate","220k","-bufsize","220k","-c:a","aac","-b:a","32k","-movflags","+faststart","-f","mp4","/output"}
 if err=e.container(ctx,"ffmpeg",in,out,args,nil);err!=nil{return nil,err}
 if current,_,err:=hashArtifact(ctx,in,48<<10);err!=nil||current!=digest{return nil,ErrUnsafeArtifact}
 d,n,err:=hashArtifact(ctx,out,256<<10);if err!=nil{return nil,err}
 if err=e.scan(ctx,out,d,n);err!=nil{return nil,err}
 p,duration,err:=e.probe(ctx,out);if err!=nil||duration<0.3||duration>4.2{return nil,ErrUnsafeArtifact}
 v,a:=0,0
 for _,s:=range p.Streams{switch s.Type{case "video":v++;if s.Codec!="h264"||s.Width!=320||s.Height!=180{return nil,ErrUnsafeArtifact};case "audio":a++;if s.Codec!="aac"{return nil,ErrUnsafeArtifact};default:return nil,ErrUnsafeArtifact}}
 if v!=1||a>1{return nil,ErrUnsafeArtifact}
 if current,_,err:=hashArtifact(ctx,out,256<<10);err!=nil||current!=d{return nil,ErrUnsafeArtifact}
 b,err:=os.ReadFile(out);if err!=nil||uint64(len(b))!=n{return nil,ErrUnsafeArtifact};return b,ctx.Err()
}
