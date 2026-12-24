#!/usr/bin/env python3
import hashlib,io,json,re,subprocess,sys,zipfile
from pathlib import Path
ROOT=Path("qualification/sb16")
CASES=json.loads('''[["original/advertising",51659691194,159685612015,17798980936,"sb16-advertising-revocation",356,"94243f7909b98d27402bdd4e04315f4dfb3989fbcbcf7e3d1165056a535fede1"],["original/safety",51659691194,159685612358,17797214581,"sb16-safety-evidence",356,"1921eea3388b57ca4f464ec4b5aee2360995eded9361cc768b4c00909cdacf4e"],["original/canonical-media-reward",51659691194,159685612428,17796459985,"sb16-canonical-media-reward",1250,"972438a0cd51eec1e85d2866964d36e6373aef2da7b11122f8430d0c8190fe7c"],["corrective/advertising",51660190976,159687249357,17798354195,"sb16-advertising-revocation-corrective",2493,"cb3ecd6fb62b79fd1abe64ccf4911019919e80742a6bde8abda5a3d150a464c5"],["corrective/safety",51660190976,159687249795,17798272644,"sb16-safety-corrective",115342,"65ac7b94d15e549d6849bdd622a6115cb66c64f6a07672ba4c4d1f436e7f0d22"],["corrective/canonical-media-reward",51660190976,159687249800,17798164692,"sb16-canonical-media-reward-corrective",1447,"f2f758b992215ad362fc483dbfcf136659563562e50db5732467bb629284f80b"]]''')
SOURCE={51659691194:"48aee9db5a8719fc42cd43cfe95aa1445244c2b4",51660190976:"5177fc4981e746a39a92b713616043bb0279a128"}
COMMON={"original.zip","run.json","job.json","job.log","artifact.json"}
def sha(b):return hashlib.sha256(b).hexdigest()
def manifest(b):
    result={}
    for line in b.decode().splitlines():
        h,p=line.split("  ",1);p=p.removeprefix("./")
        assert re.fullmatch(r"[0-9a-f]{64}",h) and p not in result,p
        result[p]=h
    return result
def verify(case,read):
    kind,rid,jid,aid,name,size,digest=case
    status="failure" if kind.startswith("original/") else "success"
    run,job,art=[json.loads(read(p)) for p in ("run.json","job.json","artifact.json")]
    assert run["id"]==rid and run["head_sha"]==SOURCE[rid] and run["status"]=="completed" and run["conclusion"]==status
    assert job["id"]==jid and job["run_id"]==rid and job["conclusion"]==status
    assert art["id"]==aid and art["name"]==name and art["size_in_bytes"]==size and art["digest"]=="sha256:"+digest
    raw=read("original.zip");assert len(raw)==size and sha(raw)==digest
    log=read("job.log")
    if status=="failure":
        assert b"projection already declared through import" in log
    else:
        markers={"advertising":[b"--- PASS: TestSB11ActualSponsoredHTTPAndSettlement",b"SB16 suspended account canonical advertising delivery denied PASS"],"safety":[b"--- PASS: TestSB16ActualSafety",b"SB16 actual authenticated moderation browser PASS",b"SB16 actual moderation, independent appeal, age admission, privacy retention, canonical Trust/Reputation/Arbitration PASS"],"canonical-media-reward":[b"--- PASS: TestSB10ActualCreatorRewards",b"SB16 canonical media hide, age admission and revocation PASS",b"SB16 revoked canonical original-work review PASS"]}[kind.split("/")[1]]
        assert all(m in log for m in markers),kind
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        names=z.namelist();assert len(names)==len(set(names)) and all(re.fullmatch(r"[A-Za-z0-9_.-]+",n) and n not in (".","..") for n in names) and z.testzip() is None
        assert z.read("source.txt").decode().strip()==SOURCE[rid]
        m=manifest(z.read("SHA256SUMS"));assert set(m)==set(names)-{"SHA256SUMS"},(kind,names,m)
        for p,h in m.items():assert sha(z.read(p))==h,p
        if status=="success":
            payload=b"\n".join(z.read(n) for n in names if n.endswith(".txt") and n!="source.txt")
            assert all(m in payload for m in markers),kind
            if kind.endswith("/safety"):
                browser=json.loads(z.read("browser.json"))
                assert browser==[{"role":r,"widths":[320,390,768,1440],"errors":[],"moderator":r=="reviewer"} for r in ("owner","reviewer","foreign")]
                for r in ("owner","reviewer","foreign"):assert z.read(r+"-mobile.png").startswith(b"\x89PNG\r\n\x1a\n")
        return {p:z.read(p) for p in names}
def main():
    mode=sys.argv[1];total=internal=0
    for case in CASES:
        kind=case[0];root=ROOT/kind
        if mode=="extract":
            read=lambda p:(root/p).read_bytes();files=verify(case,read)
            (root/"members").mkdir(exist_ok=True)
            for p,b in files.items():(root/"members"/p).write_bytes(b)
            paths=COMMON|{"members/"+p for p in files}
            (root/"ARCHIVE-SHA256SUMS").write_text("".join(sha(read(p))+"  "+p+"\n" for p in sorted(paths)))
        elif mode=="readback":
            ref=sys.argv[2];read=lambda p:subprocess.check_output(["git","show",ref+":"+str(root/p)])
            m=manifest(read("ARCHIVE-SHA256SUMS"))
            for p,h in m.items():assert sha(read(p))==h,p
            files=verify(case,read);paths=COMMON|{"members/"+p for p in files};assert set(m)==paths
            for p,b in files.items():assert read("members/"+p)==b,p
        else:raise SystemExit("invalid mode")
        total+=len(paths);internal+=len(files)-1
        print(kind,len(files)-1,"internal checksums",len(paths),"archived objects",flush=True)
    print("SB-16 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS: 6 original ZIPs, "+str(internal)+" internal checksums, "+str(total)+" archived objects; SHA-256 and source pins verified")
if __name__=="__main__":main()
