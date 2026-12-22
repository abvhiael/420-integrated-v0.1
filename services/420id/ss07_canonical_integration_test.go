//go:build account420_integration && ss07_canonical_fixture

package account

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/binary"
 "database/sql"
 "os"
 "os/exec"
 "sync/atomic"
 "time"
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "strconv"
 "testing"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
 storage "github.com/420integrated/420-integrated/execution/storage"
 media "github.com/420integrated/420-integrated/media/storage"
 authority "github.com/420integrated/420-integrated/media/authority"
 security "github.com/420integrated/420-integrated/media/security"
)

func TestSS07ActualCanonicalHTTP(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t);if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)};if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db,[]string{"bong-goggles",ss.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:emails,RateKey:mustRandom(t),SessionApp:"bong-goggles",SSOClients:[]SSOClient{{App:ss.AppID,Name:"SmokeSignals",RedirectURI:ss.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 client:=&http.Client{Transport:ssTransport(func(r *http.Request)(*http.Response,error){
  q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.23:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:db,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 var target ss.CanonicalMediaTarget
 var actor string
 var revoked atomic.Bool
 const wallet="0x1111111111111111111111111111111111111111"
 serviceToken:=strings.Repeat("s",40)
 issuer:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"||r.URL.Path!="/introspect"||r.Header.Get("Authorization")!="Bearer "+serviceToken{http.Error(w,"forbidden",403);return}
  var req map[string]string;if json.NewDecoder(r.Body).Decode(&req)!=nil||req["token"]!="media-fixture"||req["audience"]!="420/service/media/v1"||req["application"]!="smoke-signals"{http.Error(w,"forbidden",403);return}
  _=json.NewEncoder(w).Encode(map[string]any{"active":!revoked.Load(),"revoked":revoked.Load(),"walletVerified":true,"audience":"420/service/media/v1","application":"smoke-signals","sessionId":"fixture-session","actor":actor,"wallet":wallet,"chainId":420,"network":"fixture","expiresAt":time.Now().Add(time.Minute),"capabilities":[]string{"media.smoke-signals","media.upload","media.read","media.retire"}})
 }));defer issuer.Close()
 verifier,e:=security.NewHTTPSMediaSessionVerifier(issuer.URL+"/introspect",serviceToken,issuer.Client());if e!=nil{t.Fatal(e)}
 config:=ss.CanonicalMediaConfig{Verifier:verifier,ChainID:420,Network:"fixture",Resolve:func(_ context.Context,subject,id,sha string,size uint64)(ss.CanonicalMediaTarget,error){
  if subject!=actor||id!=target.Draft.ID||sha!=target.Draft.Object.ShardRoot||size!=target.Draft.Object.SizeBytes{return ss.CanonicalMediaTarget{},media.ErrDependencyMismatch};return target,nil
 }}
 h,e:=ss.NewWithCanonicalMedia(db,g,config);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body,origin string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,ss.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",origin);if body!=""{r.Header.Set("Content-Type","application/json")}}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 get:=func(path string,c *http.Cookie,want int)*httptest.ResponseRecorder{t.Helper();r:=call("GET",path,c,"","");if r.Code!=want{t.Fatalf("GET %s: %d want %d %s",path,r.Code,want,r.Body.String())};return r}
 send:=func(method,path string,c *http.Cookie,body string,want int)*httptest.ResponseRecorder{t.Helper();r:=call(method,path,c,body,ss.Origin);if r.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,path,r.Code,want,r.Body.String())};return r}
 signIn:=func(email,uid string)(*http.Cookie,string){
  t.Helper();source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
  start:=get(gateway.APIPath+"auth/start",nil,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  req:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
  transfer,e:=central.sso.Authorize(ctx,source.Token,req,true,mustRandom(t));if e!=nil{t.Fatal(e)}
  callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  finish:=get(callback.RequestURI(),start.Result().Cookies()[0],303);var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil||!cookie.HttpOnly||!cookie.Secure{t.Fatal("missing secure app session")}
  status:=get(gateway.APIPath+"auth/session",cookie,200)
  var sess struct{Subject string;Authenticated bool};if e=json.Unmarshal(status.Body.Bytes(),&sess);e!=nil||!sess.Authenticated||sess.Subject==""{t.Fatal("session",e,status.Body.String())}
  handle:="ss_"+strings.ReplaceAll(uid,"-","")[:20]
  b,_:=json.Marshal(ss.Input{Handle:handle,DisplayName:handle,Public:true});send("PUT","/api/v1/me",cookie,string(b),200)
  return cookie,sess.Subject
 }

 a,subjectA:=signIn(emails[0],uid1);b,_:=signIn(emails[1],uid2);actor=subjectA
 cid,_:=newID();raw,_:=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"create",Audience:"public",Parts:[]string{"canonical video"}})
 var s ss.Signal;if e=json.Unmarshal(send("POST","/api/v1/signals/commands",a,string(raw),200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 source:=t.TempDir()+"/source.mp4"
 if out,e:=exec.Command("ffmpeg","-nostdin","-v","error","-f","lavfi","-i","color=c=green:s=64x64:r=24","-t","1","-c:v","libx264","-threads","1","-pix_fmt","yuv420p","-movflags","+faststart","-y",source).CombinedOutput();e!=nil{t.Fatal(e,string(out))}
 payload,e:=os.ReadFile(source);if e!=nil{t.Fatal(e)}
 uid,_:=newID();hash:=sha256.Sum256(payload)
 up:=ss.UploadInput{ID:uid,MIME:"video/mp4",Size:len(payload),SHA256:hex.EncodeToString(hash[:]),Alt:"Canonical video fixture"}
 data,_:=json.Marshal(up);send("POST","/api/v1/rich/"+s.ID+"/uploads",a,string(data),200)
 local:="/api/v1/rich/uploads/"+uid
 for offset:=0;offset<len(payload);{
  end:=offset+ss.MaxRichChunk;if end>len(payload){end=len(payload)}
  r:=httptest.NewRequest("PUT",ss.Origin+local+"/chunk?offset="+strconv.Itoa(offset),bytes.NewReader(payload[offset:end]));r.Header.Set("Origin",ss.Origin);r.Header.Set("Content-Type","application/octet-stream");r.AddCookie(a)
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatal("chunk",w.Code,w.Body.String())};offset=end
 }
 send("POST",local+"/finish",a,"",200)
 var body []byte;var digest string
 if e=db.QueryRow("SELECT content,content_sha FROM smoke_signals.rich_uploads WHERE id=$1",uid).Scan(&body,&digest);e!=nil{t.Fatal(e)}
 video,rt,retired,failed,rights:=ss07CanonicalProvider(t,uid,wallet,body)
 target,e=ss.NewCanonicalMediaTarget(video,"video/webm");if e!=nil{t.Fatal(e)}
 canonical:="/api/v1/canonical-media/"+uid
 op:=func(method,action string,cookie *http.Cookie,token string,want int)*httptest.ResponseRecorder{
  t.Helper();r:=httptest.NewRequest(method,ss.Origin+canonical+"/"+action,nil);if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",ss.Origin)}
  if token!=""{r.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,action,w.Code,want,w.Body.String())};return w
 }
 const token="media-fixture"
 op("POST","prepare",a,"",403);op("POST","prepare",b,token,403)
 op("POST","prepare",a,token,200);op("POST","prepare",a,token,200)
 get(local+"/content",a,404)
 publish:=func(want int){t.Helper();if e=json.Unmarshal(get("/api/v1/signals/"+s.ID,a,200).Body.Bytes(),&s);e!=nil{t.Fatal(e)};cid,_:=newID();raw,_:=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"publish",ID:s.ID,Revision:s.Revision});send("POST","/api/v1/signals/commands",a,string(raw),want)}
 publish(409)
 failed.Store(true);op("POST","ingest",a,token,503)
 var stage string;var withdrawn bool
 if e=db.QueryRow("SELECT stage,withdrawn FROM smoke_signals.canonical_media WHERE upload_id=$1",uid).Scan(&stage,&withdrawn);e!=nil||stage!="PREPARED"||withdrawn{t.Fatal("retry state",stage,withdrawn,e)}
 if rt.Capacity().UsedBytes!=uint64(len(body)){t.Fatal("ambiguous provider write was not persisted")}
 // Fresh handler and database connection retain the original plan and retry
 // the actual provider write idempotently after the lost receipt.
 reopened,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer reopened.Close();h,e=ss.NewWithCanonicalMedia(reopened,g,config);if e!=nil{t.Fatal(e)}
 failed.Store(false);op("POST","ingest",a,token,200);op("POST","ingest",a,token,200)
 if rt.Capacity().UsedBytes!=uint64(len(body)){t.Fatal("duplicate capacity")}
 publish(409);op("POST","confirm",a,token,200)
 if got:=op("GET","read",a,token,200);!bytes.Equal(got.Body.Bytes(),body){t.Fatal("canonical bytes mismatch")}
 revoked.Store(true);op("GET","read",a,token,403);revoked.Store(false)
 op("GET","read",b,token,403)
 publish(200)
 if got:=get(local+"/content",nil,200);!bytes.Equal(got.Body.Bytes(),body)||got.Header().Get("Content-Type")!="video/webm"{t.Fatal("public provider delivery")}
 rights.Store(false);get(local+"/content",nil,503);rights.Store(true)
 if e=json.Unmarshal(get("/api/v1/signals/"+s.ID,a,200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 cid,_=newID();raw,_=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"edit",ID:s.ID,Revision:s.Revision,Parts:[]string{"canonical video"},Audience:"private"});send("POST","/api/v1/signals/commands",a,string(raw),200)
 get(local+"/content",nil,404);get(local+"/content",b,404)
 op("POST","retire",a,token,409)
 if e=json.Unmarshal(get("/api/v1/signals/"+s.ID,a,200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 cid,_=newID();raw,_=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"delete",ID:s.ID,Revision:s.Revision});send("POST","/api/v1/signals/commands",a,string(raw),200)
 get(local+"/content",nil,404);op("GET","read",a,token,403)
 if e=db.QueryRow("SELECT stage,withdrawn FROM smoke_signals.canonical_media WHERE upload_id=$1",uid).Scan(&stage,&withdrawn);e!=nil||stage!="READY"||!withdrawn{t.Fatal("withdrawal journal",stage,withdrawn,e)}
 op("POST","retire",a,token,503);if rt.Capacity().UsedBytes!=uint64(len(body)){t.Fatal("premature retirement")}
 retired.Store(true);op("POST","retire",a,token,200);op("POST","retire",a,token,200)
 if rt.Capacity().UsedBytes!=0{t.Fatal("capacity not reclaimed")}
 if e=db.QueryRow("SELECT stage,withdrawn FROM smoke_signals.canonical_media WHERE upload_id=$1",uid).Scan(&stage,&withdrawn);e!=nil||stage!="DELETED"||!withdrawn{t.Fatal("retirement journal",stage,withdrawn,e)}
 if _,_,e=rt.Retrieve(ctx,video.Placement.Object.CommitmentID,0,0);e==nil{t.Fatal("retired bytes retained")}
}

type ss07Discovery struct{ep storage.ResourceEndpoint}
func(d ss07Discovery) DiscoverResources(context.Context,storage.ResourceDiscoveryRequest)([]storage.ResourceEndpoint,error){return []storage.ResourceEndpoint{d.ep},nil}
type ss07Rights struct{subject,right,root [32]byte; wallet string; effective *atomic.Bool}
func(r ss07Rights) Subject(_ context.Context,id [32]byte)(authority.RightsSubject,error){if id!=r.subject{return authority.RightsSubject{},authority.ErrInvalidRights};return authority.RightsSubject{Controller:r.wallet,ProvenanceHash:r.root},nil}
func(r ss07Rights) Right(_ context.Context,id [32]byte)(authority.Right,error){if id!=r.right{return authority.Right{},authority.ErrInvalidRights};return authority.Right{SubjectID:r.subject,Holder:r.wallet,Effective:r.effective.Load()},nil}
func(r ss07Rights) CanUse(context.Context,[32]byte,string,[32]byte)(bool,error){return false,nil}

func ss07CanonicalProvider(t *testing.T,id,wallet string,payload []byte)(media.CanonicalVideo,*storage.Runtime,*atomic.Bool,*atomic.Bool,*atomic.Bool){
 t.Helper()
 word:=func(v byte)(w [32]byte){w[31]=v;return}
 uintWord:=func(v uint64)(w [32]byte){binary.BigEndian.PutUint64(w[24:],v);return}
 hx:=func(w [32]byte)string{return "0x"+hex.EncodeToString(w[:])}
 encode:=func(w [][32]byte)string{var b bytes.Buffer;for _,x:=range w{b.Write(x[:])};return "0x"+hex.EncodeToString(b.Bytes())}
 root:=sha256.Sum256(payload);size:=uint64(len(payload))
 aid,rid,cid,oid,mid,nid,pid,scheme,mhash:=word(1),word(2),word(3),word(4),word(5),word(6),word(7),word(8),word(9)
 var owner [32]byte;addr,_:=hex.DecodeString(wallet[2:]);copy(owner[12:],addr)
 now:=time.Now().UTC();start,end:=uint64(now.Add(-time.Hour).Unix()),uint64(now.Add(time.Hour).Unix())
 in:=storage.MediaPlacement{Consumer:wallet,NodeID:hx(nid),Object:storage.DeveloperObjectRef{ObjectID:hx(oid),ManifestID:hx(mid),ShardRoot:hex.EncodeToString(root[:]),SizeBytes:size,CommitmentID:hx(cid)},Preconditions:storage.DeveloperUploadPreconditions{AgreementID:hx(aid),CapacityReservationID:hx(rid),CommitmentID:hx(cid)}}
 retired:=&atomic.Bool{};failed:=&atomic.Bool{};rights:=&atomic.Bool{};rights.Store(true)
 rpc:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var call struct{Method string;Params []json.RawMessage};if json.NewDecoder(r.Body).Decode(&call)!=nil{http.Error(w,"bad",400);return}
  var result any
  switch call.Method{
  case "eth_blockNumber":result="0x10"
  case "eth_getBlockByNumber":result=map[string]string{"number":"0x10","hash":hx(word(99))}
  case "eth_call":
   var x map[string]string;var tag string
   if len(call.Params)!=2||json.Unmarshal(call.Params[0],&x)!=nil||json.Unmarshal(call.Params[1],&tag)!=nil||tag!="0x10"||len(x["data"])<10{http.Error(w,"bad",400);return}
   match:=func(sig string)bool{return x["data"][:10]==storage.EventTopic(sig)[:10]}
   flag:=word(1);state:=word(2);if retired.Load(){flag=word(0);state=word(3)}
   switch{
   case match("getAgreement(bytes32)"):
    a:=make([][32]byte,18);a[0]=owner;a[2]=oid;a[3]=root;a[4]=mhash;a[7]=scheme;a[8]=cid;a[9]=rid;a[10]=uintWord(size);a[11]=uintWord(start);a[12]=uintWord(end);a[13]=word(60);a[14]=word(1);a[15]=word(1);a[16]=state;a[17]=word(1);result=encode(a)
   case match("canonicalManifestId(address,bytes32,bytes32)"):result=encode([][32]byte{mid})
   case match("getManifest(bytes32)"):
    m:=make([][32]byte,13);m[0]=owner;m[1]=oid;m[2]=root;m[3]=mhash;m[6]=uintWord(size);m[8]=word(1);m[9]=word(1);m[10]=word(1);m[11]=word(1);m[12]=word(1);result=encode(m)
   case match("placementAt(bytes32,uint32)"):result=encode([][32]byte{mid,aid,cid,nid,root,uintWord(size),word(0),word(1)})
   case match("getCommitment(bytes32)"):
    c:=make([][32]byte,10);c[0]=pid;c[1]=nid;c[2]=scheme;c[3]=root;c[6]=uintWord(size);c[7]=uintWord(start);c[8]=uintWord(end);c[9]=word(1);result=encode(c)
   case match("getReservation(bytes32)"):result=encode([][32]byte{nid,aid,uintWord(size),uintWord(end),flag,word(1)})
   case match("isEffective(bytes32)"),match("isLive(bytes32)"),match("isReservationActive(bytes32)"):result=encode([][32]byte{flag})
   case match("collateralReleased(bytes32)"):result=encode([][32]byte{word(1)})
   default:t.Errorf("unknown selector %s",x["data"][:10]);http.Error(w,"bad",400);return
   }
  default:http.Error(w,"bad",400);return
  }
  _=json.NewEncoder(w).Encode(map[string]any{"jsonrpc":"2.0","id":1,"result":result})
 }));t.Cleanup(rpc.Close)
 addrOf:=func(n string)string{return "0x"+strings.Repeat(n,40)}
 reader:=storage.RPCStorageReader{Backend:storage.RPCBackend{URL:rpc.URL,Client:rpc.Client()},Contracts:storage.RPCStorageContracts{Agreement:addrOf("1"),Commitment:addrOf("2"),Capacity:addrOf("3"),Settlement:addrOf("4"),Scheme:addrOf("5"),Manifest:addrOf("6")}}
 evidence,e:=reader.VerifyMediaPlacement(context.Background(),in,false);if e!=nil{t.Fatal(e)}
 handler,rt,e:=storage.SS07FixtureTransport(evidence.Assignment,t.TempDir(),"read-fixture","write-fixture");if e!=nil{t.Fatal(e)}
 provider:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method=="PUT"&&failed.Load(){
   // Exercise actual durable write but deliberately lose the receipt.
   rec:=httptest.NewRecorder();handler.ServeHTTP(rec,r);if rec.Code!=201&&rec.Code!=200{t.Errorf("fixture write %d",rec.Code)}
   http.Error(w,"lost receipt",503);return
  }
  handler.ServeHTTP(w,r)
 }));t.Cleanup(provider.Close)
 adapter:=storage.MediaProvider{Reader:reader,Discovery:ss07Discovery{storage.ResourceEndpoint{ProviderID:hx(pid),NodeID:in.NodeID,ServiceID:"store-fixture",Capability:storage.ResourceCapabilityStore,State:storage.ResourceServiceRunning,Endpoint:provider.URL}},Origin:provider.URL,ServiceID:"store-fixture",ReadToken:"read-fixture",WriteToken:"write-fixture",Client:provider.Client()}
 binding:=authority.Binding{SubjectID:word(20),RightID:word(21),ProvenanceHash:root}
 return media.CanonicalVideo{Provider:adapter,Placement:in,Guard:authority.Guard{Rights:ss07Rights{subject:binding.SubjectID,right:binding.RightID,root:root,wallet:wallet,effective:rights}},Binding:binding,AssetID:id,RetirementRuntime:rt},rt,retired,failed,rights
}
