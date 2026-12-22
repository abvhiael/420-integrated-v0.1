package smokesignals

import(
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "image"
 "image/gif"
 "image/png"
 "io"
 "os/exec"
 "strings"
 "time"

 mediasecurity "github.com/420integrated/420-integrated/media/security"
)
const MaxRichBytes=12*1024*1024
const MaxRichChunk=256*1024
const maxRichThumb=2*1024*1024
const maxRichPixels=4*1024*1024
var mediaWorker=make(chan struct{},2)
type UploadInput struct{
 ID string `json:"id"`
 MIME string `json:"mime"`
 Size int `json:"size"`
 SHA256 string `json:"sha256"`
 Alt string `json:"alt"`
}
func digestBytes(b []byte)string{v:=sha256.Sum256(b);return hex.EncodeToString(v[:])}
func validUpload(v UploadInput)bool{
 if !uuidRE.MatchString(v.ID)||v.Size<1||v.Size>MaxRichBytes||len(v.SHA256)!=64||strings.ToLower(v.SHA256)!=v.SHA256||strings.TrimSpace(v.Alt)==""||!cleanText(v.Alt,500,false){return false}
 if _,e:=hex.DecodeString(v.SHA256);e!=nil{return false}
 switch v.MIME{case "image/jpeg","image/png","image/gif":return v.Size<=8*1024*1024;case "video/mp4":return (mediasecurity.ContentPolicy{MaxUploadBytes:MaxRichBytes}).Validate(v.MIME,uint64(v.Size))==nil};return false
}
func(h *Handler) startUpload(ctx context.Context,actor,id string,v UploadInput)error{
 if !validUpload(v){return ErrSignalInput}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=draftLock(ctx,tx,actor,id);e!=nil{return e}
 var existing UploadInput;var publication string
 e=tx.QueryRowContext(ctx,"SELECT id::text,publication_id::text,mime,expected_size,expected_sha,alt FROM smoke_signals.rich_uploads WHERE id=$1",v.ID).Scan(&existing.ID,&publication,&existing.MIME,&existing.Size,&existing.SHA256,&existing.Alt)
 if e==nil{if publication!=id||existing!=v{return ErrSignalConflict};return tx.Commit()}
 if !errors.Is(e,sql.ErrNoRows){return e}
 var reserved bool
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.canonical_media WHERE upload_id=$1)",v.ID).Scan(&reserved);e!=nil{return e};if reserved{return ErrSignalConflict}
 var count int;var total int64
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM smoke_signals.rich_uploads WHERE publication_id=$1",id).Scan(&count);e!=nil{return e}
 if e=tx.QueryRowContext(ctx,"SELECT COALESCE(sum(u.expected_size+COALESCE(octet_length(u.content),0)+COALESCE(octet_length(u.thumbnail),0)),0) FROM smoke_signals.rich_uploads u JOIN smoke_signals.publications p ON p.id=u.publication_id WHERE p.author=$1",actor).Scan(&total);e!=nil{return e}
 if count>=4||total+int64(v.Size)+MaxRichBytes+maxRichThumb>128*1024*1024{return ErrSignalConflict}
 if _,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.rich_uploads(id,publication_id,mime,expected_size,expected_sha,alt) VALUES($1,$2,$3,$4,$5,$6)",v.ID,id,v.MIME,v.Size,v.SHA256,v.Alt);e!=nil{return e};return tx.Commit()
}
func(h *Handler) uploadChunk(ctx context.Context,actor,id string,offset int,chunk []byte)(int,error){
 if offset<0||offset>MaxRichBytes||len(chunk)==0||len(chunk)>MaxRichChunk{return 0,ErrSignalInput}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return 0,e};defer tx.Rollback()
 var publication string
 if e=tx.QueryRowContext(ctx,"SELECT publication_id::text FROM smoke_signals.rich_uploads WHERE id=$1",id).Scan(&publication);e!=nil{return 0,e}
 if _,e=draftLock(ctx,tx,actor,publication);e!=nil{return 0,e}
 var raw []byte;var expected int;var ready bool
 e=tx.QueryRowContext(ctx,"SELECT received,expected_size,content IS NOT NULL FROM smoke_signals.rich_uploads WHERE id=$1 FOR UPDATE",id).Scan(&raw,&expected,&ready);if e!=nil{return 0,e}
 if ready{return 0,ErrSignalConflict}
 if offset+len(chunk)>expected{return 0,ErrSignalInput}
 if offset<len(raw){if offset+len(chunk)>len(raw)||!bytes.Equal(raw[offset:offset+len(chunk)],chunk){return 0,ErrSignalConflict};return len(raw),tx.Commit()}
 if offset!=len(raw){return 0,ErrSignalConflict}
 if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.rich_uploads SET received=received||$2::bytea WHERE id=$1",id,chunk);e!=nil{return 0,e};return offset+len(chunk),tx.Commit()
}
func(h *Handler) finishUpload(ctx context.Context,actor,id string)error{
 select{case mediaWorker<-struct{}{}:defer func(){<-mediaWorker}();default:return ErrSignalConflict}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var publication string
 if e=tx.QueryRowContext(ctx,"SELECT publication_id::text FROM smoke_signals.rich_uploads WHERE id=$1",id).Scan(&publication);e!=nil{return e}
 if _,e=draftLock(ctx,tx,actor,publication);e!=nil{return e}
 var raw []byte;var mime,sha string;var expected int;var ready bool
 e=tx.QueryRowContext(ctx,"SELECT received,mime,expected_sha,expected_size,content IS NOT NULL FROM smoke_signals.rich_uploads WHERE id=$1 FOR UPDATE",id).Scan(&raw,&mime,&sha,&expected,&ready);if e!=nil{return e}
 if ready{return tx.Commit()}
 if len(raw)!=expected||digestBytes(raw)!=sha{return ErrSignalConflict}
 if e=scanRich(ctx,id,mime,raw);e!=nil{return e}
 body,thumb,e:=sanitizeRich(ctx,mime,raw);if e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.rich_uploads SET received=''::bytea,content=$2,thumbnail=$3,content_sha=$4,thumbnail_sha=$5 WHERE id=$1",id,body,thumb,digestBytes(body),digestBytes(thumb));e!=nil{return e};return tx.Commit()
}
func(h *Handler) removeUpload(ctx context.Context,actor,id string)error{
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var publication string
 if e=tx.QueryRowContext(ctx,"SELECT publication_id::text FROM smoke_signals.rich_uploads WHERE id=$1",id).Scan(&publication);e!=nil{return e}
 if _,e=draftLock(ctx,tx,actor,publication);e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM smoke_signals.rich_uploads WHERE id=$1",id);e!=nil{return e};return tx.Commit()
}
func pngBytes(im image.Image,limit int)([]byte,error){
 var out cappedBuffer;out.limit=limit;if e:=png.Encode(&out,im);e!=nil{return nil,ErrSignalInput};return out.Bytes(),nil
}
type cappedBuffer struct{buf bytes.Buffer;limit int}
func(b *cappedBuffer)Len()int{return b.buf.Len()}
func(b *cappedBuffer)Bytes()[]byte{return b.buf.Bytes()}
func(b *cappedBuffer)Write(p []byte)(int,error){if len(p)>b.limit-b.Len(){return 0,io.ErrShortWrite};return b.buf.Write(p)}
func thumbImage(im image.Image)([]byte,error){
 b:=im.Bounds();w,h:=b.Dx(),b.Dy();if w<1||h<1{return nil,ErrSignalInput}
 nw,nh:=w,h;if w>320||h>320{if w>=h{nw=320;nh=h*320/w}else{nh=320;nw=w*320/h};if nw<1{nw=1};if nh<1{nh=1}}
 out:=image.NewNRGBA(image.Rect(0,0,nw,nh));for y:=0;y<nh;y++{for x:=0;x<nw;x++{out.Set(x,y,im.At(b.Min.X+x*w/nw,b.Min.Y+y*h/nh))}};return pngBytes(out,maxRichThumb)
}
// Inspect GIF block structure BEFORE DecodeAll, bounding decoded memory,
// rejecting trailing payloads and out-of-canvas frame allocations.
func boundedGIF(b []byte)bool{
 if len(b)<14||(string(b[:6])!="GIF87a"&&string(b[:6])!="GIF89a"){return false}
 le:=func(i int)int{return int(b[i])+int(b[i+1])*256};w,h:=le(6),le(8);if w<1||h<1||w>1024||h>1024{return false}
 i:=13;if b[10]&128!=0{i+=3*(1<<uint((b[10]&7)+1))}
 skip:=func()bool{for i<len(b){n:=int(b[i]);i++;if n==0{return true};if n>len(b)-i{return false};i+=n};return false}
 frames,pixels:=0,0
 for i<len(b){code:=b[i];i++;switch code{
 case 0x3b:return frames>0&&i==len(b)
 case 0x21:if i>=len(b){return false};i++;if !skip(){return false}
 case 0x2c:
 if i+9>len(b){return false};x,y,fw,fh:=le(i),le(i+2),le(i+4),le(i+6);packed:=b[i+8];i+=9
 if fw<1||fh<1||x+fw>w||y+fh>h{return false};frames++;pixels+=fw*fh;if frames>90||pixels>16*1024*1024{return false}
 if packed&128!=0{i+=3*(1<<uint((packed&7)+1))};if i>=len(b){return false};i++;if !skip(){return false}
 default:return false
 }};return false
}
func sanitizeRich(ctx context.Context,mime string,raw []byte)([]byte,[]byte,error){
 if len(raw)==0||len(raw)>MaxRichBytes{return nil,nil,ErrSignalInput}
 if mime=="video/mp4"{return sanitizeVideo(ctx,raw)}
 if len(raw)>8*1024*1024{return nil,nil,ErrSignalInput}
 if mime=="image/gif"{
 if !boundedGIF(raw){return nil,nil,ErrSignalInput};g,e:=gif.DecodeAll(bytes.NewReader(raw));if e!=nil{return nil,nil,ErrSignalInput}
 var out cappedBuffer;out.limit=MaxRichBytes
 if gif.EncodeAll(&out,g)!=nil{return nil,nil,ErrSignalInput}
 t,e:=thumbImage(g.Image[0]);return out.Bytes(),t,e
 }
 if mime=="image/png"&&!bytes.HasSuffix(raw,[]byte{0,0,0,0,'I','E','N','D',0xae,0x42,0x60,0x82})||mime=="image/jpeg"&&!bytes.HasSuffix(raw,[]byte{0xff,0xd9}){return nil,nil,ErrSignalInput}
 cfg,format,e:=image.DecodeConfig(bytes.NewReader(raw));if e!=nil||"image/"+format!=mime||cfg.Width<1||cfg.Height<1||cfg.Width>2400||cfg.Height>2400||cfg.Width*cfg.Height>maxRichPixels{return nil,nil,ErrSignalInput}
 im,_,e:=image.Decode(bytes.NewReader(raw));if e!=nil{return nil,nil,ErrSignalInput}
 body,e:=pngBytes(im,MaxRichBytes);if e!=nil{return nil,nil,e};t,e:=thumbImage(im);return body,t,e
}
// Fixed executable/arguments, no shell, no URL, no input filename, network
// protocols disabled. Reencode only admitted video/audio streams; discard all
// user metadata, chapters and auxiliary streams. Process deadlines and output
// bounds apply. Operational sandbox/scanner approval remains a deployment gate.
func mediaExec(ctx context.Context,raw []byte,limit int,name string,args ...string)([]byte,error){
 exe,e:=exec.LookPath(name);if e!=nil{return nil,e}
 cctx,cancel:=context.WithTimeout(ctx,12*time.Second);defer cancel()
 cmd:=exec.CommandContext(cctx,exe,args...);cmd.Stdin=bytes.NewReader(raw);var out cappedBuffer;out.limit=limit;cmd.Stdout=&out;cmd.Stderr=io.Discard
 if e=cmd.Run();e!=nil{return nil,ErrSignalInput};return out.Bytes(),nil
}
type videoInfo struct{Streams []struct{CodecType string `json:"codec_type"`;Width,Height int;Duration string};Format struct{Duration string}}
// The original admission MIME remains video/mp4. New sanitized output is WebM
// (VP9/Opus), which does not require proprietary Chromium codecs. Previously
// stored MP4 output remains readable without changing its bytes or digest.
func isWebM(b []byte)bool{return len(b)>=4&&bytes.Equal(b[:4],[]byte{0x1a,0x45,0xdf,0xa3})}
func sanitizeVideo(ctx context.Context,raw []byte)([]byte,[]byte,error){
 ctx,cancel:=context.WithTimeout(ctx,25*time.Second);defer cancel()
 if len(raw)<12||string(raw[4:8])!="ftyp"{return nil,nil,ErrSignalInput}
 if e:=(mediasecurity.ContentPolicy{MaxUploadBytes:MaxRichBytes}).Validate("video/mp4",uint64(len(raw)));e!=nil{return nil,nil,ErrSignalInput}
 probe,e:=mediaExec(ctx,raw,65536,"ffprobe","-v","error","-max_alloc","67108864","-protocol_whitelist","pipe","-f","mov","-show_entries","stream=codec_type,width,height,duration:format=duration","-of","json","pipe:0");if e!=nil{return nil,nil,e}
 var info videoInfo;if json.Unmarshal(probe,&info)!=nil{return nil,nil,ErrSignalInput}
 video,audio:=0,0
 for _,s:=range info.Streams{switch s.CodecType{case "video":video++;if s.Width<1||s.Height<1||s.Width>1920||s.Height>1080{return nil,nil,ErrSignalInput};case "audio":audio++;default:return nil,nil,ErrSignalInput}}
 if video!=1||audio>1{return nil,nil,ErrSignalInput}
 var dur float64;if e=json.Unmarshal([]byte(info.Format.Duration),&dur);e!=nil||dur<=0||dur>30{return nil,nil,ErrSignalInput}
 common:=[]string{"-nostdin","-v","error","-max_alloc","67108864","-protocol_whitelist","pipe","-filter_threads","1","-filter_complex_threads","1","-threads","1","-f","mov","-i","pipe:0"}
 args:=append(append([]string{},common...),"-map","0:v:0","-map","0:a:0?","-map_metadata","-1","-map_chapters","-1","-sn","-dn","-t","30","-vf","scale=720:720:force_original_aspect_ratio=decrease:force_divisible_by=2,setsar=1","-r","24","-c:v","libvpx-vp9","-threads","2","-deadline","realtime","-cpu-used","6","-row-mt","1","-pix_fmt","yuv420p","-b:v","1600k","-maxrate","1800k","-bufsize","3600k","-c:a","libopus","-b:a","96k","-cluster_time_limit","1000","-f","webm","pipe:1")
 body,e:=mediaExec(ctx,raw,MaxRichBytes,"ffmpeg",args...);if e!=nil||len(body)<12||!isWebM(body){return nil,nil,ErrSignalInput}
 args=append(append([]string{},common...),"-map","0:v:0","-frames:v","1","-vf","scale=320:320:force_original_aspect_ratio=decrease","-threads","1","-c:v","png","-f","image2pipe","pipe:1")
 thumb,e:=mediaExec(ctx,raw,maxRichThumb,"ffmpeg",args...);if e!=nil{return nil,nil,e};if _,e=png.Decode(bytes.NewReader(thumb));e!=nil{return nil,nil,ErrSignalInput};return body,thumb,nil
}
