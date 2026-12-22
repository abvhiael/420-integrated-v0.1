package runtime

import (
 "bytes"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestRM09RecipientAuthorityAndProviderDenial(t *testing.T){
 for _,mode:=range []string{"denied","revoked","wrong-authority","outage","forged-lookup","forged-delivery","stale","wrong-tenant","duplicate"}{
  t.Run(mode,func(t *testing.T){
   tenant:="00112233-4455-4677-8899-aabbccddeeff"
   cred,aCred,pCred:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32)
   pub,priv,_:=ed25519.GenerateKey(nil);rpub,rpriv,_:=ed25519.GenerateKey(nil)
   var mu sync.Mutex
   checks,sends,lookups:=0,0,0
   journal:=map[string]string{}
   auth:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    mu.Lock();defer mu.Unlock();checks++
    var q struct{Nonce string; EventDigest string `json:"event_digest"`;Event json.RawMessage}
    if r.Header.Get("Authorization")!="Bearer "+aCred||json.NewDecoder(r.Body).Decode(&q)!=nil||q.EventDigest!=liftdHash(q.Event){w.WriteHeader(403);return}
    approved:=mode!="denied"&&!(mode=="revoked"&&checks==2)
    dest:="";if approved{dest="opaque-destination"}
    if mode=="wrong-authority"{q.EventDigest=strings.Repeat("0",64)}
    writeJSON(w,200,map[string]any{"event_digest":q.EventDigest,"nonce":q.Nonce,"approved":approved,"destination":dest,"expires_at":time.Now().Unix()+10})
   }));defer auth.Close()
   provider:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    mu.Lock();defer mu.Unlock()
    raw,_:=io.ReadAll(r.Body);var q map[string]string
    if r.Header.Get("Authorization")!="Bearer "+pCred||json.Unmarshal(raw,&q)!=nil||r.Header.Get("Idempotency-Key")!=q["id"]{w.WriteHeader(403);return}
    if mode=="outage"{w.WriteHeader(503);return}
    status,ref:="not_found",""
    if b,ok:=journal[q["id"]];ok{if b!=q["event_digest"]{w.WriteHeader(409);return};status,ref="delivered","provider-1"}
    if q["operation"]=="lookup"{lookups++;if len(q)!=3{t.Error("lookup disclosed content")}}else if q["operation"]=="deliver"{
     if len(q)!=5||q["destination"]!="opaque-destination"||q["template"]!="private_update"{t.Error("unsafe provider payload");w.WriteHeader(403);return}
     if status=="not_found"{sends++;journal[q["id"]]=q["event_digest"];status,ref="delivered","provider-1"}
    }else{w.WriteHeader(403);return}
    b,_:=json.Marshal(map[string]string{"id":q["id"],"request_digest":liftdHash(raw),"status":status,"delivery_id":ref})
    signature:=ed25519.Sign(priv,b)
    if mode=="forged-lookup"&&q["operation"]=="lookup"||mode=="forged-delivery"&&q["operation"]=="deliver"{signature[0]^=1}
    w.Header().Set("X-Delivery-Signature",base64.RawURLEncoding.EncodeToString(signature))
    w.Write(b)
   }));defer provider.Close()
   h,e:=NewDOOBrNoticeHandler(DOOBrNoticeConfig{Tenant:tenant,Credential:cred,SigningSeed:rpriv.Seed(),AuthorityURL:auth.URL,AuthorityCredential:aCred,ProviderURL:provider.URL,ProviderCredential:pCred,ProviderReceiptKey:pub},auth.Client());if e!=nil{t.Fatal(e)}
   eventTenant:=tenant;if mode=="wrong-tenant"{eventTenant="11112233-4455-4677-8899-aabbccddeeff"}
   event:=map[string]any{"schema_version":"doobr-outbox/v1","tenant_id":eventTenant,"event_id":"11112233-4455-4677-8899-aabbccddeeff","event_type":"ORDER_CANCEL","payload":map[string]any{"order_id":"22112233-4455-4677-8899-aabbccddeeff","command_id":"33112233-4455-4677-8899-aabbccddeeff","revision":2,"state":"CANCELLED"}}
   send:=func(nonce string)string{
    raw,_:=json.Marshal(map[string]any{"schema":"doobr-notifications-request/v1","nonce":nonce,"event":event,"reconcile_only":mode=="stale"})
    r:=httptest.NewRequest("POST","/v1/doobr/communications",bytes.NewReader(raw));r.Header.Set("Authorization","Bearer "+cred);r.Header.Set("Content-Type","application/json")
    w:=httptest.NewRecorder();h.ServeHTTP(w,r)
    if w.Code!=200{if w.Code!=503{t.Fatalf("unexpected HTTP code %d",w.Code)};return "DENIED"}
    var env map[string]string;if json.Unmarshal(w.Body.Bytes(),&env)!=nil{t.Fatal("invalid envelope")}
    proof,_:=base64.RawURLEncoding.DecodeString(env["payload"]);sig,_:=base64.RawURLEncoding.DecodeString(env["signature"])
    if !ed25519.Verify(rpub,proof,sig){t.Fatal("unverified canonical receipt")}
    var p map[string]any;if json.Unmarshal(proof,&p)!=nil||p["nonce"]!=nonce{t.Fatal("invalid bound receipt")}
    return p["status"].(string)
   }
   want:="DENIED";if mode=="denied"||mode=="revoked"||mode=="stale"{want="SUPPRESSED"};if mode=="duplicate"{want="DELIVERED"}
   if got:=send(strings.Repeat("1",64));got!=want{t.Fatalf("status %s want %s",got,want)}
   if mode=="duplicate"{if got:=send(strings.Repeat("2",64));got!="DELIVERED"{t.Fatalf("replay %s",got)}}
   mu.Lock();defer mu.Unlock()
   wantSends:=0;if mode=="duplicate"||mode=="forged-delivery"{wantSends=1}
   if sends!=wantSends{t.Fatalf("unexpected external sends %d want %d",sends,wantSends)}
   if mode=="stale"&&checks!=0{t.Fatal("stale event attempted new recipient resolution")}
   if mode=="revoked"&&checks!=2{t.Fatal("missing send-time consent check")}
   if mode=="duplicate"&&(lookups!=2||checks!=2){t.Fatal("duplicate invoked new delivery authority")}
  })
 }
}
