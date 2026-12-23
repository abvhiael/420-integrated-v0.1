package shutterbud

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "image/png"
 "io"
 "math"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "time"
)
const maxVisualVideo=12*1024*1024
const visualChunk=512*1024
// Fixed format, bounded dimensions, duration, frames, output and wall clock.
// Decoders must be maintained and run under the service's restricted OS account.
func VideoToolsReady()error{for _,name:=range []string{"ffmpeg","ffprobe"}{if _,e:=exec.LookPath(name);e!=nil{return e}};return nil}
var cueTime=regexp.MustCompile(`^(\d{2}):(\d{2})\.(\d{3}) --> (\d{2}):(\d{2})\.(\d{3})$`)
func validateCaptions(v string,duration int)bool{
 if !textOK(v,6000,true)||!strings.HasPrefix(v,"WEBVTT\n\n")||strings.ContainsRune(v,'\r'){return false}
 blocks:=strings.Split(strings.TrimSpace(strings.TrimPrefix(v,"WEBVTT\n\n")),"\n\n");if len(blocks)>100{return false}
 previous:=0
 for _,b:=range blocks{lines:=strings.Split(b,"\n");if len(lines)<2||len(lines)>4||strings.TrimSpace(strings.Join(lines[1:],""))==""||strings.ContainsAny(strings.Join(lines[1:],"\n"),"<>"){return false};m:=cueTime.FindStringSubmatch(lines[0]);if m==nil{return false}
  n:=make([]int,6);for i:=range n{n[i],_=strconv.Atoi(m[i+1])};if n[1]>=60||n[4]>=60{return false}
  start:=60000*n[0]+1000*n[1]+n[2];end:=60000*n[3]+1000*n[4]+n[5]
  if start<previous||end<=start||end>duration{return false};previous=end
 }
 return len(blocks)>0
}
type visualMedia struct{mime string;content,preview []byte;duration int}
type limitedBuffer struct{bytes.Buffer;max int}
func(b *limitedBuffer)Write(p []byte)(int,error){if len(p)>b.max-b.Len(){return 0,errors.New("decoder output limit")};return b.Buffer.Write(p)}
func runDecoder(ctx context.Context,name string,args ...string)([]byte,error){
 c:=exec.CommandContext(ctx,name,args...);c.Env=[]string{"PATH="+os.Getenv("PATH"),"LANG=C","LC_ALL=C","HOME=/nonexistent"}
 var out limitedBuffer;out.max=65536;c.Stdout=&out;c.Stderr=io.Discard
 if e:=c.Run();e!=nil{return nil,ErrInvalid};return out.Bytes(),nil
}
func normalizeVisual(ctx context.Context,mime string,data []byte,kind,captions string)(visualMedia,error){
 if mime=="image/png"||mime=="image/jpeg"{if kind=="reel"||captions!=""{return visualMedia{},ErrInvalid};r,_:=http.NewRequest("PUT","/",bytes.NewReader(data));r.Header.Set("Content-Type",mime);b,e:=normalizeImage(r);return visualMedia{mime:"image/png",content:b},e}
 if mime!="video/webm"||len(data)<4||!bytes.Equal(data[:4],[]byte{0x1a,0x45,0xdf,0xa3})||len(data)>maxVisualVideo{return visualMedia{},ErrInvalid}
 ctx,cancel:=context.WithTimeout(ctx,25*time.Second);defer cancel()
 dir,e:=os.MkdirTemp("","sb06-video-");if e!=nil{return visualMedia{},e};defer os.RemoveAll(dir)
 in,out,poster:=filepath.Join(dir,"input.webm"),filepath.Join(dir,"output.webm"),filepath.Join(dir,"poster.png")
 if e=os.WriteFile(in,data,0600);e!=nil{return visualMedia{},e}
 probe:=func(path string)(int,int,int,error){
  raw,e:=runDecoder(ctx,"ffprobe","-v","error","-max_alloc","67108864","-protocol_whitelist","file,pipe","-f","matroska","-show_entries","format=duration:stream=codec_type,codec_name,width,height,r_frame_rate","-of","json",path);if e!=nil{return 0,0,0,e}
  var p struct{Streams []struct{CodecType string `json:"codec_type"`;CodecName string `json:"codec_name"`;Width int `json:"width"`;Height int `json:"height"`;Rate string `json:"r_frame_rate"`} `json:"streams"`;Format struct{Duration string `json:"duration"`} `json:"format"`}
  if json.Unmarshal(raw,&p)!=nil{return 0,0,0,ErrInvalid}
  seconds,e:=strconv.ParseFloat(p.Format.Duration,64);if e!=nil||math.IsNaN(seconds)||math.IsInf(seconds,0)||seconds<=0||seconds>60{return 0,0,0,ErrInvalid}
  width,height,videos,audio:=0,0,0,0
  for _,s:=range p.Streams{switch s.CodecType{case "video":videos++;width,height=s.Width,s.Height;if s.CodecName!="vp8"&&s.CodecName!="vp9"{return 0,0,0,ErrInvalid};parts:=strings.Split(s.Rate,"/");if len(parts)!=2{return 0,0,0,ErrInvalid};num,e1:=strconv.ParseFloat(parts[0],64);den,e2:=strconv.ParseFloat(parts[1],64);if e1!=nil||e2!=nil||!(num>0&&den>0&&num/den<=30){return 0,0,0,ErrInvalid}
  case "audio":audio++;if s.CodecName!="opus"&&s.CodecName!="vorbis"{return 0,0,0,ErrInvalid}
  default:return 0,0,0,ErrInvalid}}
  if videos!=1||audio>1||width<2||height<2||width>1080||height>1920||width%2!=0||height%2!=0||kind=="reel"&&height<=width{return 0,0,0,ErrInvalid}
  return width,height,int(math.Ceil(seconds*1000)),nil
 }
 _,_,duration,e:=probe(in);if e!=nil||!validateCaptions(captions,duration){return visualMedia{},ErrInvalid}
 // Re-encode, discarding source metadata, attachments, chapters and unapproved streams.
 _,e=runDecoder(ctx,"ffmpeg","-nostdin","-v","error","-xerror","-max_alloc","67108864","-threads","1","-protocol_whitelist","file,pipe","-f","matroska","-i",in,"-map","0:v:0","-map","0:a:0?","-map_metadata","-1","-map_chapters","-1","-t","60","-vf","fps=30,scale='min(720,iw)':-2","-c:v","libvpx","-threads","2","-deadline","realtime","-cpu-used","6","-b:v","750k","-c:a","libopus","-b:a","64k","-fs",strconv.Itoa(maxVisualVideo),"-f","webm",out);if e!=nil{return visualMedia{},e}
 _,_,actual,e:=probe(out);if e!=nil||actual<duration-100||actual>duration+100||!validateCaptions(captions,actual){return visualMedia{},ErrInvalid}
 b,e:=os.ReadFile(out);if e!=nil||len(b)==0||len(b)>maxVisualVideo{return visualMedia{},ErrInvalid}
 _,e=runDecoder(ctx,"ffmpeg","-nostdin","-v","error","-max_alloc","67108864","-threads","1","-protocol_whitelist","file,pipe","-f","matroska","-i",out,"-frames:v","1","-vf","scale='min(360,iw)':-2","-threads","1","-f","image2",poster);if e!=nil{return visualMedia{},e}
 p,e:=os.ReadFile(poster);if e!=nil||len(p)==0||len(p)>maxImage{return visualMedia{},ErrInvalid};if _,e=png.DecodeConfig(bytes.NewReader(p));e!=nil{return visualMedia{},ErrInvalid}
 return visualMedia{mime:"video/webm",content:b,preview:p,duration:actual},nil
}
