package api
import("context";"testing";"time";mediasecurity "github.com/420integrated/420-integrated/media/security")
func TestSB07ShutterBudActorBinding(t *testing.T){
 now:=time.Now().UTC()
 subject:="12345678-1234-4234-8234-123456789abc"
 valid:=mediasecurity.SessionClaims{SessionID:"media-session",Actor:subject,Wallet:"0x1111111111111111111111111111111111111111",ChainID:420,Network:"testnet",ExpiresAt:now.Add(time.Minute),Capabilities:map[string]bool{"media.shutterbud":true,"media.upload":true,"media.retire":true}}
 m:=sessionMap{"valid":valid}
 ctx,err:=BindShutterBudActor(context.Background(),m,"valid",subject,420,"testnet","media.upload",now);if err!=nil{t.Fatal(err)}
 claims,ok:=AuthenticatedActor(ctx);if !ok||claims.Actor!=subject||claims.Wallet!=valid.Wallet||!claims.Capabilities["media.upload"]||claims.Capabilities["media.retire"]{t.Fatal("incorrect scoped claims")}
 for _,tc:=range []struct{name string;change func(*mediasecurity.SessionClaims)}{
 {"foreign subject",func(v *mediasecurity.SessionClaims){v.Actor="22345678-1234-4234-8234-123456789abc"}},
 {"expired",func(v *mediasecurity.SessionClaims){v.ExpiresAt=now}},
 {"foreign network",func(v *mediasecurity.SessionClaims){v.Network="other"}},
 {"foreign chain",func(v *mediasecurity.SessionClaims){v.ChainID=421}},
 {"zero wallet",func(v *mediasecurity.SessionClaims){v.Wallet="0x0000000000000000000000000000000000000000"}},
 {"foreign application",func(v *mediasecurity.SessionClaims){v.Capabilities=map[string]bool{"media.smoke-signals":true,"media.upload":true}}},
 {"status-only",func(v *mediasecurity.SessionClaims){v.Capabilities=map[string]bool{"media.upload":true}}},
 {"no operation",func(v *mediasecurity.SessionClaims){v.Capabilities=map[string]bool{"media.shutterbud":true}}},
 }{t.Run(tc.name,func(t *testing.T){c:=valid;tc.change(&c);if ctx,e:=BindShutterBudActor(context.Background(),sessionMap{"bad":c},"bad",subject,420,"testnet","media.upload",now);e==nil||ctx!=nil{t.Fatal("unauthorized actor accepted")}})}
 if ctx,e:=BindShutterBudActor(context.Background(),m,"revoked",subject,420,"testnet","media.upload",now);e==nil||ctx!=nil{t.Fatal("revoked token accepted")}
}
