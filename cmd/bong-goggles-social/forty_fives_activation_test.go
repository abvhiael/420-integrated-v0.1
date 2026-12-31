package main
import "testing"
func TestFF08Activation(t *testing.T){
 for _,v:=range []struct{mode string;rooms,ok bool}{{"",false,true},{"disabled",false,true},{"restricted-acceptance",true,true},{"restricted-acceptance",false,false},{"production",true,false},{"true",true,false}}{if (authorizeFortyFivesMode(v.mode,v.rooms)==nil)!=v.ok{t.Fatal(v)}}
}
