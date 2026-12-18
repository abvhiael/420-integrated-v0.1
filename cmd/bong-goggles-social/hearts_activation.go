package main
import("errors";"os";social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
const heartsReleaseEvidence = "hr10:9d70ae7146a63e8209acbcc5fc41704f0505b9da:5984b20457b4393251045a075d5e37ec85c8da2da5ef2271928fb0c832a34264:50d7bf6e50ec7d6bc0d12a880b8ac9ba3756dd1e9c7066521442198147bf78c2:35bc71b1b79e495acd3a41681c3e8b0993b6de0ee41511a936f04e7c51ff27b4"
func authorizeHeartsMode(mode,evidence string)error{
 switch mode{case "", "disabled","restricted-acceptance":return nil;case "production":if evidence==heartsReleaseEvidence{return nil}}
 return errors.New("HR-10 release authorization missing or invalid")
}
func configureHeartsMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if err:=authorizeHeartsMode(mode,os.Getenv("SOCIAL420_HEARTS_RELEASE_AUTHORIZATION"));err!=nil{return err}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("HR-10 requires authenticated rooms, rules and communications")}
 adapter,e:=social.NewHeartsRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.HeartsGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1);for game,p:=range oldBots{policies[game]=p};policies[social.HeartsGameID]=social.NewHeartsBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e};return nil
}
