package potopoly

import (
 "encoding/json"
 "os"
 "path/filepath"
 "reflect"
 "sync"
 "testing"
)
func TestJackpotDenominations(t *testing.T){
 for n:=0;n<=5000;n++{b,e:=BillCounts(n);if e!=nil||billValue(b)!=n{t.Fatalf("denominations %d: %v %v",n,b,e)}}
 b,e:=BillCounts(maxMoney);if e!=nil||billValue(b)!=maxMoney{t.Fatal("maximum amount")}
 if _,e:=BillCounts(-1);e==nil{t.Fatal("negative amount")};if _,e:=BillCounts(maxMoney+1);e==nil{t.Fatal("overflow")}
 if got,_:=BillCounts(42);got!=[6]int{0,0,1,1,1,2}{t.Fatal(got)}
}
func TestDurableJackpotCASAndReplay(t *testing.T){
 dir:=t.TempDir();one,e:=OpenVersionStore(dir);if e!=nil{t.Fatal(e)};two,e:=OpenVersionStore(dir);if e!=nil{t.Fatal(e)}
 s,e:=one.Create("match-a",2,123);if e!=nil{t.Fatal(e)};if _,e=two.Create("match-a",2,123);e==nil||e.Error()!="MATCH_EXISTS"{t.Fatal("duplicate create",e)}
 if _,e=one.Create("../bad",2,123);e==nil{t.Fatal("invalid path")}
 other,e:=one.Create("match-b",2,123);if e!=nil{t.Fatal(e)};if _,e=Apply(other,Command{MatchID:"match-a",Seq:0,Actor:0,Kind:"roll",D1:1,D2:1});e==nil||e.Error()!="MATCH"{t.Fatal("cross-match replay",e)}
 race:=func(c Command)State{t.Helper();var wg sync.WaitGroup;errs:=make(chan error,2);for _,v:=range []*VersionStore{one,two}{wg.Add(1);go func(v *VersionStore){defer wg.Done();_,e:=v.Apply(c);errs<-e}(v)};wg.Wait();close(errs);ok,stale:=0,0;for e:=range errs{if e==nil{ok++}else if e.Error()=="STALE"{stale++}else{t.Fatal(e)}};if ok!=1||stale!=1{t.Fatalf("duplicate commit accepted %d %d",ok,stale)};n,e:=two.Load("match-a");if e!=nil{t.Fatal(e)};return n}
 s=race(Command{MatchID:"match-a",Seq:0,Actor:0,Kind:"roll",D1:4,D2:5});if s.Pot!=200||len(s.Ledger)!=1||s.Players[0].Cash!=1300{t.Fatal("duplicate contribution",s.Pot)}
 cmd:=func(kind string,d1,d2 int){t.Helper();c:=Command{MatchID:s.MatchID,Seq:s.Seq,Actor:s.Turn,Kind:kind,D1:d1,D2:d2};var e error;s,e=one.Apply(c);if e!=nil{t.Fatalf("%s at %d: %v",kind,c.Seq,e)}}
 cmd("end",0,0)
 cmd("roll",1,2);if s.Phase!="buy"{t.Fatal("expected property",s.Phase)};cmd("buy",0,0);cmd("end",0,0)
 if s.Turn!=0||s.Players[0].Position!=29||s.Pot!=200{t.Fatal("pre-collection state",s.Turn,s.Players[0].Position,s.Pot)}
 before:=s.Players[0].Cash;collect:=Command{MatchID:s.MatchID,Seq:s.Seq,Actor:0,Kind:"roll",D1:5,D2:6};s=race(collect)
 if s.Pot!=0||s.Players[0].Cash!=before+200||len(s.Ledger)!=2||s.Ledger[1].Reason!="chill"||s.Ledger[1].Bills!=[6]int{0,2,0,0,0,0}{t.Fatal("duplicate or incorrect collection")}
 reopened,e:=OpenVersionStore(dir);if e!=nil{t.Fatal(e)};loaded,e:=reopened.Load("match-a");if e!=nil||!reflect.DeepEqual(loaded,s){t.Fatal("reopen",e)}
 audited,e:=reopened.Audit("match-a");if e!=nil||!reflect.DeepEqual(audited,s){t.Fatal("audit",e)}
 if _,e=reopened.Apply(collect);e==nil||e.Error()!="STALE"{t.Fatal("persisted replay",e)}
 untouched,e:=reopened.Load("match-b");if e!=nil||untouched.Pot!=0||untouched.Seq!=0||len(untouched.Ledger)!=0{t.Fatal("match isolation",e)}
 // Tamper a historical command and confirm independent replay fails.
 path:=filepath.Join(dir,"match-a",versionName(1));raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};var rec versionRecord;if e=json.Unmarshal(raw,&rec);e!=nil{t.Fatal(e)};rec.Command.D2=2;raw,e=json.Marshal(rec);if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
 if _,e=reopened.Audit("match-a");e==nil{t.Fatal("tampered history accepted")}
}
func TestJackpotRecoveryRejectsCorruption(t *testing.T){
 s,e:=NewMatch(2,123,"recovery");if e!=nil{t.Fatal(e)}
 s,e=Apply(s,Command{MatchID:s.MatchID,Seq:0,Actor:0,Kind:"roll",D1:4,D2:5});if e!=nil{t.Fatal(e)}
 for _,mutate:=range []func(*State){func(s *State){s.Pot++},func(s *State){s.PotBills[5]++},func(s *State){s.Ledger[0].Balance++},func(s *State){s.Ledger[0].ID+="x"},func(s *State){s.Ledger=append(s.Ledger,s.Ledger[0])},func(s *State){s.MatchID="other"},func(s *State){s.Ledger[0].Source=29}}{
  bad:=clone(s);mutate(&bad);raw,_:=json.Marshal(bad);if _,e=Restore(raw);e==nil{t.Fatal("corrupt jackpot accepted")}
 }
}

// Historical version-three matches opened on Chill Zone; keep exact seed replay.
func TestLegacyChillStartAudit(t *testing.T){
 v,e:=OpenVersionStore(t.TempDir());if e!=nil{t.Fatal(e)}
 s,e:=NewMatch(2,123,"legacy-start");if e!=nil{t.Fatal(e)}
 for i:=range s.Players{s.Players[i].Position=rules.Chill}
 dir,e:=v.dir(s.MatchID);if e!=nil{t.Fatal(e)};if e=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 if e=v.publish(dir,versionRecord{State:s,Seed:123});e!=nil{t.Fatal(e)}
 next,e:=v.Apply(Command{MatchID:s.MatchID,Seq:0,Actor:0,Kind:"roll",D1:1,D2:1});if e!=nil{t.Fatal(e)}
 if next.Pot!=150{t.Fatal("legacy payment")}
 got,e:=v.Audit(s.MatchID);if e!=nil||!reflect.DeepEqual(next,got){t.Fatal("legacy audit",e)}
}
