package runtime
import("context";"encoding/json";"net/http";"net/http/httptest";"os";"sync/atomic";"strings";"testing";"time";sec "github.com/420integrated/420-integrated/media/security")
type dt12Verifier map[string]sec.SessionClaims
func(v dt12Verifier) Verify(_ context.Context,k string)(sec.SessionClaims,error){c,ok:=v[k];if !ok{return c,sec.ErrSessionRequired};return c,nil}
type dt12Probe struct{}
func(dt12Probe) ChainID(context.Context)(uint64,error){return 420,nil}
func(dt12Probe) Ready(context.Context)error{return nil}
func TestDT12CreatorConsent(t *testing.T){
 a:="0x"+strings.Repeat("a",40);b:="0x"+strings.Repeat("a",39)+"b";creator:="0x"+strings.Repeat("c",40)
 now:=time.Now().UTC();asset:="dt-"+strings.Repeat("d",64);var private,unavailable,published atomic.Bool
 upstream:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if unavailable.Load(){w.WriteHeader(503);return};var data any
  switch r.URL.Path{case "/v1/compatibility":data=map[string]any{"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"chain_id":420,"network":"testnet"}
  case "/v1/channel-publications/"+creator:items:=[]creatorPublication{};if published.Load(){items=append(items,creatorPublication{ID:asset,OwnerRef:creator,Status:"PUBLISHED",Visibility:"PUBLIC",Version:1,MimeType:"video/mp4",UpdatedAt:now.Add(time.Minute)})};data=map[string]any{"items":items,"next_cursor":""}
  case "/v1/publications/"+asset:data=creatorPublication{ID:asset,OwnerRef:creator,Status:"PUBLISHED",Visibility:func()string{if private.Load(){return "PRIVATE"};return "PUBLIC"}(),Version:1,MimeType:"video/mp4",UpdatedAt:now.Add(time.Minute)}
  default:w.WriteHeader(404);return}
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(map[string]any{"version":"v1","data":data})
 }));defer upstream.Close()
 reader,e:=NewDoobTubeMediaReader(upstream.URL,420,"testnet",upstream.Client());if e!=nil{t.Fatal(e)}
 claims:=func(w string)sec.SessionClaims{return sec.SessionClaims{SessionID:w,Actor:w,Wallet:w,ChainID:420,Network:"testnet",ExpiresAt:now.Add(time.Hour),Capabilities:map[string]bool{"notifications.doobtube":true}}}
 root:=t.TempDir();if e:=os.Chmod(root,0700);e!=nil{t.Fatal(e)};verifier:=dt12Verifier{"a":claims(a),"b":claims(b)}
 open:=func()*CreatorSubscriptions{s,e:=OpenCreatorSubscriptions(root,420,"testnet",verifier,reader);if e!=nil{t.Fatal(e)};s.now=func()time.Time{return now};return s}
 s:=open();defer func(){s.Close()}()
 mount:=func(s *CreatorSubscriptions)http.Handler{svc,e:=NewService(Config{ChainID:420,IndexerURL:"https://indexer.invalid",ListenAddr:"127.0.0.1:1234",RequestTimeout:time.Second},dt12Probe{});if e!=nil{t.Fatal(e)};if e=svc.Qualify(context.Background());e!=nil{t.Fatal(e)};if e=svc.ConfigureDoobTubeSubscriptions(s);e!=nil{t.Fatal(e)};return svc.Handler()}
 h:=mount(s);base:="/v1/doobtube/subscriptions";id:=creatorID(420,"testnet",a,creator);if id==creatorID(420,"testnet",b,creator){t.Fatal("identity collision")}
 call:=func(method,path,token,body string,want int)string{r:=httptest.NewRequest(method,path,strings.NewReader(body));if token!=""{r.Header.Set("Authorization","Bearer "+token)};r.Header.Set("Content-Type","application/json");w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %d want %d %s",path,w.Code,want,w.Body.String())};return w.Body.String()}
 create:=func(rev string)string{return `{"creator_ref":"`+creator+`","consent":true,"expected_revision":`+rev+`}`}
 call("GET",base,"","",401);call("POST",base,"a",create("0"),200);call("POST",base,"a",create("0"),200);if !strings.Contains(call("GET",base,"a","",200),id){t.Fatal("missing consent")}
 if strings.Contains(call("GET",base,"b","",200),id){t.Fatal("foreign consent")};call("GET",base+"/"+id+"/notices","b","",404)
 if !strings.Contains(call("GET",base+"/"+id+"/notices","a","",200),"no_new_updates"){t.Fatal("empty notices")}
 published.Store(true);if !strings.Contains(call("GET",base+"/"+id+"/notices","a","",200),asset){t.Fatal("notice absent")}
 private.Store(true);call("GET",base+"/"+id+"/notices","a","",503);private.Store(false);unavailable.Store(true);call("GET",base+"/"+id+"/notices","a","",503);unavailable.Store(false)
 call("DELETE",base+"/"+id+"?revision=1","b","",404);call("DELETE",base+"/"+id+"?revision=1","a","",200);call("DELETE",base+"/"+id+"?revision=1","a","",200);call("GET",base+"/"+id+"/notices","a","",409);call("POST",base,"a",create("0"),409)
 if e=s.Close();e!=nil{t.Fatal(e)};s=open();h=mount(s);if !strings.Contains(call("GET",base,"a","",200),"\"active\":false"){t.Fatal("lost cancellation")};call("POST",base,"a",create("2"),200);call("DELETE",base+"/"+id+"?revision=1","a","",409)
}
