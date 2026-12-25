package shutterbud
import(
 "bytes"
 "context"
 "encoding/base64"
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "time"
)
type WalletBindingClient struct{Origin,Credential string;HTTP *http.Client `json:"-"`}
func(c WalletBindingClient) valid()bool{
 raw,e:=base64.RawURLEncoding.Strict().DecodeString(c.Credential)
 return e==nil&&len(raw)==32&&ecosystemOrigin(c.Origin)
}
func(c WalletBindingClient) Resolve(ctx context.Context,subject,chainID string)(string,string,error){
 if !c.valid()||!subjectRE.MatchString(subject)||!rewardQuantity.MatchString(chainID){return "","",ErrInvalid}
 chain:=rewardUint(chainID);if !chain.IsInt64()||chain.Sign()<1{return "","",ErrInvalid}
 body,_:=json.Marshal(map[string]any{"Subject":subject,"ChainID":chain.Int64()})
 req,e:=http.NewRequestWithContext(ctx,"POST",c.Origin+"/v1/sso/shutterbud-wallet-binding",bytes.NewReader(body));if e!=nil{return "","",e}
 req.SetBasicAuth(AppID,c.Credential);req.Header.Set("Content-Type","application/json")
 var cl http.Client;if c.HTTP!=nil{cl=*c.HTTP};cl.Jar=nil;cl.Timeout=5*time.Second;cl.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 res,e:=cl.Do(req);if e!=nil{return "","",e};defer res.Body.Close()
 if res.StatusCode!=200||res.TLS==nil{return "","",errDenied}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,8193));if e!=nil||len(raw)>8192{return "","",ErrInvalid}
 var v struct{Schema,Subject,Wallet,AttentionSubject string;ChainID int64}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if d.Decode(&v)!=nil||d.Decode(new(any))!=io.EOF||v.Schema!="shutterbud-wallet-binding/v1"||v.Subject!=subject||v.ChainID!=chain.Int64()||!rewardAddress.MatchString(v.Wallet)||v.Wallet=="0x"+strings.Repeat("0",40)||!rewardHash.MatchString(v.AttentionSubject){return "","",ErrInvalid}
 return v.Wallet,v.AttentionSubject,nil
}
