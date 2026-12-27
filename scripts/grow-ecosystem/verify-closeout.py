#!/usr/bin/env python3
"""GROW-R13 exact-source integration verification, without application retests."""
import hashlib,json,os,re,subprocess

BASELINE="7f1733b30f968098cba011a0940b5c688fe1f464"
ORIGINAL="86972416ed551a0744de4abde623d32a5088fb20"
QUALIFIED="404929b53edeac41d880d70d39c292255b4c4dc1"
BRANCH="implementation/grow-r13-ecosystem-privacy"
WORKFLOW=".github/workflows/420grow-r13-ecosystem.yml"
SHARED=".github/workflows/420grow-r10-closeout-scope.yml"
OWNERS=[".github/workflows/"+n+".yml" for n in ("420grow-fast","420grow-v2-fast","auth-13-ecosystem","docs-qualify","resource-protocol-audit","resource-8a8-capacity-manifest","420indexer","explorer-exp-2-1")]
DOCS={"docs/audit/"+n for n in ("420GROW-ACCEPTANCE-REGISTER.json","420GROW-PRE-TESTNET-ROADMAP.md","420GROW-PRE-TESTNET-AUDIT.md","420GROW-V2-ROADMAP.md","420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md","420GROW-R13-ECOSYSTEM-PRIVACY.md")}
SOURCE={WORKFLOW,"grow/dashboard/private_server.go","grow/dashboard/privacy_r13_test.go","grow/ecosystem/privacy_r13_test.go","docs/audit/420GROW-R13-ECOSYSTEM-PRIVACY.json","docs/audit/420GROW-R13-ECOSYSTEM-PRIVACY.md","scripts/grow-ecosystem/verify-matrix.py"}
EXPECTED=SOURCE|DOCS|set(OWNERS)|{SHARED,"scripts/grow-ecosystem/verify-closeout.py"}
ARCHIVES=[(ORIGINAL,"0b0162d093246b2b624c43a893ced7e72e0bd313",52143653317,12,"failure"),(QUALIFIED,"73428f2d81d8d6dc400419a8152f852f3c06ed4a",52145949209,6,"success")]
INPUTS="grow notifications/grownotice genesis/svc2 location events search/privacy search/architecture search/runtime search/httpapi search/indexerclient 420-indexer/src/api-contract.ts 420-indexer/src/abi-manifest.ts services/420id/app-gateway services/420id/internal/browserorigin scripts/grow-ecosystem scripts/grow-inventory go.mod go.sum docs/audit/420GROW-R13-ECOSYSTEM-PRIVACY.json".split()
def require(ok,msg):
    if not ok: raise ValueError(msg)
def raw(*args): return subprocess.check_output(["git",*args])
def git(*args): return raw(*args).decode().strip()
def read(ref,path): return raw("show",ref+":"+path)
def changes(a,b): return {x.decode() for x in raw("diff","--no-renames","--name-only","-z",a,b).split(b"\0") if x}
def verify(ref,root,count):
    rows=read(ref,root+"/SHA256SUMS").decode().splitlines()
    require(len(rows)==count,"manifest count")
    seen=set()
    for row in rows:
        digest,name=row.split("  ",1)
        name=name.removeprefix("./")
        require(re.fullmatch(r"[a-f0-9]{64}",digest) and re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)?",name) and ".." not in name.split("/") and name not in seen,"invalid manifest")
        seen.add(name)
        require(hashlib.sha256(read(ref,root+"/"+name)).hexdigest()==digest,"checksum: "+name)
    return count
def artifact(i,name):
    source,archive,*_=ARCHIVES[i]
    return read(archive,"qualification/"+source+"/grow-r13-ecosystem/privacy/"+name)
def main():
    head,base=os.environ["HEAD"],os.environ["BASE"]
    require(head==git("rev-parse","HEAD") and git("merge-base",head,base)==BASELINE,"head/base")
    require(changes(BASELINE,QUALIFIED)==SOURCE,"qualified source inventory")
    require(changes(BASELINE,head)==EXPECTED and len(EXPECTED)==22,"integration inventory")
    concurrent=changes(BASELINE,base)
    require(not concurrent & EXPECTED,"concurrent overlap")
    require(not any(p.startswith(("grow/","notifications/","location/","events/","genesis/svc2/","search/","420-indexer/","services/420id/","scripts/grow","config/","contracts/","wallet/","docs/audit/420GROW")) or p in ("go.mod","go.sum") for p in concurrent),"concurrent dependency drift")
    for p in SOURCE-DOCS:
        require(read(head,p)==read(QUALIFIED,p),"qualified file changed: "+p)
    require(changes(ORIGINAL,QUALIFIED)=={WORKFLOW,"grow/ecosystem/privacy_r13_test.go"},"corrective delta")
    p="grow/ecosystem/privacy_r13_test.go"
    original=read(ORIGINAL,p)
    require(original.count(b'\t\tOwner: model.SubjectRef{')==1 and original.replace(b'\t\tOwner: model.SubjectRef{',b'\t\tOwner:  model.SubjectRef{',1)==read(QUALIFIED,p),"non-format source change")
    count=0
    for p in OWNERS:
        before=read(BASELINE,p).decode()
        line=re.search(r"  grow-r10-scope:\n(    if: [^\n]+)",before)[1]
        require(line.endswith(")"),"gate layout")
        wanted=before.replace(line,line[:-1]+" || github.head_ref == '"+BRANCH+"')",1)
        require(read(head,p).decode()==wanted and read(base,p)==read(BASELINE,p),"scheduler drift: "+p)
        count+=sum(bool(re.fullmatch(r"  [\w-]+:",l)) for l in before.split("jobs:\n",1)[1].splitlines())-1
    require(count==139,"existing job topology")
    prior=read(BASELINE,SHARED).decode()
    wanted=prior.replace("            /scripts/grow-notifications/","            /scripts/grow-notifications/\n            /scripts/grow-ecosystem/").replace("            implementation/grow-r12-notifications) python3 scripts/grow-notifications/verify-closeout.py ;;","            implementation/grow-r12-notifications) python3 scripts/grow-notifications/verify-closeout.py ;;\n            implementation/grow-r13-ecosystem-privacy) python3 scripts/grow-ecosystem/verify-closeout.py ;;")
    require(read(head,SHARED).decode()==wanted and read(base,SHARED)==read(BASELINE,SHARED),"shared scheduler")
    reg=json.loads(read(head,"docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R13")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED and q["external_features"]=="DEFERRED_FAIL_CLOSED","register")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    total=0
    for source,archive,run,n,result in ARCHIVES:
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
        root="qualification/"+source+"/grow-r13-ecosystem"
        require(json.loads(read(archive,root+"/RESULTS.json"))=={"privacy":result},"result disposition")
        total+=verify(archive,root,2)+verify(archive,root+"/privacy",n)
        for name,value in (("SOURCE",source),("RUN-ID",str(run)),("TREE",git("rev-parse",source+"^{tree}"))):
            require(read(archive,root+"/privacy/"+name).decode().strip()==value,"archive identity: "+name)
        require(read(archive,root+"/privacy/source-blobs.txt")==raw("ls-tree","-r",source,"--",*INPUTS),"archive source inventory")
    require(total==22 and q["evidence"]["manifest_entries_verified"]==total,"manifest total")
    events=[json.loads(l) for l in artifact(0,"privacy-tests.jsonl").decode().splitlines()]
    require(sum(e.get("Action")=="pass" for e in events)==31 and not any(e.get("Action")=="fail" for e in events),"retained tests")
    require(artifact(0,"build.txt").strip()==b"PASS","retained build")
    require(artifact(1,"format.log")==b"","format result")
    report=json.loads(artifact(0,"matrix-evidence.json"))
    require(report["result"]=="PASS" and report["head"]==ORIGINAL and report["interactions"]==14 and len(report["retained_authority_receipts"])==8 and report["outside_production_grow_consumers"]==[],"matrix result")
    for p,blob in report["source_blobs"].items():
        require(git("rev-parse",head+":"+p)==blob,"matrix source drift: "+p)
        require(p not in concurrent,"concurrent matrix source drift: "+p)
    inventory=json.loads(artifact(0,"ast-inventory.json"))
    require(inventory["commit"]==ORIGINAL,"AST identity")
    # The complete conservative Go graph was qualified. Reject concurrent
    # changes to any recorded module or source, or new Go/module paths.
    require(not any(p.endswith((".go","/go.mod","/go.sum")) for p in concurrent),"concurrent Go inventory drift")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"manifest_entries_verified":total,"passing_test_results":31,"interactions":14,"unchanged_existing_jobs":count,"exact_paths":sorted(EXPECTED),"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
