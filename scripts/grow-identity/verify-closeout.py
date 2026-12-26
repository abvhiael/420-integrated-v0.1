#!/usr/bin/env python3
"""Exact GROW-R03 integration: preserve qualified source and existing scheduler jobs."""
import json, os, re, subprocess
BASELINE="00d95a97c6ad55747a5a00b39631c641151876ef"
QUALIFIED="6ed6ccf79bcda544918aea3f5753c5bdcec212d2"
RECORDED="4053644de44a9e30afe93f507e496a6de5996a1a"
OWNERS=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/auth-13-ecosystem.yml"]
ORIGINAL=[".github/workflows/420grow-r03-identity.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R03-IDENTITY-SECURITY.md","docs/audit/420GROW-V2-16-SECURE-TESTNET-ACCEPTANCE.md","grow/cmd/private-server/identity_r03_test.go","grow/cmd/private-server/main.go","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/auth_test.go","grow/dashboard/authority_r02_integration_test.go","grow/dashboard/certificate.go","grow/dashboard/certificate_integration_test.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/identity_r03_test.go","grow/dashboard/identity_ready.go","grow/dashboard/integration_test.go","grow/dashboard/mount.go","grow/dashboard/private_server.go","grow/dashboard/qualify.sql","grow/storage/migrations/0014_dashboard_dual_identity.up.sql","grow/storage/test/qualify.sh","grow/web/test/workspace.test.js","grow/web/workspace.html","grow/web/workspace.js","scripts/grow-identity/account-grants.sql","scripts/grow-identity/fixture.sql","scripts/grow-identity/legacy.sql","scripts/grow-identity/verify-upgrade.sql","scripts/grow-v2-migrate.py"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r03-closeout-scope.yml",".github/workflows/420grow-r03-identity.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/auth-13-ecosystem.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R03-IDENTITY-SECURITY.md","docs/audit/420GROW-V2-16-SECURE-TESTNET-ACCEPTANCE.md","grow/cmd/private-server/identity_r03_test.go","grow/cmd/private-server/main.go","grow/dashboard/actions.go","grow/dashboard/auth.go","grow/dashboard/auth_test.go","grow/dashboard/authority_r02_integration_test.go","grow/dashboard/certificate.go","grow/dashboard/certificate_integration_test.go","grow/dashboard/identity_r03_integration_test.go","grow/dashboard/identity_r03_test.go","grow/dashboard/identity_ready.go","grow/dashboard/integration_test.go","grow/dashboard/mount.go","grow/dashboard/private_server.go","grow/dashboard/qualify.sql","grow/storage/migrations/0014_dashboard_dual_identity.up.sql","grow/storage/test/qualify.sh","grow/web/test/workspace.test.js","grow/web/workspace.html","grow/web/workspace.js","scripts/grow-identity/account-grants.sql","scripts/grow-identity/fixture.sql","scripts/grow-identity/legacy.sql","scripts/grow-identity/verify-closeout.py","scripts/grow-identity/verify-upgrade.sql","scripts/grow-v2-migrate.py"]
GATE="  grow-r03-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r03-identity-security'\n    permissions:\n      contents: read\n    uses: ./.github/workflows/420grow-r03-closeout-scope.yml\n"
CONDITION="(needs.grow-r03-scope.result == 'skipped' || (needs.grow-r03-scope.result == 'success' && needs.grow-r03-scope.outputs.isolated != 'true'))"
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
        newneeds="    needs: ["+", ".join(deps+["grow-r03-scope"])+"]"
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
    require(changes(base,RECORDED)==set(ORIGINAL),"recorded input drift")
    for p in ORIGINAL:
        actual=raw("show",head+":"+p)
        require(actual==raw("show",RECORDED+":"+p),"recorded input changed: "+p)
        if not p.startswith("docs/"):
            require(actual==raw("show",QUALIFIED+":"+p),"qualified executable changed: "+p)
    require(changes(QUALIFIED,RECORDED)=={"docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R03-IDENTITY-SECURITY.md"},"administrative delta drift")
    require(not changes(base,head)&{p for p in changes(base,head) if p.startswith(("services/420id/","contracts/","genesis/","config/","wallet/")) or p in ("go.mod","go.sum")},"shared authority changed")
    count=0
    for p in OWNERS:
        expected,n=transform(raw("show",base+":"+p).decode())
        require(raw("show",head+":"+p).decode()==expected,"scheduler-only transform mismatch: "+p)
        count+=n
    require(count==102,"job count mismatch")
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=reg["milestones"][2]
    require(reg["release"]=="NO_GO" and q["status"]=="IN_PROGRESS" and q["qualification_status"]=="PASS_INTEGRATION_PENDING","acceptance drift")
    require(q["qualified_sha"]==QUALIFIED and q["qualification_run"]==52006893496 and q["manifest_entries_verified"]==49 and q["go_tests_and_subtests_passed"]==48 and q["postgres_tls_integration_tests_and_subtests_passed"]==14 and q["browser_interface_tests_passed"]==11,"qualification drift")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"exact_paths":sorted(EXPECTED),"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"retained_tests":73,"retained_evidence":49},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
