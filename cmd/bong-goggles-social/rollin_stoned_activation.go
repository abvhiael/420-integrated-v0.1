package main

import (
 "errors"
 "os"
 social "github.com/420integrated/420-integrated/services/bong-goggles-account-social"
)
const rollinStonedReleaseEvidence = "rs10:28c0cacc51a1768f28fd87330d643b96992f23cf:c823f173930a9f0219431a47ce632f47f14988d02d03422a0fb43ba9c5a7f6f1:c71998d400c4a95ccc43ba4eccbfb49ca2d40a254c3b83b1157ec1f6f806da61"

func authorizeRollinStonedMode(mode, evidence string) error {
 switch mode {
 case "", "disabled", "restricted-acceptance": return nil
 case "production":
  if evidence == rollinStonedReleaseEvidence { return nil }
 }
 return errors.New("RS-10 release authorization missing or invalid")
}

func configureRollinStonedMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if err:=authorizeRollinStonedMode(mode,os.Getenv("SOCIAL420_ROLLIN_STONED_RELEASE_AUTHORIZATION"));err!=nil{return err}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("RS-6 requires authenticated rooms, rules and communications")}
 adapter,e:=social.NewRollinStonedRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.RollinStonedGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies[social.RollinStonedGameID]=social.NewRollinStonedBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e}
 return nil
}
