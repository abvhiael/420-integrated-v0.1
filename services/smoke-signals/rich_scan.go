package smokesignals

import(
 "bytes"
 "context"
 "errors"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "time"
 mediasecurity "github.com/420integrated/420-integrated/media/security"
)
// The configured signature database is operator-owned, never supplied by an
// upload or fetched from a user-controlled host. Fail closed when unavailable.
func MediaToolsReady()error{
 for _,name:=range []string{"ffmpeg","ffprobe","clamscan"}{if _,e:=exec.LookPath(name);e!=nil{return e}}
 path:=os.Getenv("SS_MEDIA_SCAN_DB")
 if !filepath.IsAbs(path){return mediasecurity.ErrScannerUnavailable}
 st,e:=os.Stat(path);if e!=nil||!(st.IsDir()||st.Mode().IsRegular()){return mediasecurity.ErrScannerUnavailable}
 return nil
}
type uploadScanner struct{id,mime string;raw []byte}
func(s uploadScanner) Scan(ctx context.Context,item mediasecurity.Inspection)(mediasecurity.ScanResult,error){
 if item.AssetID!=s.id||item.MimeType!=s.mime||item.SizeBytes!=uint64(len(s.raw))||item.SHA256!=digestBytes(s.raw)||item.SourceRef!="ss07-staged:"+s.id{return mediasecurity.ScanResult{},mediasecurity.ErrInvalidMedia}
 if e:=MediaToolsReady();e!=nil{return mediasecurity.ScanResult{},mediasecurity.ErrScannerUnavailable}
 exe,e:=exec.LookPath("clamscan");if e!=nil{return mediasecurity.ScanResult{},mediasecurity.ErrScannerUnavailable}
 cctx,cancel:=context.WithTimeout(ctx,20*time.Second);defer cancel()
 cmd:=exec.CommandContext(cctx,exe,"--database="+os.Getenv("SS_MEDIA_SCAN_DB"),"--no-summary","--max-filesize=12M","--max-scansize=24M","--alert-exceeds-max=yes","-")
 cmd.Stdin=bytes.NewReader(s.raw);cmd.Stdout=io.Discard;cmd.Stderr=io.Discard
 e=cmd.Run()
 if e==nil{return mediasecurity.ScanResult{Verdict:mediasecurity.ScanClean,ScannerID:"clamscan-operator-db"},nil}
 var exit *exec.ExitError
 if errors.As(e,&exit)&&exit.ExitCode()==1{return mediasecurity.ScanResult{Verdict:mediasecurity.ScanReject,ScannerID:"clamscan-operator-db"},nil}
 return mediasecurity.ScanResult{},mediasecurity.ErrScannerUnavailable
}
func scanRich(ctx context.Context,id,mime string,raw []byte)error{
 item:=mediasecurity.Inspection{AssetID:id,MimeType:mime,SizeBytes:uint64(len(raw)),SHA256:digestBytes(raw),SourceRef:"ss07-staged:"+id}
 scanner:=uploadScanner{id:id,mime:mime,raw:raw}
 if mime=="video/mp4"{
 gate:=mediasecurity.QuarantineGate{Policy:mediasecurity.ContentPolicy{MaxUploadBytes:MaxRichBytes},Scanner:scanner}
 _,e:=gate.Inspect(ctx,item);if errors.Is(e,mediasecurity.ErrContentRejected)||errors.Is(e,mediasecurity.ErrContentQuarantined){return ErrSignalInput};return e
 }
 result,e:=scanner.Scan(ctx,item);if e!=nil{return e}
 if result.Verdict!=mediasecurity.ScanClean||result.ScannerID==""{return ErrSignalInput};return nil
}
