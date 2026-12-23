package main

import "errors"

const mahjongReleaseEvidence="mj10:a368cc580670a6e07aeea278cd52b435eb09bf9e:f0e6f4625e5c673c17ecd61ddec5e8c9a995ae4c:d93a159a74e08ced2f2595b3838f1f449df022a3"
const mahjongRulesetBlob="d93a159a74e08ced2f2595b3838f1f449df022a3"

// Only the exact closed MJ-9 candidate permits production activation. The
// service startup still checks the real database and least-privilege grants.
func authorizeMahjongMode(mode,evidence string,rooms,communications bool)error{
 switch mode{
 case "", "disabled":return nil
 case "restricted-acceptance":return nil
 case "production":
  if evidence==mahjongReleaseEvidence&&rooms&&communications{return nil}
 }
 return errors.New("MJ-10 production authorization or authenticated room/communication dependencies unavailable")
}
