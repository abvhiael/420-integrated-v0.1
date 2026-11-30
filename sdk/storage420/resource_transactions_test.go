package storage420

import("math/big";"strings";"testing")
func TestA112SDK(t *testing.T){
 c:=big.NewInt(42001);a:="0x"+strings.Repeat("11",20);r:="0x"+strings.Repeat("22",20);id:="0x"+strings.Repeat("33",32);z:=big.NewInt(0)
 g:=ResourceGrantRequest{ID:id,Principal:a,Action:"ResourceIds420.ACTION_SETTLE",ScopeIDs:[]string{id},PerCallLimit:big.NewInt(42),PeriodLimit:z}
 tx,e:=BuildResourceGrant(c,a,r,g);if e!=nil||len(tx.Data)!=650||tx.Value!="0x0"{t.Fatal(tx,e)}
 g.PeriodLimit=big.NewInt(1);g.PeriodSeconds=1;if _,e=BuildResourceGrant(c,a,r,g);e==nil{t.Fatal("metered settlement accepted")}
 if _,e=BuildResourceGrantRevoke(c,a,r,id);e!=nil{t.Fatal(e)}
 if _,e=BuildResourceGrantConsume(c,a,r,id,big.NewInt(-1));e==nil{t.Fatal("negative amount")}
 max:=new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1),128),big.NewInt(1));v,e:=ResourceMaxSpend(max,max);if e!=nil||v.BitLen()!=256{t.Fatal(v,e)}
 if _,e=ResourceMaxSpend(new(big.Int).Add(max,big.NewInt(1)),max);e==nil{t.Fatal("overflow")}
 s,_:=ResourceIdentifier("ResourceIds420.SERVICE_STORE")
 offer,e:=CanonicalResourceOfferID(id,id,s,big.NewInt(2),big.NewInt(3),id,1234);if e!=nil{t.Fatal(e)}
 o,e:=BuildResourceOfferPublish(c,a,r,id,id,s,big.NewInt(2),big.NewInt(3),id,1234);if e!=nil||o.Data[10:74]!=offer[2:]{t.Fatal(o,e)}
 receipt,e:=CanonicalResourceReceiptID(c,r,id,big.NewInt(3),id);if e!=nil{t.Fatal(e)}
 q,e:=BuildResourceReceiptSubmit(c,a,r,id,big.NewInt(3),id);if e!=nil||q.Data[10:74]!=receipt[2:]{t.Fatal(q,e)}
 if _,e=BuildResourceSessionClose(c,a,r,id);e!=nil{t.Fatal(e)}
 if _,e=BuildResourceSessionCancel(c,a,r,id);e!=nil{t.Fatal(e)}
 if _,e=BuildResourceSessionMarkSettled(c,a,r,id,max);e!=nil{t.Fatal(e)}
}
