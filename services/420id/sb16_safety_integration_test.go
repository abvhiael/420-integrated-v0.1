//go:build account420_integration

package account
import(
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "crypto/sha256"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
 "sync/atomic"
 "encoding/hex"
 "io"
 "image"
 "image/png"
 "image/color"
 "strconv"
 "github.com/420integrated/420-integrated/reputation/model"
 "github.com/420integrated/420-integrated/reputation/projection"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
func TestSB16ActualSafety(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if _,e=admin.Exec("CREATE SCHEMA IF NOT EXISTS shutterbud");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 for i,path:=range []string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql","migrations/008_sponsored_attention.sql","migrations/009_creator_studio.sql","migrations/010_darkroom.sql","migrations/011_communities.sql","migrations/012_livestream.sql"}{
  raw,e:=os.ReadFile("../shutterbud/"+path);if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(raw));e!=nil{t.Fatal(path,e)}
  if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES($1,$2)",i+1,fmt.Sprintf("%x",sha256.Sum256(raw)));e!=nil{t.Fatal(e)}
 }
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)};if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("../shutterbud/grants.sql");if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(grants));e!=nil{t.Fatal(e)}
 if e=sb.Ready(ctx,runtime);e!=nil{t.Fatal(e)}
 if _,e=runtime.Exec("UPDATE shutterbud.sponsored_admissions SET adult_verified=true");e==nil{t.Fatal("runtime can self-admit")}
 var count int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.schema_versions").Scan(&count);e!=nil||count != 15{t.Fatal("migration ledger",count,e)}
 store,e:=NewStore(db,[]string{"bong-goggles",sb.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();uid3,_:=newID();uid4,_:=newID();uid5,_:=newID();uid6,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org",uid3+"@example.org",uid4+"@example.org",uid5+"@example.org",uid6+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:emails,RateKey:mustRandom(t),SessionApp:"bong-goggles",SSOClients:[]SSOClient{{App:sb.AppID,Name:"ShutterBud",RedirectURI:sb.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 client:=&http.Client{Transport:sb08Transport(func(r *http.Request)(*http.Response,error){
  q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.23:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 g,e:=gateway.New(gateway.Config{AppID:sb.AppID,DB:runtime,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body,origin string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,sb.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",origin);if body!=""{r.Header.Set("Content-Type","application/json")}}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 get:=func(path string,c *http.Cookie,want int)*httptest.ResponseRecorder{t.Helper();r:=call("GET",path,c,"","");if r.Code!=want{t.Fatalf("GET %s: %d want %d %s",path,r.Code,want,r.Body.String())};return r}
 send:=func(method,path string,c *http.Cookie,body string,want int)*httptest.ResponseRecorder{t.Helper();r:=call(method,path,c,body,sb.Origin);if r.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,path,r.Code,want,r.Body.String())};return r}
 signIn:=func(email,uid string)(*http.Cookie,string){
  t.Helper();source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
  start:=get(gateway.APIPath+"auth/start",nil,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  req:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
  transfer,e:=central.sso.AuthorizeWithWalletStatus(ctx,source.Token,req,true,false,mustRandom(t));if e!=nil{t.Fatal(e)}
  callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  var flow *http.Cookie;for _,c:=range start.Result().Cookies(){if c.Name==gateway.CookieFlow{flow=c}};if flow==nil{t.Fatal("flow cookie absent")};finish:=get(callback.RequestURI(),flow,303);var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil||!cookie.HttpOnly||!cookie.Secure{t.Fatal("missing secure app session")}
  status:=get(gateway.APIPath+"auth/session",cookie,200)
  var sess struct{Subject string;Authenticated bool};if e=json.Unmarshal(status.Body.Bytes(),&sess);e!=nil||!sess.Authenticated||sess.Subject==""{t.Fatal("session",e,status.Body.String())}
  handle:="sb_"+strings.ReplaceAll(uid,"-","")[:20]
  b,_:=json.Marshal(sb.Input{Handle:handle,DisplayName:handle,Classification:"personal",Public:true,Discoverable:true});send("PUT","/api/v1/me",cookie,string(b),200)
  return cookie,sess.Subject
 }

 const safety="/api/v1/safety";pub:="/api/v1/publishing/"
 owner,subject:=signIn(emails[0],uid1);reporter,reporterID:=signIn(emails[1],uid2);mod,modID:=signIn(emails[2],uid3);reviewer,reviewerID:=signIn(emails[3],uid4);foreign,foreignID:=signIn(emails[4],uid5);other,otherID:=signIn(emails[5],uid6)
 handle:=func(uid string)string{return "sb_"+strings.ReplaceAll(uid,"-","")[:20]}
 id:=func()string{v,_:=newID();return v}
 get(safety,nil,401);get(safety+"/queue",foreign,403)
 for _,q:=range []string{"UPDATE shutterbud.safety_authority SET enabled=true","INSERT INTO shutterbud.safety_adults(subject,approved_until) VALUES(NULL,now())","UPDATE shutterbud.safety_identity SET revoked=false","UPDATE shutterbud.safety_cases SET reporter='forged'","UPDATE shutterbud.safety_audit SET action='hide'","DELETE FROM shutterbud.safety_audit","TRUNCATE shutterbud.safety_cases"}{if _,e=runtime.Exec(q);e==nil{t.Fatal("runtime authority escalation",q)}}
 if _,e=admin.Exec("INSERT INTO shutterbud.safety_authority(subject,scope,enabled,expires_at) VALUES($1,'content',true,now()+interval '1 day'),($2,'all',true,now()+interval '1 day')",modID,reviewerID);e!=nil{t.Fatal(e)}
 cmd:=func(c *http.Cookie,action,caseID string,rev int64,fields map[string]any,want int){t.Helper();v:=map[string]any{"action":action,"id":caseID,"revision":rev};for k,x:=range fields{v[k]=x};raw,_:=json.Marshal(v);send("POST",safety+"/commands",c,string(raw),want)}
 report:=func(c *http.Cookie,kind,target,reason,detail string,want int)string{t.Helper();v:=id();cmd(c,"report",v,0,map[string]any{"kind":kind,"target":target,"reason":reason,"detail":detail},want);return v}
 decision:=func(c *http.Cookie,action,caseID string,rev int64,want int){t.Helper();cmd(c,action,caseID,rev,map[string]any{"decision":"Independent review of submitted evidence"},want)}
 appeal:=func(c *http.Cookie,caseID string,rev int64,want int){t.Helper();cmd(c,"appeal",caseID,rev,map[string]any{"detail":"My appeal explanation"},want)}
 pc:=func(c *http.Cookie,action string,fields map[string]any,want int)string{t.Helper();v:=id();q:=map[string]any{"commandId":v,"action":action};for k,x:=range fields{q[k]=x};raw,_:=json.Marshal(q);send("POST",pub+"commands",c,string(raw),want);return v}
 rev:=func(c *http.Cookie,p string)int64{t.Helper();var v struct{Revision int64};if e:=json.Unmarshal(get(pub+"posts/"+p,c,200).Body.Bytes(),&v);e!=nil||v.Revision<1{t.Fatal("post revision",e)};return v.Revision}
 im:=image.NewNRGBA(image.Rect(0,0,40,40));for y:=0;y<40;y++{for x:=0;x<40;x++{im.SetNRGBA(x,y,color.NRGBA{uint8(x*4),uint8(y*4),180,255})}};var photo bytes.Buffer;if e=png.Encode(&photo,im);e!=nil{t.Fatal(e)}
 makePost:=func(c *http.Cookie,audience,caption string)string{t.Helper();p:=pc(c,"create",map[string]any{"audience":audience,"caption":caption},200);r:=httptest.NewRequest("PUT",sb.Origin+pub+"posts/"+p+"/image/1",bytes.NewReader(photo.Bytes()));r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type","image/png");r.Header.Set("If-Match",strconv.FormatInt(rev(c,p),10));r.AddCookie(c);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatal("upload",w.Code,w.Body.String())}
 pc(c,"alt",map[string]any{"post":p,"revision":rev(c,p),"slot":1,"alt":"Test photograph"},200);pc(c,"publish",map[string]any{"post":p,"revision":rev(c,p)},200);return p}
 post:=makePost(owner,"public","Safety review photograph");private:=makePost(owner,"private","Never share private caption");sensitive:=makePost(owner,"public","Age-sensitive photograph")
 report(reporter,"post",private,"other","Unauthorized private target",404)
 report(owner,"post",post,"spam","Cannot report own work",400)
 get(pub+"posts/"+post+"/image/1",reporter,200)
 caseID:=report(reporter,"post",post,"copyright",`Private report detail sentinel <img id="sb19-injected" src="x" onerror="window.__sb19XSS=1">`,200)
 report(reporter,"post",post,"copyright","Duplicate report",409)
 for _,c:=range []*http.Cookie{owner,reporter,foreign}{if strings.Contains(get(safety,c,200).Body.String(),"Private report detail sentinel"){t.Fatal("report detail exposed")}}
 if !strings.Contains(get(safety+"/queue",mod,200).Body.String(),"Private report detail sentinel"){t.Fatal("moderator cannot review")}
 decision(foreign,"hide",caseID,1,403);decision(owner,"hide",caseID,1,403)
 if w:=call("POST",safety+"/commands",mod,fmt.Sprintf("{\"action\":\"hide\",\"id\":%q,\"revision\":1,\"decision\":\"cross origin\"}",caseID),"https://evil.example");w.Code!=401{t.Fatal("cross-origin moderation",w.Code)}
 decision(mod,"hide",caseID,1,200);decision(mod,"hide",caseID,1,409)
 get(pub+"posts/"+post,reporter,404);get(pub+"posts/"+post+"/image/1",reporter,404);get(pub+"posts/"+post+"/image/1",owner,404)
 appeal(foreign,caseID,2,403);appeal(owner,caseID,2,200);decision(mod,"restore",caseID,3,403)
 // Operator revocation applies to the next request, including an existing session.
 if _,e=admin.Exec("UPDATE shutterbud.safety_authority SET enabled=false,revision=revision+1 WHERE subject=$1",reviewerID);e!=nil{t.Fatal(e)}
 get(safety+"/queue",reviewer,403);decision(reviewer,"restore",caseID,3,403)
 if _,e=admin.Exec("UPDATE shutterbud.safety_authority SET enabled=true,revision=revision+1 WHERE subject=$1",reviewerID);e!=nil{t.Fatal(e)}
 // A restarted application must recover the durable appeal and restriction.
 restarted,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)};h=restarted
 get(pub+"posts/"+post+"/image/1",foreign,404);if !strings.Contains(get(safety+"/queue",reviewer,200).Body.String(),"My appeal explanation"){t.Fatal("appeal recovery")}
 // Actual browser uses the same authenticated application and active authority.
 server:=httptest.NewTLSServer(h);defer server.Close();root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 browser:=exec.Command("python3",filepath.Join(root,"shutterbud/qualification/sb16-browser.py"));browser.Env=append(os.Environ(),"SB16_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SB16_BROWSER_COOKIE_NAME="+gateway.CookieSession,"SB16_BROWSER_OWNER="+owner.Value,"SB16_BROWSER_REVIEWER="+reviewer.Value,"SB16_BROWSER_FOREIGN="+foreign.Value,"SB16_CASE="+caseID)
 browser.Stdout=os.Stdout;browser.Stderr=os.Stderr;if e=browser.Run();e!=nil{t.Fatal("safety browser",e)}
 decision(reviewer,"restore",caseID,3,200);get(pub+"posts/"+post+"/image/1",foreign,200)
 // Age policy is positive independently verified admission; no self-attestation.
 cmd(owner,"label-sensitive","",0,map[string]any{"kind":"post","target":sensitive,"sensitive":true},200)
 get(pub+"posts/"+sensitive+"/image/1",reporter,404);get(pub+"posts/"+sensitive,foreign,404)
 if _,e=admin.Exec("INSERT INTO shutterbud.safety_adults(subject,approved_until) VALUES($1,now()+interval '1 day'),($2,now()+interval '1 day')",reporterID,subject);e!=nil{t.Fatal(e)}
 get(pub+"posts/"+sensitive+"/image/1",reporter,200)
 if _,e=admin.Exec("UPDATE shutterbud.safety_adults SET revoked=true WHERE subject=$1",reporterID);e!=nil{t.Fatal(e)}
 get(pub+"posts/"+sensitive+"/image/1",reporter,404)
 cmd(owner,"label-sensitive","",0,map[string]any{"kind":"post","target":sensitive,"sensitive":false},400)
 // Comment repetition and scoped report visibility, including parent replies.
 comment:=pc(reporter,"comment",map[string]any{"post":post,"body":"Repeated nuisance"},200)
 pc(reporter,"comment",map[string]any{"post":post,"body":"Repeated nuisance"},409)
 commentCase:=report(owner,"comment",comment,"harassment","Repeated harassment",200);decision(mod,"hide",commentCase,1,200)
 if strings.Contains(get(pub+"posts/"+post,foreign,200).Body.String(),"Repeated nuisance"){t.Fatal("hidden comment leak")}
 send("POST","/api/v1/social/commands",owner,"{\"action\":\"block\",\"handle\":\""+handle(uid2)+"\"}",200)
 get(pub+"posts/"+post+"/image/1",reporter,404)
 pc(reporter,"comment",map[string]any{"post":post,"body":"Blocked harassment"},404)
 send("POST","/api/v1/social/commands",owner,"{\"action\":\"unblock\",\"handle\":\""+handle(uid2)+"\"}",200)
 // Account-only cases cannot be decided by a content-only moderator.
 b,_:=json.Marshal(sb.Input{Handle:handle(uid6),DisplayName:handle(uid1),Classification:"personal",Public:true,Discoverable:true});send("PUT","/api/v1/me",other,string(b),200)
 impersonation:=report(reporter,"account",handle(uid6),"impersonation","Possible copied display name",200)
 if strings.Contains(get(safety+"/queue",mod,200).Body.String(),impersonation){t.Fatal("content moderator sees account case")}
 if !strings.Contains(get(safety+"/queue",reviewer,200).Body.String(),"\"duplicateDisplayName\": true"){ // JSONB spacing may vary; decode rather than assuming representation.
  var rows []map[string]any;if e=json.Unmarshal(get(safety+"/queue",reviewer,200).Body.Bytes(),&rows);e!=nil{t.Fatal(e)};ok:=false;for _,v:=range rows{if v["id"]==impersonation&&v["duplicateDisplayName"]==true{ok=true}};if !ok{t.Fatal("impersonation signal absent")}
 }
 decision(mod,"hide",impersonation,1,403);decision(reviewer,"hide",impersonation,1,200)
 get("/api/v1/profiles/"+handle(uid6),foreign,404);send("PUT","/api/v1/me",other,string(b),403);appeal(other,impersonation,2,200)
 // Real local Trust and Arbitration registries, current pinned finalized RPC;
 // Reputation uses its actual projection constructor behind a TLS fixture.
 rpc:=os.Getenv("SB16_RPC");if rpc!="http://127.0.0.1:8545"{t.Fatal("isolated chain required")}
 cast:=func(args ...string)string{t.Helper();v,e:=exec.Command("cast",args...).CombinedOutput();if e!=nil{t.Fatalf("cast %v: %s %v",args,v,e)};return strings.TrimSpace(string(v))}
 var wallets []string;if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpc,"eth_accounts")),&wallets);e!=nil||len(wallets)<5{t.Fatal("wallet fixture",e)}
 manifest,e:=os.ReadFile(os.Getenv("SB16_DEPLOYMENT"));if e!=nil{t.Fatal(e)};var deployment map[string]string;if e=json.Unmarshal(manifest,&deployment);e!=nil{t.Fatal(e)}
 var bad,offline atomic.Bool
 key:="0x"+strings.Repeat("3",64);key2:="0x"+strings.Repeat("4",64);otherKey:="0x"+strings.Repeat("5",64)
 proxy:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method=="GET"{
   if r.URL.Path!="/v1/reputation/CREATOR/ACCOUNT/"+key+"/projection"||r.Header.Get("Cookie")!=""||r.Header.Get("Authorization")!=""||r.URL.RawQuery!=""{w.WriteHeader(400);return}
   s:=model.ReputationSummary{Domain:model.DomainCreator,Subject:model.SubjectRef{Type:"ACCOUNT",ID:key},PolicyVersion:model.ReputationPolicyVersion,VisibleReviewCount:5,VerifiedReviewCount:5,RatingDistribution:model.RatingDistribution{Five:5},UpdatedAt:time.Now().UTC()}
   if bad.Load(){s.Subject.ID=key2}
   d,e:=(projection.Projector{}).FromSummary(s);if e!=nil{t.Error(e);return};_ =json.NewEncoder(w).Encode(d);return
  }
  if offline.Load(){w.WriteHeader(503);return}
  q,e:=http.NewRequestWithContext(r.Context(),"POST",rpc,r.Body);if e!=nil{w.WriteHeader(500);return};q.Header.Set("Content-Type","application/json");res,e:=http.DefaultClient.Do(q);if e!=nil{w.WriteHeader(502);return};defer res.Body.Close();w.WriteHeader(res.StatusCode);_,_=io.Copy(w,res.Body)
 }));defer proxy.Close()
 rpcCall:=func(method string,args ...any)json.RawMessage{t.Helper();raw,_:=json.Marshal(map[string]any{"jsonrpc":"2.0","id":1,"method":method,"params":append([]any{},args...)});res,e:=proxy.Client().Post(proxy.URL,"application/json",bytes.NewReader(raw));if e!=nil{t.Fatal(e)};defer res.Body.Close();var env struct{Result json.RawMessage;Error json.RawMessage};if e=json.NewDecoder(res.Body).Decode(&env);e!=nil||len(env.Error)>0{t.Fatal(method,e,string(env.Error))};return env.Result}
 var genesis struct{Hash string};if e=json.Unmarshal(rpcCall("eth_getBlockByNumber","0x0",false),&genesis);e!=nil{t.Fatal(e)}
 hash:=func(c string)string{return "0x"+strings.Repeat(c,64)}
 cfg:=sb.SafetyConfig{RPC:proxy.URL,ChainID:"0x7a69",GenesisHash:genesis.Hash,ApprovalManifest:hash("a"),TrustAggregator:deployment["aggregator"],TrustSubjectType:hash("1"),TrustMetric:hash("2"),TrustDomain:hash("6"),TrustUnit:hash("7"),ReputationOrigin:proxy.URL,ReputationSubjectType:"ACCOUNT",CaseRegistry:deployment["cases"],RulingRegistry:deployment["rulings"],ArbitrationDomain:hash("8"),OriginComponent:hash("9"),CodeSHA256:map[string]string{},HTTP:proxy.Client()}
 for _,addr:=range []string{cfg.TrustAggregator,cfg.CaseRegistry,cfg.RulingRegistry}{var code string;if e=json.Unmarshal(rpcCall("eth_getCode",addr,"latest"),&code);e!=nil{t.Fatal(e)};raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0{t.Fatal("code pin",e)};cfg.CodeSHA256[addr]=fmt.Sprintf("%x",sha256.Sum256(raw))}
 if e=h.ConfigureSafety(cfg);e!=nil{t.Fatal(e)}
 for _,v:=range []struct{s,k,w string}{{subject,key,strings.ToLower(wallets[1])},{reporterID,key2,strings.ToLower(wallets[2])},{otherID,otherKey,strings.ToLower(wallets[3])}}{if _,e=admin.Exec("INSERT INTO shutterbud.safety_identity(subject,canonical_subject,wallet,approved_until) VALUES($1,$2,$3,now()+interval '1 day')",v.s,v.k,v.w);e!=nil{t.Fatal(e)}}
 sendChain:=func(from,to,sig string,args ...string)string{t.Helper();a:=[]string{"send","--rpc-url",rpc,"--unlocked","--from",from,to,sig};return cast(append(a,args...)...)}
 mine:=func(){cast("rpc","--rpc-url",rpc,"anvil_mine","0x45","0x0")}
 mine()
 result:=get(safety+"/trust/"+handle(uid1),foreign,200).Body.String();if !strings.Contains(result,"\"average\":5")||!strings.Contains(result,"\"Total\":\"17\"")||strings.Contains(result,key)||strings.Contains(result,strings.ToLower(wallets[1])){t.Fatal("canonical projection privacy",result)}
 bad.Store(true);get(safety+"/trust/"+handle(uid1),foreign,503);bad.Store(false);offline.Store(true);get(safety+"/trust/"+handle(uid1),foreign,503);offline.Store(false)
 if _,e=admin.Exec("UPDATE shutterbud.safety_identity SET revoked=true WHERE subject=$1",subject);e!=nil{t.Fatal(e)};get(safety+"/trust/"+handle(uid1),foreign,404)
 if _,e=admin.Exec("UPDATE shutterbud.safety_identity SET revoked=false WHERE subject=$1",subject);e!=nil{t.Fatal(e)}
 // Arbitration is linked only to the exact local case, verified parties and domain.
 object:=fmt.Sprintf("0x%x",sha256.Sum256([]byte("420/SHUTTERBUD/SAFETY-CASE/V1\x00"+impersonation)))
 open:=func(obj string)string{
  t.Helper();sig:="openCase(bytes32,address,bytes32,bytes32,bytes32,bytes32)"
  args:=[]string{cfg.ArbitrationDomain,strings.ToLower(wallets[3]),cfg.OriginComponent,obj,hash("b"),hash("c")}
  a:=[]string{"call","--rpc-url",rpc,"--from",wallets[2],cfg.CaseRegistry,sig+"(bytes32)"};caseRef:=strings.TrimSpace(cast(append(a,args...)...));sendChain(wallets[2],cfg.CaseRegistry,sig,args...);mine();return caseRef
 }
 wrong:=open(hash("d"));real:=open(object)
 cmd(reporter,"link-dispute",impersonation,3,map[string]any{"canonicalID":wrong},403)
 cmd(foreign,"link-dispute",impersonation,3,map[string]any{"canonicalID":real},403)
 cmd(reporter,"link-dispute",impersonation,3,map[string]any{"canonicalID":real},200)
 get(safety+"/dispute/"+impersonation,foreign,404);get(safety+"/dispute/"+impersonation,reporter,200)
 sendChain(wallets[0],cfg.RulingRegistry,"submitRuling(bytes32,uint32,bytes32,bytes32,bytes32)",real,"1",hash("e"),hash("f"),hash("a"))
 cast("rpc","--rpc-url",rpc,"evm_increaseTime","0x78");cast("rpc","--rpc-url",rpc,"evm_mine")
 sendChain(wallets[0],cfg.RulingRegistry,"finalizeRuling(bytes32)",real);mine()
 if v:=get(safety+"/dispute/"+impersonation,other,200).Body.String();!strings.Contains(v,"\"state\":\"finalized\"")||!strings.Contains(v,"\"outcome\":1"){t.Fatal("canonical final ruling",v)}
 // The canonical outcome is evidence for reconciliation, not automatic local reinstatement.
 get("/api/v1/profiles/"+handle(uid6),foreign,404)
 // Retention worker scrubs old narrative and only old resolved audit rows.
 if _,e=admin.Exec("UPDATE shutterbud.safety_cases SET updated_at=now()-interval '181 days' WHERE id=$1",caseID);e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("UPDATE shutterbud.safety_audit SET at=now()-interval '366 days' WHERE case_id=$1",caseID);e!=nil{t.Fatal(e)}
 if e=h.PurgeSafety(ctx);e!=nil{t.Fatal(e)};var detail string;if e=admin.QueryRow("SELECT detail FROM shutterbud.safety_cases WHERE id=$1",caseID).Scan(&detail);e!=nil||detail!=""{t.Fatal("retention",e,detail)}
 if e=admin.QueryRow("SELECT count(*) FROM shutterbud.safety_audit WHERE case_id=$1",caseID).Scan(&count);e!=nil||count!=0{t.Fatal("expired audit retention",count,e)}
 // Account deletion erases personal content and submitted narrative, while
 // durable scoped decision tombstones remain.
 send("POST","/api/v1/me/lifecycle",other,"{\"action\":\"delete\"}",200)
 if e=admin.QueryRow("SELECT appeal FROM shutterbud.safety_cases WHERE id=$1",impersonation).Scan(&detail);e!=nil||detail!=""{t.Fatal("account deletion appeal",e,detail)}
 pc(owner,"delete",map[string]any{"post":post,"revision":rev(owner,post)},200);get(pub+"posts/"+post+"/image/1",foreign,404)
 _=foreignID
 t.Log("SB16 actual moderation, independent appeal, age admission, privacy retention, canonical Trust/Reputation/Arbitration PASS")
}
