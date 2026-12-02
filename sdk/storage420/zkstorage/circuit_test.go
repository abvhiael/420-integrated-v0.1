package zkstorage

import (
 "bytes"
 "crypto/rand"
 "math/big"
 "testing"

 "github.com/consensys/gnark-crypto/ecc"
 "github.com/consensys/gnark/backend/groth16"
 "github.com/consensys/gnark/frontend"
 "github.com/consensys/gnark/frontend/cs/r1cs"
)

func TestAuthenticatedEncoding(t *testing.T){
 key:=make([]byte,32);if _,err:=rand.Read(key);err!=nil{t.Fatal(err)}
 ctx:=[32]byte{1}
 for _,n:=range []int{1,PayloadBytes}{
  payload:=bytes.Repeat([]byte{0x42},n)
  s,err:=SealShard(key,ctx,payload);if err!=nil{t.Fatal(err)}
  if len(s)!=ShardBytes{t.Fatal("size")}
  got,err:=OpenShard(key,ctx,s);if err!=nil||!bytes.Equal(got,payload){t.Fatal("round trip",err)}
  if _,err=OpenShard(key,[32]byte{2},s);err==nil{t.Fatal("wrong context accepted")}
  s[100]^=1
  if _,err=OpenShard(key,ctx,s);err==nil{t.Fatal("corruption accepted")}
 }
 if _,err:=SealShard(key,ctx,make([]byte,PayloadBytes+1));err==nil{t.Fatal("oversize accepted")}
}

func TestRealPrivateWitness(t *testing.T){
 key:=make([]byte,32);if _,err:=rand.Read(key);err!=nil{t.Fatal(err)}
 encoded,err:=SealShard(key,[32]byte{1},[]byte("consumer authenticated data"));if err!=nil{t.Fatal(err)}
 root,err:=Commitment(encoded);if err!=nil{t.Fatal(err)}
 w,err:=BuildWitness(encoded,root,[32]byte{0xff,1},[32]byte{0xff,2});if err!=nil{t.Fatal(err)}
 field:=ecc.BN254.ScalarField()
 cs,err:=frontend.Compile(field,r1cs.NewBuilder,&ShardCircuit{});if err!=nil{t.Fatal(err)}
 t.Logf("full shard constraints: %d",cs.GetNbConstraints())
 witness,err:=frontend.NewWitness(w,field);if err!=nil{t.Fatal(err)}
 pk,vk,err:=groth16.Setup(cs);if err!=nil{t.Fatal(err)}
 proof,err:=groth16.Prove(cs,pk,witness);if err!=nil{t.Fatal(err)}
 public,err:=witness.Public();if err!=nil{t.Fatal(err)}
 if err=groth16.Verify(proof,vk,public);err!=nil{t.Fatal(err)}
 reject:=func(label string,bad *ShardCircuit){
  t.Helper()
  x,err:=frontend.NewWitness(bad,field);if err!=nil{return}
  if cs.IsSolved(x)==nil{t.Fatalf("%s satisfied circuit",label)}
 }
 for _,i:=range []int{0,Limbs/2,Limbs-1}{
  bad:=*w;bad.Data[i]=new(big.Int).Xor(w.Data[i].(*big.Int),big.NewInt(1));reject("modified data",&bad)
 }
 bad:=*w;bad.Data[0]=new(big.Int).Lsh(big.NewInt(1),248);reject("oversize limb",&bad)
 bad=*w;bad.Data[Limbs-1]=0;reject("missing data",&bad)
 bad=*w;bad.Root=big.NewInt(42);reject("substituted root",&bad)
 bad=*w;bad.ChallengeHi=123;reject("changed challenge",&bad)
 bad=*w;bad.ScopeLo=123;reject("changed scope",&bad)
 bad=*w;bad.Response=123;reject("changed response",&bad)
 bad=*w;bad.ScopeHi=new(big.Int).Lsh(big.NewInt(1),128);reject("oversize identifier limb",&bad)
 // A genuine proof cannot verify with altered public inputs.
 for _,mutate:=range []func(*ShardCircuit){
  func(x *ShardCircuit){x.Root=42},
  func(x *ShardCircuit){x.ScopeHi=42},
  func(x *ShardCircuit){x.ScopeLo=42},
  func(x *ShardCircuit){x.ChallengeHi=42},
  func(x *ShardCircuit){x.ChallengeLo=42},
  func(x *ShardCircuit){x.Response=42},
 }{
  changed:=*w;mutate(&changed)
  x,err:=frontend.NewWitness(&changed,field);if err!=nil{t.Fatal(err)}
  pub,err:=x.Public();if err!=nil{t.Fatal(err)}
  if groth16.Verify(proof,vk,pub)==nil{t.Fatal("replayed proof with altered public input")}
 }
 altered:=append([]byte(nil),encoded...);altered[0]^=1
 if _,err=BuildWitness(altered,root,[32]byte{1},[32]byte{2});err==nil{t.Fatal("substituted data accepted")}
 if _,err=BuildWitness(encoded[:len(encoded)-1],root,[32]byte{1},[32]byte{2});err==nil{t.Fatal("truncated data accepted")}
}
