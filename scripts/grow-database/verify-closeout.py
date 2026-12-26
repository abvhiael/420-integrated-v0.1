#!/usr/bin/env python3
"""Verify exact qualified GROW-R04 integration and permanent Git-object evidence."""
import hashlib, json, os, re, subprocess
BASELINE="d70dc2572b464c86347cb223c8ba4525aa399a4e"
QUALIFIED="82720902d7bfb0356d4df9da5e9e92a48640595e"
ARCHIVE="c3314ccd5ab27cfb2bfb8ac54f15467cec83b3ea"
RUN=52011599475
OWNERS=[".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/420grow-fast.yml",".github/workflows/420grow-v2-fast.yml"]
ORIGINAL=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r04-database.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R04-DATABASE-ISOLATION.md","grow/cmd/private-server/main.go","grow/storage/migrations/0015_database_isolation.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/runtime_integration_test.go","grow/storage/test/r04-fixture.sql","grow/storage/test/r04-migration.py","scripts/grow-v2-migrate.py"]
EXPECTED=[".github/workflows/420grow-fast.yml",".github/workflows/420grow-r04-closeout-scope.yml",".github/workflows/420grow-r04-database.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-R04-DATABASE-ISOLATION.md","grow/cmd/private-server/main.go","grow/storage/migrations/0015_database_isolation.up.sql","grow/storage/runtime-grants.sql","grow/storage/runtime.go","grow/storage/runtime_integration_test.go","grow/storage/test/r04-fixture.sql","grow/storage/test/r04-migration.py","scripts/grow-database/verify-closeout.py","scripts/grow-v2-migrate.py"]
GATE="  grow-r04-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r04-database-isolation'\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/420grow-r04-closeout-scope.yml\n"
CONDITION="(needs.grow-r04-scope.result == 'skipped' || (needs.grow-r04-scope.result == 'success' && needs.grow-r04-scope.outputs.isolated != 'true'))"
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
        newneeds="    needs: ["+", ".join(deps+["grow-r04-scope"])+"]"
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
    require(count==106,"job count mismatch")
    reg=json.loads(raw("show",head+":docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q=next(x for x in reg["milestones"] if x["id"]=="GROW-R04")
    require(reg["release"]=="NO_GO" and q["qualification_status"]=="PASS_INTEGRATION_PENDING" and q["qualified_sha"]==QUALIFIED and q["qualification_run"]==RUN,"acceptance record drift")
    require(q["startup_tests_and_subtests_passed"]==7 and q["postgres_integration_tests_and_subtests_passed"]==11 and q["migration_assertions_passed"]==11 and q["legacy_sql_suites_passed"]==6,"qualification count drift")
    # Verify immutable permanent evidence from a separate remote readback, not
    # from the workflow artifact or the working tree.
    raw("fetch","--no-tags","origin","refs/heads/qualification-evidence")
    raw("merge-base","--is-ancestor",ARCHIVE,"FETCH_HEAD")
    checked=0
    for source,run,folder,expected_count in ((QUALIFIED,RUN,"grow-r04-database",30),("1c89e993b02a6e33cdc542a232838d8684709428",52011001839,"grow-r04-first-attempt",6)):
        path=f"qualification/{source}/{folder}"
        manifest=raw("show",ARCHIVE+":"+path+"/SHA256SUMS").decode().splitlines()
        require(len(manifest)==expected_count,f"manifest count: {folder}: {len(manifest)} != {expected_count}")
        names=set()
        for line in manifest:
            digest,name=line.split("  ./",1)
            require(re.fullmatch(r"[a-f0-9]{64}",digest) and re.fullmatch(r"[A-Za-z0-9_.-]+",name) and name not in names,"invalid manifest entry")
            names.add(name)
            require(hashlib.sha256(raw("show",ARCHIVE+":"+path+"/"+name)).hexdigest()==digest,"archive hash mismatch: "+name)
        require(raw("show",ARCHIVE+":"+path+"/SOURCE").decode().strip()==source,"evidence source")
        require(raw("show",ARCHIVE+":"+path+"/RUN-ID").decode().strip()==str(run),"evidence run")
        require(raw("show",ARCHIVE+":"+path+"/TREE").decode().strip()==git("rev-parse",source+"^{tree}"),"evidence tree")
        checked+=len(names)
    require(checked==36 and q["manifest_entries_verified"]==checked,"archive count mismatch")
    print(json.dumps({"scope":"PASS","head":head,"base":base,"qualified_source":QUALIFIED,"archive":ARCHIVE,"manifest_entries_verified":checked,"exact_paths":sorted(EXPECTED),"unchanged_executable_jobs":count,"workflow_owners":OWNERS,"concurrent_disjoint_paths":len(concurrent)},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as f: f.write("isolated=true\n")
if __name__=="__main__": main()
