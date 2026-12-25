//go:build account420_integration

package account
import(
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "crypto/sha256"
 "encoding/json"
 "image"
 "image/png"
 "image/color"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
 "strconv"
 "sync/atomic"
 searchapi "github.com/420integrated/420-integrated/search/httpapi"
 searchresult "github.com/420integrated/420-integrated/search/result"
 "github.com/420integrated/420-integrated/search/architecture"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
func TestSB14ActualCommunities(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if _,e=admin.Exec("CREATE SCHEMA IF NOT EXISTS shutterbud");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 for i,path:=range []string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql","migrations/008_sponsored_attention.sql","migrations/009_creator_studio.sql","migrations/010_darkroom.sql"}{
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

 owner,subject:=signIn(emails[0],uid1);member,memberSubject:=signIn(emails[1],uid2);visitor,_:=signIn(emails[2],uid3);moderator,_:=signIn(emails[3],uid4)
 handle:=func(uid string)string{return "sb_"+strings.ReplaceAll(uid,"-","")[:20]}
 base:="/api/v1/communities"
 get(base,nil,401)
 if strings.TrimSpace(get(base,owner,200).Body.String())!="[]"{t.Fatal("empty community directory")}
 for _,q:=range []string{"UPDATE shutterbud.communities SET access='public'","UPDATE shutterbud.community_members SET subject='forged'","UPDATE shutterbud.community_entries SET restricted=false","DELETE FROM shutterbud.community_audit","TRUNCATE shutterbud.community_entries"}{if _,e=runtime.Exec(q);e==nil{t.Fatal("runtime can mutate immutable authority",q)}}
 cmd:=func(c *http.Cookie,id,action string,fields map[string]any,want int){t.Helper();v:=map[string]any{"community":id,"action":action};for k,x:=range fields{v[k]=x};raw,_:=json.Marshal(v);send("POST",base+"/commands",c,string(raw),want)}
 uid:=func()string{v,_:=newID();return v}
 private,public:=uid(),uid()
 cmd(owner,private,"create",map[string]any{"title":"Restricted Grow Room","description":"Private member description","access":"restricted"},200)
 cmd(owner,public,"create",map[string]any{"title":"Public Photo Collective","description":"Open culture","access":"public"},200)
 if strings.Contains(get(base,visitor,200).Body.String(),"Private member description"){t.Fatal("directory leaked private description")}
 get(base+"/"+private,visitor,404);get(base+"/"+public,visitor,200)
 cmd(member,private,"join",nil,200);get(base+"/"+private,member,404)
 cmd(member,private,"approve",map[string]any{"handle":handle(uid2)},403)
 cmd(owner,private,"approve",map[string]any{"handle":handle(uid2)},200)
 cmd(moderator,private,"join",nil,200);cmd(owner,private,"approve",map[string]any{"handle":handle(uid4)},200)
 cmd(owner,private,"promote",map[string]any{"handle":handle(uid4)},200)
 cmd(moderator,private,"ban",map[string]any{"handle":handle(uid1)},403)
 cmd(moderator,private,"promote",map[string]any{"handle":handle(uid2)},403)
 cmd(member,private,"close",nil,403)
 if strings.Contains(get(base+"/"+private,member,200).Body.String(),handle(uid4)){t.Fatal("ordinary member can see moderator roster")}
 cmd(visitor,public,"join",nil,200)
 // Each of the eight specialized collections persists independently.
 kinds:=[]string{"grow-roll","strain-gallery","artist-showcase","challenge","film-roll","event","joint-project","featured-creators"};collections:=map[string]string{}
 for _,kind:=range kinds{cid:=uid();collections[kind]=cid;v:=map[string]any{"collection":cid,"kind":kind,"title":kind+" fixture","description":"Culture collection"};if kind=="challenge"||kind=="event"{v["startsAt"]=time.Now().Add(-time.Minute).UTC().Format(time.RFC3339);v["endsAt"]=time.Now().Add(time.Hour).UTC().Format(time.RFC3339)};cmd(owner,private,"create-collection",v,200)}
 if got:=get(base+"/"+private,member,200).Body.String();!strings.Contains(got,"Private member description"){t.Fatal("approved member denied")}
 for _,kind:=range kinds{if !strings.Contains(get(base+"/"+private,owner,200).Body.String(),kind+" fixture"){t.Fatal("missing collection",kind)}}
 cmd(member,private,"create-collection",map[string]any{"collection":uid(),"kind":"film-roll","title":"Unauthorized"},403)
 cmd(member,private,"rsvp",map[string]any{"collection":collections["event"]},200)
 var countRSVP int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.community_rsvps WHERE collection=$1 AND subject=$2",collections["event"],memberSubject).Scan(&countRSVP);e!=nil||countRSVP!=1{t.Fatal("event RSVP",e)}
 cmd(member,private,"cancel-rsvp",map[string]any{"collection":collections["event"]},200)
 photo:=image.NewNRGBA(image.Rect(0,0,40,40));for y:=0;y<40;y++{for x:=0;x<40;x++{photo.SetNRGBA(x,y,color.NRGBA{uint8(x*4),uint8(y*4),180,255})}};var buf bytes.Buffer;if e=png.Encode(&buf,photo);e!=nil{t.Fatal(e)}
 pub:="/api/v1/publishing/"
 pc:=func(c *http.Cookie,action string,fields map[string]any,want int)string{t.Helper();id:=uid();v:=map[string]any{"commandId":id,"action":action};for k,x:=range fields{v[k]=x};raw,_:=json.Marshal(v);send("POST",pub+"commands",c,string(raw),want);return id}
 rev:=func(c *http.Cookie,id string)int64{t.Helper();var v struct{Revision int64};if e:=json.Unmarshal(get(pub+"posts/"+id,c,200).Body.Bytes(),&v);e!=nil||v.Revision<1{t.Fatal("revision",e)};return v.Revision}
 makePost:=func(c *http.Cookie,audience,caption string)string{t.Helper();id:=pc(c,"create",map[string]any{"audience":audience,"caption":caption},200)
 r:=httptest.NewRequest("PUT",sb.Origin+pub+"posts/"+id+"/image/1",bytes.NewReader(buf.Bytes()));r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type","image/png");r.Header.Set("If-Match",strconv.FormatInt(rev(c,id),10));r.AddCookie(c);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatal("image upload",w.Code,w.Body.String())}
 pc(c,"alt",map[string]any{"post":id,"revision":rev(c,id),"slot":1,"alt":"Culture photograph"},200)
 pc(c,"publish",map[string]any{"post":id,"revision":rev(c,id)},200);return id}
 post:=makePost(owner,"private","Restricted cultivation photo")
 publicPost:=makePost(owner,"public","Public creative contribution")
 memberPost:=makePost(member,"private","Member collaborative photo")
 entry:=func(c *http.Cookie,g,collection,post,action string,want int){t.Helper();cmd(c,g,action,map[string]any{"collection":collection,"post":post,"consent":true},want)}
 get(pub+"posts/"+post+"/image/1",member,404)
 entry(member,private,collections["grow-roll"],post,"contribute",403)
 entry(owner,private,collections["grow-roll"],publicPost,"contribute",403)
 entry(owner,private,collections["grow-roll"],post,"contribute",200)
 entry(member,private,collections["joint-project"],memberPost,"contribute",200)
 media:=get(pub+"posts/"+post+"/image/1",member,200);if len(media.Body.Bytes())==0||media.Header().Get("Content-Type")!="image/png"{t.Fatal("restricted image delivery")}
 get(pub+"posts/"+post,visitor,404);get(pub+"posts/"+post+"/image/1",visitor,404)
 if strings.Contains(get(pub+"posts",member,200).Body.String(),post){t.Fatal("restricted photo escaped community into general publication list")}
 if strings.Contains(get("/api/v1/experience/feed?mode=latest",member,200).Body.String(),post){t.Fatal("restricted photo escaped community into general feed")}
 if !strings.Contains(get(base+"/"+private,member,200).Body.String(),"Restricted cultivation photo"){t.Fatal("authorized community reference absent")}
 pc(owner,"edit",map[string]any{"post":post,"revision":rev(owner,post),"audience":"public","caption":"Unauthorized widening"},409)
 entry(moderator,private,collections["grow-roll"],post,"hide-entry",200);get(pub+"posts/"+post+"/image/1",member,404)
 entry(member,private,collections["grow-roll"],post,"restore-entry",403)
 entry(moderator,private,collections["grow-roll"],post,"restore-entry",200);get(pub+"posts/"+post+"/image/1",member,200)
 cmd(owner,private,"ban",map[string]any{"handle":handle(uid2)},200);get(base+"/"+private,member,404);get(pub+"posts/"+post+"/image/1",member,404);get(pub+"posts/"+memberPost+"/image/1",moderator,404)
 cmd(member,private,"join",nil,403)
 cmd(owner,private,"unban",map[string]any{"handle":handle(uid2)},200);cmd(member,private,"join",nil,200);get(pub+"posts/"+post+"/image/1",member,404);cmd(owner,private,"approve",map[string]any{"handle":handle(uid2)},200)
 get(pub+"posts/"+post+"/image/1",member,200)
 publicCollection:=uid();cmd(owner,public,"create-collection",map[string]any{"collection":publicCollection,"kind":"featured-creators","title":"Featured public artists"},200)
 entry(owner,public,publicCollection,post,"contribute",403);entry(owner,public,publicCollection,publicPost,"contribute",200)
 if !strings.Contains(get(base+"/"+public,visitor,200).Body.String(),"Public creative contribution"){t.Fatal("public collection invisible")}
 // Real TLS Search fixture exercises exact finalized public transaction verification.
 hash:="0x"+strings.Repeat("a",64);var bad atomic.Bool;var requests atomic.Int64
 search:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  requests.Add(1);if r.URL.Path!="/v1/resolve"||r.URL.Query().Get("q")!=hash||r.Header.Get("Cookie")!=""||r.Header.Get("Authorization")!=""||len(r.URL.Query())!=1{http.Error(w,"bad",400);return}
  finality:=searchresult.FinalityFinalized;if bad.Load(){finality=searchresult.FinalityHead}
  result,e:=searchresult.New(architecture.DomainTransaction,hash,architecture.SearchModeResolver,searchresult.Provenance{Source:architecture.SourceIndexer,Authority:"420Indexer",ChainID:420,TransactionHash:hash,Finality:finality,IndexedAt:time.Now()},searchresult.Presentation{Title:"Verified public transaction",CanonicalURL:"/transaction/"+hash});if e!=nil{t.Error(e);return};_ =json.NewEncoder(w).Encode(searchapi.ResolveResponse{Result:&result})
 }));defer search.Close()
 if e=h.ConfigureCommunication(sb.CommunicationConfig{SearchOrigin:search.URL,NoticeURL:search.URL+"/notice",NoticeCredential:strings.Repeat("n",40),SourceCredential:strings.Repeat("s",40),NoticeReceiptKey:bytes.Repeat([]byte{1},32),HTTP:search.Client()});e!=nil{t.Fatal(e)}
 cmd(owner,private,"share-activity",map[string]any{"hash":hash},400);if requests.Load()!=0{t.Fatal("unconsented external lookup")}
 bad.Store(true);cmd(owner,private,"share-activity",map[string]any{"hash":hash,"consent":true},403);bad.Store(false)
 cmd(owner,private,"share-activity",map[string]any{"hash":hash,"consent":true},200);cmd(owner,private,"share-activity",map[string]any{"hash":hash,"consent":true},409)
 if !strings.Contains(get(base+"/"+private,member,200).Body.String(),hash){t.Fatal("verified activity missing")}
 cmd(moderator,private,"hide-activity",map[string]any{"hash":hash},200);if strings.Contains(get(base+"/"+private,member,200).Body.String(),hash){t.Fatal("hidden activity leaked")}
 // Browser reads actual handler, no synthetic frontend data.
 server:=httptest.NewTLSServer(h);defer server.Close()
 root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 browser:=exec.Command("python3",filepath.Join(root,"shutterbud/qualification/sb14-browser.py"));browser.Env=append(os.Environ(),"SB14_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SB14_BROWSER_COOKIE_NAME="+gateway.CookieSession,"SB14_BROWSER_MEMBER="+member.Value,"SB14_BROWSER_VISITOR="+visitor.Value,"SB14_PRIVATE="+private,"SB14_POST="+post)
 browser.Stdout=os.Stdout;browser.Stderr=os.Stderr;if e=browser.Run();e!=nil{t.Fatal("community browser",e)}
 cmd(member,private,"leave",nil,200);get(pub+"posts/"+post+"/image/1",member,404)
 entry(owner,private,collections["grow-roll"],post,"withdraw-entry",200);get(pub+"posts/"+post+"/image/1",moderator,404)
 pc(owner,"edit",map[string]any{"post":post,"revision":rev(owner,post),"audience":"public","caption":"Explicitly republished"},200)
 get(pub+"posts/"+post+"/image/1",visitor,200)
 send("POST","/api/v1/me/lifecycle",owner,"{\"action\":\"delete\"}",200)
 get(base+"/"+private,moderator,404)
 var closed int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.communities WHERE owner=$1 AND state='closed'",subject).Scan(&closed);e!=nil||closed!=2{t.Fatal("owner lifecycle",closed,e)}
 t.Log("SB14 membership, all collection kinds, moderation, private media, public sharing, event and lifecycle PASS")
}
