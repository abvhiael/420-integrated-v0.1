package mediaprocessor

import (
 "bytes"
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "math"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/media/security"
)

var (
 ErrIsolationPolicy = errors.New("420media processor: invalid isolation policy")
 ErrUnsafeArtifact = errors.New("420media processor: unsafe or unverified artifact")
 imagePattern = regexp.MustCompile("^(?:[a-zA-Z0-9._/:~-]+@)?sha256:[0-9a-f]{64}$")
 userPattern = regexp.MustCompile("^[1-9][0-9]{0,8}:[1-9][0-9]{0,8}$")
 bitratePattern = regexp.MustCompile("^[1-9][0-9]{0,5}k$")
)

// IsolatedConfig is trusted owner configuration, not API input. The immutable
// codec image must already exist locally. No network, credentials, Docker socket,
// host directory, or writable root filesystem is passed into the codec process.
type IsolatedConfig struct {
 Root, Image, User string
 CPUs, Pids int
 MemoryBytes, TempBytes, MaxInputBytes, MaxOutputBytes uint64
 MaxMediaSeconds int
}

type IsolatedExecutor struct {
 cfg IsolatedConfig
 scanner security.Scanner
 run func(context.Context,string,[]string,io.Writer,io.Writer)error
}

func NewIsolatedExecutor(c IsolatedConfig, scanner security.Scanner)(*IsolatedExecutor,error){
 if scanner==nil||!filepath.IsAbs(c.Root)||!imagePattern.MatchString(c.Image)||!userPattern.MatchString(c.User)||
 c.CPUs<1||c.CPUs>4||c.Pids<1||c.Pids>256||c.MemoryBytes<64<<20||c.MemoryBytes>8<<30||
 c.TempBytes<1<<20||c.TempBytes>256<<20||c.MaxInputBytes==0||c.MaxInputBytes>8<<30||
 c.MaxOutputBytes==0||c.MaxOutputBytes>8<<30||c.MaxMediaSeconds<1||c.MaxMediaSeconds>21600{
  return nil,ErrIsolationPolicy
 }
 c.Root=filepath.Clean(c.Root)
 canonical,err:=filepath.EvalSymlinks(c.Root)
 st,e:=os.Lstat(c.Root)
 if err!=nil||e!=nil||canonical!=c.Root||!st.IsDir()||st.Mode().Perm()&0077!=0||strings.ContainsAny(c.Root,",\r\n\x00\""){return nil,ErrIsolationPolicy}
 return &IsolatedExecutor{cfg:c,scanner:scanner,run:func(ctx context.Context,bin string,args []string,out,stderr io.Writer)error{
  cmd:=exec.CommandContext(ctx,bin,args...);cmd.Stdout=out;cmd.Stderr=stderr;return cmd.Run()
 }},nil
}

// NewIsolatedProcessor is the opt-in Media owner composition. The Resolver and
// Sink remain responsible for canonical input retrieval, authorization and
// canonical output commitment; this executor cannot publish or declare READY.
func NewIsolatedProcessor(cfg Config,resolver Resolver,sink Sink,iso IsolatedConfig,scanner security.Scanner)(*Processor,error){
 if cfg.FFmpegBinary!=""&&cfg.FFmpegBinary!="ffmpeg"{return nil,ErrIsolationPolicy}
 for _,p:=range cfg.Profiles{
  if p.Engine!=EngineFFmpeg||p.Mode!=ModeTranscode||!isolatedProfile(p){return nil,ErrUnsupportedProfile}
 }
 e,err:=NewIsolatedExecutor(iso,scanner);if err!=nil{return nil,err}
 return New(cfg,resolver,sink,e)
}

func isolatedProfile(p Profile)bool{
 if !validProfile(p)||p.VideoCodec==""||p.VideoCodec=="copy"||p.AudioCodec==""||p.AudioCodec=="copy"||
 p.Width>3840||p.Height>2160||p.Width%2!=0||p.Height%2!=0{return false}
 for _,b:=range []struct{value string;max int}{{p.VideoBitrate,100000},{p.AudioBitrate,512}}{
  if b.value!=""{if !bitratePattern.MatchString(b.value){return false};v,_:=strconv.Atoi(strings.TrimSuffix(b.value,"k"));if v>b.max{return false}}
 }
 switch p.Container{
 case "mp4":return (p.VideoCodec=="h264"||p.VideoCodec=="h265"||p.VideoCodec=="av1")&&p.AudioCodec=="aac"
 case "webm":return (p.VideoCodec=="vp9"||p.VideoCodec=="av1")&&p.AudioCodec=="opus"
 case "matroska":return true
 case "mpegts":return (p.VideoCodec=="h264"||p.VideoCodec=="h265")&&p.AudioCodec=="aac"
 }
 return false
}

func (e *IsolatedExecutor) path(raw string,output bool)(string,error){
 if strings.HasPrefix(raw,"file:"){
  if output{return "",ErrUnsafeArtifact}
  u,err:=url.Parse(raw);if err!=nil||u.Scheme!="file"||u.Host!=""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Opaque!=""{return "",ErrUnsafeArtifact};raw=u.Path
 }
 if !filepath.IsAbs(raw)||filepath.Clean(raw)!=raw||strings.ContainsAny(raw,",\r\n\x00\""){return "",ErrUnsafeArtifact}
 rel,err:=filepath.Rel(e.cfg.Root,raw)
 if err!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return "",ErrUnsafeArtifact}
 parent,err:=filepath.EvalSymlinks(filepath.Dir(raw));if err!=nil||parent!=filepath.Dir(raw){return "",ErrUnsafeArtifact}
 st,err:=os.Lstat(raw)
 if output&&errors.Is(err,os.ErrNotExist){
  f,createErr:=os.OpenFile(raw,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if createErr!=nil{return "",ErrUnsafeArtifact}
  if closeErr:=f.Close();closeErr!=nil{return "",ErrUnsafeArtifact}
  st,err=os.Lstat(raw)
 }
 if err!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()<0{return "",ErrUnsafeArtifact}
 if output&&st.Size()!=0{return "",ErrUnsafeArtifact}
 if !output&&(st.Size()==0||uint64(st.Size())>e.cfg.MaxInputBytes){return "",ErrUnsafeArtifact}
 return raw,nil
}

func hashArtifact(ctx context.Context,path string,max uint64)([32]byte,uint64,error){
 var result [32]byte
 st,err:=os.Lstat(path);if err!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()<=0||uint64(st.Size())>max{return result,0,ErrUnsafeArtifact}
 f,err:=os.Open(path);if err!=nil{return result,0,ErrUnsafeArtifact};defer f.Close()
 opened,err:=f.Stat();if err!=nil||!os.SameFile(st,opened){return result,0,ErrUnsafeArtifact}
 h:=sha256.New();var total uint64;buf:=make([]byte,64<<10)
 for{
  if err=ctx.Err();err!=nil{return result,0,err}
  n,readErr:=f.Read(buf)
  if n>0{total+=uint64(n);if total>max{return result,0,ErrUnsafeArtifact};_,_=h.Write(buf[:n])}
  if readErr==io.EOF{break};if readErr!=nil||n==0{return result,0,ErrUnsafeArtifact}
 }
 if total!=uint64(st.Size()){return result,0,ErrUnsafeArtifact}
 copy(result[:],h.Sum(nil));return result,total,nil
}

func (e *IsolatedExecutor) scan(ctx context.Context,path string,digest [32]byte,size uint64)error{
 result,err:=e.scanner.Scan(ctx,security.Inspection{AssetID:hex.EncodeToString(digest[:]),SourceRef:path,MimeType:"application/octet-stream",SizeBytes:size,SHA256:hex.EncodeToString(digest[:])})
 if err!=nil||ctx.Err()!=nil{return security.ErrScannerUnavailable}
 if result.Verdict==security.ScanQuarantine{return security.ErrContentQuarantined}
 if result.Verdict==security.ScanReject{return security.ErrContentRejected}
 if result.Verdict!=security.ScanClean||strings.TrimSpace(result.ScannerID)==""{return security.ErrScannerUnavailable}
 return nil
}

type boundedProbe struct{bytes.Buffer; overflow bool}
func (b *boundedProbe) Write(p []byte)(int,error){
 if len(p)>65536-b.Len(){b.overflow=true;return 0,ErrUnsafeArtifact};return b.Buffer.Write(p)
}

func (e *IsolatedExecutor) container(ctx context.Context,entry,input,output string,argv []string,stdout io.Writer)error{
 if ctx.Err()!=nil{return ctx.Err()}
 var id [12]byte;if _,err:=rand.Read(id[:]);err!=nil{return err};name:="media-codec-"+hex.EncodeToString(id[:])
 c:=e.cfg
 args:=[]string{"run","--rm","--pull","never","--name",name,"--network","none","--ipc","none","--read-only",
 "--cap-drop","ALL","--security-opt","no-new-privileges=true","--pids-limit",strconv.Itoa(c.Pids),
 "--memory",strconv.FormatUint(c.MemoryBytes,10),"--memory-swap",strconv.FormatUint(c.MemoryBytes,10),
 "--cpus",strconv.Itoa(c.CPUs),"--user",c.User,"--ulimit","core=0:0","--ulimit","nofile=256:256",
 "--ulimit",fmt.Sprintf("fsize=%d:%d",c.MaxOutputBytes,c.MaxOutputBytes),
 "--tmpfs",fmt.Sprintf("/tmp:rw,noexec,nosuid,nodev,size=%d",c.TempBytes),
 "--mount","type=bind,source="+input+",target=/input,readonly"}
 if output!=""{args=append(args,"--mount","type=bind,source="+output+",target=/output")}
 args=append(args,"--entrypoint",entry,c.Image);args=append(args,argv...)
 err:=e.run(ctx,"docker",args,stdout,io.Discard)
 if err!=nil||ctx.Err()!=nil{
  cleanup,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
  _=e.run(cleanup,"docker",[]string{"rm","-f",name},io.Discard,io.Discard)
  return ErrExecutionFailed
 }
 return nil
}

type streamProbe struct{Type string `json:"codec_type"`;Codec string `json:"codec_name"`;Width int `json:"width"`;Height int `json:"height"`}
type probeResult struct{Streams []streamProbe `json:"streams"`;Format struct{Duration string `json:"duration"`;Name string `json:"format_name"`} `json:"format"`}
func (e *IsolatedExecutor) probe(ctx context.Context,path string)(probeResult,float64,error){
 var p probeResult
 var out boundedProbe
 err:=e.container(ctx,"ffprobe",path,"",[]string{"-v","error","-protocol_whitelist","file","-show_entries","format=duration,format_name:stream=codec_type,codec_name,width,height","-of","json","/input"},&out)
 if err!=nil||out.overflow||json.Unmarshal(out.Bytes(),&p)!=nil||len(p.Streams)==0||len(p.Streams)>16{return p,0,ErrUnsafeArtifact}
 d,err:=strconv.ParseFloat(p.Format.Duration,64)
 if err!=nil||math.IsNaN(d)||math.IsInf(d,0)||d<=0||d>float64(e.cfg.MaxMediaSeconds){return p,0,ErrUnsafeArtifact}
 video:=false
 for _,s:=range p.Streams{if s.Type=="video"{if s.Width<=0||s.Height<=0||s.Width>7680||s.Height>4320{return p,0,ErrUnsafeArtifact};video=true}}
 if !video{return p,0,ErrUnsafeArtifact}
 return p,d,nil
}

// decodeArgs accepts only the static Processor command grammar. No requester
// can select a parser option, filter graph, network protocol, or output path.
func decodeArgs(args []string)(Profile,string,string,error){
 var p Profile
 if len(args)<12||strings.Join(args[:6]," ")!="-nostdin -hide_banner -loglevel warning -y -i"{return p,"","",ErrUnsupportedProfile}
 p.Engine=EngineFFmpeg;p.Mode=ModeTranscode
 source,dest:=args[6],args[len(args)-1]
 seen:=map[string]bool{}
 for i:=7;i<len(args)-1;i+=2{
  if i+1>=len(args)-1||seen[args[i]]{return p,"","",ErrUnsupportedProfile};seen[args[i]]=true
  v:=args[i+1]
  switch args[i]{
  case "-c:v":switch v{case "libx264":p.VideoCodec="h264";case "libx265":p.VideoCodec="h265";case "libaom-av1":p.VideoCodec="av1";case "libvpx-vp9":p.VideoCodec="vp9";default:return p,"","",ErrUnsupportedProfile}
  case "-c:a":switch v{case "aac":p.AudioCodec="aac";case "libopus":p.AudioCodec="opus";default:return p,"","",ErrUnsupportedProfile}
  case "-vf":n,err:=fmt.Sscanf(v,"scale=%d:%d",&p.Width,&p.Height);if err!=nil||n!=2||v!=fmt.Sprintf("scale=%d:%d",p.Width,p.Height){return p,"","",ErrUnsupportedProfile}
  case "-b:v":p.VideoBitrate=v
  case "-b:a":p.AudioBitrate=v
  case "-f":p.Container=v
  default:return p,"","",ErrUnsupportedProfile
  }
 }
 if !isolatedProfile(p){return p,"","",ErrUnsupportedProfile}
 return p,source,dest,nil
}

func (e *IsolatedExecutor) Run(ctx context.Context,binary string,args []string)error{_,err:=e.RunVerified(ctx,binary,args);return err}
func (e *IsolatedExecutor) RunVerified(ctx context.Context,binary string,args []string)([32]byte,error){
 var zero [32]byte
 if e==nil||binary!="ffmpeg"{return zero,ErrUnsupportedProfile}
 p,in,out,err:=decodeArgs(args);if err!=nil{return zero,err}
 in,err=e.path(in,false);if err!=nil{return zero,err}
 if in==out{return zero,ErrUnsafeArtifact}
 out,err=e.path(out,true);if err!=nil{return zero,err}
 source,size,err:=hashArtifact(ctx,in,e.cfg.MaxInputBytes);if err!=nil{return zero,err}
 if err=e.scan(ctx,in,source,size);err!=nil{return zero,err}
 if current,_,err:=hashArtifact(ctx,in,e.cfg.MaxInputBytes);err!=nil||current!=source{return zero,ErrUnsafeArtifact}
 input,duration,err:=e.probe(ctx,in);if err!=nil{return zero,err}
 sourceAudio:=false
 for _,s:=range input.Streams{if s.Type=="audio"{sourceAudio=true}}
 _,argv,err:=command(p,"/input","/output");if err!=nil{return zero,err}
 safe:=[]string{"-nostdin","-hide_banner","-loglevel","error","-xerror","-y","-protocol_whitelist","file","-err_detect","explode","-i","/input",
 "-map","0:v:0","-map","0:a:0?","-sn","-dn","-map_metadata","-1","-map_chapters","-1","-pix_fmt","yuv420p"}
 safe=append(safe,argv[7:]...)
 if err=e.container(ctx,"ffmpeg",in,out,safe,io.Discard);err!=nil{return zero,err}
 if current,_,err:=hashArtifact(ctx,in,e.cfg.MaxInputBytes);err!=nil||current!=source{return zero,ErrUnsafeArtifact}
 digest,size,err:=hashArtifact(ctx,out,e.cfg.MaxOutputBytes);if err!=nil{return zero,err}
 if err=e.scan(ctx,out,digest,size);err!=nil{return zero,err}
 result,outDuration,err:=e.probe(ctx,out)
 if err!=nil||math.Abs(duration-outDuration)>math.Max(1.0,duration*0.02){return zero,ErrUnsafeArtifact}
 video,audio:=0,0
 for _,s:=range result.Streams{
  switch s.Type{
  case "video":video++;expected:=p.VideoCodec;if expected=="h265"{expected="hevc"};if s.Codec!=expected||p.Width>0&&(s.Width!=p.Width||s.Height!=p.Height){return zero,ErrUnsafeArtifact}
  case "audio":audio++;if s.Codec!=p.AudioCodec{return zero,ErrUnsafeArtifact}
  default:return zero,ErrUnsafeArtifact
  }
 }
 if video!=1||audio>1||(sourceAudio&&audio!=1){return zero,ErrUnsafeArtifact}
 format:=result.Format.Name
 switch p.Container{
 case "mp4":if !strings.Contains(","+format+",",",mp4,"){return zero,ErrUnsafeArtifact}
 case "webm","matroska":if !strings.Contains(","+format+",",","+p.Container+","){return zero,ErrUnsafeArtifact}
 case "mpegts":if format!="mpegts"{return zero,ErrUnsafeArtifact}
 }
 if current,_,err:=hashArtifact(ctx,out,e.cfg.MaxOutputBytes);err!=nil||current!=digest{return zero,ErrUnsafeArtifact}
 // This is local processing evidence, not a canonical Storage or Rights receipt.
 // The sink and chain verifier retain their existing authority.
 h:=sha256.New();_,_=h.Write([]byte("420/MEDIA/LOCAL-PROCESSING/V1\x00"));_,_=h.Write(source[:]);_,_=h.Write(digest[:]);_,_=h.Write([]byte(e.cfg.Image));_,_=h.Write([]byte(strings.Join(safe,"\x00")));var evidence [32]byte;copy(evidence[:],h.Sum(nil));return evidence,nil
}

var _ Executor=(*IsolatedExecutor)(nil)
