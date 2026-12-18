package bnbbridge

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/reputation/antisybil"
	"encoding/json"
 "net/http"
 "sync"
	"github.com/420integrated/420-integrated/reputation/interactions"
	"github.com/420integrated/420-integrated/reputation/model"
	"github.com/420integrated/420-integrated/reputation/repository"
	"github.com/420integrated/420-integrated/reputation/service"
	
)

type subjects struct{}
func (subjects) ValidateSubject(_ context.Context, s model.SubjectRef) error { return s.Validate() }

type trust struct{}
func (trust) ReadMetric(context.Context, model.SubjectRef, string) (model.TrustMetricRef, error) {
	return model.TrustMetricRef{}, errors.New("trust read not used by journey")
}

type delegations struct{}
func (delegations) CanActFor(context.Context, model.SubjectRef, model.SubjectRef) (bool,error) { return false,nil }

type moderators struct{}
func (moderators) CanModerate(_ context.Context, actor model.SubjectRef, domain model.Domain) (bool,error) {
	return actor == (model.SubjectRef{Type:"PROFILE",ID:"moderator-1"}) && domain==model.DomainTravel,nil
}

type conflicts struct{}
func (conflicts) HasConflict(context.Context, model.SubjectRef, model.SubjectRef, model.Domain) (bool,error) { return false,nil }

type interactionSource struct{ record interactions.Record }
func (s interactionSource) Lookup(_ context.Context, ref string) (interactions.Record,error) {
	if ref != s.record.EvidenceRef { return interactions.Record{},errors.New("evidence not found") }
	return s.record,nil
}

type journeyProofs struct{}
func (journeyProofs) StayProof(context.Context,string)(string,error){return "stay-proof",nil}
func (journeyProofs) SnapshotProof(context.Context,string)(string,error){return "snapshot-proof",nil}
func (journeyProofs) ReceiptProof(context.Context,Receipt)(string,error){return "receipt-proof",nil}

func TestCanonicalIngestionAcknowledgmentCorrection(t *testing.T) {
 ctx:=context.Background()
 const id="11111111-1111-1111-1111-111111111111"
 const property="22222222-2222-2222-2222-222222222222"
 const reservation="33333333-3333-3333-3333-333333333333"
 var mu sync.Mutex
 state:="approved"
 var revision uint32
 failAck:=true
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  mu.Lock();defer mu.Unlock()
  proof:=r.Header.Get("X-Reputation-Proof")
  switch {
  case r.Method=="GET"&&r.URL.Path=="/v1/bnb/internal/reputation/stays/"+reservation&&proof=="stay-proof":
   json.NewEncoder(w).Encode(interactions.Record{Kind:interactions.KindStay,EvidenceRef:reservation,IssuerID:"420BnB",Reviewer:"guest-1",ReviewerType:"PROFILE",Subject:property,SubjectType:"PROPERTY",Final:true,OccurredAtUnix:time.Now().Add(-time.Hour).Unix()})
  case r.Method=="GET"&&r.URL.Path=="/v1/bnb/internal/reputation/reviews/"+id&&proof=="snapshot-proof":
   json.NewEncoder(w).Encode(Snapshot{ID:id,Property:property,Reservation:reservation,Reviewer:"guest-1",State:state,Rating:5})
  case r.Method=="POST"&&r.URL.Path=="/v1/bnb/internal/reputation/export-receipt"&&proof=="receipt-proof":
   var receipt Receipt
   if json.NewDecoder(r.Body).Decode(&receipt)!=nil||receipt.ReviewID!=id||receipt.ExternalReference!="bnb:"+id||receipt.Revision<revision{http.Error(w,"invalid",409);return}
   if failAck{failAck=false;http.Error(w,"unavailable",503);return}
   revision=receipt.Revision
   json.NewEncoder(w).Encode(map[string]any{"accepted":true,"revision":revision})
  default:http.Error(w,"forbidden",403)
  }
 }))
 defer server.Close()
 source,err:=NewSource(server.URL,server.Client(),journeyProofs{});if err!=nil{t.Fatal(err)}
 path:=filepath.Join(t.TempDir(),"reviews.json")
 open:=func()*service.Service{
  store,e:=repository.OpenFileStore(path);if e!=nil{t.Fatal(e)}
  guard,e:=antisybil.New(store,conflicts{},antisybil.Config{HourlyLimit:3,DailyLimit:10});if e!=nil{t.Fatal(e)}
  svc,e:=NewReputation(service.Dependencies{Subjects:subjects{},Trust:trust{},Reviews:store,Delegations:delegations{},Moderators:moderators{},AbuseGuard:guard},nil,source);if e!=nil{t.Fatal(e)}
  return svc
 }
 svc:=open()
 moderator:=model.SubjectRef{Type:"PROFILE",ID:"moderator-1"}
 subject:=model.SubjectRef{Type:"PROPERTY",ID:property}
 if _,err=source.Reconcile(ctx,svc,journeyProofs{},id,moderator);err==nil{t.Fatal("expected interrupted acknowledgment")}
 svc=open()
 review,err:=source.Reconcile(ctx,svc,journeyProofs{},id,moderator);if err!=nil{t.Fatal(err)}
 if review.Version!=1||review.Status!=model.ReviewActive{t.Fatalf("unexpected ingestion: %+v",review)}
 summary,err:=svc.ReputationSummary(ctx,model.DomainTravel,subject);if err!=nil||summary.VisibleReviewCount!=1{t.Fatalf("summary %+v %v",summary,err)}
 mu.Lock();state="withdrawn";mu.Unlock()
 if _,err=source.Reconcile(ctx,svc,journeyProofs{},id,model.SubjectRef{Type:"PROFILE",ID:"guest-1"});err==nil{t.Fatal("self moderation permitted")}
 review,err=source.Reconcile(ctx,svc,journeyProofs{},id,moderator);if err!=nil||review.Status!=model.ReviewHidden||review.Version!=2{t.Fatalf("correction %+v %v",review,err)}
 svc=open()
 review,err=source.Reconcile(ctx,svc,journeyProofs{},id,moderator);if err!=nil||review.Version!=2{t.Fatalf("retry %+v %v",review,err)}
 projection,err:=svc.PublicProjection(ctx,model.DomainTravel,subject);if err!=nil||projection.VisibleReviewCount!=0||projection.VerifiedReviewCount!=0||projection.AverageRating!=0{t.Fatalf("projection %+v %v",projection,err)}
 mu.Lock();defer mu.Unlock()
 if revision!=2{t.Fatalf("acknowledged revision %d",revision)}
}
