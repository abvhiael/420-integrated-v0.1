package main
import "testing"
func TestRUM07Activation(t *testing.T){for _,x:=range []struct{mode string;rooms,ok bool}{{"",false,true},{"disabled",false,true},{"restricted-acceptance",true,true},{"restricted-acceptance",false,false},{"production",true,false},{"unknown",true,false}}{if (authorizeRummyMode(x.mode,x.rooms)==nil)!=x.ok{t.Fatal(x)}}}
