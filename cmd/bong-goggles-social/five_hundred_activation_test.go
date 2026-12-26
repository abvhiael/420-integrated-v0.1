package main
import "testing"
func TestFH05ActivationFailClosed(t *testing.T){
 for _,mode:=range []string{"","disabled"}{if e:=configureFiveHundredMultiplayer(mode,nil,false,false,false);e!=nil{t.Fatal(e)}}
 for _,mode:=range []string{"production","unexpected","restricted-acceptance"}{if e:=configureFiveHundredMultiplayer(mode,nil,false,false,false);e==nil{t.Fatal("unauthorized activation",mode)}}
}

func TestFH08ReleaseAuthorization(t *testing.T){
 for _,mode:=range []string{"","disabled","restricted-acceptance"}{if e:=authorizeFiveHundredMode(mode,"","");e!=nil{t.Fatal(e)}}
 if e:=authorizeFiveHundredMode("production",fiveHundredReleaseEvidence,"go1.26.12");e!=nil{t.Fatal(e)}
 for _,v:=range [][3]string{{"production","","go1.26.12"},{"production",fiveHundredReleaseEvidence,"go1.26.11"},{"unexpected",fiveHundredReleaseEvidence,"go1.26.12"}}{if e:=authorizeFiveHundredMode(v[0],v[1],v[2]);e==nil{t.Fatal("unauthorized",v)}}
 t.Setenv("SOCIAL420_FIVE_HUNDRED_RELEASE_AUTHORIZATION",fiveHundredReleaseEvidence)
 if e:=configureFiveHundredMultiplayer("production",nil,true,true,true);e==nil{t.Fatal("missing runtime authority accepted")}
}
