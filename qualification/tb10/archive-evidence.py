"""Archive exact GitHub Actions artifacts and verify every committed ZIP independently."""
import hashlib, io, json, os, pathlib, re, subprocess, sys, zipfile

repo=os.environ["GITHUB_REPOSITORY"]
source=os.environ["GITHUB_SHA"]
run=int(os.environ["GITHUB_RUN_ID"])
branch="implementation/tb-10-security-parity-endurance"
old_source="67f88c735eb3c8359d041b81be12798e640ceadb"
mode=sys.argv[1]
assert mode in {"retained","final"}
root=pathlib.Path("qualification/tb10")/mode
def git(*args):return subprocess.check_output(["git",*args])
def sha(raw):return hashlib.sha256(raw).hexdigest()
def api(path):return subprocess.check_output(["gh","api",path])
def metadata(n):return json.loads(api(f"repos/{repo}/actions/runs/{n}/artifacts?per_page=100"))["artifacts"]
def validate(raw,expected,entry):
    assert sha(raw)==entry["sha256"] and len(raw)==entry["bytes"]
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        assert z.testzip() is None
        names={x.filename for x in z.infolist() if not x.is_dir()}
        assert len(names)==len([x for x in z.infolist() if not x.is_dir()])
        assert z.read("SOURCE").decode().strip()==expected
        members={}
        for line in z.read("SHA256SUMS").decode().splitlines():
            digest,p=line.split(maxsplit=1);p=p.removeprefix("./")
            assert re.fullmatch("[a-f0-9]{64}",digest) and p not in members
            assert sha(z.read(p))==digest,p
            members[p]=digest
        assert set(members)==names-{"SHA256SUMS"}
        name=entry["name"]
        if name=="tb10-preflight":
            assert "TB10 GO ENDURANCE PASS" in z.read("smoke-go.log").decode()
            assert "TB10 JS PARITY PASS" in z.read("smoke-js.log").decode()
            assert "TB10 SECURE SHUFFLE PASS" in z.read("smoke-go.log").decode()
            assert "TB-03 actual-engine parity" in z.read("frozen-go.log").decode()
        elif name=="tb10-dependencies":
            assert json.loads(z.read("status.json"))=={"npmExit":0,"goExit":0}
        elif name=="tb10-security":
            assert "TB10 SECURITY PASS" in z.read("security.log").decode()
            assert "TB10 STORED CHAT XSS PASS" in z.read("chat-xss.log").decode()
        elif name.startswith("tb10-endurance-"):
            g=json.loads(z.read("go-endurance.json"));j=json.loads(z.read("js-parity.json"))
            assert g["hands"]==j["hands"]==10000 and g["matches"]==j["matches"]==1000 and g["plays"]==j["plays"]==360000
            assert all(v==0 for v in g["failures"].values())
            assert j["parityFailures"]==j["unauthorizedDisclosures"]==0
            assert "TB10 GO ENDURANCE PASS" in z.read("go.log").decode()
            assert "TB10 JS PARITY PASS" in z.read("js.log").decode()
        elif name=="tb10-aggregate":
            g=json.loads(z.read("summary.json"))
            assert g["status"]=="PASS" and g["hands"]==100000 and g["matches"]==10000 and g["plays"]==3600000 and g["source"]==expected
            assert all(v==0 for v in g["failures"].values())
        else:raise AssertionError(name)
        return members

if mode=="retained":
    artifact_run=52375532448;expected=old_source
    pinned={"tb10-preflight":(18084620704,"c8715879a655a3799381134c6f35e8210a26ec03079aef85d3c5de9625715be7",153365),"tb10-dependencies":(18083686838,"720d631ee82f3a4dadbd612bca929a88353d6fe92b42a36977197e409bf34fc0",1877)}
    names=set(pinned)
else:
    artifact_run=run;expected=source;pinned={}
    names={"tb10-security","tb10-aggregate"}|{f"tb10-endurance-{i}" for i in range(10)}
available=[a for a in metadata(artifact_run) if a["name"] in names]
assert len(available)==len(names) and {a["name"] for a in available}==names
git("fetch","origin",branch)
head=git("rev-parse","FETCH_HEAD").decode().strip()
git("merge-base","--is-ancestor",source,head)
changed=git("diff","--name-only",source,head).decode().splitlines()
assert all(p.startswith("qualification/tb10/retained/") for p in changed),changed
git("checkout","--detach",head)
root.mkdir(parents=True,exist_ok=True)
records=[]
for a in sorted(available,key=lambda a:a["name"]):
    name=a["name"];digest=a["digest"].removeprefix("sha256:")
    assert not a["expired"] and re.fullmatch("[a-f0-9]{64}",digest)
    assert a["workflow_run"]["head_sha"]==expected
    if name in pinned:assert (a["id"],digest,a["size_in_bytes"])==pinned[name]
    raw=api(f"repos/{repo}/actions/artifacts/{a['id']}/zip")
    entry={"name":name,"artifact":a["id"],"run":artifact_run,"source":expected,"sha256":digest,"bytes":a["size_in_bytes"],"path":str(root/(name+".zip"))}
    entry["members"]=validate(raw,expected,entry)
    pathlib.Path(entry["path"]).write_bytes(raw)
    records.append(entry)
    print("TB10 ARCHIVE PASS",name,len(entry["members"]),digest,flush=True)
receipt={"milestone":"TB-10","scope":mode,"qualifiedSource":expected,"archivalRun":run,"artifacts":records,"productionActivated":False}
(root/"RECEIPT.json").write_text(json.dumps(receipt,indent=2)+"\n")
git("config","user.name","github-actions[bot]")
git("config","user.email","41898282+github-actions[bot]@users.noreply.github.com")
git("add",str(root))
git("commit","-m",f"[skip ci] [CF-Pages-Skip] TB-10 archive verified {mode} qualification evidence")
commit=git("rev-parse","HEAD").decode().strip()
git("push","origin",f"HEAD:refs/heads/{branch}")
git("fetch","origin",branch)
tip=git("rev-parse","FETCH_HEAD").decode().strip()
assert tip==commit
retained=json.loads(git("show",commit+":"+str(root/"RECEIPT.json")))
assert retained==receipt
for entry in retained["artifacts"]:
    raw=git("show",commit+":"+entry["path"])
    assert validate(raw,entry["source"],entry)==entry["members"]
    print("TB10 PERMANENT READBACK PASS",entry["name"],len(entry["members"]),flush=True)
print("TB10 ARCHIVE COMMIT",commit,flush=True)
