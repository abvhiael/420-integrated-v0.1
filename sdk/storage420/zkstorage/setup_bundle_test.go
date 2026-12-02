package zkstorage

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "math/big"
 "os"
 "path/filepath"
 "strings"
 "testing"

 "github.com/consensys/gnark-crypto/ecc"
 "github.com/consensys/gnark/backend/groth16"
 "github.com/consensys/gnark/frontend"
 "github.com/consensys/gnark/frontend/cs/r1cs"
)

const bundleSpec = "420/STORAGE/ZK_FULL_SHARD_MIMC_BN254/V1"

type setupManifest struct {
 Specification string `json:"specification"`
 Trust string `json:"trust"`
 Constraints int `json:"constraints"`
 Files map[string]string `json:"sha256"`
 PublicInputs []string `json:"publicInputs"`
}

// TestPersistConcreteSetup generates one concrete candidate setup; existing
// bundles are read and verified, never silently overwritten. No production
// trust is asserted for a single-party setup. All witnesses are synthetic.
func TestPersistConcreteSetup(t *testing.T) {
 dir:=os.Getenv("STORAGE_SETUP_DIR")
 if dir=="" {t.Skip("explicit output directory required")}
 cs,err:=frontend.Compile(ecc.BN254.ScalarField(),r1cs.NewBuilder,&ShardCircuit{})
 if err!=nil{t.Fatal(err)}
 var relation bytes.Buffer
 if _,err=cs.WriteTo(&relation);err!=nil{t.Fatal(err)}
 files:=map[string][]byte{"shard.r1cs":relation.Bytes()}
 names:=[]string{"shard.r1cs","shard.pk","shard.vk","StorageShardVerifier.sol","proof.bin","public.bin","fixture.json","StorageShardVerifierTest.t.sol"}
 pk:=groth16.NewProvingKey(ecc.BN254)
 vk:=groth16.NewVerifyingKey(ecc.BN254)
 read:=func(name string)[]byte{t.Helper(); b,e:=os.ReadFile(filepath.Join(dir,name));if e!=nil{t.Fatal(e)};return b}
 digest:=func(b []byte)string{a:=sha256.Sum256(b);return hex.EncodeToString(a[:])}
 manifest:=setupManifest{Specification:bundleSpec,Trust:"SINGLE_PARTY_CANDIDATE_NOT_PRODUCTION",Constraints:cs.GetNbConstraints(),Files:map[string]string{},PublicInputs:[]string{"root","scopeHi","scopeLo","challengeHi","challengeLo","response"}}
 existing,statErr:=os.Stat(dir)
 reuse:=statErr==nil
 if reuse{
  if !existing.IsDir(){t.Fatal("bundle path is not directory")}
  var prior setupManifest
  if err=json.Unmarshal(read("manifest.json"),&prior);err!=nil{t.Fatal(err)}
  if prior.Specification!=manifest.Specification||prior.Trust!=manifest.Trust||prior.Constraints!=manifest.Constraints||strings.Join(prior.PublicInputs,",")!=strings.Join(manifest.PublicInputs,",")||len(prior.Files)!=len(names){t.Fatal("invalid bundle manifest")}
  for _,name:=range names{files[name]=read(name);if digest(files[name])!=prior.Files[name]{t.Fatal("digest mismatch",name)}}
  if !bytes.Equal(files["shard.r1cs"],relation.Bytes()){t.Fatal("relation changed; refusing key reuse")}
  manifest=prior
 }else{
  if !os.IsNotExist(statErr){t.Fatal(statErr)}
  pk,vk,err=groth16.Setup(cs);if err!=nil{t.Fatal(err)}
  serialize:=func(name string, obj io.WriterTo){t.Helper();var b bytes.Buffer;if _,e:=obj.WriteTo(&b);e!=nil{t.Fatal(e)};files[name]=b.Bytes()}
  serialize("shard.pk",pk);serialize("shard.vk",vk)
 }
 // Always deserialize exact retained key bytes through validated ReadFrom.
 load:=func(name string,obj io.ReaderFrom){t.Helper();b:=bytes.NewReader(files[name]);if _,e:=obj.ReadFrom(b);e!=nil||b.Len()!=0{t.Fatal("invalid serialized",name,e)}}
 pk=groth16.NewProvingKey(ecc.BN254);vk=groth16.NewVerifyingKey(ecc.BN254)
 load("shard.pk",pk);load("shard.vk",vk)
 var solidity bytes.Buffer
 if err=vk.ExportSolidity(&solidity);err!=nil{t.Fatal(err)}
 source:=strings.Replace(solidity.String(),"contract Verifier {","contract StorageShardVerifier {",1)
 if !strings.Contains(source,"contract StorageShardVerifier {"){t.Fatal("unexpected generator template")}
 if reuse&&!bytes.Equal(files["StorageShardVerifier.sol"],[]byte(source)){t.Fatal("verifier does not match VK")}
 files["StorageShardVerifier.sol"]=[]byte(source)
 // Synthetic fixture bytes only. Real encrypted shards are never exported.
 encoded:=make([]byte,ShardBytes)
 for i:=range encoded{encoded[i]=byte(i*17+11)}
 root,err:=Commitment(encoded);if err!=nil{t.Fatal(err)}
 assignment,err:=BuildWitness(encoded,root,[32]byte{0xff,7},[32]byte{0xfe,8});if err!=nil{t.Fatal(err)}
 full,err:=frontend.NewWitness(assignment,ecc.BN254.ScalarField());if err!=nil{t.Fatal(err)}
 public,err:=full.Public();if err!=nil{t.Fatal(err)}
 // Prove using deserialized key to certify actual key/relation compatibility.
 fresh,err:=groth16.Prove(cs,pk,full);if err!=nil{t.Fatal(err)}
 if err=groth16.Verify(fresh,vk,public);err!=nil{t.Fatal(err)}
 proof:=fresh
 var pb bytes.Buffer
 if _,err=public.WriteTo(&pb);err!=nil{t.Fatal(err)}
 if reuse{
  proof=groth16.NewProof(ecc.BN254);load("proof.bin",proof)
  if !bytes.Equal(pb.Bytes(),files["public.bin"]){t.Fatal("public fixture mismatch")}
 }else{
  var b bytes.Buffer;if _,err=proof.WriteTo(&b);err!=nil{t.Fatal(err)}
  files["proof.bin"]=b.Bytes();files["public.bin"]=pb.Bytes()
 }
 if err=groth16.Verify(proof,vk,public);err!=nil{t.Fatal(err)}
 raw:=proof.(interface{MarshalSolidity()[]byte}).MarshalSolidity()
 if len(raw)!=256{t.Fatal("unexpected EVM proof size",len(raw))}
 fields:=[]frontend.Variable{assignment.Root,assignment.ScopeHi,assignment.ScopeLo,assignment.ChallengeHi,assignment.ChallengeLo,assignment.Response}
 var inputs []string
 for _,v:=range fields{inputs=append(inputs,v.(*big.Int).String())}
 fixture,err:=json.MarshalIndent(struct{Proof string `json:"proof"`;Public []string `json:"public"`}{fmt.Sprintf("0x%x",raw),inputs},"","  ");if err!=nil{t.Fatal(err)}
 fixture=append(fixture,'\n')
 var test strings.Builder
 test.WriteString("// SPDX-License-Identifier: MIT\npragma solidity ^0.8.24;\nimport \"../src/StorageShardVerifier.sol\";\ncontract StorageShardVerifierTest {\n StorageShardVerifier v;\n function setUp() public { v = new StorageShardVerifier(); }\n function fixture() internal pure returns (uint256[8] memory p, uint256[6] memory x) {\n")
 for i:=0;i<8;i++{fmt.Fprintf(&test," p[%d] = uint256(0x%x);\n",i,raw[i*32:(i+1)*32])}
 for i,v:=range inputs{fmt.Fprintf(&test," x[%d] = uint256(%s);\n",i,v)}
 test.WriteString(" }\n function testValid() public view { (uint256[8] memory p,uint256[6] memory x)=fixture(); v.verifyProof(p,x); }\n function testAlteredPublicInputs() public view { for(uint256 i;i<6;i++){ (uint256[8] memory p,uint256[6] memory x)=fixture(); x[i]^=1; (bool ok,)=address(v).staticcall(abi.encodeCall(v.verifyProof,(p,x))); require(!ok,\"altered public input\"); }}\n function testMalformedProof() public view { (uint256[8] memory p,uint256[6] memory x)=fixture(); p[0]=type(uint256).max; (bool ok,)=address(v).staticcall(abi.encodeCall(v.verifyProof,(p,x))); require(!ok,\"malformed proof\"); }\n function testNoncanonicalScalar() public view { (uint256[8] memory p,uint256[6] memory x)=fixture(); x[0]+=21888242871839275222246405745257275088548364400416034343698204186575808495617; (bool ok,)=address(v).staticcall(abi.encodeCall(v.verifyProof,(p,x))); require(!ok,\"field alias\"); }\n function testRuntimeSize() public view { require(address(v).code.length<=24576,\"EIP170\"); }\n}\n")
 for name,b:=range map[string][]byte{"fixture.json":fixture,"StorageShardVerifierTest.t.sol":[]byte(test.String())}{
  if reuse&&!bytes.Equal(files[name],b){t.Fatal("fixture mismatch",name)}
  files[name]=b
 }
 if !reuse{
  for _,name:=range names{manifest.Files[name]=digest(files[name])}
  m,e:=json.MarshalIndent(manifest,"","  ");if e!=nil{t.Fatal(e)}
  // Stage complete bundle on same filesystem and publish atomically.
  parent:=filepath.Dir(dir);if e=os.MkdirAll(parent,0755);e!=nil{t.Fatal(e)}
  tmp,e:=os.MkdirTemp(parent,".storage-setup-");if e!=nil{t.Fatal(e)};defer os.RemoveAll(tmp)
  for _,name:=range names{if e=os.WriteFile(filepath.Join(tmp,name),files[name],0644);e!=nil{t.Fatal(e)}}
  if e=os.WriteFile(filepath.Join(tmp,"manifest.json"),append(m,'\n'),0644);e!=nil{t.Fatal(e)}
  if e=os.Rename(tmp,dir);e!=nil{t.Fatal(e)}
 }
 t.Logf("concrete setup verified: %d constraints, %d proof bytes, relation SHA256 %s, VK SHA256 %s",manifest.Constraints,len(raw),manifest.Files["shard.r1cs"],manifest.Files["shard.vk"])
}
