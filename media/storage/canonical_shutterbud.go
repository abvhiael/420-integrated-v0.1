package storage

import (
 "context"
 "encoding/hex"
 "io"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/authority"
 sdk "github.com/420integrated/420-integrated/sdk/storage420"
)

// CanonicalShutterBud uses the existing verified whole-object transport and
// Rights guard but never makes a ShutterBud object a public Media projection.
// The app-owned audience may change, so all stored renditions are private
// custody objects. The trusted application authorizes each delivery.
type CanonicalShutterBud struct{ Transport CanonicalVideo }
func (v CanonicalShutterBud) match(a Asset)bool{
 t:=v.Transport
 return a.ID==t.AssetID && strings.EqualFold(a.OwnerRef,t.Placement.Consumer) && a.Object==sdk.ObjectRef(t.Placement.Object) &&
 a.ProvenanceRef=="0x"+hex.EncodeToString(t.Binding.ProvenanceHash[:]) && a.Visibility==VisibilityPrivate &&
 (a.MimeType=="image/png"||a.MimeType=="video/webm") && a.Object.ShardIndex==0
}
func (v CanonicalShutterBud) authorize(ctx context.Context,cap string,rights bool)error{
 c,ok:=api.AuthenticatedActor(ctx);if !ok||!c.Capabilities["media.shutterbud"]||!c.ExpiresAt.After(time.Now()){return ErrAccessDenied}
 return v.Transport.authorizeCapability(ctx,cap,rights)
}
func(v CanonicalShutterBud) Prepare(ctx context.Context,a Asset,idem string)(Asset,sdk.UploadPlan,error){
 if !v.match(a){return a,sdk.UploadPlan{},ErrDependencyMismatch};if e:=v.authorize(ctx,"media.upload",true);e!=nil{return a,sdk.UploadPlan{},e}
 return v.Transport.coordinator().prepare(ctx,a,idem,sdk.UploadPreconditions(v.Transport.Placement.Preconditions),a.MimeType=="image/png")
}
func(v CanonicalShutterBud) Upload(ctx context.Context,a Asset,p sdk.UploadPlan,b io.Reader)(Asset,error){
 if !v.match(a){return a,ErrDependencyMismatch};if e:=v.authorize(ctx,"media.upload",true);e!=nil{return a,e}
 return v.Transport.coordinator().Ingest(ctx,a,p,b)
}
func(v CanonicalShutterBud) Confirm(ctx context.Context,a Asset)(Asset,error){
 if !v.match(a){return a,ErrDependencyMismatch};if e:=v.authorize(ctx,"media.upload",true);e!=nil{return a,e}
 ready,e:=v.Transport.coordinator().ConfirmCanonical(ctx,a);if e!=nil{return a,e}
 if e=v.authorize(ctx,"media.upload",true);e!=nil{return a,e};return ready,nil
}
func(v CanonicalShutterBud) verifiedBytes(ctx context.Context,a Asset)([]byte,error){
 if !v.match(a)||a.State!=StateReady||!validAssetIdentity(a){return nil,ErrAccessDenied}
 t:=v.Transport;actor:=authority.Actor{Wallet:t.Placement.Consumer}
 if e:=t.Guard.AuthorizePublication(ctx,actor,t.Binding);e!=nil{return nil,e}
 b,evidence,e:=t.Provider.ReadStored(ctx,t.Placement);if e!=nil{return nil,e}
 if !t.whole(evidence){return nil,ErrCanonicalNotReady}
 if e=t.Guard.AuthorizePublication(ctx,actor,t.Binding);e!=nil{return nil,e};return b,nil
}
// VerifyReady verifies live rights and exact canonical provider bytes without
// returning content or pretending the scheduler is a wallet.
func(v CanonicalShutterBud) VerifyReady(ctx context.Context,a Asset)error{
 _,e:=v.verifiedBytes(ctx,a);return e
}
func(v CanonicalShutterBud) Read(ctx context.Context,a Asset)([]byte,error){
 if e:=v.authorize(ctx,"media.read",true);e!=nil{return nil,e};return v.verifiedBytes(ctx,a)
}
// ReadAppProjection is an internal trusted service boundary, NOT a generic
// Storage endpoint. Both callbacks must revalidate the actual current app
// session and exact content ancestry/audience. No app subject becomes a wallet.
func(v CanonicalShutterBud) ReadAppProjection(ctx context.Context,a Asset,authorize func(context.Context)(sdk.ReadAccess,error))([]byte,error){
 if authorize==nil{return nil,ErrAccessDenied}
 before,e:=authorize(ctx);if e!=nil{return nil,e}
 if before.Mode!=sdk.AccessPrivate||before.Subject==""||before.SessionID==""||before.Capability!="read"{return nil,ErrAccessDenied}
 b,e:=v.verifiedBytes(ctx,a);if e!=nil{return nil,e}
 after,e:=authorize(ctx);if e!=nil||before!=after{return nil,ErrAccessDenied};return b,nil
}
func(v CanonicalShutterBud) Retire(ctx context.Context,a Asset)(Asset,error){
 if !v.match(a)||!validAssetIdentity(a)||(a.State!=StatePrepared&&a.State!=StateUploaded&&a.State!=StateReady){return a,ErrInvalidAsset}
 if e:=v.authorize(ctx,"media.retire",false);e!=nil{return a,e}
 t:=v.Transport;if t.RetirementRuntime==nil{return a,ErrDeleteUnsupported}
 if _,e:=t.RetirementRuntime.RetireMediaPlacement(ctx,t.Provider.Reader,t.Placement);e!=nil{return a,e}
 a.State=StateDeleted;a.Revision++;return a,nil
}
