package main
import("errors";"os";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
func authorizeHeartsMode(mode,evidence string)error{
 switch mode{case "", "disabled","restricted-acceptance":return nil}
 return errors.New("HR release release authorization missing or invalid")
}
func configureHeartsMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if err:=authorizeHeartsMode(mode,os.Getenv("SOCIAL420_HEARTS_RELEASE_AUTHORIZATION"));err!=nil{return err}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("HR-6 requires restricted authenticated rooms, rules and communications")}
 adapter,e:=social.NewHeartsRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.HeartsGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1);for game,p:=range oldBots{policies[game]=p};policies[social.HeartsGameID]=social.NewHeartsBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
