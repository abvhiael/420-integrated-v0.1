package main
import "testing"
func TestCA05ActivationFailClosed(t *testing.T){for _,x:=range []struct{mode string;rooms,ok bool}{{"",false,true},{"restricted-acceptance",true,true},{"restricted-acceptance",false,false},{"production",true,false},{"unknown",true,false}}{if (authorizeCanastaMode(x.mode,x.rooms)==nil)!=x.ok{t.Fatalf("unexpected activation %q %v",x.mode,x.rooms)}}}
