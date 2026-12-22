package storage

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
)

var ErrMediaProvider = errors.New("canonical media provider operation failed")

// MediaProvider uses the existing 420Store provider transport. Endpoint and
// credentials are operator configuration, not plan fields or browser inputs.
// It cannot create or fund capacity reservations or impersonate a wallet.
type MediaProvider struct {
 Reader RPCStorageReader
 Discovery ResourceDiscovery
 Origin string
 ServiceID string
 ReadToken string
 WriteToken string
 Client *http.Client
}

func (p MediaProvider) client() (*http.Client,error) {
 u,e:=url.Parse(p.Origin)
 if e!=nil||u.Scheme!="https"||u.Host==""||u.User!=nil||u.Path!=""||u.RawQuery!=""||u.Fragment!=""||p.ServiceID==""||strings.TrimSpace(p.ReadToken)==""||strings.TrimSpace(p.WriteToken)==""||p.ReadToken==p.WriteToken{return nil,ErrMediaProvider}
 var c http.Client
 if p.Client!=nil{c=*p.Client}
 c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 if c.Timeout<=0||c.Timeout>45*time.Second{c.Timeout=45*time.Second}
 return &c,nil
}

func (p MediaProvider) resolve(ctx context.Context,in MediaPlacement) (MediaPlacementEvidence,error) {
 var zero MediaPlacementEvidence
 if _,e:=p.client();e!=nil{return zero,e}
 if p.Discovery==nil{return zero,ErrMediaProvider}
 evidence,e:=p.Reader.VerifyMediaPlacement(ctx,in,false);if e!=nil{return zero,e}
 endpoints,e:=p.Discovery.DiscoverResources(ctx,ResourceDiscoveryRequest{Capabilities:[]ResourceCapability{ResourceCapabilityStore}});if e!=nil{return zero,e}
 matches:=0
 for _,v:=range endpoints {
  if v.Capability==ResourceCapabilityStore&&v.State==ResourceServiceRunning&&v.ServiceID==p.ServiceID&&equalHex(v.ProviderID,evidence.ProviderID)&&equalHex(v.NodeID,evidence.Assignment.NodeID)&&v.Endpoint==p.Origin{matches++}
 }
 if matches!=1{return zero,ErrMediaProvider}
 return evidence,nil
}

// Prepare verifies a pre-existing canonical reservation and the exact running
// provider. The upload ID is an application transport correlation digest,
// not a new canonical agreement or commitment ID.
func (p MediaProvider) Prepare(ctx context.Context,in MediaPlacement,idem string) (DeveloperUploadPlan,error) {
 if idem==""||strings.TrimSpace(idem)!=idem||len(idem)>DeveloperUploadMaxIdempotencyKeyBytes{return DeveloperUploadPlan{},ErrDeveloperUpload}
 evidence,e:=p.resolve(ctx,in);if e!=nil{return DeveloperUploadPlan{},e}
 plan:=DeveloperUploadPlan{Version:DeveloperAPIVersion,Object:in.Object,IdempotencyKey:idem,Preconditions:in.Preconditions,ProviderID:evidence.ProviderID,NodeID:evidence.Assignment.NodeID,ServiceID:p.ServiceID}
 raw,e:=json.Marshal(struct{Consumer string;Plan DeveloperUploadPlan}{strings.ToLower(in.Consumer),plan});if e!=nil{return DeveloperUploadPlan{},e}
 sum:=sha256.Sum256(raw);plan.UploadID=hex.EncodeToString(sum[:])
 // Never return a provider credential or direct endpoint to clients.
 return plan,nil
}

func mediaBytes(body io.Reader,object DeveloperObjectRef)([]byte,error){
 if body==nil||object.SizeBytes==0||object.SizeBytes>DefaultDeveloperUploadMaxBytes{return nil,ErrInvalidShard}
 data,e:=io.ReadAll(io.LimitReader(body,int64(object.SizeBytes)+1));if e!=nil{return nil,e}
 sum:=sha256.Sum256(data)
 if uint64(len(data))!=object.SizeBytes||!equalHex(hex.EncodeToString(sum[:]),object.ShardRoot){return nil,ErrCommitmentMismatch}
 return data,nil
}

func (p MediaProvider) read(ctx context.Context,c *http.Client,in MediaPlacement)([]byte,error){
 // Commitment ID has already been verified as canonical bytes32; the
 // canonical provider service indexes by the 0x-prefixed commitment ID.
 id,e:=bytes32Arg(in.Object.CommitmentID);if e!=nil{return nil,e}
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,p.Origin+"/v1/shards/"+wordHex(id),nil);if e!=nil{return nil,e}
 req.Header.Set("Authorization","Bearer "+p.ReadToken)
 req.Header.Set("Accept-Encoding","identity")
 resp,e:=c.Do(req);if e!=nil{return nil,e};defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK||!equalHex(resp.Header.Get("X-420-Agreement-ID"),in.Preconditions.AgreementID)||!equalHex(resp.Header.Get("X-420-Commitment-ID"),in.Object.CommitmentID){return nil,ErrMediaProvider}
 return mediaBytes(resp.Body,in.Object)
}

// VerifyStored checks current canonical authority before and after retrieval.
// It returns no media bytes and is not an end-user read API.
func (p MediaProvider) VerifyStored(ctx context.Context,in MediaPlacement) (MediaPlacementEvidence,error){
 _,evidence,err:=p.ReadStored(ctx,in)
 return evidence,err
}

// ReadStored is a trusted service operation, not a public download endpoint.
// Return bytes only after validating the exact canonical placement again.
func (p MediaProvider) ReadStored(ctx context.Context,in MediaPlacement)([]byte,MediaPlacementEvidence,error){
 var zero MediaPlacementEvidence
 before,e:=p.resolve(ctx,in);if e!=nil{return nil,zero,e}
 c,e:=p.client();if e!=nil{return nil,zero,e}
 body,e:=p.read(ctx,c,in);if e!=nil{return nil,zero,e}
 after,e:=p.resolve(ctx,in);if e!=nil{return nil,zero,e}
 if before.ProviderID!=after.ProviderID||before.Assignment!=after.Assignment||before.ManifestHash!=after.ManifestHash||before.ObjectRoot!=after.ObjectRoot||before.DataShards!=after.DataShards||before.TotalShards!=after.TotalShards||before.ObjectSize!=after.ObjectSize{return nil,zero,ErrMediaProvider}
 return body,after,nil
}

// Ingest validates the exact prepared plan and bytes before contacting the
// provider. Provider PUT is already idempotent by commitment ID. The returned
// receipt requires actual stored-record verification and byte-for-byte readback.
func (p MediaProvider) Ingest(ctx context.Context,in MediaPlacement,plan DeveloperUploadPlan,body io.Reader)(DeveloperUploadReceipt,error){
 var zero DeveloperUploadReceipt
 expected,e:=p.Prepare(ctx,in,plan.IdempotencyKey);if e!=nil{return zero,e};if expected!=plan{return zero,ErrMediaProvider}
 data,e:=mediaBytes(body,in.Object);if e!=nil{return zero,e}
 c,e:=p.client();if e!=nil{return zero,e}
 id,e:=bytes32Arg(in.Object.CommitmentID);if e!=nil{return zero,e}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPut,p.Origin+"/v1/shards/"+wordHex(id),bytes.NewReader(data));if e!=nil{return zero,e}
 req.Header.Set("Authorization","Bearer "+p.WriteToken);req.Header.Set("Content-Type","application/octet-stream")
 resp,e:=c.Do(req);if e!=nil{return zero,e}
 if resp.StatusCode!=http.StatusCreated&&resp.StatusCode!=http.StatusOK{resp.Body.Close();return zero,ErrMediaProvider}
 raw,e:=io.ReadAll(io.LimitReader(resp.Body,8193));resp.Body.Close();if e!=nil||len(raw)>8192{return zero,ErrMediaProvider}
 var record ShardRecord
 if json.Unmarshal(raw,&record)!=nil||record.StoredAt.IsZero()||!equalHex(record.AgreementID,in.Preconditions.AgreementID)||!equalHex(record.CommitmentID,in.Object.CommitmentID)||!equalHex(record.ShardRoot,in.Object.ShardRoot)||record.SizeBytes!=in.Object.SizeBytes{return zero,ErrMediaProvider}
 returned,e:=p.read(ctx,c,in);if e!=nil{return zero,e};if !bytes.Equal(data,returned){return zero,ErrCommitmentMismatch}
 after,e:=p.Prepare(ctx,in,plan.IdempotencyKey);if e!=nil{return zero,e};if after!=plan{return zero,ErrMediaProvider}
 return DeveloperUploadReceipt{Version:DeveloperAPIVersion,UploadID:plan.UploadID,Object:plan.Object,ProviderID:plan.ProviderID,NodeID:plan.NodeID,ServiceID:plan.ServiceID,SizeBytes:record.SizeBytes,ShardRoot:strings.TrimPrefix(strings.ToLower(record.ShardRoot),"0x")},nil
}

// RetireMediaPlacement is a provider-local reconciliation operation. It never
// cancels a live agreement or deletes a shard merely because an application
// deleted a post. Canonical completion and accounting release must already
// be observed. The node's own durable store and capacity are reconciled.
// The caller must be a trusted provider process, not an app HTTP client.
func (r *Runtime) RetireMediaPlacement(ctx context.Context,reader RPCStorageReader,in MediaPlacement)(MediaPlacementEvidence,error){
 var zero MediaPlacementEvidence
 if r==nil||!equalHex(r.nodeID,in.NodeID){return zero,ErrMediaProvider}
 r.mutationMu.Lock();defer r.mutationMu.Unlock()
 evidence,e:=reader.VerifyMediaPlacement(ctx,in,true);if e!=nil{return zero,e}
 id:=evidence.Assignment.CommitmentID
 rc,record,e:=r.store.Open(ctx,id)
 if e==nil{
  if e=rc.Close();e!=nil{return zero,e}
  if !equalHex(record.AgreementID,in.Preconditions.AgreementID)||!equalHex(record.CommitmentID,id)||!equalHex(record.ShardRoot,in.Object.ShardRoot)||record.SizeBytes!=in.Object.SizeBytes{return zero,ErrCommitmentMismatch}
  if e=r.store.Delete(ctx,id);e!=nil{return zero,e}
 }else if !errors.Is(e,ErrShardNotFound){return zero,e}
 records,e:=r.store.List(ctx);if e!=nil{return zero,e}
 for _,record:=range records{if equalHex(record.CommitmentID,id){return zero,ErrMediaProvider}}
 if _,e=r.reconcileCapacity(records);e!=nil{return zero,e}
 return evidence,nil
}
