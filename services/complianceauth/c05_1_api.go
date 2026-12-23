package complianceauth

import (
 "context"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "time"
 "strconv"
 "strings"
)

const ComplianceAPIVersion = "v1"
const maxC051Body = 16 << 10
const maxC051Page = 50

type C051DecisionRequest struct {
 TenantID string `json:"tenant_id"`
 OperationRef string `json:"operation_ref"`
 Stage string `json:"stage"`
 Action string `json:"action"`
 PolicyDigest string `json:"policy_digest"`
 FactsDigest string `json:"facts_digest"`
}
type C051Decision struct {
 ExecutionAuthorized bool `json:"execution_authorized"` // unsigned assessment never authorizes execution
 Outcome string `json:"outcome"`
 Reason string `json:"reason"`
 PolicyDigest string `json:"policy_digest,omitempty"`
}
type C051Guidance struct {
 Region string `json:"region"`
 Message string `json:"message"`
 PolicyDigest string `json:"policy_digest,omitempty"`
 CoverageStatus string `json:"coverage_status,omitempty"`
 PolicyVersion string `json:"policy_version,omitempty"`
 EffectiveUntil *time.Time `json:"effective_until,omitempty"`
}
type C051PolicyStatus struct {
 Scope string `json:"scope"`
 Status string `json:"status"`
 PolicyDigest string `json:"policy_digest,omitempty"`
}
type C051ListPage[T any] struct {
 Items []T `json:"items"`
 NextOffset int `json:"next_offset,omitempty"`
}
type C051Backend interface {
 Evaluate(context.Context,C051DecisionRequest)(C051Decision,error)
 Guidance(context.Context,string,int,int)(C051ListPage[C051Guidance],error)
 PolicyStatuses(context.Context,string,int,int)(C051ListPage[C051PolicyStatus],error)
}
type C051Authenticator interface { AuthorizeEvaluation(context.Context,string,string)(context.Context,error) }
type C076ServingGate interface { CanServe(context.Context,string,uint64)(bool,error) }
type C051API struct{ Backend C051Backend; Auth C051Authenticator; RecoveryGate C076ServingGate; RecoveryScope string; RecoveryGeneration uint64; DOOBr *RM06API; DOOBrRegional *RM08API; Discovery *R10DiscoveryAPI }
func c051JSON(w http.ResponseWriter,code int,v any) {
 w.Header().Set("Content-Type","application/json")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 raw,e:=json.Marshal(v);if e!=nil||len(raw)>=maxC051Body{code=503;raw=[]byte(`{"error":"request_unavailable"}`)}
 w.WriteHeader(code)
 _,_=w.Write(append(raw,'\n'))
}
func c051Fail(w http.ResponseWriter,code int){c051JSON(w,code,map[string]string{"error":"request_unavailable"})}
func c051Page(r *http.Request)(int,int,bool){
 q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil{return 0,0,false}
 for name,values:=range q {if len(values)!=1{return 0,0,false};if name!="limit"&&name!="offset"&&name!="region"&&name!="scope"{return 0,0,false}}
 limit,offset:=20,0
 if xs,ok:=q["limit"];ok {if len(xs)!=1{return 0,0,false};i,e:=strconv.Atoi(xs[0]);if e!=nil||i<1||i>maxC051Page{return 0,0,false};limit=i}
 if xs,ok:=q["offset"];ok {if len(xs)!=1{return 0,0,false};i,e:=strconv.Atoi(xs[0]);if e!=nil||i<0||i>100000{return 0,0,false};offset=i}
 return limit,offset,true
}
func c051Scope(s string)bool {
 if len(s)==0||len(s)>128||s!=strings.TrimSpace(s){return false}
 for _,r:=range s {if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='-'||r=='_'||r=='/'||r=='.'){return false}}
 return true
}
func (api C051API) ServeHTTP(w http.ResponseWriter,r *http.Request){
 if r!=nil{ctx,cancel:=context.WithTimeout(r.Context(),10*time.Second);defer cancel();r=r.WithContext(ctx)}
 if r!=nil&&r.URL.Path=="/api/v1/consumer-discovery"{
  if api.Discovery==nil{c051Fail(w,503);return}
  api.Discovery.serve(w,r,api.Auth,api.RecoveryGate,api.RecoveryScope,api.RecoveryGeneration);return
 }
 if r!=nil&&r.URL.Path=="/api/v1/doobr/regional-approval"{
  if api.DOOBrRegional==nil{c051Fail(w,503);return}
  api.DOOBrRegional.serve(w,r,api.Auth,api.RecoveryGate,api.RecoveryScope,api.RecoveryGeneration);return
 }
 if r!=nil&&r.URL.Path=="/api/v1/doobr/decision"{
  if api.DOOBr==nil{c051Fail(w,503);return}
  api.DOOBr.serve(w,r,api.Auth,api.RecoveryGate,api.RecoveryScope,api.RecoveryGeneration);return
 }
 if api.Backend==nil||r==nil {c051Fail(w,http.StatusServiceUnavailable);return}
 if r.Header.Get("Accept")!=""&&!strings.Contains(r.Header.Get("Accept"),"application/json")&&!strings.Contains(r.Header.Get("Accept"),"*/*"){c051Fail(w,http.StatusNotAcceptable);return}
 switch r.URL.Path {
 case "/api/v1/evaluate":
  if r.Method!=http.MethodPost {w.Header().Set("Allow","POST");c051Fail(w,http.StatusMethodNotAllowed);return}
  if !r06Gate(r.Context(),api.RecoveryGate,api.RecoveryScope,api.RecoveryGeneration)||api.Auth==nil {c051Fail(w,503);return}
  if r.URL.RawQuery!=""{c051Fail(w,400);return}
  auth,ok:=r06Bearer(r);if !ok{c051Fail(w,401);return}
  if ct:=r.Header.Get("Content-Type");ct!="application/json" {c051Fail(w,http.StatusUnsupportedMediaType);return}
  raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxC051Body))
  var request C051DecisionRequest
  if e!=nil||r06JSON(raw,&request,true)!=nil {c051Fail(w,http.StatusBadRequest);return}
  if !c051Scope(request.TenantID)||!c051Scope(request.OperationRef)||!c051Scope(request.Stage)||!c051Scope(request.Action)||!digestValid(request.PolicyDigest)||!digestValid(request.FactsDigest) {c051Fail(w,http.StatusBadRequest);return}
  ctx,e:=r06Authorize(r.Context(),api.Auth,auth,R06ServiceScope{request.TenantID,"420compliance-evaluate","evaluate",r05GenericBinding(request)})
  if e!=nil||ctx==nil||ctx.Err()!=nil {c051Fail(w,http.StatusForbidden);return}
  if !r06Gate(ctx,api.RecoveryGate,api.RecoveryScope,api.RecoveryGeneration){c051Fail(w,503);return}
  result,e:=api.Backend.Evaluate(ctx,request)
  if e!=nil||!r06DecisionValid(result,request.PolicyDigest) {c051Fail(w,http.StatusServiceUnavailable);return}
  if !r06Recheck(ctx)||!r06Gate(ctx,api.RecoveryGate,api.RecoveryScope,api.RecoveryGeneration)||!r06GrantCurrent(ctx){c051Fail(w,503);return}
  c051JSON(w,http.StatusOK,result)
 case "/api/v1/guidance","/api/v1/policies/status":
  if r.Method!=http.MethodGet {w.Header().Set("Allow","GET");c051Fail(w,http.StatusMethodNotAllowed);return}
  limit,offset,ok:=c051Page(r);if !ok {c051Fail(w,http.StatusBadRequest);return}
  if r.URL.Path=="/api/v1/guidance" {
   if _,present:=r.URL.Query()["scope"];present {c051Fail(w,http.StatusBadRequest);return}
   region:=r.URL.Query().Get("region")
   if !c051Scope(region) {c051Fail(w,http.StatusBadRequest);return}
   page,e:=api.Backend.Guidance(r.Context(),region,limit,offset)
   if e!=nil||!r06GuidanceValid(page,region,limit,offset) {c051Fail(w,http.StatusServiceUnavailable);return}
   c051JSON(w,http.StatusOK,page)
  }else{
   if _,present:=r.URL.Query()["region"];present {c051Fail(w,http.StatusBadRequest);return}
   scope:=r.URL.Query().Get("scope")
   if !c051Scope(scope) {c051Fail(w,http.StatusBadRequest);return}
   page,e:=api.Backend.PolicyStatuses(r.Context(),scope,limit,offset)
   if e!=nil||!r06StatusValid(page,scope,limit,offset) {c051Fail(w,http.StatusServiceUnavailable);return}
   c051JSON(w,http.StatusOK,page)
  }
 default:c051Fail(w,http.StatusNotFound)
 }
}

// C051Client is informational; Evaluate never issues a signed receipt.
type C051Client struct { BaseURL,ApprovedOrigin,Audience string; HTTP *http.Client; Credentials R06CredentialProvider; Token string /* deprecated: rejected */ }
func(c C051Client) GetGuidance(ctx context.Context,region string)([]C051Guidance,error){
 if !c051Scope(region){return nil,ErrUnavailable};var page C051ListPage[C051Guidance]
 if c.exchange(ctx,http.MethodGet,"/api/v1/guidance?region="+url.QueryEscape(region),nil,nil,&page)!=nil||!r06GuidanceValid(page,region,20,0){return nil,ErrUnavailable};return page.Items,nil
}
func(c C051Client) Evaluate(ctx context.Context,request C051DecisionRequest)(C051Decision,error){
 var result C051Decision
 if !c051Scope(request.TenantID)||!c051Scope(request.OperationRef)||!c051Scope(request.Stage)||!c051Scope(request.Action)||!digestValid(request.PolicyDigest)||!digestValid(request.FactsDigest){return result,ErrUnauthorized}
 raw,e:=json.Marshal(request);if e!=nil{return result,e}
 e=c.exchange(ctx,http.MethodPost,"/api/v1/evaluate",raw,&R06CredentialRequest{Tenant:request.TenantID,Operation:request.OperationRef,Stage:request.Stage,Action:request.Action},&result)
 if e!=nil||!r06DecisionValid(result,request.PolicyDigest){return C051Decision{},ErrUnavailable};return result,nil
}
func(c C051Client) PolicyStatus(ctx context.Context,scope string)([]C051PolicyStatus,error){
 if !c051Scope(scope){return nil,ErrUnavailable};var page C051ListPage[C051PolicyStatus]
 if c.exchange(ctx,http.MethodGet,"/api/v1/policies/status?scope="+url.QueryEscape(scope),nil,nil,&page)!=nil||!r06StatusValid(page,scope,20,0){return nil,ErrUnavailable};return page.Items,nil
}
