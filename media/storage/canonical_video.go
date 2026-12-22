package storage

import (
 "context"
 "encoding/hex"
 "io"
 "strings"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/authority"
 storage420 "github.com/420integrated/420-integrated/sdk/storage420"
)

// CanonicalVideo binds the existing 420Media coordinator to one approved
// complete-object provider placement. A single-shard restriction is necessary
// here: successful retrieval of one erasure shard does not prove retrieval of
// the entire object. No client-supplied app subject can confer wallet authority.
type CanonicalVideo struct {
 Provider provider.MediaProvider
 Placement provider.MediaPlacement
 Guard authority.Guard
 Binding authority.Binding
 AssetID string
 // Configured exclusively in the trusted provider process.
 RetirementRuntime *provider.Runtime
}

func (v CanonicalVideo) authorize(ctx context.Context) error {
 return v.authorizeCapability(ctx,"media.upload",true)
}
func (v CanonicalVideo) authorizeCapability(ctx context.Context,capability string,rights bool)error{
 claims,ok:=api.AuthenticatedActor(ctx)
 if !ok||!claims.Capabilities[capability]||!strings.EqualFold(claims.Wallet,v.Placement.Consumer)||v.AssetID==""{
  return ErrAccessDenied
 }
 // This adapter accepts only a provenance binding to the exact delivered
 // whole-object SHA-256, not a caller-selected unrelated Rights subject.
 if hex.EncodeToString(v.Binding.ProvenanceHash[:])!=v.Placement.Object.ShardRoot{return ErrDependencyMismatch}
 if rights{return v.Guard.AuthorizePublication(ctx,authority.Actor{Wallet:claims.Wallet},v.Binding)}
 return v.Guard.AuthorizeActor(ctx,authority.Actor{Wallet:claims.Wallet})
}

func (v CanonicalVideo) match(asset Asset)bool{
 return asset.ID==v.AssetID&&strings.EqualFold(asset.OwnerRef,v.Placement.Consumer)&&asset.Object==storage420.ObjectRef(v.Placement.Object)&&asset.ProvenanceRef=="0x"+hex.EncodeToString(v.Binding.ProvenanceHash[:])&&asset.Visibility==VisibilityPublic
}

func (v CanonicalVideo) whole(e provider.MediaPlacementEvidence)bool{
 return v.Placement.Object.ShardIndex==0&&e.DataShards==1&&e.TotalShards==1&&e.ObjectSize==v.Placement.Object.SizeBytes&&e.ObjectRoot=="0x"+v.Placement.Object.ShardRoot
}

// The SDK transport is scoped to this exact placement. General retrieval and
// discovery are not exposed through the provider's privileged credentials.
func (v CanonicalVideo) PrepareUpload(ctx context.Context,req storage420.UploadPrepareRequest)(storage420.UploadPlan,error){
 if err:=v.authorize(ctx);err!=nil{return storage420.UploadPlan{},err}
 if req.Version!=storage420.APIVersion||req.Object!=storage420.ObjectRef(v.Placement.Object)||req.Preconditions!=storage420.UploadPreconditions(v.Placement.Preconditions){return storage420.UploadPlan{},ErrDependencyMismatch}
 e,err:=v.Provider.Reader.VerifyMediaPlacement(ctx,v.Placement,false);if err!=nil{return storage420.UploadPlan{},err};if !v.whole(e){return storage420.UploadPlan{},ErrCanonicalNotReady}
 plan,err:=v.Provider.Prepare(ctx,v.Placement,req.IdempotencyKey);if err!=nil{return storage420.UploadPlan{},err}
 return storage420.UploadPlan{Version:plan.Version,UploadID:plan.UploadID,Object:storage420.ObjectRef(plan.Object),IdempotencyKey:plan.IdempotencyKey,Preconditions:storage420.UploadPreconditions(plan.Preconditions),ProviderID:plan.ProviderID,NodeID:plan.NodeID,ServiceID:plan.ServiceID,Endpoint:plan.Endpoint},nil
}
func (v CanonicalVideo) Retrieve(context.Context,storage420.RetrieveRequest)(storage420.RetrieveResult,error){return storage420.RetrieveResult{},ErrAccessDenied}
func (v CanonicalVideo) Discover(context.Context,storage420.DiscoveryRequest)(storage420.DiscoveryResult,error){return storage420.DiscoveryResult{},ErrAccessDenied}
func (v CanonicalVideo) Status(context.Context)(storage420.ResourceStatus,error){return storage420.ResourceStatus{},ErrAccessDenied}
func (v CanonicalVideo) Ingest(ctx context.Context,plan storage420.UploadPlan,body io.Reader)(UploadReceipt,error){
 if err:=v.authorize(ctx);err!=nil{return UploadReceipt{},err}
 e,err:=v.Provider.Reader.VerifyMediaPlacement(ctx,v.Placement,false);if err!=nil{return UploadReceipt{},err};if !v.whole(e){return UploadReceipt{},ErrCanonicalNotReady}
 r,err:=v.Provider.Ingest(ctx,v.Placement,provider.DeveloperUploadPlan{Version:plan.Version,UploadID:plan.UploadID,Object:provider.DeveloperObjectRef(plan.Object),IdempotencyKey:plan.IdempotencyKey,Preconditions:provider.DeveloperUploadPreconditions(plan.Preconditions),ProviderID:plan.ProviderID,NodeID:plan.NodeID,ServiceID:plan.ServiceID,Endpoint:plan.Endpoint},body);if err!=nil{return UploadReceipt{},err}
 return UploadReceipt{Version:r.Version,UploadID:r.UploadID,Object:storage420.ObjectRef(r.Object),ProviderID:r.ProviderID,NodeID:r.NodeID,ServiceID:r.ServiceID,SizeBytes:r.SizeBytes,ShardRoot:r.ShardRoot},nil
}
func (v CanonicalVideo) Manifest(ctx context.Context,id string)(storage420.ManifestDescriptor,error){
 if err:=v.authorize(ctx);err!=nil{return storage420.ManifestDescriptor{},err}
 if id!=v.Placement.Object.ManifestID{return storage420.ManifestDescriptor{},ErrDependencyMismatch}
 e,err:=v.Provider.VerifyStored(ctx,v.Placement);if err!=nil{return storage420.ManifestDescriptor{},err}
 if !v.whole(e){return storage420.ManifestDescriptor{},ErrCanonicalNotReady}
 o:=v.Placement.Object
 return storage420.ManifestDescriptor{Version:storage420.APIVersion,ManifestID:id,ObjectID:o.ObjectID,ObjectContentRoot:strings.TrimPrefix(e.ObjectRoot,"0x"),ManifestHash:strings.TrimPrefix(e.ManifestHash,"0x"),ObjectSizeBytes:e.ObjectSize,DataShards:1,TotalShards:1,PlacedShards:1,Sealed:true,SealReady:true,Retrievable:true,Shards:[]storage420.ShardSpec{{ShardIndex:0,ShardRoot:o.ShardRoot,SizeBytes:o.SizeBytes,AgreementID:e.Assignment.AgreementID,CommitmentID:o.CommitmentID,NodeID:e.Assignment.NodeID,Live:true}}},nil
}
func (v CanonicalVideo) coordinator()Coordinator{return Coordinator{Storage:storage420.NewClient(v),Ingestor:v,Manifests:v,Deleter:v}}
func (v CanonicalVideo) Prepare(ctx context.Context,a Asset,idem string)(Asset,storage420.UploadPlan,error){
 if !v.match(a){return a,storage420.UploadPlan{},ErrDependencyMismatch}
 return v.coordinator().Prepare(ctx,a,idem,storage420.UploadPreconditions(v.Placement.Preconditions))
}
func (v CanonicalVideo) Upload(ctx context.Context,a Asset,p storage420.UploadPlan,body io.Reader)(Asset,error){
 if !v.match(a){return a,ErrDependencyMismatch}
 return v.coordinator().Ingest(ctx,a,p,body)
}
func (v CanonicalVideo) Confirm(ctx context.Context,a Asset)(Asset,error){
 if !v.match(a){return a,ErrDependencyMismatch}
 ready,err:=v.coordinator().ConfirmCanonical(ctx,a);if err!=nil{return a,err}
 if err=AuthorizePublicProjection(ctx,v.Guard,authority.Actor{Wallet:v.Placement.Consumer},ready,v.Binding);err!=nil{return a,err}
 return ready,nil
}

// Read is owner-only and requires current publication Rights. App callers
// must additionally enforce their own audience and visibility constraints.
func(v CanonicalVideo) Read(ctx context.Context,a Asset)([]byte,error){
 if !v.match(a)||a.State!=StateReady{return nil,ErrAccessDenied}
 if err:=v.authorizeCapability(ctx,"media.read",true);err!=nil{return nil,err}
 body,e,err:=v.Provider.ReadStored(ctx,v.Placement);if err!=nil{return nil,err}
 if !v.whole(e){return nil,ErrCanonicalNotReady}
 if err=v.authorizeCapability(ctx,"media.read",true);err!=nil{return nil,err}
 return body,nil
}

// Retirement is distinct from immediate app-level content withdrawal.
// Never cancel a live agreement or delete unreleased capacity.
func(v CanonicalVideo) DeleteMediaAsset(ctx context.Context,a Asset)error{
 if !v.match(a)||!validAssetIdentity(a)||(a.State!=StatePrepared&&a.State!=StateUploaded&&a.State!=StateReady){return ErrInvalidAsset}
 if err:=v.authorizeCapability(ctx,"media.retire",false);err!=nil{return err}
 if v.RetirementRuntime==nil{return ErrDeleteUnsupported}
 _,err:=v.RetirementRuntime.RetireMediaPlacement(ctx,v.Provider.Reader,v.Placement)
 return err
}
func(v CanonicalVideo) Retire(ctx context.Context,a Asset)(Asset,error){
 if !v.match(a){return a,ErrDependencyMismatch}
 return v.coordinator().Delete(ctx,a)
}
var _ CanonicalDeleter = CanonicalVideo{}
var _ storage420.Transport = CanonicalVideo{}
var _ Ingestor = CanonicalVideo{}
var _ ManifestReader = CanonicalVideo{}


// ReadPublicProjection is a server-side public-asset delivery operation.
// The application must authorize the current publication/audience before
// calling and recheck it before sending bytes. No private asset or arbitrary
// object reference is accepted; no viewer is impersonated as the owner.
func(v CanonicalVideo) ReadPublicProjection(ctx context.Context,a Asset)([]byte,error){
 if !v.match(a)||a.State!=StateReady||!validAssetIdentity(a)||hex.EncodeToString(v.Binding.ProvenanceHash[:])!=v.Placement.Object.ShardRoot{return nil,ErrAccessDenied}
 actor:=authority.Actor{Wallet:v.Placement.Consumer}
 if err:=AuthorizePublicProjection(ctx,v.Guard,actor,a,v.Binding);err!=nil{return nil,err}
 body,e,err:=v.Provider.ReadStored(ctx,v.Placement);if err!=nil{return nil,err}
 if !v.whole(e){return nil,ErrCanonicalNotReady}
 if err=AuthorizePublicProjection(ctx,v.Guard,actor,a,v.Binding);err!=nil{return nil,err}
 return body,nil
}
