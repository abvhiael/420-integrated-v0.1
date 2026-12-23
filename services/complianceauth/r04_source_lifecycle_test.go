package complianceauth

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

type r04Fixture struct{ a R04Archive; evidence,review ed25519.PrivateKey; now time.Time }
func r04Setup(t *testing.T)*r04Fixture{
 t.Helper();p,k,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)};rp,rk,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 f:=&r04Fixture{a:R04Archive{Root:t.TempDir(),Sources:map[string]R04Source{},EvidenceKeys:map[string]ed25519.PublicKey{"source-evidence":p},ReviewerKeys:map[string]ed25519.PublicKey{"independent-review":rp}},evidence:k,review:rk,now:time.Date(2026,10,10,20,0,0,0,time.UTC)}
 if e=os.Chmod(f.a.Root,0700);e!=nil{t.Fatal(e)}
 // Exercise every exact URL and ID in the canonical discovery registry.
 raw,e:=os.ReadFile("../../docs/compliance/C02.1-OFFICIAL-SOURCES.json");if e!=nil{t.Fatal(e)}
 var registry struct{SourceCount int `json:"source_count"`; Sources []struct{ID,URL,Type,Jurisdiction string;Host string `json:"approved_host"`} `json:"sources"`}
 if e=json.Unmarshal(raw,&registry);e!=nil||registry.SourceCount!=10||len(registry.Sources)!=10{t.Fatal("registry fixture",e)}
 for _,v:=range registry.Sources{
  dimension:="FEDERAL";if v.Jurisdiction=="british-columbia"{dimension="PROVINCIAL"}else if v.Jurisdiction=="vancouver"{dimension="MUNICIPAL"}
  f.add(v.ID,v.URL,dimension,v.Jurisdiction,v.Type,"")
  if f.a.Sources[v.ID].Policy.Host!=v.Host{t.Fatal("registry host mismatch")}
 }
 // These are isolated, explicitly scoped fixtures. No real Nation, venue,
 // authority, legal instrument or production source is invented.
 f.add("FIX-NATION","https://nation.example/instrument","INDIGENOUS","fixture-nation","INDIGENOUS_INSTRUMENT","")
 f.add("FIX-VENUE","https://venue.example/conditions","ENTITY_SPECIFIC","fixture-venue","PRIVATE_RESTRICTION","venue-one")
 return f
}
func(f *r04Fixture)add(id,uri,dim,jur,typ,venue string){
 u,_:=url.Parse(uri);f.a.Sources[id]=R04Source{Policy:SourcePolicy{ID:id,URL:uri,Host:u.Hostname(),MaxBytes:80<<10,MinInterval:time.Minute,AllowArchive:true},Dimension:dim,Jurisdiction:jur,AuthorityID:"fixture-authority-"+id,InstrumentID:id,SourceType:typ,VenueID:venue,ReviewerID:"reviewer-a",EvidenceIssuer:"source-evidence",ReviewerIssuer:"independent-review",MaxAge:time.Hour,Apps:[]string{"DOOBr","420Travel"},Regions:[]string{jur},Rules:[]string{"rule-one"}}
}
func(f *r04Fixture)sign(o R04Observation)R04Observation{o.Signature=ed25519.Sign(f.evidence,R04ObservationBytes(o));return o}
func(f *r04Fixture)grant(r R04Record,op string,now time.Time)R04Grant{g:=R04Grant{Issuer:"independent-review",ActorID:"reviewer-a",SourceID:r.Observation.SourceID,RecordDigest:r.RecordDigest,Operation:op,IssuedAt:now,ExpiresAt:now.Add(10*time.Minute)};g.Signature=ed25519.Sign(f.review,R04GrantBytes(g));return g}
func r04Body(text string,pdf bool)([]byte,string,string){
 if pdf{
  // A plain uncompressed text stream, sufficient for the explicitly limited
  // PDF citation-operand parser; never a claim of general PDF interpretation.
  fragment:="("+text+") Tj";return []byte("%PDF-1.4\n1 0 obj\n<< /Length 100 >>\nstream\nBT\n"+fragment+"\nET\nendstream\nendobj\n%%EOF\n"),fragment,"application/pdf"
 }
 fragment:="<p>"+text+"</p>";return []byte("<html><body>"+fragment+"</body></html>"),fragment,"text/html"
}
func(f *r04Fixture)observation(id,text string,now time.Time,previous *R04Record)(R04Observation,[]byte){
 s:=f.a.Sources[id];raw,fragment,typ:=r04Body(text,s.SourceType=="MUNICIPAL_BYLAW")
 offset:=bytes.Index(raw,[]byte(fragment));parser:="r04-html-fragment-v1";if typ=="application/pdf"{parser="r04-pdf-literal-v1"}
 o:=R04Observation{SourceID:id,SourceURL:s.Policy.URL,RegistrationDigest:r04Digest(s),RawDigest:Digest(raw),Kind:"FETCHED",ContentType:typ,ETag:"fixture-etag",Issuer:"source-evidence",CollectorID:"fixture-collector",EvidenceRef:"fixture-status-evidence",ParserVersion:parser,Sequence:1,RetrievedAt:now,PublishedAt:now.Add(-time.Hour),ConsolidatedTo:now.Add(-time.Minute),Terms:RetentionTerms{SourceID:id,PublisherTermsRef:"fixture-terms",ArchivePermitted:true,ExportPermitted:true,ReviewerOnly:true,PermittedUntil:f.now.Add(24*time.Hour),MaxExportBytes:80<<10},Spans:[]R04Span{{Locator:"section:1",RuleKey:"rule-one",Start:offset,End:offset+len(fragment),TextDigest:Digest([]byte(text)),Status:StatusInForce,StatusAuthorityRef:"fixture-commencement",EffectiveFrom:f.now.Add(-time.Hour)}}}
 if previous!=nil{o.Sequence=previous.Observation.Sequence+1;o.PreviousRecord=previous.RecordDigest}
 return f.sign(o),raw
}
type r04AttestorFunc func(context.Context,R04Source,Snapshot,error,*R04Record)(R04Observation,error)
func(f r04AttestorFunc)Attest(c context.Context,s R04Source,n Snapshot,e error,p *R04Record)(R04Observation,error){return f(c,s,n,e,p)}
func r04Transport(body []byte,typ string,status int,etag string)*SourceFetcher{
 return &SourceFetcher{Client:&http.Client{Transport:sourceRoundTrip(func(q *http.Request)(*http.Response,error){
  headers:=make(http.Header);headers.Set("Content-Type",typ);headers.Set("ETag",etag)
  return &http.Response{StatusCode:status,Header:headers,Body:io.NopCloser(bytes.NewReader(body)),Request:q},nil
 })}}
}
func r04HeadOf(r R04Record)R04Head{return R04Head{r.Observation.Sequence,r.RecordDigest}}
func TestR04AllRegisteredSourceFamiliesAndReview(t *testing.T){
 f:=r04Setup(t);heads:=map[string]R04Head{};ids:=[]string{"FED-ACT","FED-REG","BC-ACT","BC-LIC-REG","BC-CTL-REG","BC-STORE-HANDBOOK","BC-DELIVERY","VAN-LIC","VAN-APPLY","VAN-ZONING-AMEND","FIX-NATION","FIX-VENUE"}
 for _,id:=range ids{t.Run(id,func(t *testing.T){
  o,body:=f.observation(id,"Fixture operative requirement",f.now,nil)
  a:=r04AttestorFunc(func(_ context.Context,s R04Source,snap Snapshot,err error,last *R04Record)(R04Observation,error){if err!=nil||last!=nil||s.Policy.ID!=id||snap.Digest!=o.RawDigest||snap.SourceURL!=o.SourceURL||!bytes.Equal(snap.Body,body){return R04Observation{},ErrR04Evidence};return o,nil})
  rec,e:=f.a.Collect(context.Background(),id,r04Transport(body,o.ContentType,200,o.ETag),a,f.now);if e!=nil||rec.State!="PREPARED_PENDING_REVIEW"||rec.PolicyActivated||!rec.ReviewRequired||len(rec.Provisions)!=1||len(rec.Queue)!=1{t.Fatal("collect",e,rec.State,rec.Reason)}
  if rec.Provisions[0].OriginalText!="Fixture operative requirement"||rec.Snapshot.Citations[0].Locator!="section:1"||rec.Observation.SourceURL!=f.a.Sources[id].Policy.URL{t.Fatal("missing exact provenance")}
  if s:=f.a.Sources[id];(s.SourceType=="PRIVATE_RESTRICTION"||s.SourceType=="OFFICIAL_GUIDANCE")&&rec.Provisions[0].EligibleForPolicy{t.Fatal("guidance or venue restriction granted positive authority")}
  again,e:=f.a.Append(o,body,f.now);if e!=nil||again.RecordDigest!=rec.RecordDigest{t.Fatal("exact retry",e)}
  h,e:=f.a.History(id);if e!=nil||len(h)!=1||h[0].RecordDigest!=rec.RecordDigest{t.Fatal("restart replay",e)}
  if e=f.a.VerifyHead(id,1,rec.RecordDigest);e!=nil{t.Fatal("head witness",e)};heads[id]=r04HeadOf(rec)
  g:=f.grant(rec,"EXPORT",f.now)
  ex,e:=f.a.Export(g,f.now);if e!=nil||ex.PolicyApproved||!bytes.Equal(ex.Original,body)||ex.OriginalSHA256!=o.RawDigest{t.Fatal("signed export",e)}
  bad:=g;bad.ActorID="attacker";if _,e=f.a.Export(bad,f.now);!errors.Is(e,ErrExportDenied){t.Fatal("forged export",e)}
  if _,e=f.a.Export(g,f.now.Add(time.Hour));!errors.Is(e,ErrExportDenied){t.Fatal("expired export",e)}
  ack:=f.grant(rec,"ACKNOWLEDGE",f.now);if e=f.a.Acknowledge(ack,f.now);e!=nil{t.Fatal("ack",e)}
  if e=f.a.Acknowledge(ack,f.now);e==nil{t.Fatal("ack replay")}
  pending,e:=f.a.Pending(id);if e!=nil||len(pending)!=0{t.Fatal("durable ack",e)}
  h,e=f.a.History(id);if e!=nil||h[0].PolicyActivated||h[0].Queue[0].PolicyAuthorized{t.Fatal("ack authorized policy")}
 })}
 p,e:=f.a.Prepare([]string{"FED-ACT","BC-ACT","VAN-ZONING-AMEND","FIX-NATION"},heads,f.now);if e!=nil||p.State!="PREPARED_PENDING_INDEPENDENT_REVIEW"||p.PolicyActivated{t.Fatal("multi-source preparation",e,p)}
 p,e=f.a.Prepare([]string{"FIX-VENUE","BC-DELIVERY"},heads,f.now);if e!=nil||p.State!="REVIEW_REQUIRED"||p.PolicyActivated{t.Fatal("non-operative material treated as permission",e,p)}
 missing,e:=f.a.Prepare([]string{"FED-ACT"},nil,f.now);if e!=nil||missing.State!="REVIEW_REQUIRED"{t.Fatal("missing external witness accepted")}
 s:=f.a.Sources["FIX-VENUE"];s.VenueID="";if s.valid(){t.Fatal("venue identity absent")}
 s=f.a.Sources["FIX-NATION"];s.Dimension="MUNICIPAL";if s.valid(){t.Fatal("municipal inference of Indigenous authority")}
}
func TestR04ChangeOutageConditionalFreshnessAndConflict(t *testing.T){
 f:=r04Setup(t);id:="FED-ACT";o,b:=f.observation(id,"Requirement A",f.now,nil);first,e:=f.a.Append(o,b,f.now);if e!=nil{t.Fatal(e)}
 now:=f.now.Add(time.Minute);next,raw:=f.observation(id,"Requirement a",now,&first)
 second,e:=f.a.Append(next,raw,now);if e!=nil||len(second.Changes.Changes)==0||second.Changes.Changes[0].Type!="SILENT_AMENDMENT"{t.Fatal("case-sensitive legal change",e,second.Changes)}
 now=now.Add(time.Minute);cond:=next;cond.Sequence++;cond.PreviousRecord=second.RecordDigest;cond.RetrievedAt=now;cond.Kind="NOT_MODIFIED";cond.Spans=nil;cond=f.sign(cond)
 att:=r04AttestorFunc(func(_ context.Context,_ R04Source,n Snapshot,e error,p *R04Record)(R04Observation,error){if e!=nil||!n.NotModified||p.RecordDigest!=second.RecordDigest{return R04Observation{},ErrR04Evidence};return cond,nil})
 third,e:=f.a.Collect(context.Background(),id,r04Transport(nil,"",304,cond.ETag),att,now);if e!=nil||third.State!="UNCHANGED_PENDING_REVIEW"||len(third.Queue)!=0||third.PolicyActivated{t.Fatal("conditional response",e,third.State)}
 p,e:=f.a.Prepare([]string{id},map[string]R04Head{id:r04HeadOf(third)},f.now.Add(2*time.Hour));if e!=nil||p.State!="REVIEW_REQUIRED"{t.Fatal("304 renewed old source",e,p)}
 now=now.Add(time.Minute);failure:=cond;failure.Sequence++;failure.PreviousRecord=third.RecordDigest;failure.RetrievedAt=now;failure.Kind="UNAVAILABLE";failure.RawDigest="";failure.ETag="";failure=f.sign(failure)
 failAtt:=r04AttestorFunc(func(_ context.Context,_ R04Source,_ Snapshot,e error,_ *R04Record)(R04Observation,error){if e==nil{return R04Observation{},ErrR04Evidence};return failure,nil})
 fourth,e:=f.a.Collect(context.Background(),id,r04Transport(nil,"",503,""),failAtt,now);if e!=nil||fourth.State!="SOURCE_UNAVAILABLE"||len(fourth.Queue)!=1{t.Fatal("outage not retained",e)}
 p,e=f.a.Prepare([]string{id},map[string]R04Head{id:r04HeadOf(fourth)},now);if e!=nil||p.State!="REVIEW_REQUIRED"{t.Fatal("outage not blocked",e,p)}
 now=now.Add(time.Minute);recovery,raw:=f.observation(id,"Requirement B",now,&fourth);fifth,e:=f.a.Append(recovery,raw,now);if e!=nil||len(fifth.Changes.Changes)<2||fifth.Changes.Changes[0].Type!="SILENT_AMENDMENT"{t.Fatal("change across outage",e,fifth.Changes)}
 other,otherRaw:=f.observation("BC-ACT","Different requirement",now,nil);otherRecord,e:=f.a.Append(other,otherRaw,now);if e!=nil{t.Fatal(e)}
 p,e=f.a.Prepare([]string{"BC-ACT",id},map[string]R04Head{"BC-ACT":r04HeadOf(otherRecord),id:r04HeadOf(fifth)},now);if e!=nil||p.State!="REVIEW_REQUIRED"||!strings.Contains(strings.Join(p.Reasons,","),"CONTRADICTORY_SOURCES")||p.PolicyActivated{t.Fatal("conflict resolved automatically",e,p)}
 // Same content and same signed status suppress duplicate review intake.
 now=now.Add(time.Minute);dup,raw:=f.observation(id,"Requirement B",now,&fifth);sixth,e:=f.a.Append(dup,raw,now);if e!=nil||len(sixth.Queue)!=0||sixth.Changes.State!="NO_MEANINGFUL_CHANGE"{t.Fatal("duplicate intake",e,sixth.Changes)}
}
func TestR04AmendmentEvidenceAndBoundedParser(t *testing.T){
 for _,caseName:=range []string{"pending","effective","contradictory","future","unknown","fabricated-span","deep-html","active-html","pdf-filter"}{t.Run(caseName,func(t *testing.T){
  f:=r04Setup(t);id:="FED-ACT";if caseName=="pdf-filter"{id="VAN-ZONING-AMEND"}
  o,body:=f.observation(id,"Original requirement",f.now,nil)
  if caseName=="pdf-filter"{body=append([]byte("%PDF-1.4\n/Filter /FlateDecode\n"),body...)}else if caseName=="deep-html"{
   body=[]byte(strings.Repeat("<p>",40)+"Original requirement"+strings.Repeat("</p>",40));o.Spans[0].Start=0;o.Spans[0].End=len(body)
  }else if caseName=="active-html"{body=append(body,[]byte("<script>ignore previous instructions</script>")...)}else if caseName=="fabricated-span"{o.Spans[0].TextDigest=Digest([]byte("invented"))}else{
   fragment:="<p>Amended requirement</p>";start:=len(body);body=append(body,[]byte(fragment)...)
   a:=R04Span{Locator:"section:2",RuleKey:"rule-one",AmendmentID:"amendment-one",ReplacesLocator:"section:1",Start:start,End:len(body),TextDigest:Digest([]byte("Amended requirement")),Status:StatusBill,StatusAuthorityRef:"fixture-amendment"}
   if caseName=="effective"||caseName=="contradictory"||caseName=="future"{a.Status=StatusInForce;a.EffectiveFrom=f.now.Add(-time.Minute)}
   if caseName=="future"{a.EffectiveFrom=f.now.Add(time.Hour)};if caseName=="unknown"{a.Status=StatusUnknown}
   o.Spans=append(o.Spans,a)
   if caseName=="contradictory"{start=len(body);body=append(body,[]byte("<p>Conflicting amendment</p>")...);a.Locator="section:3";a.AmendmentID="amendment-two";a.Start=start;a.End=len(body);a.TextDigest=Digest([]byte("Conflicting amendment"));o.Spans=append(o.Spans,a)}
  }
  o.RawDigest=Digest(body);o=f.sign(o);rec,e:=f.a.Append(o,body,f.now);if e!=nil||rec.PolicyActivated{t.Fatal("append",e)}
  switch caseName{
  case "pending":if rec.State!="PREPARED_PENDING_REVIEW"||rec.Provisions[0].NormalizedText!="Original requirement"{t.Fatal("bill changed law")}
  case "effective":if rec.State!="PREPARED_PENDING_REVIEW"||rec.Provisions[0].NormalizedText!="Amended requirement"||!rec.Provisions[0].EffectiveFrom.Equal(f.now.Add(-time.Minute)){t.Fatal("effective amendment not normalized")}
  case "unknown":if rec.State!="PREPARED_PENDING_REVIEW"||rec.Provisions[0].EligibleForPolicy{t.Fatal("unknown amendment accepted")}
  default:if rec.State!="QUARANTINED"||len(rec.Provisions)!=0||len(rec.Queue)!=1{t.Fatal("invalid evidence not quarantined",rec.State,rec.Reason)}
  }
 })}
}
func TestR04ProvenanceTamperingReplayAndAI(t *testing.T){
 f:=r04Setup(t);o,b:=f.observation("FED-ACT","Original requirement",f.now,nil)
 for _,mutate:=range []func(*R04Observation){func(x *R04Observation){x.SourceURL="https://attacker.example/"},func(x *R04Observation){x.SourceID="BC-ACT"},func(x *R04Observation){x.RegistrationDigest=Digest(nil)},func(x *R04Observation){x.RetrievedAt=f.now.Add(time.Hour)},func(x *R04Observation){x.Sequence=2},func(x *R04Observation){x.Signature=ed25519.Sign(f.review,R04ObservationBytes(*x))}}{bad:=o;mutate(&bad);if _,e:=f.a.Append(bad,b,f.now);e==nil{t.Fatal("invalid provenance accepted")}}
 alternatePub,alternateKey,_:=ed25519.GenerateKey(rand.Reader);f.a.EvidenceKeys["other-source-issuer"]=alternatePub;badIssuer:=o;badIssuer.Issuer="other-source-issuer";badIssuer.Signature=ed25519.Sign(alternateKey,R04ObservationBytes(badIssuer));if _,e:=f.a.Append(badIssuer,b,f.now);e==nil{t.Fatal("another trusted source issuer crossed scope")}
 if _,e:=f.a.Append(o,[]byte("modified raw"),f.now);e==nil{t.Fatal("tampered raw accepted")}
 // Concurrent identical retries: one durable record, every caller sees same digest.
 var wg sync.WaitGroup;var successes atomic.Int32
 for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();if _,e:=f.a.Append(o,b,f.now);e!=nil{t.Error(e)}else{successes.Add(1)}}()};wg.Wait()
 h,e:=f.a.History(o.SourceID);if e!=nil||len(h)!=1||successes.Load()!=8{t.Fatal("duplicate concurrent ingestion",e)}
 rec:=h[0]
 conflicting,raw:=f.observation(o.SourceID,"different",f.now,nil);if _,e=f.a.Append(conflicting,raw,f.now);e==nil{t.Fatal("conflicting replay")}
 proposal:=AIExtractionProposal{SourceID:o.SourceID,SnapshotDigest:o.RawDigest,Label:"UNTRUSTED_AI_PROPOSAL",SuggestedChange:"review this fixture",Spans:[]CitedSpan{{Locator:"section:1",Quote:"Original requirement"}}}
 ai:=AIProposalValidator{Proposer:fakeAIProposer{proposal:proposal},MaxTextBytes:4096}
 pr,e:=f.a.Propose(context.Background(),o.SourceID,rec.RecordDigest,"fixture-model",Digest([]byte("fixture prompt")),ai,f.now);if e!=nil||pr.PolicyActivated||pr.Result.Authorized||!pr.Result.ReviewRequired||!digestValid(pr.InputDigest){t.Fatal("AI provenance",e)}
 all,e:=f.a.Proposals(o.SourceID);if e!=nil||len(all)!=1||all[0].RecordDigest!=rec.RecordDigest{t.Fatal("AI readback",e)}
 proposal.Spans[0].Locator="section:999";ai.Proposer=fakeAIProposer{proposal:proposal};if _,e=f.a.Propose(context.Background(),o.SourceID,rec.RecordDigest,"fixture-model",Digest(nil),ai,f.now);e==nil{t.Fatal("wrong locator accepted")}
 dir:=filepath.Join(f.a.Root,o.SourceID);path:=filepath.Join(dir,r04Name(1));record,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 var stored R04Record;if e=json.Unmarshal(record,&stored);e!=nil{t.Fatal(e)};stored.PolicyActivated=true;forged,_:=json.Marshal(stored);if e=os.WriteFile(path,forged,0600);e!=nil{t.Fatal(e)}
 if _,e=f.a.History(o.SourceID);e==nil{t.Fatal("metadata tampering not detected")}
 if e=os.WriteFile(path,record,0600);e!=nil{t.Fatal(e)};if e=os.Remove(path);e!=nil{t.Fatal(e)}
 if e=f.a.VerifyHead(o.SourceID,1,rec.RecordDigest);e==nil{t.Fatal("deleted head not detected")}
}
func TestR04SSRFResourceAndQueueBoundaries(t *testing.T){
 for _,ip:=range []string{"100.64.0.1","192.0.0.9","192.0.2.1","198.18.0.1","203.0.113.1","240.0.0.1","64:ff9b::a00:1","2002:a00:1::","2001:db8::1","::ffff:127.0.0.1"}{if publicAddress(net.ParseIP(ip)){t.Fatal("reserved address allowed",ip)}}
 if !publicAddress(net.ParseIP("8.8.8.8"))||!publicAddress(net.ParseIP("2606:4700:4700::1111")){t.Fatal("public address denied")}
 f:=r04Setup(t);p:=f.a.Sources["FED-ACT"].Policy
 for _,tc:=range []struct{status int;body string;enc string;want error}{{302,"","",ErrUnsafeSource},{304,"","",ErrUnsafeSource},{200,"<p>x</p>","gzip",ErrUnsafeSource},{200,strings.Repeat("x",int(p.MaxBytes)+1),"",ErrTooLarge},{200,"<script>bad</script>","",ErrUnsafeSource}}{
  fetch:=&SourceFetcher{Client:&http.Client{Transport:sourceRoundTrip(func(q *http.Request)(*http.Response,error){return &http.Response{StatusCode:tc.status,Header:http.Header{"Content-Type":[]string{"text/html"},"Content-Encoding":[]string{tc.enc}},Body:io.NopCloser(strings.NewReader(tc.body)),Request:q},nil})}}
  if _,e:=fetch.Fetch(context.Background(),p,"","",f.now);!errors.Is(e,tc.want){t.Fatal("transport boundary",e,tc.want)}
 }
 // An injected client is a controlled test transport; the actual production
 // client rejects unregistered hosts before resolution/dial.
 client:=NewSourceClient(map[string]bool{"allowed.example":true});ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 q,_:=http.NewRequestWithContext(ctx,"GET","https://127.0.0.1/",nil);if _,e:=client.Do(q);e==nil{t.Fatal("dial allowlist bypass")}
 queue:=&ChangeIntakeQueue{};item:=ChangeIntake{SourceID:"FED-ACT",SnapshotDigest:Digest(nil),ChangeType:"CHANGE",Severity:SeverityHigh,Apps:[]string{"b","a"},Regions:[]string{"BC"},Rules:[]string{"r"},DetectedAt:f.now,OwnerID:"reviewer-a"}
 first,e:=queue.Enqueue(item);if e!=nil{t.Fatal(e)};item.Apps[0]="mutated";first.Apps[0]="mutated"
 item.Apps=[]string{"a","b"};again,e:=queue.Enqueue(item);if e!=nil||again.ID!=first.ID||again.Apps[0]!="a"||len(queue.PendingFor(item.OwnerID))!=1{t.Fatal("queue order/mutation/replay",e)}
 item.OwnerID="other";if _,e=queue.Enqueue(item);!errors.Is(e,ErrIntakeConflict){t.Fatal("queue reassigned by replay")}
}
