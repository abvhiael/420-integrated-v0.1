package main

import "testing"

func TestMJ10ReleaseAuthorization(t *testing.T){
 for _,v:=range []struct{mode,evidence string;rooms,communications,ok bool}{
  {"","",false,false,true},{"disabled","",false,false,true},{"restricted-acceptance","",true,true,true},
  {"production","",true,true,false},{"production","forged",true,true,false},
  {"production",mahjongReleaseEvidence,false,true,false},{"production",mahjongReleaseEvidence,true,false,false},
  {"production",mahjongReleaseEvidence,true,true,true},{"unknown",mahjongReleaseEvidence,true,true,false},
 }{if (authorizeMahjongMode(v.mode,v.evidence,v.rooms,v.communications)==nil)!=v.ok{t.Fatalf("unexpected mode=%s rooms=%t communications=%t",v.mode,v.rooms,v.communications)}}
}
