package main

import (
 "errors"
 "os"
 "runtime"
 social "github.com/420integrated/420-integrated/services/bong-goggles-account-social"
)

const tarabishReleaseEvidence="tb11:f44a3b6d4a8a038f66328f5202ece27ef0026774:77301bed30c7ce998aafb33bbbc07325fd6206b4"
const tarabishRulesHash="5c8a407ee2eb505ec6bb1dc36e8bef5a86a77400bc2ecf7f53ad333b93a4ff2c"
func authorizeTarabishMode(mode,evidence,toolchain string)error{
 switch mode{case "","disabled","restricted-acceptance":return nil;case "production":if evidence==tarabishReleaseEvidence&&toolchain=="go1.26.12"{return nil}}
 return errors.New("TB-11 production requires exact release evidence and Go 1.26.12")
}

func configureTarabishMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if e:=authorizeTarabishMode(mode,os.Getenv("SOCIAL420_TARABISH_RELEASE_AUTHORIZATION"),runtime.Version());e!=nil{return e}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("TB-11 requires authenticated rooms, rules and presence")}
 adapter,e:=social.NewTarabishRulesAdapter();if e!=nil{return e};v,h:=adapter.Identity();if v!="v1"||h!=tarabishRulesHash{return errors.New("TB-11 canonical rules identity mismatch")}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.TarabishGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies[social.TarabishGameID]=social.NewTarabishBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
