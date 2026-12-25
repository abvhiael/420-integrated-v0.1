package main
import("errors";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
func configureFiveHundredMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if mode!="restricted-acceptance"||s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("FH-05 requires restricted authenticated rooms, rules and communications; production not authorized")}
 adapter,e:=social.NewFiveHundredRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.FiveHundredGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1);for game,p:=range oldBots{policies[game]=p};policies[social.FiveHundredGameID]=social.NewFiveHundredBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
