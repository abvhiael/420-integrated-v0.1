package complianceauth
import ("testing";"time")
func r10FixtureRequest(tenant,consumer string)R10DiscoveryRequest{
 return R10DiscoveryRequest{Tenant:tenant,Consumer:consumer,Challenge:Digest([]byte("challenge")),Places:[]R10Place{{ID:"place-1",Region:"BC",Country:"CA",Category:"venue",Precision:"APPROXIMATE_AREA",PublicDigest:Digest([]byte("public")),Version:1}}}
}
func r10FixtureEvidence(r R10DiscoveryRequest,f PublicationFence,jurisdiction string,now time.Time)R10DiscoveryEvidence{
 e:=R10DiscoveryEvidence{Binding:r08Digest(r),Tenant:r.Tenant,Consumer:r.Consumer,Fence:f,ObservedAt:now}
 for _,p:=range r.Places{e.Assessments=append(e.Assessments,R10PlaceAssessment{Place:p,Jurisdiction:jurisdiction,MappingDigest:Digest([]byte("map")),Disposition:"REVIEWED_PUBLIC_INFORMATION",Reviewed:true,ExpiresAt:now.Add(30*time.Second)})};return e
}
func TestR10ConsumerPolicy(t *testing.T){
 now:=time.Now().UTC();scope:=C064AuthorScope{Tenant:"tenant-a",Domain:"delivery",Jurisdiction:"BC"}
 f:=PublicationFence{Scope:"scope",Sequence:1,RevocationEpoch:1,PolicyDigest:Digest([]byte("policy")),DependencyDigest:Digest([]byte("dependency")),ExpiresAt:now.Add(time.Minute)}
 for _,consumer:=range []string{"420location","420travel","420search","420bnb"}{t.Run(consumer,func(t *testing.T){
 q:=r10FixtureRequest(scope.Tenant,consumer)
 run:=func(change func(*R10DiscoveryEvidence),visible int,denied bool){t.Helper();v:=r10FixtureEvidence(q,f,scope.Jurisdiction,now);if change!=nil{change(&v)};r,e:=r10Assess(q,f,scope,v,now);if (e!=nil)!=denied||!denied&&(r.TransactionAuthorized||len(r.VisibleIDs)!=visible){t.Fatalf("policy %+v %v",r,e)}}
 run(nil,1,false)
 for _,d:=range []string{"PROHIBITED","WITHDRAWN","UNKNOWN"}{run(func(v *R10DiscoveryEvidence){v.Assessments[0].Disposition=d},0,false)}
 run(func(v *R10DiscoveryEvidence){v.Assessments[0].Revoked=true},0,false)
 run(func(v *R10DiscoveryEvidence){v.Assessments[0].Reviewed=false},0,false)
 for name,change:=range map[string]func(*R10DiscoveryEvidence){
 "wrong-tenant":func(v *R10DiscoveryEvidence){v.Tenant="other"},
 "wrong-geography":func(v *R10DiscoveryEvidence){v.Assessments[0].Jurisdiction="AB"},
 "wrong-version":func(v *R10DiscoveryEvidence){v.Assessments[0].Place.Version++},
 "wrong-mapping":func(v *R10DiscoveryEvidence){v.Assessments[0].MappingDigest=""},
 "expired":func(v *R10DiscoveryEvidence){v.Assessments[0].ExpiresAt=now},
 "stale":func(v *R10DiscoveryEvidence){v.ObservedAt=now.Add(-time.Minute)},
 "withdrawn-fence":func(v *R10DiscoveryEvidence){v.Fence.Sequence++},
 "wrong-binding":func(v *R10DiscoveryEvidence){v.Binding=Digest([]byte("other"))},
 "wrong-consumer":func(v *R10DiscoveryEvidence){v.Consumer="other"},
 }{t.Run(name,func(t *testing.T){run(change,0,true)})}
 })}
}
