package shutterbud

import (
 "bytes"
 "context"
 "os"
 "path/filepath"
 "time"
)

// The canonical WebM remains the stored, rights-checked source. This bounded
// transient device compatibility rendition is never registered, funded, cached,
// or substituted for canonical media provenance.
func mobileVideo(ctx context.Context, webm []byte)([]byte,error){
 if len(webm)<4||len(webm)>maxVisualVideo||!bytes.Equal(webm[:4],[]byte{0x1a,0x45,0xdf,0xa3}){return nil,ErrInvalid}
 select{case decoderSlots<-struct{}{}:defer func(){<-decoderSlots}();default:return nil,ErrInvalid}
 ctx,cancel:=context.WithTimeout(ctx,25*time.Second);defer cancel()
 dir,e:=os.MkdirTemp("","sb18-native-video-");if e!=nil{return nil,e};defer os.RemoveAll(dir)
 input,output:=filepath.Join(dir,"source.webm"),filepath.Join(dir,"native.mp4")
 if e=os.WriteFile(input,webm,0600);e!=nil{return nil,e}
 _,e=runDecoder(ctx,"ffmpeg","-nostdin","-v","error","-xerror","-max_alloc","67108864","-threads","1","-protocol_whitelist","file,pipe","-f","matroska","-i",input,"-map","0:v:0","-map","0:a:0?","-map_metadata","-1","-map_chapters","-1","-t","60","-vf","fps=30,scale='min(720,iw)':-2","-c:v","libx264","-pix_fmt","yuv420p","-preset","veryfast","-crf","26","-maxrate","1200k","-bufsize","2400k","-threads","2","-c:a","aac","-b:a","96k","-movflags","+faststart","-fs","12582912","-f","mp4",output)
 if e!=nil{return nil,e}
 st,e:=os.Stat(output);if e!=nil||st.Size()<12||st.Size()>=maxVisualVideo{return nil,ErrInvalid}
 data,e:=os.ReadFile(output);if e!=nil||len(data)<12||!bytes.Equal(data[4:8],[]byte("ftyp")){return nil,ErrInvalid}
 return data,nil
}
