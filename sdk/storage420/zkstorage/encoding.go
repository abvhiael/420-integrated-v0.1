package zkstorage

import (
 "crypto/aes"
 "crypto/cipher"
 "crypto/rand"
 "encoding/binary"
 "errors"
 "fmt"
 "math/big"

 "github.com/consensys/gnark-crypto/ecc/bn254/fr/mimc"
)

const PayloadBytes = ShardBytes-12-16-4

// SealShard encrypts an already assigned data or parity shard. The caller must
// supply a unique, consumer-controlled AES-256 key and authenticated context.
// Context is the canonical immutable object/shard identity, not a proof window.
func SealShard(key []byte, context [32]byte, payload []byte) ([]byte,error) {
 if len(payload)==0 || len(payload)>PayloadBytes {return nil,errors.New("invalid payload size")}
 g,err:=aead(key,context);if err!=nil{return nil,err}
 plain:=make([]byte,ShardBytes-12-16)
 binary.BigEndian.PutUint32(plain,uint32(len(payload)))
 copy(plain[4:],payload)
 nonce:=make([]byte,12)
 if _,err=rand.Read(nonce);err!=nil{return nil,err}
 return g.Seal(nonce,nonce,plain,context[:]),nil
}

func OpenShard(key []byte,context [32]byte,encoded []byte) ([]byte,error) {
 if len(encoded)!=ShardBytes{return nil,errors.New("invalid encoded shard length")}
 g,err:=aead(key,context);if err!=nil{return nil,err}
 plain,err:=g.Open(nil,encoded[:12],encoded[12:],context[:]);if err!=nil{return nil,err}
 n:=int(binary.BigEndian.Uint32(plain))
 if n<=0||n>PayloadBytes{return nil,errors.New("invalid authenticated length")}
 for _,b:=range plain[4+n:] {if b!=0{return nil,errors.New("noncanonical padding")}}
 return append([]byte(nil),plain[4:4+n]...),nil
}

func aead(key []byte,context [32]byte)(cipher.AEAD,error){
 if len(key)!=32||context==([32]byte{}){return nil,errors.New("AES-256 key and nonzero context required")}
 b,err:=aes.NewCipher(key);if err!=nil{return nil,err}
 return cipher.NewGCM(b)
}

func hashFields(values ...*big.Int)(*big.Int,error){
 h:=mimc.NewMiMC()
 for _,v:=range values {
  if v==nil||v.Sign()<0||v.BitLen()>256{return nil,errors.New("invalid field encoding")}
  if _,err:=h.Write(v.FillBytes(make([]byte,32)));err!=nil{return nil,err}
 }
 return new(big.Int).SetBytes(h.Sum(nil)),nil
}
func num(n int64)*big.Int{return big.NewInt(n)}
func limbs(encoded []byte)([]*big.Int,error){
 if len(encoded)!=ShardBytes{return nil,fmt.Errorf("expected %d encoded bytes",ShardBytes)}
 out:=make([]*big.Int,Limbs)
 for i:=range out{out[i]=new(big.Int).SetBytes(encoded[i*LimbBytes:(i+1)*LimbBytes])}
 return out,nil
}

// Commitment is the consumer-computed content root for this encoding scheme.
// It is not the legacy Keccak root; adapters must enforce the scheme identity.
func Commitment(encoded []byte)([32]byte,error){
 var out [32]byte
 data,err:=limbs(encoded);if err!=nil{return out,err}
 v,err:=hashFields(append([]*big.Int{num(rootDomain),num(ShardBytes)},data...)...)
 if err!=nil{return out,err};v.FillBytes(out[:]);return out,nil
}

// BuildWitness checks the consumer-pinned root before constructing a private
// witness. Scope must bind chain, scheduler, agreement, provider, commitment,
// scheme and window; challenge must be the canonical 8A.7.2 challenge ID.
func BuildWitness(encoded []byte,expectedRoot,scope,challenge [32]byte)(*ShardCircuit,error){
 if scope==([32]byte{})||challenge==([32]byte{}){return nil,errors.New("zero scope or challenge")}
 root,err:=Commitment(encoded);if err!=nil{return nil,err}
 if root!=expectedRoot{return nil,errors.New("commitment mismatch")}
 data,err:=limbs(encoded);if err!=nil{return nil,err}
 hi,lo:=new(big.Int).SetBytes(scope[:16]),new(big.Int).SetBytes(scope[16:])
 ch,cl:=new(big.Int).SetBytes(challenge[:16]),new(big.Int).SetBytes(challenge[16:])
 rr:=new(big.Int).SetBytes(root[:])
 response,err:=hashFields(append([]*big.Int{num(responseDomain),hi,lo,ch,cl,rr,num(ShardBytes)},data...)...)
 if err!=nil{return nil,err}
 w:=&ShardCircuit{Root:rr,ScopeHi:hi,ScopeLo:lo,ChallengeHi:ch,ChallengeLo:cl,Response:response}
 for i,v:=range data{w.Data[i]=v}
 return w,nil
}
