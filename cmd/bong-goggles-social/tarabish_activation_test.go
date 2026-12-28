package main
import "testing"
func TestTB07ActivationFailClosed(t *testing.T){
 for _,mode:=range []string{"","disabled"}{if e:=configureTarabishMultiplayer(mode,nil,false,false,false);e!=nil{t.Fatal(e)}}
 for _,mode:=range []string{"production","restricted-acceptance","unexpected"}{if e:=configureTarabishMultiplayer(mode,nil,true,true,true);e==nil{t.Fatal("unauthorized activation",mode)}}
}
