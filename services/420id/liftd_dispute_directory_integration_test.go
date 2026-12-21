//go:build account420_integration

package account

import (
 "context"
 "net/http/httptest"
 "strings"
 "testing"
 "fmt"
)

func TestLiftdDisputeDirectory(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 store,e:=NewStore(db,[]string{"liftd","bong-goggles"});if e!=nil{t.Fatal(e)}
 a,e:=store.Provision(ctx);if e!=nil{t.Fatal(e)}
 subject,e:=store.Enroll(ctx,a.ID,"liftd");if e!=nil{t.Fatal(e)}
 foreign,e:=store.Enroll(ctx,a.ID,"bong-goggles");if e!=nil{t.Fatal(e)}
 wallet:="0x"+strings.Repeat("7",40);profile:="0x"+strings.Repeat("8",64);link,_:=newID()
 if _,e=db.ExecContext(ctx,"INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES($1,$2,420,$3,'contract')",link,a.ID,wallet);e!=nil{t.Fatal(e)}
 if _,e=db.ExecContext(ctx,"INSERT INTO account420.identity_names_preferences(account_id,chain_id,wallet_address,identity_profile_id) VALUES($1,420,$2,$3)",a.ID,wallet,profile);e!=nil{t.Fatal(e)}
 f:=&identityNamesFixture{}
 rep,arb:=strings.Repeat("r",43),strings.Repeat("a",43)
 dir,e:=NewLiftdDisputeDirectory(db,f,420,rep,arb);if e!=nil{t.Fatal(e)}
 request:=func(path,cred,sub string,chain bool,origin string)(int,string){
  body:=fmt.Sprintf("{\"app\":\"liftd\",\"subject\":\"%s\"}",sub)
  if chain{body=fmt.Sprintf("{\"app\":\"liftd\",\"subject\":\"%s\",\"chainId\":420,\"nonce\":\"%s\"}",sub,strings.Repeat("n",32))}
  r:=httptest.NewRequest("POST",path,strings.NewReader(body));r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+cred);if origin!=""{r.Header.Set("Origin",origin)}
  w:=httptest.NewRecorder();dir.ServeHTTP(w,r);return w.Code,w.Body.String()
 }
 p,w:="/v1/internal/reputation/liftd-profile","/v1/internal/arbitration/liftd-wallet"
 if code,body:=request(p,rep,subject.ID,false,"");code!=200||!strings.Contains(body,profile)||strings.Contains(body,string(a.ID)){t.Fatal(code,body)}
 if code,body:=request(w,arb,subject.ID,true,"");code!=200||!strings.Contains(body,wallet)||strings.Contains(body,string(a.ID)){t.Fatal(code,body)}
 if code,_:=request(p,arb,subject.ID,false,"");code!=403{t.Fatal("credential substitution",code)}
 if code,_:=request(w,arb,foreign.ID,true,"");code!=403{t.Fatal("cross-app subject",code)}
 if code,_:=request(p,rep,subject.ID,false,"https://untrusted.invalid");code!=403{t.Fatal("browser request",code)}
 f.mu.Lock();f.stale=true;f.mu.Unlock()
 if code,_:=request(p,rep,subject.ID,false,"");code!=403{t.Fatal("stale profile",code)}
 f.mu.Lock();f.stale=false;f.mu.Unlock()
 if _,e=db.ExecContext(ctx,"UPDATE account420.wallet_links SET unlinked_at=clock_timestamp() WHERE id=$1",link);e!=nil{t.Fatal(e)}
 if code,_:=request(w,arb,subject.ID,true,"");code!=403{t.Fatal("unlinked wallet",code)}
 if code,_:=request(p,rep,subject.ID,false,"");code!=403{t.Fatal("unlinked profile",code)}
}
