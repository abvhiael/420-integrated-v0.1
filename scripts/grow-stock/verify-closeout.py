#!/usr/bin/env python3
"""Exact R08 scope, independent archive verification and formatting equivalence."""
import hashlib, json, os, re, subprocess
BASELINE="482d3d7d50a00c79fc2dae8fa3612a25b71e7bf8"
QUALIFIED="54287a52501b9497af0407cef6b3f28973678bf8"
PRIOR="fb3b6142b376ad24be2e7eaa57ad1eb0613b56f3"
ARCHIVE1="06958f2ee48592b0efd1f29b4c40bdb5490e6a0f"
ARCHIVE2="1f7d96b4600d949d4de62922c98bd3d6f0963721"
OWNERS=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml"]
ORIGINAL=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r08-corrective.yml",".github/workflows/420grow-r08-inventory.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R08-INVENTORY.md","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/private_server.go","grow/dashboard/projection.go","grow/dashboard/stock_r08_integration_test.go","grow/harvest/planning_postgres.go","grow/harvest/postgres.go","grow/harvest/report.go","grow/harvest/service.go","grow/inventory/postgres.go","grow/inventory/service.go","grow/inventory/service_test.go","grow/storage/migrations/0019_harvest_inventory_reconciliation.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r08-migration.py","grow/web/test/stock-browser.mjs","grow/web/test/stock-r08.test.js","grow/web/workspace.js","scripts/grow-v2-migrate.py"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r08-closeout-scope.yml",".github/workflows/420grow-r08-corrective.yml",".github/workflows/420grow-r08-inventory.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R08-INVENTORY.md","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/private_server.go","grow/dashboard/projection.go","grow/dashboard/stock_r08_integration_test.go","grow/harvest/planning_postgres.go","grow/harvest/postgres.go","grow/harvest/report.go","grow/harvest/service.go","grow/inventory/postgres.go","grow/inventory/service.go","grow/inventory/service_test.go","grow/storage/migrations/0019_harvest_inventory_reconciliation.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r08-migration.py","grow/web/test/stock-browser.mjs","grow/web/test/stock-r08.test.js","grow/web/workspace.js","scripts/grow-stock/verify-closeout.py","scripts/grow-v2-migrate.py"]
GATE="  grow-r08-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r08-inventory'\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/420grow-r08-closeout-scope.yml\n"
CONDITION="(needs.grow-r08-scope.result == 'skipped' || (needs.grow-r08-scope.result == 'success' && needs.grow-r08-scope.outputs.isolated != 'true'))"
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
        newneeds="    needs: ["+", ".join(deps+["grow-r08-scope"])+"]"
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
        prior=raw("show",QUALIFIED+":"+p).decode()
        if p in OWNERS[:2]:
            # Reuse the existing top-level scope slot to keep the large
            # Resource definitions at their previously accepted depth.
            old_gate="    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r07-observation'"
            new_gate="    if: github.event_name == 'pull_request' && (github.head_ref == 'implementation/grow-r07-observation' || github.head_ref == 'implementation/grow-r08-inventory')"
            require(old_gate in prior,"historical top-level gate missing")
            expected=prior.replace("grow-r07-scope","grow-r08-scope").replace("420grow-r07-closeout-scope.yml","420grow-r08-closeout-scope.yml",1).replace(old_gate,new_gate,1)
            restored=expected.replace(new_gate,old_gate,1).replace("420grow-r08-closeout-scope.yml","420grow-r07-closeout-scope.yml",1).replace("grow-r08-scope","grow-r07-scope")
            require(restored==prior,"historical scheduler transformation not reversible")
            lines=prior.splitlines()
            n=sum(line.startswith("  ") and not line.startswith("   ") and line.endswith(":") for line in lines[lines.index("jobs:")+1:])-1
        else:
            expected,n=transform(prior)
        require(raw("show",head+":"+p).decode()==expected,"scheduler-only transform mismatch: "+p)
        require(raw("show",base+":"+p)==raw("show",BASELINE+":"+p),"concurrent workflow changed: "+p)
        count+=n
    require(count==139,"job count mismatch")
    fixture="grow/dashboard/stock_r08_integration_test.go"
    browser="grow/web/test/stock-browser.mjs"
    require(changes(PRIOR,QUALIFIED)=={fixture,browser,".github/workflows/420grow-r08-corrective.yml"},"retained source mismatch")
    require(subprocess.check_output(["gofmt"],input=raw("show",PRIOR+":"+fixture))==raw("show",QUALIFIED+":"+fixture),"not exact gofmt correction")
    for p in ORIGINAL:
        if p.endswith(".go"):
            data=raw("show",QUALIFIED+":"+p)
            require(subprocess.check_output(["gofmt"],input=data)==data,"format drift: "+p)
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R08")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED,"acceptance drift")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    checked=0
    root="qualification/"+PRIOR+"/grow-r08-inventory"
    correction="qualification/"+QUALIFIED+"/grow-r08-corrective"
    for archive,path,source,run,counts,result in ((ARCHIVE1,root,PRIOR,52026837543,{"":3,"backend":16,"browser":8},{"backend":"failure","browser":"failure"}),(ARCHIVE2,correction,QUALIFIED,52027116022,{"":2,"browser":6},{"browser":"success"})):
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
        require(json.loads(raw("show",archive+":"+path+"/RESULTS.json"))==result,"result drift")
        for folder,n in counts.items():
            directory=path+("/"+folder if folder else "")
            checked+=verify_manifest(archive,directory,n)
            if folder: identity(archive,directory,source,run)
    require(checked==35 and q["evidence"]["manifest_entries_verified"]==checked,"evidence count mismatch")
    for path,n in ((root+"/backend/unit.jsonl",57),(root+"/backend/stock.jsonl",1),(root+"/backend/dashboard-regression.jsonl",12)):
        rows=[json.loads(x) for x in raw("show",ARCHIVE1+":"+path).decode().splitlines()]
        require(sum(x.get("Action")=="pass" and "Test" in x for x in rows)==n and not any(x.get("Action") in ("fail","skip") for x in rows),"test result mismatch: "+path)
    require(b"# pass 12" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log") and b"# fail 0" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log"),"web test results")
    require(b"PASS" in raw("show",ARCHIVE2+":"+correction+"/browser/chromium.log"),"Chromium result")
    require(raw("show",ARCHIVE1+":"+root+"/backend/migration.log").count(b"PASS:")==12,"migration assertions")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"retained_source":PRIOR,"initial_archive":ARCHIVE1,"corrective_archive":ARCHIVE2,"manifest_entries_verified":checked,"format_equivalence":True,"exact_paths":sorted(EXPECTED),"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
