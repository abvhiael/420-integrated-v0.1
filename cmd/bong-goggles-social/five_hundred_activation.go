package main
import("errors";"os";"runtime";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
const fiveHundredReleaseEvidence="fh08:cb65a474cea800eb3450b374355c012d22cbb079:a0e5b7dc47ab8bd3d0571bcfff0d09f0b286d0f8"
const fiveHundredRulesHash="c5d57590120c4b59936cd507ae34ed67994ece4b869d5f3e8aeb539c1cf134f6"
func authorizeFiveHundredMode(mode,evidence,toolchain string)error{
 switch mode{case "","disabled","restricted-acceptance":return nil;case "production":if evidence==fiveHundredReleaseEvidence&&toolchain=="go1.26.12"{return nil}}
 return errors.New("FH-08 production authorization or qualified toolchain unavailable")
}
func configureFiveHundredMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if e:=authorizeFiveHundredMode(mode,os.Getenv("SOCIAL420_FIVE_HUNDRED_RELEASE_AUTHORIZATION"),runtime.Version());e!=nil{return e}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("FH-08 requires authenticated rooms, rules and communications")}
 adapter,e:=social.NewFiveHundredRulesAdapter();if e!=nil{return e};version,hash:=adapter.Identity();if version!="v1"||hash!=fiveHundredRulesHash{return errors.New("FH-08 canonical rules identity mismatch")}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.FiveHundredGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1);for game,p:=range oldBots{policies[game]=p};policies[social.FiveHundredGameID]=social.NewFiveHundredBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
