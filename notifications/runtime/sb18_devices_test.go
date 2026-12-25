package runtime

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/tls"
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

type sb18RoundTrip func(*http.Request) (*http.Response,error)
func (f sb18RoundTrip) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestSB18DeviceValidation(t *testing.T){
 q:=ShutterBudDeviceRequest{"register","11111111-1111-4111-8111-111111111111",strings.Repeat("a",64),"android","22222222-2222-4222-8222-222222222222",strings.Repeat("X",2048)}
 if !q.Valid(){t.Fatal("valid maximum FCM token rejected")}
 for _,token:=range []string{strings.Repeat("X",2049),strings.Repeat("X",19),strings.Repeat("X",20)+"!",strings.Repeat("X",20)+"\n"}{bad:=q;bad.Token=token;if bad.Valid(){t.Fatal("invalid FCM token accepted")}}
 q.Platform="ios";q.Token=strings.Repeat("a",64);if !q.Valid(){t.Fatal("valid APNs token rejected")}
 for _,token:=range []string{strings.Repeat("a",31),strings.Repeat("a",33),strings.Repeat("a",258),strings.Repeat("G",64)}{bad:=q;bad.Token=token;if bad.Valid(){t.Fatal("invalid APNs token accepted")}}
}

func TestSB18DeviceDeliveryRecovery(t *testing.T){
 ctx:=context.Background()
 dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 fcm,apns:=filepath.Join(dir,"fcm"),filepath.Join(dir,"apns")
 for _,p:=range []string{fcm,apns}{if e:=os.WriteFile(p,[]byte(strings.Repeat("T",40)),0600);e!=nil{t.Fatal(e)}}
 cfg:=ShutterBudDeviceConfig{Credential:strings.Repeat("O",40),SourceURL:"https://authority.example/device",SourceCredential:strings.Repeat("S",40),StorePath:filepath.Join(dir,"devices.enc"),StoreKey:bytes.Repeat([]byte{1},32),SigningSeed:bytes.Repeat([]byte{2},32),FCMProject:"shutterbud-test",FCMTokenFile:fcm,APNsTokenFile:apns}
 recipient:="11111111-1111-4111-8111-111111111111"
 event:="33333333-3333-4333-8333-333333333333"
 active:=true; rejectProvider:=false; fcmCalls,apnsCalls:=0,0
 transport:=sb18RoundTrip(func(r *http.Request)(*http.Response,error){
  raw,e:=io.ReadAll(r.Body);if e!=nil{return nil,e}
  h:=make(http.Header);var body string
  switch r.URL.Host{
  case "authority.example":
   if r.Header.Get("Authorization")!="Bearer "+cfg.SourceCredential{t.Fatal("source credential mismatch")}
   var b ShutterBudDeviceBinding;if json.Unmarshal(raw,&b)!=nil||b.Recipient!=recipient{t.Fatal("bad authority binding")}
   out,_:=json.Marshal(ShutterBudDeviceApproval{Binding:b,Active:active});body=string(out)
  case "fcm.googleapis.com":
   fcmCalls++;if r.URL.Path!="/v1/projects/shutterbud-test/messages:send"{t.Fatal("wrong FCM endpoint")}
   if !strings.Contains(string(raw),"\"event\":\"private_update\"")||strings.Contains(string(raw),recipient){t.Fatal("FCM privacy boundary")}
   body=`{"name":"projects/shutterbud-test/messages/qualified"}`
   if rejectProvider{body=`{"name":"projects/other/messages/invalid"}`}
  case "api.push.apple.com":
   apnsCalls++;if r.Header.Get("apns-topic")!="org.integrated420.shutterbud"||r.Header.Get("apns-push-type")!="alert"||!strings.Contains(string(raw),"Open to check for updates")||strings.Contains(string(raw),recipient){t.Fatal("APNs privacy or topic boundary")}
   h.Set("apns-id","qualified")
  default:t.Fatalf("unexpected host %s",r.URL.Host)
  }
  if r.URL.Host!="authority.example"&&r.Header.Get("Authorization")!="Bearer "+strings.Repeat("T",40){t.Fatal("provider credential mismatch")}
  return &http.Response{StatusCode:200,Header:h,Body:io.NopCloser(strings.NewReader(body)),TLS:&tls.ConnectionState{}},nil
 })
 client:=&http.Client{Transport:transport}
 s,e:=OpenShutterBudDevices(cfg,client);if e!=nil{t.Fatal(e)}
 defer func(){if s!=nil{_ =s.Close()}}()
 q:=ShutterBudDeviceRequest{"register",recipient,strings.Repeat("a",64),"android","22222222-2222-4222-8222-222222222222",strings.Repeat("X",64)}
 call:=func(q ShutterBudDeviceRequest,credential string)*httptest.ResponseRecorder{raw,_:=json.Marshal(q);r:=httptest.NewRequest("POST","https://notifications.example/devices",bytes.NewReader(raw));r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+credential);w:=httptest.NewRecorder();s.ServeHTTP(w,r);return w}
 if w:=call(q,strings.Repeat("Z",40));w.Code!=403{t.Fatal("unauthorized device registration",w.Code)}
 active=false;if w:=call(q,cfg.Credential);w.Code!=403{t.Fatal("no consent",w.Code)};active=true
 w:=call(q,cfg.Credential);if w.Code!=200{t.Fatal("register",w.Code,w.Body.String())}
 var receipt ShutterBudDeviceReceipt;pub:=ed25519.NewKeyFromSeed(cfg.SigningSeed).Public().(ed25519.PublicKey)
 if json.Unmarshal(w.Body.Bytes(),&receipt)!=nil||receipt.RequestDigest!=sbNativeDeviceDigest(q)||receipt.Status!="registered"||!ed25519.Verify(pub,sbNativeDeviceReceiptBytes(receipt.RequestDigest,receipt.Status),receipt.Signature){t.Fatal("invalid signed receipt")}
 duplicate:=q;duplicate.Installation="44444444-4444-4444-8444-444444444444";if w:=call(duplicate,cfg.Credential);w.Code!=409{t.Fatal("duplicate token",w.Code)}
 rejectProvider=true;if _,e=s.Deliver(ctx,recipient,event);e==nil{t.Fatal("invalid provider receipt accepted")};rejectProvider=false
 if status,e:=s.Deliver(ctx,recipient,event);e!=nil||status!="delivered"||fcmCalls!=2{t.Fatal("FCM delivery",status,e,fcmCalls)}
 if e=s.Close();e!=nil{t.Fatal(e)};s=nil
 s,e=OpenShutterBudDevices(cfg,client);if e!=nil{t.Fatal(e)}
 if status,e:=s.Deliver(ctx,recipient,event);e!=nil||status!="delivered"||fcmCalls!=2{t.Fatal("durable replay",status,e,fcmCalls)}
 q2:=q;q2.Installation=duplicate.Installation;q2.Platform="ios";q2.Token=strings.Repeat("b",64)
 if w:=call(q2,cfg.Credential);w.Code!=200{t.Fatal("APNs registration",w.Code)}
 if status,e:=s.Deliver(ctx,recipient,"55555555-5555-4555-8555-555555555555");e!=nil||status!="delivered"||fcmCalls!=3||apnsCalls!=1{t.Fatal("both providers",status,e,fcmCalls,apnsCalls)}
 active=false
 if status,e:=s.Deliver(ctx,recipient,"66666666-6666-4666-8666-666666666666");e!=nil||status!="suppressed"||fcmCalls!=3||apnsCalls!=1{t.Fatal("revocation",status,e)}
 raw,e:=os.ReadFile(cfg.StorePath);if e!=nil||bytes.Contains(raw,[]byte(q.Token))||bytes.Contains(raw,[]byte(q2.Token)){t.Fatal("device storage not encrypted")}
}
