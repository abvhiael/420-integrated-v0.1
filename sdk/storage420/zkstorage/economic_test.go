package zkstorage

import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "testing"
)

// Dedicated economic fixture: retain one encrypted synthetic shard across
// root creation and the subsequent EVM-derived window proof.
func TestRetainedEconomicProof(t *testing.T) {
 mode:=os.Getenv("STORAGE_ECON_MODE")
 if mode=="" {t.Skip("dedicated economic workflow only")}
 file:=os.Getenv("STORAGE_ECON_SHARD")
 out:=os.Getenv("STORAGE_ECON_OUTPUT")
 if file==""||out=="" {t.Fatal("missing fixture paths")}
 if mode=="root" {
  shard,e:=SealShard(bytes.Repeat([]byte{9},32),[32]byte{1},[]byte("synthetic economic qualification"));if e!=nil{t.Fatal(e)}
  root,e:=Commitment(shard);if e!=nil{t.Fatal(e)}
  if e=os.WriteFile(file,shard,0600);e!=nil{t.Fatal(e)}
  if e=os.WriteFile(out,[]byte("0x"+hex.EncodeToString(root[:])),0600);e!=nil{t.Fatal(e)}
  return
 }
 if mode!="proof"{t.Fatal("invalid mode")}
 decode:=func(s string,dst []byte){t.Helper();b,e:=hex.DecodeString(strings.TrimPrefix(s,"0x"));if e!=nil||len(b)!=len(dst){t.Fatal("invalid public input")};copy(dst,b)}
 dir:=os.Getenv("STORAGE_SDK_BUNDLE")
 raw,e:=os.ReadFile(filepath.Join(dir,"manifest.json"));if e!=nil{t.Fatal(e)}
 var m setupManifest;if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 var identity KeyIdentity
 decode(os.Getenv("STORAGE_RELATION_SHA"),identity.Relation[:]);decode(m.Files["shard.pk"],identity.ProvingKey[:]);decode(os.Getenv("STORAGE_VK_SHA"),identity.VerifyingKey[:])
 p,e:=LoadProver(dir,identity);if e!=nil{t.Fatal(e)}
 shard,e:=os.ReadFile(file);if e!=nil{t.Fatal(e)}
 root,e:=Commitment(shard);if e!=nil{t.Fatal(e)}
 var w Window
 decode(os.Getenv("ECON_CHAIN"),w.ChainID[:]);decode(os.Getenv("ECON_SCHEDULER"),w.Scheduler[:]);decode(os.Getenv("ECON_AGREEMENT"),w.Agreement[:]);decode(os.Getenv("ECON_PROVIDER"),w.Provider[:]);decode(os.Getenv("ECON_COMMITMENT"),w.Commitment[:]);decode(os.Getenv("ECON_SCHEME"),w.Scheme[:]);decode(os.Getenv("ECON_CHALLENGE"),w.Challenge[:])
 number:=func(k string)uint64{n,e:=strconv.ParseUint(os.Getenv(k),10,64);if e!=nil{t.Fatal(e)};return n}
 w.Index=uint32(number("ECON_INDEX"));w.Epoch=number("ECON_EPOCH");w.ProofDeadline=number("ECON_DEADLINE")
 result,e:=p.Generate(shard,root,w,w.Epoch);if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(out,[]byte("0x"+hex.EncodeToString(result.Payload[:])),0600);e!=nil{t.Fatal(e)}
}
