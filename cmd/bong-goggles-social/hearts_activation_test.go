package main
import "testing"
func TestHR8Activation(t *testing.T){
 for _,mode:=range []string{"production","enabled","public","restricted","RESTRICTED-ACCEPTANCE"}{if authorizeHeartsMode(mode,"forged")==nil{t.Fatal("unauthorized mode",mode)}}
 for _,mode:=range []string{"","disabled"}{if e:=configureHeartsMultiplayer(mode,nil,false,false,false);e!=nil{t.Fatal(e)}}
 if configureHeartsMultiplayer("restricted-acceptance",nil,true,true,true)==nil{t.Fatal("missing session authority")}
}
