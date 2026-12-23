package complianceauth

import (
 "bytes"
 "context"
 "crypto/tls"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "reflect"
 "strings"
 "time"
 "unicode/utf8"
)

// Strict JSON on security-sensitive wire boundaries. Go's ordinary decoder
// accepts case-insensitive field aliases and null scalars. Check the actual
// schema before decoding, in addition to the duplicate/trailing/depth guard.
func r06JSON(raw []byte,dst any,required bool)error{
 if c064JSON(raw,dst)!=nil||!r06ExactShape(raw,dst,required){return ErrUnauthorized};return nil
}
func r06ExactShape(raw []byte,dst any,required bool)bool{
 if len(raw)==0||!utf8.Valid(raw)||bytes.Equal(bytes.TrimSpace(raw),[]byte("null")){return false};t:=reflect.TypeOf(dst);return t!=nil&&t.Kind()==reflect.Pointer&&r06Shape(raw,t.Elem(),required,0)
}
var r06Unmarshaler=reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()
func r06Fields(t reflect.Type)map[string]reflect.StructField{
 out:=map[string]reflect.StructField{}
 for i:=0;i<t.NumField();i++{f:=t.Field(i);if f.PkgPath!=""{continue};tag:=strings.Split(f.Tag.Get("json"),",")[0];if tag=="-"{continue}
  ft:=f.Type;for ft.Kind()==reflect.Pointer{ft=ft.Elem()}
  if f.Anonymous&&tag==""&&ft.Kind()==reflect.Struct{for k,v:=range r06Fields(ft){out[k]=v};continue}
  if tag==""{tag=f.Name};out[tag]=f
 };return out
}
func r06Shape(raw []byte,t reflect.Type,required bool,depth int)bool{
 if depth>32{return false}
 raw=bytes.TrimSpace(raw)
 if bytes.Equal(raw,[]byte("null")){return t.Kind()==reflect.Pointer||t.Kind()==reflect.Map||t.Kind()==reflect.Slice||t.Kind()==reflect.Interface}
 for t.Kind()==reflect.Pointer{t=t.Elem()}
 if reflect.PointerTo(t).Implements(r06Unmarshaler){return true}
 switch t.Kind(){
 case reflect.Struct:
  var m map[string]json.RawMessage;if json.Unmarshal(raw,&m)!=nil||m==nil{return false}
  fields:=r06Fields(t)
  for k,v:=range m{f,ok:=fields[k];if !ok||!r06Shape(v,f.Type,required,depth+1){return false}}
  if required{for k,f:=range fields{if strings.Contains(f.Tag.Get("json"),",omitempty"){continue};_,ok:=m[k];if !ok{return false}}}
 case reflect.Map:
  var m map[string]json.RawMessage;if json.Unmarshal(raw,&m)!=nil||m==nil{return false};for _,v:=range m{if !r06Shape(v,t.Elem(),required,depth+1){return false}}
 case reflect.Slice,reflect.Array:
  if t.Elem().Kind()==reflect.Uint8{return true}
  var a []json.RawMessage;if json.Unmarshal(raw,&a)!=nil||a==nil{return false};for _,v:=range a{if !r06Shape(v,t.Elem(),required,depth+1){return false}}
 };return true
}
func r06Bearer(r *http.Request)(string,bool){
 v:=r.Header.Values("Authorization");if len(v)!=1||!strings.HasPrefix(v[0],"Bearer "){return "",false};s:=v[0][7:];if len(s)==0||len(s)>4096{return "",false}
 for _,b:=range []byte(s){if b<33||b>126{return "",false}};return s,true
}
func r06Gate(ctx context.Context,g C076ServingGate,scope string,generation uint64)bool{
 if ctx==nil||ctx.Err()!=nil||g==nil||!c051Scope(scope)||generation==0{return false};ok,e:=g.CanServe(ctx,scope,generation);return e==nil&&ok&&ctx.Err()==nil
}
func r06DecisionValid(v C051Decision,p string)bool{
 return !v.ExecutionAuthorized&&(v.Outcome=="DENY"||v.Outcome=="REVIEW_REQUIRED"||v.Outcome=="ALLOW")&&len(v.Reason)>0&&len(v.Reason)<=512&&(v.PolicyDigest==""||v.PolicyDigest==p)&& (v.Outcome!="ALLOW"||v.PolicyDigest==p)
}
func r06PageValid[T any](p C051ListPage[T],limit,offset int)bool{return p.Items!=nil&&len(p.Items)<=limit&&(p.NextOffset==0||p.NextOffset>offset&&p.NextOffset<=100000)}
func r06GuidanceValid(p C051ListPage[C051Guidance],region string,limit,offset int)bool{
 if !r06PageValid(p,limit,offset){return false};for _,v:=range p.Items{if v.Region!=region||len(v.Message)==0||len(v.Message)>2048||(v.PolicyDigest!=""&&!digestValid(v.PolicyDigest)){return false}};return true
}
func r06StatusValid(p C051ListPage[C051PolicyStatus],scope string,limit,offset int)bool{
 if !r06PageValid(p,limit,offset){return false};for _,v:=range p.Items{if v.Scope!=scope||!c051Scope(v.Status)||(v.PolicyDigest!=""&&!digestValid(v.PolicyDigest)){return false}};return true
}
// Credential providers receive the exact approved destination and requested
// scope, not an unscoped cached token. The issuing authority must enforce it.
type R06CredentialRequest struct{Origin,Audience,Tenant,Operation,Stage,Action string}
type R06CredentialProvider interface{Credential(context.Context,R06CredentialRequest)(string,error)}
func r06Origin(raw string)bool{
 u,e:=url.Parse(raw);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.Path==""&&u.RawPath==""&&u.RawQuery==""&&!u.ForceQuery&&u.Fragment==""&&u.Opaque==""&&!strings.ContainsAny(raw,"\\ \r\n")
}
func(c C051Client)exchange(ctx context.Context,method,path string,body []byte,scope *R06CredentialRequest,out any)error{
 if ctx==nil||ctx.Err()!=nil||c.HTTP==nil||!r06Origin(c.BaseURL)||c.BaseURL!=c.ApprovedOrigin||c.Token!=""{return ErrUnavailable}
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 req,e:=http.NewRequestWithContext(ctx,method,c.BaseURL+path,bytes.NewReader(body));if e!=nil{return ErrUnavailable}
 req.Header.Set("Accept","application/json");req.Header.Set("Accept-Encoding","identity")
 if scope!=nil{
  if c.Credentials==nil||!c051Scope(c.Audience){return ErrUnauthorized};scope.Origin=c.ApprovedOrigin;scope.Audience=c.Audience
  tok,e:=c.Credentials.Credential(ctx,*scope);if e!=nil||!c073Token([]byte(tok))||ctx.Err()!=nil{return ErrUnauthorized}
  req.Header.Set("Authorization","Bearer "+tok);req.Header.Set("Content-Type","application/json")
 }
 // The transport is caller-provisioned with trusted roots; reject arbitrary
 // RoundTrippers, proxy forwarding, TLS verification bypass and custom dials.
 original:=c.HTTP.Transport;if original==nil{original=http.DefaultTransport}
 transport,ok:=original.(*http.Transport);if !ok||transport.DialTLS!=nil||transport.DialTLSContext!=nil{return ErrUnavailable}
 tr:=transport.Clone();defer tr.CloseIdleConnections();tr.Proxy=nil;tr.DisableCompression=true;tr.MaxResponseHeaderBytes=32<<10
 if tr.TLSClientConfig==nil{tr.TLSClientConfig=&tls.Config{MinVersion:tls.VersionTLS12}}else if tr.TLSClientConfig.InsecureSkipVerify||tr.TLSClientConfig.ServerName!=""{return ErrUnavailable}
 if tr.TLSClientConfig.MinVersion<tls.VersionTLS12{tr.TLSClientConfig.MinVersion=tls.VersionTLS12}
 client:=*c.HTTP;client.Transport=tr;client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse};client.Jar=nil
 if client.Timeout<=0||client.Timeout>5*time.Second{client.Timeout=5*time.Second}
 resp,e:=client.Do(req);if e!=nil{return ErrUnavailable};defer resp.Body.Close()
 if resp.StatusCode!=200||resp.Header.Get("Content-Type")!="application/json"||resp.Header.Get("Content-Encoding")!=""{return ErrUnavailable}
 raw,e:=io.ReadAll(io.LimitReader(resp.Body,maxC051Body+1));if e!=nil||len(raw)>maxC051Body||ctx.Err()!=nil||r06JSON(raw,out,true)!=nil{return ErrUnavailable};return nil
}

type R06ServiceScope struct{Tenant,Audience,Route,Binding string}
type R06ServiceIdentity struct{ServiceID string; Scope R06ServiceScope; ExpiresAt time.Time}
type R06ServiceAuthorizer interface{AuthorizeService(context.Context,string,R06ServiceScope)(context.Context,R06ServiceIdentity,error)}
type r06IdentityKey struct{}
type r06IdentityState struct{identity R06ServiceIdentity; recheck func(context.Context)bool}
func r06IdentityValid(v R06ServiceIdentity,s R06ServiceScope,now time.Time)bool{
 return c051Scope(v.ServiceID)&&v.Scope==s&&!now.IsZero()&&now.Before(v.ExpiresAt)&&!v.ExpiresAt.After(now.Add(5*time.Minute))
}
func r06Authorize(ctx context.Context,a C051Authenticator,token string,s R06ServiceScope)(context.Context,error){
 auth,ok:=a.(R06ServiceAuthorizer);if !ok||ctx==nil||ctx.Err()!=nil||!c051Scope(s.Tenant)||!c051Scope(s.Audience)||!c051Scope(s.Route)||!digestValid(s.Binding){return nil,ErrUnauthorized}
 current,id,e:=auth.AuthorizeService(ctx,token,s);if e!=nil||current==nil||current.Err()!=nil||!r06IdentityValid(id,s,time.Now().UTC()){return nil,ErrUnauthorized}
 guard:=r06IdentityState{identity:id,recheck:func(c context.Context)bool{
  if c.Err()!=nil||!time.Now().Before(id.ExpiresAt){return false};_,again,e:=auth.AuthorizeService(c,token,s);now:=time.Now().UTC()
  return e==nil&&r06IdentityValid(again,s,now)&&again.ServiceID==id.ServiceID&&now.Before(id.ExpiresAt)&&c.Err()==nil
 }}
 return context.WithValue(current,r06IdentityKey{},guard),nil
}
func r06Recheck(ctx context.Context)bool{
 if ctx==nil||ctx.Err()!=nil{return false};v,ok:=ctx.Value(r06IdentityKey{}).(r06IdentityState);return !ok||v.recheck(ctx)
}
func r06GrantExpiry(ctx context.Context)time.Time{v,_:=ctx.Value(r06IdentityKey{}).(r06IdentityState);return v.identity.ExpiresAt}
type r06ServingKey struct{}
type r06ServingState struct{gate C076ServingGate;scope string;generation uint64}
func r06WithServing(ctx context.Context,g C076ServingGate,s string,n uint64)context.Context{return context.WithValue(ctx,r06ServingKey{},r06ServingState{g,s,n})}
func r06Serving(ctx context.Context)bool{
 if ctx==nil||ctx.Err()!=nil{return false};v,ok:=ctx.Value(r06ServingKey{}).(r06ServingState);return !ok||r06Gate(ctx,v.gate,v.scope,v.generation)
}

func r06GrantCurrent(ctx context.Context)bool{expiry:=r06GrantExpiry(ctx);return ctx.Err()==nil&&(expiry.IsZero()||time.Now().UTC().Before(expiry))}
