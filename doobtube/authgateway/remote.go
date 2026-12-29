package authgateway
import(
 "bytes"
 "context"
 "crypto/subtle"
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "time"
 mediasecurity "github.com/420integrated/420-integrated/media/security"
)
// Mount only on an isolated owner-to-owner TLS listener.
func(g *Gateway) IntrospectionHandler(secret []byte)(http.Handler,error){
 if len(secret)!=32||subtle.ConstantTimeCompare(secret,g.key)==1{return nil,errors.New("independent introspection secret required")}
 auth:="Bearer "+base64.RawURLEncoding.EncodeToString(secret)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.TLS==nil||r.Method!="POST"||r.URL.Path!="/v1/session/introspect"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte(auth))!=1{fail(w,403);return}
  var q struct{Token string}
  if decodeBody(r,&q)!=nil{fail(w,400);return}
  claims,e:=g.Verify(r.Context(),q.Token);if e!=nil{fail(w,401);return}
  reply(w,200,claims)
 }),nil
}
type RemoteVerifier struct{endpoint,authorization string;client *http.Client}
func NewRemoteVerifier(endpoint string,secret []byte,client *http.Client)(*RemoteVerifier,error){
 u,e:=url.Parse(endpoint)
 if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.Path!="/v1/session/introspect"||u.RawQuery!=""||u.Fragment!=""||len(secret)!=32{return nil,errors.New("invalid introspection configuration")}
 if client==nil{client=&http.Client{Timeout:5*time.Second,Transport:&http.Transport{Proxy:nil,TLSHandshakeTimeout:3*time.Second,ResponseHeaderTimeout:4*time.Second,MaxConnsPerHost:8}}}
 clone:=*client;clone.CheckRedirect=func(*http.Request,[]*http.Request)error{return errors.New("redirect denied")};clone.Timeout=5*time.Second
 return &RemoteVerifier{endpoint,"Bearer "+base64.RawURLEncoding.EncodeToString(secret),&clone},nil
}
func(v *RemoteVerifier)Verify(ctx context.Context,token string)(mediasecurity.SessionClaims,error){
 var claims mediasecurity.SessionClaims
 if !tokenPattern.MatchString(token){return claims,mediasecurity.ErrSessionRequired}
 body,_:=json.Marshal(map[string]string{"Token":token})
 r,e:=http.NewRequestWithContext(ctx,"POST",v.endpoint,bytes.NewReader(body));if e!=nil{return claims,mediasecurity.ErrSessionRequired}
 r.Header.Set("Authorization",v.authorization);r.Header.Set("Content-Type","application/json")
 res,e:=v.client.Do(r);if e!=nil{return claims,mediasecurity.ErrSessionRequired};defer res.Body.Close()
 if res.StatusCode!=200||res.Header.Get("Content-Type")!="application/json"{return claims,mediasecurity.ErrSessionRequired}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,16385));if e!=nil||len(raw)>16384{return claims,mediasecurity.ErrSessionRequired}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if d.Decode(&claims)!=nil||d.Decode(new(any))!=io.EOF||claims.Wallet!=claims.Actor||!addressPattern.MatchString(claims.Wallet)||!claims.ExpiresAt.After(time.Now()){return mediasecurity.SessionClaims{},mediasecurity.ErrSessionRequired}
 return claims,nil
}
