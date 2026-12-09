package main
import ("errors"; "os"; social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")
const dominoesReleaseEvidence = "dm10:1da43764504496aad2d9a2c2ac2056e3caaae5c1:d70860c557fa40bae9854224be1211fbd6e10d95f213ebd652c0f0c99c0954f5"
func configureDominoesMultiplayer(mode string,s *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode==""||mode=="disabled"{return nil}
 if mode=="production"{if os.Getenv("SOCIAL420_DOMINOES_RELEASE_AUTHORIZATION")!=dominoesReleaseEvidence{return errors.New("DM-10 release authorization missing or invalid")}}else if mode!="restricted-acceptance"{return errors.New("Dominoes production release not authorized")}
 if s==nil||s.Store==nil||s.Rooms==nil||!rooms||!rules||!communications{return errors.New("DM-6 requires authenticated rooms, replay and communications")}
 adapter,e:=social.NewDominoesRulesAdapter();if e!=nil{return e}
 oldRules,oldBots:=s.Rules,s.Bots
 s.Rules=func(game string)social.ClassicRule{if game==social.DominoesGameID{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies[social.DominoesGameID]=social.NewDominoesBotPolicies()
 if e=s.EnableBots(policies);e!=nil{s.Rules=oldRules;s.Bots=oldBots;return e}
 return nil
}
