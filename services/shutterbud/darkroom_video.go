package shutterbud

import (
 "bytes"
 "context"
 "fmt"
 "image/png"
 "math"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"
)

func drStamp(ms int)string{return fmt.Sprintf("%02d:%02d.%03d",ms/60000,(ms/1000)%60,ms%1000)}
func drCaptions(captions string,start,end,actual int)(string,error){
 if actual<1||end<=start{return "",ErrInvalid}
 var out []string
 for _,block:=range strings.Split(strings.TrimSpace(strings.TrimPrefix(captions,"WEBVTT\n\n")),"\n\n"){
  lines:=strings.Split(block,"\n");if len(lines)<2{return "",ErrInvalid}
  m:=cueTime.FindStringSubmatch(lines[0]);if m==nil{return "",ErrInvalid}
  var n [6]int;for i:=range n{n[i],_=strconv.Atoi(m[i+1])}
  a,b:=60000*n[0]+1000*n[1]+n[2],60000*n[3]+1000*n[4]+n[5]
  if a<start{a=start};if b>end{b=end};a-=start;b-=start;if b>actual{b=actual}
  if a>=b{continue};out=append(out,drStamp(a)+" --> "+drStamp(b)+"\n"+strings.Join(lines[1:],"\n"))
 }
 result:="WEBVTT\n\n"+strings.Join(out,"\n\n")+"\n"
 if !validateCaptions(result,actual){return "",ErrInvalid};return result,nil
}
func darkroomVideo(ctx context.Context,base []byte,caption string,duration int,r DarkroomRecipe)(visualMedia,string,error){
 if !r.valid(duration)||duration<=0||len(base)==0||len(base)>maxVisualVideo||!validateCaptions(caption,duration){return visualMedia{},"",ErrInvalid}
 ctx,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 dir,e:=os.MkdirTemp("","sb13-darkroom-");if e!=nil{return visualMedia{},"",e};defer os.RemoveAll(dir)
 in,out,poster:=filepath.Join(dir,"base.webm"),filepath.Join(dir,"clip.webm"),filepath.Join(dir,"cover.png")
 if e=os.WriteFile(in,base,0600);e!=nil{return visualMedia{},"",e}
 seconds:=func(ms int)string{return strconv.FormatFloat(float64(ms)/1000,'f',3,64)}
 common:=[]string{"-nostdin","-v","error","-xerror","-max_alloc","67108864","-threads","1","-protocol_whitelist","file,pipe","-f","matroska","-i",in}
 clip:=base;actual:=duration
 if r.StartMS!=0||r.EndMS!=duration{
  args:=append(append([]string{},common...),"-ss",seconds(r.StartMS),"-t",seconds(r.EndMS-r.StartMS),"-map","0:v:0","-map","0:a:0?","-map_metadata","-1","-map_chapters","-1","-c:v","libvpx","-threads","2","-deadline","realtime","-cpu-used","6","-b:v","750k","-c:a","libopus","-b:a","64k","-fs",strconv.Itoa(maxVisualVideo),"-f","webm",out)
  if _,e=runDecoder(ctx,"ffmpeg",args...);e!=nil{return visualMedia{},"",e}
  raw,e:=runDecoder(ctx,"ffprobe","-v","error","-max_alloc","67108864","-protocol_whitelist","file,pipe","-f","matroska","-show_entries","format=duration","-of","default=noprint_wrappers=1:nokey=1",out);if e!=nil{return visualMedia{},"",e}
  s,e:=strconv.ParseFloat(strings.TrimSpace(string(raw)),64);if e!=nil||math.IsNaN(s)||math.IsInf(s,0)||s<=0||s>60{return visualMedia{},"",ErrInvalid}
  actual=int(math.Ceil(s*1000));if math.Abs(float64(actual-(r.EndMS-r.StartMS)))>100{return visualMedia{},"",ErrInvalid}
  clip,e=os.ReadFile(out);if e!=nil||len(clip)==0||len(clip)>maxVisualVideo{return visualMedia{},"",ErrInvalid}
 }
 // Cover is selected at a source-relative timestamp within the chosen trim.
 // Seeking to the last encoded frame may be rounded down to its frame boundary.
 cover:=r.CoverMS;if cover>duration-34{cover=duration-34};if cover<0{cover=0}
 args:=append(append([]string{},common...),"-ss",seconds(cover),"-map","0:v:0","-frames:v","1","-vf","scale='min(360,iw)':-2","-threads","1","-f","image2",poster)
 if _,e=runDecoder(ctx,"ffmpeg",args...);e!=nil{return visualMedia{},"",e}
 p,e:=os.ReadFile(poster);if e!=nil||len(p)==0||len(p)>maxImage{return visualMedia{},"",ErrInvalid};if _,e=png.DecodeConfig(bytes.NewReader(p));e!=nil{return visualMedia{},"",ErrInvalid}
 vtt,e:=drCaptions(caption,r.StartMS,r.EndMS,actual);if e!=nil{return visualMedia{},"",e}
 return visualMedia{mime:"video/webm",content:clip,preview:p,duration:actual},vtt,nil
}
