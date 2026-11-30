package main
import "testing"
func TestCheckersMultiplayerDependencies(t *testing.T){
 for _,mode:=range []string{"","disabled"}{if e:=configureCheckersMultiplayer(mode,nil,false,false,false);e!=nil{t.Fatal(e)}}
 for _,mode:=range []string{"production","true","restricted-acceptance"}{if e:=configureCheckersMultiplayer(mode,nil,false,false,false);e==nil{t.Fatal("unqualified activation",mode)}}
}
