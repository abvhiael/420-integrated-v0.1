package zkstorage

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "math/big"
 "os"
 "path/filepath"
 "sync"

 "github.com/consensys/gnark-crypto/ecc"
 "github.com/consensys/gnark/backend/groth16"
 "github.com/consensys/gnark/constraint"
 "github.com/consensys/gnark/frontend"
 "github.com/consensys/gnark/frontend/cs/r1cs"
 "golang.org/x/crypto/sha3"
)

// Bound authenticated V1 artifacts independently of compressed archive size.
const (
 maxRelationBytes int64 = 256 << 20
 maxProvingKeyBytes int64 = 256 << 20
 maxVerifyingKeyBytes int64 = 1 << 20
)

const ProofBytes = 288
const Specification = "420/STORAGE/ZK_FULL_SHARD_MIMC_BN254/V1"

// KeyIdentity must be obtained independently from an authorized deployment
// manifest, never inferred from an untrusted bundle supplied to the prover.
type KeyIdentity struct {
 Relation, ProvingKey, VerifyingKey [32]byte
}

// Prover reuses one authenticated setup. No setup generation occurs here.
type Prover struct {
 mu sync.Mutex
 cs constraint.ConstraintSystem
 pk groth16.ProvingKey
 vk groth16.VerifyingKey
 identity KeyIdentity
}

// LoadProver verifies bounded artifact bytes before decoding, checks the exact
// compiled circuit relation, and rejects trailing bytes. Keys remain private
// to the instance so callers cannot mutate the verified setup.
func LoadProver(dir string, expected KeyIdentity) (*Prover,error) {
 read:=func(name string, digest [32]byte, limit int64)([]byte,error){
  if digest==([32]byte{}) {return nil,errors.New("missing independent artifact digest")}
  f,e:=os.Open(filepath.Join(dir,name));if e!=nil{return nil,e};defer f.Close()
  info,e:=f.Stat();if e!=nil{return nil,e};if !info.Mode().IsRegular()||info.Size()<=0||info.Size()>limit{return nil,fmt.Errorf("invalid artifact size or type: %s (%d bytes; limit %d)",name,info.Size(),limit)}
  b,e:=io.ReadAll(io.LimitReader(f,limit+1));if e!=nil{return nil,e}
  if int64(len(b))>limit||sha256.Sum256(b)!=digest{return nil,fmt.Errorf("artifact digest mismatch: %s",name)}
  return b,nil
 }
 relation,e:=read("shard.r1cs",expected.Relation,maxRelationBytes);if e!=nil{return nil,e}
 pkBytes,e:=read("shard.pk",expected.ProvingKey,maxProvingKeyBytes);if e!=nil{return nil,e}
 vkBytes,e:=read("shard.vk",expected.VerifyingKey,maxVerifyingKeyBytes);if e!=nil{return nil,e}
 cs,e:=frontend.Compile(ecc.BN254.ScalarField(),r1cs.NewBuilder,&ShardCircuit{});if e!=nil{return nil,e}
 var compiled bytes.Buffer
 if _,e=cs.WriteTo(&compiled);e!=nil{return nil,e}
 if !bytes.Equal(relation,compiled.Bytes()){return nil,errors.New("unsupported circuit relation")}
 decode:=func(raw []byte,dst io.ReaderFrom)error{b:=bytes.NewReader(raw);if _,e:=dst.ReadFrom(b);e!=nil{return e};if b.Len()!=0{return errors.New("trailing key bytes")};return nil}
 pk:=groth16.NewProvingKey(ecc.BN254);vk:=groth16.NewVerifyingKey(ecc.BN254)
 if e=decode(pkBytes,pk);e!=nil{return nil,e};if e=decode(vkBytes,vk);e!=nil{return nil,e}
 return &Prover{cs:cs,pk:pk,vk:vk,identity:expected},nil
}

// Window identifies a canonical resolved scheduler window. All fields must be
// read from trusted chain state at a consistent block; this type is not an RPC
// authentication mechanism. Scope V1 is shared with the future settlement caller.
type Window struct {
 ChainID [32]byte
 Scheduler [20]byte
 Agreement, Provider, Commitment, Scheme [32]byte
 Index uint32
 Challenge [32]byte
 Epoch, ProofDeadline uint64
}

// Scope uses Solidity abi.encode(string,uint256,address,bytes32,bytes32,
// bytes32,bytes32,uint32). Never reduce full identifiers modulo the field.
func (w Window) Scope() ([32]byte,error) {
 var zero [32]byte
 if w.ChainID==zero||w.Scheduler==([20]byte{})||w.Agreement==zero||w.Provider==zero||w.Commitment==zero||w.Scheme==zero||w.Challenge==zero||w.Epoch==0||w.ProofDeadline<=w.Epoch||w.Index>=4096{return zero,errors.New("invalid resolved window")}
 const domain="420/STORAGE/PRIVATE_WITNESS_SCOPE/V1"
 var b bytes.Buffer
 word:=func(n uint64){var x [32]byte;new(big.Int).SetUint64(n).FillBytes(x[:]);b.Write(x[:])}
 word(8*32);b.Write(w.ChainID[:]);b.Write(make([]byte,12));b.Write(w.Scheduler[:]);b.Write(w.Agreement[:]);b.Write(w.Provider[:]);b.Write(w.Commitment[:]);b.Write(w.Scheme[:]);word(uint64(w.Index));word(uint64(len(domain)));b.WriteString(domain);b.Write(make([]byte,(32-len(domain)%32)%32))
 h:=sha3.NewLegacyKeccak256();h.Write(b.Bytes());copy(zero[:],h.Sum(nil));return zero,nil
}

// ProofResult contains only public inputs and the Solidity adapter payload.
// No shard, AES key, private assignment or raw gnark witness is exported.
type ProofResult struct {
 Root, Scope, Challenge [32]byte
 Payload [ProofBytes]byte
}

// Generate validates the pinned root and window, proves locally, verifies the
// proof locally using the pinned VK and emits the exact adapter ABI encoding.
func (p *Prover) Generate(encoded []byte,root [32]byte,w Window,now uint64)(ProofResult,error){
 var out ProofResult
 if p==nil||p.cs==nil{return out,errors.New("uninitialized prover")}
 scope,e:=w.Scope();if e!=nil{return out,e}
 if now<w.Epoch||now>w.ProofDeadline||root==([32]byte{}){return out,errors.New("proof outside window or zero root")}
 assignment,e:=BuildWitness(encoded,root,scope,w.Challenge);if e!=nil{return out,e}
 full,e:=frontend.NewWitness(assignment,ecc.BN254.ScalarField());if e!=nil{return out,e}
 public,e:=full.Public();if e!=nil{return out,e}
 p.mu.Lock();defer p.mu.Unlock()
 proof,e:=groth16.Prove(p.cs,p.pk,full);if e!=nil{return out,errors.New("private witness proving failed")}
 if e=groth16.Verify(proof,p.vk,public);e!=nil{return out,errors.New("local proof verification failed")}
 evm,ok:=proof.(interface{MarshalSolidity()[]byte});if !ok{return out,errors.New("unsupported proof encoding")}
 raw:=evm.MarshalSolidity();if len(raw)!=256{return out,errors.New("invalid Solidity proof size")}
 response,ok:=assignment.Response.(*big.Int);if !ok||response.Sign()<0||response.Cmp(ecc.BN254.ScalarField())>=0{return out,errors.New("invalid response")}
 out.Root=root;out.Scope=scope;out.Challenge=w.Challenge;copy(out.Payload[:256],raw);response.FillBytes(out.Payload[256:]);return out,nil
}

// AdapterCalldata encodes verifyScoped(bytes32,bytes32,bytes32,bytes).
// This is read-only candidate verification, not a payment submission.
func (p ProofResult) AdapterCalldata() string {
 h:=sha3.NewLegacyKeccak256();h.Write([]byte("verifyScoped(bytes32,bytes32,bytes32,bytes)"))
 var b bytes.Buffer;b.Write(h.Sum(nil)[:4]);b.Write(p.Root[:]);b.Write(p.Scope[:]);b.Write(p.Challenge[:]);var word [32]byte;new(big.Int).SetUint64(128).FillBytes(word[:]);b.Write(word[:]);new(big.Int).SetUint64(ProofBytes).FillBytes(word[:]);b.Write(word[:]);b.Write(p.Payload[:]);return "0x"+hex.EncodeToString(b.Bytes())
}
