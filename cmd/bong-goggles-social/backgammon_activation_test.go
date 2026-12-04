package main

import (
 "testing"
 social "github.com/420integrated/420-integrated/services/bong-goggles-account-social"
)

func TestBackgammonActivationFailsClosed(t *testing.T) {
 t.Setenv("SOCIAL420_BACKGAMMON_RELEASE_AUTHORIZATION", "")
 for _, mode := range []string{"", "disabled"} {
  if err := configureBackgammonMultiplayer(mode,nil,false,false,false); err != nil { t.Fatal(err) }
 }
 for _, mode := range []string{"production","true","TRUE","restricted-acceptance","unknown"} {
  if err := configureBackgammonMultiplayer(mode,nil,false,false,false); err == nil { t.Fatal("unqualified mode",mode) }
 }
 sessions := &social.ClassicSessions{Store:&social.Store{},Rooms:&social.ClassicRooms{}}
 for _, deps := range [][3]bool{{false,true,true},{true,false,true},{true,true,false}} {
  if err := configureBackgammonMultiplayer("restricted-acceptance",sessions,deps[0],deps[1],deps[2]); err == nil { t.Fatal("missing dependency accepted",deps) }
  if sessions.Rules != nil || sessions.Bots != nil { t.Fatal("failed configuration mutated registration") }
 }
 if err := configureBackgammonMultiplayer("production",sessions,true,true,true); err == nil { t.Fatal("public activation accepted") }
}

func TestBackgammonProductionAuthorization(t *testing.T) {
 sessions := &social.ClassicSessions{Store:&social.Store{},Rooms:&social.ClassicRooms{}}
 t.Setenv("SOCIAL420_BACKGAMMON_RELEASE_AUTHORIZATION","invalid")
 if err:=configureBackgammonMultiplayer("production",sessions,true,true,true);err==nil{t.Fatal("invalid authorization accepted")}
 t.Setenv("SOCIAL420_BACKGAMMON_RELEASE_AUTHORIZATION",backgammonReleaseEvidence)
 for _,deps:=range [][3]bool{{false,true,true},{true,false,true},{true,true,false}}{
  if err:=configureBackgammonMultiplayer("production",sessions,deps[0],deps[1],deps[2]);err==nil{t.Fatal("missing dependency accepted")}
 }
 if err:=configureBackgammonMultiplayer("production",sessions,true,true,true);err!=nil{t.Fatal(err)}
 if sessions.Rules("backgammon")==nil||len(sessions.Bots)==0{t.Fatal("missing production registration")}
 disabled:= &social.ClassicSessions{Store:&social.Store{},Rooms:&social.ClassicRooms{}}
 if err:=configureBackgammonMultiplayer("disabled",disabled,true,true,true);err!=nil{t.Fatal(err)}
 if disabled.Rules!=nil||disabled.Bots!=nil{t.Fatal("rollback registered Backgammon")}
}
