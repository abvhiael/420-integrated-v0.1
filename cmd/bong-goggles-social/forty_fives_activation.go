package main

import "errors"

// FF-10 closed qualification. This is an evidence identifier, not a secret.
// Production still requires operator configuration, authenticated dependencies,
// the live database schema and the least-privilege startup readiness check.
const fortyFivesReleaseEvidence = "ff10:0759a52125436bc19198fc1761cd43fd1f6e5591:53029519538"

func authorizeFortyFivesMode(mode string, rooms bool) error {
 if mode==""||mode=="disabled"{return nil}
 if mode!="restricted-acceptance"||!rooms{return errors.New("FF-08 multiplayer activation is not authorized")}
 return nil
}

func authorizeFortyFivesRelease(mode, evidence string, rooms, communications bool) error {
 if mode!="production"{return authorizeFortyFivesMode(mode,rooms)}
 if evidence!=fortyFivesReleaseEvidence||!rooms||!communications{return errors.New("FF-11 production multiplayer requires qualified release evidence and authenticated rooms and communications")}
 return nil
}
