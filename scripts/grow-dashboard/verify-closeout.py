#!/usr/bin/env python3
"""Exact R09 source, independent archive readback and scheduler-only scope."""
import hashlib,json,os,re,subprocess
BASELINE="40735adc9aba987f55d1f4c7901b3b3feabecf29"
QUALIFIED="6eedc9e0f567018b8ace779d340ac3098dd2538d"
PRIOR="b94ca1954a8b4615d346677651623b299cd47dde"
ARCHIVE1="aa924d2668d57f9f316a8f782853451c6e5fb928"
ARCHIVE2="bd1924a63bec0eb13a7022815bf0136e31ed713d"
OWNERS=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml"]
ORIGINAL=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r09-corrective.yml",".github/workflows/420grow-r09-dashboard.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R09-DASHBOARD.md","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/dashboard_r09_integration_test.go","grow/dashboard/handler.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/local_workflow.go","grow/dashboard/page.go","grow/dashboard/page_test.go","grow/dashboard/private_server.go","grow/dashboard/scaled_export.go","grow/storage/migrations/0020_dashboard_local_workflows.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r09-migration.py","grow/web/test/dashboard-browser.mjs","grow/web/test/dashboard-r09.test.js","grow/web/workspace.css","grow/web/workspace.js","scripts/grow-v2-migrate.py"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r09-closeout-scope.yml",".github/workflows/420grow-r09-corrective.yml",".github/workflows/420grow-r09-dashboard.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R09-DASHBOARD.md","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/dashboard_r09_integration_test.go","grow/dashboard/handler.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/local_workflow.go","grow/dashboard/page.go","grow/dashboard/page_test.go","grow/dashboard/private_server.go","grow/dashboard/scaled_export.go","grow/storage/migrations/0020_dashboard_local_workflows.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/test/r09-migration.py","grow/web/test/dashboard-browser.mjs","grow/web/test/dashboard-r09.test.js","grow/web/workspace.css","grow/web/workspace.js","scripts/grow-dashboard/verify-closeout.py","scripts/grow-v2-migrate.py"]
def require(ok, message):
    if not ok: raise ValueError(message)
def raw(*args): return subprocess.check_output(["git",*args])
def git(*args): return raw(*args).decode().strip()
def changes(a,b):
    return {p.decode() for p in raw("diff","--no-renames","--name-only","-z",a,b).split(b"\0") if p}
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
    require(not concurrent & set(EXPECTED),"concurrent overlap")
    require(not any(p.startswith(("grow/","services/420id/","scripts/grow","docs/audit/420GROW")) or p in ("go.mod","go.sum") for p in concurrent),"concurrent dependency changed")
    for p in ORIGINAL:
        if p not in OWNERS and not p.startswith("docs/"):
            require(raw("show",head+":"+p)==raw("show",QUALIFIED+":"+p),"qualified executable changed: "+p)
    count=0
    for p in OWNERS:
        prior=raw("show",QUALIFIED+":"+p).decode()
        line=re.search(r"  grow-r08-scope:\n(    if: [^\n]+)",prior)[1]
        if " || " in line:
            next_line=line[:-1]+" || github.head_ref == 'implementation/grow-r09-dashboard')"
        else:
            next_line=line.replace("github.head_ref == 'implementation/grow-r08-inventory'","(github.head_ref == 'implementation/grow-r08-inventory' || github.head_ref == 'implementation/grow-r09-dashboard')")
        expected=prior.replace(line,next_line,1).replace("grow-r08-scope","grow-r09-scope").replace("420grow-r08-closeout-scope.yml","420grow-r09-closeout-scope.yml",1)
        require(expected.replace(next_line,line,1).replace("grow-r09-scope","grow-r08-scope").replace("420grow-r09-closeout-scope.yml","420grow-r08-closeout-scope.yml",1)==prior,"nonreversible scheduler")
        require(raw("show",head+":"+p).decode()==expected,"scheduler drift: "+p)
        require(raw("show",base+":"+p)==raw("show",BASELINE+":"+p),"concurrent workflow changed: "+p)
        lines=prior.splitlines()
        count+=sum(line.startswith("  ") and not line.startswith("   ") and line.endswith(":") for line in lines[lines.index("jobs:")+1:])-1
    require(count==139,"job count mismatch")
    fixture="grow/dashboard/dashboard_r09_integration_test.go"
    formatted=["grow/dashboard/handler.go","grow/dashboard/page.go"]
    require(changes(PRIOR,QUALIFIED)==set([fixture,".github/workflows/420grow-r09-corrective.yml"]+formatted),"retained source drift")
    for p in formatted:
        require(subprocess.check_output(["gofmt"],input=raw("show",PRIOR+":"+p))==raw("show",QUALIFIED+":"+p),"not exact formatter correction")
    for p in ORIGINAL:
        if p.endswith(".go"):
            data=raw("show",QUALIFIED+":"+p)
            require(subprocess.check_output(["gofmt"],input=data)==data,"format drift "+p)
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R09")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED,"register drift")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    root="qualification/"+PRIOR+"/grow-r09-dashboard"
    correction="qualification/"+QUALIFIED+"/grow-r09-corrective"
    checked=0
    for archive,path,source,run,counts,result in ((ARCHIVE1,root,PRIOR,52033747426,{"":3,"backend":15,"browser":8},{"backend":"failure","browser":"success"}),(ARCHIVE2,correction,QUALIFIED,52034059172,{"":2,"backend":12},{"backend":"success"})):
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
        require(json.loads(raw("show",archive+":"+path+"/RESULTS.json"))==result,"result drift")
        for folder,n in counts.items():
            directory=path+("/"+folder if folder else "")
            checked+=verify_manifest(archive,directory,n)
            if folder: identity(archive,directory,source,run)
    require(checked==40 and q["evidence"]["manifest_entries_verified"]==checked,"evidence count mismatch")
    for archive,path,n in ((ARCHIVE1,root+"/backend/unit.jsonl",74),(ARCHIVE2,correction+"/backend/dashboard-scale.jsonl",1),(ARCHIVE2,correction+"/backend/dashboard-regression.jsonl",11)):
        rows=[json.loads(x) for x in raw("show",archive+":"+path).decode().splitlines()]
        require(sum(x.get("Action")=="pass" and "Test" in x for x in rows)==n and not any(x.get("Action") in ("fail","skip") for x in rows),"test result mismatch: "+path)
    require(b"# pass 21" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log") and b"# fail 0" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log"),"browser contract results")
    browser=raw("show",ARCHIVE1+":"+root+"/browser/chromium.log")
    require(all(x in browser for x in (b"PASS viewport 390x844",b"PASS viewport 768x1024",b"PASS viewport 1280x800",b"PASS GROW-R09")),"Chromium evidence")
    require(raw("show",ARCHIVE1+":"+root+"/backend/migration.log").count(b"PASS:")==9,"migration assertions")
    scale=raw("show",ARCHIVE2+":"+correction+"/backend/dashboard-scale.jsonl")
    require(all(x in scale for x in (b"12000 records",b"6000 records",b"653 records",b"702 records",b"PASS: all 14 paged sections")),"scale evidence")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"retained_source":PRIOR,"initial_archive":ARCHIVE1,"corrective_archive":ARCHIVE2,"manifest_entries_verified":checked,"format_equivalence":True,"exact_paths":sorted(EXPECTED),"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
