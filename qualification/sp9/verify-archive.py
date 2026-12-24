#!/usr/bin/env python3
"""Retain exact SP-9 artifacts, validate historical failure vs combined acceptance, independently read back Git."""
import hashlib,io,json,re,subprocess,sys,zipfile
from pathlib import Path
ROOT=Path("qualification/sp9/evidence")
RUNS={
 51660986450:("2c9c53ce01f1b85301741fb70d8c39517ae9c3c0","failure"),
 51661467041:("cc050623b1bf846f8aa0ad35997194a5db2a19de","success"),
 51662405770:("1c5310e4ea5e2e711db09399edd40e84b56941ab","success")
}
# artifact ID, byte size, SHA-256; supplemental is independently obtained from exact run metadata
CASES={
 "scope":(51660986450,159689880554,"success","sp9-exact-scope",17799131085,915,"f59c9f1678393111cf134cd6a572ed198ed3c748a3d984c06c190c7067519f25"),
 "security":(51660986450,159690386064,"success","sp9-security-concurrency-recovery",17799291134,1698,"348f1a3c0bc8fa1f4a5edd5d690227df58bc234dcfe7eaf1c06c2991ce1f9416"),
 "dependencies-original":(51660986450,159690386075,"failure","sp9-dependency-integrity",17798083788,2467,"47524518451c24d09a8b9c92c21600940ade848550e0ffca2712e7b91c695616"),
 "endurance-0":(51660986450,159690386232,"failure","sp9-endurance-0",17798851487,1125,"52256874fce1de307c4d42f905a1b9705dafe84e7ef51c05cbdc3830c02137e2"),
 "endurance-2500":(51660986450,159690386160,"failure","sp9-endurance-2500",17798781820,1131,"2bb4a7b02b98cdf9529f45a299d0c1e8ac15b5869b85402d770fee217fd4f5ba"),
 "endurance-5000":(51660986450,159690386087,"failure","sp9-endurance-5000",17799640872,1132,"5bcbc71d1f36d38940154fabb99d0cfd4a8cee6742195e7fdcde2e258e356d1d"),
 "endurance-7500":(51660986450,159690386205,"failure","sp9-endurance-7500",17799086476,1132,"0013b338e0042c59809dbbd873a3e5e41ff2e03811df8a0fa95fc7f63b13a357"),
 "dependencies-corrective":(51661467041,159691483438,"success","sp9-dependency-corrective",17799551235,1267,"171acefcb026d4c6938c449b2d4e1a6cfde6a1ed3eba49a0849dab9536384fe5"),
 "scoring-corrective":(51662405770,159694604425,"success","sp9-supplemental-scoring",17799655842,1603,"03989ffe0d7260a1467d641c4d141248c7b49d7a018008df38e8b231223406b1")
}
COVERAGE={0:(22778,1184456,2965,958,6795,0),2500:(22638,1177176,2783,927,6528,0),5000:(22763,1183676,2810,898,6718,0),7500:(22754,1183208,2903,949,6743,0)}
def sha(b):return hashlib.sha256(b).hexdigest()
def gitbytes(ref,path):return subprocess.check_output(["git","show",ref+":"+str(path)])
def manifest(b):
 d={}
 for l in b.decode().splitlines():
  h,p=l.split("  ",1);p=p.removeprefix("./");assert p not in d and re.fullmatch("[0-9a-f]{64}",h);d[p]=h
 return d
def manifest_bytes(items):return "".join(sha(b)+"  "+p+"\n" for p,b in sorted(items.items())).encode()
def verify(read):
 totals={"members":0,"sources":0,"hands":0,"plays":0,"matches":0}
 expected_paths=set()
 for n,(source,status) in RUNS.items():
  p=f"runs/{n}.json";expected_paths.add(p);r=json.loads(read(p));assert r["id"]==n and r["head_sha"]==source and r["status"]=="completed" and r["conclusion"]==status
 for case,(run,job,status,name,aid,size,digest) in CASES.items():
  source=RUNS[run][0]
  def get(p):
   path=case+"/"+p;expected_paths.add(path);return read(path)
  j=json.loads(get("job.json"));a=json.loads(get("artifact.json"));log=get("job.log").decode();raw=get("artifact.zip")
  assert j["id"]==job and j["run_id"]==run and j["status"]=="completed" and j["conclusion"]==status
  assert a["name"]==name and a["workflow_run"]["id"]==run and a["workflow_run"]["head_sha"]==source
  assert len(raw)==a["size_in_bytes"] and "sha256:"+sha(raw)==a["digest"]
  if aid is not None:assert a["id"]==aid and len(raw)==size and sha(raw)==digest
  with zipfile.ZipFile(io.BytesIO(raw)) as z:
   names=z.namelist();assert len(set(names))==len(names) and z.testzip() is None and all(Path(p).name==p for p in names)
   members={p:z.read(p) for p in names};assert members["source-sha.txt"].decode().strip()==source
   if "SHA256SUMS" in members:
    m=manifest(members["SHA256SUMS"]);assert set(m)==set(names)-{"SHA256SUMS"}
    for p,h in m.items():assert sha(members[p])==h,(case,p)
   if "SOURCE-SHA256SUMS" in members:
    m=manifest(members["SOURCE-SHA256SUMS"]);assert len(m)=={"scope":10,"dependencies-corrective":2,"scoring-corrective":4}[case]
    for p,h in m.items():assert sha(gitbytes(source,p))==h,(case,p)
    totals["sources"]+=len(m)
   if case=="security":
    ai=members["ai.log"].decode();pg=members["postgres.log"].decode()
    assert "SP9 HARD PASS decisions=56 maxDecisionMs=41.160" in ai
    for token in ("SP9 SECURITY PASS","SP9 RATE PASS reads=180 expensiveReads=20 writes=60","SP9 CONCURRENT PASS matches=4 hands=50 moves=2845 exclusiveRace=12 replayRace=12","SP9 RECOVERY PASS","--- PASS: TestSP9AuthenticatedAdversarial","--- PASS: TestSP9RateBoundaries","--- PASS: TestSP9ConcurrentAuthority","--- PASS: TestSP9WorkerRecoveryGrants"):assert token in pg,token
   elif case=="dependencies-original":
    assert "all modules verified" in members["modules.log"].decode().lower()
    assert "go1.26.12" in members["build.log"].decode() and source in members["build.log"].decode()
    assert "AssertionError" in log and "No account, wallet" in log
   elif case=="dependencies-corrective":
    assert "SP9 ECONOMIC BOUNDARY PASS 31" in members["boundaries.log"].decode()
    assert "No vulnerabilities found." in members["govuln.log"].decode()
   elif case.startswith("endurance-"):
    start=int(case.split("-")[1]);hands,plays,*_=COVERAGE[start]
    report=members["endurance.log"].decode()
    rows=[tuple(map(int,m)) for m in re.findall(r"SP9 progress seeds=(\d+)\.\.(\d+) hands=(\d+) plays=(\d+) heap=(\d+)",report)]
    assert len(rows)==25 and all(a==start and b==start+100*(i+1)-1 and p==52*h for i,(a,b,h,p,heap) in enumerate(rows))
    assert rows[-1][2:4]==(hands,plays) and all(x[2]<y[2] for x,y in zip(rows,rows[1:]))
    assert "insufficient diverse scoring coverage" in report and "--- FAIL: TestSP9SeededEndurance" in report and "SP9 ENDURANCE PASS" not in report
    totals["matches"]+=2500;totals["hands"]+=hands;totals["plays"]+=plays
   elif case=="scoring-corrective":
    report=members["scoring.log"].decode()
    for start,counts in COVERAGE.items():
     h,p,g,b,s,n=counts
     assert f"SP9 DIAGNOSTIC PASS start={start} count=2500 hands={h} plays={p} successfulNil={g} failedNil={b} sets={s} penalties={n}" in report
    assert "SP9 SUPPLEMENTAL SCORING PASS matches=1 hands=7 plays=364 penaltyEvents=3 penaltyUnits=4 finalScores=[632 -140] finalBags=[2 0] restores=7" in report
    assert "--- PASS: TestSP9OriginalCoverageDiagnostic" in report and "--- PASS: TestSP9SupplementalScoring" in report
    assert "=== RUN   TestSP9SeededEndurance" not in report
   for p,b in members.items():
    member=case+"/members/"+p;expected_paths.add(member)
    if MODE=="extract":
     dest=ROOT/member;dest.parent.mkdir(parents=True,exist_ok=True);dest.write_bytes(b)
    else:assert read(member)==b,(case,p)
   totals["members"]+=len(names)
  print(case,"PASS",a["id"],len(raw),"bytes",len(names),"members")
 assert (totals["matches"],totals["hands"],totals["plays"],totals["sources"])==(10000,90933,4728516,16),totals
 # All six changed production source blobs are identical in all qualification runs.
 for p in ["services/bong-goggles-account-social/http.go","services/bong-goggles-account-social/spades_matches.go","services/bong-goggles-account-social/spades_social.go","services/bong-goggles-account-social/classic_room_chat.go","packages/spadesdeck/computer.go","packages/spadesdeck/computer_input.go"]:
  assert len({sha(gitbytes(source,p)) for source,_ in RUNS.values()})==1,p
 print("SP9 COMBINED EVIDENCE PASS",json.dumps(totals,sort_keys=True),"penaltyEvents=3 penaltyUnits=4; original shard failures preserved")
 return expected_paths
MODE=sys.argv[1]
if MODE=="extract":
 read=lambda p:(ROOT/p).read_bytes()
 paths=verify(read);(ROOT/"ARCHIVE-SHA256SUMS").write_bytes(manifest_bytes({p:read(p) for p in paths}))
 print("SP9 archive extraction PASS",len(paths),"retained objects")
elif MODE=="readback":
 ref=sys.argv[2];read=lambda p:gitbytes(ref,ROOT/p);m=manifest(read("ARCHIVE-SHA256SUMS"))
 for p,h in m.items():assert sha(read(p))==h,p
 assert set(m)==verify(read)
 print("SP9 independent repository readback PASS",len(m),"retained objects")
else:raise SystemExit("invalid mode")
