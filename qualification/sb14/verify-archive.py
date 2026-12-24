#!/usr/bin/env python3
import hashlib,io,json,re,subprocess,sys,zipfile
from pathlib import Path
ROOT=Path("qualification/sb14")
SOURCE="207e18a60e8c0c8dd328659354913eb940f26c1e"
RUN=51628041357
CASES={
"communities":(159580134136,17784593942,"sb14-communities-evidence",39234,"00cf96a2de5e91e55b6d564a209360c2e45c2185793f3e62ddcb5926de848e1e","e6bd43220f4a98cddc005a169067d1a02c8a5bd3",{"SHA256SUMS","browser.json","community-mobile.png","http.txt","source.txt"}),
"canonical-community-reward":(159580134445,17785826810,"sb14-canonical-community-reward",1726,"7c76945518d11fe20e326cd6ca90f045fccd963ddc0b26404bd5ca0ca43bd73d","003b28240612d0421ff958393a3a69f412c04c9d",{"SHA256SUMS","factory.json","deployment.json","inherited-cross-app.txt","projection.txt","source.txt"})
}
COMMON={"original.zip","run.json","job.json","artifact.json","job.log"}
def sha(b):return hashlib.sha256(b).hexdigest()
def manifest(b):
    result={}
    for line in b.decode().splitlines():
        h,p=line.split("  ",1);assert re.fullmatch(r"[0-9a-f]{64}",h) and p not in result
        result[p]=h
    return result
def verify(kind,read):
    jid,aid,name,size,digest,blob,expected=CASES[kind]
    run,job,art=[json.loads(read(p)) for p in ("run.json","job.json","artifact.json")]
    assert run["id"]==RUN and run["head_sha"]==SOURCE and run["status"]=="completed" and run["conclusion"]=="success"
    assert job["id"]==jid and job["run_id"]==RUN and job["conclusion"]=="success"
    assert art["id"]==aid and art["name"]==name and art["size_in_bytes"]==size and art["digest"]=="sha256:"+digest
    raw=read("original.zip");assert len(raw)==size and sha(raw)==digest
    assert hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()==blob
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        names=z.namelist();assert len(names)==len(set(names)) and set(names)==expected and z.testzip() is None
        assert z.read("source.txt").decode().strip()==SOURCE
        m=manifest(z.read("SHA256SUMS"));assert set(m)==expected-{"SHA256SUMS"}
        for p,h in m.items():assert sha(z.read(p))==h,p
        if kind=="communities":
            b=json.loads(z.read("browser.json"));assert b==[{"role":"member","access":"granted","widths":[320,390,768,1440],"errors":[]},{"role":"visitor","access":"denied","widths":[390],"errors":[]}]
            assert z.read("community-mobile.png").startswith(b"\x89PNG\r\n\x1a\n")
            l=z.read("http.txt");assert b"--- PASS: TestSB14ActualCommunities" in l and b"SB14 actual authenticated community browser passed" in l and b"--- FAIL:" not in l
            assert b"SB14 membership, all collection kinds, moderation, private media, public sharing, event and lifecycle PASS" in l
        else:
            l=z.read("projection.txt");assert b"--- PASS: TestSB10ActualCreatorRewards" in l and b"--- FAIL:" not in l
            assert b"SB14 canonical restricted delivery and revocation PASS" in l and b"SB14 community/original reward identity and moderation eligibility PASS" in l
            assert b"35 unchanged dependency files" in z.read("inherited-cross-app.txt") and b"duplicate prevention PASS" in z.read("inherited-cross-app.txt")
        return {p:z.read(p) for p in names}
def main():
    mode=sys.argv[1];total=0;internal=0
    for kind,case in CASES.items():
        root=ROOT/kind
        if mode=="extract":
            read=lambda p:(root/p).read_bytes();files=verify(kind,read)
            (root/"members").mkdir(exist_ok=True)
            for p,b in files.items():(root/"members"/p).write_bytes(b)
            paths=COMMON|{"members/"+p for p in files}
            (root/"ARCHIVE-SHA256SUMS").write_text("".join(sha(read(p))+"  "+p+"\n" for p in sorted(paths)))
        elif mode=="readback":
            ref=sys.argv[2];read=lambda p:subprocess.check_output(["git","show",ref+":"+str(root/p)])
            m=manifest(read("ARCHIVE-SHA256SUMS"))
            for p,h in m.items():assert sha(read(p))==h,p
            files=verify(kind,read);paths=COMMON|{"members/"+p for p in files};assert set(m)==paths
            for p,b in files.items():assert read("members/"+p)==b,p
        else:raise SystemExit("invalid mode")
        total+=len(paths);internal+=len(files)-1
    print("SB-14 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS: 2 original ZIPs, "+str(internal)+" internal checksums, "+str(total)+" archived objects; SHA-256, Git blob and source pins verified")
if __name__=="__main__":main()
