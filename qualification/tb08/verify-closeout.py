"""TB-08 exact-source PR gate. Retain qualified tests; exclude unrelated jobs."""
import hashlib, io, json, os, subprocess, zipfile, re
import yaml

BASELINE = "19a294e38c4311064e8784875ae14e65e5a12805"
ANCHOR = "8acb04f1e48e62bb697e6470d1a456817dfc73f5"
QUALIFIED = "c62a4d9d46a8b30e4eb94e5626b890b20afc1c82"
ARCHIVED = "fd3938784ebc97b5403c69dc738ef82845c74406"
ORIGINAL = "9b83acff27a86cd2ae5c1d8ebac35a46a8c4f601"
VERIFIER = "qualification/tb08/verify-closeout.py"
ROOT = "qualification/tb08/"
SCOPE = ".github/workflows/tb08-closeout-scope.yml"
DOCS = ".github/workflows/docs-qualify.yml"
GUARD = "github.head_ref != 'implementation/tb-08-social' && github.ref != 'refs/heads/implementation/tb-08-social'"

def git(*args):
    return subprocess.check_output(["git", *args])
def read(ref,p):
    return git("show",ref+":"+p)
def blob(ref,p):
    return git("rev-parse",ref+":"+p).decode().strip()
def changes(a,b):
    return {os.fsdecode(x) for x in git("diff","--no-renames","--name-only","-z",a,b).split(b"\0") if x}
def ancestor(a,b):
    git("merge-base","--is-ancestor",a,b)
def sha(b):
    return hashlib.sha256(b).hexdigest()
def expression(value):
    value=value.strip()
    if value.startswith("${{") and value.endswith("}}"):
        value=value[3:-2].strip()
    return " ".join(value.split())

def verify():
    base,head=os.environ["BASE"],os.environ["HEAD"]
    assert os.environ["EVENT"]=="pull_request" and os.environ["HEAD_REF"]=="implementation/tb-08-social"
    assert git("rev-parse","HEAD").decode().strip()==head
    for ref in (BASELINE,ANCHOR,ARCHIVED,QUALIFIED,ORIGINAL):
        ancestor(ref,head)
    ancestor(BASELINE,base)
    mb=git("merge-base",base,head).decode().strip()
    expected=changes(BASELINE,ANCHOR)-{VERIFIER}
    assert len(expected)==90 and changes(mb,head)==expected|{VERIFIER}
    advanced=changes(BASELINE,base)
    assert not advanced&(expected|{VERIFIER}),advanced&expected
    assert all(p.startswith(("bong-goggles/web/assets/games/a-buds-life/","docs/games/a-buds-life/","qualification/abl-gfx03/","hz/service/","hz/playback/","docs/audit/420hz-r01/","docs/audit/420HZ-TESTNET-DEFERRED-INTEGRATION-ROADMAP.md")) for p in advanced),advanced
    for p in expected:
        assert blob(head,p)==blob(ANCHOR,p),p
    git("diff","--exit-code",QUALIFIED,head,"--","packages/tarabish","bong-goggles/web","services/bong-goggles-account-social","cmd/bong-goggles-social","go.mod","go.sum")
    git("diff","--exit-code",ORIGINAL,head,"--","packages/tarabish","bong-goggles/web","cmd/bong-goggles-social")
    git("diff","--exit-code",ORIGINAL,head,"--","services/bong-goggles-account-social",":(exclude)services/bong-goggles-account-social/store.go")
    assert b'"migrations/031_tarabish_timing.sql","migrations/032_tarabish_social.sql"' in read(head,"services/bong-goggles-account-social/store.go")
    inventory=json.loads(read(head,ROOT+"final/PR-SCOPE-INVENTORY.json"))
    assert inventory["totalScannedPRWorkflows"]==614
    paths=set(inventory["matched"])-{DOCS}
    dispatcher=".github/workflows/hz-r02-resource-scope.yml"
    resource={".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml"}
    assert len(paths)==54 and paths=={p for p in expected if p.startswith(".github/workflows/")}-{SCOPE,dispatcher}
    old_dispatch=read(BASELINE,dispatcher).decode()
    expected_dispatch=old_dispatch.replace("            /qualification/tb07/","            /qualification/tb07/\n            /qualification/tb08/").replace("            implementation/tb-07-multiplayer) python3 qualification/tb07/verify-closeout.py ;;","            implementation/tb-07-multiplayer) python3 qualification/tb07/verify-closeout.py ;;\n            implementation/tb-08-social) python3 qualification/tb08/verify-closeout.py ;;")
    assert read(head,dispatcher).decode()==expected_dispatch
    count=0
    for p in paths:
        if p in resource:
            old_resource=read(BASELINE,p).decode()
            needle="github.head_ref == 'implementation/tb-07-multiplayer'"
            assert read(head,p).decode()==old_resource.replace(needle,needle+" || github.head_ref == 'implementation/tb-08-social'",1),p
            continue
        old=yaml.load(read(BASELINE,p),Loader=yaml.BaseLoader)
        new=yaml.load(read(head,p),Loader=yaml.BaseLoader)
        assert set(old["jobs"])==set(new["jobs"])==set(inventory["matched"][p]["jobs"]),p
        for name,job in new["jobs"].items():
            prior=old["jobs"][name]
            prior_expr=expression(prior.get("if","success()"))
            expected_if=f"({GUARD}) && ({prior_expr})" if "if" in prior else f"({GUARD}) && success()"
            assert expression(job["if"])==expected_if,(p,name)
            if "if" in prior:job["if"]=prior["if"]
            else:job.pop("if")
            count+=1
        assert old==new,p
    assert count==220
    receipt=json.loads(read(head,ROOT+"final/RECEIPT.json"))
    assert receipt["status"]=="QUALIFIED_INTEGRATION_PENDING" and receipt["productionActivated"] is False
    assert receipt["commands"]==190 and receipt["settledHands"]==4
    specs={
        "original/social.zip":(18032927554,52254321303,ORIGINAL,"f4375f99a41e5206308435d93f284c307349a4a050af819bc3b2a078b3b1acdc",3),
        "original/browser.zip":(18033621184,52254321303,ORIGINAL,"4c976a0cfe317115443ca386ef5840c3874070968ff01f12257ea963fb9cb750",3),
        "final/social.zip":(18066993142,52336862871,QUALIFIED,"e545daebaeeaa529dddc2fe2c5d39b69894072a94595527f19393d34d7ada636",3),
        "final/browser.zip":(18068860060,52336862871,QUALIFIED,"0b9fd125abca5092821f5fa561428a335403d752895a46464e0098093906d882",4)}
    assert len(receipt["artifacts"])==4
    for record in receipt["artifacts"]:
        p=record["path"];name=p.removeprefix(ROOT)
        artifact,run,source,digest,n=specs.pop(name)
        assert (record["artifact"],record["run"],record["source"],record["sha256"])==(artifact,run,source,digest)
        raw=read(head,p)
        assert sha(raw)==digest and len(raw)==record["bytes"]
        assert blob(head,p)==blob(ARCHIVED,p)==record["gitBlob"]
        with zipfile.ZipFile(io.BytesIO(raw)) as z:
            assert z.testzip() is None and z.read("SOURCE").decode().strip()==source
            members={}
            for line in z.read("SHA256SUMS").decode().splitlines():
                h,k=line.split(maxsplit=1);k=k.removeprefix("./")
                assert k not in members and sha(z.read(k))==h
                members[k]=h
            assert len(members)==n and members==record["members"] and set(members)==set(z.namelist())-{"SHA256SUMS"}
            if name=="original/social.zip":assert "--- PASS: TestTB08SettledStatistics" in z.read("social.log").decode()
            if name=="original/browser.zip":assert "TB08 PUBLICATION PASS" in z.read("publication.log").decode()
            if name=="final/social.zip":
                log=z.read("social.log").decode()
                for marker in ("TB08 SOCIAL PASS commands=190 settledHands=4","--- PASS: TestTB08SocialHistoryModeration","--- PASS: TestTB08ModerationGrants"):assert marker in log
            if name=="final/browser.zip":assert "TB08 BROWSER PASS" in z.read("browser.log").decode()
    assert not specs
    print("TB08 PASS: 91 exact integration paths; 52 workflows with 220 excluded jobs; 2 Resource workflows scoped through existing dispatcher; 4 ZIP digests and 13 checksums; all functional qualifications retained.")
if __name__=="__main__":
    verify()
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"],"a") as f:
            f.write("isolated=true\n")
