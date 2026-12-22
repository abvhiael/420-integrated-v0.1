"""RM16 evidence-only archive. Requires completed site/publication Actions run and read token."""
import argparse, hashlib, io, json, pathlib, re, subprocess, zipfile
p=argparse.ArgumentParser()
p.add_argument("--run",type=int,required=True)
p.add_argument("--candidate",required=True)
args=p.parse_args()
candidate=args.candidate
assert re.fullmatch(r"[a-f0-9]{40}",candidate)
repo="abvhiael/420-integrated-v0.1"
root=pathlib.Path("docs/audit/doobr-rm16-evidence")
root.mkdir(parents=True,exist_ok=True)
def git(*a):return subprocess.check_output(["git",*a])
def gh(path):return subprocess.check_output(["gh","api","repos/"+repo+"/"+path])
def api(path):return json.loads(gh(path))
def sha(b):return hashlib.sha256(b).hexdigest()
def blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def pin(path):
    b=git("show",candidate+":"+path)
    assert pathlib.Path(path).read_bytes()==b,path
    return dict(path=path,git_blob=blob(b),sha256=sha(b))
def checks(z,name):
    entries={}
    for line in z.read(name).decode().splitlines():
        digest,n=line.split(maxsplit=1);n=n.removeprefix("./")
        assert re.fullmatch(r"[a-f0-9]{64}",digest) and n not in entries
        entries[n]=digest
    return entries
def verified_zip(name,artifacts):
    a=next(x for x in artifacts if x["name"]==name)
    raw=gh("actions/artifacts/"+str(a["id"])+"/zip")
    digest=sha(raw)
    assert digest==a["digest"].removeprefix("sha256:") and len(raw)==a["size_in_bytes"]
    z=zipfile.ZipFile(io.BytesIO(raw));assert z.testzip() is None
    names=[n for n in z.namelist() if not n.endswith("/")]
    assert len(names)==len(set(names)) and all(not n.startswith("/") and ".." not in pathlib.PurePosixPath(n).parts for n in names)
    dest=name+"-original.zip";(root/dest).write_bytes(raw)
    return z,dict(id=a["id"],name=name,path=dest,size=len(raw),sha256=digest,blob=blob(raw),files=len(names))
run=api(f"actions/runs/{args.run}")
assert run["head_sha"]==candidate and run["status"]=="completed" and run["conclusion"]=="success",run.get("conclusion")
jobs=api(f"actions/runs/{args.run}/jobs")["jobs"]
assert {j["name"]:j["conclusion"] for j in jobs}=={"site":"success","publish":"success"}
arts=api(f"actions/runs/{args.run}/artifacts")["artifacts"]
site,srec=verified_zip("doobr-rm16-site-evidence",arts)
dist,drec=verified_zip("doobr-rm16-qualified-public-dist",arts)
pub,prec=verified_zip("doobr-rm16-publication-evidence",arts)
assert site.read("commit.txt").decode().strip()==candidate
sums=checks(site,"SHA256SUMS")
assert set(n for n in site.namelist() if not n.endswith("/"))==set(sums)|{"SHA256SUMS"}
for n,d in sums.items():assert sha(site.read(n))==d,n
ds=checks(site,"dist-SHA256SUMS")
assert set(n for n in dist.namelist() if not n.endswith("/"))==set(ds)
for n,d in ds.items():assert sha(dist.read(n))==d,n
assert not any(n.startswith("private/") or n=="client.mjs" for n in ds)
result=json.loads(site.read("browser-results.json"))
assert len(result["results"])==24 and all(r["render"]==r["keyboard"]=="PASS" and r["axeViolations"]==0 for r in result["results"])
assert result["privateRoutesDenied"] and result["publicNavigation"] and result["externalRequests"]==result["scriptErrors"]==0
publication=json.loads(pub.read("rm16-publication.json"))
assert publication["candidate"]==candidate and publication["domain"]=="doobr.420integrated.org" and publication["privateRoutesDenied"] and publication["status"]=="PASS_INFORMATIONAL_ONLY"
old=json.loads(git("show",candidate+":docs/audit/doobr-rm15-evidence/final-freeze.json"))
for oldpin in old["pins"]:assert pin(oldpin["path"])==oldpin,oldpin["path"]
allpaths=git("ls-tree","-r","--name-only",candidate,"doobr/","web/doobr/","web/doobr-private/","mobile/doobr/","docs/doobr/").decode().splitlines()
paths=set(allpaths)|{x["path"] for x in old["pins"]}|{".github/workflows/doobr-rm16-site.yml","go.mod","go.sum"}
prior=git("ls-tree","-r","--name-only",candidate,"docs/audit/").decode().splitlines()
paths.update(n for n in prior if re.fullmatch(r"docs/audit/doobr-rm(?:0[2-9]|1[0-5])-evidence/manifest\.json",n) or re.fullmatch(r"docs/audit/DOOBR-RM(?:0[1-9]|1[0-5])-[A-Z-]+\.md",n))
# Exact tree for entire release plus scoped per-file hashes. Prior evidence directories remain retained by immutable candidate ancestry.
pins=[pin(n) for n in sorted(paths)]
freeze={"candidate":candidate,"candidateTree":git("rev-parse",candidate+"^{tree}").decode().strip(),"previousRM15Candidate":old["candidate"],"priorRM15PinsVerified":len(old["pins"]),"pins":pins,"operationalGate":"NO_GO","publicInformationalSite":publication,"regulated_operations_enabled":False,"genesis_transaction_activation":False,"historicalLevel3Certified":False}
f=root/"final-freeze.json";f.write_text(json.dumps(freeze,indent=2)+"\n")
manifest={"milestone":"DOOBR-RM16","status":"FINAL_QUALIFICATION_AND_PUBLICATION_PASS_ARCHIVED_PENDING_INDEPENDENT_READBACK_AND_MERGE","candidate":candidate,"run":args.run,"jobs":[{"id":j["id"],"name":j["name"],"conclusion":j["conclusion"]} for j in jobs],"archives":[srec,drec,prec],"siteInternalChecks":len(sums),"distInternalChecks":len(ds),"browserCombinations":len(result["results"]),"publication":publication,"finalFreeze":{"path":str(f),"pinCount":len(pins),"blob":blob(f.read_bytes()),"sha256":sha(f.read_bytes())},"priorRM15Pins":len(old["pins"]),"historicalEvidenceException":"RM01-E01 retained; historical R05.10 Level 3 not certified","operationalGate":"NO_GO"}
(root/"manifest.json").write_text(json.dumps(manifest,indent=2)+"\n")
print("RM16_ARCHIVE_PASS",len(pins),"pins;",len(sums)+len(ds),"internal checks;",len(result["results"]),"browser combinations")
