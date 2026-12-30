//go:build ss07_canonical_fixture

package storage

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/authority"
 security "github.com/420integrated/420-integrated/media/security"
)

type dt08Sessions map[string]security.SessionClaims
func(m dt08Sessions)Verify(_ context.Context,t string)(security.SessionClaims,error){c,ok:=m[t];if !ok{return c,security.ErrSessionRequired};return c,nil}
type dt08Rights struct{ subjects map[[32]byte]authority.RightsSubject; rights map[[32]byte]authority.Right }
func(r dt08Rights)Subject(_ context.Context,k [32]byte)(authority.RightsSubject,error){return r.subjects[k],nil}
func(r dt08Rights)Right(_ context.Context,k [32]byte)(authority.Right,error){return r.rights[k],nil}
func(r dt08Rights)CanUse(context.Context,[32]byte,string,[32]byte)(bool,error){return false,nil}
type dt08Discovery struct{ e provider.ResourceEndpoint }
func(d dt08Discovery)DiscoverResources(context.Context,provider.ResourceDiscoveryRequest)([]provider.ResourceEndpoint,error){return []provider.ResourceEndpoint{d.e},nil}
func dt08word(n uint64)[32]byte{var a [32]byte;binary.BigEndian.PutUint64(a[24:],n);return a}
func dt08hex(a [32]byte)string{return "0x"+hex.EncodeToString(a[:])}
func dt08wallet(a [32]byte)string{return "0x"+hex.EncodeToString(a[12:])}
func dt08encode(a [][32]byte)string{var b strings.Builder;b.WriteString("0x");for _,v:=range a{b.WriteString(hex.EncodeToString(v[:]))};return b.String()}
func dt08box(kind string,data []byte)[]byte{b:=make([]byte,8+len(data));binary.BigEndian.PutUint32(b,uint32(len(b)));copy(b[4:8],kind);copy(b[8:],data);return b}
func dt08media(t *testing.T)[]byte{
 t.Helper();data,e:=os.ReadFile("testdata/dt-r08-sample.mp4");if e!=nil{t.Fatal(e)}
 // A legal free box extends the real encoded video across chunk boundaries.
 return append(data,dt08box("free",bytes.Repeat([]byte{0},api.UploadChunkBytes+1024))...)
}
type dt08Placement struct{
 admission api.UploadAdmission
 wallet string
 agreement,manifest,place,commit,reservation [][32]byte
 retired atomic.Bool
}
func dt08new(n uint64,data []byte,now time.Time)*dt08Placement{
 root:=sha256.Sum256(data);owner,aid,rid,cid,oid,mid,subject,right:=dt08word(n+1),dt08word(n+2),dt08word(n+3),dt08word(n+4),dt08word(n+5),dt08word(n+6),dt08word(n+7),dt08word(n+8)
 node,providerID,scheme,mhash:=dt08word(900),dt08word(901),dt08word(902),dt08word(n+9)
 size,start,end:=dt08word(uint64(len(data))),dt08word(uint64(now.Add(-time.Hour).Unix())),dt08word(uint64(now.Add(time.Hour).Unix()))
 a:=make([][32]byte,18);a[0]=owner;a[2]=oid;a[3]=root;a[4]=mhash;a[7]=scheme;a[8]=cid;a[9]=rid;a[10]=size;a[11]=start;a[12]=end;a[13]=dt08word(60);a[14]=dt08word(1);a[15]=dt08word(1);a[16]=dt08word(2);a[17]=dt08word(1)
 m:=make([][32]byte,13);m[0]=owner;m[1]=oid;m[2]=root;m[3]=mhash;m[6]=size;m[8]=dt08word(1);m[9]=dt08word(1);m[10]=dt08word(1);m[11]=dt08word(1);m[12]=dt08word(1)
 c:=make([][32]byte,10);c[0]=providerID;c[1]=node;c[2]=scheme;c[3]=root;c[6]=size;c[7]=start;c[8]=end;c[9]=dt08word(1)
 in:=api.UploadAdmission{ObjectID:dt08hex(oid),ManifestID:dt08hex(mid),AgreementID:dt08hex(aid),ReservationID:dt08hex(rid),CommitmentID:dt08hex(cid),NodeID:dt08hex(node),Digest:hex.EncodeToString(root[:]),Size:uint64(len(data)),Mime:"video/mp4",Visibility:"PRIVATE",RightsSubject:dt08hex(subject),RightID:dt08hex(right)}
 return &dt08Placement{admission:in,wallet:dt08wallet(owner),agreement:a,manifest:m,place:[][32]byte{mid,aid,cid,node,root,size,dt08word(0),dt08word(1)},commit:c,reservation:[][32]byte{node,aid,size,end,dt08word(1),dt08word(1)}}
}
func TestDT08ScopedUploadCanonicalProviderRecovery(t *testing.T){
 ctx:=context.Background();now:=time.Now().UTC();data:=dt08media(t);a,b,c:=dt08new(100,data,now),dt08new(200,data,now),dt08new(300,data,now);placements:=[]*dt08Placement{a,b,c};var wrongChain atomic.Bool
 rpc:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var q struct{Method string;Params []json.RawMessage};if e:=json.NewDecoder(r.Body).Decode(&q);e!=nil{t.Error(e);http.Error(w,"bad",400);return}
  var result any
  switch q.Method{
  case "eth_chainId":result="0x1a4";if wrongChain.Load(){result="0x1a5"}
  case "eth_blockNumber":result="0x10"
  case "eth_getBlockByNumber":result=map[string]string{"number":"0x10","hash":dt08hex(dt08word(999))}
  case "eth_call":
   var x map[string]string;var tag string;json.Unmarshal(q.Params[0],&x);json.Unmarshal(q.Params[1],&tag)
   raw:=x["data"];if tag!="0x10"||len(raw)<74{t.Error("unpinned call");http.Error(w,"bad",400);return}
   arg:="0x"+raw[10:74];sel:=raw[2:10];var p *dt08Placement
   for _,v:=range placements{
    if sel=="a7f3a0b6"{
     if len(raw)>=138&&arg==dt08hex(v.agreement[0])&&"0x"+raw[74:138]==v.admission.ObjectID{p=v;break}
    }else if arg==v.admission.AgreementID||arg==v.admission.CommitmentID||arg==v.admission.ReservationID||arg==v.admission.ManifestID{p=v;break}
   }
   if p==nil{http.Error(w,"unknown placement",400);return}
   flag:=dt08word(1);if p.retired.Load(){flag=dt08word(0)}
   switch sel{
   case "f42eb765":a:=append([][32]byte{},p.agreement...);if p.retired.Load(){a[16]=dt08word(3)};result=dt08encode(a)
   case "a7f3a0b6":result=dt08encode([][32]byte{p.place[0]})
   case "7858c268":result=dt08encode(p.manifest)
   case "3f1a839d":result=dt08encode(p.place)
   case "7795820c":result=dt08encode(p.commit)
   case "ec68555f":r:=append([][32]byte{},p.reservation...);r[4]=flag;result=dt08encode(r)
   case "2edee207","cedd3a0e","fda445d7":result=dt08encode([][32]byte{flag})
   case "5e16336d":result=dt08encode([][32]byte{dt08word(1)})
   default:t.Errorf("unknown selector %s",sel);http.Error(w,"bad",400);return
   }
  default:http.Error(w,"bad",400);return
  }
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(map[string]any{"jsonrpc":"2.0","id":1,"result":result})
 }));defer rpc.Close()
 addr:=func(n uint64)string{return dt08wallet(dt08word(n))}
 reader:=provider.RPCStorageReader{Backend:provider.RPCBackend{URL:rpc.URL,Client:rpc.Client()},Contracts:provider.RPCStorageContracts{Agreement:addr(1),Commitment:addr(2),Capacity:addr(3),Settlement:addr(4),Scheme:addr(5),Manifest:addr(6)}}
 rights:=dt08Rights{map[[32]byte]authority.RightsSubject{},map[[32]byte]authority.Right{}}
 sessions:=dt08Sessions{};handlers:=map[string]http.Handler{};runtimes:=map[string]*provider.Runtime{}
 for i,p:=range placements{
  r:=scopedRecord{Admission:p.admission,Wallet:p.wallet};evidence,e:=reader.VerifyMediaPlacement(ctx,placement(r),false);if e!=nil{t.Fatal(e)}
  h,rt,e:=provider.SS07FixtureTransport(evidence.Assignment,t.TempDir(),"read-only","write-only");if e!=nil{t.Fatal(e)}
  handlers[p.admission.CommitmentID]=h;runtimes[p.wallet]=rt
  sid,rid:=word(p.admission.RightsSubject),word(p.admission.RightID)
  rights.subjects[sid]=authority.RightsSubject{Controller:p.wallet,ProvenanceHash:word(p.admission.Digest)}
  rights.rights[rid]=authority.Right{SubjectID:sid,Holder:p.wallet,Effective:true}
  sessions[fmt.Sprintf("wallet-%d",i)]=security.SessionClaims{SessionID:fmt.Sprintf("session-%d",i),Actor:p.wallet,Wallet:p.wallet,ChainID:420,Network:"testnet",ExpiresAt:now.Add(time.Hour),Capabilities:map[string]bool{"media.upload":true,"media.read":true,"media.retire":true}}
 }
 var loseAck atomic.Bool;loseAck.Store(true)
 tls:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  id:=strings.TrimPrefix(r.URL.Path,"/v1/shards/");h:=handlers[id];if h==nil{http.NotFound(w,r);return}
  if r.Method=="PUT"&&id==a.admission.CommitmentID&&loseAck.CompareAndSwap(true,false){
   rec:=httptest.NewRecorder();h.ServeHTTP(rec,r);if rec.Code!=200&&rec.Code!=201{t.Errorf("provider did not store: %d %s",rec.Code,rec.Body.String())};http.Error(w,"lost acknowledgement",503);return
  }
  h.ServeHTTP(w,r)
 }));defer tls.Close()
 p:=provider.MediaProvider{Reader:reader,Origin:tls.URL,ServiceID:"storage-fixture",ReadToken:"read-only",WriteToken:"write-only",Client:tls.Client(),Discovery:dt08Discovery{provider.ResourceEndpoint{ProviderID:dt08hex(dt08word(901)),NodeID:a.admission.NodeID,ServiceID:"storage-fixture",Capability:provider.ResourceCapabilityStore,State:provider.ResourceServiceRunning,Endpoint:tls.URL}}}
 root:=t.TempDir();if e:=os.Chmod(root,0700);e!=nil{t.Fatal(e)}
 mk:=func()*ScopedVideoUploads{u,e:=NewScopedVideoUploads(root,420,"testnet",p,authority.Guard{Rights:rights},runtimes[a.wallet]);if e!=nil{t.Fatal(e)};return u}
 u:=mk()
 call:=func(token,method,path string,body any)(int,[]byte){
  var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  q:=httptest.NewRequest(method,path,bytes.NewReader(raw));q.Header.Set("Authorization","Bearer "+token);q.Header.Set("Content-Type","application/json")
  s:=&api.Server{Security:&api.SecurityConfig{Sessions:sessions,ExpectedChainID:420,ExpectedNetwork:"testnet"}}
  if e:=s.ConfigureScopedUploads(u);e!=nil{t.Fatal(e)}
  w:=httptest.NewRecorder();s.Handler().ServeHTTP(w,q);return w.Code,w.Body.Bytes()
 }
 view:=func(token,method,path string,body any)api.UploadView{code,raw:=call(token,method,path,body);if code!=200{t.Fatalf("%s %s => %d %s",method,path,code,raw)};var e api.Envelope[api.UploadView];if json.Unmarshal(raw,&e)!=nil{t.Fatal(string(raw))};return e.Data}
 if code,_:=call("","POST","/v1/uploads/admit",a.admission);code!=401{t.Fatal(code)}
 wrongChain.Store(true);if code,_:=call("wallet-0","POST","/v1/uploads/admit",a.admission);code!=503{t.Fatal("wrong chain admission",code)};wrongChain.Store(false)
 first:=view("wallet-0","POST","/v1/uploads/admit",a.admission)
 second:=view("wallet-1","POST","/v1/uploads/admit",b.admission)
 if first.ID==second.ID||first.AssetID==second.AssetID||first.Size!=second.Size{t.Fatal("content collision",first,second)}
 if code,_:=call("wallet-1","POST","/v1/uploads/admit",a.admission);code==200{t.Fatal("foreign placement admitted")}
 path:="/v1/uploads/"+first.ID
 if code,_:=call("wallet-1","GET",path,nil);code!=403{t.Fatal("cross account status",code)}
 part:=func(offset int,payload []byte)api.UploadChunk{sum:=sha256.Sum256(payload);return api.UploadChunk{Offset:uint64(offset),Data:payload,SHA256:hex.EncodeToString(sum[:])}}
 bad:=part(0,data[:api.UploadChunkBytes]);bad.SHA256=strings.Repeat("0",64)
 if code,_:=call("wallet-0","POST",path+"/chunk",bad);code!=400{t.Fatal("bad digest",code)}
 chunk:=part(0,data[:api.UploadChunkBytes]);v:=view("wallet-0","POST",path+"/chunk",chunk);if v.Offset!=api.UploadChunkBytes{t.Fatal(v)}
 // Duplicate delivery and crash after data fsync but before journal publication.
 v=view("wallet-0","POST",path+"/chunk",chunk);if v.Offset!=api.UploadChunkBytes{t.Fatal(v)}
 f,e:=os.OpenFile(u.path(first.ID,".part"),os.O_APPEND|os.O_WRONLY,0600);if e!=nil{t.Fatal(e)};io.WriteString(f,"unacknowledged");f.Sync();f.Close()
 u=mk();v=view("wallet-0","POST","/v1/uploads/admit",a.admission);if v.Offset!=api.UploadChunkBytes||v.ID!=first.ID{t.Fatal("cold resume",v)}
 expired,e:=u.load(first.ID);if e!=nil{t.Fatal(e)};expired.View.ExpiresAt=now.Add(-time.Second);if e=u.save(expired);e!=nil{t.Fatal(e)}
 if code,_:=call("wallet-0","POST",path+"/chunk",part(api.UploadChunkBytes,data[api.UploadChunkBytes:]));code!=409{t.Fatal("expired authorization",code)}
 view("wallet-0","POST","/v1/uploads/admit",a.admission)
 v=view("wallet-0","POST",path+"/chunk",part(api.UploadChunkBytes,data[api.UploadChunkBytes:]));if v.Offset!=uint64(len(data)){t.Fatal(v)}
 if code,_:=call("wallet-0","POST",path+"/finish",struct{}{});code!=503{t.Fatal("lost provider acknowledgement",code)}
 if runtimes[a.wallet].Capacity().UsedBytes!=uint64(len(data)){t.Fatal("provider effect missing")}
 v=view("wallet-0","GET",path,nil);if v.State!="INGESTING"{t.Fatal("uncertain intent not durable",v)}
 u=mk();view("wallet-0","POST","/v1/uploads/admit",a.admission);v=view("wallet-0","POST",path+"/finish",struct{}{});if v.State!="STORED"{t.Fatal(v)}
 u=mk();v=view("wallet-0","POST",path+"/finish",struct{}{});if v.State!="STORED"||runtimes[a.wallet].Capacity().UsedBytes!=uint64(len(data)){t.Fatal("duplicate capacity",v)}
 if code,_:=call("wallet-1","GET",path+"/content",nil);code!=403{t.Fatal("foreign read",code)}
 if code,raw:=call("wallet-0","GET",path+"/content",nil);code!=200||!bytes.Equal(raw,data){t.Fatal("private exact bytes",code,len(raw))}
 if os.Getenv("DT09_CODEC_IMAGE")!=""{
  t.Run("DT09CanonicalDerivatives",func(t *testing.T){
   qualifyDT09CanonicalDerivatives(t,u,first.ID,a,func(p *dt08Placement){
    placements=append(placements,p)
    ev,e:=reader.VerifyMediaPlacement(ctx,placement(scopedRecord{Admission:p.admission,Wallet:p.wallet}),false);if e!=nil{t.Fatal(e)}
    h,_,e:=provider.SS07FixtureTransport(ev.Assignment,t.TempDir(),"read-only","write-only");if e!=nil{t.Fatal(e)}
    handlers[p.admission.CommitmentID]=h
   },rights)
   // The original DT08 fixture below deliberately exercises the legacy
   // upload-only composition, independently of the publication service.
   u.publication=nil
  })
 }
 other:="/v1/uploads/"+second.ID
 view("wallet-1","POST",other+"/chunk",part(0,data[:api.UploadChunkBytes]))
 view("wallet-1","POST",other+"/chunk",part(api.UploadChunkBytes,data[api.UploadChunkBytes:]))
 v=view("wallet-1","POST",other+"/finish",struct{}{});if v.State!="STORED"||runtimes[b.wallet].Capacity().UsedBytes!=uint64(len(data)){t.Fatal(v)}
 third:=view("wallet-2","POST","/v1/uploads/admit",c.admission);thirdPath:="/v1/uploads/"+third.ID
 view("wallet-2","POST",thirdPath+"/chunk",part(0,data[:api.UploadChunkBytes]))
 expiredThird,e:=u.load(third.ID);if e!=nil{t.Fatal(e)};expiredThird.View.ExpiresAt=now.Add(-25*time.Hour);if e=u.save(expiredThird);e!=nil{t.Fatal(e)}
 orphan:=strings.Repeat("f",64);if e=os.WriteFile(u.path(orphan,".part"),[]byte("orphan"),0600);e!=nil{t.Fatal(e)}
 if _,e=u.Reconcile(ctx,time.Now());e!=nil{t.Fatal(e)}
 if v=view("wallet-2","GET",thirdPath,nil);v.State!="ABANDONED"{t.Fatal("expired staging",v)}
 for _,id:=range []string{third.ID,orphan}{if _,e=os.Stat(u.path(id,".part"));!os.IsNotExist(e){t.Fatal("orphan stage retained",id,e)}}
 if runtimes[c.wallet].Capacity().UsedBytes!=0{t.Fatal("abandoned staging wrote provider bytes")}
 if code,_:=call("wallet-0","POST",path+"/abandon",struct{}{});code!=409{t.Fatal("stored object abandon",code)}
 v=view("wallet-0","POST",path+"/retire",struct{}{});if v.State!="RETIRE_PENDING"||runtimes[a.wallet].Capacity().UsedBytes==0{t.Fatal("early retirement",v)}
 if code,_:=call("wallet-0","GET",path+"/content",nil);code!=403{t.Fatal("withdrawn private bytes",code)}
 a.retired.Store(true);if _,e=u.Reconcile(ctx,time.Now());e!=nil{t.Fatal(e)}
 v=view("wallet-0","GET",path,nil);if v.State!="RETIRED"||runtimes[a.wallet].Capacity().UsedBytes!=0||runtimes[b.wallet].Capacity().UsedBytes!=uint64(len(data)){t.Fatal("canonical release or isolation",v)}
 if os.Getenv("DT14_QUALIFY")=="1"{t.Run("DT14Deletion",func(t *testing.T){
  qualifyDT14Deletion(t,u,second.ID,b,runtimes[b.wallet],sessions,func(p *dt08Placement)*provider.Runtime{
   placements=append(placements,p);ev,e:=reader.VerifyMediaPlacement(ctx,placement(scopedRecord{Admission:p.admission,Wallet:p.wallet}),false);if e!=nil{t.Fatal(e)}
   h,rt,e:=provider.SS07FixtureTransport(ev.Assignment,t.TempDir(),"read-only","write-only");if e!=nil{t.Fatal(e)};handlers[p.admission.CommitmentID]=h;return rt
  })
 })}
}
func TestDT08ProbeRejectsWrongTypeAndDigest(t *testing.T){
 data:=dt08media(t);h:=sha256.Sum256(data);p:=api.UploadAdmission{Mime:"video/mp4",Size:uint64(len(data)),Digest:hex.EncodeToString(h[:])}
 f,e:=os.CreateTemp(t.TempDir(),"video");if e!=nil{t.Fatal(e)};defer f.Close();if _,e=f.Write(data);e!=nil{t.Fatal(e)}
 if e=validateSpool(f,p);e!=nil{t.Fatal(e)}
 p.Mime="video/webm";if e=validateSpool(f,p);e==nil{t.Fatal("misdeclared type")}
 p.Mime="video/mp4";p.Digest=strings.Repeat("0",64);if e=validateSpool(f,p);e==nil{t.Fatal("incorrect digest")}
 p.Digest=hex.EncodeToString(h[:]);if e=f.Truncate(int64(len(data)-1));e!=nil{t.Fatal(e)};if e=validateSpool(f,p);e==nil{t.Fatal("truncated media")}
}

func TestDT08RealWebMVideoAndContainerConfusion(t *testing.T){
 data,e:=os.ReadFile("testdata/dt-r08-sample.webm");if e!=nil{t.Fatal(e)}
 h:=sha256.Sum256(data);p:=api.UploadAdmission{Mime:"video/webm",Size:uint64(len(data)),Digest:hex.EncodeToString(h[:])}
 f,e:=os.CreateTemp(t.TempDir(),"webm");if e!=nil{t.Fatal(e)};defer f.Close();if _,e=f.Write(data);e!=nil{t.Fatal(e)}
 if e=validateSpool(f,p);e!=nil{t.Fatal(e)}
 // A matching hash and forged magic prefix are not a video.
 fake:=[]byte{0x1a,0x45,0xdf,0xa3,0x88,0x42,0x82,0x84,'w','e','b','m',0,0,0,0};h=sha256.Sum256(fake);p.Size=uint64(len(fake));p.Digest=hex.EncodeToString(h[:])
 if e=f.Truncate(0);e!=nil{t.Fatal(e)};if _,e=f.WriteAt(fake,0);e!=nil{t.Fatal(e)}
 if e=validateSpool(f,p);e==nil{t.Fatal("forged WebM admitted")}
}
