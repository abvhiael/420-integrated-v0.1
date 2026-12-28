package main

import (
 "errors"
 social "github.com/420integrated/420-integrated/services/bong-goggles-account-social"
)

func configureTarabishMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if mode!="restricted-acceptance"||s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("TB-07 requires restricted authenticated rooms, rules and presence")}
 adapter,e:=social.NewTarabishRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.TarabishGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies[social.TarabishGameID]=social.NewTarabishBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
