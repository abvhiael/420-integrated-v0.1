package storage

import(
 "context"
 "strings"
 "time"
 "regexp"
 "os"
 "sort"
 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/authority"
)
const maxCaseEvents=64
var moderationID=regexp.MustCompile("^[A-Za-z0-9_-]{1,80}$")
type apiModerator interface{CanModerate(context.Context,string)(bool,error)}
// Decisions apply independently per case. AGE_RESTRICT denies public and
// private playback until an independently verified age-assurance service is
// adopted; a self-declared date of birth is never authority.
func restrictionAction(a string)bool{return a=="HIDE"||a=="TAKEDOWN"||a=="AGE_RESTRICT"}
func caseRestricted(events []api.CaseEvent)bool{
 active:=map[string]bool{}
 for _,e:=range events{if restrictionAction(e.Action){active[e.CaseID]=true};if e.Action=="RESTORE"{delete(active,e.CaseID)}}
 return len(active)>0
}
func caseDigest(e api.CaseEvent)string{e.Digest="";return hashID("420/MEDIA/CASE-EVENT/V1",e)}
func validCaseJournal(events []api.CaseEvent)bool{
 if len(events)>maxCaseEvents{return false};prev:="";ids:=map[string]bool{}
 for i,e:=range events{if e.Revision!=uint64(i+1)||e.Previous!=prev||e.Digest!=caseDigest(e)||ids[e.ID]||!moderationID.MatchString(e.ID)||!moderationID.MatchString(e.CaseID)||!scopedWallet.MatchString(e.Actor)||e.CreatedAt.IsZero(){return false};ids[e.ID]=true;prev=e.Digest}
 return true
}
func(v *VideoPublication) moderatorAllowed(ctx context.Context,w string)bool{
 c,ok:=api.AuthenticatedActor(ctx);if !ok||!c.Capabilities["media.moderate"]||v.moderator==nil{return false}
 allowed,e:=v.moderator.CanModerate(ctx,w);return e==nil&&allowed
}
func(v *VideoPublication) caseActor(ctx context.Context,cap string)(string,error){
 w,c,n,e:=claims(ctx,cap);if e!=nil||c!=v.uploads.ChainID||n!=v.uploads.Network{return "",denied()};return w,nil
}
// Reporter can read their own case; asset owner can read decision and appeal
// status without discovering reporter identity, private evidence or complaint
// text. Moderator review requires both current capability and authorizer.
func(v *VideoPublication) caseView(r scopedRecord,w string,moderator bool)api.CaseHistory{
 out:=api.CaseHistory{AssetID:r.View.AssetID,Revision:uint64(len(r.Cases)),Restricted:caseRestricted(r.Cases),Events:[]api.CaseEvent{}}
 own:=map[string]bool{}
 for _,e:=range r.Cases{if e.Action=="REPORT"&&e.Actor==w{own[e.CaseID]=true}}
 for _,e:=range r.Cases{
  if !moderator&&r.Wallet!=w&&!own[e.CaseID]{continue}
  if !moderator{e.Digest="";e.Previous="";e.Actor="";if !own[e.CaseID]&&e.Action=="REPORT"{e.Reason="";e.EvidenceSHA256="";e.RightID=""};if e.Action!="REPORT"{e.EvidenceSHA256="";e.RightID="";if e.Action=="APPEAL"&&r.Wallet!=w{e.Reason=""}}}
  out.Events=append(out.Events,e)
 }
 return out
}
func(v *VideoPublication) Cases(ctx context.Context,id string,review bool)(api.CaseHistory,error){
 var zero api.CaseHistory
 cap:="media.report";if review{cap="media.moderate"}
 w,e:=v.caseActor(ctx,cap);if e!=nil||review&&!v.moderatorAllowed(ctx,w){return zero,denied()}
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=v.find(id);if e!=nil{return zero,e}
 if !review&&r.Wallet!=w{found:=false;for _,event:=range r.Cases{if event.Action=="REPORT"&&event.Actor==w{found=true}};if !found{return zero,scopedError{api.CodeNotFound}}}
 return v.caseView(r,w,review),nil
}
func(v *VideoPublication) ApplyCase(ctx context.Context,id string,in api.CaseCommand)(api.CaseHistory,error){
 var zero api.CaseHistory
 cap:="media.report";moderator:=in.Action!="REPORT"&&in.Action!="APPEAL";if moderator{cap="media.moderate"}else if in.Action=="APPEAL"{cap="media.appeal"}
 w,e:=v.caseActor(ctx,cap);if e!=nil||moderator&&!v.moderatorAllowed(ctx,w){return zero,denied()}
 if !moderationID.MatchString(in.ID)||len(in.Reason)<1||len(in.Reason)>500||strings.TrimSpace(in.Reason)!=in.Reason||in.EvidenceSHA256!=""&&!scopedID.MatchString(in.EvidenceSHA256){return zero,invalid()}
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=v.find(id);if e!=nil{return zero,e}
 cid:=in.CaseID;if in.Action=="REPORT"{if cid!=""&&cid!=in.ID{return zero,invalid()};cid=in.ID}
 if !moderationID.MatchString(cid){return zero,invalid()}
 for _,old:=range r.Cases{if old.ID==in.ID{
  if old.Actor!=w||old.CaseID!=cid||old.Action!=in.Action||old.Category!=in.Category||old.Reason!=in.Reason||old.EvidenceSHA256!=in.EvidenceSHA256||old.RightID!=in.RightID{return zero,conflict()}
  return v.caseView(r,w,moderator),nil
 }}
 if len(r.Cases)>=maxCaseEvents||in.Action!="REPORT"&&in.ExpectedRevision!=uint64(len(r.Cases))||in.Action=="REPORT"&&in.ExpectedRevision!=0{return zero,conflict()}
 var report,last,restriction api.CaseEvent
 for _,old:=range r.Cases{if old.CaseID==cid{last=old;if old.Action=="REPORT"{report=old};if restrictionAction(old.Action){restriction=old}}}
 switch in.Action{
 case "REPORT":
  if report.ID!=""{return zero,conflict()}
  reports:=0;for _,old:=range r.Cases{if old.Action=="REPORT"{reports++;if old.Actor==w&&old.Category==in.Category{return zero,conflict()}}};if reports>=12{return zero,conflict()}
  // An unrelated reporter may complain only about a currently public
  // publication, not use case creation to enumerate private drafts.
  if r.Wallet!=w&&(!r.Publication.Published||pubVisibility(r)!="PUBLIC"||in.Category!="RIGHTS"&&v.ready(ctx,r,false)!=nil){return zero,scopedError{api.CodeNotFound}}
  switch in.Category{
  case "CONTENT","AGE","SAFETY":if in.RightID!=""{return zero,invalid()}
  case "RIGHTS":
   if !scopedWord.MatchString(in.RightID)||in.EvidenceSHA256==""{return zero,invalid()}
   a:=r.Admission
   if e=v.uploads.Guard.AuthorizePublication(ctx,authority.Actor{Wallet:w},authority.Binding{SubjectID:word(a.RightsSubject),RightID:word(in.RightID),ProvenanceHash:word(a.Digest)});e!=nil{return zero,denied()}
  default:return zero,invalid()
  }
 case "HIDE","TAKEDOWN","AGE_RESTRICT","DISMISS":
  if report.ID==""||last.Action!="REPORT"||w==r.Wallet||w==report.Actor||in.Category!=""||in.RightID!=""{return zero,denied()}
  if in.Action=="TAKEDOWN"&&report.Category!="RIGHTS"||in.Action=="AGE_RESTRICT"&&report.Category!="AGE"{return zero,invalid()}
  if in.Action=="TAKEDOWN"{a:=r.Admission;if e=v.uploads.Guard.AuthorizePublication(ctx,authority.Actor{Wallet:report.Actor},authority.Binding{SubjectID:word(a.RightsSubject),RightID:word(report.RightID),ProvenanceHash:word(a.Digest)});e!=nil{return zero,denied()}}
 case "APPEAL":
  if w!=r.Wallet||!restrictionAction(last.Action)||in.Category!=""||in.RightID!=""{return zero,denied()}
 case "RESTORE","UPHOLD":
  if last.Action!="APPEAL"||restriction.ID==""||w==restriction.Actor||w==r.Wallet||w==report.Actor||in.Category!=""||in.RightID!=""{return zero,denied()}
  if in.Action=="RESTORE"{
   // Re-evaluate current Rights and finalized source/derivative availability.
   // Ignore only the moderation history for this readiness evaluation, not
   // for subsequent delivery; other active cases remain independently binding.
   if r.Deletion.RequestedAt.IsZero(){check:=r;check.Cases=nil;if e=v.ready(ctx,check,true);e!=nil{return zero,e}}
  }
 default:return zero,invalid()
 }
 if fresh,e:=v.caseActor(ctx,cap);e!=nil||fresh!=w||moderator&&!v.moderatorAllowed(ctx,w){return zero,denied()}
 if e=ctx.Err();e!=nil{return zero,e}
 event:=api.CaseEvent{ID:in.ID,CaseID:cid,Action:in.Action,Category:in.Category,Actor:w,Reason:in.Reason,EvidenceSHA256:in.EvidenceSHA256,RightID:in.RightID,Revision:uint64(len(r.Cases)+1),CreatedAt:time.Now().UTC()}
 if len(r.Cases)>0{event.Previous=r.Cases[len(r.Cases)-1].Digest};event.Digest=caseDigest(event);r.Cases=append(r.Cases,event)
 if e=v.uploads.save(r);e!=nil{return zero,e}
 return v.caseView(r,w,moderator),nil
}
var _ api.PublicationCases=(*VideoPublication)(nil)

func(v *VideoPublication) CaseQueue(ctx context.Context,cursor string,limit int)(api.Page[api.CaseSummary],error){
 out:=api.Page[api.CaseSummary]{Items:[]api.CaseSummary{}}
 w,e:=v.caseActor(ctx,"media.moderate");if e!=nil||!v.moderatorAllowed(ctx,w){return out,denied()}
 if limit<1||limit>24||cursor!=""&&(!strings.HasPrefix(cursor,"dt-")||!scopedID.MatchString(strings.TrimPrefix(cursor,"dt-"))){return out,invalid()}
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return out,e};defer unlock()
 files,e:=os.ReadDir(v.uploads.Root);if e!=nil{return out,unavailable()};count:=0
 var entries []api.CaseSummary
 for _,f:=range files{
  if !strings.HasSuffix(f.Name(),".json"){continue};count++;if count>scopedMaxRecords{return out,unavailable()}
  r,e:=v.uploads.load(strings.TrimSuffix(f.Name(),".json"));if e!=nil{return out,e}
  if r.View.AssetID<=cursor||len(r.Cases)==0{continue}
  entries=append(entries,api.CaseSummary{AssetID:r.View.AssetID,Revision:uint64(len(r.Cases)),Restricted:caseRestricted(r.Cases)})
 }
 sort.Slice(entries,func(i,j int)bool{return entries[i].AssetID<entries[j].AssetID})
 if len(entries)>limit{out.NextCursor=entries[limit-1].AssetID;entries=entries[:limit]};out.Items=append(out.Items,entries...)
 return out,ctx.Err()
}
