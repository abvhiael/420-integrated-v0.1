package main

import "testing"

func TestRS10ReleaseAuthorization(t *testing.T) {
 for _, c := range []struct{ mode, evidence string; ok bool }{
 {"", "", true}, {"disabled", "", true}, {"restricted-acceptance", "", true},
 {"production", "", false}, {"production", "invalid", false}, {"production", rollinStonedReleaseEvidence, true}, {"unexpected", rollinStonedReleaseEvidence, false},
 } { if got := authorizeRollinStonedMode(c.mode,c.evidence)==nil; got!=c.ok {t.Errorf("mode %q accepted=%v want %v",c.mode,got,c.ok)} }
 t.Setenv("SOCIAL420_ROLLIN_STONED_RELEASE_AUTHORIZATION",rollinStonedReleaseEvidence)
 if configureRollinStonedMultiplayer("production",nil,true,true,true)==nil {t.Fatal("missing dependencies accepted")}
 if configureRollinStonedMultiplayer("disabled",nil,false,false,false)!=nil {t.Fatal("rollback disabled rejected")}
}
