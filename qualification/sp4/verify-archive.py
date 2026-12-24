#!/usr/bin/env python3
"""Verify the original SP-4 artifact and independent fetched Git archive."""
import hashlib,json,subprocess,sys,zipfile,io
from pathlib import Path
ROOT=Path("qualification/sp4")
SOURCE="4afc08987a79216b44582ada6dc6b5ea10cda0a4"
DIGEST="49e40376a35c108012d538d9c12dd1872b0a1a249dbe9cceccf75a15961c6672"
def sha(b):return hashlib.sha256(b).hexdigest()
def gitbytes(ref,path):return subprocess.check_output(["git","show",ref+":"+str(path)])
def manifest(b):
    d={}
    for line in b.decode().splitlines():
        h,p=line.split("  ",1)
        assert p not in d and len(h)==64
        d[p]=h
    return d
def verify(read):
    run,job,art=[json.loads(read(n)) for n in ("run.json","job.json","artifact.json")]
    assert run["id"]==51504116854 and run["head_sha"]==SOURCE and run["status"]=="completed" and run["conclusion"]=="success"
    assert job["id"]==159169548564 and job["run_id"]==run["id"] and job["conclusion"]=="success"
    assert art["id"]==17734742080 and art["name"]=="sp4-local-play-qualification" and art["digest"]=="sha256:"+DIGEST and art["size_in_bytes"]==2270595
    raw=read("original.zip")
    assert len(raw)==2270595 and sha(raw)==DIGEST
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        names=z.namelist()
        assert len(set(names))==len(names) and z.testzip() is None
        assert all(Path(p).name==p for p in names)
        m=manifest(z.read("SHA256SUMS"))
        assert set(m)==set(names)-{"SHA256SUMS"}
        for p,h in m.items():assert sha(z.read(p))==h,p
        assert z.read("source-sha.txt").decode().strip()==SOURCE
        log=z.read("js-local.log").decode()
        assert "# tests 15" in log and "# pass 15" in log and "# fail 0" in log
        report=json.loads(z.read("browser-report.json"))
        assert report["commit"]==SOURCE and report["unexpectedBackendRequests"]==[]
        rows=report["results"]
        assert len(rows)==7 and all(x["status"]=="PASS" for x in rows)
        for label in ["offline bidding refresh","offline mid-trick refresh","offline hand-settlement refresh","offline match-completion refresh","complete actual offline match"]:
            assert any(x["scenario"].startswith(label) for x in rows),label
        match=next(x for x in rows if x["scenario"]=="complete actual offline match")
        assert match["hands"]>=2 and match["winnerTeam"] in (0,1) and max(match["scores"])>=500 and match["scores"][0]!=match["scores"][1]
        assert all(any(str(w) in x["scenario"] for x in rows) for w in (1440,390,320))
        src=manifest(z.read("SOURCE-SHA256SUMS"))
        checked=0
        for p,h in src.items():
            if "/dist/" not in p:
                assert sha(gitbytes(SOURCE,p))==h,p
                checked+=1
            elif "/dist/core/" in p:
                assert sha(gitbytes(SOURCE,p.replace("/dist/core/","/core/")))==h,p
            elif p.endswith("/dist/games/spades/play/index.html"):
                assert sha(gitbytes(SOURCE,"bong-goggles/web/core/spades-local-page.html"))==h,p
            elif p.endswith("/dist/games/spades/play/sw.js"):
                names2=['spades-local-entry.js','spades-local-ui.js','spades-local.js','spades-local-page.html','spades-local-sw.js','spades-tabletop.js','spades-match.js','spades-deck.js','spades-bidding.js','spades-trick.js','spades-score.js','spades-settlement.js','spades-art.js','spades.css','spades-art.json']
                prefix="bong-goggles/web/core/"
                hashvalue=hashlib.sha256()
                for n in names2:hashvalue.update(gitbytes(SOURCE,prefix+n))
                worker=gitbytes(SOURCE,prefix+"spades-local-sw.js").replace(b"bonggoggles-spades-local-v1",("bonggoggles-spades-local-"+hashvalue.hexdigest()[:24]).encode())
                assert sha(worker)==h,p
            else:raise ValueError(p)
        print("SP-4 verified",len(names),"ZIP members,",len(m),"member checksums,",len(src),"source/publication hashes,",checked,"source files")
        print("SP-4 browser report:",json.dumps(report,separators=(",",":")))
        return {p:z.read(p) for p in names}
def main():
    mode=sys.argv[1]
    if mode=="extract":
        files=verify(lambda n:(ROOT/n).read_bytes())
        (ROOT/"members").mkdir(exist_ok=True)
        for p,b in files.items():(ROOT/"members"/p).write_bytes(b)
        paths=["original.zip","run.json","job.json","artifact.json","job.log"]+["members/"+p for p in files]
        (ROOT/"ARCHIVE-SHA256SUMS").write_text("".join(sha((ROOT/p).read_bytes())+"  "+p+"\n" for p in sorted(paths)))
        print("SP-4 extraction PASS:",len(paths),"retained objects")
    elif mode=="readback":
        ref=sys.argv[2]
        read=lambda n:gitbytes(ref,ROOT/n)
        m=manifest(read("ARCHIVE-SHA256SUMS"))
        for p,h in m.items():assert sha(read(p))==h,p
        files=verify(read)
        assert set(m)=={"original.zip","run.json","job.json","artifact.json","job.log"}|{"members/"+p for p in files}
        for p,b in files.items():assert read("members/"+p)==b,p
        print("SP-4 independent repository readback PASS:",len(m),"retained objects")
    else:raise SystemExit("invalid mode")
if __name__=="__main__":main()
