#!/usr/bin/env python3
"""Preserve both SP-5 runs, including the original failure, and verify Git readback."""
import hashlib,json,subprocess,sys,zipfile,io
from pathlib import Path
ROOT=Path("qualification/sp5")
CASES={
 "original":dict(source="eb9aee4a7be3a705e22e9a2b61df564fcde6392f",run=51511356371,job=159193294623,artifact=17738026649,size=1625640,digest="65e5eb479db733af76afc1d45b178538cea9a39ff9ddf825b3c2985016d29eae",status="failure",tests=16,hands=81,plays=4212),
 "corrective":dict(source="f3e9759262ee673f218f99233eef89a10b1418bf",run=51516710897,job=159210663037,artifact=17740621768,size=2028095,digest="4b9559f096f40361d068f98b2b1d07a0eb85c175923d7c98b0974ec14a309d8f",status="success",tests=10,hands=52,plays=2704)}
COMMON={"original.zip","run.json","job.json","artifact.json","job.log"}
def sha(b):return hashlib.sha256(b).hexdigest()
def gitbytes(ref,path):return subprocess.check_output(["git","show",ref+":"+str(path)])
def manifest(b):
    d={}
    for line in b.decode().splitlines():
        h,p=line.split("  ",1)
        assert p not in d and len(h)==64
        d[p]=h
    return d
def verify(kind,read):
    c=CASES[kind];source=c["source"]
    run,job,art=[json.loads(read(n)) for n in ("run.json","job.json","artifact.json")]
    assert run["id"]==c["run"] and run["head_sha"]==source and run["status"]=="completed" and run["conclusion"]==c["status"]
    assert job["id"]==c["job"] and job["run_id"]==c["run"] and job["conclusion"]==c["status"]
    assert art["id"]==c["artifact"] and art["name"]=="sp5-computer-opponents-qualification" and art["digest"]=="sha256:"+c["digest"] and art["size_in_bytes"]==c["size"]
    raw=read("original.zip")
    assert len(raw)==c["size"] and sha(raw)==c["digest"]
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        names=z.namelist()
        assert len(set(names))==len(names) and z.testzip() is None and all(Path(p).name==p for p in names)
        required={"js-ai.log","source-sha.txt","tournament-report.json","tournament.log"}
        expected=required|({"partial-browser-report.json","failure.png"} if kind=="original" else {"browser-report.json","easy-1440x900.png","medium-320x640.png","hard-390x844.png","SOURCE-SHA256SUMS","SHA256SUMS"})
        assert set(names)==expected
        assert z.read("source-sha.txt").decode().strip()==source
        log=z.read("js-ai.log").decode()
        assert f"# tests {c['tests']}" in log and f"# pass {c['tests']}" in log and "# fail 0" in log
        t=json.loads(z.read("tournament-report.json"));rows=t["records"];a=t["aggregate"]
        assert t["status"]=="PASS" and len(rows)==6 and sum(r["hands"] for r in rows)==c["hands"] and sum(r["plays"] for r in rows)==c["plays"]
        assert [r["seed"] for r in rows]==[7123,7124,7614,7615,8105,8106]
        assert all(r["plays"]==52*r["hands"] and r["bids"]==4*r["hands"] and r["advances"]==r["hands"]-1 and r["winnerLevel"]==r["levels"][r["winnerTeam"]] and max(r["scores"])>=500 and r["scores"][0]!=r["scores"][1] for r in rows)
        assert all(a[l]["matches"]==4 and a[l]["maxRolloutPlays"]<=4368 for l in ("easy","medium","hard"))
        assert a["easy"]["rolloutPlays"]==a["medium"]["rolloutPlays"]==0 and a["hard"]["rolloutPlays"]>0
        assert t["limits"]["worlds"]==6 and t["limits"]["maxRolloutPlays"]==4368
        if kind=="original":
            b=json.loads(z.read("partial-browser-report.json"))
            assert "TimeoutError" in b["error"] and "waitHuman" in b["stack"] and not b["results"]
            assert all(a[l]["wins"]==2 for l in ("easy","medium","hard"))
            print("SP-5 original failure retained: 16/16 JS, 6 matches, browser timeout; no original final manifest was generated")
        else:
            m=manifest(z.read("SHA256SUMS"));assert set(m)==set(names)-{"SHA256SUMS"}
            for p,h in m.items():assert sha(z.read(p))==h,p
            b=json.loads(z.read("browser-report.json"))
            assert b["commit"]==source and b["unexpectedBackendRequests"]==[]
            assert [(r["level"],r["width"],r["height"]) for r in b["results"]]==[("easy",1440,900),("medium",320,640),("hard",390,844)]
            assert all(r["status"]=="PASS" and r["workerRequests"]==r["workerResponses"] and r["heartbeatTicks"]>0 and r["maxWorlds"]<=6 and r["maxRolloutPlays"]<=4368 for r in b["results"])
            assert b["results"][-1]["phase"]=="hand-complete" and b["results"][-1]["version"]==56 and b["results"][-1]["maxWorlds"]==6
            assert [a[l]["wins"] for l in ("easy","medium","hard")]==[1,1,4]
            src=manifest(z.read("SOURCE-SHA256SUMS"))
            assert len(src)==35
            prefix="bong-goggles/web/core/"
            for p,h in src.items():
                if "/dist/" not in p:actual=gitbytes(source,p)
                elif "/dist/core/" in p:actual=gitbytes(source,p.replace("/dist/core/","/core/"))
                elif "/dist/games/spades/play/ai/" in p:actual=gitbytes(source,prefix+Path(p).name)
                elif p.endswith("/dist/games/spades/play/index.html"):actual=gitbytes(source,prefix+"spades-local-page.html")
                elif p.endswith("/dist/games/spades/play/sw.js"):
                    deps=['spades-ai.js','spades-ai-worker.js','spades-ai-runtime.js','spades-local-entry.js','spades-local-ui.js','spades-local.js','spades-local-page.html','spades-local-sw.js','spades-tabletop.js','spades-match.js','spades-deck.js','spades-bidding.js','spades-trick.js','spades-score.js','spades-settlement.js','spades-art.js','spades.css','spades-art.json']
                    hsh=hashlib.sha256()
                    for n in deps:hsh.update(gitbytes(source,prefix+n))
                    actual=gitbytes(source,prefix+"spades-local-sw.js").replace(b"bonggoggles-spades-local-v1",("bonggoggles-spades-local-"+hsh.hexdigest()[:24]).encode())
                else:raise ValueError(p)
                assert sha(actual)==h,p
            print("SP-5 corrective verified:",len(m),"member hashes,",len(src),"source/publication hashes,",sum(r["workerResponses"] for r in b["results"]),"worker responses")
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
            (root/"ARCHIVE-SHA256SUMS").write_text("".join(sha((root/p).read_bytes())+"  "+p+"\n" for p in sorted(paths)))
            total+=len(paths)
        elif mode=="readback":
            ref=sys.argv[2];read=lambda n:gitbytes(ref,root/n)
            m=manifest(read("ARCHIVE-SHA256SUMS"))
            for p,h in m.items():assert sha(read(p))==h,p
            files=verify(kind,read)
            assert set(m)==COMMON|{"members/"+p for p in files}
            for p,b in files.items():assert read("members/"+p)==b,p
            total+=len(m)
        else:raise SystemExit("invalid mode")
    print("SP-5 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS:",total,"retained objects across both runs")
if __name__=="__main__":main()
