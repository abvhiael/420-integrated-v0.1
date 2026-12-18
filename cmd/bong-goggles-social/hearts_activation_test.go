package main
import "testing"
func TestHR8Activation(t *testing.T){
 for _,mode:=range []string{"production","enabled","public","restricted","RESTRICTED-ACCEPTANCE"}{if authorizeHeartsMode(mode,"forged")==nil{t.Fatal("unauthorized mode",mode)}}
 for _,mode:=range []string{"","disabled"}{if e:=configureHeartsMultiplayer(mode,nil,false,false,false);e!=nil{t.Fatal(e)}}
 if configureHeartsMultiplayer("restricted-acceptance",nil,true,true,true)==nil{t.Fatal("missing session authority")}
}

func TestHR10ReleaseAuthorization(t *testing.T){
 if err:=authorizeHeartsMode("production",heartsReleaseEvidence);err!=nil{t.Fatal(err)}
 for _,evidence:=range []string{"","invalid",heartsReleaseEvidence+"x"}{if authorizeHeartsMode("production",evidence)==nil{t.Fatal("unauthorized production")}}
 for _,mode:=range []string{"enabled","public","PRODUCTION"}{if authorizeHeartsMode(mode,heartsReleaseEvidence)==nil{t.Fatal("invalid mode",mode)}}
 t.Setenv("SOCIAL420_HEARTS_RELEASE_AUTHORIZATION",heartsReleaseEvidence)
 if configureHeartsMultiplayer("production",nil,true,true,true)==nil{t.Fatal("missing authority")}
 if err:=configureHeartsMultiplayer("disabled",nil,false,false,false);err!=nil{t.Fatal(err)}
}
