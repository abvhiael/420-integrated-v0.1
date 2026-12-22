//go:build account420_integration

package account

import (
 "context"
 "encoding/pem"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
)

func TestRM15DOOBrActualAccountIntrospection(t *testing.T){
 ctx:=context.Background()
 db:=sessionDB(t)
 var encrypted bool
 if e:=db.QueryRowContext(ctx,"SELECT ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid()").Scan(&encrypted);e!=nil||!encrypted{t.Fatal("account DB TLS required",e)}
 store,e:=NewStore(db,[]string{"bong-goggles","doobr","doobtube"});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{}
 auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 id,_:=newID();email:=id+"@example.org"
 secret:=encodeBytes([]byte(strings.Repeat("r",32)))
 otherSecret:=encodeBytes([]byte(strings.Repeat("o",32)))
 h,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:[]string{email},RateKey:mustRandom(t),SessionApp:"bong-goggles",SSOClients:[]SSOClient{
  {App:"doobr",Name:"DOOBr",RedirectURI:"https://doobr.420integrated.org/420id-api/auth/callback",Secret:secret},
  {App:"doobtube",Name:"DoobTube",RedirectURI:"https://doobtube.420integrated.org/420id-api/auth/callback",Secret:otherSecret},
 }});if e!=nil{t.Fatal(e)}
 parent:=mustIssueSession(t,h.sessions,freshEmail(t,auth,mail,email).Proof)
 issue:=func(app,key string)SSOExchange{
  client,e:=h.sso.CheckClient(app,key);if e!=nil{t.Fatal(e)}
  request,verifier:=ssoUnitRequest(t,client)
  consent,e:=h.sso.Authorize(ctx,parent.Token,request,true,mustRandom(t));if e!=nil{t.Fatal(e)}
  out,e:=h.sso.Exchange(ctx,client,ssoCode(t,consent.RedirectURI),verifier,client.redirect);if e!=nil{t.Fatal(e)}
  return out
 }
 own,foreign:=issue("doobr",secret),issue("doobtube",otherSecret)
 // Local TLS listener with test-only virtual host routing. Actual
 // AcceptanceHandler validates confidential SSO credentials and sessions.
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host=testRP;h.ServeHTTP(w,r)}))
 defer server.Close()
 cert:=filepath.Join(t.TempDir(),"cert.pem")
 if e=os.WriteFile(cert,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw}),0600);e!=nil{t.Fatal(e)}
 script:=`
import base64, os
from datetime import datetime, timezone
from doobr.auth import Denied
from doobr.canonical_identity_clients import Account420Client,HTTPSJSON
secret=os.environ["RM15_ACCOUNT_SECRET"]
def client(key):
    basic=base64.b64encode(("doobr:"+key).encode()).decode()
    return Account420Client(key,transport=HTTPSJSON(os.environ["RM15_ACCOUNT_URL"],authorization="Basic "+basic))
def deny(c,token):
    try:c.introspect(token,datetime.now(timezone.utc))
    except Denied:return
    raise AssertionError("inactive/foreign account or wrong client credential accepted")
c=client(secret)
token=os.environ["RM15_ACCOUNT_TOKEN"]
if os.environ["RM15_ACCOUNT_MODE"]=="active":
    result=c.introspect(token,datetime.now(timezone.utc))
    assert result["account_subject"]==os.environ["RM15_ACCOUNT_SUBJECT"]
    assert all(result[k] is False for k in ("role_authority","wallet_authority","credential_authority"))
    deny(c,os.environ["RM15_ACCOUNT_FOREIGN"])
    deny(client(os.environ["RM15_ACCOUNT_WRONG_SECRET"]),token)
else:deny(c,token)
print("RM15_ACCOUNT_"+os.environ["RM15_ACCOUNT_MODE"].upper()+"_PASS")
`
 run:=func(mode string){
  cmd:=exec.Command("python","-c",script);cmd.Dir="../.."
  cmd.Env=append(os.Environ(),"SSL_CERT_FILE="+cert,"RM15_ACCOUNT_URL="+server.URL+"/v1/sso/introspect","RM15_ACCOUNT_SECRET="+secret,"RM15_ACCOUNT_TOKEN="+own.AccessToken,"RM15_ACCOUNT_SUBJECT="+own.Session.Subject.ID,"RM15_ACCOUNT_FOREIGN="+foreign.AccessToken,"RM15_ACCOUNT_WRONG_SECRET="+otherSecret,"RM15_ACCOUNT_MODE="+mode)
  output,e:=cmd.CombinedOutput();t.Log(string(output));if e!=nil{t.Fatal(e)}
 }
 run("active")
 if e=h.sso.LogoutAll(ctx,parent.Token);e!=nil{t.Fatal(e)}
 run("revoked")
}
