package travelapp

import (
 "crypto/ed25519"
 "crypto/rand"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "os"
 "strconv"
 "strings"
 "time"
)

type bnbManifest struct {
 Schema string `json:"schema"`
 Service string `json:"service"`
 Environment string `json:"environment"`
 Origin string `json:"origin"`
 WebOrigin string `json:"web_origin"`
 RegistryRevision int64 `json:"registry_revision"`
 ChainID int64 `json:"chain_id"`
 GenesisHash string `json:"genesis_hash"`
 KeyID string `json:"key_id"`
 PublicKey string `json:"public_key"`
 Revoked bool `json:"revoked"`
 ExpiresAt int64 `json:"expires_at"`
 Checkpoint struct {
  Height int64 `json:"height"`
  Hash string `json:"hash"`
  Finality string `json:"finality"`
  ExpiresAt int64 `json:"expires_at"`
 } `json:"checkpoint"`
}

func bnbHash(raw []byte) string { h:=sha256.Sum256(raw);return hex.EncodeToString(h[:]) }
func bnbHex(s string) bool { b,e:=hex.DecodeString(s);return e==nil&&len(b)==32 }
func bnbApprovedManifest()(bnbManifest,string,error){
 var m bnbManifest
 raw,e:=base64.StdEncoding.DecodeString(os.Getenv("TRAVEL_BNB_DISCOVERY_MANIFEST"))
 sig,se:=base64.StdEncoding.DecodeString(os.Getenv("TRAVEL_BNB_DISCOVERY_MANIFEST_SIGNATURE"))
 key,ke:=base64.StdEncoding.DecodeString(os.Getenv("TRAVEL_BNB_DISCOVERY_APPROVAL_KEY"))
 bad:=errors.New("discovery manifest invalid")
 if e!=nil||se!=nil||ke!=nil||len(key)!=ed25519.PublicKeySize||!ed25519.Verify(ed25519.PublicKey(key),raw,sig)||json.Unmarshal(raw,&m)!=nil{return m,"",bad}
 now:=time.Now().Unix()
 if m.Schema!="bnb-discovery-manifest/v1"||m.Service!="420BnB"||m.Environment==""||m.Environment!=os.Getenv("TRAVEL_BNB_DISCOVERY_ENVIRONMENT")||m.Revoked||m.RegistryRevision<1||m.ChainID<1||!bnbHex(m.GenesisHash)||m.ExpiresAt<=now||m.Checkpoint.Height<1||!bnbHex(m.Checkpoint.Hash)||m.Checkpoint.Finality!="finalized"||m.Checkpoint.ExpiresAt<=now||m.KeyID==""{return m,"",bad}
 revision,re:=strconv.ParseInt(os.Getenv("TRAVEL_BNB_DISCOVERY_REGISTRY_REVISION"),10,64)
 chain,ce:=strconv.ParseInt(os.Getenv("TRAVEL_BNB_DISCOVERY_CHAIN_ID"),10,64)
 height,he:=strconv.ParseInt(os.Getenv("TRAVEL_BNB_DISCOVERY_CHECKPOINT_HEIGHT"),10,64)
 if re!=nil||ce!=nil||he!=nil||revision!=m.RegistryRevision||chain!=m.ChainID||height!=m.Checkpoint.Height||m.GenesisHash!=os.Getenv("TRAVEL_BNB_DISCOVERY_GENESIS_HASH")||m.Checkpoint.Hash!=os.Getenv("TRAVEL_BNB_DISCOVERY_CHECKPOINT_HASH"){return m,"",bad}
 for _,id:=range strings.Split(os.Getenv("TRAVEL_BNB_DISCOVERY_REVOKED_KEYS"),","){if id==m.KeyID{return m,"",bad}}
 return m,bnbHash(raw),nil
}

func bnbNonce()(string,error){b:=make([]byte,32);_,e:=rand.Read(b);return hex.EncodeToString(b),e}

func bnbVerifyResponse(m bnbManifest,manifestHash,nonce,query string,body []byte,h http.Header)bool{
 var c struct{
  Schema string `json:"schema"`
  Manifest string `json:"manifest_sha256"`
  KeyID string `json:"key_id"`
  Nonce string `json:"nonce"`
  Query string `json:"query"`
  Issued int64 `json:"issued_at"`
  Expires int64 `json:"expires_at"`
  Payload string `json:"payload_sha256"`
 }
 raw,e:=base64.StdEncoding.DecodeString(h.Get("X-Discovery-Claims"))
 sig,se:=base64.StdEncoding.DecodeString(h.Get("X-Discovery-Signature"))
 key,ke:=base64.StdEncoding.DecodeString(m.PublicKey)
 if e!=nil||se!=nil||ke!=nil||len(raw)>4096||len(key)!=ed25519.PublicKeySize||!ed25519.Verify(ed25519.PublicKey(key),raw,sig)||json.Unmarshal(raw,&c)!=nil{return false}
 now:=time.Now().Unix()
 return c.Schema=="bnb-discovery-response/v1"&&c.Manifest==manifestHash&&c.KeyID==m.KeyID&&c.Nonce==nonce&&c.Query==query&&c.Payload==bnbHash(body)&&c.Issued<=now&&c.Expires>now&&c.Expires>c.Issued&&c.Expires-c.Issued<=30&&c.Expires<=m.ExpiresAt&&c.Expires<=m.Checkpoint.ExpiresAt
}
