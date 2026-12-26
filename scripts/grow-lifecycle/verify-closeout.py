#!/usr/bin/env python3
"""Exact R06 scope, independently hashed evidence, formatting equivalence."""
import hashlib, json, os, re, subprocess
BASELINE="9e704eff4d97faeb2ac275df2480d68d8d8403b2"
QUALIFIED="1ff2a2b6e6daf841864f86dfb277f050a0854064"
PRIOR="beb0c3d83dbb690e0a7cee1adb92db36fd25dec8"
CORRECTIVE="46cb2a256b68bc866d33fa2ad5535b7133b0e530"
ARCHIVE1="63164d1076452552132fdca0521d05cfb4d22b35"
ARCHIVE2="603aff8160bcde07eaa60ecb2f04843898851221"
OWNERS=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml"]
ORIGINAL=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r06-corrective.yml",".github/workflows/420grow-r06-lifecycle.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R06-LIFECYCLE.md","grow/cultivation/postgres.go","grow/cultivation/service.go","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/handler.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/lifecycle_r06_integration_test.go","grow/dashboard/private_server.go","grow/dashboard/projection.go","grow/dashboard/projection_test.go","grow/plants/postgres.go","grow/plants/service.go","grow/plants/service_test.go","grow/storage/migrations/0017_lifecycle_provenance.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r06-migration.py","grow/web/test/lifecycle-browser.mjs","grow/web/test/lifecycle-r06.test.js","grow/web/workspace.js","scripts/grow-v2-migrate.py"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r06-closeout-scope.yml",".github/workflows/420grow-r06-corrective.yml",".github/workflows/420grow-r06-lifecycle.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R06-LIFECYCLE.md","grow/cultivation/postgres.go","grow/cultivation/service.go","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/handler.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/lifecycle_r06_integration_test.go","grow/dashboard/private_server.go","grow/dashboard/projection.go","grow/dashboard/projection_test.go","grow/plants/postgres.go","grow/plants/service.go","grow/plants/service_test.go","grow/storage/migrations/0017_lifecycle_provenance.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r06-migration.py","grow/web/test/lifecycle-browser.mjs","grow/web/test/lifecycle-r06.test.js","grow/web/workspace.js","scripts/grow-lifecycle/verify-closeout.py","scripts/grow-v2-migrate.py"]
GATE="  grow-r06-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r06-lifecycle'\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/420grow-r06-closeout-scope.yml\n"
CONDITION="(needs.grow-r06-scope.result == 'skipped' || (needs.grow-r06-scope.result == 'success' && needs.grow-r06-scope.outputs.isolated != 'true'))"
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
        newneeds="    needs: ["+", ".join(deps+["grow-r06-scope"])+"]"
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
    require(changes(BASELINE,QUALIFIED)==set(ORIGINAL),"qualified inventory drift")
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
    require(count==125,"job count mismatch")
    require(changes(PRIOR,CORRECTIVE)=={"grow/web/workspace.js","grow/storage/test/r06-migration.py",".github/workflows/420grow-r06-corrective.yml"},"retained source mismatch")
    formatting={"grow/plants/postgres.go","grow/dashboard/projection.go"}
    require(changes(CORRECTIVE,QUALIFIED)==formatting,"unexpected format correction")
    for p in formatting:
        require(subprocess.check_output(["gofmt"],input=raw("show",CORRECTIVE+":"+p))==raw("show",QUALIFIED+":"+p),"not exact gofmt correction")
    for p in ORIGINAL:
        if p.endswith(".go"):
            data=raw("show",QUALIFIED+":"+p)
            require(subprocess.check_output(["gofmt"],input=data)==data,"format drift: "+p)
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R06")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED,"acceptance drift")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    checked=0
    root="qualification/"+PRIOR+"/grow-r06-lifecycle"
    correction="qualification/"+CORRECTIVE+"/grow-r06-corrective"
    for archive,path,source,run,counts,result in ((ARCHIVE1,root,PRIOR,52018735663,(15,6),{"backend":"failure","browser":"failure"}),(ARCHIVE2,correction,CORRECTIVE,52019015584,(12,8),{"backend":"failure","browser":"success"})):
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
        checked+=verify_manifest(archive,path,3)
        require(json.loads(raw("show",archive+":"+path+"/RESULTS.json"))==result,"result drift")
        for folder,n in zip(("backend","browser"),counts):
            checked+=verify_manifest(archive,path+"/"+folder,n)
            identity(archive,path+"/"+folder,source,run)
    require(checked==47 and q["evidence"]["manifest_entries_verified"]==checked,"evidence count mismatch")
    for archive,path,n,failed in ((ARCHIVE1,root+"/backend/unit.jsonl",52,[]),(ARCHIVE1,root+"/backend/lifecycle.jsonl",1,[]),(ARCHIVE1,root+"/backend/dashboard-regression.jsonl",1,["TestR03RealGatewayTLSRoleAndRevocationMatrix"]),(ARCHIVE2,correction+"/backend/dashboard-regression.jsonl",11,[])):
        rows=[json.loads(x) for x in raw("show",archive+":"+path).decode().splitlines()]
        require(sum(x.get("Action")=="pass" and "Test" in x for x in rows)==n and [x["Test"] for x in rows if x.get("Action")=="fail" and "Test" in x]==failed and not any(x.get("Action")=="skip" for x in rows),"test result mismatch: "+path)
    require(b"# pass 12" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log") and b"# fail 1" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log"),"initial web test results")
    require(b"# pass 2" in raw("show",ARCHIVE2+":"+correction+"/browser/web-tests.log") and b"# fail 0" in raw("show",ARCHIVE2+":"+correction+"/browser/web-tests.log"),"corrective web test results")
    require(b"PASS" in raw("show",ARCHIVE2+":"+correction+"/browser/chromium.log"),"Chromium result")
    require(raw("show",ARCHIVE1+":"+root+"/backend/migration.log").count(b"PASS:")==9,"migration assertions")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"retained_source":PRIOR,"corrective_source":CORRECTIVE,"initial_archive":ARCHIVE1,"corrective_archive":ARCHIVE2,"manifest_entries_verified":checked,"format_equivalence":True,"exact_paths":sorted(EXPECTED),"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
