package main

import (
 "errors"
 "time"
)

// Pin the closed RUM-10 authority/security/endurance evidence and canonical
// rules profile. This is a release identity, not a credential or a statement
// that production infrastructure is ready. Explicit operator configuration,
// the patched toolchain and actual runtime grants remain mandatory.
const rummyReleaseEvidence = "rum12:b93da12a181e3720c35145ee6a97eeedec320a54:9d555afb84953b7ee08e2a703a5896ca2a0473e2:22a7f426f6308cbbafb11e1458caf079d26dd55c"
const rummyRulesetBlob = "22a7f426f6308cbbafb11e1458caf079d26dd55c"

func authorizeRummyMode(mode, evidence string, rooms, communications, sessions bool, toolchain string) error {
 switch mode {
 case "", "disabled":
  return nil
 case "restricted-acceptance":
  if rooms { return nil }
 case "production":
  if evidence == rummyReleaseEvidence && rooms && communications && sessions && toolchain == "go1.26.12" { return nil }
 }
 return errors.New("RUM-12 release authorization or authenticated dependencies unavailable")
}

func rummyWorkerReady(last int64, now time.Time) bool {
 if last <= 0 { return false }
 age := now.Sub(time.Unix(0,last))
 return age >= 0 && age < 20*time.Second
}
