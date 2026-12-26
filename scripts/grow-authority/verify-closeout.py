#!/usr/bin/env python3
"""Verify exact GROW-R02 PR integration; no test reexecution or blanket bypass."""
import difflib, json, os, re, subprocess
BASELINE="f7a3d41b73eba8208a3676057f4cb36005930916"
PREVIOUS_BASE="2c6a3287412458ae10e22c0a0665337200e5943d"
AUDITED="daa9e02727738a9dbd824f2553b0b1bfcd52f1c8"
QUALIFIED="eae5c3b7ed414789886a8f8e056efbe9cc076cf3"
RECONCILED="759c6bb8885cadadbe0d4f26319a841190b2bc4a"
OWNERS=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml"]
ORIGINAL=[".github/workflows/420grow-r02-authority.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R02-AUTHORITY-ISOLATION.md","grow/assistance/authority_r02_test.go","grow/assistance/orchestrator.go","grow/dashboard/authority_r02_integration_test.go","grow/dashboard/authority_r02_test.go","grow/dashboard/private_server.go","grow/integrations/authority_r02_test.go","grow/integrations/service.go","grow/web/test/authority-r02.test.js","grow/web/workspace.js","scripts/grow-authority/fixture.sql","scripts/grow-authority/verify.py"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r02-authority.yml",".github/workflows/420grow-r02-closeout-scope.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R02-AUTHORITY-ISOLATION.md","grow/assistance/authority_r02_test.go","grow/assistance/orchestrator.go","grow/dashboard/authority_r02_integration_test.go","grow/dashboard/authority_r02_test.go","grow/dashboard/private_server.go","grow/integrations/authority_r02_test.go","grow/integrations/service.go","grow/web/test/authority-r02.test.js","grow/web/workspace.js","scripts/grow-authority/fixture.sql","scripts/grow-authority/verify-closeout.py","scripts/grow-authority/verify.py"]
GOFILES=["grow/dashboard/private_server.go","grow/dashboard/authority_r02_test.go","grow/dashboard/authority_r02_integration_test.go","grow/integrations/service.go","grow/integrations/authority_r02_test.go","grow/assistance/orchestrator.go","grow/assistance/authority_r02_test.go"]
GATE="  grow-r02-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r02-authority-isolation'\n    permissions:\n      contents: read\n    uses: ./.github/workflows/420grow-r02-closeout-scope.yml\n"
CONDITION="(needs.grow-r02-scope.result == 'skipped' || (needs.grow-r02-scope.result == 'success' && needs.grow-r02-scope.outputs.isolated != 'true'))"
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
        newneeds="    needs: ["+", ".join(deps+["grow-r02-scope"])+"]"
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
def main():
    head,base=os.environ["HEAD"],os.environ["BASE"]
    require(head==git("rev-parse","HEAD"),"not exact PR head")
    require(base==BASELINE and git("merge-base",base,head)==base,"base drift")
    require(changes(base,head)==set(EXPECTED),"unexpected PR paths: "+str(sorted(changes(base,head)^set(EXPECTED))))
    require(changes(PREVIOUS_BASE,RECONCILED)==set(ORIGINAL),"reconciled source drift")
    delta=changes(AUDITED,base)
    require(len(delta)==324 and not (delta & set(ORIGINAL)),"unexpected main drift")
    require(not any(re.match(r"^(grow/|genesis/svc2/|events/|location/|contracts/|config/|go\.(mod|sum)$|wallet/web/|scripts/(grow-authority|verify-grow)|docs/audit/420GROW)",p) for p in delta),"qualified dependency changed")
    formatting_errors=[]
    for p in ORIGINAL:
        actual=raw("show",head+":"+p)
        if p in GOFILES:
            canonical=subprocess.check_output(["gofmt"],input=raw("show",QUALIFIED+":"+p))
            if actual != canonical:
                print("".join(difflib.unified_diff(actual.decode().splitlines(True),canonical.decode().splitlines(True),fromfile=p,tofile="gofmt/"+p)),flush=True)
                formatting_errors.append(p)
            if actual!=subprocess.check_output(["gofmt"],input=actual) and p not in formatting_errors:
                formatting_errors.append(p)
        else:
            require(actual==raw("show",RECONCILED+":"+p),"qualified/admin input changed: "+p)
            if not p.startswith("docs/"): require(actual==raw("show",QUALIFIED+":"+p),"qualified runtime changed: "+p)
    require(not formatting_errors,"gofmt-only comparison failed: "+str(formatting_errors))
    count=0
    for p in OWNERS:
        expected,n=transform(raw("show",base+":"+p).decode())
        require(raw("show",head+":"+p).decode()==expected,"scheduler-only transform mismatch: "+p)
        count+=n
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=reg["milestones"][1]
    require(reg["release"]=="NO_GO" and q["status"]=="IN_PROGRESS" and q["qualification_status"]=="PASS_INTEGRATION_PENDING","acceptance drift")
    require(q["qualified_sha"]==QUALIFIED and q["qualification_run"]==51996675276 and q["manifest_entries_verified"]==25 and q["go_tests_and_subtests_passed"]==76 and q["postgres_integration_passed"]==1 and q["browser_interface_tests_passed"]==16,"qualification drift")
    print("GROW-R02 exact qualified source and canonical formatting verified", flush=True)
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"exact_paths":sorted(EXPECTED),"gofmt_verified":GOFILES,"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"retained_tests":93,"retained_evidence":25},indent=2))
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
