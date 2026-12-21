package main
import("errors";"os";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
// GO-10 binds production activation to the repository-owner authorized GO-9 evidence.
const goReleaseEvidence="go10:78604fe391ca3afa27b23a37c802f25066f31fe3:3111e6fe1be4eb1ae95c725db89549707919eb5bc2d5a35f9f166eb9bb374326:9b6a77ce96302eaf3a5b85844c20336f198e1c68446292547b658c7a30d3ce81"
func authorizeGoMode(mode,evidence string)error{
 switch mode{case "", "disabled","restricted-acceptance":return nil;case "production":if evidence==goReleaseEvidence{return nil}}
 return errors.New("GO-10 release authorization missing or invalid")
}
func configureGoMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if err:=authorizeGoMode(mode,os.Getenv("SOCIAL420_GO_RELEASE_AUTHORIZATION"));err!=nil{return err}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("GO-10 requires authenticated rooms, rules and communications")}
 adapter,e:=social.NewGoRulesAdapter();if e!=nil{return e};version,hash:=adapter.Identity();if version!="v1"||hash!="86ccdc6c1867beb68b20e4a2b6744877bef7e30a4b0823e89c52a54f9619f9ee"{return errors.New("GO-10 canonical ruleset identity mismatch")}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game=="go"{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1);for game,p:=range oldBots{policies[game]=p};policies["go"]=social.NewGoBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
