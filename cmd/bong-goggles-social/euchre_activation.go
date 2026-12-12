package main

import (
 "errors"
 "os"
 social "github.com/420integrated/420-integrated/services/bong-goggles-account-social"
)
const euchreReleaseEvidence = "eu10:80c8a5069724226ad3bf35e65dc0c64bfc606fd4:99456a1b554f74d40cdf3a909465119d291d70b49c0ab85ec5187718e4bb1d04"
func configureEuchreMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if mode=="production"{if os.Getenv("SOCIAL420_EUCHRE_RELEASE_AUTHORIZATION")!=euchreReleaseEvidence{return errors.New("EU-10 release authorization missing or invalid")}}else if mode!="restricted-acceptance"{return errors.New("Euchre online production activation is not authorized")}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("EU-6 requires authenticated rooms, rules and communications")}
 adapter,e:=social.NewEuchreRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.EuchreGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies[social.EuchreGameID]=social.NewEuchreBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e}
 return nil
}
