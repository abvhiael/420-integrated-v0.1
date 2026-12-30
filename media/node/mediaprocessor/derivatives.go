package mediaprocessor

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "math"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"
)

// Derivative is an owner-local processing receipt. A path or digest here is
// not a canonical storage commitment, a Rights grant, or a publication record.
type Derivative struct {
 Kind, Path, MIME, SHA256 string
 Size uint64
 Width, Height int
 DurationSeconds float64
}

type DerivativeSet struct {
 Directory string
 SourceSHA256 string
 CodecImage string
 Items []Derivative
 EvidenceSHA256 string
}

// GenerateDerivatives creates three private staged artifacts from an
// owner-resolved source. The owner must separately authorize and commit them.
// Nothing is returned on failure; partial outputs are removed.
func (e *IsolatedExecutor) GenerateDerivatives(parent context.Context, source string) (result DerivativeSet, err error) {
 if e==nil { return result, ErrIsolationPolicy }
 ctx,cancel:=context.WithTimeout(parent,5*time.Minute)
 defer cancel()
 source,err=e.path(source,false)
 if err!=nil{return result,err}
 digest,size,err:=hashArtifact(ctx,source,e.cfg.MaxInputBytes)
 if err!=nil{return result,err}
 if err=e.scan(ctx,source,digest,size);err!=nil{return result,err}
 if current,_,x:=hashArtifact(ctx,source,e.cfg.MaxInputBytes);x!=nil||current!=digest{return result,ErrUnsafeArtifact}
 _,duration,err:=e.probe(ctx,source)
 if err!=nil{return result,err}
 dir,err:=os.MkdirTemp(e.cfg.Root,"derivatives-")
 if err!=nil{return result,err}
 success:=false
 defer func(){if !success{_ = os.RemoveAll(dir)}}()
 result=DerivativeSet{Directory:dir,SourceSHA256:hex.EncodeToString(digest[:]),CodecImage:e.cfg.Image}
 for _,spec:=range []struct{kind,ext,mime string;w,h int;preview bool}{
  {"thumbnail","jpg","image/jpeg",320,180,false},
  {"poster","jpg","image/jpeg",1280,720,false},
  {"preview","mp4","video/mp4",640,360,true},
 }{
  if ctx.Err()!=nil{return DerivativeSet{},ctx.Err()}
  out,x:=e.path(filepath.Join(dir,spec.kind+"."+spec.ext),true)
  if x!=nil{return DerivativeSet{},x}
  filter:=fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1",spec.w,spec.h,spec.w,spec.h)
  args:=[]string{"-nostdin","-hide_banner","-loglevel","error","-xerror","-y","-protocol_whitelist","file","-filter_threads","1","-threads","1","-err_detect","explode","-i","/input","-map","0:v:0","-an","-sn","-dn","-map_metadata","-1","-map_chapters","-vf",filter}
  var expected float64
  if spec.preview{
   expected=math.Min(duration,10)
   args=append(args,"-map_chapters","-1","-t",strconv.FormatFloat(expected,'f',6,64),"-c:v","libx264","-pix_fmt","yuv420p","-preset","fast","-b:v","800k","-movflags","+faststart","-f","mp4","/output")
  }else{
   args=append(args,"-ss",strconv.FormatFloat(duration/2,'f',6,64),"-frames:v","1","-c:v","mjpeg","-threads","1","-pix_fmt","yuvj420p","-q:v","3","-f","mjpeg","/output")
  }
  if x=e.container(ctx,"ffmpeg",source,out,args,io.Discard);x!=nil{return DerivativeSet{},fmt.Errorf("%s encoding: %w",spec.kind,x)}
  sum,n,x:=hashArtifact(ctx,out,e.cfg.MaxOutputBytes);if x!=nil{return DerivativeSet{},x}
  if x=e.scan(ctx,out,sum,n);x!=nil{return DerivativeSet{},x}
  actual:=0.0
  if spec.preview {
   p,d,x:=e.probe(ctx,out)
   if x!=nil||len(p.Streams)!=1||p.Streams[0].Type!="video"||p.Streams[0].Codec!="h264"||p.Streams[0].Width!=spec.w||p.Streams[0].Height!=spec.h||!strings.Contains(","+p.Format.Name+",",",mp4,")||math.Abs(expected-d)>1||d>10.5{return DerivativeSet{},ErrUnsafeArtifact}
   actual=d
  }else{
   var p probeResult
   var b boundedProbe
   if x=e.container(ctx,"ffprobe",out,"",[]string{"-v","error","-protocol_whitelist","file","-show_entries","stream=codec_type,codec_name,width,height","-of","json","/input"},&b);x!=nil||b.overflow||json.Unmarshal(b.Bytes(),&p)!=nil||len(p.Streams)!=1||p.Streams[0].Type!="video"||p.Streams[0].Codec!="mjpeg"||p.Streams[0].Width!=spec.w||p.Streams[0].Height!=spec.h{return DerivativeSet{},ErrUnsafeArtifact}
  }
  if current,_,x:=hashArtifact(ctx,out,e.cfg.MaxOutputBytes);x!=nil||current!=sum{return DerivativeSet{},ErrUnsafeArtifact}
  if current,_,x:=hashArtifact(ctx,source,e.cfg.MaxInputBytes);x!=nil||current!=digest{return DerivativeSet{},ErrUnsafeArtifact}
  result.Items=append(result.Items,Derivative{Kind:spec.kind,Path:out,MIME:spec.mime,SHA256:hex.EncodeToString(sum[:]),Size:n,Width:spec.w,Height:spec.h,DurationSeconds:actual})
 }
 // Avoid binding machine-specific staging paths into portable provenance.
 portable:=append([]Derivative(nil),result.Items...)
 for i:=range portable{portable[i].Path=""}
 manifest,x:=json.Marshal(struct{Domain,Source,Image string;Items []Derivative}{"420/MEDIA/DERIVATIVES/V1",result.SourceSHA256,result.CodecImage,portable})
 if x!=nil{return DerivativeSet{},x}
 sum:=sha256.Sum256(manifest);result.EvidenceSHA256=hex.EncodeToString(sum[:])
 if ctx.Err()!=nil{return DerivativeSet{},ctx.Err()}
 success=true
 return result,nil
}
