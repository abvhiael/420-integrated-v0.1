// Package bnbbridge connects canonical Reputation's STAY verifier to the
// independently authorized BnB evidence endpoint. No BnB-issued credentials.
package bnbbridge

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/reputation/interactions"
 "github.com/420integrated/420-integrated/reputation/model"
 "github.com/420integrated/420-integrated/reputation/service"
)

type ProofProvider interface {
 StayProof(context.Context, string) (string, error)
}
type Source struct {
 base string
 client *http.Client
 proofs ProofProvider
}
var uuid = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func NewSource(base string, client *http.Client, proofs ProofProvider) (*Source,error) {
 u,err:=url.Parse(base)
 if err!=nil || u.Scheme!="https" || u.Hostname()=="" || u.User!=nil || u.RawQuery!="" || u.Fragment!="" || client==nil || proofs==nil {
  return nil,errors.New("BnB verified HTTPS transport and independent proof provider required")
 }
 hc:=*client
 hc.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 if hc.Timeout<=0 || hc.Timeout>15*time.Second {hc.Timeout=15*time.Second}
 return &Source{strings.TrimRight(base,"/"),&hc,proofs},nil
}
func (s *Source) Lookup(ctx context.Context, ref string)(interactions.Record,error){
 var out interactions.Record
 if !uuid.MatchString(ref){return out,errors.New("invalid stay reference")}
 proof,err:=s.proofs.StayProof(ctx,ref)
 if err!=nil || proof=="" {return out,errors.New("stay authority unavailable")}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,s.base+"/v1/bnb/internal/reputation/stays/"+ref,nil)
 if err!=nil{return out,err}
 req.Header.Set("X-Reputation-Proof",proof)
 resp,err:=s.client.Do(req)
 if err!=nil{return out,err}
 defer resp.Body.Close()
 if resp.StatusCode!=200{return out,errors.New("stay evidence unavailable")}
 data,err:=io.ReadAll(io.LimitReader(resp.Body,16385))
 if err!=nil || len(data)>16384{return out,errors.New("invalid stay evidence size")}
 if err=json.Unmarshal(data,&out);err!=nil{return out,err}
 if out.Kind!=interactions.KindStay || out.EvidenceRef!=ref || out.IssuerID!="420BnB" || out.ReviewerType!="PROFILE" || out.SubjectType!="PROPERTY" || !uuid.MatchString(out.Subject) || !out.Final || out.OccurredAtUnix<=0 || out.OccurredAtUnix>time.Now().Unix(){return interactions.Record{},errors.New("invalid stay evidence binding")}
 return out,nil
}

// NewReputation wires the actual canonical service, retaining its independently
// supplied Identity binder, Trust reader, repository and moderation controls.
func NewReputation(deps service.Dependencies, sources map[interactions.Kind]interactions.Source, stay *Source)(*service.Service,error){
 if stay==nil{return nil,errors.New("stay source required")}
 all:=make(map[interactions.Kind]interactions.Source,len(sources)+1)
 for k,v:=range sources{all[k]=v}
 adapter,err:=interactions.NewAdapter("420BnB",interactions.KindStay,stay)
 if err!=nil{return nil,err}
 all[interactions.KindStay]=adapter
 verifier,err:=interactions.NewVerifier(all)
 if err!=nil{return nil,err}
 deps.Interactions=verifier
 return service.New(deps)
}

// ReadTrust delegates to canonical Reputation's existing read-only 420Trust
// adapter; callers must supply a governed subject and metric ID, never a score.
func ReadTrust(ctx context.Context, svc *service.Service, subject model.SubjectRef, metric string)(model.TrustMetricRef,error){
 if svc==nil{return model.TrustMetricRef{},errors.New("canonical reputation unavailable")}
 return svc.ReadTrustMetric(ctx,subject,metric)
}
