package mediaprocessor

import (
 "context"
 "encoding/json"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestDT09ActualResourceBounds(t *testing.T){
 e,src,_:=derivativeFixture(t)
 normal:=e.cfg
 p:=profile(id(1));p.Width=160;p.Height=120;p.VideoCodec="h264";p.AudioCodec="aac";p.Container="mp4"
 run:=func(t *testing.T,name string,limit func(*IsolatedConfig)){
  t.Helper()
  e.cfg=normal;limit(&e.cfg)
  ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
  _,args,err:=command(p,src,filepath.Join(e.cfg.Root,name));if err!=nil{t.Fatal(err)}
  result,err:=e.RunVerified(ctx,"ffmpeg",args)
  if err==nil||result!=([32]byte{}){t.Fatal("out-of-policy artifact accepted")}
 }
 t.Run("input_size",func(t *testing.T){run(t,"input-limit",func(c *IsolatedConfig){c.MaxInputBytes=1})})
 t.Run("duration",func(t *testing.T){run(t,"duration-limit",func(c *IsolatedConfig){c.MaxMediaSeconds=1})})
 t.Run("output_size",func(t *testing.T){run(t,"output-limit",func(c *IsolatedConfig){c.MaxOutputBytes=128})})
 e.cfg=normal
 t.Run("runtime_deadline",func(t *testing.T){
  ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
  // A deterministic local-only generated stream has no natural end.
  // The context and configured CPU quota must bound its execution.
  err:=e.container(ctx,"ffmpeg",src,"",[]string{"-nostdin","-v","error","-f","lavfi","-i","color=s=320x240:r=30","-f","null","-"},io.Discard)
  if err==nil||ctx.Err()==nil{t.Fatal("deadline did not bound local codec workload",err)}
 })
 t.Run("memory_limit",func(t *testing.T){
  e.cfg=normal;e.cfg.MemoryBytes=64<<20
  ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
  // Synthetic frame exceeds the deliberately low sandbox memory budget.
  // No host or network input is used.
  err:=e.container(ctx,"ffmpeg",src,"",[]string{"-nostdin","-v","error","-f","lavfi","-i","color=s=8192x8192:r=1","-frames:v","1","-f","null","-"},io.Discard)
  if err==nil{t.Fatal("oversized synthetic frame exceeded the memory budget without rejection")}
 })
 e.cfg=normal
 t.Run("enforced_container_configuration",func(t *testing.T){
  ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
  invoked:=false
  original:=e.run
  e.run=func(ctx context.Context,bin string,args []string,out,stderr io.Writer)error{
   if bin!="docker"||len(args)==0||args[0]!="run"{return original(ctx,bin,args,out,stderr)}
   invoked=true
   var create []string;create=append(create,"create")
   var name string
   for i:=1;i<len(args);i++{
    if args[i]=="--rm"{continue}
    if args[i]=="--name"&&i+1<len(args){name=args[i+1]}
    create=append(create,args[i])
   }
   if name==""{t.Fatal("missing container identity")}
   if b,err:=exec.CommandContext(ctx,"docker",create...).CombinedOutput();err!=nil{t.Fatalf("create: %v %s",err,b)}
   defer exec.Command("docker","rm","-f",name).Run()
   raw,err:=exec.CommandContext(ctx,"docker","inspect",name).Output();if err!=nil{t.Fatal(err)}
   var got []struct{HostConfig struct{Memory,MemorySwap,NanoCpus int64;PidsLimit int64;ReadonlyRootfs bool;NetworkMode string;CapDrop []string;Tmpfs map[string]string}}
   if json.Unmarshal(raw,&got)!=nil||len(got)!=1{t.Fatal("malformed runtime configuration")}
   h:=got[0].HostConfig
   if h.Memory!=int64(normal.MemoryBytes)||h.MemorySwap!=int64(normal.MemoryBytes)||h.NanoCpus!=int64(normal.CPUs)*1000000000||h.PidsLimit!=int64(normal.Pids)||!h.ReadonlyRootfs||h.NetworkMode!="none"||len(h.CapDrop)!=1||h.CapDrop[0]!="ALL"||!strings.Contains(h.Tmpfs["/tmp"],"size="){t.Fatalf("actual runtime limits differ: %+v",h)}
   // Start the inspected configuration instead of running a second codec.
   return original(ctx,"docker",[]string{"start","-a",name},out,stderr)
  }
  defer func(){e.run=original}()
  if err:=e.container(ctx,"ffprobe",src,"",[]string{"-v","error","-show_entries","format=duration","-of","json","/input"},io.Discard);err!=nil||!invoked{t.Fatal("container limits not qualified",err)}
 })
 if _,err:=os.Stat(src);err!=nil{t.Fatal("source removed",err)}
}
