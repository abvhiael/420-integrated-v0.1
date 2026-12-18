package bnbbridge

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
 "github.com/420integrated/420-integrated/reputation/interactions"
)
type testProofs struct{}
func (testProofs) StayProof(context.Context,string)(string,error){return "independent-test-proof",nil}
func TestStayEvidenceBinding(t *testing.T) {
 const ref="11111111-1111-1111-1111-111111111111"
 const property="22222222-2222-2222-2222-222222222222"
 for _, mismatch:=range []bool{false,true}{
  server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   if r.URL.Path!="/v1/bnb/internal/reputation/stays/"+ref||r.Header.Get("X-Reputation-Proof")!="independent-test-proof"{http.Error(w,"forbidden",403);return}
   issuer:="420BnB";if mismatch{issuer="untrusted"}
   json.NewEncoder(w).Encode(interactions.Record{Kind:interactions.KindStay,EvidenceRef:ref,IssuerID:issuer,Reviewer:"guest",ReviewerType:"PROFILE",Subject:property,SubjectType:"PROPERTY",Final:true,OccurredAtUnix:time.Now().Add(-time.Hour).Unix()})
  }))
  source,err:=NewSource(server.URL,server.Client(),testProofs{})
  if err!=nil{server.Close();t.Fatal(err)}
  _,err=source.Lookup(context.Background(),ref)
  server.Close()
  if (err!=nil)!=mismatch{t.Fatalf("mismatch=%v err=%v",mismatch,err)}
 }
}
