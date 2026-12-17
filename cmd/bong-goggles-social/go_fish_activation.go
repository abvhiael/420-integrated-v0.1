package main
import("errors";"os";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
const goFishReleaseEvidence = "gf10:1d326b0e05992d5bb4e5017a3c288593257584d4:dd2ca804e1d1edd7bcfbe7d2ad861e1bc2957c7971f090e3ac0574b63452630c:36330ab63c706b779dccc9c46d41ccba204a815d48d9284c2aa3c3fb141a7bc9"
func authorizeGoFishMode(mode,evidence string)error{
 switch mode{case "", "disabled","restricted-acceptance":return nil;case "production":if evidence==goFishReleaseEvidence{return nil}}
 return errors.New("GF-10 release authorization missing or invalid")
}
func configureGoFishMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if err:=authorizeGoFishMode(mode,os.Getenv("SOCIAL420_GO_FISH_RELEASE_AUTHORIZATION"));err!=nil{return err}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("GF-6 requires restricted authenticated rooms, rules and communications")}
 adapter,e:=social.NewGoFishRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.GoFishGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1);for game,p:=range oldBots{policies[game]=p};policies[social.GoFishGameID]=social.NewGoFishBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
