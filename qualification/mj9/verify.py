"""Archive new MJ-9 gates and verify applicable immutable MJ-1..8 evidence."""
import hashlib, io, json, os, pathlib, subprocess, sys, zipfile
root=pathlib.Path(__file__).resolve().parent
base="a92f375ae908ca724516845f63be97cbf1cb05a2"
repo="abvhiael/420-integrated-v0.1"
reconciled="12b5e88b0d83c4c26d2d248cecfd998352d09176"
prior_head="e048e9715d7ecf959a2713680a78a3a335d75426"
prior=[
 dict(label="security",artifact_id=17617557943,run=51225446541,head=prior_head,bytes=1364,sha256="422368b4585fbe017a42ee861412c106f7c47c642b586127dbb243c3a3f2c93d",manifest_sha256="a1e1f0c85ca4fe3e066c39f65b7b26a1867907f6193d2ee67f100bb645c58640",checks=3),
 dict(label="release",artifact_id=17618651454,run=51225446541,head=prior_head,bytes=88059,sha256="763810518fdddda18826c6646cfca526736926db4fbd87ea280d3c6f98ede1ff",manifest_sha256="e2bcf6db48702fd9c3efd035cdc0d53b98621b3a00c641d873aea1e69f18c1d3",checks=10),
]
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
    assert set(git("diff","--name-only",reconciled,"--","bong-goggles/web/core","services/bong-goggles-account-social","go.mod","go.sum").splitlines())<={
        "bong-goggles/web/core/mahjong-network.js","services/bong-goggles-account-social/mahjong_matches.go","services/bong-goggles-account-social/classic_rooms_actions.go","services/bong-goggles-account-social/mj9_security_integration_test.go","services/bong-goggles-account-social/mj9_independent_gameplay_integration_test.go"}
    return pins
def verify(m):
    assert m["status"] in ("QUALIFIED_ARCHIVED_PENDING_MERGE","CLOSED_REPOSITORY_QUALIFIED")
    assert m["retained_evidence_pins"]==retained()
    for p,h in m["source_pins"].items(): assert blob(p)==h,p
    assert m["artifacts"][:2]==prior and m["reconciled_main"]==reconciled
    total=0
    for a in m["artifacts"]:
        folder=root/"evidence"/a["label"]
        assert sha(folder/"SHA256SUMS")==a["manifest_sha256"]
        checks=members(folder);assert len(checks)==a["checks"] and (folder/"head.txt").read_text().strip()==a["head"]
        total+=len(checks)
    assert total==m["internal_checksums"] and len(m["artifacts"])==3 and m["artifacts"][-1]["head"]==m["candidate"]
    security=root/"evidence/security";release=root/"evidence/release"
    s=(security/"postgres.log").read_text()
    for marker in ("MJ9 SECURITY PASS","MJ9 CONCURRENCY PASS","MJ9 RECOVERY PASS","MJ9 CLAIM RACE PASS mahjong-priority","MJ9 CLAIM RACE PASS pung-beats-chow","MJ9 CLAIM RACE PASS exposed-kong"):
        assert marker in s,marker
    assert "--- FAIL:" not in s
    assert "# fail 0" in (release/"frontend.log").read_text()
    assert load(release/"npm-audit.json")["metadata"]["vulnerabilities"]["total"]==0
    assert all(x in (release/"govuln.log").read_text() for x in ("GO-2026-7052","GO-2026-7051","GO-2026-7049","go1.26.12"))
    final=root/"evidence/go-concurrency"
    assert "go1.26.12" in (final/"toolchain.txt").read_text()
    assert "MJ9 GO VULNERABILITY SCAN PASS" in (final/"govuln.log").read_text()
    assert "MJ9 PATCHED SERVICE BUILD PASS" in (final/"build.log").read_text()
    assert "MJ9 INDEPENDENT GAMEPLAY PASS matches=4 actions=96" in (final/"postgres.log").read_text()
    assert "--- FAIL:" not in (final/"postgres.log").read_text()
    assert "MJ9 PRODUCTION BUILD PASS" in (release/"build.log").read_text()
    art=load(release/"ARTWORK.json");assert art["count"]==218 and len(art["records"])==218
    print("MJ9 VERIFIED",total,"new member checksums;",len(m["retained_evidence_pins"]),"retained evidence blobs;",len(m["source_pins"]),"source pins")
def prepare():
    candidate=os.environ["GITHUB_SHA"];assert git("rev-parse","HEAD")==candidate
    retained_pins=retained();artifacts=list(prior)
    for label in ("go-concurrency",):
        folder=root/"evidence"/label;meta=load(pathlib.Path(os.environ["RUNNER_TEMP"])/("mj9-"+label+".json"))
        p=pathlib.Path(os.environ["RUNNER_TEMP"])/("mj9-"+label+".zip")
        assert meta["workflow_run"]["id"]==int(os.environ["GITHUB_RUN_ID"]) and meta["workflow_run"]["head_sha"]==candidate
        assert p.stat().st_size==meta["size_in_bytes"] and sha(p)==meta["digest"].removeprefix("sha256:")
        with zipfile.ZipFile(p) as z:
            assert z.testzip() is None and len(set(z.namelist()))==len(z.namelist())
            assert set(z.namelist())=={x.name for x in folder.iterdir()}
            for n in z.namelist(): assert z.read(n)==(folder/n).read_bytes(),n
        artifacts.append(dict(label=label,artifact_id=meta["id"],run=meta["workflow_run"]["id"],head=candidate,sha256=sha(p),bytes=p.stat().st_size,manifest_sha256=sha(folder/"SHA256SUMS"),checks=len(members(folder))))
    m=dict(status="QUALIFIED_ARCHIVED_PENDING_MERGE",base=base,candidate=candidate,ruleset="hong-kong-mahjong-bonggoggles-v1",ruleset_revision="1.0.0",ruleset_blob="d93a159a74e08ced2f2595b3838f1f449df022a3",artifacts=artifacts,internal_checksums=sum(a["checks"] for a in artifacts),reconciled_main=reconciled,retained_evidence_pins=retained_pins,source_pins=tree_pins(candidate,source_paths),archive_run=int(os.environ["GITHUB_RUN_ID"]),production_activation=False)
    verify(m);manifest.write_text(json.dumps(m,indent=2)+"\n")
def close():
    m=load(manifest);verify(m);assert m["status"]=="QUALIFIED_ARCHIVED_PENDING_MERGE"
    m["status"]="CLOSED_REPOSITORY_QUALIFIED";m["archive_readback_commit"]=os.environ["MJ9_ARCHIVE_HEAD"]
    manifest.write_text(json.dumps(m,indent=2)+"\n")
    doc=pathlib.Path("docs/games/classics/MJ-9-SECURITY.md");s=doc.read_text()
    s=s.replace("**OPEN — final repository qualification pending.**","**CLOSED — repository-qualified and permanently archived.**").replace("| Pending |","| PASS |")
    s+="\n## Final acceptance\n\nQualified candidate `"+m["candidate"]+"`. Retained authenticated security, PostgreSQL claim concurrency/recovery, frontend security regressions, frontend audit, production frontend build and artwork checks passed on the previous candidate. Reconciled main (ecosystem-share additions and migration 023) and qualified 96 independent authenticated actions across four simultaneous PostgreSQL matches with per-transition reference-engine comparison. Go 1.26.12 was pinned and the affected service build and vulnerability scan passed on the reconciled candidate. Prior security and frontend evidence applies to unchanged Mahjong-specific source; unrelated ecosystem frontend changes were not requalified by MJ-9. Unchanged MJ-3 engine parity (2,718 canonical states, 8,802 commands), special hands, settlement and prior MJ-6 through MJ-8 recovery/browser evidence retained. The isolated owner-only fixture setup is not a production client state path. Permanent [evidence](../../../qualification/mj9/) includes all three original artifact member sets, "+str(m["internal_checksums"])+" new checksums and "+str(len(m["retained_evidence_pins"]))+" retained evidence pins. Independently verified on repository readback. Production activation remains MJ-10.\n"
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
