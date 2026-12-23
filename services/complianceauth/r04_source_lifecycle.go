package complianceauth

// COMP-R04: independently attested source preparation, not policy approval.
// The archive is a bounded, append-only local implementation for controlled
// replay. Deployed immutable object storage and authority issuers remain C09.3.
import (
 "bytes"
 "context"
 "crypto/ed25519"
 "encoding/json"
 "encoding/xml"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"
 "unicode/utf8"
)

var ErrR04Evidence=errors.New("source evidence invalid or unavailable")
const r04MaxRaw=1<<20
const r04MaxRecord=4<<20
const r04MaxHistory=256
const r04MaxHistoryBytes=32<<20

type R04Source struct {
 Policy SourcePolicy
 Dimension,Jurisdiction,AuthorityID,InstrumentID,SourceType,VenueID,ReviewerID string
 EvidenceIssuer,ReviewerIssuer string
 MaxAge time.Duration
 Apps,Regions,Rules []string
}
func(s R04Source)valid()bool{
 if validateSource(s.Policy)!=nil||!s.Policy.AllowArchive||s.Policy.MaxBytes>r04MaxRaw||!c051Scope(s.Jurisdiction)||!c051Scope(s.AuthorityID)||!c051Scope(s.InstrumentID)||!c051Scope(s.ReviewerID)||!c051Scope(s.EvidenceIssuer)||!c051Scope(s.ReviewerIssuer)||s.EvidenceIssuer==s.ReviewerIssuer||s.MaxAge<time.Minute||s.MaxAge>48*time.Hour||!validateAffected(s.Apps)||!validateAffected(s.Regions)||!validateAffected(s.Rules){return false}
 switch s.Dimension {
 case "FEDERAL","PROVINCIAL":
  if s.VenueID!=""||s.SourceType=="MUNICIPAL_BYLAW"||s.SourceType=="INDIGENOUS_INSTRUMENT"||s.SourceType=="PRIVATE_RESTRICTION"{return false}
 case "MUNICIPAL":
  if s.VenueID!=""||s.SourceType!="MUNICIPAL_BYLAW"&&s.SourceType!="LICENCE_CONDITION"&&s.SourceType!="OFFICIAL_GUIDANCE"{return false}
 case "INDIGENOUS":
  if s.SourceType!="INDIGENOUS_INSTRUMENT"||s.VenueID!=""{return false}
 case "ENTITY_SPECIFIC":
  if !c051Scope(s.VenueID)||s.SourceType!="PRIVATE_RESTRICTION"&&s.SourceType!="LICENCE_CONDITION"{return false}
 default:return false
 }
 switch s.SourceType{case "STATUTE","REGULATION","MUNICIPAL_BYLAW","INDIGENOUS_INSTRUMENT","LICENCE_CONDITION","PRIVATE_RESTRICTION","OFFICIAL_GUIDANCE","AMENDMENT_COMMENCEMENT":return true}
 return false
}
func r04Digest(v any)string{b,_:=json.Marshal(v);return Digest(b)}
type R04Span struct {
 Locator,RuleKey,AmendmentID,ReplacesLocator,TextDigest,StatusAuthorityRef string
 Start,End int
 Status LegalStatus
 EffectiveFrom,EffectiveUntil time.Time
}
// The independent evidence issuer signs the raw digest, exact URL, source
// registration, ordered prior record, timestamp, extraction and legal-status
// evidence. A signature attests provenance, never permission to publish.
type R04Observation struct {
 SourceID,SourceURL,RegistrationDigest,PreviousRecord,RawDigest,Kind,ContentType,ETag,LastModified string
 Issuer,CollectorID,EvidenceRef,ParserVersion string
 Sequence uint64
 RetrievedAt,PublishedAt,ConsolidatedTo time.Time
 Spans []R04Span
 Terms RetentionTerms
 Signature []byte
}
func R04ObservationBytes(o R04Observation)[]byte{o.Signature=nil;b,_:=json.Marshal(o);return b}
type R04Record struct {
 Observation R04Observation
 Raw []byte
 RecordDigest string
 Snapshot SnapshotRecord
 Document SourceDocument
 Provisions []NormalizedProvision
 Changes ChangeReview
 Queue []ChangeIntake
 State,Reason string
 ReviewRequired,PolicyActivated bool
}
type R04Archive struct {
 Root string
 Sources map[string]R04Source
 EvidenceKeys map[string]ed25519.PublicKey
 ReviewerKeys map[string]ed25519.PublicKey
}
func(a R04Archive)source(id string)(R04Source,error){s,ok:=a.Sources[id];if !ok||id!=s.Policy.ID||!s.valid()||len(a.EvidenceKeys[s.EvidenceIssuer])!=32||len(a.ReviewerKeys[s.ReviewerIssuer])!=32||len(a.EvidenceKeys)==0||len(a.EvidenceKeys)>32||len(a.ReviewerKeys)==0||len(a.ReviewerKeys)>32{return s,ErrR04Evidence};for _,k:=range a.EvidenceKeys{if len(k)!=32{return s,ErrR04Evidence};for _,v:=range a.ReviewerKeys{if len(v)!=32||bytes.Equal(k,v){return s,ErrR04Evidence}}};return s,nil}
func r04Read(path string,limit int64)([]byte,error){
 st,e:=os.Lstat(path);if e!=nil{return nil,e};if !st.Mode().IsRegular()||st.Size()>limit{return nil,ErrR04Evidence}
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,limit+1));if e!=nil||int64(len(b))>limit{return nil,ErrR04Evidence};return b,nil
}
func(a R04Archive)dir(id string)(string,error){
 if !sourceIDPattern.MatchString(id)||!filepath.IsAbs(a.Root){return "",ErrR04Evidence}
 // Root is a pre-provisioned private directory, not a user-controlled path.
 st,e:=os.Lstat(a.Root);if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return "",ErrR04Evidence}
 p:=filepath.Join(a.Root,id)
 if e=os.Mkdir(p,0700);e!=nil&&!os.IsExist(e){return "",e}
 st,e=os.Lstat(p);if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return "",ErrR04Evidence};return p,nil
}
func r04Write(dir,name string,b []byte)error{
 if len(b)>r04MaxRecord{return ErrTooLarge}
 f,e:=os.CreateTemp(dir,".pending-");if e!=nil{return e};defer os.Remove(f.Name())
 if _,e=f.Write(b);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 // Link publishes a complete file and cannot overwrite a concurrent winner.
 if e=os.Link(f.Name(),filepath.Join(dir,name));e!=nil{return e}
 d,e:=os.Open(dir);if e!=nil{return e};defer d.Close();return d.Sync()
}
func r04Name(seq uint64)string{return fmt.Sprintf("%020d.json",seq)}
func r04HTML(fragment []byte)(string,error){
 // Parse bounded well-formed citation fragments, never execute markup or
 // resolve entities/network references. Unhandled markup quarantines.
 d:=xml.NewDecoder(io.MultiReader(strings.NewReader("<root>"),bytes.NewReader(fragment),strings.NewReader("</root>")))
 d.Entity=xml.HTMLEntity
 var b strings.Builder;depth,tokens:=0,0
 for{tok,e:=d.Token();if e==io.EOF{break};if e!=nil{return "",ErrR04Evidence};tokens++;if tokens>4096{return "",ErrR04Evidence}
  switch x:=tok.(type){
  case xml.StartElement:
   depth++;if depth>32{return "",ErrR04Evidence}
   switch strings.ToLower(x.Name.Local){case "script","iframe","object","embed","base","style","svg","math","meta","link","form":return "",ErrR04Evidence}
   for _,at:=range x.Attr{if strings.HasPrefix(strings.ToLower(at.Name.Local),"on"){return "",ErrR04Evidence}}
  case xml.EndElement:depth--
  case xml.CharData:if b.Len()+len(x)>32<<10{return "",ErrR04Evidence};b.Write(x)
  case xml.Directive,xml.ProcInst:return "",ErrR04Evidence
  }
 }
 if depth!=0||!utf8.ValidString(b.String()){return "",ErrR04Evidence};return strings.TrimSpace(b.String()),nil
}
func r04PDF(fragment []byte)(string,error){
 // Conservative PDF subset: an attested uncompressed ASCII text-show
 // operand. Never interpret JavaScript, compressed streams, fonts or images.
 s:=strings.TrimSpace(string(fragment));if !strings.HasPrefix(s,"(")||!strings.HasSuffix(s,") Tj"){return "",ErrR04Evidence}
 s=s[1:len(s)-4];var b strings.Builder
 for i:=0;i<len(s);i++{v:=s[i];if v=='\\'{i++;if i>=len(s){return "",ErrR04Evidence};v=s[i];if v!='\\'&&v!='('&&v!=')'{return "",ErrR04Evidence}}else if v=='('||v==')'{return "",ErrR04Evidence};if v<32||v>126||b.Len()>=32<<10{return "",ErrR04Evidence};b.WriteByte(v)}
 return strings.TrimSpace(b.String()),nil
}
func r04Extract(o R04Observation,raw []byte)(map[string]string,error){
 if len(o.Spans)==0||len(o.Spans)>128{return nil,ErrR04Evidence}
 if o.ContentType=="application/pdf"{
  if o.ParserVersion!="r04-pdf-literal-v1"||!bytes.HasPrefix(raw,[]byte("%PDF-"))||!bytes.HasSuffix(bytes.TrimSpace(raw),[]byte("%%EOF")){return nil,ErrR04Evidence}
  for _,v:=range []string{"/Filter","/Encrypt","/JavaScript","/JS","/Launch","/OpenAction","/AA","/EmbeddedFile","#"}{if bytes.Contains(raw,[]byte(v)){return nil,ErrR04Evidence}}
 }else if o.ContentType=="text/html"{
  if o.ParserVersion!="r04-html-fragment-v1"||!utf8.Valid(raw){return nil,ErrR04Evidence}
  lower:=bytes.ToLower(raw);for _,v:=range []string{"<script","<iframe","<object","<embed","<base","<style","<svg","<math","<!entity","<!doctype","<?"}{if bytes.Contains(lower,[]byte(v)){return nil,ErrR04Evidence}}
 }else{return nil,ErrR04Evidence}
 out:=map[string]string{};end:=0;total:=0
 for _,s:=range o.Spans{
  if s.Start<end||s.Start<0||s.End<=s.Start||s.End>len(raw)||s.End-s.Start>64<<10||len(s.Locator)>256||strings.TrimSpace(s.Locator)==""||out[s.Locator]!=""||!c051Scope(s.RuleKey)||!legalStatusValid(s.Status)||!c051Scope(s.StatusAuthorityRef)||!digestValid(s.TextDigest){return nil,ErrR04Evidence}
  var text string;var e error
  if o.ContentType=="text/html"{text,e=r04HTML(raw[s.Start:s.End])}else{
   before,after:=raw[:s.Start],raw[s.End:];bt:=bytes.LastIndex(before,[]byte("BT"));et:=bytes.LastIndex(before,[]byte("ET"));if bt<0||et>bt||!bytes.Contains(after,[]byte("ET")){return nil,ErrR04Evidence};text,e=r04PDF(raw[s.Start:s.End])
  }
  if e!=nil||text==""||Digest([]byte(text))!=s.TextDigest{return nil,ErrR04Evidence}
  total+=len(text);if total>256<<10{return nil,ErrR04Evidence}
  out[s.Locator]=text;end=s.End
 }
 return out,nil
}
func(a R04Archive)derive(s R04Source,o R04Observation,raw []byte,prior,previousPrepared *R04Record)(R04Record,error){
 r:=R04Record{Observation:o,Raw:raw,State:"REVIEW_REQUIRED",ReviewRequired:true,PolicyActivated:false}
 k:=a.EvidenceKeys[o.Issuer]
 if len(raw)>r04MaxRaw||len(o.Signature)!=64||len(o.Spans)>128||len(o.SourceURL)>2048||len(o.Issuer)>128||len(o.ParserVersion)>128||len(o.Kind)>32||len(o.ContentType)>128||len(o.Terms.PublisherTermsRef)>512||len(o.Terms.SourceID)>80||len(o.PreviousRecord)>64||len(o.RawDigest)>64||len(o.RegistrationDigest)>64{return R04Record{},ErrR04Evidence}
 for _,span:=range o.Spans{if len(span.Locator)>256||len(span.RuleKey)>128||len(span.AmendmentID)>128||len(span.ReplacesLocator)>256||len(span.TextDigest)>64||len(span.StatusAuthorityRef)>128||len(span.Status)>32{return R04Record{},ErrR04Evidence}}
 if o.Issuer!=s.EvidenceIssuer||len(k)!=ed25519.PublicKeySize||!ed25519.Verify(k,R04ObservationBytes(o),o.Signature)||o.SourceID!=s.Policy.ID||o.SourceURL!=s.Policy.URL||o.RegistrationDigest!=r04Digest(s)||!c051Scope(o.CollectorID)||!c051Scope(o.EvidenceRef)||o.RetrievedAt.IsZero()||o.PublishedAt.After(o.RetrievedAt)||o.ConsolidatedTo.After(o.RetrievedAt)||len(o.ETag)>1024||len(o.LastModified)>128||strings.ContainsAny(o.ETag+o.LastModified,"\r\n")||len(o.Spans)>128||o.Sequence==0||o.Sequence>r04MaxHistory{return R04Record{},ErrR04Evidence}
 if prior==nil{if o.Sequence!=1||o.PreviousRecord!=""{return R04Record{},ErrR04Evidence}}else if o.Sequence!=prior.Observation.Sequence+1||o.PreviousRecord!=prior.RecordDigest||!o.RetrievedAt.After(prior.Observation.RetrievedAt){return R04Record{},ErrR04Evidence}
 r.Snapshot=SnapshotRecord{SourceID:o.SourceID,Digest:o.RawDigest,ContentType:o.ContentType,ParserVersion:o.ParserVersion,RetrievedAt:o.RetrievedAt,Status:"QUARANTINED"}
 if prior!=nil{r.Snapshot.PreviousDigest=prior.Snapshot.Digest}
 r.Document=SourceDocument{SourceID:o.SourceID,URL:o.SourceURL,SnapshotDigest:o.RawDigest,RetrievedAt:o.RetrievedAt}
 switch o.Kind {
 case "UNAVAILABLE":
  if len(raw)!=0||o.RawDigest!=""||len(o.Spans)!=0{return R04Record{},ErrR04Evidence}
  r.State="SOURCE_UNAVAILABLE";r.Reason="COLLECTION_FAILED"
 case "NOT_MODIFIED":
  if prior==nil||previousPrepared==nil||len(raw)!=0||len(o.Spans)!=0||o.RawDigest!=previousPrepared.Snapshot.Digest||prior.State!="PREPARED_PENDING_REVIEW"&&prior.State!="UNCHANGED_PENDING_REVIEW"||o.ETag==""||o.ETag!=previousPrepared.Observation.ETag{return R04Record{},ErrR04Evidence}
  // A 304 is a collection observation only, not new bytes or legal review.
  r.State="UNCHANGED_PENDING_REVIEW";r.Reason="CONDITIONAL_RESPONSE_NO_RENEWAL"
 case "FETCHED":
  if len(raw)==0||int64(len(raw))>s.Policy.MaxBytes||Digest(raw)!=o.RawDigest||o.Terms.SourceID!=o.SourceID||!o.Terms.ArchivePermitted||o.Terms.PublisherTermsRef==""||!o.RetrievedAt.Before(o.Terms.PermittedUntil){return R04Record{},ErrR04Evidence}
  texts,e:=r04Extract(o,raw)
  if e!=nil{r.State="QUARANTINED";r.Reason="UNSUPPORTED_OR_UNVERIFIED_EXTRACTION";break}
  r.Document.Available=true;r.State="PREPARED_PENDING_REVIEW";r.Snapshot.Status="PARSED_PENDING_REVIEW"
  bases:=map[string]bool{}
  for _,span:=range o.Spans{if span.AmendmentID==""{bases[span.Locator]=true}}
  for _,span:=range o.Spans{
   r.Snapshot.Citations=append(r.Snapshot.Citations,CitationAnchor{Locator:span.Locator,Excerpt:texts[span.Locator]})
   if span.AmendmentID!=""{if !bases[span.ReplacesLocator]{r.State="QUARANTINED";r.Reason="UNBOUND_AMENDMENT"};continue}
   p:=ProvisionSource{SourceID:o.SourceID,SourceDigest:o.RawDigest,Locator:span.Locator,InstrumentID:s.InstrumentID,OriginalText:texts[span.Locator],Status:span.Status,EffectiveFrom:span.EffectiveFrom,EffectiveUntil:span.EffectiveUntil,StatusAuthorityRef:span.StatusAuthorityRef}
   amendments:=[]AmendmentSource{}
   for _,am:=range o.Spans{if am.AmendmentID!=""&&am.ReplacesLocator==span.Locator{
    if am.RuleKey!=span.RuleKey{r.State="QUARANTINED";r.Reason="CONTRADICTORY_AMENDMENT"}
    amendments=append(amendments,AmendmentSource{AmendmentID:am.AmendmentID,ReplacesLocator:span.Locator,OriginalText:texts[am.Locator],SourceDigest:o.RawDigest,Status:am.Status,StatusAuthorityRef:am.StatusAuthorityRef,EffectiveFrom:am.EffectiveFrom,EffectiveUntil:am.EffectiveUntil})
   }}
   v,e:=NormalizeProvisions(p,amendments,o.RetrievedAt);if e!=nil{r.State="QUARANTINED";r.Reason="CONTRADICTORY_OR_UNVERIFIED_STATUS";continue}
   // Guidance and private restrictions can never supply positive permission.
   if s.SourceType=="OFFICIAL_GUIDANCE"||s.SourceType=="PRIVATE_RESTRICTION"{v.EligibleForPolicy=false}
   r.Provisions=append(r.Provisions,v)
   r.Document.Sections=append(r.Document.Sections,SourceSection{Locator:span.Locator,Text:v.NormalizedText,SourceDigest:o.RawDigest,EffectiveFrom:v.EffectiveFrom,EffectiveUntil:v.EffectiveUntil})
  }
  if len(r.Provisions)==0{r.State="QUARANTINED";r.Reason="NO_VERIFIED_PROVISION"}
 default:return R04Record{},ErrR04Evidence
 }
 if r.State=="QUARANTINED"{r.Snapshot.Status="QUARANTINED";r.Snapshot.Reason=r.Reason;r.Provisions=nil;r.Document.Available=false;r.Document.Sections=nil}
 if previousPrepared!=nil&&r.State=="PREPARED_PENDING_REVIEW"{
  v,e:=DetectSourceChanges(previousPrepared.Document,r.Document);if e!=nil{return R04Record{},e}
  // Status, source authority and proposed amendment changes may be material
  // even where the currently operative wording has not changed.
  if r04StatusDigest(previousPrepared.Observation.Spans)!=r04StatusDigest(o.Spans){v.State="REVIEW_REQUIRED";v.Changes=append(v.Changes,SourceChange{Type:"STATUS_OR_AMENDMENT_EVIDENCE_SHIFT",Reason:"signed legal status, cited amendment or applicability evidence changed"})}
  if prior!=nil&&prior.State!="PREPARED_PENDING_REVIEW"&&prior.State!="UNCHANGED_PENDING_REVIEW"{v.State="REVIEW_REQUIRED";v.Changes=append(v.Changes,SourceChange{Type:"SOURCE_RECOVERED",Reason:"review required after unavailable or quarantined source"})}
  r.Changes=v
 }
 if r.State=="UNCHANGED_PENDING_REVIEW"||r.Changes.State=="NO_MEANINGFUL_CHANGE"{r.RecordDigest=r04Digest(r);return r,nil}
 // Even an initial or failed fetch creates deterministic review intake.
 changeType:=r.State
 if r.Changes.State!=""{changeType=r.Changes.State}
 // Bind queue deduplication to exact signed observation, including outages.
 q:=&ChangeIntakeQueue{}
 item,e:=q.Enqueue(ChangeIntake{SourceID:o.SourceID,SnapshotDigest:r04Digest(o),ChangeType:changeType,Severity:SeverityHigh,Apps:s.Apps,Regions:s.Regions,Rules:s.Rules,DetectedAt:o.RetrievedAt,OwnerID:s.ReviewerID})
 if e!=nil{return R04Record{},e};r.Queue=[]ChangeIntake{item}
 r.RecordDigest=r04Digest(r);return r,nil
}
func r04StatusDigest(spans []R04Span)string{
 values:=append([]R04Span(nil),spans...)
 for i:=range values{values[i].Start=0;values[i].End=0}
 sort.Slice(values,func(i,j int)bool{return values[i].Locator<values[j].Locator})
 return r04Digest(values)
}
func(a R04Archive)History(id string)([]R04Record,error){
 s,e:=a.source(id);if e!=nil{return nil,e};dir,e:=a.dir(id);if e!=nil{return nil,e};entries,e:=os.ReadDir(dir);if e!=nil{return nil,e};if len(entries)>4*r04MaxHistory{return nil,ErrR04Evidence}
 out:=[]R04Record{};total:=0;var prepared *R04Record
 for _,entry:=range entries{
  name:=entry.Name();if strings.HasPrefix(name,".pending-")||strings.HasPrefix(name,"ack-")||strings.HasPrefix(name,"ai-"){continue}
  if len(out)>=r04MaxHistory||name!=r04Name(uint64(len(out)+1)){return nil,ErrR04Evidence}
  raw,e:=r04Read(filepath.Join(dir,name),r04MaxRecord);if e!=nil{return nil,e}
  total+=len(raw);if total>r04MaxHistoryBytes{return nil,ErrR04Evidence}
  var stored R04Record;if c064JSON(raw,&stored)!=nil{return nil,ErrR04Evidence}
  var last *R04Record;if len(out)>0{last=&out[len(out)-1]}
  derived,e:=a.derive(s,stored.Observation,stored.Raw,last,prepared);if e!=nil||r04Digest(derived)!=r04Digest(stored){return nil,ErrR04Evidence}
  out=append(out,derived);if derived.State=="PREPARED_PENDING_REVIEW"{prepared=&out[len(out)-1]}
 }
 return out,nil
}
// VerifyHead checks an externally retained head witness; local storage alone cannot detect deletion of the newest signed record.
func(a R04Archive)VerifyHead(id string,sequence uint64,digest string)error{h,e:=a.History(id);if e!=nil||sequence==0||uint64(len(h))!=sequence||h[len(h)-1].RecordDigest!=digest{return ErrR04Evidence};return nil}
func(a R04Archive)Append(o R04Observation,raw []byte,now time.Time)(R04Record,error){
 s,e:=a.source(o.SourceID);if e!=nil||len(raw)>r04MaxRaw||now.IsZero()||o.RetrievedAt.After(now)||now.Sub(o.RetrievedAt)>s.MaxAge{return R04Record{},ErrR04Evidence}
 h,e:=a.History(o.SourceID);if e!=nil{return R04Record{},e}
 var last *R04Record;if len(h)>0{last=&h[len(h)-1]}
 // Exact retries are idempotent, but no changed observation can reuse a slot.
 if o.Sequence>0&&o.Sequence<=uint64(len(h)){old:=h[o.Sequence-1];if r04Digest(old.Observation)==r04Digest(o)&&bytes.Equal(old.Raw,raw){return old,nil};return R04Record{},ErrR04Evidence}
 var prepared *R04Record;for i:=len(h)-1;i>=0;i--{if h[i].State=="PREPARED_PENDING_REVIEW"{prepared=&h[i];break}}
 r,e:=a.derive(s,o,append([]byte(nil),raw...),last,prepared);if e!=nil{return R04Record{},e}
 dir,e:=a.dir(o.SourceID);if e!=nil{return R04Record{},e};b,e:=json.Marshal(r);if e!=nil{return R04Record{},e}
 total:=len(b);for _,v:=range h{x,_:=json.Marshal(v);total+=len(x)};if total>r04MaxHistoryBytes{return R04Record{},ErrTooLarge}
 if e=r04Write(dir,r04Name(o.Sequence),b);e!=nil{if os.IsExist(e){again,e2:=a.History(o.SourceID);if e2==nil&&uint64(len(again))>=o.Sequence&&r04Digest(again[o.Sequence-1].Observation)==r04Digest(o)&&bytes.Equal(again[o.Sequence-1].Raw,raw){return again[o.Sequence-1],nil}};return R04Record{},e};return r,nil
}
// Collect binds the actual controlled transport response to the independently
// signed record. Unavailability must be attested as such, never cached ALLOW.
type R04Attestor interface{Attest(context.Context,R04Source,Snapshot,error,*R04Record)(R04Observation,error)}
func(a R04Archive)Collect(ctx context.Context,id string,f *SourceFetcher,att R04Attestor,now time.Time)(R04Record,error){
 s,e:=a.source(id);if e!=nil||f==nil||att==nil||ctx==nil||ctx.Err()!=nil{return R04Record{},ErrR04Evidence}
 h,e:=a.History(id);if e!=nil{return R04Record{},e};var last *R04Record;etag,modified:="",""
 if len(h)>0{last=&h[len(h)-1];if last.State=="PREPARED_PENDING_REVIEW"||last.State=="UNCHANGED_PENDING_REVIEW"{for i:=len(h)-1;i>=0;i--{if h[i].State=="PREPARED_PENDING_REVIEW"{etag=h[i].Observation.ETag;modified=h[i].Observation.LastModified;break}}}}
 snap,fetchErr:=f.Fetch(ctx,s.Policy,etag,modified,now)
 o,e:=att.Attest(ctx,s,snap,fetchErr,last);if e!=nil||ctx.Err()!=nil{return R04Record{},ErrR04Evidence}
 if o.SourceID!=id||!o.RetrievedAt.Equal(now){return R04Record{},ErrR04Evidence}
 if fetchErr!=nil{if o.Kind!="UNAVAILABLE"{return R04Record{},ErrR04Evidence}}else{
  if snap.SourceURL!=o.SourceURL||snap.SourceID!=o.SourceID||snap.ETag!=o.ETag||snap.LastModified!=o.LastModified{return R04Record{},ErrR04Evidence}
  if snap.NotModified{if o.Kind!="NOT_MODIFIED"{return R04Record{},ErrR04Evidence}}else if o.Kind!="FETCHED"||snap.Digest!=o.RawDigest||snap.ContentType!=o.ContentType{return R04Record{},ErrR04Evidence}
 }
 return a.Append(o,snap.Body,now)
}
type R04Grant struct{Issuer,ActorID,SourceID,RecordDigest,Operation string;IssuedAt,ExpiresAt time.Time;Signature []byte}
func R04GrantBytes(g R04Grant)[]byte{g.Signature=nil;b,_:=json.Marshal(g);return b}
func(a R04Archive)grant(g R04Grant,s R04Source,r R04Record,op string,now time.Time)bool{
 k:=a.ReviewerKeys[g.Issuer];return g.Issuer==s.ReviewerIssuer&&len(k)==32&&ed25519.Verify(k,R04GrantBytes(g),g.Signature)&&g.ActorID==s.ReviewerID&&g.SourceID==s.Policy.ID&&g.RecordDigest==r.RecordDigest&&g.Operation==op&&!g.IssuedAt.IsZero()&&!g.IssuedAt.After(now)&&now.Before(g.ExpiresAt)&&g.ExpiresAt.Sub(g.IssuedAt)<=time.Hour
}
func(a R04Archive)record(id,digest string)(R04Source,R04Record,error){
 s,e:=a.source(id);if e!=nil{return s,R04Record{},e};h,e:=a.History(id);if e!=nil{return s,R04Record{},e}
 for _,r:=range h{if r.RecordDigest==digest{return s,r,nil}};return s,R04Record{},ErrR04Evidence
}
func(a R04Archive)Export(g R04Grant,now time.Time)(EvidenceExport,error){
 s,r,e:=a.record(g.SourceID,g.RecordDigest);if e!=nil||!a.grant(g,s,r,"EXPORT",now){return EvidenceExport{},ErrExportDenied}
 return ExportSnapshot(r.Snapshot,r.Raw,r.Observation.Terms,ExportRequest{ActorID:g.ActorID,Authenticated:true,ReviewerAuthorized:true,SourceID:g.SourceID,RequestedAt:now})
}
func(a R04Archive)Acknowledge(g R04Grant,now time.Time)error{
 s,r,e:=a.record(g.SourceID,g.RecordDigest);if e!=nil||len(r.Queue)==0||!a.grant(g,s,r,"ACKNOWLEDGE",now)||g.IssuedAt.Before(r.Observation.RetrievedAt){return ErrIntakeForbidden}
 dir,e:=a.dir(g.SourceID);if e!=nil{return e};b,_:=json.Marshal(g);return r04Write(dir,"ack-"+r.RecordDigest+".json",b)
}
func(a R04Archive)Pending(id string)([]ChangeIntake,error){
 s,e:=a.source(id);if e!=nil{return nil,e};h,e:=a.History(id);if e!=nil{return nil,e};dir,e:=a.dir(id);if e!=nil{return nil,e}
 out:=[]ChangeIntake{}
 for _,r:=range h{
  b,e:=r04Read(filepath.Join(dir,"ack-"+r.RecordDigest+".json"),4096)
  if os.IsNotExist(e){out=append(out,r.Queue...);continue}
  if e!=nil{return nil,e};var g R04Grant;if c064JSON(b,&g)!=nil||!a.grant(g,s,r,"ACKNOWLEDGE",g.IssuedAt)||g.IssuedAt.Before(r.Observation.RetrievedAt){return nil,ErrR04Evidence}
 }
 return out,nil
}
type R04Proposal struct{RecordDigest,ModelID,PromptDigest,InputDigest string; CreatedAt time.Time; Result ProposalResult; PolicyActivated bool}
func(a R04Archive)Propose(ctx context.Context,id,digest,model,prompt string,ai AIProposalValidator,now time.Time)(R04Proposal,error){
 _,r,e:=a.record(id,digest);if e!=nil||r.State!="PREPARED_PENDING_REVIEW"||!c051Scope(model)||!digestValid(prompt)||now.IsZero()||now.Before(r.Observation.RetrievedAt)||!now.Before(r.Observation.Terms.PermittedUntil){return R04Proposal{},ErrAIProposalInvalid}
 var b strings.Builder;anchors:=map[string]string{}
 for _,c:=range r.Snapshot.Citations{anchors[c.Locator]=c.Excerpt;b.WriteString(c.Locator+"\n"+c.Excerpt+"\n")}
 input:=b.String();v,e:=ai.Extract(ctx,id,r.Snapshot.Digest,input);if e!=nil{return R04Proposal{},e}
 for _,span:=range v.Proposal.Spans{if anchors[span.Locator]==""||!strings.Contains(anchors[span.Locator],span.Quote){return R04Proposal{},ErrAIProposalInvalid}}
 p:=R04Proposal{RecordDigest:digest,ModelID:model,PromptDigest:prompt,InputDigest:Digest([]byte(input)),CreatedAt:now,Result:v,PolicyActivated:false}
 dir,e:=a.dir(id);if e!=nil{return R04Proposal{},e};raw,_:=json.Marshal(p);if e=r04Write(dir,"ai-"+Digest(raw)+".json",raw);e!=nil{return R04Proposal{},e};return p,nil
}
func(a R04Archive)Proposals(id string)([]R04Proposal,error){
 h,e:=a.History(id);if e!=nil{return nil,e};dir,e:=a.dir(id);if e!=nil{return nil,e};entries,e:=os.ReadDir(dir);if e!=nil{return nil,e}
 records:=map[string]R04Record{};for _,r:=range h{records[r.RecordDigest]=r}
 out:=[]R04Proposal{}
 for _,entry:=range entries{if !strings.HasPrefix(entry.Name(),"ai-"){continue}
  raw,e:=r04Read(filepath.Join(dir,entry.Name()),128<<10);if e!=nil{return nil,e};if entry.Name()!="ai-"+Digest(raw)+".json"{return nil,ErrR04Evidence}
  var p R04Proposal;if c064JSON(raw,&p)!=nil||p.PolicyActivated||!p.Result.ReviewRequired||p.Result.Authorized||!c051Scope(p.ModelID)||!digestValid(p.PromptDigest){return nil,ErrR04Evidence}
  r,ok:=records[p.RecordDigest];if !ok||r.State!="PREPARED_PENDING_REVIEW"||p.CreatedAt.Before(r.Observation.RetrievedAt)||!p.CreatedAt.Before(r.Observation.Terms.PermittedUntil)||p.Result.Proposal.SourceID!=id||p.Result.Proposal.SnapshotDigest!=r.Snapshot.Digest||p.Result.Proposal.Label!="UNTRUSTED_AI_PROPOSAL"||len(p.Result.Proposal.Spans)==0||len(p.Result.Proposal.Spans)>32{return nil,ErrR04Evidence}
  var b strings.Builder;anchors:=map[string]string{};for _,c:=range r.Snapshot.Citations{anchors[c.Locator]=c.Excerpt;b.WriteString(c.Locator+"\n"+c.Excerpt+"\n")}
  if Digest([]byte(b.String()))!=p.InputDigest{return nil,ErrR04Evidence}
  for _,span:=range p.Result.Proposal.Spans{if span.Quote==""||anchors[span.Locator]==""||!strings.Contains(anchors[span.Locator],span.Quote){return nil,ErrR04Evidence}}
  out=append(out,p)
 };return out,nil
}
type R04Preparation struct{State string; Reasons []string; RecordDigests []string; PolicyActivated bool}
// The required sources are explicitly selected by the independently configured
// scope, never inferred from geographic nesting. Contradictions are escalated.
type R04Head struct{Sequence uint64; RecordDigest string}
// Heads come from the independently retained witness, not from this archive.
func(a R04Archive)Prepare(required []string,heads map[string]R04Head,now time.Time)(R04Preparation,error){
 out:=R04Preparation{State:"REVIEW_REQUIRED",PolicyActivated:false};if len(required)==0||len(required)>32||now.IsZero(){return out,ErrR04Evidence}
 ids:=append([]string(nil),required...);sort.Strings(ids);seen:=map[string]string{}
 for i,id:=range ids{
  if i>0&&ids[i-1]==id{return out,ErrR04Evidence}
  s,e:=a.source(id);if e!=nil{return out,e};h,e:=a.History(id);if e!=nil{return out,e}
  if len(h)==0{out.Reasons=append(out.Reasons,id+":MISSING");continue}
  latest:=h[len(h)-1];out.RecordDigests=append(out.RecordDigests,latest.RecordDigest)
  witness,ok:=heads[id];if !ok||witness.Sequence!=latest.Observation.Sequence||witness.RecordDigest!=latest.RecordDigest{out.Reasons=append(out.Reasons,id+":HEAD_WITNESS_MISSING_OR_MISMATCHED");continue}
  if latest.State=="UNCHANGED_PENDING_REVIEW"{for i:=len(h)-2;i>=0;i--{if h[i].State=="PREPARED_PENDING_REVIEW"{latest=h[i];break}}}
  if latest.State!="PREPARED_PENDING_REVIEW"||latest.Observation.RetrievedAt.After(now)||now.Sub(latest.Observation.RetrievedAt)>s.MaxAge||!now.Before(latest.Observation.Terms.PermittedUntil){out.Reasons=append(out.Reasons,id+":UNAVAILABLE_STALE_OR_QUARANTINED");continue}
  for _,p:=range latest.Provisions{
   pendingDue:=false;for _,am:=range p.Amendments{if am.Status!=StatusInForce&&!am.EffectiveFrom.IsZero()&&!now.Before(am.EffectiveFrom){pendingDue=true}}
   if pendingDue||!p.EligibleForPolicy||now.Before(p.EffectiveFrom)||(!p.EffectiveUntil.IsZero()&&!now.Before(p.EffectiveUntil)){out.Reasons=append(out.Reasons,id+":STATUS_REVIEW_REQUIRED");continue}
   for _,span:=range latest.Observation.Spans{if span.Locator==p.Locator{if old,ok:=seen[span.RuleKey];ok&&old!=p.NormalizedText{out.Reasons=append(out.Reasons,span.RuleKey+":CONTRADICTORY_SOURCES")}else{seen[span.RuleKey]=p.NormalizedText}}}
  }
 }
 sort.Strings(out.Reasons);if len(out.Reasons)==0{out.State="PREPARED_PENDING_INDEPENDENT_REVIEW"};return out,nil
}
