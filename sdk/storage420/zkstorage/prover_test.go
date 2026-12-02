package zkstorage

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

func TestSDKWindowScope(t *testing.T){
 w:=Window{ChainID:[32]byte{31:1},Scheduler:[20]byte{19:2},Agreement:[32]byte{3},Provider:[32]byte{4},Commitment:[32]byte{5},Scheme:[32]byte{6},Challenge:[32]byte{7},Epoch:10,ProofDeadline:20}
 first,e:=w.Scope();if e!=nil{t.Fatal(e)}
 for _,mutate:=range []func(*Window){func(w *Window){w.ChainID[0]^=1},func(w *Window){w.Scheduler[0]^=1},func(w *Window){w.Agreement[0]^=1},func(w *Window){w.Provider[0]^=1},func(w *Window){w.Commitment[0]^=1},func(w *Window){w.Scheme[0]^=1},func(w *Window){w.Index++}}{
  v:=w;mutate(&v);s,e:=v.Scope();if e!=nil||s==first{t.Fatal("scope substitution")}
 }
 w.Challenge=[32]byte{};if _,e=w.Scope();e==nil{t.Fatal("zero challenge accepted")}
}

func TestSDKRetainedSetupProof(t *testing.T){
 dir:=os.Getenv("STORAGE_SDK_BUNDLE");if dir==""{t.Skip("retained bundle required by dedicated qualification")}
 raw,e:=os.ReadFile(filepath.Join(dir,"manifest.json"));if e!=nil{t.Fatal(e)}
 var m setupManifest;if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 parse:=func(s string)[32]byte{t.Helper();var d [32]byte;b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};copy(d[:],b);return d}
 expected:=KeyIdentity{parse(os.Getenv("STORAGE_RELATION_SHA")),parse(m.Files["shard.pk"]),parse(os.Getenv("STORAGE_VK_SHA"))}
 // CI independently pins the complete original artifact ZIP before extracting
 // its manifest. Production callers must obtain all digests from trusted authority.
 p,e:=LoadProver(dir,expected);if e!=nil{t.Fatal(e)}
 wrong:=expected;wrong.ProvingKey[0]^=1;if _,e=LoadProver(dir,wrong);e==nil{t.Fatal("wrong key accepted")}
 encrypted,e:=SealShard(bytes.Repeat([]byte{9},32),[32]byte{1},[]byte("synthetic SDK qualification only"));if e!=nil{t.Fatal(e)}
 root,e:=Commitment(encrypted);if e!=nil{t.Fatal(e)}
 w:=Window{ChainID:[32]byte{31:1},Scheduler:[20]byte{19:2},Agreement:[32]byte{3},Provider:[32]byte{4},Commitment:[32]byte{5},Scheme:[32]byte{6},Challenge:[32]byte{0xff,7},Epoch:10,ProofDeadline:20}
 bad:=root;bad[0]^=1;if _,e=p.Generate(encrypted,bad,w,15);e==nil{t.Fatal("wrong commitment accepted")}
 if _,e=p.Generate(encrypted,root,w,21);e==nil{t.Fatal("expired proof accepted")}
 if _,e=p.Generate(encrypted[:len(encrypted)-1],root,w,15);e==nil{t.Fatal("truncated shard accepted")}
 result,e:=p.Generate(encrypted,root,w,15);if e!=nil{t.Fatal(e)}
 call,e:=hex.DecodeString(result.AdapterCalldata()[2:]);if e!=nil||len(call)!=452||!bytes.Equal(call[164:],result.Payload[:]){t.Fatal("ABI mismatch")}
 if bytes.Contains(call,encrypted){t.Fatal("witness leakage")}
 if sha256.Sum256(result.Payload[:])==([32]byte{}){t.Fatal("empty proof")}
 out:=os.Getenv("STORAGE_SDK_EVM_TEST");if out==""{t.Fatal("EVM test output required")}
 solidity:=fmt.Sprintf(`// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;
import "../src/StorageShardVerifier.sol";
import "../src/StoragePrivateWitnessVerifier420.sol";
contract SDKProofTest {
 function testSDKProof() public {
 StorageShardVerifier core=new StorageShardVerifier();
 StoragePrivateWitnessVerifier420 v=new StoragePrivateWitnessVerifier420(address(core),address(core).codehash,hex"%x",hex"%x",bytes32(uint256(1)));
 bytes32 root=hex"%x";bytes32 scope=hex"%x";bytes32 challenge=hex"%x";
 bytes memory proof=hex"%x";
 require(scope==keccak256(abi.encode("420/STORAGE/PRIVATE_WITNESS_SCOPE/V1",uint256(1),address(2),bytes32(hex"03"),bytes32(hex"04"),bytes32(hex"05"),bytes32(hex"06"),uint32(0))),"scope ABI");
 require(v.verifyScoped(root,scope,challenge,proof),"SDK proof rejected");
 require(!v.verifyScoped(root,scope,challenge^bytes32(uint256(1)),proof),"challenge substitution");
 require(!v.verifyScoped(root,scope^bytes32(uint256(1)),challenge,proof),"scope substitution");
 proof[287]=bytes1(uint8(proof[287])^1);
 require(!v.verifyScoped(root,scope,challenge,proof),"response substitution");
 }
}
`,expected.Relation,expected.VerifyingKey,result.Root,result.Scope,result.Challenge,result.Payload)
 if e=os.WriteFile(out,[]byte(solidity),0600);e!=nil{t.Fatal(e)}
}
