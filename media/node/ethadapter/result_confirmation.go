package ethadapter

import (
 "context"
 "encoding/hex"
 "errors"
)

var ErrResultUnconfirmed = errors.New("420media: result has not been confirmed")
var ErrResultConflict = errors.New("420media: canonical result conflicts with expected job or output")

// ObserveResult reads the canonical market, not a signer response. Finalized
// state is required for confirmation. A latest-state result that is not yet
// finalized is deliberately unconfirmed; it must not be resubmitted.
func (b *RPCBackend) ObserveResult(ctx context.Context,id,expected [32]byte)(bool,error){
 if id==([32]byte{})||expected==([32]byte{}){return false,ErrResultConflict}
 read:=func(tag string)(ContractJob,[32]byte,error){
  var out string;var ref [32]byte
  data:=appendSelector(b.abi.JobsSelector,id[:])
  if err:=b.rpc.Call(ctx,"eth_call",[]any{map[string]any{"to":b.market,"data":"0x"+hex.EncodeToString(data)},tag},&out);err!=nil{return ContractJob{},ref,err}
  job,err:=decodeJob(id,out);if err!=nil{return job,ref,err}
  raw,err:=decodeHex(out);if err!=nil{return job,ref,err}
  copy(ref[:],raw[6*32:7*32])
  return job,ref,nil
 }
 latest,ref,err:=read("latest")
 if err!=nil{return false,err}
 if latest.OperatorID!=b.operatorID{return false,ErrResultConflict}
 if latest.Status==4&&ref==([32]byte{}){return false,nil}
 if (latest.Status!=5&&latest.Status!=6&&latest.Status!=8)||ref!=expected{return false,ErrResultConflict}
 final,ref,err:=read("finalized")
 if err!=nil{return false,err}
 if final.Status<5&&ref==([32]byte{}){return false,nil}
 if final.OperatorID!=b.operatorID||ref!=expected||(final.Status!=5&&final.Status!=6&&final.Status!=8){return false,ErrResultConflict}
 if final.Requester!=latest.Requester||final.InputRef!=latest.InputRef||final.CapabilityID!=latest.CapabilityID{return false,ErrResultConflict}
 return true,ctx.Err()
}

func (a *Adapter) ObserveResult(ctx context.Context,id,expected [32]byte)(bool,error){
 observer,ok:=a.backend.(interface{ObserveResult(context.Context,[32]byte,[32]byte)(bool,error)})
 if !ok{return false,ErrResultUnconfirmed}
 return observer.ObserveResult(ctx,id,expected)
}
