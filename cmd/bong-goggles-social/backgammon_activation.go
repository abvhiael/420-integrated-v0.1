package main

import ("errors"; "fmt"; social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")

// BG-7: restricted authenticated multiplayer; public release remains disabled.
func configureBackgammon(mode string) error {
 switch mode {
 case "", "disabled": return nil
 default: return errors.New("SOCIAL420_BACKGAMMON_MODE: Backgammon gameplay is not release-qualified")
 }
}

func configureBackgammonMultiplayer(mode string,sessions *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode!="restricted-acceptance"{return configureBackgammon(mode)}
 if sessions==nil||sessions.Store==nil||sessions.Rooms==nil||!rooms||!rules||!communications{return errors.New("BG-7 requires authenticated rooms, journal and presence")}
 adapter,e:=social.NewBackgammonRulesAdapter();if e!=nil{return fmt.Errorf("Backgammon rules: %w",e)}
 oldRules,oldBots:=sessions.Rules,sessions.Bots
 sessions.Rules=func(game string)social.ClassicRule{if game=="backgammon"{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies["backgammon"]=social.NewBackgammonBotPolicies()
 if e=sessions.EnableBots(policies);e!=nil{sessions.Rules=oldRules;sessions.Bots=oldBots;return e}
 return nil
}
