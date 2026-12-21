package bnbbridge

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strconv"
 "time"

 "github.com/420integrated/420-integrated/reputation/interactions"
 "github.com/420integrated/420-integrated/reputation/model"
 "github.com/420integrated/420-integrated/reputation/repository"
 "github.com/420integrated/420-integrated/reputation/service"
)
var liftdRef=regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")
var liftdDigest=regexp.MustCompile("^[a-f0-9]{64}$")
func liftdHash(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
type LiftdSnapshot struct{
 ReviewID string `json:"reviewId"`
 TripID string `json:"tripId"`
 TripRevision int64 `json:"tripRevision"`
 AuthorID string `json:"authorId"`
 AuthorRole string `json:"authorRole"`
 SubjectID string `json:"subjectId"`
 SubjectRole string `json:"subjectRole"`
 Rating uint8 `json:"rating"`
 Moderation string `json:"moderation"`
 SourceRevision uint32 `json:"sourceRevision"`
 OccurredAt int64 `json:"occurredAt"`
 EvidenceRef string `json:"evidenceRef"`
 BindingHash string `json:"bindingHash"`
}
type LiftdReceipt struct{ReviewID string `json:"reviewId"`;SourceRevision uint32 `json:"sourceRevision"`;CanonicalID string `json:"canonicalId"`;CanonicalRevision uint32 `json:"canonicalRevision"`;Status string `json:"status"`;BindingHash string `json:"bindingHash"`}
type LiftdSource struct{app,identity *AuthorityClient}
func NewLiftdSource(app,identity *AuthorityClient)(*LiftdSource,error){if app==nil||identity==nil{return nil,errors.New("independent LIFTd and Identity authorities required")};return &LiftdSource{app,identity},nil}
func(s *LiftdSource) snapshot(ctx context.Context,id string,revision uint32)(LiftdSnapshot,error){
 var v LiftdSnapshot
 if !liftdRef.MatchString(id){return v,errors.New("invalid review")}
 if e:=s.app.call(ctx,"/v1/rideshare/internal/reputation/snapshot",map[string]any{"reviewId":id,"sourceRevision":revision},&v);e!=nil{return v,e}
 if v.ReviewID!=id||v.SourceRevision!=revision||!liftdRef.MatchString(v.TripID)||v.TripRevision<1||!liftdRef.MatchString(v.AuthorID)||!liftdRef.MatchString(v.SubjectID)||v.AuthorID==v.SubjectID||v.Rating<1||v.Rating>5||v.OccurredAt<1||v.OccurredAt>time.Now().Unix()||!((v.AuthorRole=="rider"&&v.SubjectRole=="driver")||(v.AuthorRole=="driver"&&v.SubjectRole=="rider"))||v.EvidenceRef!="liftd:"+v.TripID+":"+v.AuthorRole||!liftdDigest.MatchString(v.BindingHash){return v,errors.New("invalid completed trip binding")}
 b,_:=json.Marshal(map[string]any{"reviewId":v.ReviewID,"tripId":v.TripID,"tripRevision":v.TripRevision,"authorId":v.AuthorID,"authorRole":v.AuthorRole,"subjectId":v.SubjectID,"subjectRole":v.SubjectRole,"rating":v.Rating,"moderation":v.Moderation,"sourceRevision":v.SourceRevision,"occurredAt":v.OccurredAt,"evidenceRef":v.EvidenceRef})
 if liftdHash(b)!=v.BindingHash{return v,errors.New("source digest mismatch")}
 if v.Moderation!="APPROVED"&&v.Moderation!="HIDDEN"&&v.Moderation!="REJECTED"&&!(v.Moderation=="PENDING"&&revision==0){return v,errors.New("review not adjudicated")};return v,nil
}
func(s *LiftdSource) profile(ctx context.Context,subject string)(model.SubjectRef,error){
 var p struct{App string;Subject string;Profile model.SubjectRef;Active bool;Verified bool}
 e:=s.identity.call(ctx,"/v1/internal/reputation/liftd-profile",map[string]string{"app":"liftd","subject":subject},&p)
 if e!=nil||p.App!="liftd"||p.Subject!=subject||p.Profile.Type!="PROFILE"||p.Profile.Validate()!=nil||!p.Active||!p.Verified{return model.SubjectRef{},errors.New("independent app-to-profile binding denied")}
 return p.Profile,nil
}
// A BOOKING is eligible only when the authoritative completed-trip source has
// established both directions and the independently resolved canonical profiles.
// The request-scoped evidence avoids mutable global verifier state.
type liftdEvidenceKey struct{}
func(s *LiftdSource) Verify(ctx context.Context,ref string)(interactions.Evidence,error){
 ev,ok:=ctx.Value(liftdEvidenceKey{}).(interactions.Evidence);if !ok||ev.EvidenceRef!=ref{return interactions.Evidence{},errors.New("LIFTd evidence unavailable")};return ev,ev.Validate()
}
func(s *LiftdSource) Reconcile(ctx context.Context,svc *service.Service,id string,revision uint32,moderator model.SubjectRef)(LiftdReceipt,error){
 var empty LiftdReceipt
 if svc==nil||revision==0{return empty,errors.New("canonical reputation unavailable")}
 snap,e:=s.snapshot(ctx,id,revision);if e!=nil{return empty,e}
 author,e:=s.profile(ctx,snap.AuthorID);if e!=nil{return empty,e};subject,e:=s.profile(ctx,snap.SubjectID);if e!=nil{return empty,e}
 if author==subject||moderator==author||moderator==subject{return empty,errors.New("independent moderator/participants required")}
 canon:="liftd:"+id;ack:=LiftdReceipt{ReviewID:id,SourceRevision:revision,CanonicalID:canon,BindingHash:snap.BindingHash}
 check:=func()error{v,e:=s.snapshot(ctx,id,revision);if e!=nil||v!=snap{return errors.New("source changed")};a,e:=s.profile(ctx,snap.AuthorID);if e!=nil||a!=author{return errors.New("author changed")};b,e:=s.profile(ctx,snap.SubjectID);if e!=nil||b!=subject{return errors.New("subject changed")};return nil}
 current,e:=svc.GetReview(ctx,canon)
 if errors.Is(e,repository.ErrNotFound){
  if snap.Moderation!="APPROVED"{if e=check();e!=nil{return empty,e};ack.Status="ABSENT";return ack,nil}
  if e=check();e!=nil{return empty,e}
  evidence:=interactions.Evidence{Kind:interactions.KindBooking,EvidenceRef:snap.EvidenceRef,IssuerID:"LIFTd",Reviewer:author,Subject:subject,OccurredAt:time.Unix(snap.OccurredAt,0),Source:"LIFTd",Final:true}
  current,e=svc.CreateReview(context.WithValue(ctx,liftdEvidenceKey{},evidence),service.CreateReviewInput{ID:canon,Domain:model.DomainTravel,Subject:subject,Author:author,Rating:snap.Rating,Verification:model.VerificationVerified,InteractionKind:interactions.KindBooking,EvidenceRef:snap.EvidenceRef},time.Now())
 }
 if e!=nil{return empty,e}
 if current.ID!=canon||current.Domain!=model.DomainTravel||current.Author!=author||current.Subject!=subject||current.Rating!=snap.Rating||current.VerificationIssuerID!="LIFTd"||current.VerifiedInteractionRef!=snap.EvidenceRef||current.InteractionKind!=string(interactions.KindBooking)||current.VerifiedOccurredAt.Unix()!=snap.OccurredAt{return empty,errors.New("canonical review binding mismatch")}
 if snap.Moderation!="APPROVED"&&current.Status==model.ReviewActive{
  if e=check();e!=nil{return empty,e}
  _,e=svc.ModerateReview(ctx,service.ModerateReviewInput{ID:canon+":hide:"+strconv.FormatUint(uint64(current.Version),10),ReviewID:canon,Actor:moderator,Action:model.ModerationHide,Reason:model.ReasonConflictOfInterest},time.Now());if e!=nil{return empty,e}
  current,e=svc.GetReview(ctx,canon);if e!=nil{return empty,e}
 }
 // Never restore a hidden/removed review simply because LIFTd approves it;
 // canonical independent moderation retains authority over restoration.
 if e=check();e!=nil{return empty,e};ack.CanonicalRevision=current.Version;ack.Status=string(current.Status);return ack,nil
}
type LiftdModeratorRequest struct{Schema string `json:"schema"`;Operation string `json:"operation"`;Nonce string `json:"nonce"`;ReviewID string `json:"reviewId"`;SourceRevision uint32 `json:"sourceRevision"`;ModeratorID string `json:"moderatorId"`;Action string `json:"action"`}
func(r *Runtime) checkLiftdModerator(ctx context.Context,q LiftdModeratorRequest)(map[string]any,error){
 snap,e:=r.liftd.snapshot(ctx,q.ReviewID,q.SourceRevision);if e!=nil{return nil,e}
 actor,e:=r.liftd.profile(ctx,q.ModeratorID);if e!=nil{return nil,e}
 author,e:=r.liftd.profile(ctx,snap.AuthorID);if e!=nil{return nil,e}
 subject,e:=r.liftd.profile(ctx,snap.SubjectID);if e!=nil{return nil,e}
 allowed:=actor!=author&&actor!=subject&&author!=subject
 if allowed{allowed,e=r.policy.CanModerate(ctx,actor,model.DomainTravel);if e!=nil{return nil,e}}
 for _,party:=range []model.SubjectRef{author,subject}{if allowed{var conflict bool;conflict,e=r.policy.HasConflict(ctx,actor,party,model.DomainTravel);if e!=nil{return nil,e};allowed=!conflict}}
 if fresh,e:=r.liftd.snapshot(ctx,q.ReviewID,q.SourceRevision);e!=nil||fresh!=snap{return nil,errors.New("moderation binding changed")}
 return map[string]any{"reviewId":q.ReviewID,"sourceRevision":q.SourceRevision,"moderatorId":q.ModeratorID,"action":q.Action,"allowed":allowed},nil
}
type LiftdRequest struct{Schema string `json:"schema"`;Operation string `json:"operation"`;Nonce string `json:"nonce"`;ReviewID string `json:"reviewId"`;SourceRevision uint32 `json:"sourceRevision"`}
func LiftdHandler(runtime *Runtime,token string,seed []byte)(http.Handler,error){
 if runtime==nil||runtime.liftd==nil||len(token)<32||len(seed)!=ed25519.SeedSize{return nil,errors.New("independent Reputation owner configuration required")}
 private:=ed25519.NewKeyFromSeed(seed)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");w.Header().Set("Content-Type","application/json")
  deny:=func(code int){w.WriteHeader(code);json.NewEncoder(w).Encode(map[string]string{"error":"reputation_unavailable"})}
  a:=sha256.Sum256([]byte(r.Header.Get("Authorization")));b:=sha256.Sum256([]byte("Bearer "+token));if subtle.ConstantTimeCompare(a[:],b[:])!=1||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||r.URL.RawQuery!=""{deny(403);return}
  if r.Method=="GET"&&r.URL.Path=="/v1/internal/liftd/ready"{if runtime.Service.Ready(r.Context())!=nil{deny(503);return};json.NewEncoder(w).Encode(map[string]bool{"ready":true});return}
  if r.Method!="POST"||(r.URL.Path!="/v1/internal/liftd/reconcile"&&r.URL.Path!="/v1/internal/liftd/moderator")||r.Header.Get("Content-Type")!="application/json"{deny(405);return}
  raw,e:=io.ReadAll(io.LimitReader(r.Body,8193));d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();var trailing any
  if e!=nil||len(raw)>8192{deny(400);return}
  var ack any;var nonce string
  valid:=func(schema,op,n,id,want string)bool{return schema=="liftd-reputation/v1"&&op==want&&len(n)==32&&liftdRef.MatchString(n)&&liftdRef.MatchString(id)}
  // Moderation callback does not acquire the ingestion mutex: LIFTd may hold
  // the review row while asking for independent policy authorization.
  if r.URL.Path=="/v1/internal/liftd/moderator"{
   var q LiftdModeratorRequest
   if d.Decode(&q)!=nil||d.Decode(&trailing)!=io.EOF||!valid(q.Schema,q.Operation,q.Nonce,q.ReviewID,"moderate")||!liftdRef.MatchString(q.ModeratorID)||!(q.Action=="approve"||q.Action=="hide"||q.Action=="reject"){deny(400);return}
   nonce=q.Nonce;ack,e=runtime.checkLiftdModerator(r.Context(),q)
  }else{
   var q LiftdRequest
   if d.Decode(&q)!=nil||d.Decode(&trailing)!=io.EOF||!valid(q.Schema,q.Operation,q.Nonce,q.ReviewID,"reconcile")||q.SourceRevision==0{deny(400);return}
   runtime.mu.Lock();defer runtime.mu.Unlock();if r.Context().Err()!=nil{deny(503);return};nonce=q.Nonce;ack,e=runtime.liftd.Reconcile(r.Context(),runtime.Service,q.ReviewID,q.SourceRevision,runtime.moderator)
  }
  if e!=nil{deny(503);return}
  now:=time.Now().Unix();p,_:=json.Marshal(map[string]any{"schema":"liftd-reputation-receipt/v1","owner":"420Reputation","nonce":nonce,"requestDigest":liftdHash(raw),"issuedAt":now,"expiresAt":now+30,"result":ack})
  json.NewEncoder(w).Encode(map[string]string{"payload":base64.RawURLEncoding.EncodeToString(p),"signature":base64.RawURLEncoding.EncodeToString(ed25519.Sign(private,p))})
 }),nil
}
