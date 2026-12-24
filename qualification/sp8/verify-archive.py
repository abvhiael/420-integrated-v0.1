#!/usr/bin/env python3
"""Verify original/corrective exact artifacts, retain binary screenshots losslessly, and read back Git."""
import hashlib,io,json,subprocess,sys,zipfile
from pathlib import Path
ROOT=Path("qualification/sp8")
CASES={
 "original":dict(source="a61828359e11fca4ee9dbe3bc6fc65384e7e4867",run=51629948167,job=159586541462,status="failure",artifact=17786616734,size=63022963,digest="016b02742d8e261f09b32c0ac4189b663e9d2efc759c8568d7544f4fa7dfc596"),
 "corrective":dict(source="5eec506bfe8693a9a26965e3ba0ed2de76691903",run=51656104455,job=159673755060,status="success")
}
SMALL={"run.json","job.json","artifact.json","job.log"}
def sha(b):return hashlib.sha256(b).hexdigest()
def gitbytes(ref,path):return subprocess.check_output(["git","show",ref+":"+str(path)])
def manifest(b):
 d={}
 for line in b.decode().splitlines():
  h,p=line.split("  ",1);assert p not in d and len(h)==64;d[p]=h
 return d
def manifest_bytes(items):return "".join(sha(b)+"  "+p+"\n" for p,b in sorted(items.items())).encode()
def verify(kind,read,raw):
 c=CASES[kind]
 run,job,art=[json.loads(read(n)) for n in ("run.json","job.json","artifact.json")]
 assert run["id"]==c["run"] and run["head_sha"]==c["source"] and run["status"]=="completed" and run["conclusion"]==c["status"]
 assert job["id"]==c["job"] and job["run_id"]==c["run"] and job["conclusion"]==c["status"]
 assert art["name"]=="sp8-responsive-accessibility-qualification" and art["workflow_run"]["id"]==c["run"] and art["workflow_run"]["head_sha"]==c["source"]
 assert len(raw)==art["size_in_bytes"] and "sha256:"+sha(raw)==art["digest"]
 if kind=="original":assert art["id"]==c["artifact"] and len(raw)==c["size"] and sha(raw)==c["digest"]
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  names=z.namelist();assert len(set(names))==len(names) and z.testzip() is None and all(Path(p).name==p for p in names)
  assert z.read("source-sha.txt").decode().strip()==c["source"]
  report=json.loads(z.read("browser-report.json"));assert report["source"]==c["source"] and not report["unexpected"]
  mobile={("chromium","android-small"),("chromium","android-large"),("webkit","ios-small"),("webkit","ios-modern")}
  desktop={("chromium","desktop"),("firefox","desktop"),("webkit","desktop"),("chromium","tablet-portrait"),("chromium","tablet-landscape"),("webkit","tablet-portrait"),("webkit","tablet-landscape")}
  def pairs(rows):return {(r["engine"],r["label"],r["mode"]) for r in rows}
  def expand(configs):return {(e,l,m) for e,l in configs for m in ("local","online")}
  if kind=="original":
   assert len(names)==34 and len(report["results"])==8 and len(report["failures"])==14
   assert pairs(report["results"])==expand(mobile) and pairs(report["failures"])==expand(desktop)
   assert all("undersized enabled controls" in r["error"] for r in report["failures"])
   js=z.read("js.log").decode();assert "# tests 7" in js and "# pass 7" in js and "# fail 0" in js
  else:
   assert len(report["results"])==14 and not report["failures"] and pairs(report["results"])==expand(desktop)
   m=manifest(z.read("SHA256SUMS"));assert set(m)==set(names)-{"SHA256SUMS"}
   for p,h in m.items():assert sha(z.read(p))==h,p
   src=manifest(z.read("SOURCE-SHA256SUMS"));assert len(src)==8
   for p,h in src.items():
    f=p.replace("/dist/core/","/core/");actual=gitbytes(c["source"],f);assert sha(actual)==h,p
    if f not in {"bong-goggles/web/core/spades.css","bong-goggles/web/scripts/qualify-sp8-browser.mjs","docs/games/classics/SP-8-RESPONSIVE-ACCESSIBILITY.md"}:assert actual==gitbytes(CASES["original"]["source"],f),p
   p="bong-goggles/web/core/spades.css";old=gitbytes(CASES["original"]["source"],p);a=b".sp-tabletop .sp-button{background-color:#3a2119;background-size:100% 100%;background-repeat:no-repeat;min-height:40px;"
   assert old.count(a)==1 and gitbytes(c["source"],p)==old.replace(a,a.replace(b"40px",b"44px"))
  assert all(r["status"]=="PASS" and not r["dimensions"]["overlap"] and not r["dimensions"]["small"] and r["dimensions"]["indices"] and r["dimensions"]["motion"] for r in report["results"])
  assert all(r["completedTricks"]==13 and r["keyboard"] and r["dialogs"] and r["disclosurePersistence"] for r in report["results"] if r["mode"]=="local")
  members={p:z.read(p) for p in names}
  print(kind, "verified ZIP",art["id"],"bytes",len(raw),"members",len(names),"passed",len(report["results"]),"failed",len(report["failures"]))
  return members
def main():
 mode=sys.argv[1];total=0
 for kind in CASES:
  root=ROOT/kind
  if mode=="extract":
   raw=(root/"download.zip").read_bytes()
   files=verify(kind,lambda n:(root/n).read_bytes(),raw)
   # Keep original ZIP byte-for-byte in ordered chunks under GitHub's per-file limit.
   parts={}
   for i in range(0,len(raw),32*1024*1024):
    name="artifact.part-%03d"%(i//(32*1024*1024));parts[name]=raw[i:i+32*1024*1024];(root/name).write_bytes(parts[name])
   (root/"download.zip").unlink()
   (root/"members").mkdir(exist_ok=True)
   for p,b in files.items():
    if not p.endswith(".png"):(root/"members"/p).write_bytes(b)
   (root/"ZIP-MEMBER-SHA256SUMS").write_bytes(manifest_bytes(files))
   paths=SMALL|set(parts)|{"ZIP-MEMBER-SHA256SUMS"}|{"members/"+p for p in files if not p.endswith(".png")}
   (root/"ARCHIVE-SHA256SUMS").write_bytes(manifest_bytes({p:(root/p).read_bytes() for p in paths}));total+=len(paths)
  elif mode=="readback":
   ref=sys.argv[2];read=lambda n:gitbytes(ref,root/n);m=manifest(read("ARCHIVE-SHA256SUMS"))
   for p,h in m.items():assert sha(read(p))==h,p
   parts=sorted(p for p in m if p.startswith("artifact.part-"));assert parts==["artifact.part-%03d"%i for i in range(len(parts))]
   raw=b"".join(read(p) for p in parts);files=verify(kind,read,raw)
   assert read("ZIP-MEMBER-SHA256SUMS")==manifest_bytes(files)
   assert set(m)==SMALL|set(parts)|{"ZIP-MEMBER-SHA256SUMS"}|{"members/"+p for p in files if not p.endswith(".png")}
   for p,b in files.items():
    if not p.endswith(".png"):assert read("members/"+p)==b,p
   total+=len(m)
  else:raise SystemExit("invalid mode")
 print("SP-8 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS:",total,"retained objects; all ZIP members, including screenshots, checksummed")
if __name__=="__main__":main()
