package api
import("context";"strings";"time";mediasecurity "github.com/420integrated/420-integrated/media/security")
// BindShutterBudActor requires an independent current Media grant for the exact
// ShutterBud subject, network and operation. Existing SmokeSignals grants are not transferable.
func BindShutterBudActor(ctx context.Context,verifier mediasecurity.SessionVerifier,token,subject string,chain uint64,network,capability string,now time.Time)(context.Context,error){
 if !smokeSignalsSubject.MatchString(subject)||chain==0||strings.TrimSpace(network)!=network||network==""||now.IsZero(){return nil,mediasecurity.ErrSessionScope}
 switch capability{case "media.upload","media.read","media.retire":default:return nil,mediasecurity.ErrSessionScope}
 claims,err:=mediasecurity.RequireSession(ctx,verifier,token,chain,network,capability,now);if err!=nil{return nil,err}
 wallet:=strings.ToLower(claims.Wallet)
 if claims.Actor!=subject||!claims.Capabilities["media.shutterbud"]||!mediaWallet.MatchString(wallet)||wallet=="0x"+strings.Repeat("0",40){return nil,mediasecurity.ErrSessionScope}
 claims.Wallet=wallet
 claims.Capabilities=map[string]bool{capability:true,"media.shutterbud":true}
 return context.WithValue(ctx,actorContextKey{},claims),nil
}
