package main

import (
 "testing"
 social "github.com/420integrated/420-integrated/services/bong-goggles-account-social"
)

func TestBackgammonActivationFailsClosed(t *testing.T) {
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
