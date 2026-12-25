package shutterbud

import (
 "context"
 "encoding/hex"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/indexer/decoder"
)

// RegistrationProposal is a release-bound, unsigned governance transaction
// proposal, not a Wallet grant, a registration receipt or an AppStore listing.
type RegistrationProposal struct {
 ChainID string
 To string
 ServiceID string
 Version uint32
 DescriptorHash string
 FinalizedBlock string
 FinalizedHash string
 ApproveData string `json:",omitempty"`
 PublishData string
 RequiredAuthority string
}

func sb17Data(selector string,words ...string)string{v:="0x"+selector;for _,w:=range words{v+=w[2:]};return v}
func registrySelector(signature string)string{return decoder.ProtocolRegistryServiceID(signature)[2:10]}

// PrepareEcosystemRegistration requires explicit approved release commitments
// and reads the actual canonical Registry. Nothing is signed or broadcast.
func(h *Handler) PrepareEcosystemRegistration(ctx context.Context,descriptorHash string)(RegistrationProposal,error){
 var empty RegistrationProposal
 c:=h.ecosystemRegistry
 if c==nil||!rewardHash.MatchString(descriptorHash)||descriptorHash==commerceZero{return empty,ErrInvalid}
 p:=c.Application
 ctx,cancel:=context.WithTimeout(ctx,20*time.Second);defer cancel()
 b,e:=c.snapshot(ctx);if e!=nil{return empty,e}
 if e=c.code(ctx,b,p.Implementation,p.CodeSHA256);e!=nil{return empty,e}
 // Check the exact EVM runtime hash in addition to the release SHA-256 pin.
 var code string
 if e=c.chain.rpc(ctx,"eth_getCode",[]any{p.Implementation,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&code);e!=nil||!strings.HasPrefix(code,"0x")||len(code)<4||len(code)>131074{return empty,ErrInvalid}
 raw,e:=hex.DecodeString(code[2:]);if e!=nil||decoder.ProtocolRegistryServiceID(string(raw))!=p.CodeHash{return empty,ErrInvalid}
 for _,v:=range []struct{selector,want string}{{"da20ec6a",shutterBudServiceID},{"337f3f32",p.ManifestHash},{"67a32810",decoder.ProtocolRegistryServiceID(Origin)}}{
  w,e:=c.chain.one(ctx,b,p.Implementation,v.selector);if e!=nil||w!=v.want{return empty,ErrInvalid}
 }
 // Extension only. Never rewrite a frozen Genesis ID or a current version.
 canonical,e:=c.chain.one(ctx,b,c.Registry,registrySelector("isGenesisCanonicalServiceId(bytes32)"),p.ServiceID);if e!=nil||canonical!=commerceZero{return empty,ErrInvalid}
 current,e:=c.chain.one(ctx,b,c.Registry,registrySelector("currentVersion(bytes32)"),p.ServiceID);if e!=nil||current!=sb17Word(int64(p.Version-1)){return empty,ErrInvalid}
 approved,e:=c.chain.one(ctx,b,c.Registry,registrySelector("approvedServiceIds(bytes32)"),p.ServiceID);if e!=nil{return empty,e}
 out:=RegistrationProposal{ChainID:c.ChainID,To:c.Registry,ServiceID:p.ServiceID,Version:p.Version,DescriptorHash:descriptorHash,FinalizedBlock:b.Number,FinalizedHash:b.Hash,RequiredAuthority:"ProtocolRegistry governance"}
 switch approved{
 case commerceZero:
  out.ApproveData=sb17Data(registrySelector("approveServiceId(bytes32,bytes32)"),p.ServiceID,descriptorHash)
 case sb17Word(1):
  stored,e:=c.chain.one(ctx,b,c.Registry,registrySelector("serviceDescriptorHash(bytes32)"),p.ServiceID);if e!=nil||stored!=descriptorHash{return empty,ErrInvalid}
 default:return empty,ErrInvalid
 }
 out.PublishData=sb17Data(registrySelector("publishRegisteredService(bytes32,address,bytes32,uint32,bool,uint8,bytes32,bytes32,bytes32)"),p.ServiceID,sponsoredWord(p.Implementation),p.MetadataHash,sb17Word(int64(p.Version)),sb17Word(1),sb17Word(2),p.ManifestHash,p.DependencyRoot,p.InterfaceHash)
 if e=c.chain.unchanged(ctx,b);e!=nil{return empty,e}
 return out,nil
}

// PrepareRegistration is intentionally operator-only, not a public HTTP route.
func PrepareRegistration(ctx context.Context,c EcosystemRegistryConfig,descriptorHash string)(RegistrationProposal,error){
 h:=&Handler{};if e:=h.ConfigureEcosystemRegistry(c);e!=nil{return RegistrationProposal{},e}
 return h.PrepareEcosystemRegistration(ctx,descriptorHash)
}
