"""Verify exact TB-10 qualified sources and retained evidence; no runtime requalification."""
import hashlib,io,json,os,re,subprocess,zipfile
def git(*a):return subprocess.check_output(["git",*a])
def read(ref,p):return git("show",ref+":"+p)
def paths(a,b):return set(git("diff","--no-renames","--name-only",a,b).decode().splitlines())
def sha(raw):return hashlib.sha256(raw).hexdigest()
base,head=os.environ["BASE"],os.environ["HEAD"]
assert os.environ["EVENT"]=="pull_request" and os.environ["HEAD_REF"]=="implementation/tb-10-security-parity-endurance"
assert git("rev-parse","HEAD").decode().strip()==head
root="qualification/tb10/"
pin=root+"final/INTEGRATION.json"
m=json.loads(read(head,pin));anchor=m["anchor"];baseline=m["base"];q=m["qualifiedSource"]
expected=set(m["paths"])
for ref in (q,anchor,m["retainedArchiveCommit"],m["finalArchiveCommit"]):git("merge-base","--is-ancestor",ref,head)
git("merge-base","--is-ancestor",baseline,base)
assert paths(anchor,head)=={pin}
assert paths(baseline,anchor)==expected
mb=git("merge-base",base,head).decode().strip()
assert paths(mb,head)==expected|{pin}
assert not paths(baseline,base)&(expected|{pin})
protected=("packages/tarabish","services/bong-goggles-account-social","cmd/bong-goggles-social","go.mod","go.sum","bong-goggles/web/core","bong-goggles/web/scripts","bong-goggles/web/test","bong-goggles/web/package.json","bong-goggles/web/package-lock.json")
git("diff","--exit-code",baseline,base,"--",*protected)
git("diff","--exit-code",q,head,"--",*protected)
for p in expected:assert git("rev-parse",head+":"+p)==git("rev-parse",anchor+":"+p),p
assert not any(p.startswith(("contracts/","execution/","sdk/")) for p in expected)
for path in (".github/workflows/tb10-qualification.yml",".github/workflows/tb10-scope-prep.yml","qualification/tb10/prepare-integration.py"):
    assert subprocess.run(["git","cat-file","-e",head+":"+path],capture_output=True).returncode!=0,path
pinned={"tb10-preflight":"c8715879a655a3799381134c6f35e8210a26ec03079aef85d3c5de9625715be7","tb10-dependencies":"720d631ee82f3a4dadbd612bca929a88353d6fe92b42a36977197e409bf34fc0"}
members=0;archives=0;summary=None
for mode,source,archive in [("retained","67f88c735eb3c8359d041b81be12798e640ceadb",m["retainedArchiveCommit"]),("final",q,m["finalArchiveCommit"])]:
    p=root+mode+"/RECEIPT.json"
    assert read(head,p)==read(archive,p)
    receipt=json.loads(read(head,p));assert receipt["qualifiedSource"]==source and receipt["productionActivated"] is False
    names=set(pinned) if mode=="retained" else {"tb10-security","tb10-aggregate"}|{f"tb10-endurance-{i}" for i in range(10)}
    assert len(receipt["artifacts"])==len(names)
    for record in receipt["artifacts"]:
        name=record["name"];assert name in names;names.remove(name)
        path=record["path"];assert path==root+mode+"/"+name+".zip"
        raw=read(head,path)
        assert sha(raw)==record["sha256"] and len(raw)==record["bytes"]
        assert git("rev-parse",head+":"+path)==git("rev-parse",archive+":"+path)
        if mode=="retained":assert sha(raw)==pinned[name]
        with zipfile.ZipFile(io.BytesIO(raw)) as z:
            assert z.testzip() is None and z.read("SOURCE").decode().strip()==source
            listed={i.filename for i in z.infolist() if not i.is_dir()}
            assert set(record["members"])==listed-{"SHA256SUMS"}
            for key,digest in record["members"].items():assert sha(z.read(key))==digest,key
            members+=len(record["members"])
            if name=="tb10-security":
                assert "TB10 SECURITY PASS" in z.read("security.log").decode()
                assert "TB10 STORED CHAT XSS PASS" in z.read("chat-xss.log").decode()
            if name=="tb10-aggregate":
                summary=json.loads(z.read("summary.json"))
                assert summary["source"]==q and summary["status"]=="PASS"
                assert (summary["hands"],summary["matches"],summary["plays"])==(100000,10000,3600000)
                assert all(v==0 for v in summary["failures"].values())
        archives+=1
    assert not names
assert archives==14 and summary
print("TB10 CLOSEOUT PASS",len(expected)+1,"exact integration paths",archives,"verified archives",members,"member checksums",summary["hands"],"hands",summary["matches"],"matches")
if os.environ.get("GITHUB_OUTPUT"):
    with open(os.environ["GITHUB_OUTPUT"],"a") as f:f.write("isolated=true\n")
