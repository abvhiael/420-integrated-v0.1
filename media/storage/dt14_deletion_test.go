//go:build ss07_canonical_fixture

package storage
import(
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/node/mediaprocessor"
 "github.com/420integrated/420-integrated/media/security"
)
type dt14OwnerBackend struct{ api.Backend }

func qualifyDT14Deletion(t *testing.T,u *ScopedVideoUploads,upload string,source *dt08Placement,original *provider.Runtime,sessions dt08Sessions,add func(*dt08Placement)*provider.Runtime){
 t.Helper();ctx:=context.Background();now:=time.Now().UTC();requestTime:=now.Add(-25*time.Hour)
 rec,e:=u.load(upload);if e!=nil{t.Fatal(e)}
 root:=t.TempDir();if e=os.Chmod(root,0700);e!=nil{t.Fatal(e)}
 dir,e:=os.MkdirTemp(root,"derivatives-");if e!=nil{t.Fatal(e)}
 p:=&CanonicalDerivativeRuntime{uploads:u,root:root}
 j:=derivativeJournal{JobID:dt08word(14001),InputRef:word(upload),Requester:source.wallet,Set:mediaprocessor.DerivativeSet{Directory:dir,SourceSHA256:source.admission.Digest,EvidenceSHA256:strings.Repeat("e",64)}}
 stores:=map[string]*provider.Runtime{source.admission.CommitmentID:original}
 var outputs []*dt08Placement
 for i,name:=range []string{"thumbnail.jpg","poster.jpg","preview.mp4"}{
  data:=[]byte("synthetic local retirement fixture "+name)
  local:=filepath.Join(dir,name);if e=os.WriteFile(local,data,0600);e!=nil{t.Fatal(e)}
  out:=dt08new(14010+uint64(i)*100,data,now);out.wallet=source.wallet;out.agreement[0]=source.agreement[0];out.manifest[0]=source.agreement[0]
  rt:=add(out);stores[out.admission.CommitmentID]=rt;outputs=append(outputs,out)
  place:=placement(scopedRecord{Admission:out.admission,Wallet:out.wallet})
  plan,e:=u.Provider.Prepare(ctx,place,"dt14-fixture-"+name);if e!=nil{t.Fatal(e)}
  if _,e=u.Provider.Ingest(ctx,place,plan,bytes.NewReader(data));e!=nil{t.Fatal(e)}
  kind:=strings.Split(name,".")[0];j.Set.Items=append(j.Set.Items,mediaprocessor.Derivative{Kind:kind,Path:local,SHA256:out.admission.Digest,Size:uint64(len(data))})
  j.Placements=append(j.Placements,DerivativePlacement{Kind:kind,Placement:place})
 }
 if e=p.save(j);e!=nil{t.Fatal(e)}
 router,e:=NewLocalRetirementRouter(stores);if e!=nil{t.Fatal(e)};if e=u.ConfigurePlacementRetirer(router);e!=nil{t.Fatal(e)}
 mod:=dt08wallet(dt08word(14999));sessions["moderator"]=security.SessionClaims{SessionID:"moderator",Actor:mod,Wallet:mod,ChainID:u.ChainID,Network:u.Network,ExpiresAt:now.Add(time.Hour),Capabilities:map[string]bool{"media.moderate":true}}
 mods,e:=security.NewModeratorAllowlist([]string{mod});if e!=nil{t.Fatal(e)}
 v:=&VideoPublication{uploads:u,processing:p,now:func()time.Time{return requestTime},moderator:mods};u.publication=v
 limiter,e:=security.NewRateLimiter(10,time.Minute);if e!=nil{t.Fatal(e)}
 moderation,e:=security.NewModerationService(mods,limiter);if e!=nil{t.Fatal(e)}
 s,e:=api.NewSecureServer(dt14OwnerBackend{},api.SecurityConfig{Sessions:sessions,Moderation:moderation,ExpectedChainID:u.ChainID,ExpectedNetwork:u.Network});if e!=nil{t.Fatal(e)}
 if e=s.ConfigureVideoPublications(v);e!=nil{t.Fatal(e)}
 path:="/v1/publications/"+rec.View.AssetID
 call:=func(method,path,token string,body any,status int)[]byte{t.Helper();raw,_:=json.Marshal(body);if body==nil{raw=nil};q:=httptest.NewRequest(method,path,bytes.NewReader(raw));if token!=""{q.Header.Set("Authorization","Bearer "+token)};w:=httptest.NewRecorder();s.Handler().ServeHTTP(w,q);if w.Code!=status{t.Fatalf("%s %s: %d want %d %s",method,path,w.Code,status,w.Body.String())};return w.Body.Bytes()}
 view:=func(method,path,token string,body any,status int)api.DeletionView{raw:=call(method,path,token,body,status);var env api.Envelope[api.DeletionView];if status==200&&json.Unmarshal(raw,&env)!=nil{t.Fatal(string(raw))};return env.Data}
 call("GET",path+"/export","",nil,401);call("GET",path+"/export","wallet-0",nil,403)
 raw:=call("GET",path+"/export","wallet-1",nil,200);var exp api.Envelope[api.PublicationExport];if json.Unmarshal(raw,&exp)!=nil||len(exp.Data.Derivatives)!=3||exp.Data.Publication.OwnerRef!=source.wallet||exp.Data.Provenance.ManifestID!=source.admission.ManifestID||bytes.Contains(raw,[]byte(root))||bytes.Contains(raw,[]byte("read-only")){t.Fatal(string(raw))}
 cmd:=api.DeletionCommand{Version:pubRevision(rec)}
 call("POST",path+"/deletion","wallet-0",cmd,403)
 call("POST",path+"/deletion","wallet-1",api.DeletionCommand{Version:cmd.Version+1},409)
 first:=view("POST",path+"/deletion","wallet-1",cmd,200);if first.State!="RETENTION_PENDING"{t.Fatal(first)}
 if replay:=view("POST",path+"/deletion","wallet-1",cmd,200);!replay.RequestedAt.Equal(first.RequestedAt){t.Fatal("replay changed request")}
 call("GET",path,"",nil,404);call("GET",path+"/locator","",nil,403)
 if _,e=u.Reconcile(ctx,requestTime);e!=nil||original.Capacity().UsedBytes==0{t.Fatal("premature deletion",e)}
 hold:=view("POST",path+"/hold","moderator",api.RetentionCommand{Hold:true,Reason:"preserve evidence",ExpectedRevision:0},200)
 if hold.State!="LEGAL_OR_CASE_HOLD"||hold.HoldRevision!=1{t.Fatal(hold)}
 source.retired.Store(true);later:=now
 if _,e=u.Reconcile(ctx,later);e!=nil||original.Capacity().UsedBytes==0{t.Fatal("hold bypass",e)}
 call("POST",path+"/hold","wallet-1",api.RetentionCommand{Reason:"unauthorized",ExpectedRevision:1},401)
 view("POST",path+"/hold","moderator",api.RetentionCommand{Hold:false,Reason:"release evidence",ExpectedRevision:1},200)
 // The source has canonical release; derivative agreements remain active.
 // An active, not-yet-journaled worker must postpone erasure.
 busy,e:=p.lock(dt08word(14002));if e!=nil{t.Fatal(e)}
 if _,e=u.Reconcile(ctx,later);e==nil||original.Capacity().UsedBytes==0{busy();t.Fatal("active processing race",e)};busy()
 if _,e=u.Reconcile(ctx,later);e!=nil{t.Fatal(e)}
 pending,e:=u.load(upload);if e!=nil||!pending.Deletion.OriginalRetired||pending.Deletion.DerivativesRetired||pending.View.State!="RETIRE_PENDING"||original.Capacity().UsedBytes!=0{t.Fatal("partial state",pending,e)}
 for _,out:=range outputs{if stores[out.admission.CommitmentID].Capacity().UsedBytes==0{t.Fatal("derivative prematurely retired")}}
 if _,e=os.Stat(dir);e!=nil{t.Fatal(e)}
 // Restart without publication composition must not invoke legacy original-only retirement.
 u.publication=nil
 if e=s.ConfigureScopedUploads(u);e!=nil{t.Fatal(e)}
 call("POST","/v1/uploads/"+upload+"/retire","wallet-1",struct{}{},503)
 if _,e=u.Reconcile(ctx,later);e!=nil{t.Fatal(e)}
 preserved,e:=u.load(upload);if e!=nil||preserved.View.State!="RETIRE_PENDING"||preserved.Deletion.DerivativesRetired{t.Fatal("restart downgraded deletion",e)}
 // Reconstruct owner service and runtime journal after interrupted retirement.
 restored:=&CanonicalDerivativeRuntime{uploads:u,root:root,chain:&dt09FixtureChain{}}
 for _,out:=range outputs{out.retired.Store(true)}
 // The managed owner startup must run actual reconciliation without a request.
 lifecycle,stop:=context.WithTimeout(ctx,5*time.Second);defer stop()
 reports:=make(chan error,1)
 e=RunVideoPublicationOwner(lifecycle,s,u,restored,dt08word(14998),time.Minute,func(life context.Context,h http.Handler)error{
  ticker:=time.NewTicker(10*time.Millisecond);defer ticker.Stop()
  for {select{case err:=<-reports:return err;case <-life.Done():return life.Err();case <-ticker.C:
   req:=httptest.NewRequest("GET",path+"/deletion",nil);req.Header.Set("Authorization","Bearer wallet-1")
   w:=httptest.NewRecorder();h.ServeHTTP(w,req)
   var result api.Envelope[api.DeletionView]
   if w.Code==200&&json.Unmarshal(w.Body.Bytes(),&result)==nil&&result.Data.State=="RETIRED"{return nil}
  }}
 },func(err error){select{case reports<-err:default:}});if e!=nil{t.Fatal("managed owner reconciliation",e)}
 if _,e=u.Reconcile(ctx,later);e!=nil{t.Fatal("replay",e)}
 for _,out:=range outputs{if stores[out.admission.CommitmentID].Capacity().UsedBytes!=0{t.Fatal("derivative store retained")}}
 if _,e=os.Stat(dir);!os.IsNotExist(e){t.Fatal("local artifacts retained",e)}
 done:=view("GET",path+"/deletion","wallet-1",nil,200)
 if done.State!="RETIRED"||!done.OriginalRetired||!done.DerivativesRetired||!done.LocalArtifactsRemoved||!done.ImmutableRecordsRetained{t.Fatal(done)}
 call("GET",path+"/export","wallet-1",nil,200)
 call("GET",path+"/export","wallet-0",nil,403)
 final,e:=u.load(upload);if e!=nil{t.Fatal("tombstone missing",e)}
 final.Deletion.OriginalRetired=false;if validDeletionRecord(final){t.Fatal("inconsistent retirement receipt accepted")}
}
