"""Archive new MJ-9 gates and verify applicable immutable MJ-1..8 evidence."""
import hashlib, io, json, os, pathlib, subprocess, sys, zipfile
root=pathlib.Path(__file__).resolve().parent
base="a92f375ae908ca724516845f63be97cbf1cb05a2"
repo="abvhiael/420-integrated-v0.1"
manifest=root/"FINAL-ACCEPTANCE.json"
def git(*args): return subprocess.check_output(["git",*args],text=True).strip()
def sha(p): return hashlib.sha256(p.read_bytes()).hexdigest()
def load(p): return json.loads(pathlib.Path(p).read_text())
def blob(p): return git("hash-object","--",p)
def members(folder):
    checks={}
    for line in (folder/"SHA256SUMS").read_text().splitlines():
        h,p=line.split(maxsplit=1);p=p.removeprefix("./")
        assert pathlib.Path(p).name==p and p not in checks and p!="SHA256SUMS"
        assert sha(folder/p)==h,p
        checks[p]=h
    assert set(checks)=={p.name for p in folder.iterdir()}-{"SHA256SUMS"}
    return checks
def tree_pins(ref,paths):
    pins={}
    for row in git("ls-tree","-r",ref,"--",*paths).splitlines():
        meta,p=row.split("\t",1);mode,kind,oid=meta.split()
        assert kind=="blob"
        pins[p]=oid
    return pins
prior_paths=["qualification/mj1","qualification/mj2","qualification/mj3"]+["qualification/mj3-"+str(i) for i in range(1,10)]+["qualification/mj"+str(i) for i in range(4,9)]
source_paths=["bong-goggles/web/core","bong-goggles/web/assets/games/mahjong","bong-goggles/web/scripts/mahjong-art-publish.mjs","bong-goggles/web/scripts/build.mjs","bong-goggles/web/scripts/qualify-mj39-evidence.mjs","bong-goggles/web/test/mahjong-mj9-security.test.js","bong-goggles/web/package.json","bong-goggles/web/package-lock.json","bong-goggles/web/_headers","bong-goggles/web/app.js","services/bong-goggles-account-social","cmd/bong-goggles-social","deployments/bong-goggles-mahjong","docs/games/classics/mahjong/hong-kong-mahjong-bonggoggles-v1.json","go.mod","go.sum",".github/workflows/mj9-security.yml","qualification/mj9/verify.py"]
def retained():
    pins=tree_pins(base,prior_paths)
    assert len(pins)>100
    for p,h in pins.items(): assert blob(p)==h,p
    fixture=load("qualification/mj3-9/FIXTURE-MANIFEST.json")
    for p,h in fixture["dependencies"].items(): assert blob(p)==h,p
    parity=load("qualification/mj3-9/PARITY.json")
    assert parity["status"]=="PASS" and parity["canonicalStates"]==2718 and parity["verifiedCommands"]==8802
    freeze=load("qualification/mj3-1/FINAL-FREEZE.json")
    assert freeze["rulesetId"]=="hong-kong-mahjong-bonggoggles-v1" and freeze["revision"]=="1.0.0"
    assert blob("docs/games/classics/mahjong/hong-kong-mahjong-bonggoggles-v1.json")=="d93a159a74e08ced2f2595b3838f1f449df022a3"
    # Earlier archive verification remains independently reproducible.
    for i in (6,7,8):
        q=pathlib.Path("qualification/mj"+str(i));m=load(q/"FINAL-ACCEPTANCE.json")
        assert m["status"]=="CLOSED_REPOSITORY_QUALIFIED"
        if i==6:
            for a in m["artifacts"]:
                p=q/a["path"];assert p.stat().st_size==a["bytes"] and sha(p)==a["sha256"]
                with zipfile.ZipFile(p) as z:
                    assert z.testzip() is None
                    for name,h in a["internal_checksums"].items(): assert hashlib.sha256(z.read(name)).hexdigest()==h
                    if a["name"]=="postgres":
                        log=z.read("postgres.log").decode()
                        assert all(x in log for x in ("MJ6 COLD RECOVERY PASS","MJ6 SETTLEMENT PASS","MJ6 GRANTS PASS"))
        if i==8:
            total=0
            for a in m["artifacts"]:
                folder=q/"evidence"/a["label"];assert sha(folder/"SHA256SUMS")==a["manifest_sha256"]
                checked=members(folder);assert len(checked)==a["checks"];total+=len(checked)
            assert total==m["internal_checksums"]==45
            assert load(q/"evidence/final/CONSOLE.json")["status"]=="PASS"
    # Only current security corrections are allowed to supersede MJ-8 source.
    assert set(git("diff","--name-only",base,"--","bong-goggles/web/core","services/bong-goggles-account-social","go.mod","go.sum").splitlines())<={
        "bong-goggles/web/core/mahjong-network.js","services/bong-goggles-account-social/mahjong_matches.go","services/bong-goggles-account-social/classic_rooms_actions.go","services/bong-goggles-account-social/mj9_security_integration_test.go"}
    return pins
def verify(m):
    assert m["status"] in ("QUALIFIED_ARCHIVED_PENDING_MERGE","CLOSED_REPOSITORY_QUALIFIED")
    assert m["retained_evidence_pins"]==retained()
    for p,h in m["source_pins"].items(): assert blob(p)==h,p
    total=0
    for a in m["artifacts"]:
        folder=root/"evidence"/a["label"]
        assert sha(folder/"SHA256SUMS")==a["manifest_sha256"]
        checks=members(folder);assert len(checks)==a["checks"] and (folder/"head.txt").read_text().strip()==m["candidate"]
        total+=len(checks)
    assert total==m["internal_checksums"] and len(m["artifacts"])==2
    security=root/"evidence/security";release=root/"evidence/release"
    s=(security/"postgres.log").read_text()
    for marker in ("MJ9 SECURITY PASS","MJ9 CONCURRENCY PASS","MJ9 RECOVERY PASS","MJ9 CLAIM RACE PASS mahjong-priority","MJ9 CLAIM RACE PASS pung-beats-chow","MJ9 CLAIM RACE PASS exposed-kong"):
        assert marker in s,marker
    assert "--- FAIL:" not in s
    assert "# fail 0" in (release/"frontend.log").read_text()
    assert load(release/"npm-audit.json")["metadata"]["vulnerabilities"]["total"]==0
    assert "MJ9 GO VULNERABILITY SCAN PASS" in (release/"govuln.log").read_text()
    assert "MJ9 PRODUCTION BUILD PASS" in (release/"build.log").read_text()
    art=load(release/"ARTWORK.json");assert art["count"]==218 and len(art["records"])==218
    print("MJ9 VERIFIED",total,"new member checksums;",len(m["retained_evidence_pins"]),"retained evidence blobs;",len(m["source_pins"]),"source pins")
def prepare():
    candidate=os.environ["GITHUB_SHA"];assert git("rev-parse","HEAD")==candidate
    prior=retained();artifacts=[]
    for label in ("security","release"):
        folder=root/"evidence"/label;meta=load(pathlib.Path(os.environ["RUNNER_TEMP"])/("mj9-"+label+".json"))
        p=pathlib.Path(os.environ["RUNNER_TEMP"])/("mj9-"+label+".zip")
        assert meta["workflow_run"]["id"]==int(os.environ["GITHUB_RUN_ID"]) and meta["workflow_run"]["head_sha"]==candidate
        assert p.stat().st_size==meta["size_in_bytes"] and sha(p)==meta["digest"].removeprefix("sha256:")
        with zipfile.ZipFile(p) as z:
            assert z.testzip() is None and len(set(z.namelist()))==len(z.namelist())
            assert set(z.namelist())=={x.name for x in folder.iterdir()}
            for n in z.namelist(): assert z.read(n)==(folder/n).read_bytes(),n
        artifacts.append(dict(label=label,artifact_id=meta["id"],run=meta["workflow_run"]["id"],sha256=sha(p),bytes=p.stat().st_size,manifest_sha256=sha(folder/"SHA256SUMS"),checks=len(members(folder))))
    m=dict(status="QUALIFIED_ARCHIVED_PENDING_MERGE",base=base,candidate=candidate,ruleset="hong-kong-mahjong-bonggoggles-v1",ruleset_revision="1.0.0",ruleset_blob="d93a159a74e08ced2f2595b3838f1f449df022a3",artifacts=artifacts,internal_checksums=sum(a["checks"] for a in artifacts),retained_evidence_pins=prior,source_pins=tree_pins(candidate,source_paths),archive_run=int(os.environ["GITHUB_RUN_ID"]),production_activation=False)
    verify(m);manifest.write_text(json.dumps(m,indent=2)+"\n")
def close():
    m=load(manifest);verify(m);assert m["status"]=="QUALIFIED_ARCHIVED_PENDING_MERGE"
    m["status"]="CLOSED_REPOSITORY_QUALIFIED";m["archive_readback_commit"]=os.environ["MJ9_ARCHIVE_HEAD"]
    manifest.write_text(json.dumps(m,indent=2)+"\n")
    doc=pathlib.Path("docs/games/classics/MJ-9-SECURITY.md");s=doc.read_text()
    s=s.replace("**OPEN — final repository qualification pending.**","**CLOSED — repository-qualified and permanently archived.**").replace("| Pending |","| PASS |")
    s+="\n## Final acceptance\n\nQualified candidate `"+m["candidate"]+"`. New authenticated security, PostgreSQL concurrency/recovery, frontend security regressions, dependency audits, production build and publication checks passed. Unchanged MJ-3 engine parity (2,718 canonical states, 8,802 commands), special hands, settlement and prior MJ-6 through MJ-8 recovery/browser evidence retained. The isolated owner-only fixture setup is not a production client state path. Permanent [evidence](../../../qualification/mj9/) includes original artifact members, "+str(m["internal_checksums"])+" new checksums and "+str(len(m["retained_evidence_pins"]))+" retained evidence pins. Independently verified on repository readback. Production activation remains MJ-10.\n"
    doc.write_text(s)
    road=pathlib.Path("docs/BONG-GOGGLES-CLASSICS-ROADMAP.md");s=road.read_text();old="| BC-14 / MJ-9 | OPEN — security, concurrency and repository qualification | [Register](games/classics/MJ-9-SECURITY.md) | — | Focused qualification pending; previously accepted evidence retained where applicable |"
    assert s.count(old)==1
    road.write_text(s.replace(old,"| BC-14 / MJ-9 | CLOSED — repository-qualified | [Register](games/classics/MJ-9-SECURITY.md) | [Evidence](../qualification/mj9/) | Authenticated security, concurrency, recovery, frontend regression, dependency audits, build, publication and independent archival PASS; retained engine parity; production MJ-10 separately gated |"))
if sys.argv[1:]==["prepare"]: prepare()
elif sys.argv[1:]==["verify"]: verify(load(manifest))
elif sys.argv[1:]==["retained"]:
    pins=retained();print("MJ9 RETAINED PASS",len(pins),"prior evidence blobs")
elif sys.argv[1:]==["close"]: close()
else: raise SystemExit("prepare, verify, retained or close required")
