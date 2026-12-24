package security

import (
 "bytes"
 "context"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
)

// HTTPSMediaSessionVerifier is a confidential, non-caching adapter for a
// deployment-approved Wallet/Identity issuer. It never issues capabilities,
// trusts a wallet-link flag, or decodes unsigned client claims. The endpoint
// and service credential are operator configuration, never request fields.
// Issuer activation still requires approval of the contract and trust origin.
type HTTPSMediaSessionVerifier struct{
 endpoint,credential,application string
 client *http.Client
}
func NewHTTPSMediaSessionVerifier(endpoint,credential string,client *http.Client)(*HTTPSMediaSessionVerifier,error){
 return newHTTPSMediaSessionVerifier(endpoint,credential,"smoke-signals",client)
}
// NewShutterBudMediaSessionVerifier never accepts SmokeSignals issuer scope.
func NewShutterBudMediaSessionVerifier(endpoint,credential string,client *http.Client)(*HTTPSMediaSessionVerifier,error){
 return newHTTPSMediaSessionVerifier(endpoint,credential,"shutterbud",client)
}
func newHTTPSMediaSessionVerifier(endpoint,credential,application string,client *http.Client)(*HTTPSMediaSessionVerifier,error){
 u,e:=url.Parse(endpoint)
 if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.Path==""||u.RawPath!=""||u.RawQuery!=""||u.ForceQuery||u.Fragment!=""||strings.TrimSpace(endpoint)!=endpoint||len(credential)<32||len(credential)>4096||strings.ContainsAny(credential," \t\r\n,"){return nil,ErrSessionRequired}
 c:=http.Client{};if client!=nil{c=*client}
 c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 if c.Timeout<=0||c.Timeout>5*time.Second{c.Timeout=5*time.Second}
 return &HTTPSMediaSessionVerifier{endpoint:endpoint,credential:credential,application:application,client:&c},nil
}
func(v *HTTPSMediaSessionVerifier)Verify(ctx context.Context,token string)(SessionClaims,error){
 var none SessionClaims
 if v==nil||v.client==nil||len(token)<1||len(token)>4096||token==v.credential||strings.ContainsAny(token," \t\r\n,"){return none,ErrSessionRequired}
 raw,e:=json.Marshal(map[string]string{"token":token,"audience":"420/service/media/v1","application":v.application});if e!=nil{return none,ErrSessionRequired}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,v.endpoint,bytes.NewReader(raw));if e!=nil{return none,ErrSessionRequired}
 req.Header.Set("Authorization","Bearer "+v.credential);req.Header.Set("Content-Type","application/json");req.Header.Set("Accept","application/json")
 res,e:=v.client.Do(req);if e!=nil{return none,ErrSessionRequired};defer res.Body.Close()
 if res.StatusCode!=200||res.TLS==nil{return none,ErrSessionRequired}
 body,e:=io.ReadAll(io.LimitReader(res.Body,16385));if e!=nil||len(body)>16384{return none,ErrSessionRequired}
 var out struct{
  Active bool `json:"active"`
  Revoked bool `json:"revoked"`
  WalletVerified bool `json:"walletVerified"`
  Audience string `json:"audience"`
  Application string `json:"application"`
  SessionID string `json:"sessionId"`
  Actor string `json:"actor"`
  Wallet string `json:"wallet"`
  ChainID uint64 `json:"chainId"`
  Network string `json:"network"`
  ExpiresAt time.Time `json:"expiresAt"`
  Capabilities []string `json:"capabilities"`
 }
 d:=json.NewDecoder(bytes.NewReader(body));d.DisallowUnknownFields()
 if d.Decode(&out)!=nil||d.Decode(new(any))!=io.EOF||!out.Active||out.Revoked||!out.WalletVerified||out.Audience!="420/service/media/v1"||out.Application!=v.application||out.SessionID==""||out.Actor==""||out.Wallet==""||out.ChainID==0||out.Network==""||!out.ExpiresAt.After(time.Now())||len(out.Capabilities)>32{return none,ErrSessionScope}
 cap:=map[string]bool{};for _,s:=range out.Capabilities{if s==""||cap[s]{return none,ErrSessionScope};cap[s]=true}
 return SessionClaims{SessionID:out.SessionID,Actor:out.Actor,Wallet:out.Wallet,ChainID:out.ChainID,Network:out.Network,ExpiresAt:out.ExpiresAt,Capabilities:cap},nil
}
var _ SessionVerifier=(*HTTPSMediaSessionVerifier)(nil)
