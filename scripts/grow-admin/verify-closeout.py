#!/usr/bin/env python3
"""Verify exact R05 integration, prior passing evidence and corrective archive."""
import hashlib, json, os, re, subprocess
BASELINE="0a26427e19e6a295e48ea746c286e7165bb43263"
QUALIFIED="61a08501d572c715771e56aa28776441fb173d65"
PRIOR="51f94a6401869920b517aec19c734d147e547bf7"
ARCHIVE1="4edbc35db1ca6071858c983a4db2b500ce6ba595"
ARCHIVE2="b99583006bc7bd2c1e2f4bd0865e8710105c77e0"
OWNERS=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml"]
ORIGINAL=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r05-administration.yml",".github/workflows/420grow-r05-regression.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R05-ADMINISTRATION.md","grow/dashboard/actions.go","grow/dashboard/administration.go","grow/dashboard/administration_r05_integration_test.go","grow/dashboard/auth.go","grow/dashboard/handler.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/private_server.go","grow/dashboard/projection.go","grow/dashboard/projection_test.go","grow/dashboard/qualify.sql","grow/storage/migrations/0016_tenant_administration.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r05-migration.py","grow/web/test/administration-browser.mjs","grow/web/test/administration-r05.test.js","grow/web/workspace.html","grow/web/workspace.js","scripts/grow-admin/onboard.py","scripts/grow-v2-migrate.py"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r05-administration.yml",".github/workflows/420grow-r05-closeout-scope.yml",".github/workflows/420grow-r05-regression.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R05-ADMINISTRATION.md","grow/dashboard/actions.go","grow/dashboard/administration.go","grow/dashboard/administration_r05_integration_test.go","grow/dashboard/auth.go","grow/dashboard/handler.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/private_server.go","grow/dashboard/projection.go","grow/dashboard/projection_test.go","grow/dashboard/qualify.sql","grow/storage/migrations/0016_tenant_administration.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r05-migration.py","grow/web/test/administration-browser.mjs","grow/web/test/administration-r05.test.js","grow/web/workspace.html","grow/web/workspace.js","scripts/grow-admin/onboard.py","scripts/grow-admin/verify-closeout.py","scripts/grow-v2-migrate.py"]
GATE="  grow-r05-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r05-administration'\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/420grow-r05-closeout-scope.yml\n"
CONDITION="(needs.grow-r05-scope.result == 'skipped' || (needs.grow-r05-scope.result == 'success' && needs.grow-r05-scope.outputs.isolated != 'true'))"
def require(ok, message):
    if not ok: raise ValueError(message)
def raw(*args): return subprocess.check_output(["git",*args])
def git(*args): return raw(*args).decode().strip()
def changes(a,b):
    return {p.decode() for p in raw("diff","--no-renames","--name-only","-z",a,b).split(b"\0") if p}
def transform(s):
    require(s.count("\njobs:\n")==1,"unexpected jobs shape")
    prefix,body=s.split("\njobs:\n")
    def wrap(m):
        name,b=m[1],m[2]
        needs=re.search(r"^    needs: (.+)$",b,re.M)
        deps=[]
        if needs:
            val=needs[1].strip()
            deps=[x.strip() for x in (val[1:-1].split(",") if val.startswith("[") and val.endswith("]") else [val])]
            require(all(re.fullmatch(r"[\w-]+",x) for x in deps),"unknown needs")
        newneeds="    needs: ["+", ".join(deps+["grow-r05-scope"])+"]"
        b=b.replace(needs[0],newneeds,1) if needs else newneeds+"\n"+b
        cond=re.search(r"^    if: (.+)$",b,re.M)
        old=cond[1] if cond else "true"
        if old.startswith("${{") and old.endswith("}}"): old=old[3:-2].strip()
        if not re.search(r"\b(always|failure|cancelled|success)\s*\(",old):
            old=" && ".join([f"needs.{n}.result == 'success'" for n in deps]+["("+old+")"])
        else: old=old.replace("success()", "("+" && ".join([f"needs.{n}.result == 'success'" for n in deps] or ["true"])+")")
        expr="always() && !cancelled() && "+CONDITION+" && ("+old+")"
        b=b.replace(cond[0],"    if: "+expr,1) if cond else "    if: "+expr+"\n"+b
        return "  "+name+":\n"+b
    new,n=re.subn(r"^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)",wrap,body,flags=re.M)
    require(n>0,"no jobs")
    return prefix+"\njobs:\n"+GATE+new,n



def verify_manifest(archive,path,expected_count):
    rows=raw("show",archive+":"+path+"/SHA256SUMS").decode().splitlines()
    require(len(rows)==expected_count,f"manifest count {path}: {len(rows)} != {expected_count}")
    seen=set()
    for line in rows:
        digest,name=line.split("  ",1)
        name=name.removeprefix("./")
        require(re.fullmatch(r"[a-f0-9]{64}",digest) and re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)?",name) and ".." not in name.split("/") and name not in seen,"invalid archive entry")
        seen.add(name)
        require(hashlib.sha256(raw("show",archive+":"+path+"/"+name)).hexdigest()==digest,"checksum mismatch: "+name)
    return len(seen)
def identity(archive,path,source,run):
    require(raw("show",archive+":"+path+"/SOURCE").decode().strip()==source,"source mismatch")
    require(raw("show",archive+":"+path+"/RUN-ID").decode().strip()==str(run),"run mismatch")
    require(raw("show",archive+":"+path+"/TREE").decode().strip()==git("rev-parse",source+"^{tree}"),"tree mismatch")
def main():
    head,base=os.environ["HEAD"],os.environ["BASE"]
    require(head==git("rev-parse","HEAD"),"exact PR head mismatch")
    require(git("merge-base",base,head)==BASELINE,"unexpected common baseline")
    require(changes(BASELINE,QUALIFIED)==set(ORIGINAL),"qualified path inventory drift")
    require(changes(BASELINE,head)==set(EXPECTED),"unexpected PR paths: "+str(sorted(changes(BASELINE,head)^set(EXPECTED))))
    concurrent=changes(BASELINE,base)
    require(not concurrent & set(EXPECTED),"concurrent path overlap")
    require(not any(p.startswith(("grow/","services/420id/","scripts/grow","docs/audit/420GROW")) or p in ("go.mod","go.sum") for p in concurrent),"concurrent qualification dependency changed")
    for p in ORIGINAL:
        if p not in OWNERS and not p.startswith("docs/"):
            require(raw("show",head+":"+p)==raw("show",QUALIFIED+":"+p),"qualified executable changed: "+p)
    count=0
    for p in OWNERS:
        expected,n=transform(raw("show",QUALIFIED+":"+p).decode())
        require(raw("show",head+":"+p).decode()==expected,"scheduler-only transform mismatch: "+p)
        require(raw("show",base+":"+p)==raw("show",BASELINE+":"+p),"concurrent workflow changed: "+p)
        count+=n
    require(count==117,"job count mismatch")
    p="grow/dashboard/administration_r05_integration_test.go"
    require(changes(PRIOR,QUALIFIED)=={p,".github/workflows/420grow-r05-regression.yml"},"retained evidence source changed")
    require(raw("show",PRIOR+":"+p).replace(b'\t"database/sql"\n\t"crypto/sha256"',b'\t"crypto/sha256"\n\t"database/sql"')==raw("show",QUALIFIED+":"+p),"non-formatting change to retained test")
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R05")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED and q["qualification_run"]==52015976465,"acceptance drift")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    for archive in (ARCHIVE1,ARCHIVE2):
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
    root="qualification/"+PRIOR+"/grow-r05-administration"
    checked=verify_manifest(ARCHIVE1,root,4)
    result=json.loads(raw("show",ARCHIVE1+":"+root+"/RESULTS.json"))
    require(result=={"database":"success","regression":"failure","browser":"success"},"initial result drift")
    for folder,n in (("database",8),("browser",8),("regression",6)):
        checked+=verify_manifest(ARCHIVE1,root+"/"+folder,n)
        identity(ARCHIVE1,root+"/"+folder,PRIOR,52015748646)
    correction="qualification/"+QUALIFIED+"/grow-r05-regression"
    checked+=verify_manifest(ARCHIVE2,correction,17)
    identity(ARCHIVE2,correction,QUALIFIED,52015976465)
    require(checked==43 and q["evidence"]["manifest_entries_verified"]==checked,"evidence count mismatch")
    for archive,path,n in ((ARCHIVE1,root+"/database/lifecycle.jsonl",5),(ARCHIVE2,correction+"/unit.jsonl",48),(ARCHIVE2,correction+"/dashboard-regression.jsonl",12)):
        rows=[json.loads(x) for x in raw("show",archive+":"+path).decode().splitlines()]
        require(sum(x.get("Action")=="pass" and "Test" in x for x in rows)==n and not any(x.get("Action") in ("fail","skip") for x in rows),"test result mismatch: "+path)
    require(b"# pass 14" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log") and b"# fail 0" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log"),"web test results")
    require(b"PASS" in raw("show",ARCHIVE1+":"+root+"/browser/chromium.log"),"Chromium result")
    require(raw("show",ARCHIVE1+":"+root+"/database/migration.log").count(b"PASS:")==7,"migration assertions")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"retained_source":PRIOR,"initial_archive":ARCHIVE1,"regression_archive":ARCHIVE2,"manifest_entries_verified":checked,"exact_paths":sorted(EXPECTED),"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
