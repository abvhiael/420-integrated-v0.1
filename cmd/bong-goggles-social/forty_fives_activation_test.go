package main
import "testing"
func TestFF08Activation(t *testing.T){
 for _,v:=range []struct{mode string;rooms,ok bool}{{"",false,true},{"disabled",false,true},{"restricted-acceptance",true,true},{"restricted-acceptance",false,false},{"production",true,false},{"true",true,false}}{if (authorizeFortyFivesMode(v.mode,v.rooms)==nil)!=v.ok{t.Fatal(v)}}
}

// Production is explicit and fail-closed; an old restricted mode remains unchanged.
func TestFF11ProductionActivation(t *testing.T) {
 for _,c:=range []struct{mode,evidence string;rooms,communications,ok bool}{
  {"disabled","",false,false,true},
  {"restricted-acceptance","",true,false,true},
  {"production","",true,true,false},
  {"production","incorrect",true,true,false},
  {"production",fortyFivesReleaseEvidence,false,true,false},
  {"production",fortyFivesReleaseEvidence,true,false,false},
  {"production",fortyFivesReleaseEvidence,true,true,true},
  {"true",fortyFivesReleaseEvidence,true,true,false},
 }{if (authorizeFortyFivesRelease(c.mode,c.evidence,c.rooms,c.communications)==nil)!=c.ok{t.Fatal(c)}}
}
