package api

import (
 "context"
 "regexp"
 "strings"
 "time"
 mediasecurity "github.com/420integrated/420-integrated/media/security"
)
var smokeSignalsSubject=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
var mediaWallet=regexp.MustCompile("^0x[0-9a-f]{40}$")

// BindSmokeSignalsActor binds a separately verified Media authorization to a
// current private 420ID app subject. The issuer must explicitly scope the
// actor to this subject. Wallet-link status alone grants no entitlement.
func BindSmokeSignalsActor(ctx context.Context,verifier mediasecurity.SessionVerifier,token,subject string,chain uint64,network,capability string,now time.Time)(context.Context,error){
 if !smokeSignalsSubject.MatchString(subject)||chain==0||strings.TrimSpace(network)!=network||network==""||now.IsZero(){return nil,mediasecurity.ErrSessionScope}
 switch capability{case "media.upload","media.read","media.retire":default:return nil,mediasecurity.ErrSessionScope}
 claims,err:=mediasecurity.RequireSession(ctx,verifier,token,chain,network,capability,now);if err!=nil{return nil,err}
 wallet:=strings.ToLower(claims.Wallet)
 if claims.Actor!=subject||!claims.Capabilities["media.smoke-signals"]||!mediaWallet.MatchString(wallet)||wallet=="0x"+strings.Repeat("0",40){return nil,mediasecurity.ErrSessionScope}
 claims.Wallet=wallet
 claims.Capabilities=map[string]bool{capability:true,"media.smoke-signals":true}
 return context.WithValue(ctx,actorContextKey{},claims),nil
}
