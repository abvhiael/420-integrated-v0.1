package appgateway

import "testing"

func TestPBApprovedAccountOnly(t *testing.T){
 app,e:=ApprovedApp("puffbuddies")
 if e!=nil||app.Origin!="https://puffbuddies.420integrated.org"||app.Capability!="account-only-no-signing-authority"{t.Fatal("PuffBuddies account-only boundary invalid")}
}
