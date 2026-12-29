//go:build account420_integration

package account

import (
 "context"
 "strings"
 "testing"
)
func TestDoobTubePasskeyBackedSSO(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 auth,mail,source:=ssoIntegrationAuth(t,db)
 id,e:=newID();if e!=nil{t.Fatal(e)}
 result:=freshEmail(t,auth,mail,id+"@example.org")
 reg:=result.Registration;if reg==nil{t.Fatal("passkey registration missing")}
 ch,e:=decodeToken(reg.Challenge);if e!=nil{t.Fatal(e)}
 handle,e:=decodeToken(reg.UserHandle);if e!=nil{t.Fatal(e)}
 key,cred:=testKey(t),mustRandom(t)
 if e=auth.FinishPasskeyRegistration(ctx,reg.ChallengeID,registration(t,key,ch,cred,0x4d));e!=nil{t.Fatal(e)}
 opt,e:=auth.BeginPasskeyLogin(ctx);if e!=nil{t.Fatal(e)}
 c,e:=decodeToken(opt.Challenge);if e!=nil{t.Fatal(e)}
 proof,e:=auth.FinishPasskeyLogin(ctx,opt.ChallengeID,assertion(t,key,c,cred,handle,0x0d,1,testOrigin,testRP))
 if e!=nil||proof.Method()!="passkey"{t.Fatal("passkey login failed",e)}
 grant:=mustIssueSession(t,source,proof)
 clients:=[]SSOClient{{App:"doobtube",Name:"DoobTube",RedirectURI:"https://doobtube.420integrated.org/420id-api/auth/callback",Secret:encodeBytes([]byte(strings.Repeat("x",32)))}}
 manager,e:=NewSSOManager(source,clients);if e!=nil{t.Fatal(e)}
 app,e:=manager.CheckClient("doobtube",clients[0].Secret);if e!=nil{t.Fatal(e)}
 req,verifier:=ssoUnitRequest(t,app);approved,e:=manager.Authorize(ctx,grant.Token,req,true,mustRandom(t));if e!=nil{t.Fatal(e)}
 exchange,e:=manager.Exchange(ctx,app,ssoCode(t,approved.RedirectURI),verifier,app.redirect);if e!=nil{t.Fatal(e)}
 if exchange.Session.Subject.App!="doobtube"||exchange.Session.Method!="sso"||exchange.Session.Subject.ID==grant.Session.Subject.ID{t.Fatal("wrong app identity")}
 active,e:=manager.Introspect(ctx,app,exchange.AccessToken);if e!=nil||!active.Active||active.Subject==nil||active.Subject.App!="doobtube"{t.Fatal("passkey-backed SSO not active",e)}
}
