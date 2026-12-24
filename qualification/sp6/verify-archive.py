#!/usr/bin/env python3
import hashlib,json,subprocess,sys,zipfile,io,re
from pathlib import Path
ROOT=Path("qualification/sp6")
CASES={
"original":("25aace5b1ff21c4103bf66df881b79fdd72a15d6",51612296168,159527305976,17779822211,2148,"950fc6c3fdb1e1d6051b359745fd9093e3f92433a903070a8cb2c5509fa0574d","failure"),
"checkout-failure":("a2ed2da86f83842434d545755ba5948a800a5ab3",51615353307,159537568395,17780483235,183,"0dfde6a7897978168f9f9c4760ea655344509481687d440fc3c509845b57da3a","failure"),
"corrective":("b600c2516441581047e00419fed77c399c2cf2c5",51617239657,159543917090,17781042104,681151,"2776ffb4bba2362287cc25882dfcdfa27d3249a01753c160a763b618329fe3f5","success")}
COMMON={"original.zip","run.json","job.json","artifact.json","job.log"}
def sha(b):return hashlib.sha256(b).hexdigest()
def gitbytes(ref,path):return subprocess.check_output(["git","show",ref+":"+str(path)])
def manifest(b):
 d={}
 for line in b.decode().splitlines():
  h,p=line.split("  ",1);assert p not in d and len(h)==64;d[p]=h
 return d
def verify(kind,read):
 source,runid,jobid,artifact,size,digest,status=CASES[kind]
 run,job,art=[json.loads(read(n)) for n in ("run.json","job.json","artifact.json")]
 assert run["id"]==runid and run["head_sha"]==source and run["status"]=="completed" and run["conclusion"]==status
 assert job["id"]==jobid and job["run_id"]==runid and job["conclusion"]==status
 assert art["id"]==artifact and art["name"]=="sp6-authenticated-multiplayer-qualification" and art["digest"]=="sha256:"+digest and art["size_in_bytes"]==size
 raw=read("original.zip");assert len(raw)==size and sha(raw)==digest
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  names=z.namelist();assert len(set(names))==len(names) and z.testzip() is None and all(Path(p).name==p for p in names)
  assert z.read("source-sha.txt").decode().strip()==source
  if kind=="original":
   assert set(names)=={"source-sha.txt","js.log","engine.log","integration.log"}
   js=z.read("js.log").decode();assert "# tests 6" in js and "# pass 6" in js and "# fail 0" in js
   engine=z.read("engine.log").decode();assert "--- PASS: TestSP6DurableRestore" in engine and "--- PASS: TestSP6DurableRejectsPrivateStateTampering" in engine
   log=z.read("integration.log").decode()
   rows=re.findall(r"SP6 MATRIX PASS seats=\[([0-3 ]+)\] hands=(\d+) humanCommands=(\d+) botCommands=(\d+)",log)
   assert [r[0] for r in rows]==["0","0 2","0 1","0 1 2","0 1 2 3"]
   assert sum(int(r[1]) for r in rows)==54 and sum(int(r[2])+int(r[3]) for r in rows)==3073
   assert "SP6 COLD RECOVERY PASS revision=2" in log and "SP6 PRIVATE ROOM PASS" in log and "--- FAIL: TestSP6AuthenticatedBrowser" in log and "Timeout 30000ms exceeded" in log
   print("Original: 6 JS, 2 engine, 5 complete matches/54 hands/3073 commands; private room and cold restart PASS; browser FAIL retained")
  elif kind=="checkout-failure":
   assert set(names)=={"source-sha.txt"} and b"fatal: bad object 25aace5" in read("job.log")
   print("Corrective pre-browser shallow-checkout failure retained")
  else:
   assert set(names)=={"source-sha.txt","integration.log","SOURCE-SHA256SUMS","SHA256SUMS","browser-report.json","online-recovery.png"}
   m=manifest(z.read("SHA256SUMS"));assert set(m)==set(names)-{"SHA256SUMS"}
   for p,h in m.items():assert sha(z.read(p))==h,p
   b=json.loads(z.read("browser-report.json"));assert b["status"]=="PASS" and len(b["scenarios"])==6 and b["revision"]==2 and b["requestCount"]==2 and b["externalRequests"]==0 and b["errors"]==[]
   log=z.read("integration.log").decode();assert "SP6 CHROMIUM PASS scenarios=6 revision=2 retries=2" in log and "--- PASS: TestSP6AuthenticatedBrowser" in log
   assert "=== RUN   TestSP6AuthenticatedMatrix" not in log and "=== RUN   TestSP6ColdRestart" not in log
   src=manifest(z.read("SOURCE-SHA256SUMS"));assert len(src)==21
   for p,h in src.items():
    actual=gitbytes(source,p.replace("/dist/core/","/core/"));assert sha(actual)==h,p
    if p.startswith(("packages/","services/","cmd/","deployments/","bong-goggles/web/core/")):
     assert actual==gitbytes(CASES["original"][0],p),p
   print("Corrective: 6 Chromium scenarios, exact revision 2, two identical requests, 21 source/publication hashes, 5 member hashes PASS")
  return {p:z.read(p) for p in names}
def main():
 mode=sys.argv[1];total=0
 for kind in CASES:
  root=ROOT/kind
  if mode=="extract":
   files=verify(kind,lambda n:(root/n).read_bytes());(root/"members").mkdir(exist_ok=True)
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
 read=(lambda p:(ROOT/p).read_bytes()) if mode=="extract" else (lambda p:gitbytes(sys.argv[2],ROOT/p))
 for run,source in [(51615141448,"2c1efb216e4c193948de5f397a66b887cde8fbf8"),(51615230007,"ba55c8062fadf23db3d14d90888582df3e0d8e95")]:
  r=json.loads(read("workflow-validation/"+str(run)+".json"));assert r["id"]==run and r["head_sha"]==source and r["conclusion"]=="failure"
 paths=["workflow-validation/51615141448.json","workflow-validation/51615230007.json"]
 if mode=="extract":(ROOT/"WORKFLOW-VALIDATION-SHA256SUMS").write_text("".join(sha(read(p))+"  "+p+"\n" for p in paths))
 else:
  m=manifest(read("WORKFLOW-VALIDATION-SHA256SUMS"));assert set(m)==set(paths)
  for p,h in m.items():assert sha(read(p))==h,p
 print("SP-6 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS:",total+len(paths),"retained objects")
if __name__=="__main__":main()
