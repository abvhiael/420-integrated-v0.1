package main

import ("errors"; "fmt"; "os"; social "github.com/420integrated/420-integrated/services/bong-goggles-account-social")

// BG-11: explicit operator authorization bound to the retained release evidence.
const backgammonReleaseEvidence = "bg11:064d215949b886f631d2162db5179ce817eee71a:6022dd0387daf5257df72024374d8335726e7ef9d03ec5e90841a88f93c1fed7"
func configureBackgammon(mode string) error {
 switch mode {
 case "", "disabled": return nil
 default: return errors.New("SOCIAL420_BACKGAMMON_MODE: Backgammon gameplay is not release-qualified")
 }
}

func configureBackgammonMultiplayer(mode string,sessions *social.ClassicSessions,rooms,rules,communications bool)error{
 if mode=="production"{
  if os.Getenv("SOCIAL420_BACKGAMMON_RELEASE_AUTHORIZATION")!=backgammonReleaseEvidence{return errors.New("BG-11 release authorization missing or invalid")}
 }else if mode!="restricted-acceptance"{return configureBackgammon(mode)}
 if sessions==nil||sessions.Store==nil||sessions.Rooms==nil||!rooms||!rules||!communications{return errors.New("BG-7 requires authenticated rooms, journal and presence")}
 adapter,e:=social.NewBackgammonRulesAdapter();if e!=nil{return fmt.Errorf("Backgammon rules: %w",e)}
 if mode=="production"{version,hash:=adapter.Identity();if version!="v4"||hash!="a90d2d46306434d70c11d0a3d8113e20c4fd349add7a416acc7b27f68dde125a"{return errors.New("BG-11 qualified rules identity mismatch")}}
 oldRules,oldBots:=sessions.Rules,sessions.Bots
 sessions.Rules=func(game string)social.ClassicRule{if game=="backgammon"{return adapter};if oldRules!=nil{return oldRules(game)};return nil}
 policies:=make(map[string]social.ClassicBotPolicies,len(oldBots)+1)
 for game,p:=range oldBots{policies[game]=p}
 policies["backgammon"]=social.NewBackgammonBotPolicies()
 if e=sessions.EnableBots(policies);e!=nil{sessions.Rules=oldRules;sessions.Bots=oldBots;return e}
 return nil
}
