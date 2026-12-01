package main

import ("errors"; "fmt"; social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")

// Direct activation without authenticated session dependencies remains denied.
// CK-9 qualified the rules and bot policies; CK-10 authorizes production.
func configureCheckers(mode string) error {
 switch mode {
 case "", "disabled": return nil
 default: return errors.New("SOCIAL420_CHECKERS_MODE: Checkers gameplay is not release-qualified")
 }
}

func configureCheckersMultiplayer(mode string,sessions *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode!="restricted-acceptance"&&mode!="production"{return configureCheckers(mode)}
 if sessions==nil||sessions.Store==nil||sessions.Rooms==nil||!rooms||!rules||!communications{return errors.New("CK-6.1 requires authenticated rooms, journal and presence")}
 adapter,e:=social.NewCheckersRulesAdapter();if e!=nil{return fmt.Errorf("Checkers rules: %w",e)}
 oldRules,oldBots:=sessions.Rules,sessions.Bots
 sessions.Rules=func(game string)social.ClassicRule{if game=="checkers"{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies["checkers"]=social.NewCheckersBotPolicies()
 if e=sessions.EnableBots(policies);e!=nil{sessions.Rules=oldRules;sessions.Bots=oldBots;return e}
 return nil
}
