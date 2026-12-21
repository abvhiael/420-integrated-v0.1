package main
import("testing";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
func TestGO10ProductionAuthorization(t *testing.T){
 for _,mode:=range []string{"","disabled","restricted-acceptance"}{if e:=authorizeGoMode(mode,"");e!=nil{t.Fatal(e)}}
 if authorizeGoMode("production","")==nil||authorizeGoMode("production","forged")==nil||authorizeGoMode("other",goReleaseEvidence)==nil{t.Fatal("unsafe activation")}
 if e:=authorizeGoMode("production",goReleaseEvidence);e!=nil{t.Fatal(e)}
 t.Setenv("SOCIAL420_GO_RELEASE_AUTHORIZATION",goReleaseEvidence)
 if configureGoMultiplayer("production",nil,true,true,true)==nil{t.Fatal("missing dependencies accepted")}
 a,e:=social.NewGoRulesAdapter();if e!=nil{t.Fatal(e)};v,h:=a.Identity();if v!="v1"||h!="86ccdc6c1867beb68b20e4a2b6744877bef7e30a4b0823e89c52a54f9619f9ee"{t.Fatal(v,h)}
}
