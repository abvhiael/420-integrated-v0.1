package main

import ("testing"; "time")

func TestRUM07Activation(t *testing.T) {
 for _,x:=range []struct{mode string;rooms,ok bool}{
 {"",false,true},{"disabled",false,true},{"restricted-acceptance",true,true},{"restricted-acceptance",false,false},{"production",true,false},{"unknown",true,false},
 }{if (authorizeRummyMode(x.mode,"",x.rooms,false,false,"go1.26.12")==nil)!=x.ok{t.Fatal(x)}}
}

func TestRUM12ProductionAuthorization(t *testing.T) {
 for _,x:=range []struct{label,mode,evidence string;rooms,communications,sessions bool;toolchain string;ok bool}{
 {"explicit qualified production","production",rummyReleaseEvidence,true,true,true,"go1.26.12",true},
 {"missing evidence","production","",true,true,true,"go1.26.12",false},
 {"wrong evidence","production","rum12:wrong",true,true,true,"go1.26.12",false},
 {"rooms disabled","production",rummyReleaseEvidence,false,true,true,"go1.26.12",false},
 {"communications disabled","production",rummyReleaseEvidence,true,false,true,"go1.26.12",false},
 {"sessions disabled","production",rummyReleaseEvidence,true,true,false,"go1.26.12",false},
 {"wrong toolchain","production",rummyReleaseEvidence,true,true,true,"go1.26.11",false},
 {"unknown mode","online",rummyReleaseEvidence,true,true,true,"go1.26.12",false},
 {"disabled","disabled",rummyReleaseEvidence,true,true,true,"go1.26.12",true},
 } {t.Run(x.label,func(t *testing.T){if (authorizeRummyMode(x.mode,x.evidence,x.rooms,x.communications,x.sessions,x.toolchain)==nil)!=x.ok{t.Fatal("activation policy mismatch")}})}
}

func TestRUM12WorkerReadiness(t *testing.T) {
 now:=time.Unix(100,0)
 for _,x:=range []struct{last int64;ok bool}{{0,false},{now.Add(time.Second).UnixNano(),false},{now.Add(-20*time.Second).UnixNano(),false},{now.Add(-19*time.Second).UnixNano(),true},{now.UnixNano(),true}} {
  if rummyWorkerReady(x.last,now)!=x.ok {t.Fatal(x)}
 }
}
