//go:build ss04_integration

package smokesignals
import("bytes";"context";"crypto/ed25519";"encoding/json";"io";"net/http";"net/http/httptest";"strings";"testing";"sync/atomic"
 notify "github.com/420integrated/420-integrated/notifications/runtime")
func TestSS08NotificationDelivery(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);a,b:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 for _,c:=range []string{"email","push"}{if e:=setNotificationPreference(ctx,db,b,NotificationPreference{"like",c,true});e!=nil{t.Fatal(e)}}
 s:=ss04Publish(t,db,b,ss04Draft(t,db,b,"public","private provider fixture"))
 ss05Apply(t,db,a,"like","",s.ID,"")
 var event string;if e:=db.QueryRow("SELECT id::text FROM smoke_signals.notification_events WHERE actor=$1 AND recipient=$2 AND kind='like' AND target=$3",a,b,s.ID).Scan(&event);e!=nil{t.Fatal(e)}
 // Isolate each test claim even when previous fixtures share the disposable DB.
 if _,e:=db.Exec("UPDATE smoke_signals.notification_delivery SET status='suppressed' WHERE event_id<>$1 AND status='pending'",event);e!=nil{t.Fatal(e)}
 sourceKey,ownerKey,providerKey:=strings.Repeat("s",40),strings.Repeat("o",40),strings.Repeat("p",40)
 source:=&Handler{db:db}
 var owner http.Handler
 ownerPub,ownerPriv,_:=ed25519.GenerateKey(nil);providerPub,providerPriv,_:=ed25519.GenerateKey(nil)
 var calls,deliveries atomic.Int32
 var fail atomic.Bool;fail.Store(true)
 received:=map[string][]byte{}
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 switch r.URL.Path{
 case "/source":source.serveNotificationSource(w,r)
 case "/owner":owner.ServeHTTP(w,r)
 case "/provider":
  if r.Header.Get("Authorization")!="Bearer "+providerKey{w.WriteHeader(403);return}
  raw,_:=io.ReadAll(r.Body);var p struct{Key string `json:"idempotencyKey"`;Recipient string `json:"recipient"`;Channel string `json:"channel"`;Template string `json:"template"`}
  if json.Unmarshal(raw,&p)!=nil||p.Recipient!=b||p.Template!="private_update"||p.Key!=r.Header.Get("Idempotency-Key")||bytes.Contains(raw,[]byte("private provider fixture"))||bytes.Contains(raw,[]byte(a)){t.Error("private provider binding",string(raw));w.WriteHeader(400);return}
  calls.Add(1);if old,ok:=received[p.Key];ok{if !bytes.Equal(old,raw){t.Error("conflicting retry")}}else{received[p.Key]=raw;deliveries.Add(1)}
  sig:=ed25519.Sign(providerPriv,append(raw,[]byte("\ndelivered")...));if fail.Load(){sig[0]^=1}
  _=json.NewEncoder(w).Encode(map[string]any{"idempotencyKey":p.Key,"status":"delivered","signature":sig})
 default:w.WriteHeader(404)
 }
 }));defer server.Close()
 var e error;owner,e=notify.NewSmokeNoticeHandler(notify.SmokeNoticeConfig{Credential:ownerKey,SourceURL:server.URL+"/source",SourceCredential:sourceKey,ProviderURL:server.URL+"/provider",ProviderCredential:providerKey,SigningSeed:ownerPriv.Seed(),ProviderReceiptKey:providerPub},server.Client());if e!=nil{t.Fatal(e)}
 client,e:=notify.NewSmokeNoticeClient(server.URL+"/owner",ownerKey,ownerPub,server.Client());if e!=nil{t.Fatal(e)}
 source.noticeDelivery=&NoticeDeliveryConfig{SourceCredential:sourceKey,client:client}
 // Force deterministic ordering and test lost/forged receipt after physical
 // provider acceptance. Retry must reuse exactly the same key.
 if _,e=db.Exec("UPDATE smoke_signals.notification_delivery SET next_attempt=clock_timestamp()-interval '1 second' WHERE event_id=$1 AND channel='email'",event);e!=nil{t.Fatal(e)}
 if e=source.RunNoticeDelivery(ctx);e!=nil{t.Fatal(e)}
 var status string;var attempts int;if e=db.QueryRow("SELECT status,attempts FROM smoke_signals.notification_delivery WHERE event_id=$1 AND channel='email'",event).Scan(&status,&attempts);e!=nil||status!="pending"||attempts!=1||deliveries.Load()!=1{t.Fatal("unverified receipt",status,attempts,e)}
 reopened:=ss04DB(t);source.db=reopened
 fail.Store(false)
 if _,e=db.Exec("UPDATE smoke_signals.notification_delivery SET next_attempt=clock_timestamp()-interval '1 second' WHERE event_id=$1 AND channel='email'",event);e!=nil{t.Fatal(e)}
 if e=source.RunNoticeDelivery(ctx);e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT status FROM smoke_signals.notification_delivery WHERE event_id=$1 AND channel='email'",event).Scan(&status);e!=nil||status!="delivered"||deliveries.Load()!=1||calls.Load()!=2{t.Fatal("idempotent recovery",status,calls.Load(),deliveries.Load(),e)}
 // Block before pending push is claimed. No provider call is authorized.
 ss05Apply(t,db,b,"block",ss05Handle(a),"","")
 if e=source.RunNoticeDelivery(ctx);e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT status FROM smoke_signals.notification_delivery WHERE event_id=$1 AND channel='push'",event).Scan(&status);e!=nil||status!="suppressed"||calls.Load()!=2{t.Fatal("blocked delivery",status,e)}
 q:=notify.SmokeNoticeRequest{EventID:event,Channel:"push"};if v,e:=client.Deliver(ctx,q);e!=nil||v!="suppressed"||calls.Load()!=2{t.Fatal("independent owner recheck",v,e)}
 req:=httptest.NewRequest("POST","https://source.invalid/source",strings.NewReader("{}"));req.Header.Set("Content-Type","application/json");rec:=httptest.NewRecorder();source.serveNotificationSource(rec,req);if rec.Code!=403{t.Fatal("source authority exposed")}
}
func TestSS08NotificationFanoutAndLifecycle(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);a,b:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 if e:=setNotificationPreference(ctx,db,b,NotificationPreference{"like","in_app",true});e!=nil{t.Fatal(e)}
 for i:=0;i<122;i++{s:=ss04Publish(t,db,b,ss04Draft(t,db,b,"public","bounded source"));ss05Apply(t,db,a,"like","",s.ID,"")}
 var n int;if e:=db.QueryRow("SELECT count(*) FROM smoke_signals.notification_events WHERE actor=$1 AND recipient=$2",a,b).Scan(&n);e!=nil||n!=120{t.Fatal("fanout quota",n,e)}
 if _,e:=db.Exec("UPDATE smoke_signals.profiles SET status='deactivated',public=false WHERE subject=$1",a);e!=nil{t.Fatal(e)}
 if got,e:=listNotifications(ctx,db,b);e!=nil||len(got)!=0{t.Fatal("lifecycle disclosure",got,e)}
}
