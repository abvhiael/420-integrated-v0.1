package storage

import (
 "context"
 "encoding/hex"
 "fmt"
 "strings"
 "time"
 "math"
)

// MediaPlacement binds an operator-selected Storage agreement to the exact
// canonical object, manifest placement and reservation. The consumer is the
// independently authenticated wallet, NEVER an app-scoped 420ID subject.
type MediaPlacement struct {
 Consumer string
 Object DeveloperObjectRef
 Preconditions DeveloperUploadPreconditions
 NodeID string
}

type MediaPlacementEvidence struct {
 Block BlockRef
 ProviderID string
 Assignment Assignment
 Retired bool
 ManifestHash string
 ObjectRoot string
 DataShards uint32
 TotalShards uint32
 ObjectSize uint64
}

// VerifyMediaPlacement reads one canonical block, verifies all linked records,
// and checks that the block was not replaced during the read. It does not
// create an agreement, reserve capacity, or sign a transaction. Those remain
// explicit canonical owner/provider operations.
func (r RPCStorageReader) VerifyMediaPlacement(ctx context.Context, in MediaPlacement, retired bool) (MediaPlacementEvidence,error) {
 var out MediaPlacementEvidence
 if err:=r.validate();err!=nil{return out,err}
 if strings.TrimSpace(in.Consumer)!=in.Consumer||!validHexAddress(in.Consumer){return out,ErrInvalidChainState}
 ownerBytes,err:=hex.DecodeString(strings.TrimPrefix(strings.ToLower(in.Consumer),"0x"));if err!=nil||len(ownerBytes)!=20{return out,ErrInvalidChainState}
 var owner [32]byte;copy(owner[12:],ownerBytes);if zeroWord(owner){return out,ErrInvalidChainState}
 ids:=[]string{in.Preconditions.AgreementID,in.Preconditions.CapacityReservationID,in.Preconditions.CommitmentID,in.Object.ObjectID,in.Object.ManifestID,in.Object.ShardRoot,in.NodeID,in.Object.CommitmentID}
 words:=make([][32]byte,len(ids));for i,id:=range ids{words[i],err=bytes32Arg(id);if err!=nil||zeroWord(words[i]){return out,ErrInvalidChainState}}
 aid,rid,cid,oid,mid,root,nid:=words[0],words[1],words[2],words[3],words[4],words[5],words[6]
 if in.Preconditions.CommitmentID!=wordHex(cid)||in.Preconditions.AgreementID!=wordHex(aid)||in.Preconditions.CapacityReservationID!=wordHex(rid)||in.Object.ObjectID!=wordHex(oid)||in.Object.ManifestID!=wordHex(mid)||in.Object.CommitmentID!=wordHex(cid)||in.NodeID!=wordHex(nid)||in.Object.ShardRoot!=hex.EncodeToString(root[:])||cid!=words[7]||in.Object.SizeBytes==0||in.Object.SizeBytes>DefaultDeveloperUploadMaxBytes{return out,ErrInvalidChainState}
 block,err:=r.Backend.LatestBlock(ctx);if err!=nil{return out,err}
 tag:=fmt.Sprintf("0x%x",block.Number)
 call:=func(address,sig string,n int,args ...[32]byte)([][32]byte,error){
  raw,e:=r.Backend.EthCall(ctx,address,calldata(sig,args...),tag);if e!=nil{return nil,e}
  w,e:=abiWords(raw,n);if e!=nil||len(w)!=n{return nil,ErrInvalidChainState};return w,nil
 }
 a,err:=call(r.Contracts.Agreement,"getAgreement(bytes32)",18,aid);if err!=nil{return out,err}
 size,sok:=wordUint64(a[10]);start,stok:=wordUint64(a[11]);end,eok:=wordUint64(a[12]);state,ok:=wordUint64(a[16])
 if !ok||!sok||!stok||!eok||start>=end||end>math.MaxInt64||size!=in.Object.SizeBytes||!wordBool(a[17])||a[0]!=owner||a[2]!=oid||a[3]!=root||a[8]!=cid||a[9]!=rid||zeroWord(a[4])||zeroWord(a[7]){return out,ErrInvalidChainState}
 // Active agreements cannot be cancelled early. Retirement confirmation
 // requires completed agreement, released capacity and expired commitment.
 if (!retired&&state!=2)||(retired&&state!=3){return out,ErrInactiveAssignment}
 canonical,err:=call(r.Contracts.Manifest,"canonicalManifestId(address,bytes32,bytes32)",1,owner,oid,a[4]);if err!=nil{return out,err};if canonical[0]!=mid{return out,ErrInvalidChainState}
 m,err:=call(r.Contracts.Manifest,"getManifest(bytes32)",13,mid);if err!=nil{return out,err}
 data,dok:=wordUint64(m[8]);total,tok:=wordUint64(m[9]);placed,pok:=wordUint64(m[10])
 ad,adok:=wordUint64(a[14]);at,atok:=wordUint64(a[15]);osize,osok:=wordUint64(m[6])
 if !dok||!tok||!pok||!adok||!atok||!osok||osize==0||data==0||total<data||total>1024||placed!=total||ad!=data||at!=total||uint64(in.Object.ShardIndex)>=total||!wordBool(m[11])||!wordBool(m[12])||m[0]!=owner||m[1]!=oid||m[3]!=a[4]||zeroWord(m[2]){return out,ErrInvalidChainState}
 p,err:=call(r.Contracts.Manifest,"placementAt(bytes32,uint32)",8,mid,uintWord(uint64(in.Object.ShardIndex)));if err!=nil{return out,err}
 ps,psok:=wordUint64(p[5]);pi,piok:=wordUint64(p[6])
 if !psok||!piok||ps!=size||pi!=uint64(in.Object.ShardIndex)||!wordBool(p[7])||p[0]!=mid||p[1]!=aid||p[2]!=cid||p[3]!=nid||p[4]!=root{return out,ErrInvalidChainState}
 c,err:=call(r.Contracts.Commitment,"getCommitment(bytes32)",10,cid);if err!=nil{return out,err}
 cs,csok:=wordUint64(c[6]);cstart,ctok:=wordUint64(c[7]);cend,ceok:=wordUint64(c[8])
 if !csok||!ctok||!ceok||!wordBool(c[9])||zeroWord(c[0])||c[1]!=nid||c[2]!=a[7]||c[3]!=root||cs!=size||cstart!=start||cend!=end{return out,ErrInvalidChainState}
 reservation,err:=call(r.Contracts.Capacity,"getReservation(bytes32)",6,rid);if err!=nil{return out,err}
 rs,rsok:=wordUint64(reservation[2]);release,rok:=wordUint64(reservation[3])
 if !rsok||!rok||rs!=size||release!=end||!wordBool(reservation[5])||reservation[0]!=nid||reservation[1]!=aid{return out,ErrInvalidChainState}
 active,err:=call(r.Contracts.Agreement,"isEffective(bytes32)",1,aid);if err!=nil{return out,err}
 live,err:=call(r.Contracts.Commitment,"isLive(bytes32)",1,cid);if err!=nil{return out,err}
 reserved,err:=call(r.Contracts.Capacity,"isReservationActive(bytes32)",1,rid);if err!=nil{return out,err}
 want:=uintWord(1);if retired{want=uintWord(0)}
 if active[0]!=want||live[0]!=want||reserved[0]!=want||reservation[4]!=want{return out,ErrInactiveAssignment}
 if retired {
  // Expiry alone does not prove release of canonical accounting exposure.
  for _,q:=range []struct{address string;id [32]byte}{{r.Contracts.Agreement,aid},{r.Contracts.Capacity,rid},{r.Contracts.Commitment,cid}} {
   // Capacity releases its collateral through releaseCapacity; its active
   // bit above is authoritative. The other registries expose release flags.
   if q.address==r.Contracts.Capacity{continue}
   released,e:=call(q.address,"collateralReleased(bytes32)",1,q.id);if e!=nil{return out,e};if released[0]!=uintWord(1){return out,ErrInactiveAssignment}
  }
 }
 check,err:=r.Backend.BlockByNumber(ctx,block.Number);if err!=nil{return out,err}
 if check.Number!=block.Number||!strings.EqualFold(check.Hash,block.Hash){return out,ErrInvalidChainState}
 out=MediaPlacementEvidence{Block:block,ProviderID:wordHex(c[0]),Assignment:Assignment{AgreementID:wordHex(aid),CommitmentID:wordHex(cid),NodeID:wordHex(nid),ShardRoot:hex.EncodeToString(root[:]),SizeBytes:size,StartTime:time.Unix(int64(start),0).UTC(),EndTime:time.Unix(int64(end),0).UTC(),Active:!retired},Retired:retired,ManifestHash:wordHex(m[3]),ObjectRoot:wordHex(m[2]),ObjectSize:osize,DataShards:uint32(data),TotalShards:uint32(total)}
 return out,nil
}
