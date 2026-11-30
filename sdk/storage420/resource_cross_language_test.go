package storage420
import("encoding/json";"os";"math/big";"strings";"testing")
func TestA112CrossLanguage(t *testing.T){
 b,e:=os.ReadFile("testdata/a112-generated.json");if os.IsNotExist(e){if os.Getenv("CI")=="true"{t.Fatal(e)};t.Skip("generate vectors with scripts/resource-a112-vectors.py")};if e!=nil{t.Fatal(e)}
 var v map[string]string;if e=json.Unmarshal(b,&v);e!=nil{t.Fatal(e)}
 c:=big.NewInt(42001);a:="0x"+strings.Repeat("11",20);r:="0x"+strings.Repeat("22",20);id:="0x"+strings.Repeat("33",32)
 s,_:=ResourceIdentifier("ResourceIds420.SERVICE_STORE")
 offer,e:=CanonicalResourceOfferID(id,id,s,big.NewInt(2),big.NewInt(3),id,1234);if e!=nil||offer!=v["offer"]{t.Fatal(offer,e)}
 receipt,e:=CanonicalResourceReceiptID(c,r,id,big.NewInt(3),id);if e!=nil||receipt!=v["receipt"]{t.Fatal(receipt,e)}
 session,e:=CanonicalResourceSessionID(c,r,a,id,big.NewInt(7));if e!=nil||session!=v["session"]{t.Fatal(session,e)}
 g:=ResourceGrantRequest{ID:id,Principal:a,Action:"ResourceIds420.ACTION_SETTLE",ScopeIDs:[]string{id},PerCallLimit:big.NewInt(42),PeriodLimit:big.NewInt(0)}
 tx,e:=BuildResourceGrant(c,a,r,g);if e!=nil||tx.Data!=v["grant"]{t.Fatal(tx,e)}
 max:=new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1),128),big.NewInt(1));spend,e:=ResourceMaxSpend(max,max);if e!=nil||spend.String()!=v["maxSpend"]{t.Fatal(spend,e)}
}
