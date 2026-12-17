package main
import "testing"
func TestGoFishProductionAuthorization(t *testing.T){
 for _,c:=range []struct{mode,evidence string;ok bool}{{"","",true},{"disabled","",true},{"restricted-acceptance","",true},{"production","",false},{"production","wrong",false},{"production",goFishReleaseEvidence,true},{"unexpected",goFishReleaseEvidence,false}}{
  if (authorizeGoFishMode(c.mode,c.evidence)==nil)!=c.ok{t.Errorf("mode %q authorization mismatch",c.mode)}
 }
 t.Setenv("SOCIAL420_GO_FISH_RELEASE_AUTHORIZATION",goFishReleaseEvidence)
 if configureGoFishMultiplayer("production",nil,true,true,true)==nil{t.Fatal("missing dependencies accepted")}
 if configureGoFishMultiplayer("disabled",nil,false,false,false)!=nil{t.Fatal("rollback rejected")}
}
