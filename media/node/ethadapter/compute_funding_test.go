package ethadapter

import (
 "context"
 "encoding/hex"
 "errors"
 "strings"
 "testing"
 "time"
 "encoding/binary"
)

type dt09ComputeRPC struct {
 status byte
 graph [32]byte
 wrongGraph,wrongPayer,wrongFunding,denyPreflight bool
}
func (r *dt09ComputeRPC) Call(_ context.Context,method string,params any,result any)error{
 if method=="eth_chainId"{*(result.(*string))="0x1a4";return nil}
 if method!="eth_call"{return errors.New("unexpected RPC method")}
 a:=params.([]any)
 data:=a[0].(map[string]any)["data"].(string)
 selector:=data[2:10]
 var b []byte
 mk:=func(n int)[]byte{return make([]byte,n*32)}
 switch selector {
 case "7c8fce23":b=mk(1);b[31]=2
 case "d03bef52":b=mk(1);b[31]=3
 case "e224a828":b=append([]byte(nil),r.graph[:]...);if r.wrongGraph{b[0]^=1}
 case "38ed7cfc":
  b=mk(13);b[31]=4;b[3*32+31]=7;b[5*32+31]=8;b[7*32+31]=9;b[9*32+31]=100
  if r.status>=3{b[8*32+31]=10;b[10*32+31]=50}
  binary.BigEndian.PutUint64(b[11*32+24:12*32],uint64(time.Now().Add(time.Hour).Unix()))
  b[12*32+31]=r.status
 case "0735975c":
  if r.denyPreflight{return errors.New("binding denied")}
  if len(data)!=2+8+3*64{return errors.New("invalid calldata")}
 case "3a49d747":
  b=mk(9);b[31]=2;b[32+31]=10;copy(b[64:96],r.graph[:]);b[3*32+31]=11;b[4*32+31]=12;b[5*32+31]=4;b[6*32+31]=5;b[7*32+31]=50
  if r.wrongPayer{b[5*32+31]=6}
  if r.wrongFunding{b[32+31]=13}
 case "1439dbea":
  b=mk(5);b[31]=4;b[32+31]=9;b[2*32+31]=5;b[3*32+31]=100;b[4*32+31]=r.status
 default:return errors.New("unexpected selector")
 }
 *(result.(*string))="0x"+hex.EncodeToString(b)
 return nil
}
type dt09ComputeSigner struct{calls int; data []byte}
func (s *dt09ComputeSigner)SendTransaction(_ context.Context,_ string,data []byte)(string,error){s.calls++;s.data=append([]byte(nil),data...);return "0x"+strings.Repeat("ab",32),nil}
func dt09Addr(i string)string{return "0x"+strings.Repeat("00",19)+i}
func TestDT09CanonicalComputeBinding(t *testing.T){
 rpc:=&dt09ComputeRPC{status:2,graph:b32(20)};signer:=&dt09ComputeSigner{}
 f,err:=NewComputeFunding(rpc,signer,420,dt09Addr("01"),dt09Addr("02"),dt09Addr("03"),rpc.graph);if err!=nil{t.Fatal(err)}
 ctx:=context.Background()
 rpc.denyPreflight=true
 if _,err=f.BindExisting(ctx,b32(1),b32(10));err==nil||signer.calls!=0{t.Fatal("failed preflight reached signer")}
 rpc.denyPreflight=false
 if tx,err:=f.BindExisting(ctx,b32(1),b32(10));err!=nil||!validTxHash(tx)||signer.calls!=1{t.Fatal(tx,err)}
 if _,err=f.Observe(ctx,b32(1));err==nil{t.Fatal("submission treated as canonical funding")}
 rpc.status=3
 observed,err:=f.Observe(ctx,b32(1));if err!=nil||observed.ComputeJob!=b32(10)||observed.FundedCeiling!=50{t.Fatal(observed,err)}
 rpc.wrongGraph=true;if _,err=f.Observe(ctx,b32(1));err==nil{t.Fatal("graph drift admitted")};rpc.wrongGraph=false
 rpc.wrongPayer=true;if _,err=f.Observe(ctx,b32(1));err==nil{t.Fatal("payer drift admitted")};rpc.wrongPayer=false
 rpc.wrongFunding=true;if _,err=f.Observe(ctx,b32(1));err==nil{t.Fatal("funding mismatch admitted")};rpc.wrongFunding=false
 if _,err=f.BindExisting(ctx,b32(1),b32(10));err==nil||signer.calls!=1{t.Fatal("duplicate funding submission")}
 rpc.status=4
 raw,_,err:=f.job(ctx,b32(1));if err!=nil{t.Fatal(err)}
 job,err:=normalize(raw);if err!=nil{t.Fatal(err)}
 if err=f.VerifyBoundJob(ctx,job);err!=nil{t.Fatal(err)}
 job.FundedAmount=1
 if err=f.VerifyBoundJob(ctx,job);err==nil{t.Fatal("worker job mismatch admitted")}
}
