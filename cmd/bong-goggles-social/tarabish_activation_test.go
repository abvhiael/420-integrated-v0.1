package main
import "testing"
func TestTB07ActivationFailClosed(t *testing.T){
 for _,mode:=range []string{"","disabled"}{if e:=configureTarabishMultiplayer(mode,nil,false,false,false);e!=nil{t.Fatal(e)}}
 for _,mode:=range []string{"production","restricted-acceptance","unexpected"}{if e:=configureTarabishMultiplayer(mode,nil,true,true,true);e==nil{t.Fatal("unauthorized activation",mode)}}
}

func TestTB11ReleaseAuthorization(t *testing.T){
 for _,mode:=range []string{"","disabled","restricted-acceptance"}{if e:=authorizeTarabishMode(mode,"","");e!=nil{t.Fatal(e)}}
 if e:=authorizeTarabishMode("production",tarabishReleaseEvidence,"go1.26.12");e!=nil{t.Fatal(e)}
 for _,v:=range [][3]string{{"production","","go1.26.12"},{"production",tarabishReleaseEvidence,"go1.26.11"},{"unexpected",tarabishReleaseEvidence,"go1.26.12"}}{if e:=authorizeTarabishMode(v[0],v[1],v[2]);e==nil{t.Fatal("unauthorized",v)}}
 t.Setenv("SOCIAL420_TARABISH_RELEASE_AUTHORIZATION",tarabishReleaseEvidence)
 if e:=configureTarabishMultiplayer("production",nil,true,true,true);e==nil{t.Fatal("missing runtime authority accepted")}
}
