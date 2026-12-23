package deployment
import("context";"encoding/json";"errors";"net/http/httptest";"path/filepath";"strings";"testing";"time";"github.com/420integrated/420-integrated/services/complianceauth";"github.com/420integrated/420-integrated/location/model";"github.com/420integrated/420-integrated/location/repository";eventrepo "github.com/420integrated/420-integrated/events/repository")
type r10PolicyFixture struct{withdrawn,offline bool}
func(p *r10PolicyFixture)ReadDiscovery(_ context.Context,q complianceauth.R10DiscoveryRequest)(complianceauth.R10DiscoveryResult,error){
 if p.offline{return complianceauth.R10DiscoveryResult{},errors.New("outage")}
 now:=time.Now().UTC();out:=complianceauth.R10DiscoveryResult{VisibleIDs:[]string{},ExpiresAt:now.Add(5*time.Second),Fence:complianceauth.PublicationFence{Scope:"scope",Sequence:1,RevocationEpoch:1,PolicyDigest:complianceauth.Digest([]byte("policy")),DependencyDigest:complianceauth.Digest([]byte("dependency")),ExpiresAt:now.Add(time.Minute)}}
 raw,_:=json.Marshal(q);out.Binding=complianceauth.Digest(raw)
 for _,v:=range q.Places{if !p.withdrawn{out.VisibleIDs=append(out.VisibleIDs,v.ID)}};return out,nil
}
func TestR10PolicyFilteredHTTP(t *testing.T){
 dir:=t.TempDir();pp,ep:=filepath.Join(dir,"places.json"),filepath.Join(dir,"events.json")
 store,e:=repository.OpenFileStore(pp);if e!=nil{t.Fatal(e)};if e=store.Ready(context.Background());e!=nil{t.Fatal(e)}
 events,e:=eventrepo.OpenFileStore(ep);if e!=nil{t.Fatal(e)};if e=events.Ready(context.Background());e!=nil{t.Fatal(e)}
 now:=time.Now().UTC();lat,lon:=50.1,-104.2
 place:=model.Place{ID:"place-1",Name:"Public venue",Category:model.CategoryHotel,Visibility:model.VisibilityPublic,Precision:model.PrecisionApproximate,Source:"420Location",Owner:model.SubjectRef{Type:"ORGANIZATION",ID:"org"},Country:"CA",Region:"SK",Latitude:&lat,Longitude:&lon,Address:"PRIVATE STREET",Version:1,CreatedAt:now,UpdatedAt:now}
 if _,e=store.Create(place);e!=nil{t.Fatal(e)}
 policy:=&r10PolicyFixture{};h,e:=NewHandler(Config{PlacesPath:pp,EventsPath:ep,SourceID:"fixture",ComplianceTenant:"tenant-a",CompliancePolicy:policy});if e!=nil{t.Fatal(e)}
 run:=func(code int,visible bool){t.Helper();w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/v1/places",nil));raw:=w.Body.String();if w.Code!=code||strings.Contains(raw,"place-1")!=visible||strings.Contains(raw,"PRIVATE STREET")||strings.Contains(raw,"50.1")||w.Header().Get("Cache-Control")!="no-store"{t.Fatalf("public response %d %s",w.Code,raw)}}
 run(200,true);policy.withdrawn=true;run(200,false);policy.offline=true;run(503,false)
}
