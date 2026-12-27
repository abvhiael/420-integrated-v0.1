#!/usr/bin/env python3
"""Verify exact GROW-R11 PR scope and retained execution evidence; no runtime tests."""
import hashlib,json,os,re,subprocess
BASELINE="625ff65fa9aa12d47556e04723e20519cfd9a2d9"
QUALIFIED="0437a749a36a52de3d4af662e262a7ca3aadee57"
INITIAL="3683251cc887fb520b8ec5e69d13fd6e26ab4fe0"
WEB="c1864fa06312efbfef922814483090fd87d30b33"
REVIEWER="9631e9411f42286ad1b47592783cb76731fe2321"
RECEIPT="799641954809160c1c13c1a573b75f967e920670"
OWNERS=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml"]
ORIGINAL=set([".github/workflows/420grow-fast.yml",".github/workflows/420grow-r11-browser-corrective.yml",".github/workflows/420grow-r11-final-corrective.yml",".github/workflows/420grow-r11-provider-boundaries.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R11-PROVIDER-BOUNDARIES.md","grow/assistance/authority_r02_test.go","grow/assistance/orchestrator.go","grow/assistance/orchestrator_test.go","grow/assistance/postgres.go","grow/assistance/provider_policy.go","grow/assistance/provider_r11_test.go","grow/assistance/service.go","grow/assistance/service_test.go","grow/cmd/private-server/main.go","grow/dashboard/page.go","grow/dashboard/private_server.go","grow/dashboard/provider_r11_integration_test.go","grow/web/test/authority-r02.test.js","grow/web/test/provider-browser.mjs","grow/web/test/provider-r11.test.js","grow/web/workspace.js"])
EXPECTED=set([".github/workflows/420grow-fast.yml",".github/workflows/420grow-r10-closeout-scope.yml",".github/workflows/420grow-r11-browser-corrective.yml",".github/workflows/420grow-r11-final-corrective.yml",".github/workflows/420grow-r11-provider-boundaries.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-AUDIT.md","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R11-PROVIDER-BOUNDARIES.md","docs/audit/420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md","docs/audit/420GROW-V2-ROADMAP.md","grow/assistance/authority_r02_test.go","grow/assistance/orchestrator.go","grow/assistance/orchestrator_test.go","grow/assistance/postgres.go","grow/assistance/provider_policy.go","grow/assistance/provider_r11_test.go","grow/assistance/service.go","grow/assistance/service_test.go","grow/cmd/private-server/main.go","grow/dashboard/page.go","grow/dashboard/private_server.go","grow/dashboard/provider_r11_integration_test.go","grow/web/test/authority-r02.test.js","grow/web/test/provider-browser.mjs","grow/web/test/provider-r11.test.js","grow/web/workspace.js","scripts/grow-provider/verify-closeout.py"])
SHARED=".github/workflows/420grow-r10-closeout-scope.yml"
INPUTS=["grow","scripts/grow-admin","scripts/grow-v2-migrate.py","scripts/grow-identity","go.mod","go.sum","services/420id/app-gateway","services/420id/internal/browserorigin"]
ARCHIVES=[
 (INITIAL,"grow-r11-provider-boundaries","8f90e1d744e209f5caeba655b320f44d2bf2c9e2",52045678539,{"":3,"backend":16,"browser":6},{"backend":"failure","browser":"failure"}),
 (WEB,"grow-r11-browser-corrective","3a80eb08cfd4928b22483f0fe477d77b54ade8f5",52045818208,{"":2,"browser":8},{"browser":"failure"}),
 (REVIEWER,"grow-r11-final-corrective","2e0bd52ae7510fdbd697d0f387dc1777b4f4fc8c",52047026889,{"":2,"browser":6},{"browser":"failure"}),
 (QUALIFIED,"grow-r11-final-corrective","473e9554f62e3ee8218d97ed63f6b06dc85ddfd2",52047138930,{"":2,"browser":5},{"browser":"success"})
]
def require(ok,msg):
    if not ok: raise ValueError(msg)
def raw(*args): return subprocess.check_output(["git",*args])
def git(*args): return raw(*args).decode().strip()
def changes(a,b): return {x.decode() for x in raw("diff","--no-renames","--name-only","-z",a,b).split(b"\0") if x}
def read(ref,path): return raw("show",ref+":"+path)
def verify_manifest(ref,path,count):
    rows=read(ref,path+"/SHA256SUMS").decode().splitlines()
    require(len(rows)==count,"manifest count: "+path)
    seen=set()
    for row in rows:
        digest,name=row.split("  ",1); name=name.removeprefix("./")
        require(re.fullmatch(r"[a-f0-9]{64}",digest) and re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)?",name) and ".." not in name.split("/") and name not in seen,"manifest path")
        seen.add(name)
        require(hashlib.sha256(read(ref,path+"/"+name)).hexdigest()==digest,"checksum mismatch: "+name)
    return count
def main():
    head,base=os.environ["HEAD"],os.environ["BASE"]
    require(head==git("rev-parse","HEAD") and git("merge-base",base,head)==BASELINE,"exact head/base mismatch")
    require(changes(BASELINE,QUALIFIED)==ORIGINAL,"qualified inventory mismatch")
    require(changes(BASELINE,head)==EXPECTED,"PR paths: "+str(sorted(changes(BASELINE,head)^EXPECTED)))
    concurrent=changes(BASELINE,base)
    require(not concurrent & EXPECTED,"overlap: "+str(sorted(concurrent & EXPECTED)))
    require(not any(p.startswith(("grow/","scripts/grow","services/420id/","docs/audit/420GROW")) or p in ("go.mod","go.sum") for p in concurrent),"concurrent Grow dependency changed")
    for p in ORIGINAL:
        if p not in OWNERS and not p.startswith("docs/"):
            require(read(head,p)==read(QUALIFIED,p),"qualified executable changed: "+p)
    count=0
    for p in OWNERS:
        before=read(QUALIFIED,p).decode()
        line=re.search(r"  grow-r10-scope:\n(    if: [^\n]+)",before)[1]
        require(line.endswith(")"),"gate layout changed")
        wanted=before.replace(line,line[:-1]+" || github.head_ref == 'implementation/grow-r11-provider-boundaries')",1)
        require(read(head,p).decode()==wanted,"scheduler changed outside branch gate: "+p)
        require(read(base,p)==read(BASELINE,p),"concurrent scheduler changed: "+p)
        count+=sum(bool(re.fullmatch(r"  [\w-]+:",l)) for l in before.split("jobs:\n",1)[1].splitlines())-1
    prior=read(QUALIFIED,SHARED).decode()
    wanted=prior.replace("            /scripts/grow-discovery/","            /scripts/grow-discovery/\n            /scripts/grow-provider/").replace("            implementation/grow-r10-discovery) python3 scripts/grow-discovery/verify-closeout.py ;;","            implementation/grow-r10-discovery) python3 scripts/grow-discovery/verify-closeout.py ;;\n            implementation/grow-r11-provider-boundaries) python3 scripts/grow-provider/verify-closeout.py ;;")
    require(read(head,SHARED).decode()==wanted and read(base,SHARED)==read(BASELINE,SHARED),"shared gate drift")
    require(count==139,"historical job topology changed")
    require(changes(INITIAL,QUALIFIED)=={".github/workflows/420grow-r11-browser-corrective.yml",".github/workflows/420grow-r11-final-corrective.yml","grow/assistance/orchestrator_test.go","grow/web/test/authority-r02.test.js","grow/web/test/provider-browser.mjs"},"retained runtime source drift")
    test="grow/assistance/orchestrator_test.go"
    require(read(INITIAL,test).replace(b"error { return f.proofErr }",b"error {\n\treturn f.proofErr\n}",1)==read(QUALIFIED,test),"format change not exact")
    reg=json.loads(read(head,"docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R11")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED,"register drift")
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    total=0
    for source,folder,archive,run,counts,result in ARCHIVES:
        raw("merge-base","--is-ancestor",archive,"FETCH_HEAD")
        root="qualification/"+source+"/"+folder
        require(json.loads(read(archive,root+"/RESULTS.json"))==result,"result disposition changed")
        for name,n in counts.items():
            path=root+("/"+name if name else "")
            total+=verify_manifest(archive,path,n)
            if name:
                require(read(archive,path+"/SOURCE").decode().strip()==source,"source mismatch")
                require(read(archive,path+"/RUN-ID").decode().strip()==str(run),"run mismatch")
                require(read(archive,path+"/TREE").decode().strip()==git("rev-parse",source+"^{tree}"),"tree mismatch")
                require(read(archive,path+"/source-blobs.txt")==raw("ls-tree","-r",source,"--",*INPUTS),"source blob inventory mismatch")
    require(total==50 and q["evidence"]["manifest_entries_expected"]==total,"evidence count")
    def artifact(i,name):
        source,folder,archive,*_=ARCHIVES[i]
        return read(archive,"qualification/"+source+"/"+folder+"/"+name)
    tests=[]
    for f in ["assistance.jsonl","private-boundaries.jsonl","provider-integration.jsonl"]:
        tests.extend(json.loads(l) for l in artifact(0,"backend/"+f).decode().splitlines())
    require(sum(t.get("Action")=="pass" and "Test" in t for t in tests)==49 and not any(t.get("Action") in ("fail","skip") for t in tests),"Go result drift")
    require({"TestR11PrivateProviderDeferralConsentAndReview","TestR11RealResultAdmissionSerializesConsentWithdrawal"} <= {t.get("Test") for t in tests if t.get("Action")=="pass"},"PostgreSQL result missing")
    require(artifact(0,"backend/startup-build.txt").strip()==b"PASS" and artifact(0,"backend/vet.log") in (b"",b"go: downloading github.com/lib/pq v1.12.0\n"),"build/vet")
    require(b"# pass 15" in artifact(0,"browser/web-tests.log") and b"# fail 1" in artifact(0,"browser/web-tests.log"),"initial web")
    require(b"# pass 1" in artifact(1,"browser/web-tests.log") and b"# fail 0" in artifact(1,"browser/web-tests.log"),"corrective web")
    require(b"420Grow static build: PASS" in artifact(1,"browser/build.log"),"static build")
    viewport=artifact(1,"browser/chromium.log")
    require(b"PASS provider deferral viewport 390x844" in viewport and b"PASS provider deferral viewport 1280x800" in viewport,"owner viewports")
    require(artifact(2,"browser/format.log")==b"","formatting")
    raw("merge-base","--is-ancestor",RECEIPT,"FETCH_HEAD")
    receipt=read(RECEIPT,"qualification/"+REVIEWER+"/grow-r11-reviewer-receipt.json")
    rec=json.loads(receipt)
    require(rec["source"]==REVIEWER and rec["run_id"]==52047026889 and rec["job_id"]==160928954043,"reviewer receipt identity")
    require(any("provider-browser.mjs:152:" in l for l in rec["log_excerpt"]) and any("Cannot read properties of null (reading 'childNodes')" in l for l in rec["log_excerpt"]),"reviewer completion receipt")
    source=read(REVIEWER,"grow/web/test/provider-browser.mjs").decode().splitlines()
    require("Find recommendation by ID" in source[147] and "h4" in source[148] and "recommendationId" in source[149] and "await awaitValue" in source[151],"reviewer assertion sequence")
    require(any(s["name"]=="Exact changed Go formatting" and s["conclusion"]=="success" for s in rec["steps"]),"format receipt")
    require(b"PASS GROW-R11 Chromium" in artifact(3,"browser/chromium.log") and b"forged capability rejected" in artifact(3,"browser/chromium.log"),"invalid capability result")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"manifest_entries_verified":total,"reviewer_receipt_sha256":hashlib.sha256(receipt).hexdigest(),"go_passes":49,"web_passes":16,"unchanged_executable_jobs":count,"exact_paths":sorted(EXPECTED),"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()

# Activate exact-source PR scope and independent readback; no application execution.
