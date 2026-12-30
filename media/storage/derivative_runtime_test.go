//go:build ss07_canonical_fixture

package storage

import (
 "context"
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "net/http/httptest"
 "strings"
 "github.com/420integrated/420-integrated/media/api"
 "encoding/hex"
 "errors"
 "os"
 "path/filepath"
 "strconv"
 "testing"
 "time"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/authority"
 medianode "github.com/420integrated/420-integrated/media/node"
 "github.com/420integrated/420-integrated/media/node/mediaprocessor"
 "github.com/420integrated/420-integrated/media/security"
)

type dt09FixtureChain struct{ job medianode.Job; submitted [32]byte; denyFunding bool; finalized bool; submits int; loseAck bool }
func(c *dt09FixtureChain) VerifyBoundJob(_ context.Context,j medianode.Job)error{if c.denyFunding||j.ID!=c.job.ID||j.FundedAmount!=c.job.FundedAmount{return ErrAccessDenied};return nil}
func(c *dt09FixtureChain) PendingJobs(context.Context)([]medianode.Job,error){return nil,nil}
func(c *dt09FixtureChain) AcceptJob(context.Context,[32]byte)error{return errors.New("unexpected accept")}
func(c *dt09FixtureChain) RefreshJob(_ context.Context,id [32]byte)(medianode.Job,error){if id!=c.job.ID{return medianode.Job{},ErrAccessDenied};return c.job,nil}
func(c *dt09FixtureChain) MarkRunning(context.Context,[32]byte)error{return errors.New("unexpected mark")}
func(c *dt09FixtureChain) CommitResult(_ context.Context,id,ref [32]byte)error{if id!=c.job.ID||ref==([32]byte{}){return ErrAccessDenied};c.submitted=ref;c.submits++;if c.loseAck{return errors.New("lost acknowledgement")};return nil}
func(c *dt09FixtureChain) ObserveResult(_ context.Context,id,ref [32]byte)(bool,error){if id!=c.job.ID{return false,ErrAccessDenied};if c.submitted!=([32]byte{})&&c.submitted!=ref{return false,ErrDependencyMismatch};return c.finalized&&c.submitted==ref,nil}
type dt09CleanScanner struct{}
func(dt09CleanScanner) Scan(_ context.Context,i security.Inspection)(security.ScanResult,error){if i.SizeBytes==0{return security.ScanResult{},security.ErrInvalidMedia};return security.ScanResult{Verdict:security.ScanClean,ScannerID:"qualified-fixture"},nil}

// Reuse the actual DT08 canonical provider fixture and its durable upload.
// The job state and Rights records here are explicit qualification fixtures.
func qualifyDT09CanonicalDerivatives(t *testing.T,u *ScopedVideoUploads,sourceID string,source *dt08Placement,add func(*dt08Placement),rights dt08Rights){
 t.Helper()
 image:=os.Getenv("DT09_CODEC_IMAGE");if image==""{t.Skip("requires immutable codec fixture")}
 root:=t.TempDir();if err:=os.Chmod(root,0700);err!=nil{t.Fatal(err)}
 cfg:=mediaprocessor.IsolatedConfig{Root:root,Image:image,User:strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid()),CPUs:1,Pids:64,MemoryBytes:512<<20,TempBytes:16<<20,MaxInputBytes:16<<20,MaxOutputBytes:16<<20,MaxMediaSeconds:30}
 chain:=&dt09FixtureChain{job:medianode.Job{ID:dt08word(9011),InputRef:word(sourceID),Requester:source.wallet,OperatorID:dt08word(9012),Status:medianode.JobRunning,MaxSpend:100,FundedAmount:100,Deadline:time.Now().Add(5*time.Minute)}}
 rt,err:=NewCanonicalDerivativeRuntime(u,chain,chain.job.OperatorID,cfg,dt09CleanScanner{},chain);if err!=nil{t.Fatal(err)}
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 chain.job.FundedAmount=0
 if _,err=rt.Generate(ctx,chain.job.ID);err==nil{t.Fatal("unfunded source admitted")}
 chain.job.FundedAmount=100
 chain.denyFunding=true
 if _,err=rt.Generate(ctx,chain.job.ID);err==nil{t.Fatal("unverified Compute binding admitted")}
 chain.denyFunding=false
 chain.job.Requester=dt08wallet(dt08word(9999))
 if _,err=rt.Generate(ctx,chain.job.ID);err==nil{t.Fatal("foreign source admitted")}
 chain.job.Requester=source.wallet
 set,err:=rt.Generate(ctx,chain.job.ID);if err!=nil{t.Fatal(err)}
 if len(set.Items)!=3||set.SourceSHA256!=source.admission.Digest||chain.submitted!=([32]byte{}){t.Fatal("invalid staging receipt")}
 restored,err:=NewCanonicalDerivativeRuntime(u,chain,chain.job.OperatorID,cfg,dt09CleanScanner{},chain);if err!=nil{t.Fatal(err)}
 replay,err:=restored.Generate(ctx,chain.job.ID);if err!=nil||replay.EvidenceSHA256!=set.EvidenceSHA256{t.Fatal("restart receipt mismatch",err)}
 var plans []DerivativePlacement
 for i,item:=range set.Items{
  data,err:=os.ReadFile(item.Path);if err!=nil{t.Fatal(err)}
  p:=dt08new(5000+uint64(i)*100,data,time.Now())
  p.wallet=source.wallet;p.agreement[0]=source.agreement[0];p.manifest[0]=source.agreement[0]
  add(p)
  sid,rid:=word(p.admission.RightsSubject),word(p.admission.RightID)
  rights.subjects[sid]=authority.RightsSubject{Controller:p.wallet,ProvenanceHash:word(item.SHA256)}
  rights.rights[rid]=authority.Right{SubjectID:sid,Holder:p.wallet,Effective:true}
  plans=append(plans,DerivativePlacement{Kind:item.Kind,Placement:placement(scopedRecord{Admission:p.admission,Wallet:p.wallet}),Rights:authority.Binding{SubjectID:sid,RightID:rid,ProvenanceHash:word(item.SHA256)}})
 }
 invalid:=append([]DerivativePlacement(nil),plans...)
 invalid[0].Rights.ProvenanceHash=dt08word(99)
 if _,err=rt.CommitConfirmed(ctx,chain.job.ID,invalid);err==nil||chain.submitted!=([32]byte{}){t.Fatal("invalid provenance submitted")}
 // Revoked output rights must block all canonical result submission.
 rid:=plans[1].Rights.RightID;old:=rights.rights[rid];revoked:=old;revoked.Effective=false;rights.rights[rid]=revoked
 if _,err=rt.CommitConfirmed(ctx,chain.job.ID,plans);err==nil||chain.submitted!=([32]byte{}){t.Fatal("revoked rights submitted")}
 rights.rights[rid]=old
 t.Run("DT10Publication",func(t *testing.T){
  // Start with a real stored source and an actual processed derivative set.
  // Canonical chain and Rights records are controlled qualification fixtures.
  rec,err:=u.load(sourceID);if err!=nil{t.Fatal(err)}
  asset:=rec.View.AssetID
  now:=time.Now().UTC()
  sessions:=dt08Sessions{
   "owner":security.SessionClaims{SessionID:"owner-session",Actor:source.wallet,Wallet:source.wallet,ChainID:u.ChainID,Network:u.Network,ExpiresAt:now.Add(time.Hour),Capabilities:map[string]bool{"media.upload":true,"media.playback":true}},
   "other":security.SessionClaims{SessionID:"other-session",Actor:dt08wallet(dt08word(999)),Wallet:dt08wallet(dt08word(999)),ChainID:u.ChainID,Network:u.Network,ExpiresAt:now.Add(time.Hour),Capabilities:map[string]bool{"media.upload":true,"media.playback":true}},
   "another":security.SessionClaims{SessionID:"another-session",Actor:source.wallet,Wallet:source.wallet,ChainID:u.ChainID,Network:u.Network,ExpiresAt:now.Add(time.Hour),Capabilities:map[string]bool{"media.upload":true,"media.playback":true}},
  }
  server:=&api.Server{Security:&api.SecurityConfig{Sessions:sessions,ExpectedChainID:u.ChainID,ExpectedNetwork:u.Network}}
  pub,err:=ConfigureVideoPublication(server,u,rt,dt08word(877));if err!=nil{t.Fatal(err)}
  pub.now=func()time.Time{return now}
  path:="/v1/publications/"+asset
  call:=func(method,path,token,rg string,body any)*httptest.ResponseRecorder{
   var data []byte;if body!=nil{data,_=json.Marshal(body)}
   req:=httptest.NewRequest(method,path,bytes.NewReader(data))
   if token!=""{req.Header.Set("Authorization","Bearer "+token)}
   if rg!=""{req.Header.Set("Range",rg)}
   w:=httptest.NewRecorder();server.Handler().ServeHTTP(w,req);return w
  }
  view:=func(w *httptest.ResponseRecorder,status string)api.PublicationView{
   t.Helper();var result api.Envelope[api.PublicationView]
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||result.Data.Status!=status{t.Fatalf("publication state %s: %d %s",status,w.Code,w.Body.String())};return result.Data
  }
  want:=func(w *httptest.ResponseRecorder,status int){t.Helper();if w.Code!=status{t.Fatalf("status %d want %d: %s",w.Code,status,w.Body.String())}}
  issue:=func(token string)api.PlaybackGrant{
   t.Helper();w:=call("GET",path+"/locator",token,"",nil);want(w,200)
   var grant api.Envelope[api.PlaybackGrant];if json.Unmarshal(w.Body.Bytes(),&grant)!=nil||grant.Data.Path==""{t.Fatal("missing grant")};return grant.Data
  }
  change:=func(action,visibility,job string,version uint64,token string)*httptest.ResponseRecorder{
   return call("POST",path,token,"",api.PublicationChange{Action:action,Visibility:visibility,JobID:job,Version:version})
  }
  draft:=rec;draft.View.State="RECEIVING";draft.View.Offset=0;if pub.view(ctx,draft).Status!="DRAFT"{t.Fatal("draft state")};draft.View.Offset=1;if pub.view(ctx,draft).Status!="PENDING"{t.Fatal("pending state")}
  view(call("GET",path,"owner","",nil),"PROCESSING")
  want(call("GET",path,"","",nil),404)
  want(change("publish","PUBLIC","",1,"owner"),409)
  want(change("attach","",dt08hex(chain.job.ID),1,"other"),403)
  version:=view(change("attach","",dt08hex(chain.job.ID),1,"owner"),"PROCESSING").Version
  want(change("publish","PUBLIC","",version,"owner"),409)
  chain.loseAck=true
  if _,err:=restored.CommitConfirmed(ctx,chain.job.ID,plans);!errors.Is(err,ErrResultPending){t.Fatal("unconfirmed result",err)}
  view(call("GET",path,"owner","",nil),"PROCESSING")
  chain.finalized=true;chain.job.Status=medianode.JobResultCommitted
  view(call("GET",path,"owner","",nil),"READY")
  version=view(change("publish","PUBLIC","",version,"owner"),"PUBLISHED").Version
  public:=issue("")
  list:=call("GET","/v1/publications","","",nil);want(list,200)
  if !strings.Contains(list.Body.String(),asset){t.Fatal("public publication absent")}
  t.Run("DT12ChannelShare",func(t *testing.T){
   channel:=call("GET","/v1/channel-publications/"+source.wallet,"","",nil);want(channel,200);if !strings.Contains(channel.Body.String(),asset){t.Fatal("creator item missing")}
   other:=call("GET","/v1/channel-publications/"+dt08wallet(dt08word(999)),"","",nil);want(other,200);if strings.Contains(other.Body.String(),asset){t.Fatal("foreign channel item")}
   share:=call("GET","/v1/ecosystem-shares/"+asset,"","",nil);want(share,200);if !strings.Contains(share.Body.String(),"/#/watch/"+asset)||strings.Contains(share.Body.String(),source.wallet){t.Fatal("share scope",share.Body.String())}
  })

  w:=call("GET",public.Path,"","bytes=1-15",nil);want(w,206)
  if w.Body.Len()!=15||w.Header().Get("Content-Range")!="bytes 1-15/"+strconv.FormatUint(rec.View.Size,10)||!strings.Contains(w.Header().Get("Cache-Control"),"no-store"){t.Fatal("range/cache contract",w.Header())}
  full:=call("GET",public.Path,"","",nil);want(full,200)
  sum:=sha256.Sum256(full.Body.Bytes());if uint64(full.Body.Len())!=rec.View.Size||hex.EncodeToString(sum[:])!=rec.Admission.Digest{t.Fatal("source mismatch")}
  want(call("HEAD",public.Path,"","",nil),200)
  want(call("GET",public.Path,"","bytes=0-1,3-5",nil),416)
  want(call("GET",public.Path,"","bytes=999999999-",nil),416)
  version=view(change("visibility","UNLISTED","",version,"owner"),"PUBLISHED").Version
  want(call("GET",public.Path,"","",nil),403)
  list=call("GET","/v1/publications","","",nil);want(list,200)
  if strings.Contains(list.Body.String(),asset){t.Fatal("unlisted publication leaked")}
  want(call("GET","/v1/ecosystem-shares/"+asset,"","",nil),404)
  unlisted:=issue("");want(call("GET",unlisted.Path,"","bytes=-10",nil),206)
  version=view(change("visibility","PRIVATE","",version,"owner"),"PUBLISHED").Version
  want(call("GET",unlisted.Path,"","",nil),403)
  want(call("GET",path,"other","",nil),404)
  want(call("GET",path+"/locator","other","",nil),403)
  list=call("GET","/v1/publications","","",nil);want(list,200)
  if strings.Contains(list.Body.String(),asset){t.Fatal("private publication leaked")}
  private:=issue("owner")
  want(call("GET",private.Path,"","",nil),403)
  want(call("GET",private.Path,"other","",nil),403)
  want(call("GET",private.Path,"another","",nil),403)
  want(call("GET",private.Path,"owner","bytes=0-10",nil),206)
  now=now.Add(3*time.Minute);want(call("GET",private.Path,"owner","",nil),403)
  private=issue("owner")
  old:=rights.rights[word(rec.Admission.RightID)];revoked:=old;revoked.Effective=false;rights.rights[word(rec.Admission.RightID)]=revoked
  want(call("GET",private.Path,"owner","",nil),403)
  view(call("GET",path,"owner","",nil),"UNAVAILABLE")
  rights.rights[word(rec.Admission.RightID)]=old
  view(call("GET",path,"owner","",nil),"PUBLISHED")
  liveRecord,e:=u.load(sourceID);if e!=nil{t.Fatal(e)};retiring:=liveRecord;retiring.View.State="RETIRE_PENDING";if e=u.save(retiring);e!=nil{t.Fatal(e)};want(call("GET",private.Path,"owner","",nil),403);if e=u.save(liveRecord);e!=nil{t.Fatal(e)}
  version=view(change("withdraw","","",version,"owner"),"UNAVAILABLE").Version
  want(call("GET",private.Path,"owner","",nil),403)
  want(change("publish","PUBLIC","",version,"owner"),409)
  // Reset only the fixture's new publication record; historical DT09 test
  // below still exercises the same completed journal and custody replay.
  rec.Publication=videoPublicationRecord{};if err=u.save(rec);err!=nil{t.Fatal(err)}
  chain.job.Status=medianode.JobRunning
  chain.submitted=[32]byte{};chain.finalized=false;chain.submits=0;chain.loseAck=false
  saved,e:=rt.load(chain.job.ID);if e!=nil{t.Fatal(e)}
  saved.SubmissionAttempted=false
  if e=rt.save(saved);e!=nil{t.Fatal(e)}
 })
 chain.loseAck=true
 if _,err=restored.CommitConfirmed(ctx,chain.job.ID,plans);!errors.Is(err,ErrResultPending)||chain.submits!=1{t.Fatal("lost acknowledgement did not retain intent",err)}
 recovered,err:=NewCanonicalDerivativeRuntime(u,chain,chain.job.OperatorID,cfg,dt09CleanScanner{},chain);if err!=nil{t.Fatal(err)}
 if _,err=recovered.CommitConfirmed(ctx,chain.job.ID,plans);!errors.Is(err,ErrResultPending)||chain.submits!=1{t.Fatal("ambiguous submission repeated",err)}
 chain.finalized=true
 chain.job.Status=medianode.JobResultCommitted
 result,err:=recovered.CommitConfirmed(ctx,chain.job.ID,plans);if err!=nil{t.Fatal(err)}
 if _,err=recovered.CommitConfirmed(ctx,chain.job.ID,plans);err!=nil||chain.submits!=1{t.Fatal("confirmed replay resubmitted",err)}
 if _,err=recovered.CommitConfirmed(ctx,chain.job.ID,invalid);err==nil{t.Fatal("altered replay admitted")}
 chain.job.Status=medianode.JobRunning
 if result.OutputRef==([32]byte{})||result.OutputRef!=chain.submitted||hex.EncodeToString(result.EvidenceHash[:])!=set.EvidenceSHA256{t.Fatal("canonical result mismatch")}
 again,err:=rt.CommitArtifacts(ctx,chain.job.ID,plans);if err!=nil||again.OutputRef!=result.OutputRef{t.Fatal("duplicate output",err)}
 // Verify actual provider readback from every canonical placement.
 for i,p:=range plans{
  data,_,err:=u.Provider.ReadStored(ctx,p.Placement);if err!=nil||uint64(len(data))!=set.Items[i].Size{t.Fatal("provider readback",err)}
 }
 // Tampering with a staged artifact after a successful receipt cannot
 // produce a second admitted result.
 if err=os.WriteFile(filepath.Clean(set.Items[0].Path),[]byte("changed"),0600);err!=nil{t.Fatal(err)}
 if _,err=rt.CommitArtifacts(ctx,chain.job.ID,plans);err==nil{t.Fatal("changed artifact admitted")}
}

var _ = provider.MediaPlacement{}
