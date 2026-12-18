package bnbbridge

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "strconv"
 "time"

 "github.com/420integrated/420-integrated/reputation/interactions"
 "github.com/420integrated/420-integrated/reputation/model"
 "github.com/420integrated/420-integrated/reputation/service"
)

type Snapshot struct {
 ID string `json:"id"`
 Property string `json:"property_id"`
 Reservation string `json:"reservation_id"`
 Reviewer string `json:"reviewer_id"`
 State string `json:"state"`
 Rating uint8 `json:"rating"`
}
type Receipt struct {
 ReviewID string `json:"review_id"`
 Revision uint32 `json:"revision"`
 ExternalReference string `json:"external_reference"`
}
// SyncProofs is supplied by the independent Reputation authority, not BnB.
// The moderator principal must be bound to the authenticated worker identity.
type SyncProofs interface {
 SnapshotProof(context.Context,string)(string,error)
 ReceiptProof(context.Context,Receipt)(string,error)
}
func (s *Source) exchange(ctx context.Context, method,path,proof string,body,out any)error{
 if proof==""{return errors.New("reputation proof required")}
 var reader io.Reader
 if body!=nil{b,e:=json.Marshal(body);if e!=nil{return e};reader=bytes.NewReader(b)}
 req,e:=http.NewRequestWithContext(ctx,method,s.base+path,reader);if e!=nil{return e}
 req.Header.Set("X-Reputation-Proof",proof)
 req.Header.Set("Content-Type","application/json")
 res,e:=s.client.Do(req);if e!=nil{return e};defer res.Body.Close()
 if res.StatusCode!=200{return errors.New("BnB reconciliation unavailable")}
 b,e:=io.ReadAll(io.LimitReader(res.Body,16385));if e!=nil||len(b)>16384{return errors.New("invalid reconciliation response")}
 return json.Unmarshal(b,out)
}
// Reconcile imports only approved verified stays and corrects withdrawn or
// invalidated stays through canonical independent moderation. Retry after
// acknowledgment failure reads the existing canonical record.
func (s *Source) Reconcile(ctx context.Context,svc *service.Service,proofs SyncProofs,id string,moderator model.SubjectRef)(model.Review,error){
 var empty model.Review
 if svc==nil||proofs==nil||!uuid.MatchString(id){return empty,errors.New("invalid reconciliation configuration")}
 token,e:=proofs.SnapshotProof(ctx,id);if e!=nil{return empty,e}
 var snap Snapshot
 if e=s.exchange(ctx,"GET","/v1/bnb/internal/reputation/reviews/"+id,token,nil,&snap);e!=nil{return empty,e}
 if snap.ID!=id||!uuid.MatchString(snap.Property)||!uuid.MatchString(snap.Reservation)||snap.Reviewer==""{return empty,errors.New("snapshot binding mismatch")}
 author:=model.SubjectRef{Type:"PROFILE",ID:snap.Reviewer}
 subject:=model.SubjectRef{Type:"PROPERTY",ID:snap.Property}
 canonicalID:="bnb:"+id
 current,e:=svc.GetReview(ctx,canonicalID)
 if e!=nil {
  if snap.State!="approved" {return empty,e}
  current,e=svc.CreateReview(ctx,service.CreateReviewInput{ID:canonicalID,Domain:model.DomainTravel,Subject:subject,Author:author,Rating:snap.Rating,Verification:model.VerificationVerified,InteractionKind:interactions.KindStay,EvidenceRef:snap.Reservation},time.Now())
  if e!=nil {
   current,e=svc.GetReview(ctx,canonicalID);if e!=nil{return empty,e}
  }
 }
 if current.ID!=canonicalID||current.Domain!=model.DomainTravel||current.Author!=author||current.Subject!=subject||current.VerifiedInteractionRef!=snap.Reservation||current.VerificationIssuerID!="420BnB"{return empty,errors.New("canonical review binding mismatch")}
 switch snap.State {
 case "approved":
  if current.Rating!=snap.Rating||current.Status!=model.ReviewActive{return empty,errors.New("approved snapshot does not match canonical active review")}
 case "withdrawn","rejected","pending_moderation":
  if current.Status==model.ReviewActive {
   if moderator==author||moderator==subject{return empty,errors.New("independent moderator required")}
   _,e=svc.ModerateReview(ctx,service.ModerateReviewInput{ID:canonicalID+":withdraw:"+strconv.FormatUint(uint64(current.Version),10),ReviewID:canonicalID,Actor:moderator,Action:model.ModerationHide,Reason:model.ReasonConflictOfInterest},time.Now())
   if e!=nil{return empty,e}
   current,e=svc.GetReview(ctx,canonicalID);if e!=nil{return empty,e}
  }
 default:return empty,errors.New("unknown review state")
 }
 receipt:=Receipt{ReviewID:id,Revision:current.Version,ExternalReference:canonicalID}
 token,e=proofs.ReceiptProof(ctx,receipt);if e!=nil{return empty,e}
 var ack struct{Accepted bool; Revision uint32}
 if e=s.exchange(ctx,"POST","/v1/bnb/internal/reputation/export-receipt",token,receipt,&ack);e!=nil{return empty,e}
 if !ack.Accepted||ack.Revision!=receipt.Revision{return empty,errors.New("receipt mismatch")}
 return current,nil
}
