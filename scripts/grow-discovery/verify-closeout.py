#!/usr/bin/env python3
"""Exact public-source R10 scope, retained evidence and scheduler integrity."""
import hashlib,json,os,re,subprocess
BASELINE="d943151e67ab6883b22576e008b8b562d1144d89"
QUALIFIED="4a3325187436d5de4c9a3f8af4c29e35131e769d"
PRIOR="02d52fffeea55e7f4f00d151cfd34760fb8393bd"
ARCHIVE1="4aa76b74a5eac446dd81a9692920f9373cee4687"
ARCHIVE2="478ef44a9b6b0c651385ea73fd4df84004168e44"
REUSE=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml"]
ADDED=[".github/workflows/gen-svc-2-implementation.yml",".github/workflows/gen-svc-2-public-deployment.yml"]
OWNERS=REUSE+ADDED
ORIGINAL=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r10-corrective.yml",".github/workflows/420grow-r10-discovery.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R10-DISCOVERY.md","genesis/svc2/deployment/compliance.go","genesis/svc2/deployment/grow_r10_test.go","genesis/svc2/deployment/public.go","genesis/svc2/httpapi/events_e2e_test.go","genesis/svc2/httpapi/handler.go","genesis/svc2/httpapi/places_page.go","genesis/svc2/httpapi/security_integration_test.go","genesis/svc2/sdk/places_page.go","genesis/svc2/sdk/places_page_test.go","grow/location/page.go","grow/service/handler.go","grow/web/app.js","grow/web/index.html","grow/web/runtime-config.js","grow/web/styles.css","grow/web/test/discovery-browser.mjs","grow/web/test/discovery-r10.test.js","grow/web/test/ui.test.js","location/repository/file_store.go","location/uikit/page.go"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r10-closeout-scope.yml",".github/workflows/420grow-r10-corrective.yml",".github/workflows/420grow-r10-discovery.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/gen-svc-2-implementation.yml",".github/workflows/gen-svc-2-public-deployment.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R10-DISCOVERY.md","genesis/svc2/deployment/compliance.go","genesis/svc2/deployment/grow_r10_test.go","genesis/svc2/deployment/public.go","genesis/svc2/httpapi/events_e2e_test.go","genesis/svc2/httpapi/handler.go","genesis/svc2/httpapi/places_page.go","genesis/svc2/httpapi/security_integration_test.go","genesis/svc2/sdk/places_page.go","genesis/svc2/sdk/places_page_test.go","grow/location/page.go","grow/service/handler.go","grow/web/app.js","grow/web/index.html","grow/web/runtime-config.js","grow/web/styles.css","grow/web/test/discovery-browser.mjs","grow/web/test/discovery-r10.test.js","grow/web/test/ui.test.js","location/repository/file_store.go","location/uikit/page.go","scripts/grow-discovery/verify-closeout.py"]
GATE="  grow-r10-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r10-discovery'\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/420grow-r10-closeout-scope.yml\n"
COND="    needs: [grow-r10-scope]\n    if: always() && !cancelled() && (needs.grow-r10-scope.result == 'skipped' || (needs.grow-r10-scope.result == 'success' && needs.grow-r10-scope.outputs.isolated != 'true'))\n"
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
    require(not any(p.startswith(("grow/","genesis/svc2/","location/","events/","services/","scripts/grow","docs/audit/420GROW")) or p in ("go.mod","go.sum") for p in concurrent),"concurrent qualification dependency changed")
    for p in ORIGINAL:
        if p not in OWNERS and not p.startswith("docs/"):
            require(raw("show",head+":"+p)==raw("show",QUALIFIED+":"+p),"qualified executable changed: "+p)
    count=0
    for p in OWNERS:
        prior=raw("show",QUALIFIED+":"+p).decode()
        lines=prior.splitlines()
        n=sum(line.startswith("  ") and not line.startswith("   ") and line.endswith(":") for line in lines[lines.index("jobs:")+1:])
        if p in REUSE:
            line=re.search(r"  grow-r09-scope:\n(    if: [^\n]+)",prior)[1]
            require(line.endswith(")"),"historic gate mismatch")
            next_line=line[:-1]+" || github.head_ref == 'implementation/grow-r10-discovery')"
            expected=prior.replace(line,next_line,1).replace("grow-r09-scope","grow-r10-scope").replace("420grow-r09-closeout-scope.yml","420grow-r10-closeout-scope.yml",1)
            require(expected.replace(next_line,line,1).replace("grow-r10-scope","grow-r09-scope").replace("420grow-r10-closeout-scope.yml","420grow-r09-closeout-scope.yml",1)==prior,"nonreversible scheduler")
            count+=n-1
        else:
            require(n==1 and "\n    needs:" not in prior and "\n    if:" not in prior,"shared job topology changed")
            expected=re.sub(r"\njobs:\n(  [\w-]+:\n)",lambda m:"\njobs:\n"+GATE+m[1]+COND,prior,count=1)
            count+=n
        require(raw("show",head+":"+p).decode()==expected,"scheduler drift: "+p)
        require(raw("show",base+":"+p)==raw("show",BASELINE+":"+p),"concurrent workflow changed: "+p)
    require(count==141,"job count mismatch")
    fixtures={"genesis/svc2/httpapi/security_integration_test.go","genesis/svc2/httpapi/events_e2e_test.go"}
    require(changes(PRIOR,QUALIFIED)==fixtures|{".github/workflows/420grow-r10-corrective.yml"},"retained source drift")
    # Verify the legacy production handler was changed only by registration of
    # the additive route; the linked-event privacy filter remained untouched.
    handler="genesis/svc2/httpapi/handler.go"
    require(raw("show",QUALIFIED+":"+handler).replace(b'\n mux.HandleFunc("GET /v1/places/page",s.placePage)',b'',1)==raw("show",BASELINE+":"+handler),"legacy handler drift")
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R10")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED,"register drift")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    root="qualification/"+PRIOR+"/grow-r10-discovery"
    correction="qualification/"+QUALIFIED+"/grow-r10-corrective"
    checked=0
    for archive,path,source,run,counts,result in ((ARCHIVE1,root,PRIOR,52041027008,{"":3,"backend":8,"browser":8},{"backend":"failure","browser":"success"}),(ARCHIVE2,correction,QUALIFIED,52041319538,{"":2,"backend":7},{"backend":"success"})):
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
        require(json.loads(raw("show",archive+":"+path+"/RESULTS.json"))==result,"result drift")
        for folder,n in counts.items():
            directory=path+("/"+folder if folder else "")
            checked+=verify_manifest(archive,directory,n)
            if folder: identity(archive,directory,source,run)
    require(checked==28 and q["evidence"]["manifest_entries_verified"]==checked,"evidence count mismatch")
    initial=[json.loads(x) for x in raw("show",ARCHIVE1+":"+root+"/backend/unit.jsonl").decode().splitlines()]
    require(sum(x.get("Action")=="pass" and "Test" in x for x in initial)==57,"initial pass count")
    failures={x["Test"] for x in initial if x.get("Action")=="fail" and "Test" in x}
    require(failures=={"TestSecurityStaleDiscoveryDoesNotOverrideCanonicalEvent/currently_public","TestSecurityStaleDiscoveryDoesNotOverrideCanonicalEvent","TestEventsE2ERepositoryDiscoveryHTTPAndSDK","TestEventsE2ERecurrenceCancellationPlaceFilterAndPagination"},"unexpected failure inventory")
    corrective=[json.loads(x) for x in raw("show",ARCHIVE2+":"+correction+"/backend/corrective.jsonl").decode().splitlines()]
    require(sum(x.get("Action")=="pass" and "Test" in x for x in corrective)==8 and not any(x.get("Action") in ("fail","skip") for x in corrective),"corrective results")
    require(b"640 public listings traversed" in raw("show",ARCHIVE1+":"+root+"/backend/unit.jsonl"),"lifecycle evidence")
    require(b"# pass 9" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log") and b"# fail 0" in raw("show",ARCHIVE1+":"+root+"/browser/web-tests.log"),"web results")
    require(b"PASS GROW-R10 Chromium" in raw("show",ARCHIVE1+":"+root+"/browser/chromium.log"),"Chromium result")
    require(raw("show",ARCHIVE1+":"+root+"/backend/format.log")==b"","format result")
    require(raw("show",ARCHIVE2+":"+correction+"/backend/startup-build.txt").strip()==b"PASS","build result")
    deps=raw("show",ARCHIVE2+":"+correction+"/backend/public-dependencies.txt").decode().splitlines()
    require({x.rsplit("/grow/",1)[1] for x in deps if "/grow/" in x}=={"location","service","cmd/server"},"private dependency graph drift")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"retained_source":PRIOR,"initial_archive":ARCHIVE1,"corrective_archive":ARCHIVE2,"manifest_entries_verified":checked,"exact_paths":sorted(EXPECTED),"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
