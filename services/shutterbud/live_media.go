package shutterbud
import(
 "bytes"
 "context"
 "encoding/json"
 "math"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"
 livestream "github.com/420integrated/420-integrated/media/livestream"
)
func liveNormalize(ctx context.Context,raw []byte)([]byte,int,error){
 if len(raw)<4||len(raw)>livestream.SegmentMaxBytes||!bytes.Equal(raw[:4],[]byte{0x1a,0x45,0xdf,0xa3}){return nil,0,ErrInvalid}
 ctx,cancel:=context.WithTimeout(ctx,12*time.Second);defer cancel()
 dir,e:=os.MkdirTemp("","sb15-segment-");if e!=nil{return nil,0,e};defer os.RemoveAll(dir)
 in,out:=filepath.Join(dir,"input.webm"),filepath.Join(dir,"output.webm");if e=os.WriteFile(in,raw,0600);e!=nil{return nil,0,e}
 probe:=func(path string)(int,error){
  data,e:=runDecoder(ctx,"ffprobe","-v","error","-max_alloc","67108864","-protocol_whitelist","file,pipe","-f","matroska","-show_entries","format=duration:stream=codec_type,codec_name,width,height,r_frame_rate","-of","json",path);if e!=nil{return 0,e}
  var p struct{Streams []struct{CodecType string `json:"codec_type"`; CodecName string `json:"codec_name"`; Width,Height int; Rate string `json:"r_frame_rate"`};Format struct{Duration string}}
  if json.Unmarshal(data,&p)!=nil{return 0,ErrInvalid}
  videos,audio:=0,0
  for _,s:=range p.Streams{switch s.CodecType{
  case "video":videos++;if s.CodecName!="vp8"&&s.CodecName!="vp9"||s.Width<2||s.Height<2||s.Width>1280||s.Height>720{return 0,ErrInvalid}
   v:=strings.Split(s.Rate,"/");if len(v)!=2{return 0,ErrInvalid};a,e:=strconv.ParseFloat(v[0],64);b,f:=strconv.ParseFloat(v[1],64);if e!=nil||f!=nil||!(a>0&&b>0&&a/b<=30){return 0,ErrInvalid}
  case "audio":audio++;if s.CodecName!="opus"&&s.CodecName!="vorbis"{return 0,ErrInvalid}
  default:return 0,ErrInvalid}}
  if videos!=1||audio>1{return 0,ErrInvalid}
  // MediaRecorder may omit container duration for live input. Bound by a
  // fixed decoder time cap; output must have a valid measured duration.
  if p.Format.Duration==""||p.Format.Duration=="N/A"{return 0,nil}
  d,e:=strconv.ParseFloat(p.Format.Duration,64);if e!=nil||math.IsNaN(d)||math.IsInf(d,0)||d<0.5||d>10{return 0,ErrInvalid};return int(math.Ceil(d*1000)),nil
 }
 if _,e=probe(in);e!=nil{return nil,0,e}
 _,e=runDecoder(ctx,"ffmpeg","-nostdin","-v","error","-xerror","-max_alloc","67108864","-threads","1","-protocol_whitelist","file,pipe","-f","matroska","-i",in,"-map","0:v:0","-map","0:a:0?","-map_metadata","-1","-map_chapters","-1","-t","9.8","-vf","fps=24,scale='min(640,iw)':-2","-c:v","libvpx","-threads","2","-deadline","realtime","-cpu-used","6","-b:v","350k","-c:a","libopus","-b:a","48k","-fs",strconv.Itoa(livestream.SegmentMaxBytes),"-f","webm",out)
 if e!=nil{return nil,0,e};duration,e:=probe(out);if e!=nil||duration<500||duration>10000{return nil,0,ErrInvalid}
 b,e:=os.ReadFile(out);if e!=nil||len(b)<4||len(b)>livestream.SegmentMaxBytes{return nil,0,ErrInvalid};return b,duration,nil
}
