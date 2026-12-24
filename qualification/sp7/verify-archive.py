#!/usr/bin/env python3
"""Verify exact SP-7 historical and corrective artifacts, then independently read back Git objects."""
import hashlib,io,json,re,subprocess,sys,zipfile
from pathlib import Path
ROOT=Path("qualification/sp7")
CASES={
 "original":dict(source="d4a4e21ada77277cb56d3ed0e72bd4e2cd7431a0",run=51623545509,job=159565057540,status="failure",artifact=17783342490,size=977827,digest="188382f6e5d5e93bf2c05d32487a13efcc7096141702970fc39716bdf1a6f8a3"),
 "corrective":dict(source="561d6105cab3fc0873e3df96c740fd8951b9e93d",run=51626201347,job=159573947877,status="success")
}
COMMON={"original.zip","run.json","job.json","artifact.json","job.log"}
def sha(b):return hashlib.sha256(b).hexdigest()
def gitbytes(ref,path):return subprocess.check_output(["git","show",ref+":"+str(path)])
def manifest(b):
 d={}
 for line in b.decode().splitlines():
  h,p=line.split("  ",1);assert p not in d and len(h)==64
  d[p]=h
 return d
def verify(kind,read):
 c=CASES[kind]
 run,job,art=[json.loads(read(n)) for n in ("run.json","job.json","artifact.json")]
 assert run["id"]==c["run"] and run["head_sha"]==c["source"] and run["status"]=="completed" and run["conclusion"]==c["status"]
 assert job["id"]==c["job"] and job["run_id"]==c["run"] and job["conclusion"]==c["status"]
 assert art["name"]=="sp7-social-history-statistics-qualification" and art["workflow_run"]["id"]==c["run"] and art["workflow_run"]["head_sha"]==c["source"]
 raw=read("original.zip")
 assert len(raw)==art["size_in_bytes"] and "sha256:"+sha(raw)==art["digest"]
 if kind=="original":assert art["id"]==c["artifact"] and len(raw)==c["size"] and sha(raw)==c["digest"]
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  names=z.namelist()
  assert len(set(names))==len(names) and z.testzip() is None and all(Path(p).name==p for p in names)
  assert z.read("source-sha.txt").decode().strip()==c["source"]
  log=z.read("integration.log").decode();report=json.loads(z.read("browser-report.json"))
  if kind=="original":
   assert set(names)=={"source-sha.txt","js.log","integration.log","browser-report.json","failure.png"}
   js=z.read("js.log").decode();assert "# tests 6" in js and "# pass 6" in js and "# fail 0" in js
   assert "SP7 SOCIAL PASS hands=8" in log and "--- FAIL: TestSP7SocialHistoryStats" in log and "Mean absolute bid error" in log
   assert report["status"]=="FAIL" and len(report["scenarios"])==3 and report["externalRequests"]==0 and report["errors"]==[]
   print("Original JS 6/6 and eight-hand social qualification passed; three browser scenarios passed and statistics assertion failure retained")
  else:
   assert set(names)=={"source-sha.txt","integration.log","browser-report.json","sp7-mobile.png","SOURCE-SHA256SUMS","SHA256SUMS"}
   m=manifest(z.read("SHA256SUMS"));assert set(m)==set(names)-{"SHA256SUMS"}
   for p,h in m.items():assert sha(z.read(p))==h,p
   assert report["status"]=="PASS" and len(report["scenarios"])==2 and report["externalRequests"]==0 and report["errors"]==[]
   assert report["statistics"]["fields"]==16 and report["statistics"]["leaderboardOptIn"] is True
   assert "SP7 CHROMIUM PASS scenarios=2" in log and "SP7 LEADERBOARD PASS" in log and "--- PASS: TestSP7CorrectiveBrowserLeaderboard" in log
   assert "=== RUN   TestSP7SocialHistoryStats" not in log
   src=manifest(z.read("SOURCE-SHA256SUMS"));assert len(src)==19
   changed={"bong-goggles/web/core/spades.css","bong-goggles/web/scripts/qualify-sp7-browser.mjs","services/bong-goggles-account-social/sp7_integration_test.go","docs/games/classics/SP-7-SOCIAL-HISTORY-STATISTICS.md"}
   for p,h in src.items():
    f=p.replace("/dist/core/","/core/")
    actual=gitbytes(c["source"],f);assert sha(actual)==h,p
    if f not in changed:assert actual==gitbytes(CASES["original"]["source"],f),p
   print("Corrective: 16 displayed statistics, 2 browser scenarios, extended leaderboard and partnership, 19 source/publication hashes and 5 member hashes PASS")
  return {p:z.read(p) for p in names}
def main():
 mode=sys.argv[1];total=0
 for kind in CASES:
  root=ROOT/kind
  if mode=="extract":
   files=verify(kind,lambda n:(root/n).read_bytes())
   (root/"members").mkdir(exist_ok=True)
   for p,b in files.items():(root/"members"/p).write_bytes(b)
   paths=COMMON|{"members/"+p for p in files}
   (root/"ARCHIVE-SHA256SUMS").write_text("".join(sha((root/p).read_bytes())+"  "+p+"\n" for p in sorted(paths)));total+=len(paths)
  elif mode=="readback":
   ref=sys.argv[2];read=lambda n:gitbytes(ref,root/n);m=manifest(read("ARCHIVE-SHA256SUMS"))
   for p,h in m.items():assert sha(read(p))==h,p
   files=verify(kind,read);assert set(m)==COMMON|{"members/"+p for p in files}
   for p,b in files.items():assert read("members/"+p)==b,p
   total+=len(m)
  else:raise SystemExit("invalid mode")
 p="workflow-validation/51626064476.json"
 read=(lambda n:(ROOT/n).read_bytes()) if mode=="extract" else (lambda n:gitbytes(sys.argv[2],ROOT/n))
 r=json.loads(read(p));assert r["id"]==51626064476 and r["head_sha"]=="5f399b05adcb9fae2c0a0a59be39c43d231e8d54" and r["conclusion"]=="failure"
 if mode=="extract":(ROOT/"WORKFLOW-VALIDATION-SHA256SUMS").write_text(sha(read(p))+"  "+p+"\n")
 else:assert manifest(read("WORKFLOW-VALIDATION-SHA256SUMS"))=={p:sha(read(p))}
 print("SP-7 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS:",total+1,"retained objects")
if __name__=="__main__":main()
