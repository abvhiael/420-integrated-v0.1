package storage420

import (
 "math/big"
 "strings"
 "testing"
)

func TestResourceSessionMigration(t *testing.T) {
 chain:=big.NewInt(42001); registry:="0x"+strings.Repeat("11",20); consumer:="0x"+strings.Repeat("22",20); offer:="0x"+strings.Repeat("33",32)
 tx,e:=BuildResourceSessionOpen(chain,registry,consumer,offer,big.NewInt(10),1234,big.NewInt(7))
 if e!=nil {t.Fatal(e)}
 if tx.Selector!=resourceHash([]byte(ResourceSessionOpenSignature))[:10] || tx.Selector==resourceHash([]byte(ResourceSessionLegacySignature))[:10] {t.Fatal("selector migration")}
 if tx.Data!=tx.Selector+offer[2:]+uintArg(10)+uintArg(1234)+uintArg(7)||tx.From!=consumer||tx.To!=registry||tx.Value!="0x0"||tx.ChainID!="0xa411" {t.Fatal("transaction encoding")}
 for _,v:=range []struct{chain *big.Int;r,c,o string;n *big.Int}{{big.NewInt(42002),registry,consumer,offer,big.NewInt(7)},{chain,consumer,consumer,offer,big.NewInt(7)},{chain,registry,registry,offer,big.NewInt(7)},{chain,registry,consumer,"0x"+strings.Repeat("44",32),big.NewInt(7)},{chain,registry,consumer,offer,big.NewInt(8)}} {
  id,e:=CanonicalResourceSessionID(v.chain,v.r,v.c,v.o,v.n);if e!=nil||id==tx.SessionID{t.Fatal("domain collision",e)}
 }
 for _,u:=range []*big.Int{nil,big.NewInt(0),big.NewInt(-1),new(big.Int).Lsh(big.NewInt(1),128)} {
  if _,e:=BuildResourceSessionOpen(chain,registry,consumer,offer,u,1234,big.NewInt(7));e==nil{t.Fatal("invalid units accepted")}
 }
 if _,e:=BuildResourceSessionOpen(chain,registry,consumer,offer,big.NewInt(1),1234,new(big.Int).Lsh(big.NewInt(1),256));e==nil{t.Fatal("nonce overflow")}
 if _,e:=BuildResourceSessionOpen(chain,registry,consumer,offer,big.NewInt(1),0,big.NewInt(7));e==nil{t.Fatal("zero expiry")}
 if _,e:=BuildResourceSessionOpen(chain,registry,consumer,offer,big.NewInt(1),1234,big.NewInt(0));e!=nil{t.Fatal("zero nonce rejected",e)}
}
