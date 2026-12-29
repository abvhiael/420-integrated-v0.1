package hzprojection
import (
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "strings"
 "testing"
 "time"
)
func TestDurableCrossService(t *testing.T){
 dsn:=os.Getenv("HZ_TEST_DATABASE_URL");if dsn==""{t.Fatal("real PostgreSQL required")}
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 cfg:=Config{Role:"public",ChainID:420,NetworkID:"qualification",ServiceID:"hz-"+time.Now().Format("150405.000000000"),Credential:strings.Repeat("a",43),ReadCredential:strings.Repeat("b",43),Key:pub}
 key:=make([]byte,32);rand.Read(key);ctx:=context.Background()
 cp:=Checkpoint{42,"0x"+strings.Repeat("1",64),1000}
 check:=func(_ context.Context,p Checkpoint)error{if p!=cp{return errUnavailable};return nil}
 mk:=func(role,seq,commit string,data json.RawMessage)Envelope{n:=time.Now().UnixMilli();p:=Snapshot{1,role,420,cfg.NetworkID,cfg.ServiceID,cp,seq,commit,false,n,n+60000,data};b,_:=json.Marshal(p);return Envelope{base64.RawURLEncoding.EncodeToString(b),base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv,b))}}
 obj:=json.RawMessage(`{"id":"recording-1","kind":"RELEASE_TRACK","recordingId":"9007199254740993","releaseId":"20"}`)
 empty:=json.RawMessage(`{"catalog":[],"search":[],"analytics":{},"explorer":[],"activities":[]}`)
 data,_:=json.Marshal(Public{[]json.RawMessage{obj},[]json.RawMessage{obj},[]json.RawMessage{obj},[]json.RawMessage{},json.RawMessage(`{"qualifiedPlays":1}`)})
 first:=mk("public","1",strings.Repeat("1",64),data)
 s,e:=Open(ctx,dsn,cfg,key);if e!=nil{t.Fatal(e)}
 if _,e=s.Apply(ctx,first,check);e!=nil{t.Fatal(e)}
 if _,e=s.Apply(ctx,first,check);e!=nil{t.Fatal(e)}
 bad:=mk("public","1",strings.Repeat("1",64),empty);if _,e=s.Apply(ctx,bad,check);e==nil{t.Fatal("conflict accepted")}
 s.Close();s,e=Open(ctx,dsn,cfg,key);if e!=nil{t.Fatal(e)};defer s.Close()
 current:=first
 receiver:=httptest.NewServer(s.Handler(check,func(context.Context)(Envelope,error){return current,nil}));defer receiver.Close()
 source:=func(context.Context)(Envelope,error){var e Envelope;err:=get(ctx,receiver.URL+"/internal/420hz/projection/public",cfg.ReadCredential,&e);return e,err}
 indexer:=httptest.NewServer(IndexerHandler(cfg,source,check));defer indexer.Close()
 for _,view:=range []string{"catalog","search","explorer","analytics"}{w:=httptest.NewRecorder();ConsumerHandler(indexer.URL,view,420).ServeHTTP(w,httptest.NewRequest("GET","/",nil));if w.Code!=200{t.Fatalf("%s: %d",view,w.Code)};if view!="analytics"&&!strings.Contains(w.Body.String(),"9007199254740993"){t.Fatal("identity lost")}}
 // Corruption of a materialized SQL row is rejected even with a valid source signature.
 if _,e=s.db.ExecContext(ctx,"UPDATE hz_cross_service_rows SET data='{}'::jsonb WHERE namespace=$1 AND view='catalog'",s.namespace);e!=nil{t.Fatal(e)}
 w0:=httptest.NewRecorder();ConsumerHandler(indexer.URL,"catalog",420).ServeHTTP(w0,httptest.NewRequest("GET","/",nil));if w0.Code!=503{t.Fatal("corrupt SQL served")}
 current=mk("public","2",strings.Repeat("2",64),empty)
 w:=httptest.NewRecorder();ConsumerHandler(indexer.URL,"search",420).ServeHTTP(w,httptest.NewRequest("GET","/",nil));if w.Code!=503{t.Fatal("stale source served")}
 if _,e=s.Apply(ctx,current,check);e!=nil{t.Fatal(e)}
 if _,e=s.Apply(ctx,first,check);e==nil{t.Fatal("old delivery accepted")}
 var count int;if e=s.db.QueryRowContext(ctx,"SELECT count(*) FROM hz_cross_service_rows WHERE namespace=$1 AND view='catalog'",s.namespace).Scan(&count);e!=nil||count!=0{t.Fatal("tombstones not applied",e,count)}
 w=httptest.NewRecorder();ConsumerHandler(indexer.URL,"search",420).ServeHTTP(w,httptest.NewRequest("GET","/",nil));if w.Code!=200||!strings.Contains(w.Body.String(),"\"data\":[]"){t.Fatal("replacement not served")}
 cp.Hash="0x"+strings.Repeat("9",64)
 w=httptest.NewRecorder();ConsumerHandler(indexer.URL,"search",420).ServeHTTP(w,httptest.NewRequest("GET","/",nil));if w.Code!=503{t.Fatal("reorg not fenced")}
 cfg.Role="notifications";ns,e:=Open(ctx,dsn,cfg,key);if e!=nil{t.Fatal(e)};defer ns.Close()
 n:=mk("notifications","1",strings.Repeat("3",64),json.RawMessage(`[{"id":"`+strings.Repeat("4",64)+`","type":"GENERATION_COMPLETED","objectId":"job-1","account":"private-owner","at":100,"relatedId":"project-1"}]`))
 if _,e=ns.Apply(ctx,n,check);e!=nil{t.Fatal(e)}
 var raw []byte;if e=ns.db.QueryRowContext(ctx,"SELECT body FROM hz_cross_service_head WHERE namespace=$1",ns.namespace).Scan(&raw);e!=nil||strings.Contains(string(raw),"private-owner")||strings.Contains(string(raw),n.Payload){t.Fatal("private data not encrypted")}
 if e=ns.db.QueryRowContext(ctx,"SELECT count(*) FROM hz_cross_service_rows WHERE namespace=$1",ns.namespace).Scan(&count);e!=nil||count!=0{t.Fatal("private rows escaped")}
 inbox:=ns.Handler(check,func(context.Context)(Envelope,error){return n,nil})
 for _,a:=range []string{"private-owner","other-owner"}{q:=httptest.NewRequest("GET","/internal/420hz/projection/inbox?account="+a,nil);q.Header.Set("Authorization","Bearer "+cfg.ReadCredential);w:=httptest.NewRecorder();inbox.ServeHTTP(w,q);if w.Code!=200||strings.Contains(w.Body.String(),"job-1")!=(a=="private-owner"){t.Fatal("recipient mismatch",a,w.Code,w.Body.String())}}
 unauth:=httptest.NewRecorder();inbox.ServeHTTP(unauth,httptest.NewRequest("GET","/internal/420hz/projection/inbox?account=private-owner",nil));if unauth.Code!=403{t.Fatal("unauthorized inbox")}
 q:=httptest.NewRequest("GET","/internal/420hz/projection/public",nil);q.Header.Set("Authorization","Bearer "+cfg.ReadCredential);w=httptest.NewRecorder();ns.Handler(check,nil).ServeHTTP(w,q);if w.Code!=http.StatusNotFound{t.Fatal("private view publicly exposed")}
}
