package main
import("errors";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
// GO-4 is restricted acceptance only. No production activation or release token.
func configureGoMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if mode!="restricted-acceptance"||s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("GO-4 requires restricted authenticated rooms, rules and communications; production is not authorized")}
 adapter,e:=social.NewGoRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game=="go"{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1);for game,p:=range oldBots{policies[game]=p};policies["go"]=social.NewGoBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
