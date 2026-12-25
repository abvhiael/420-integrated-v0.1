package main
import "testing"
func TestFH05ActivationFailClosed(t *testing.T){
 for _,mode:=range []string{"","disabled"}{if e:=configureFiveHundredMultiplayer(mode,nil,false,false,false);e!=nil{t.Fatal(e)}}
 for _,mode:=range []string{"production","unexpected","restricted-acceptance"}{if e:=configureFiveHundredMultiplayer(mode,nil,false,false,false);e==nil{t.Fatal("unauthorized activation",mode)}}
}
