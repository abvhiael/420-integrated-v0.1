"""Archive original RM16 site/production bytes and freeze exact local source; publication is independently reconciled."""
import hashlib,io,json,pathlib,re,subprocess,zipfile
ROOT=pathlib.Path("docs/audit/doobr-rm16-evidence")
CANDIDATE="7d7c37d429f38c81b2cbf626fa9b9d25335e886e"
REPO="abvhiael/420-integrated-v0.1"
RUN=51166065833
def git(*a):return subprocess.check_output(["git",*a])
def gh(path):return subprocess.check_output(["gh","api","repos/"+REPO+"/"+path])
def api(path):return json.loads(gh(path))
def sha(b):return hashlib.sha256(b).hexdigest()
def blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def pin(path):
    b=git("show",CANDIDATE+":"+path)
    assert pathlib.Path(path).read_bytes()==b,path
    return dict(path=path,git_blob=blob(b),sha256=sha(b))
def archive(id,name,digest,gitblob,size):
    meta=api("actions/artifacts/"+str(id))
    assert meta["id"]==id and meta["digest"]=="sha256:"+digest and meta["size_in_bytes"]==size
    raw=gh("actions/artifacts/"+str(id)+"/zip")
    assert len(raw)==size and sha(raw)==digest and blob(raw)==gitblob
    z=zipfile.ZipFile(io.BytesIO(raw));assert z.testzip() is None
    names=[n for n in z.namelist() if not n.endswith("/")]
    assert len(names)==len(set(names)) and all(not n.startswith("/") and ".." not in pathlib.PurePosixPath(n).parts for n in names)
    dest=name+"-original.zip";(ROOT/dest).write_bytes(raw)
    return z,dict(id=id,path=dest,size=size,sha256=digest,blob=gitblob,files=len(names))
def checks(z,name):
    entries={}
    for line in z.read(name).decode().splitlines():
        digest,n=line.split(maxsplit=1);n=n.removeprefix("./")
        assert re.fullmatch(r"[a-f0-9]{64}",digest) and n not in entries
        entries[n]=digest
    return entries
run=api(f"actions/runs/{RUN}")
assert run["head_sha"]==CANDIDATE and run["status"]=="completed" and run["conclusion"]=="failure"
jobs=api(f"actions/runs/{RUN}/jobs")["jobs"]
assert {j["name"]:j["conclusion"] for j in jobs}=={"site":"success","publish":"failure"}
site,srec=archive(17592634810,"doobr-rm16-site-evidence","8b3be4386491628ccbcf3b0815200ed0078fe565c0df5d2f5686fbe7efa11714","f15f64596fc0932110778de91f7cce9141cfd646",4194509)
dist,drec=archive(17592472832,"doobr-rm16-qualified-public-dist","b47eba39c98ca020a7e01c75b4f67e6e01cd93088eb36293513e43f2cc133037","7a40f86e6d33396168a9f5170d25d9dcc57fdb55",1348310)
assert site.read("commit.txt").decode().strip()==CANDIDATE
sums=checks(site,"SHA256SUMS");ds=checks(site,"dist-SHA256SUMS")
assert set(site.namelist())==set(sums)|{"SHA256SUMS"} and len(sums)==24
assert set(dist.namelist())==set(ds) and len(ds)==21
for n,d in sums.items():assert sha(site.read(n))==d,n
for n,d in ds.items():assert sha(dist.read(n))==d,n
assert not any(n.startswith("private/") or n=="client.mjs" for n in ds)
result=json.loads(site.read("browser-results.json"))
assert len(result["results"])==24 and all(r["render"]==r["keyboard"]=="PASS" and r["axeViolations"]==0 for r in result["results"])
assert result["privateRoutesDenied"] and result["publicNavigation"] and result["externalRequests"]==result["scriptErrors"]==0
old=json.loads(git("show",CANDIDATE+":docs/audit/doobr-rm15-evidence/final-freeze.json"))
for oldpin in old["pins"]:assert pin(oldpin["path"])==oldpin,oldpin["path"]
paths=set(git("ls-tree","-r","--name-only",CANDIDATE,"doobr/","web/doobr/","web/doobr-private/","mobile/doobr/","docs/doobr/").decode().splitlines())|{x["path"] for x in old["pins"]}|{".github/workflows/doobr-rm16-site.yml","go.mod","go.sum"}
prior=git("ls-tree","-r","--name-only",CANDIDATE,"docs/audit/").decode().splitlines()
paths.update(n for n in prior if re.fullmatch(r"docs/audit/doobr-rm(?:0[2-9]|1[0-5])-evidence/manifest\.json",n) or re.fullmatch(r"docs/audit/DOOBR-RM(?:0[2-9]|1[0-5])-[A-Z-]+\.md",n))
pins=[pin(n) for n in sorted(paths)]
f=ROOT/"final-freeze.json"
freeze={"candidate":CANDIDATE,"candidateTree":git("rev-parse",CANDIDATE+"^{tree}").decode().strip(),"previousRM15Candidate":old["candidate"],"priorRM15PinsVerified":len(old["pins"]),"pins":pins,"operationalGate":"NO_GO","regulated_operations_enabled":False,"genesis_transaction_activation":False,"historicalLevel3Certified":False,"scope":"exact repository-local pre-testnet technical candidate; publication acceptance recorded separately"}
f.write_text(json.dumps(freeze,indent=2)+"\n")
manifest={"milestone":"DOOBR-RM16","status":"LOCAL_QUALIFICATION_PASS_ARCHIVED_PUBLICATION_PENDING","candidate":CANDIDATE,"run":RUN,"jobs":[{"id":j["id"],"name":j["name"],"conclusion":j["conclusion"]} for j in jobs],"archives":[srec,drec],"siteInternalChecks":len(sums),"distInternalChecks":len(ds),"browserCombinations":len(result["results"]),"publicationAttempts":[{"run":RUN,"job":158025369147,"result":"FAIL","reason":"Pages project lookup HTTP 404"},{"run":51167239155,"job":158027601203,"result":"FAIL","reason":"Pages list per_page 100 exceeds maximum 10; corrected in publication-only candidate 29398cb382683d9b35d41f90825291fb017b77e0"},{"run":51167757890,"result":"PENDING"}],"finalFreeze":{"path":str(f),"pinCount":len(pins),"blob":blob(f.read_bytes()),"sha256":sha(f.read_bytes())},"priorRM15Pins":len(old["pins"]),"historicalEvidenceException":"RM01-E01 retained; historical R05.10 Level 3 not certified","operationalGate":"NO_GO"}
(ROOT/"manifest.json").write_text(json.dumps(manifest,indent=2)+"\n")
print("RM16_ARCHIVE_PASS",len(pins),"pins;",len(sums)+len(ds),"checks;",len(result["results"]),"browser combinations")
