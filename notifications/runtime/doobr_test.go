package runtime

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestRM09CanonicalPostgresAndProvider(t *testing.T){runDOOBrCanonicalPostgresAndProvider(t,false)}
func TestRM15UnifiedNotifications(t *testing.T){runDOOBrCanonicalPostgresAndProvider(t,true)}
func runDOOBrCanonicalPostgresAndProvider(t *testing.T,unified bool){
 if os.Getenv("RM05_ADMIN_DSN")==""{if unified{t.Fatal("isolated certificate-verified PostgreSQL required")};t.Skip("isolated certificate-verified PostgreSQL required")}
 tenant:="00112233-4455-4677-8899-aabbccddeeff"
 cred,authorityCred,providerCred:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32)
 pub,priv,_:=ed25519.GenerateKey(nil); receiptPub,receiptPriv,_:=ed25519.GenerateKey(nil)
 var mu sync.Mutex
 journal:=map[string]string{}
 sends,lookups,checks:=0,0,0
 authority:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  mu.Lock();defer mu.Unlock();checks++
  var p struct{Schema,Nonce string; EventDigest string `json:"event_digest"`;Event json.RawMessage}
  if r.Header.Get("Authorization")!="Bearer "+authorityCred||json.NewDecoder(r.Body).Decode(&p)!=nil||p.EventDigest!=liftdHash(p.Event){w.WriteHeader(403);return}
  writeJSON(w,200,map[string]any{"event_digest":p.EventDigest,"nonce":p.Nonce,"approved":true,"destination":"opaque-private-destination","expires_at":time.Now().Unix()+20})
 }));defer authority.Close()
 provider:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  mu.Lock();defer mu.Unlock()
  b,_:=io.ReadAll(r.Body);var p map[string]string
  if r.Header.Get("Authorization")!="Bearer "+providerCred||json.Unmarshal(b,&p)!=nil||r.Header.Get("Idempotency-Key")!=p["id"]||!liftdHex.MatchString(p["event_digest"]){w.WriteHeader(403);return}
  status,delivery:="not_found",""
  if old,ok:=journal[p["id"]];ok{if old!=p["event_digest"]{w.WriteHeader(409);return};status,delivery="delivered","receipt-1"}
  switch p["operation"]{
  case "lookup":
   lookups++;if len(p)!=3{t.Error("lookup disclosed private content");w.WriteHeader(400);return}
  case "deliver":
   if len(p)!=5||p["template"]!="private_update"||p["destination"]!="opaque-private-destination"{t.Error("unexpected provider payload");w.WriteHeader(400);return}
   if status=="not_found"{sends++;journal[p["id"]]=p["event_digest"];w.WriteHeader(503);return}
  default:w.WriteHeader(400);return
  }
  ack,_:=json.Marshal(map[string]string{"id":p["id"],"request_digest":liftdHash(b),"status":status,"delivery_id":delivery})
  w.Header().Set("X-Delivery-Signature",base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv,ack)))
  w.Header().Set("Content-Type","application/json");w.Write(ack)
 }));defer provider.Close()
 h,e:=NewDOOBrNoticeHandler(DOOBrNoticeConfig{Tenant:tenant,Credential:cred,SigningSeed:receiptPriv.Seed(),AuthorityURL:authority.URL,AuthorityCredential:authorityCred,ProviderURL:provider.URL,ProviderCredential:providerCred,ProviderReceiptKey:pub},authority.Client());if e!=nil{t.Fatal(e)}
 service,e:=NewService(validConfig(),fakeProbe{chainID:420});if e!=nil{t.Fatal(e)}
 if e=service.ConfigureDOOBrNotice(h);e!=nil{t.Fatal(e)}
 req:=httptest.NewRequest("POST","/v1/doobr/communications",bytes.NewReader([]byte("{}")));w:=httptest.NewRecorder();service.Handler().ServeHTTP(w,req);if w.Code!=503{t.Fatal("not-ready gate",w.Code)}
 if e=service.Qualify(context.Background());e!=nil{t.Fatal(e)}
 w=httptest.NewRecorder();service.Handler().ServeHTTP(w,req);if w.Code!=403{t.Fatal("unauthenticated gate",w.Code)}
 server:=httptest.NewTLSServer(service.Handler());defer server.Close()
 dir:=t.TempDir();cert:=filepath.Join(dir,"cert.pem");key:=filepath.Join(dir,"key")
 trust:=pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw})
 if unified {b,e:=os.ReadFile(os.Getenv("RM15_COMPLIANCE_CERT"));if e!=nil{t.Fatal(e)};trust=append(trust,b...)}
 if os.Getenv("RM15_SAME_ORDER")=="1" {b,e:=os.ReadFile(os.Getenv("RM15_VERIFY_CERT"));if e!=nil{t.Fatal(e)};trust=append(trust,b...)}
 if e=os.WriteFile(cert,trust,0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(key,receiptPub,0600);e!=nil{t.Fatal(e)}
 prefix:="doobr.storage.tests.test_rm09_notifications.Database."
 cmd:=exec.Command("python","-m","unittest","-v",prefix+"test_rm09_signed_ack_retry_and_restart",prefix+"test_rm09_lease_expiry_and_recovery",prefix+"test_rm09_revocation_and_replay",prefix+"test_rm09_real_go_wire")
 if unified {cmd=exec.Command("python","-m","unittest","-v","doobr.storage.tests.test_rm15_unified.Unified.test_same_tenant_lifecycle_and_recovery")}
 if unified && os.Getenv("RM15_SAME_ORDER")=="1" {cmd=exec.Command("python","-m","unittest","-v","doobr.storage.tests.test_rm15_same_order.SameOrder.test_same_order_actual_contracts_and_http")}
 cmd.Dir="../..";cmd.Env=append(os.Environ(),"SSL_CERT_FILE="+cert,"RM09_ENDPOINT="+server.URL+"/v1/doobr/communications","RM09_RECEIPT_KEY="+key,"RM09_TENANT="+tenant,"RM09_TOKEN="+cred)
 output,e:=cmd.CombinedOutput();t.Log(string(output));if e!=nil{t.Fatal(e)}
 mu.Lock();defer mu.Unlock()
 if sends!=1||lookups!=2||checks!=2{t.Fatalf("expected one send, two lookups and two authority checks: %d %d %d",sends,lookups,checks)}
}
func TestRM09StrictJSONAndConfiguration(t *testing.T){
 var v doobrNoticeRequest
 for _,raw:=range []string{`{"schema":"x","schema":"y"}`,`{"event":{"a":1,"a":2}}`,`{} {}`,`{"unknown":true}`}{
  if doobrDecode([]byte(raw),&v)==nil{t.Fatalf("accepted %s",raw)}
 }
 if _,e:=NewDOOBrNoticeHandler(DOOBrNoticeConfig{},nil);e==nil{t.Fatal("missing owner configuration accepted")}
}
