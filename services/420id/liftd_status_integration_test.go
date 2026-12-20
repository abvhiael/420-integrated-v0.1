//go:build account420_integration

package account

import (
 "context"
 "encoding/hex"
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestLIFTDActualScopedOwnerStatus(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 store,e:=NewStore(db,[]string{"bong-goggles","liftd","doobtube"});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};a,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 id,_:=newID();email:=id+"@example.org"
 secret:=encodeBytes([]byte(strings.Repeat("l",32)))
 otherSecret:=encodeBytes([]byte(strings.Repeat("d",32)))
 clients:=[]SSOClient{
  {App:"liftd",Name:"LIFTd",RedirectURI:"https://liftd.420integrated.org/420id-api/auth/callback",Secret:secret},
  {App:"doobtube",Name:"DoobTube",RedirectURI:"https://doobtube.420integrated.org/420id-api/auth/callback",Secret:otherSecret},
 }
 h,e:=NewAcceptanceHandler(a,AcceptanceConfig{Emails:[]string{email},RateKey:mustRandom(t),SessionApp:"bong-goggles",SSOClients:clients});if e!=nil{t.Fatal(e)}
 source:=h.sessions;parent:=mustIssueSession(t,source,freshEmail(t,a,mail,email).Proof)
 client,e:=h.sso.CheckClient("liftd",secret);if e!=nil{t.Fatal(e)}
 issue:=func(c ssoClient)SSOExchange{
  req,v:=ssoUnitRequest(t,c);auth,e:=h.sso.Authorize(ctx,parent.Token,req,true,mustRandom(t));if e!=nil{t.Fatal(e)}
  out,e:=h.sso.Exchange(ctx,c,ssoCode(t,auth.RedirectURI),v,c.redirect);if e!=nil{t.Fatal(e)};return out
 }
 scoped:=issue(client)
 other,_:=h.sso.CheckClient("doobtube",otherSecret);foreign:=issue(other)
 digest:=func(token string)string{v,e:=tokenDigest(token);if e!=nil{t.Fatal(e)};return hex.EncodeToString(v)}
 call:=func(app,key,d,origin string)*httptest.ResponseRecorder{
  request:=httptest.NewRequest("POST",testOrigin+"/v1/sso/liftd-status",strings.NewReader(jsonBody(t,map[string]string{"tokenDigest":d})))
  request.RemoteAddr="127.0.0.28:12345";request.Header.Set("Content-Type","application/json");request.SetBasicAuth(app,key)
  if origin!=""{request.Header.Set("Origin",origin)}
  response:=httptest.NewRecorder();h.ServeHTTP(response,request);return response
 }
 active:=func(token string)liftdSessionStatus{
  response:=call("liftd",secret,digest(token),"")
  if response.Code!=200{t.Fatal("owner status rejected",response.Code,response.Body.String())}
  var v liftdSessionStatus;if e=json.Unmarshal(response.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v
 }
 first:=active(scoped.AccessToken)
 if !first.Active||first.App!="liftd"||first.Subject!=string(scoped.Session.Subject.ID)||first.SessionID!=scoped.Session.ID||len(first.SourceBinding)!=64||first.ExpiresAt>parent.Session.ExpiresAt.Unix(){t.Fatal("bad scoped status",first)}
 if strings.Contains(first.SourceBinding,parent.Session.ID)||first.Subject==string(parent.Session.Subject.ID){t.Fatal("source identity disclosed")}
 if active(foreign.AccessToken).Active||active(parent.Token).Active{t.Fatal("cross-app token accepted")}
 if call("doobtube",otherSecret,digest(scoped.AccessToken),"").Code!=403{t.Fatal("wrong app status admitted")}
 if call("liftd",otherSecret,digest(scoped.AccessToken),"").Code!=401{t.Fatal("wrong confidential secret accepted")}
 if call("liftd",secret,digest(scoped.AccessToken),testOrigin).Code!=403{t.Fatal("browser accepted confidential endpoint")}
 if call("liftd",secret,"not-a-digest","").Code!=400{t.Fatal("invalid digest accepted")}
 manager,e:=NewSessionManager(a,"liftd");if e!=nil{t.Fatal(e)}
 renewed,e:=manager.Renew(ctx,scoped.AccessToken);if e!=nil{t.Fatal(e)}
 if active(scoped.AccessToken).Active{t.Fatal("rotated token survived")}
 current:=active(renewed.Token)
 if !current.Active||current.SessionID!=first.SessionID||current.SourceBinding!=first.SourceBinding{t.Fatal("rotation lost session identity",current)}
 if e=h.sso.Revoke(ctx,client,renewed.Token);e!=nil{t.Fatal(e)}
 if active(renewed.Token).Active{t.Fatal("revoked token accepted")}
 next:=issue(client)
 if _,e=db.ExecContext(ctx,"UPDATE account420.sessions SET issued_at=clock_timestamp()-interval '2 days',idle_until=clock_timestamp()-interval '1 second' WHERE id=$1",parent.Session.ID);e!=nil{t.Fatal(e)}
 if active(next.AccessToken).Active{t.Fatal("expired parent accepted")}
 parent=mustIssueSession(t,source,freshEmail(t,a,mail,email).Proof)
 again:=issue(client)
 if _,e=a.store.Transition(ctx,freshEmailAccountID(t,a,mail,email),1,Suspended);e!=nil{t.Fatal(e)}
 if active(again.AccessToken).Active{t.Fatal("account revision change accepted")}
}
