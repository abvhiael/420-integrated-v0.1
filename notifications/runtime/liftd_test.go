package runtime
import(
 "bytes"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "strings"
 "testing"
)
func TestLiftdDeliveryConsentReceiptRetry(t *testing.T){
 pub,priv,_:=ed25519.GenerateKey(rand.Reader);_,owner,_:=ed25519.GenerateKey(rand.Reader)
 approved:=true;calls:=0;withdrawOnDirectory:=false
 srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var p map[string]any; if json.NewDecoder(r.Body).Decode(&p)!=nil{t.Error("invalid request");w.WriteHeader(400);return}
  switch r.URL.Path {
  case "/consent": b,_:=json.Marshal(p);writeJSON(w,200,map[string]any{"approved":approved,"binding":liftdHash(b)})
  case "/directory": if withdrawOnDirectory{approved=false};writeJSON(w,200,map[string]any{"accountId":p["accountId"],"channel":p["channel"],"consentRevision":p["consentRevision"],"destination":"private@example.invalid","active":true})
  case "/provider": calls++;if len(p)!=4||p["template"]!="private_update"||r.Header.Get("Idempotency-Key")!=p["commandId"]{t.Error("unsafe provider envelope")};status:="pending";if calls>1{status="delivered"};b,_:=json.Marshal(map[string]any{"commandId":p["commandId"],"deliveryId":"delivery1","status":status});w.Header().Set("X-Delivery-Signature",base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv,b)));w.Header().Set("Content-Type","application/json");w.Write(b)
  default:w.WriteHeader(404)
  }
 }));defer srv.Close()
 cfg:=LiftdNoticeConfig{Credential:strings.Repeat("a",43),SigningSeed:owner.Seed(),ConsentURL:srv.URL+"/consent",ConsentCredential:strings.Repeat("b",43),DirectoryURL:srv.URL+"/directory",DirectoryCredential:strings.Repeat("c",43),ProviderURL:srv.URL+"/provider",ProviderCredential:strings.Repeat("d",43),ProviderReceiptKey:pub,ReceiptDirectory:t.TempDir()}
 if e:=os.Chmod(cfg.ReceiptDirectory,0700);e!=nil{t.Fatal(e)}
 h,e:=NewLiftdNoticeHandler(cfg,srv.Client());if e!=nil{t.Fatal(e)}
 p:=liftdPayload{CommandID:strings.Repeat("a",64),Recipient:"rider1",AccountID:"rider1",ConsentRevision:1,Channel:"email",Event:liftdEvent{Type:"liftd.trip.status",TripID:"trip1",State:"ASSIGNED",Revision:1}}
 run:=func(h http.Handler,p liftdPayload,want string){t.Helper();raw,_:=json.Marshal(liftdRequest{Schema:"liftd-communication/v1",Operation:"notify",Nonce:"nonce1",Payload:p});req:=httptest.NewRequest("POST","/v1/liftd/communications",bytes.NewReader(raw));req.Header.Set("Authorization","Bearer "+cfg.Credential);req.Header.Set("Content-Type","application/json");w:=httptest.NewRecorder();h.ServeHTTP(w,req);if w.Code!=200{t.Fatalf("response %d %s",w.Code,w.Body.String())};var proof map[string]string;json.Unmarshal(w.Body.Bytes(),&proof);b,_:=base64.RawURLEncoding.DecodeString(proof["payload"]);sig,_:=base64.RawURLEncoding.DecodeString(proof["signature"]);if !ed25519.Verify(owner.Public().(ed25519.PublicKey),b,sig){t.Fatal("bad owner signature")};var v struct{RequestDigest string `json:"requestDigest"`;Result struct{Status string `json:"status"`} `json:"result"`};json.Unmarshal(b,&v);if v.RequestDigest!=liftdHash(raw)||v.Result.Status!=want{t.Fatalf("wrong receipt %s",b)}}
 run(h,p,"pending");run(h,p,"delivered");h,e=NewLiftdNoticeHandler(cfg,srv.Client());if e!=nil{t.Fatal(e)};run(h,p,"delivered");if calls!=2{t.Fatalf("duplicate delivery %d",calls)}
 p.CommandID=strings.Repeat("b",64);withdrawOnDirectory=true;run(h,p,"suppressed");if calls!=2{t.Fatal("delivery after withdrawal")}
 approved=false;p.CommandID=strings.Repeat("c",64);run(h,p,"suppressed");if calls!=2{t.Fatal("delivery without consent")}
}
