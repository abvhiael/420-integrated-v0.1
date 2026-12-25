//go:build account420_integration

package account
import(
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "crypto/sha256"
 "encoding/json"
 "encoding/pem"
 "os/exec"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
 "crypto/ed25519"
 "crypto/x509"
 "encoding/base64"
 "github.com/420integrated/420-integrated/internal/ecosystemshare"
 "github.com/420integrated/420-integrated/internal/shutterprojection"
 "image"
 "image/png"
 "image/color"
 "strconv"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)
func TestSB17ActualEcosystem(t *testing.T){ sb17ActualEcosystem(t,false,false,false) }
func TestSB17ActualMessengerConsumer(t *testing.T){ sb17ActualEcosystem(t,true,false,false) }
func TestSB17ActualReciprocalSmokeSignals(t *testing.T){ sb17ActualEcosystem(t,false,true,false) }
func TestSB17ActualAnalyticsPrivacy(t *testing.T){ sb17ActualEcosystem(t,false,false,true) }
func sb17ActualEcosystem(t *testing.T, consumerOnly,reciprocalOnly,analyticsOnly bool){
 ctx:=context.Background();db:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if _,e=admin.Exec("CREATE SCHEMA IF NOT EXISTS shutterbud");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 for i,path:=range []string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql","migrations/008_sponsored_attention.sql","migrations/009_creator_studio.sql","migrations/010_darkroom.sql","migrations/011_communities.sql","migrations/012_livestream.sql","migrations/013_safety.sql"}{
  raw,e:=os.ReadFile("../shutterbud/"+path);if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(raw));e!=nil{t.Fatal(path,e)}
  if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES($1,$2)",i+1,fmt.Sprintf("%x",sha256.Sum256(raw)));e!=nil{t.Fatal(e)}
 }
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)};if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("../shutterbud/grants.sql");if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(grants));e!=nil{t.Fatal(e)}
 if e=sb.Ready(ctx,runtime);e!=nil{t.Fatal(e)}
 if _,e=runtime.Exec("UPDATE shutterbud.sponsored_admissions SET adult_verified=true");e==nil{t.Fatal("runtime can self-admit")}
 var count int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.schema_versions").Scan(&count);e!=nil||count != 15{t.Fatal("migration ledger",count,e)}
 apps:=[]string{"bong-goggles",sb.AppID};if reciprocalOnly{apps=append(apps,ss.AppID)}
 store,e:=NewStore(db,apps);if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();uid3,_:=newID();uid4,_:=newID();uid5,_:=newID();uid6,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org",uid3+"@example.org",uid4+"@example.org",uid5+"@example.org",uid6+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
 clients:=[]SSOClient{{App:sb.AppID,Name:"ShutterBud",RedirectURI:sb.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}
 smokeSecret:=bytes.Repeat([]byte{43},32);if reciprocalOnly{clients=append(clients,SSOClient{App:ss.AppID,Name:"SmokeSignals",RedirectURI:ss.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(smokeSecret)})}
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:emails,RateKey:mustRandom(t),SessionApp:"bong-goggles",WalletChainID:31337,ShutterBudMessengerDirectoryKey:bytes.Repeat([]byte{9},32),ShutterBudEconomicsKey:bytes.Repeat([]byte{8},32),SSOClients:clients});if e!=nil{t.Fatal(e)}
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


 const base="/api/v1/ecosystem";pub:="/api/v1/publishing/"
 owner,subject:=signIn(emails[0],uid1);foreign,foreignSubject:=signIn(emails[1],uid2)
 id:=func()string{v,_:=newID();return v}
 pc:=func(c *http.Cookie,action string,fields map[string]any,want int)string{t.Helper();v:=id();q:=map[string]any{"commandId":v,"action":action};for k,x:=range fields{q[k]=x};raw,_:=json.Marshal(q);send("POST",pub+"commands",c,string(raw),want);return v}
 rev:=func(c *http.Cookie,p string)int64{t.Helper();var v struct{Revision int64};if e:=json.Unmarshal(get(pub+"posts/"+p,c,200).Body.Bytes(),&v);e!=nil||v.Revision<1{t.Fatal("post revision",e)};return v.Revision}
 im:=image.NewNRGBA(image.Rect(0,0,40,40));for y:=0;y<40;y++{for x:=0;x<40;x++{im.SetNRGBA(x,y,color.NRGBA{uint8(x*4),uint8(y*4),180,255})}};var photo bytes.Buffer;if e=png.Encode(&photo,im);e!=nil{t.Fatal(e)}
 makePost:=func(c *http.Cookie,audience,caption string)string{t.Helper();p:=pc(c,"create",map[string]any{"audience":audience,"caption":caption},200);r:=httptest.NewRequest("PUT",sb.Origin+pub+"posts/"+p+"/image/1",bytes.NewReader(photo.Bytes()));r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type","image/png");r.Header.Set("If-Match",strconv.FormatInt(rev(c,p),10));r.AddCookie(c);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatal("upload",w.Code,w.Body.String())}
 pc(c,"alt",map[string]any{"post":p,"revision":rev(c,p),"slot":1,"alt":"Test photograph"},200);pc(c,"publish",map[string]any{"post":p,"revision":rev(c,p)},200);return p}


 if analyticsOnly {
  cookies:=[]*http.Cookie{owner,foreign}
  for i,uid:=range []string{uid3,uid4,uid5,uid6}{cookie,_:=signIn(emails[i+2],uid);cookies=append(cookies,cookie)}
  var posts []string
  for _,cookie:=range cookies{posts=append(posts,makePost(cookie,"public","Aggregate fixture"))}
  private:=makePost(owner,"private","Not public")
  for _,post:=range append(append([]string{},posts...),private){if _,e=admin.Exec("UPDATE shutterbud.posts SET published_at=((statement_timestamp() AT TIME ZONE 'UTC')::date-1)::timestamp AT TIME ZONE 'UTC' WHERE id=$1",post);e!=nil{t.Fatal(e)}}
  key:=strings.Repeat("a",43)
  srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host=strings.TrimPrefix(sb.Origin,"https://");h.ServeHTTP(w,r)}));defer srv.Close()
  roots:=x509.NewCertPool();roots.AddCert(srv.Certificate())
  if e=h.ConfigureEcosystemSharesWithRoots(sb.EcosystemShareConfig{AnalyticsCredential:key,Sources:map[string]sb.EcosystemSource{}},roots);e!=nil{t.Fatal(e)}
  client,e:=shutterprojection.New(srv.URL,shutterprojection.ScopeAnalytics,key,roots);if e!=nil{t.Fatal(e)}
  v,e:=client.Aggregate(ctx);if e!=nil||v.Authors==nil||v.Publications==nil||*v.Authors!=5||*v.Publications!=5{t.Fatal("cohort rounding",v,e)}
  for _,post:=range posts[4:]{if _,e=admin.Exec("UPDATE shutterbud.posts SET audience='private' WHERE id=$1",post);e!=nil{t.Fatal(e)}}
  v,e=client.Aggregate(ctx);if e!=nil||v.Authors!=nil||v.Publications!=nil{t.Fatal("small cohort suppression",v,e)}
  t.Log("actual analytics public-only cohort threshold, rounding and suppression verified")
  return
 }

 if reciprocalOnly {
  post:=makePost(owner,"public","SB17 reciprocal photograph")
  sb17ReciprocalSmoke(t,ctx,central,auth,mail,client,smokeSecret,h,owner,foreign,subject,post,emails[0],uid1)
  return
 }
 // Actual Identity directory and wallet-binding routes, with distinct credentials.
 var accountA,accountB string
 for i,s:=range []string{subject,foreignSubject}{var account string;if e=db.QueryRow("SELECT account_id::text FROM account420.app_subjects WHERE subject_id=$1 AND app_id='shutterbud'",s).Scan(&account);e!=nil{t.Fatal(e)};if i==0{accountA=account}else{accountB=account}
  link,_:=newID();wallet:="0x"+strings.Repeat(string(rune('a'+i)),40)
  if _,e=db.Exec("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES($1,$2,31337,$3,'contract')",link,account,wallet);e!=nil{t.Fatal(e)}
 }
 directoryKey:=base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{9},32))
 identityServer:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host=testRP;central.ServeHTTP(w,r)}));defer identityServer.Close()
 if consumerOnly {
  certPath:=filepath.Join(t.TempDir(),"identity-ca.pem")
  if e=os.WriteFile(certPath,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:identityServer.Certificate().Raw}),0600);e!=nil{t.Fatal(e)}
  runConsumer:=func(phase string){
   t.Helper()
   script:=`
import os,sys
from urllib.error import HTTPError
from messenger_shutterbud import ShutterBudChain
a,b,phase=sys.argv[1:]
chain=object.__new__(ShutterBudChain)
chain.config={"chain_id":31337}
def denied(fn, status=None):
    try: fn()
    except HTTPError as exc:
        if status is not None: assert exc.code==status, exc.code
    except ValueError:
        assert status is None
    else: raise AssertionError("unexpected authorization")
if phase=="active":
    assert chain.resolve_participants([a,b])=={a:"0x"+"a"*40,b:"0x"+"b"*40}
    assert chain.resolve_participants([a])=={a:"0x"+"a"*40}
    denied(lambda:chain.resolve_participants([a,a]))
    key=os.environ["SB_MESSENGER_DIRECTORY_CREDENTIAL"]
    os.environ["SB_MESSENGER_DIRECTORY_CREDENTIAL"]=os.environ["SB17_WRONG_KEY"]
    denied(lambda:chain.resolve_participants([a]),403)
    os.environ["SB_MESSENGER_DIRECTORY_CREDENTIAL"]=key
    chain.config["chain_id"]=420
    denied(lambda:chain.resolve_participants([a]),400)
    chain.config["chain_id"]=31337
    url=os.environ["SB_MESSENGER_DIRECTORY_URL"]
    os.environ["SB_MESSENGER_DIRECTORY_URL"]=url.replace("https://","http://",1)
    denied(lambda:chain.resolve_participants([a]))
else:
    denied(lambda:chain.resolve_participants([a,b]),403)
print("actual Messenger Python consumer -> TLS -> Identity directory: "+phase+" PASS")
`
   ownerPath,e:=filepath.Abs("../420bnb");if e!=nil{t.Fatal(e)}
   cmd:=exec.CommandContext(ctx,"python3","-c",script,subject,foreignSubject,phase)
   cmd.Env=append(os.Environ(),"PYTHONPATH="+ownerPath,"SSL_CERT_FILE="+certPath,"SB_MESSENGER_DIRECTORY_URL="+identityServer.URL+"/v1/services/shutterbud-messenger-directory","SB_MESSENGER_DIRECTORY_CREDENTIAL="+directoryKey,"SB17_WRONG_KEY="+encodeBytes(secret))
   out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("Messenger consumer %s: %v: %s",phase,e,out)};t.Log(string(out))
  }
  runConsumer("active")
  if _,e=db.Exec("UPDATE account420.wallet_links SET unlinked_at=clock_timestamp() WHERE account_id=$1",accountB);e!=nil{t.Fatal(e)}
  runConsumer("revoked")
  return
 }
 directory:=func(key string,subjects []string,chain int,want int){t.Helper();raw,_:=json.Marshal(map[string]any{"Subjects":subjects,"ChainID":chain});r,_:=http.NewRequest("POST",identityServer.URL+"/v1/services/shutterbud-messenger-directory",bytes.NewReader(raw));r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+key);res,e:=identityServer.Client().Do(r);if e!=nil{t.Fatal(e)};defer res.Body.Close();if res.StatusCode!=want{t.Fatal("directory status",res.StatusCode,want)};if want==200{var v struct{Schema string;Participants map[string]string};if e=json.NewDecoder(res.Body).Decode(&v);e!=nil||v.Schema!="shutterbud-messenger-directory/v1"||len(v.Participants)!=len(subjects)||v.Participants[subject]!="0x"+strings.Repeat("a",40){t.Fatal("directory binding",v,e)}}}
 directory(directoryKey,[]string{subject,foreignSubject},31337,200)
 directory(encodeBytes(secret),[]string{subject},31337,403)
 directory(directoryKey,[]string{subject,subject},31337,400)
 directory(directoryKey,[]string{subject},420,400)
 walletClient:=sb.WalletBindingClient{Origin:identityServer.URL,Credential:encodeBytes(secret),HTTP:identityServer.Client()}
 if wallet,attention,e:=walletClient.Resolve(ctx,subject,"0x7a69");e!=nil||wallet!="0x"+strings.Repeat("a",40)||len(attention)!=66||strings.Contains(attention,accountA){t.Fatal("wallet binding",wallet,attention,e)}
 if _,e=db.Exec("UPDATE account420.wallet_links SET unlinked_at=clock_timestamp() WHERE account_id=$1",accountB);e!=nil{t.Fatal(e)}
 directory(directoryKey,[]string{subject,foreignSubject},31337,403)
 post:=makePost(owner,"public","SB17 unique landscape");private:=makePost(owner,"private","SB17 private location")
 smokeKey,searchKey,analyticsKey:=strings.Repeat("s",43),strings.Repeat("q",43),strings.Repeat("a",43)
 roots:=x509.NewCertPool()
 config:=sb.EcosystemShareConfig{SmokeCredential:smokeKey,SearchCredential:searchKey,AnalyticsCredential:analyticsKey,Sources:map[string]sb.EcosystemSource{}}
 type source struct{app,id,dir string;grant ecosystemshare.PhotoGrant;key ed25519.PrivateKey}
 var sources []source
 for i,app:=range []string{"420bnb","420travel","doobr","liftd"}{
  public,key,e:=ed25519.GenerateKey(nil);if e!=nil{t.Fatal(e)}
  dir:=t.TempDir();credential:=strings.Repeat(string(rune('b'+i)),43)
  handler,e:=ecosystemshare.PhotoHandler(app,dir,credential,public);if e!=nil{t.Fatal(e)}
  grant:=ecosystemshare.PhotoGrant{App:app,ID:id(),Title:"Authorized photography",Summary:"Public creator photography",Path:"/gallery/public",ConsentDigest:strings.Repeat("a",64),Public:true,Shareable:true,NotBefore:time.Now().Unix()-5,Expires:time.Now().Unix()+3600}
  grant.Signature=base64.StdEncoding.EncodeToString(ed25519.Sign(key,grant.SigningBytes()))
  raw,_:=json.Marshal(grant);if e=os.WriteFile(filepath.Join(dir,grant.ID+".json"),raw,0600);e!=nil{t.Fatal(e)}
  server:=httptest.NewTLSServer(handler);defer server.Close();roots.AddCert(server.Certificate())
  config.Sources[app]=sb.EcosystemSource{Origin:"https://"+app+".example",Endpoint:server.URL+"/v1/ecosystem-shares",Credential:credential}
  sources=append(sources,source{app,grant.ID,dir,grant,key})
 }
 if e=h.ConfigureEcosystemSharesWithRoots(config,roots);e!=nil{t.Fatal(e)}
 get(base+"/shares",nil,401)
 for _,q:=range []string{"UPDATE shutterbud.ecosystem_exports SET owner='forged'","UPDATE shutterbud.ecosystem_references SET source_id='forged'","DELETE FROM shutterbud.ecosystem_exports"}{if _,e=runtime.Exec(q);e==nil{t.Fatal("authority escalation",q)}}
 command:=func(c *http.Cookie,action,grant,app,p,s string,consent bool,want int){t.Helper();raw,_:=json.Marshal(map[string]any{"Action":action,"ID":grant,"App":app,"Post":p,"Source":s,"Consent":consent});send("POST",base+"/shares",c,string(raw),want)}
 export,search:=id(),id()
 command(owner,"export",id(),"smoke-signals",post,"",false,400)
 command(foreign,"export",id(),"smoke-signals",post,"",true,404)
 command(owner,"export",id(),"smoke-signals",private,"",true,404)
 command(owner,"export",export,"smoke-signals",post,"",true,200)
 command(owner,"export",export,"smoke-signals",post,"",true,200)
 command(owner,"export",search,"search",post,"",true,200)
 internal:=func(path,key string,want int)*httptest.ResponseRecorder{t.Helper();r:=httptest.NewRequest("GET",sb.Origin+path,nil);r.Header.Set("Authorization","Bearer "+key);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=want{t.Fatal("projection",path,w.Code,want,w.Body.String())};return w}
 path:="/api/v1/internal/ecosystem/share/"+export
 internal(path,searchKey,403)
 if w:=internal(path,smokeKey,200);!strings.Contains(w.Body.String(),post)||strings.Contains(w.Body.String(),subject){t.Fatal("unsafe share projection")}
 internal("/api/v1/internal/ecosystem/search?q=SB17",smokeKey,401)
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host=strings.TrimPrefix(sb.Origin,"https://");h.ServeHTTP(w,r)}));defer server.Close();roots.AddCert(server.Certificate())
 sc,e:=shutterprojection.New(server.URL,shutterprojection.ScopeSearch,searchKey,roots);if e!=nil{t.Fatal(e)}
 ac,e:=shutterprojection.New(server.URL,shutterprojection.ScopeAnalytics,analyticsKey,roots);if e!=nil{t.Fatal(e)}
 v,e:=sc.Search(ctx,"SB17");if e!=nil||len(v.Items)!=1||v.Items[0].ID!=post{t.Fatal("actual search",v,e)}
 if v,e:=ac.Aggregate(ctx);e!=nil||v.Authors!=nil{t.Fatal("small cohort must be suppressed",v,e)}
 var first string
 for i,s:=range sources{ref:=id();if i==0{first=ref};command(owner,"import",ref,s.app,post,s.id,true,200);get(base+"/reference/"+ref,owner,200);get(base+"/reference/"+ref,foreign,404)}
 restart,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)};if e=restart.ConfigureEcosystemSharesWithRoots(config,roots);e!=nil{t.Fatal(e)};h=restart
 get(base+"/reference/"+first,owner,200)
 s:=sources[0];s.grant.Revoked=true;s.grant.Signature=base64.StdEncoding.EncodeToString(ed25519.Sign(s.key,s.grant.SigningBytes()));raw,_:=json.Marshal(s.grant);if e=os.WriteFile(filepath.Join(s.dir,s.id+".json"),raw,0600);e!=nil{t.Fatal(e)}
 get(base+"/reference/"+first,owner,503);get(pub+"posts/"+post,owner,200)
 command(owner,"revoke-export",export,"","","",true,200);internal(path,smokeKey,404)
 command(owner,"revoke-export",search,"","","",true,200);v,e=sc.Search(ctx,"SB17");if e!=nil||len(v.Items)!=0{t.Fatal("revoked search reference",v,e)}
 t.Log("SB17 actual scoped share, source grant revocation, isolated outage, recovery and search PASS")
}
