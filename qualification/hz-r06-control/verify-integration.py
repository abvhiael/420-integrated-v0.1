#!/usr/bin/env python3
"""Exact HZ-R06 retained local qualification scope; never attest live deployment."""
import base64, hashlib, json, os, subprocess

REPO = os.environ["REPOSITORY"]
BASE = os.environ["BASE"]
HEAD = os.environ["HEAD"]
ORIGINAL = "1eaac785f09dc68565433e7fd1edf8484bf86862"
QUALIFIED = "c2e22b24b42420850b6f5c29ed0053a35cc4ac77"
OLD_SOURCE = "6301089c150af8bfb193008b11957ac91f5552e7"
OLD_ARCHIVE = "a2f08d3715e53253e1b6ac9e4b80e9c0ebc8fef7"
ARCHIVE = "554f6e9242d915a14b83c68e3c2ed55e1a9c23a3"
EXPECTED = set([".github/workflows/420indexer.yml",".github/workflows/bg-backgammon-qualification.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-1-9.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/hz-r02-closeout-scope.yml",".github/workflows/hz-r02-resource-scope.yml",".github/workflows/hz-r06-service.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420hz-r01/acceptance-register.json","hz/service/Dockerfile","hz/service/README.md","hz/service/deployment.json","hz/service/package.json","hz/service/src/config.mjs","hz/service/src/host.mjs","hz/service/src/registry.mjs","hz/service/src/start.mjs","hz/service/test/host.test.mjs","hz/service/test/registry.test.mjs","qualification/hz-r06-control/verify-integration.py","scripts/qualification-policy/test_trigger_isolation.py","scripts/qualification-policy/verify-trigger-isolation.py"])
QUALIFIED_BLOBS = {".github/workflows/hz-r06-service.yml":"60b9c153372345994e588b96915403dbd26541f0","hz/service/Dockerfile":"3eed5408627a36c3ee13e9b801a0680fa05d8d73","hz/service/README.md":"15b49922bb10d66d44d147531bb53e94a3f1fd13","hz/service/deployment.json":"1ebc0fb4e047a4890c7047b58d1508a03dfece45","hz/service/package.json":"98fd935a3decde8000acff8879b9c2683cc2334e","hz/service/src/config.mjs":"8aabe6e4c710305c6327f4ff6a2a90bb4d57c67c","hz/service/src/host.mjs":"70955f98aac2f828660f66e255117061a0b02a2b","hz/service/src/registry.mjs":"50abd6ddee91510263d0ee2a2e91ae6154232ed7","hz/service/src/start.mjs":"ba6ce421db79a5a36d168d61de5ff4f913205367","hz/service/test/host.test.mjs":"52f10959771257637884b47e20afb7b8c1262b19","hz/service/test/registry.test.mjs":"d06325a17223e82433d28382e437c2aa15b3c1ce"}
def api(path):
    return json.loads(subprocess.check_output(["gh", "api", "repos/"+REPO+"/"+path]))
def compare(a,b):
    result=api("compare/"+a+"..."+b)
    assert len(result["files"]) < 300, "truncated comparison"
    return result
def read(path,ref):
    return base64.b64decode(api("contents/"+path+"?ref="+ref)["content"])
def verify_archive(source,archive,expected_files):
    root="qualification/"+source+"/"
    manifest=read(root+"SHA256SUMS",archive).decode().splitlines()
    items=dict((line.split()[1],line.split()[0]) for line in manifest)
    assert set(items)==set(expected_files)
    for name,digest in items.items():
        assert hashlib.sha256(read(root+name,archive)).hexdigest()==digest
    assert read(root+"source-sha.txt",archive).decode().strip()==source
    summary=json.loads(read(root+"summary.json",archive))
    assert summary["qualifiedSource"]==source
    return summary
def main():
    if BASE!=ORIGINAL:
        advanced=compare(ORIGINAL,BASE)
        assert advanced["merge_base_commit"]["sha"]==ORIGINAL
        assert not any(f["filename"] in EXPECTED or f["filename"].startswith(("hz/","contracts/","creative-indexer/","config/")) for f in advanced["files"])
    changed=compare(BASE,HEAD)
    assert changed["merge_base_commit"]["sha"] in (BASE,ORIGINAL)
    actual={f["filename"]:f for f in changed["files"]}
    assert set(actual)==EXPECTED, sorted(set(actual)^EXPECTED)
    assert all(f["status"] in ("added","modified") for f in actual.values())
    for path,sha in QUALIFIED_BLOBS.items():
        assert actual[path]["sha"]==sha, path
    old=verify_archive(OLD_SOURCE,OLD_ARCHIVE,["container.txt","host.txt","playback.txt","source-sha.txt","unsafe-start.txt"])
    new=verify_archive(QUALIFIED,ARCHIVE,["build.txt","container.txt","registry.txt","source-sha.txt","unsafe-start.txt"])
    assert old["hostPassed"]==3 and old["playbackPassed"]==2 and old["failed"]==0
    assert new["registryPassed"]==3 and new["failed"]==0 and new["retainedHostAndPlayback"]["passed"]==5
    reg=json.loads(read("docs/audit/420hz-r01/acceptance-register.json",HEAD))
    item=next(m for m in reg["milestones"] if m["id"]=="HZ-R06")
    assert item["status"]=="OPEN" and item["qualificationSha"] is None
    assert item["localQualification"]["registrySource"]==QUALIFIED and item["localQualification"]["registryArchive"]==ARCHIVE
    assert not reg["readiness"]["productionReady"] and not reg["readiness"]["testnetReady"]
    print("Verified exact HZ-R06 local source and 8 retained tests; live acceptance remains OPEN", HEAD)
    with open(os.environ["GITHUB_OUTPUT"],"a") as f:f.write("isolated=true\n")
if __name__=="__main__":main()
