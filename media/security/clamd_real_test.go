package security

import (
 "bufio"
 "bytes"
 "context"
 "crypto/md5"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "net"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"
)

// This exercises the real ClamAV daemon and a local, deterministic test
// signature database. The signature matches benign qualification text;
// production signature freshness is a separate operator release requirement.
func TestDT09ActualClamdSignatureDatabase(t *testing.T){
 if os.Getenv("DT09_REAL_CLAMD")!="1"{t.Skip("requires local ClamAV daemon")}
 clamd,err:=exec.LookPath("clamd");if err!=nil{t.Fatal(err)}
 root:=t.TempDir()
 db:=filepath.Join(root,"db")
 if err=os.Mkdir(db,0700);err!=nil{t.Fatal(err)}
 flagged:=[]byte("DT09 benign scanner qualification marker, not malware.\n")
 clean:=[]byte("DT09 ordinary scanner qualification content.\n")
 hash:=md5.Sum(flagged)
 signature:=fmt.Sprintf("%x:%d:DT09.Qualification.Benign\n",hash,len(flagged))
 if err=os.WriteFile(filepath.Join(db,"qualification.hdb"),[]byte(signature),0600);err!=nil{t.Fatal(err)}
 socket:=filepath.Join(root,"clamd.sock")
 conf:=filepath.Join(root,"clamd.conf")
 config:=fmt.Sprintf("Foreground yes\nDatabaseDirectory %s\nLocalSocket %s\nLocalSocketMode 600\nMaxThreads 2\nStreamMaxLength 16M\nMaxScanSize 16M\nMaxFileSize 16M\n",db,socket)
 if err=os.WriteFile(conf,[]byte(config),0600);err!=nil{t.Fatal(err)}
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,clamd,"--config-file="+conf)
 var log bytes.Buffer
 cmd.Stdout=&log;cmd.Stderr=&log
 if err=cmd.Start();err!=nil{t.Fatal(err)}
 defer func(){cancel();_ = cmd.Wait();if t.Failed(){t.Log(log.String())}}()
 ready:=false
 for deadline:=time.Now().Add(15*time.Second);time.Now().Before(deadline);{
  c,err:=net.DialTimeout("unix",socket,100*time.Millisecond)
  if err==nil{
   _=c.SetDeadline(time.Now().Add(time.Second))
   _,_=io.WriteString(c,"zPING\x00")
   response,e:=bufio.NewReader(c).ReadString(0)
   _=c.Close()
   if e==nil&&response=="PONG\x00"{ready=true;break}
  }
  time.Sleep(100*time.Millisecond)
 }
 if !ready{t.Fatal("real ClamAV socket not ready")}
 for _,tc:=range []struct{name string;body []byte;verdict ScanVerdict;want error}{
  {"clean",clean,ScanClean,nil},
  {"signature_match",flagged,ScanQuarantine,ErrContentQuarantined},
 }{
  t.Run(tc.name,func(t *testing.T){
   scanner,err:=NewClamdScanner(socket,"qualification-clamd",func(context.Context,string)(io.ReadCloser,error){return io.NopCloser(bytes.NewReader(tc.body)),nil},1024,5*time.Second)
   if err!=nil{t.Fatal(err)}
   sum:=sha256.Sum256(tc.body)
   result,err:=(QuarantineGate{Scanner:scanner}).Inspect(ctx,Inspection{AssetID:"qualification",MimeType:"video/mp4",SourceRef:"owner-local",SizeBytes:uint64(len(tc.body)),SHA256:hex.EncodeToString(sum[:])})
   if !errors.Is(err,tc.want)||result.Verdict!=tc.verdict{t.Fatalf("real engine verdict %q error %v",result.Verdict,err)}
  })
 }
}
