package livestream

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "testing"
 "time"

 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/node/ethadapter"
 "github.com/420integrated/420-integrated/media/node/mediaprocessor"
 "github.com/420integrated/420-integrated/media/security"
)

type dt11Sessions map[string]security.SessionClaims
func(s dt11Sessions) Verify(_ context.Context,token string)(security.SessionClaims,error){
 c,ok:=s[token];if !ok{return c,security.ErrSessionRequired};return c,nil
}
type dt11RPC struct{ethadapter.RPC; unavailable bool}
func(r *dt11RPC) Call(ctx context.Context,method string,p,result any)error{
 if r.unavailable{return errors.New("qualification provider unavailable")};return r.RPC.Call(ctx,method,p,result)
}
type dt11HTTP struct{t *testing.T;server *api.Server}
func(h dt11HTTP) call(method,path,token string,payload any,status int,rg string)*httptest.ResponseRecorder{
 h.t.Helper();var raw []byte
 if payload!=nil{raw,_=json.Marshal(payload)}
 req:=httptest.NewRequest(method,path,bytes.NewReader(raw))
 if token!=""{req.Header.Set("Authorization","Bearer "+token)}
 if rg!=""{req.Header.Set("Range",rg)}
 if payload!=nil{req.Header.Set("Content-Type","application/json")}
 w:=httptest.NewRecorder();h.server.Handler().ServeHTTP(w,req)
 if w.Code!=status{h.t.Fatalf("%s %s: status=%d want=%d body=%s",method,path,w.Code,status,w.Body.String())}
 if !strings.Contains(w.Header().Get("Cache-Control"),"no-store"){h.t.Fatal("broadcast cache boundary missing")}
 return w
}
func dt11Data[T any](t *testing.T,w *httptest.ResponseRecorder)T{
 t.Helper();var e api.Envelope[T];if json.Unmarshal(w.Body.Bytes(),&e)!=nil||e.Version!="v1"{t.Fatal("invalid response envelope")};return e.Data
}
func dt11ID(n int)string{return fmt.Sprintf("10000000-0000-4000-8000-%012d",n)}
func dt11Claims(wallet,session string,chain uint64)security.SessionClaims{
 return security.SessionClaims{SessionID:session,Actor:wallet,Wallet:wallet,ChainID:chain,Network:"testnet",ExpiresAt:time.Now().Add(2*time.Hour),Capabilities:map[string]bool{"media.livestream":true}}
}
func dt11Server(s dt11Sessions,chain uint64)*api.Server{return &api.Server{Security:&api.SecurityConfig{Sessions:s,ExpectedChainID:chain,ExpectedNetwork:"testnet"}}}

func TestDT11BroadcastCanonical(t *testing.T){
 rpcURL,registry,image,stream,owner,other,socket:=os.Getenv("DT11_RPC"),os.Getenv("DT11_REGISTRY"),os.Getenv("DT11_CODEC_IMAGE"),os.Getenv("DT11_STREAM"),strings.ToLower(os.Getenv("DT11_OWNER")),strings.ToLower(os.Getenv("DT11_OTHER")),os.Getenv("DT11_CLAMD_SOCKET")
 if rpcURL==""||registry==""||image==""||stream==""||owner==""||socket==""{t.Skip("requires actual local registry, codec and scanner fixture")}
 if os.Getuid()==0||os.Getgid()==0{t.Fatal("qualification must run as non-root")}
 ctx:=context.Background()
 real,e:=ethadapter.NewHTTPRPC(rpcURL,&http.Client{Timeout:4*time.Second});if e!=nil{t.Fatal(e)}
 rpc:=&dt11RPC{RPC:real}
 var ch string;var genesis struct{Hash string};var code string
 if e=rpc.Call(ctx,"eth_chainId",[]any{},&ch);e!=nil{t.Fatal(e)}
 chain,e:=strconv.ParseUint(strings.TrimPrefix(ch,"0x"),16,64);if e!=nil{t.Fatal(e)}
 if e=rpc.Call(ctx,"eth_getBlockByNumber",[]any{"0x0",false},&genesis);e!=nil{t.Fatal(e)}
 if e=rpc.Call(ctx,"eth_getCode",[]any{registry,"latest"},&code);e!=nil{t.Fatal(e)}
 deployed,e:=hex.DecodeString(strings.TrimPrefix(code,"0x"));if e!=nil||len(deployed)==0{t.Fatal("registry code")}
 root,codecRoot:=t.TempDir(),t.TempDir()
 for _,p:=range []string{root,codecRoot}{if e=os.Chmod(p,0700);e!=nil{t.Fatal(e)}}
 scanner,e:=security.NewClamdScanner(socket,"dt11-local-signature-fixture",func(_ context.Context,p string)(io.ReadCloser,error){
  if !strings.HasPrefix(p,codecRoot+string(os.PathSeparator)){return nil,ErrInvalidRequest};return os.Open(p)
 },256<<10,5*time.Second);if e!=nil{t.Fatal(e)}
 cfg:=BroadcastConfig{Root:root,Registry:registry,StreamsSelector:"0x7f7bd2df",GenesisHash:genesis.Hash,RegistryCodeHash:sha256.Sum256(deployed),Codec:mediaprocessor.IsolatedConfig{Root:codecRoot,Image:image,User:strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid()),CPUs:1,Pids:64,MemoryBytes:512<<20,TempBytes:16<<20,MaxInputBytes:48<<10,MaxOutputBytes:256<<10,MaxMediaSeconds:5}}
 sessions:=dt11Sessions{"owner":dt11Claims(owner,"owner-session",chain),"same":dt11Claims(owner,"different-session",chain),"other":dt11Claims(other,"other-session",chain)}
 server:=dt11Server(sessions,chain);rt,e:=ConfigureBroadcastRuntime(server,cfg,rpc,scanner);if e!=nil{t.Fatal(e)}
 defer func(){_ = rt.Close()}()
 clock:=time.Now().UTC();rt.now=func()time.Time{return clock}
 h:=dt11HTTP{t,server};id:=dt11ID(1);base:="/v1/broadcasts";p:=base+"/"+id
 in:=api.BroadcastCreate{ID:id,StreamRef:stream,Title:"Canonical test broadcast",Duration:300}
 create:=func(token string,in api.BroadcastCreate,code int)*httptest.ResponseRecorder{return h.call("POST",base,token,in,code,"")}
 h.call("POST",base,"",in,401,"");create("other",in,403)
 created:=dt11Data[api.BroadcastView](t,create("owner",in,200));if created.Status!="CREATED"{t.Fatal(created)}
 create("owner",in,200);changed:=in;changed.Title="different";create("owner",changed,409)
 h.call("GET",p,"other",nil,404,"")
 if len(dt11Data[api.Page[api.BroadcastView]](t,h.call("GET",base,"other",nil,200,"")).Items)!=0{t.Fatal("foreign sessions disclosed")}
 if len(dt11Data[api.Page[api.BroadcastView]](t,h.call("GET",base,"owner",nil,200,"")).Items)!=1{t.Fatal("session not persisted")}
 h.call("POST",p+"/grant","owner",struct{}{},403,"")
 tx:=func(signature string,args ...string){
  t.Helper();argv:=[]string{"send","--rpc-url",rpcURL,"--from",owner,"--unlocked",registry,signature};argv=append(argv,args...);if out,e:=exec.Command("cast",argv...).CombinedOutput();e!=nil{t.Fatalf("local canonical transaction: %v %s",e,out)}
 }
 tx("setLive(bytes32,bool)",stream,"true")
 grant:=func(token string)api.BroadcastGrant{return dt11Data[api.BroadcastGrant](t,h.call("POST",p+"/grant",token,struct{}{},200,""))}
 g:=grant("owner");if g.Session.Status!="WAITING"||len(g.Credential)!=43||g.ExpiresAt.Sub(clock)>90*time.Second{t.Fatal("grant contract")}
 journal,e:=os.ReadFile(filepath.Join(root,"broadcast.json"));if e!=nil||bytes.Contains(journal,[]byte(g.Credential)){t.Fatal("raw credential persisted")}
 second:=in;second.ID=dt11ID(2);create("owner",second,200);h.call("POST",base+"/"+second.ID+"/grant","owner",struct{}{},409,"")
 public:=func()[]api.BroadcastView{return dt11Data[api.Page[api.BroadcastView]](t,h.call("GET","/v1/broadcast-viewers","",nil,200,"")).Items}
 if len(public())!=0{t.Fatal("grant alone advertised live")}
 input:=filepath.Join(t.TempDir(),"clip.webm")
 cmd:=exec.Command("ffmpeg","-nostdin","-hide_banner","-loglevel","error","-f","lavfi","-i","color=c=green:s=160x120:r=10","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-t","2.6","-c:v","libvpx","-b:v","64k","-c:a","libopus","-b:a","16k","-y",input)
 if out,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("fixture: %v %s",e,out)}
 raw,e:=os.ReadFile(input);if e!=nil||len(raw)>api.BroadcastClipMax{t.Fatal("invalid fixture")}
 clip:=api.BroadcastClip{Sequence:1,Credential:g.Credential,Data:raw}
 send:=func(token string,c api.BroadcastClip,code int)*httptest.ResponseRecorder{return h.call("POST",p+"/clip",token,c,code,"")}
 send("same",clip,403);send("other",clip,404)
 bad:=clip;bad.Credential=strings.Repeat("a",43);send("owner",bad,403)
 got:=dt11Data[api.BroadcastView](t,send("owner",clip,200));if got.Status!="LIVE"||got.Sequence!=1||len(public())!=1{t.Fatal(got)}
 send("owner",clip,200);tooFast:=clip;tooFast.Sequence=2;send("owner",tooFast,429)
 viewer:="/v1/broadcast-viewers/"+id+"/1"
 w:=h.call("GET",viewer,"",nil,200,"");if w.Header().Get("Content-Type")!="video/mp4"||w.Body.Len()<32||!bytes.Contains(w.Body.Bytes()[:32],[]byte("ftyp")){t.Fatal("not normalized MP4")}
 normalized:=filepath.Join(t.TempDir(),"output.mp4");if e=os.WriteFile(normalized,w.Body.Bytes(),0600);e!=nil{t.Fatal(e)}
 if out,e:=exec.Command("ffprobe","-v","error","-show_entries","stream=codec_name,codec_type","-of","json",normalized).CombinedOutput();e!=nil||!bytes.Contains(out,[]byte("h264"))||!bytes.Contains(out,[]byte("aac")){t.Fatalf("actual output probe: %v %s",e,out)}
 h.call("HEAD",viewer,"",nil,200,"");rangeOut:=h.call("GET",viewer,"",nil,206,"bytes=0-15");if rangeOut.Body.Len()!=16{t.Fatal("range length")}
 h.call("GET",viewer,"",nil,416,"bytes=0-1,3-4")
 rpc.unavailable=true;if len(public())!=0{t.Fatal("provider outage advertised live")};h.call("GET",viewer,"",nil,503,"");send("owner",tooFast,503);rpc.unavailable=false
 before:=g.Session.ExpiresAt
 if e=rt.Close();e!=nil{t.Fatal(e)}
 server=dt11Server(sessions,chain);rt,e=ConfigureBroadcastRuntime(server,cfg,rpc,scanner);if e!=nil{t.Fatal(e)}
 rt.now=func()time.Time{return clock};h.server=server
 if len(public())!=0{t.Fatal("cold restart served stale bytes")}
 v:=dt11Data[api.BroadcastView](t,h.call("GET",p,"owner",nil,200,""));if v.Status!="INTERRUPTED"||v.Sequence!=1||!v.ExpiresAt.Equal(before){t.Fatal(v)}
 send("owner",tooFast,403)
 g=grant("same");if g.Session.Sequence!=1||!g.Session.ExpiresAt.Equal(before){t.Fatal("reconnect changed canonical duration")}
 clock=clock.Add(3*time.Second);tooFast.Credential=g.Credential;send("owner",tooFast,403);send("same",tooFast,200)
 if len(public())!=1{t.Fatal("reconnect did not resume")}
 tx("setLive(bytes32,bool)",stream,"false")
 if len(public())!=0{t.Fatal("offline stream advertised")};h.call("GET","/v1/broadcast-viewers/"+id+"/2","",nil,403,"");h.call("POST",p+"/grant","same",struct{}{},403,"")
 tx("setLive(bytes32,bool)",stream,"true")
 clock=clock.Add(91*time.Second);if len(public())!=0{t.Fatal("expired credential served")};send("same",tooFast,403)
 g=grant("owner");if !g.Session.ExpiresAt.Equal(before){t.Fatal("lease extended hard duration")}
 clock=before.Add(time.Second);h.call("POST",p+"/grant","owner",struct{}{},409,"");if len(public())!=0{t.Fatal("expired broadcast served")}
 if dt11Data[api.BroadcastView](t,h.call("GET",p,"owner",nil,200,"")).Status!="EXPIRED"{t.Fatal("expiration not persisted")}
 p=base+"/"+second.ID;g=grant("owner");rpc.unavailable=true
 h.call("POST",p+"/stop","other",struct{}{},404,"");stopped:=dt11Data[api.BroadcastView](t,h.call("POST",p+"/stop","owner",struct{}{},200,""));if stopped.Status!="CLOSED"{t.Fatal(stopped)}
 rpc.unavailable=false;h.call("POST",p+"/grant","owner",struct{}{},409,"")
 // The code-hash and chain pin are actually exercised against deployed bytecode.
 wrong:=cfg.RegistryCodeHash;wrong[0]^=0xff
 a,e:=NewPinnedStreamAuthority(rpc,registry,cfg.StreamsSelector,chain,cfg.GenesisHash,wrong);if e!=nil{t.Fatal(e)}
 var word [32]byte;bb,_:=hex.DecodeString(stream[2:]);copy(word[:],bb);if _,e=a.Snapshot(ctx,word);e==nil{t.Fatal("wrong registry identity admitted")}
 t.Log("DT11 actual MediaStreamRegistry420, canonical live/offline checks, real scanned/normalized WebM, scoped HTTP, durable reconnect, provider outage and expiry PASS")
}
type dt11Authority struct{owners map[[32]byte]string}
func(a dt11Authority) Snapshot(_ context.Context,w [32]byte)(StreamSnapshot,error){return StreamSnapshot{Controller:a.owners[w],Live:true},nil}
type dt11NoCodec struct{}
func(dt11NoCodec) NormalizeBroadcastClip(context.Context,[]byte)([]byte,error){return nil,errors.New("not called in capacity test")}
func TestDT11BroadcastCapacity(t *testing.T){
 root:=t.TempDir();if e:=os.Chmod(root,0700);e!=nil{t.Fatal(e)}
 a:=dt11Authority{map[[32]byte]string{}};sessions:=dt11Sessions{}
 for i:=1;i<=5;i++{wallet:=fmt.Sprintf("0x%040x",i);var ref [32]byte;ref[31]=byte(i);a.owners[ref]=wallet;sessions[strconv.Itoa(i)]=dt11Claims(wallet,strconv.Itoa(i),420)}
 rt,e:=openBroadcastRuntime(root,"capacity-fixture",420,"testnet",a,dt11NoCodec{});if e!=nil{t.Fatal(e)};defer rt.Close()
 if second,e:=openBroadcastRuntime(root,"capacity-fixture",420,"testnet",a,dt11NoCodec{});e==nil{second.Close();t.Fatal("duplicate owner acquired journal")}
 s:=dt11Server(sessions,420);if e=s.ConfigureBrowserBroadcasts(rt);e!=nil{t.Fatal(e)};h:=dt11HTTP{t,s}
 for i:=1;i<=5;i++{in:=api.BroadcastCreate{ID:dt11ID(i),StreamRef:fmt.Sprintf("0x%064x",i),Title:"capacity fixture",Duration:60};token:=strconv.Itoa(i);h.call("POST","/v1/broadcasts",token,in,200,"");code:=200;if i==5{code=429};h.call("POST","/v1/broadcasts/"+in.ID+"/grant",token,struct{}{},code,"")}
 h.call("POST","/v1/broadcasts/"+dt11ID(1)+"/stop","1",struct{}{},200,"");h.call("POST","/v1/broadcasts/"+dt11ID(5)+"/grant","5",struct{}{},200,"")
 h.call("POST","/v1/broadcasts","1",api.BroadcastCreate{ID:dt11ID(6),StreamRef:fmt.Sprintf("0x%064x",1),Title:"overlong",Duration:1801},400,"")
}
