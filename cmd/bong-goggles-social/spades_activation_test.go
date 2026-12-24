package main
import "testing"
func TestSP10ReleaseAuthorization(t *testing.T){
 for _,mode:=range []string{"","disabled","restricted-acceptance"}{if e:=authorizeSpadesMode(mode,"",false,false,"");e!=nil{t.Fatal(mode,e)}}
 if e:=authorizeSpadesMode("production",spadesReleaseEvidence,true,true,"go1.26.12");e!=nil{t.Fatal(e)}
 for _,c:=range []struct{mode,token,toolchain string;rooms,chat bool}{
  {"production","","go1.26.12",true,true},{"production","wrong","go1.26.12",true,true},{"production",spadesReleaseEvidence,"go1.26.11",true,true},{"production",spadesReleaseEvidence,"go1.26.12",false,true},{"production",spadesReleaseEvidence,"go1.26.12",true,false},{"unrecognized",spadesReleaseEvidence,"go1.26.12",true,true},
 }{if authorizeSpadesMode(c.mode,c.token,c.rooms,c.chat,c.toolchain)==nil{t.Fatal("unauthorized activation",c)}}
}
