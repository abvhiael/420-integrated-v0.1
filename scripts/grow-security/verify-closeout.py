#!/usr/bin/env python3
"""Verify GROW-R14 exact-source integration without repeating security suites."""
import hashlib
import json
import os
import re
import subprocess

BASELINE="c8c97df5186a29b7fb81ee182ad9d977a36a130f"
ORIGINAL="e918b2a1931c8353ec26494be1f209b96c8e8068"
QUALIFIED="1b652762a823ab21cadee5c5125a03ec7044b9f9"
BRANCH="implementation/grow-r14-security-supply"
WORKFLOW=".github/workflows/420grow-r14-security.yml"
SHARED=".github/workflows/420grow-r10-closeout-scope.yml"
OWNERS=[".github/workflows/"+n+".yml" for n in ("420grow-fast","420grow-v2-fast","auth-13-ecosystem","docs-qualify","resource-protocol-audit","resource-8a8-capacity-manifest","420indexer","explorer-exp-2-1")]
DOCS={"docs/audit/"+n for n in ("420GROW-ACCEPTANCE-REGISTER.json","420GROW-PRE-TESTNET-ROADMAP.md","420GROW-PRE-TESTNET-AUDIT.md","420GROW-V2-ROADMAP.md","420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md","420GROW-R14-SECURITY-SUPPLY-CHAIN.md")}
SOURCE={WORKFLOW,"grow/dashboard/action_json.go","grow/dashboard/actions.go","grow/dashboard/private_server.go","grow/dashboard/scaled_export.go","grow/dashboard/security_r14_integration_test.go","grow/dashboard/security_r14_test.go","grow/harvest/report.go","grow/harvest/security_r14_test.go","grow/inventory/security_r14_test.go","grow/inventory/service.go","grow/security/csv.go","grow/security/csv_r14_test.go","grow/web/package-lock.json","scripts/grow-security/release-sbom.py"}
EXPECTED=SOURCE|DOCS|set(OWNERS)|{SHARED,"scripts/grow-security/verify-closeout.py"}
ARCHIVES=[
    (ORIGINAL,"65c5f808b3c894c0ac7671725bad74f396c7e23f",52153309966,{"backend":"failure","supply":"success"},{"backend":12,"supply":23}),
    (QUALIFIED,"d705f925055e21e34e4e7d2f466e9ff9ce1c7f7d",52155210278,{"backend":"success"},{"backend":6}),
]
def require(ok,why):
    if not ok:
        raise ValueError(why)
def raw(*args):
    return subprocess.check_output(["git",*args])
def git(*args):
    return raw(*args).decode().strip()
def read(ref,path):
    return raw("show",ref+":"+path)
def changes(a,b):
    return {p.decode() for p in raw("diff","--no-renames","--name-only","-z",a,b).split(b"\0") if p}
def digest(data):
    return hashlib.sha256(data).hexdigest()
def verify(ref,root,count):
    rows=read(ref,root+"/SHA256SUMS").decode().splitlines()
    require(len(rows)==count,"manifest count "+root)
    seen=set()
    for row in rows:
        checksum,name=row.split("  ",1)
        name=name.removeprefix("./")
        require(re.fullmatch(r"[a-f0-9]{64}",checksum) and re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)?",name) and ".." not in name.split("/") and name not in seen,"invalid manifest")
        seen.add(name)
        require(digest(read(ref,root+"/"+name))==checksum,"checksum "+name)
    return count
def artifact(i,job,name):
    source,archive,*_=ARCHIVES[i]
    return read(archive,"qualification/"+source+"/grow-r14-security/"+job+"/"+name)
def main():
    head,base=os.environ["HEAD"],os.environ["BASE"]
    require(head==git("rev-parse","HEAD") and git("merge-base",head,base)==BASELINE,"head/base")
    require(changes(BASELINE,QUALIFIED)==SOURCE and changes(BASELINE,ORIGINAL)==SOURCE,"qualified source inventory")
    require(changes(BASELINE,head)==EXPECTED and len(EXPECTED)==31,"integration inventory")
    require(changes(ORIGINAL,QUALIFIED)=={WORKFLOW,"grow/inventory/security_r14_test.go"},"corrective delta")
    path="grow/inventory/security_r14_test.go"
    old=read(ORIGINAL,path)
    require(old.count(b"\t\tlot: Lot{")==1 and old.replace(b"\t\tlot: Lot{",b"\t\tlot:     Lot{",1)==read(QUALIFIED,path),"non-format source delta")
    for p in SOURCE:
        require(read(head,p)==read(QUALIFIED,p),"qualified source changed "+p)
    concurrent=changes(BASELINE,base)
    require(not concurrent & EXPECTED,"concurrent overlap")
    count=0
    for p in OWNERS:
        before=read(BASELINE,p).decode()
        line=re.search(r"  grow-r10-scope:\n(    if: [^\n]+)",before)[1]
        require(line.endswith(")"),"gate layout")
        wanted=before.replace(line,line[:-1]+" || github.head_ref == '"+BRANCH+"')",1)
        require(read(head,p).decode()==wanted and read(base,p)==read(BASELINE,p),"scheduler drift "+p)
        count+=sum(bool(re.fullmatch(r"  [\w-]+:",l)) for l in before.split("jobs:\n",1)[1].splitlines())-1
    require(count==139,"existing job topology")
    before=read(BASELINE,SHARED).decode()
    wanted=before.replace("            /scripts/grow-ecosystem/","            /scripts/grow-ecosystem/\n            /scripts/grow-security/").replace("            implementation/grow-r13-ecosystem-privacy) python3 scripts/grow-ecosystem/verify-closeout.py ;;","            implementation/grow-r13-ecosystem-privacy) python3 scripts/grow-ecosystem/verify-closeout.py ;;\n            implementation/grow-r14-security-supply) python3 scripts/grow-security/verify-closeout.py ;;")
    require(read(head,SHARED).decode()==wanted and read(base,SHARED)==read(BASELINE,SHARED),"shared scheduler")
    reg=json.loads(read(head,"docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R14")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED and q["external_features"]=="DEFERRED_FAIL_CLOSED","register")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    total=0
    for source,archive,run,results,counts in ARCHIVES:
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
        root="qualification/"+source+"/grow-r14-security"
        require(json.loads(read(archive,root+"/RESULTS.json"))==results,"archive result")
        total+=verify(archive,root,1+len(counts))
        for job,n in counts.items():
            total+=verify(archive,root+"/"+job,n)
            for name,value in (("SOURCE",source),("RUN-ID",str(run)),("TREE",git("rev-parse",source+"^{tree}"))):
                require(read(archive,root+"/"+job+"/"+name).decode().strip()==value,"archive identity "+name)
    require(total==46 and q["evidence"]["manifest_entries_verified"]==total,"manifest total")
    dirs=artifact(0,"supply","dependency-directories.txt").decode().splitlines()
    require(len(dirs)>0 and len(dirs)==len(set(dirs)),"dependency inventory")
    inputs=["grow","go.mod","go.sum","scripts/grow-security","scripts/grow-v2-migrate.py",WORKFLOW,*dirs]
    require(artifact(0,"supply","source-blobs.txt")==raw("ls-tree","-r",ORIGINAL,"--",*inputs),"supply source identity")
    backend_inputs="grow scripts/grow-admin scripts/grow-v2-migrate.py scripts/grow-identity go.mod go.sum services/420id/app-gateway services/420id/internal/browserorigin".split()
    for i,source in enumerate((ORIGINAL,QUALIFIED)):
        require(artifact(i,"backend","source-blobs.txt")==raw("ls-tree","-r",source,"--",*backend_inputs),"backend source identity")
    prefixes=set(dirs)|{"grow","scripts/grow-admin","scripts/grow-identity","scripts/grow-security","docs/audit"}
    require(not any(p in ("go.mod","go.sum","scripts/grow-v2-migrate.py") or any(p==d or p.startswith(d+"/") for d in prefixes) for p in concurrent),"concurrent dependency drift")
    events=[]
    for name in ("adversarial.jsonl","postgres.jsonl"):
        events.extend(json.loads(line) for line in artifact(0,"backend",name).decode().splitlines())
    require(sum(e.get("Action")=="pass" for e in events)==56 and not any(e.get("Action")=="fail" for e in events),"retained adversarial results")
    require(any(e.get("Test")=="TestR14RealPostgresInjectionAndExport" and e.get("Action")=="pass" for e in events),"real PostgreSQL result")
    require(artifact(0,"backend","vet.log")==b"" and artifact(1,"backend","format.log")==b"","vet/format")
    require(b"No vulnerabilities found." in artifact(0,"supply","govuln.log"),"Go vulnerability scan")
    require(json.loads(artifact(0,"supply","secrets.json"))==[],"secret scan")
    npm=json.loads(artifact(0,"supply","npm-audit.json"))
    require(npm["vulnerabilities"]=={} and all(x==0 for x in npm["metadata"]["vulnerabilities"].values()),"npm vulnerability scan")
    build=artifact(0,"supply","first-build.sha256")
    require(build==artifact(0,"supply","second-build.sha256") and len(build.splitlines())==14 and artifact(0,"supply","reproducibility.txt").strip()==b"PASS","reproducibility")
    bom=json.loads(artifact(0,"supply","SBOM.cdx.json"))
    require(bom["bomFormat"]=="CycloneDX" and bom["specVersion"]=="1.5" and len(bom["components"])==17,"SBOM")
    hashes={line.split("  ",1)[0] for line in build.decode().splitlines()}
    component_hashes={h["content"] for c in bom["components"] for h in c.get("hashes",[]) if h["alg"]=="SHA-256"}
    require(component_hashes==hashes,"SBOM artifact binding")
    require(artifact(0,"supply","module-integrity.txt").strip()==b"all modules verified","module integrity")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"manifest_entries_verified":total,"passing_test_results":56,"go_vulnerabilities":0,"npm_vulnerabilities":0,"secrets":0,"reproducible_artifacts":14,"sbom_components":17,"unchanged_existing_jobs":count,"exact_paths":sorted(EXPECTED),"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f:
        f.write("isolated=true\n")
if __name__=="__main__":
    main()
