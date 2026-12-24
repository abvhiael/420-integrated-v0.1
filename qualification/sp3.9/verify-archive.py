#!/usr/bin/env python3
"""Preserve exact SP-3.9 qualification bytes and independently verify committed readback."""
import hashlib,json,subprocess,sys,zipfile,io
from pathlib import Path
ROOT=Path("qualification/sp3.9")
SOURCE="526fdb83a08af740c8f4fdc4f3594664a85a4e38"
RUN=51499687245
JOB=159154991911
ARTIFACT=17732824890
DIGEST="623fe4bd7cf50f454b80a9ac23c0103a0c9b7c830e42a987b241f94e8a699206"
CANONICAL="ab4edc2fe2fe5f9766f83350ce0e3175e5e604b337b336e29d3cc89dd5aa2f21"
NAMES={"SHA256SUMS","SOURCE-SHA256SUMS","source-sha.txt","javascript.json","go.json","js-parity.log","go-parity.log","report.json","comparison.log"}
SMALL=NAMES-{"javascript.json","go.json"}
def sha(b):return hashlib.sha256(b).hexdigest()
def gitbytes(ref,path):return subprocess.check_output(["git","show",ref+":"+str(path)])
def load(b):
    def pairs(p):
        d={}
        for k,v in p:
            assert k not in d, k
            d[k]=v
        return d
    return json.loads(b,object_pairs_hook=pairs,parse_constant=lambda s: (_ for _ in ()).throw(ValueError(s)))
def canonical(x):return json.dumps(x,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()
def manifest(b):
    d={}
    for line in b.decode().splitlines():
        h,p=line.split("  ",1)
        assert p not in d and len(h)==64
        d[p]=h
    return d
def verify(read):
    run,job,art=[load(read(n)) for n in ("run.json","job.json","artifact.json")]
    assert run["id"]==RUN and run["head_sha"]==SOURCE and run["status"]=="completed" and run["conclusion"]=="success"
    assert job["id"]==JOB and job["run_id"]==RUN and job["conclusion"]=="success"
    assert art["id"]==ARTIFACT and art["digest"]=="sha256:"+DIGEST and art["size_in_bytes"]==500419
    assert art["name"]=="sp39-cross-engine-parity"
    log=read("job.log")
    assert b"SP-3.9 JavaScript records: 1714" in log and b"SP-3.9 Go records: 1714" in log
    assert b"--- PASS: TestCanonicalCrossEngineParity" in log
    raw=read("original.zip")
    assert len(raw)==500419 and sha(raw)==DIGEST
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        assert len(z.namelist())==len(NAMES) and set(z.namelist())==NAMES and z.testzip() is None
        m=manifest(z.read("SHA256SUMS"))
        assert set(m)==NAMES-{"SHA256SUMS"}
        for p,h in m.items(): assert sha(z.read(p))==h,p
        assert z.read("source-sha.txt").decode().strip()==SOURCE
        for p,h in manifest(z.read("SOURCE-SHA256SUMS")).items():
            assert sha(gitbytes(SOURCE,p))==h,p
        js,go=load(z.read("javascript.json")),load(z.read("go.json"))
        assert len(js)==len(go)==1714 and js==go
        assert sha(canonical(js))==sha(canonical(go))==CANONICAL
        report=load(z.read("report.json"))
        assert report["status"]=="PASS" and report["records"]==report["matched"]==1714 and report["mismatches"]==[]
        assert report["javascriptCanonicalSHA256"]==report["goCanonicalSHA256"]==CANONICAL
        for name,count,digest in (("ordinary",177450,"302975cd09dc44df2d0932f4cd57b938f718c71ee2df6519648df7d2545b59b5"),("nil",28350,"0b2308d06146346e61859a6e23a917e5816305121ad38a7919ecf3e1384cdaf3")):
            expected={"count":count,"sha256":digest}
            assert report["exhaustive"][name]["javascript"]==report["exhaustive"][name]["go"]==js["exhaustive/"+name]==expected
        assert report["categories"]["invalid"]==37 and all(v=="rejected" for k,v in js.items() if k.startswith("invalid/"))
        assert [(x["seed"],x["hands"],x["finalScores"],x["winnerTeam"]) for x in report["completeMatches"]]==[(42,10,[561,571],1),(7,6,[300,580],1)]
        for p,h in report["fixtureSHA256"].items(): assert sha(gitbytes(SOURCE,"docs/games/classics/spades/"+p))==h,p
        return {p:z.read(p) for p in SMALL}
def main():
    mode=sys.argv[1]
    if mode=="extract":
        files=verify(lambda n:(ROOT/n).read_bytes())
        (ROOT/"members").mkdir(exist_ok=True)
        for p,b in files.items():(ROOT/"members"/p).write_bytes(b)
        paths=["original.zip","run.json","job.json","artifact.json","job.log"]+["members/"+p for p in sorted(SMALL)]
        (ROOT/"ARCHIVE-SHA256SUMS").write_text("".join(sha((ROOT/p).read_bytes())+"  "+p+"\n" for p in sorted(paths)))
        print("SP-3.9 archive extraction PASS: 9 ZIP members; 1714 identical records; 12 retained objects")
    elif mode=="readback":
        ref=sys.argv[2]
        read=lambda n:gitbytes(ref,ROOT/n)
        m=manifest(read("ARCHIVE-SHA256SUMS"))
        assert set(m)=={"original.zip","run.json","job.json","artifact.json","job.log"}|{"members/"+p for p in SMALL}
        for p,h in m.items():assert sha(read(p))==h,p
        files=verify(read)
        for p,b in files.items():assert read("members/"+p)==b,p
        print("SP-3.9 independent repository readback PASS: 12 retained objects; all 9 ZIP members; 1714 identical records; 205800 exhaustive combinations per engine")
    else:raise SystemExit("invalid mode")
if __name__=="__main__":main()
