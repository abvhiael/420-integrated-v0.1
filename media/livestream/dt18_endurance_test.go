package livestream

import (
 "bytes"
 "context"
 "errors"
 "fmt"
 "os"
 "testing"
 "time"
 "github.com/420integrated/420-integrated/media/api"
)

// Exercise actual durable owner clip admission and delivery over a bounded
// logical timeline. The authority and normalized bytes are controlled
// fixtures; DT-R11 retains the actual registry, scanner and codec evidence.
type dt18Codec struct{ output []byte; unavailable bool }
func(c *dt18Codec) NormalizeBroadcastClip(context.Context,[]byte)([]byte,error){
 if c.unavailable{return nil,errors.New("controlled codec unavailable")}
 return append([]byte(nil),c.output...),nil
}

func TestDT18BroadcastEnduranceAndReconnect(t *testing.T){
 root:=t.TempDir()
 if err:=os.Chmod(root,0700);err!=nil{t.Fatal(err)}
 output,err:=os.ReadFile("../storage/testdata/dt-r08-sample.mp4")
 if err!=nil||len(output)==0||len(output)>256<<10{t.Fatal("bounded media fixture",err)}
 codec:=&dt18Codec{output:output}
 wallet:=fmt.Sprintf("0x%040x",1);var ref [32]byte;ref[31]=1
 authority:=dt11Authority{map[[32]byte]string{ref:wallet}}
 sessions:=dt11Sessions{"owner":dt11Claims(wallet,"original",420),"reconnect":dt11Claims(wallet,"replacement",420)}
 clock:=time.Now().UTC()
 runtime,err:=openBroadcastRuntime(root,"dt18-endurance",420,"testnet",authority,codec)
 if err!=nil{t.Fatal(err)}
 defer func(){_ = runtime.Close()}()
 runtime.now=func()time.Time{return clock}
 server:=dt11Server(sessions,420)
 if err=server.ConfigureBrowserBroadcasts(runtime);err!=nil{t.Fatal(err)}
 h:=dt11HTTP{t,server};id:=dt11ID(18);path:="/v1/broadcasts/"+id
 h.call("POST","/v1/broadcasts","owner",api.BroadcastCreate{ID:id,StreamRef:fmt.Sprintf("0x%064x",1),Title:"Bounded endurance fixture",Duration:300},200,"")
 token:="owner"
 grant:=func()api.BroadcastGrant{return dt11Data[api.BroadcastGrant](t,h.call("POST",path+"/grant",token,struct{}{},200,""))}
 g:=grant();deadline:=g.Session.ExpiresAt
 data:=bytes.Repeat([]byte{0x42},64)
 for seq:=uint64(1);seq<=60;seq++{
  clock=clock.Add(3*time.Second)
  if seq==20{
   codec.unavailable=true
   h.call("POST",path+"/clip",token,api.BroadcastClip{Sequence:seq,Credential:g.Credential,Data:data},503,"")
   if runtime.state.Records[id].View.Sequence!=seq-1{t.Fatal("failed processing committed a sequence")}
   codec.unavailable=false;clock=clock.Add(3*time.Second)
  }
  if seq==31{
   if err=runtime.Close();err!=nil{t.Fatal(err)}
   runtime,err=openBroadcastRuntime(root,"dt18-endurance",420,"testnet",authority,codec)
   if err!=nil{t.Fatal(err)}
   runtime.now=func()time.Time{return clock}
   server=dt11Server(sessions,420)
   if err=server.ConfigureBrowserBroadcasts(runtime);err!=nil{t.Fatal(err)}
   h.server=server
   if public,err:=runtime.Public(context.Background());err!=nil||len(public.Items)!=0{t.Fatal("restart served stale clips")}
   if runtime.state.Records[id].View.Sequence!=30{t.Fatal("restart lost committed sequence")}
   token="reconnect";g=grant()
   if !g.Session.ExpiresAt.Equal(deadline){t.Fatal("restart extended hard deadline")}
  }else if !g.ExpiresAt.After(clock.Add(5*time.Second)){g=grant()}
  clip:=api.BroadcastClip{Sequence:seq,Credential:g.Credential,Data:data}
  v:=dt11Data[api.BroadcastView](t,h.call("POST",path+"/clip",token,clip,200,""))
  if v.Sequence!=seq||v.Status!="LIVE"||!v.ExpiresAt.Equal(deadline){t.Fatal(v)}
  res:=h.call("GET","/v1/broadcast-viewers/"+id+"/"+fmt.Sprint(seq),"",nil,200,"")
  if !bytes.Equal(res.Body.Bytes(),output){t.Fatal("wrong delivered bytes")}
  if len(runtime.state.Records[id].Clips)>2{t.Fatal("unbounded clip retention")}
  if seq>2{if _,err=runtime.Read(context.Background(),id,seq-2);err==nil{t.Fatal("expired clip retained")}}
 }
 if got:=runtime.state.Records[id].TotalBytes;got!=60*uint64(len(data)){t.Fatal("incorrect cumulative admission",got)}
 h.call("POST",path+"/stop",token,struct{}{},200,"")
 if public,err:=runtime.Public(context.Background());err!=nil||len(public.Items)!=0{t.Fatal("stopped stream public")}
 t.Log("60 confirmed clips, logical 183-second timeline, codec outage, credential renewal, cold reconnect, two-clip retention and final stop PASS")
}
