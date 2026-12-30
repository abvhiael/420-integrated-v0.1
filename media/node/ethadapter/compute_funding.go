package ethadapter

import (
 "context"
 "encoding/hex"
 "errors"
 "strings"
 "time"

 medianode "github.com/420integrated/420-integrated/media/node"
)

var ErrComputeBinding = errors.New("420media: canonical Compute binding unavailable or mismatched")

// ComputeFunding composes an existing canonical Compute job with the Media
// market through its existing settlement adapter. It cannot create a Compute
// job, reserve funds, impersonate a requester or assert settlement.
type ComputeFunding struct {
 rpc RPC
 signer Signer
 chainID uint64
 adapter, market, router string
 graph [32]byte
}

func NewComputeFunding(rpc RPC, signer Signer, chainID uint64, adapter,market,router string, graph [32]byte)(*ComputeFunding,error){
 if rpc==nil||signer==nil||chainID==0||!validAddress(adapter)||!validAddress(market)||!validAddress(router)||graph==([32]byte{}){return nil,ErrComputeBinding}
 for _,v:=range []string{adapter,market,router}{if strings.EqualFold(v,"0x"+strings.Repeat("0",40)){return nil,ErrComputeBinding}}
 return &ComputeFunding{rpc:rpc,signer:signer,chainID:chainID,adapter:strings.ToLower(adapter),market:strings.ToLower(market),router:strings.ToLower(router),graph:graph},nil
}

func (f *ComputeFunding) call(ctx context.Context,address string,selector [4]byte,words ...[]byte)([]byte,error){
 var out string
 if err:=f.rpc.Call(ctx,"eth_call",[]any{map[string]any{"to":address,"data":"0x"+hex.EncodeToString(appendSelector(selector,words...))},"latest"},&out);err!=nil{return nil,err}
 return decodeHex(out)
}
func addressWord(b []byte)(string,error){
 if len(b)!=32{return "",ErrComputeBinding}
 for _,v:=range b[:12]{if v!=0{return "",ErrComputeBinding}}
 address:="0x"+hex.EncodeToString(b[12:])
 if address=="0x"+strings.Repeat("0",40){return "",ErrComputeBinding}
 return address,nil
}
func (f *ComputeFunding) check(ctx context.Context)error{
 var raw string
 if err:=f.rpc.Call(ctx,"eth_chainId",[]any{},&raw);err!=nil{return err}
 id,err:=parseHexUint64(raw);if err!=nil||id!=f.chainID{return ErrComputeBinding}
 for _,item:=range []struct{selector [4]byte;address string}{{[4]byte{0x7c,0x8f,0xce,0x23},f.market},{[4]byte{0xd0,0x3b,0xef,0x52},f.router}}{
  raw,err:=f.call(ctx,f.adapter,item.selector);if err!=nil{return err}
  a,err:=addressWord(raw);if err!=nil||a!=item.address{return ErrComputeBinding}
 }
 graph,err:=f.call(ctx,f.router,[4]byte{0xe2,0x24,0xa8,0x28})
 if err!=nil||len(graph)!=32||hex.EncodeToString(graph)!=hex.EncodeToString(f.graph[:]){return ErrComputeBinding}
 return ctx.Err()
}
func (f *ComputeFunding) job(ctx context.Context,id [32]byte)(ContractJob,[32]byte,error){
 var ref [32]byte
 raw,err:=f.call(ctx,f.market,[4]byte{0x38,0xed,0x7c,0xfc},id[:]);if err!=nil{return ContractJob{},ref,err}
 j,err:=decodeJob(id,"0x"+hex.EncodeToString(raw));if err!=nil{return j,ref,err}
 copy(ref[:],raw[8*32:9*32])
 if j.DeadlineUnix==0||j.DeadlineUnix<=uint64(time.Now().Unix())||j.OperatorID==([32]byte{}){return j,ref,ErrComputeBinding}
 return j,ref,nil
}

// BindExisting requests the canonical adapter's existing bind operation only
// after a successful eth_call preflight. The returned transaction hash is
// submission evidence; Observe must confirm the resulting canonical state.
func (f *ComputeFunding) BindExisting(ctx context.Context,mediaJob,computeJob [32]byte)(string,error){
 if mediaJob==([32]byte{})||computeJob==([32]byte{}){return "",ErrComputeBinding}
 if err:=f.check(ctx);err!=nil{return "",err}
 j,_,err:=f.job(ctx,mediaJob)
 if err!=nil||j.Status!=2||j.MaxSpend==0||j.FundedAmount!=0{return "",ErrComputeBinding}
 selector:=[4]byte{0x07,0x35,0x97,0x5c}
 if out,err:=f.call(ctx,f.adapter,selector,mediaJob[:],computeJob[:],f.graph[:]);err!=nil||len(out)!=0{return "",ErrComputeBinding}
 if err=f.check(ctx);err!=nil{return "",err}
 if err=ctx.Err();err!=nil{return "",err}
 tx,err:=f.signer.SendTransaction(ctx,f.adapter,appendSelector(selector,mediaJob[:],computeJob[:],f.graph[:]))
 if err!=nil{return "",err}
 if !validTxHash(tx){return "",ErrComputeBinding}
 return tx,nil
}

type ObservedComputeBinding struct {
 MediaJob,ComputeJob,Graph,Provider,Resource [32]byte
 Payer,Beneficiary string
 FundedCeiling uint64
}

// Observe requires a current funded/running Media job and the exact canonical
// Compute binding. A submitted transaction, opaque reference, or caller's
// requested ceiling alone does not qualify as funding evidence.
func(f *ComputeFunding) Observe(ctx context.Context,mediaJob [32]byte)(ObservedComputeBinding,error){
 var result ObservedComputeBinding
 if mediaJob==([32]byte{}){return result,ErrComputeBinding}
 if err:=f.check(ctx);err!=nil{return result,err}
 j,funding,err:=f.job(ctx,mediaJob)
 if err!=nil||j.Status!=3&&j.Status!=4||funding==([32]byte{})||j.FundedAmount==0||j.FundedAmount>j.MaxSpend{return result,ErrComputeBinding}
 raw,err:=f.call(ctx,f.adapter,[4]byte{0x3a,0x49,0xd7,0x47},mediaJob[:])
 if err!=nil||len(raw)!=9*32{return result,ErrComputeBinding}
 word:=func(i int)[]byte{return raw[i*32:(i+1)*32]}
 mode,err:=wordUint64(word(0));if err!=nil||mode!=2{return result,ErrComputeBinding}
 closed,err:=wordUint64(word(8));if err!=nil||closed!=0{return result,ErrComputeBinding}
 result.MediaJob=mediaJob
 copy(result.ComputeJob[:],word(1));copy(result.Graph[:],word(2));copy(result.Provider[:],word(3));copy(result.Resource[:],word(4))
 result.Payer,err=addressWord(word(5));if err!=nil{return ObservedComputeBinding{},err}
 result.Beneficiary,err=addressWord(word(6));if err!=nil{return ObservedComputeBinding{},err}
 result.FundedCeiling,err=wordUint64(word(7))
 if err!=nil||result.ComputeJob!=funding||result.Graph!=f.graph||result.Provider==([32]byte{})||result.Resource==([32]byte{})||!strings.EqualFold(result.Payer,j.Requester)||result.FundedCeiling!=j.FundedAmount{return ObservedComputeBinding{},ErrComputeBinding}
 terms,err:=f.call(ctx,f.market,[4]byte{0x14,0x39,0xdb,0xea},mediaJob[:])
 if err!=nil||len(terms)!=5*32{return ObservedComputeBinding{},ErrComputeBinding}
 payer,err:=addressWord(terms[:32]);if err!=nil||payer!=result.Payer{return ObservedComputeBinding{},ErrComputeBinding}
 var operator [32]byte;copy(operator[:],terms[32:64])
 beneficiary,err:=addressWord(terms[64:96]);if err!=nil||beneficiary!=result.Beneficiary||operator!=j.OperatorID{return ObservedComputeBinding{},ErrComputeBinding}
 max,err:=wordUint64(terms[96:128]);if err!=nil||max!=j.MaxSpend{return ObservedComputeBinding{},ErrComputeBinding}
 status,err:=wordUint64(terms[128:]);if err!=nil||status!=uint64(j.Status){return ObservedComputeBinding{},ErrComputeBinding}
 if err=f.check(ctx);err!=nil{return ObservedComputeBinding{},err}
 return result,nil
}

// VerifyBoundJob is the worker-side authorization gate. The job supplied by
// the worker is checked against canonical Media and Compute adapter evidence
// immediately before processing or a result-side effect.
func (f *ComputeFunding) VerifyBoundJob(ctx context.Context, job medianode.Job) error {
 observed, err := f.Observe(ctx, job.ID)
 if err != nil { return err }
 current, _, err := f.job(ctx, job.ID)
 if err != nil { return err }
 normalized, err := normalize(current)
 if err != nil { return err }
 if normalized.ID != job.ID || normalized.OperatorID != job.OperatorID ||
  normalized.InputRef != job.InputRef || normalized.CapabilityID != job.CapabilityID ||
  normalized.Status != job.Status || !strings.EqualFold(normalized.Requester,job.Requester) ||
  normalized.MaxSpend != job.MaxSpend || normalized.FundedAmount != job.FundedAmount ||
  !normalized.Deadline.Equal(job.Deadline) || observed.FundedCeiling != job.FundedAmount {
  return ErrComputeBinding
 }
 return ctx.Err()
}
