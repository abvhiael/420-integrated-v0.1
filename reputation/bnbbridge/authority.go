package bnbbridge

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/reputation/model"
)

// AuthorityClient connects to a separately operated authority. Credentials are
// injected per request, never accepted from the calling browser or minted by BnB.
type AuthorityClient struct {
 base string
 client *http.Client
 credential func(context.Context)(string,error)
}
func NewAuthorityClient(base string, client *http.Client, credential func(context.Context)(string,error))(*AuthorityClient,error){
 u,e:=url.Parse(base)
 if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||client==nil||credential==nil{return nil,errors.New("independent HTTPS authority required")}
 c:=*client
 c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 if c.Timeout<=0||c.Timeout>15*time.Second{c.Timeout=15*time.Second}
 return &AuthorityClient{strings.TrimRight(base,"/"),&c,credential},nil
}
func(a *AuthorityClient) call(ctx context.Context,path string, input, output any)error{
 token,e:=a.credential(ctx);if e!=nil||strings.TrimSpace(token)==""{return errors.New("authority credential unavailable")}
 body,e:=json.Marshal(input);if e!=nil{return e}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,a.base+path,bytes.NewReader(body));if e!=nil{return e}
 req.Header.Set("Authorization","Bearer "+token)
 req.Header.Set("Content-Type","application/json")
 res,e:=a.client.Do(req);if e!=nil{return e};defer res.Body.Close()
 if res.StatusCode!=http.StatusOK{return errors.New("independent authority unavailable or denied")}
 data,e:=io.ReadAll(io.LimitReader(res.Body,65537));if e!=nil||len(data)>65536{return errors.New("authority response exceeds bound")}
 return json.Unmarshal(data,output)
}
type IdentityAdapter struct{Authority *AuthorityClient}
func(a IdentityAdapter) ValidateSubject(ctx context.Context,s model.SubjectRef)error{
 if a.Authority==nil{return errors.New("identity unavailable")}
 if e:=s.Validate();e!=nil{return e}
 var out struct{Subject model.SubjectRef; Active bool; Verified bool}
 if e:=a.Authority.call(ctx,"/v1/internal/reputation/subject",s,&out);e!=nil{return e}
 if out.Subject!=s||!out.Active||!out.Verified{return errors.New("identity binding denied")}
 return nil
}
type TrustAdapter struct{Authority *AuthorityClient}
func(a TrustAdapter) ReadMetric(ctx context.Context,s model.SubjectRef,id string)(model.TrustMetricRef,error){
 var out struct{Subject model.SubjectRef; Metric model.TrustMetricRef}
 if a.Authority==nil{return out.Metric,errors.New("trust unavailable")}
 if e:=a.Authority.call(ctx,"/v1/internal/reputation/metric",map[string]any{"subject":s,"metricId":id},&out);e!=nil{return model.TrustMetricRef{},e}
 if out.Subject!=s||out.Metric.MetricID!=id||!out.Metric.Active{return model.TrustMetricRef{},errors.New("trust binding denied")}
 return out.Metric,out.Metric.Validate()
}
type RemoteProofs struct{Authority *AuthorityClient}
func(a RemoteProofs) proof(ctx context.Context,purpose string,claims any)(string,error){
 if a.Authority==nil{return "",errors.New("reputation signing authority unavailable")}
 var out struct{Token string; Purpose string}
 if e:=a.Authority.call(ctx,"/v1/internal/reputation/proof",map[string]any{"purpose":purpose,"claims":claims},&out);e!=nil{return "",e}
 if out.Purpose!=purpose||out.Token==""{return "",errors.New("proof binding denied")}
 return out.Token,nil
}
func(a RemoteProofs) StayProof(ctx context.Context,id string)(string,error){return a.proof(ctx,"stay-evidence-read",map[string]string{"reservation_id":id})}
func(a RemoteProofs) SnapshotProof(ctx context.Context,id string)(string,error){return a.proof(ctx,"review-snapshot-read",map[string]string{"review_id":id})}
func(a RemoteProofs) ReceiptProof(ctx context.Context,r Receipt)(string,error){return a.proof(ctx,"review-export-receipt",map[string]any{"review_id":r.ReviewID,"revision":r.Revision,"external_reference":r.ExternalReference,"canonical_receipt_recovery":true})}


// Independent policy checks use the same authenticated Identity authority;
// an unavailable or ambiguous response never grants moderation or delegation.
type PolicyAdapter struct{Authority *AuthorityClient}
func(a PolicyAdapter) decision(ctx context.Context,path string,input any)(bool,error){
 if a.Authority==nil{return false,errors.New("identity policy unavailable")}
 var out struct{Allowed *bool}
 if e:=a.Authority.call(ctx,path,input,&out);e!=nil{return false,e}
 if out.Allowed==nil{return false,errors.New("missing policy decision")}
 return *out.Allowed,nil
}
func(a PolicyAdapter) CanActFor(ctx context.Context,actor,subject model.SubjectRef)(bool,error){
 return a.decision(ctx,"/v1/internal/reputation/delegation",map[string]any{"actor":actor,"subject":subject})
}
func(a PolicyAdapter) CanModerate(ctx context.Context,actor model.SubjectRef,domain model.Domain)(bool,error){
 return a.decision(ctx,"/v1/internal/reputation/moderator",map[string]any{"actor":actor,"domain":domain})
}
func(a PolicyAdapter) HasConflict(ctx context.Context,actor,subject model.SubjectRef,domain model.Domain)(bool,error){
 return a.decision(ctx,"/v1/internal/reputation/conflict",map[string]any{"actor":actor,"subject":subject,"domain":domain})
}
