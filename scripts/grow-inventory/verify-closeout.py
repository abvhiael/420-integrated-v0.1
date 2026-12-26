#!/usr/bin/env python3
"""Exact Grow R01 PR scope; fails closed on mixed/changed input."""
import argparse, hashlib, json, os, pathlib, re, subprocess
BASELINE = "2141cdf4ed1ed1b41d6df0e39880603f085baa49"
PREVIOUS_BASE = "05993daff3df713edf6c03ea439cfe30d351dc2f"
AUDITED = "915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f"
QUALIFIED = "ad53ed493e5d5d59277df166822eaebeb26ea1ee"
RECONCILED = "9897abbef20e6a76ffa2096680fc10658ae5622d"
ARCHIVE = "ae5b09d442d5f1e459b3b6bdc977a37e2f75a3b3"
OWNERS = [".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/docs-qualify.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml"]
ORIGINAL = [".github/workflows/420grow-fast.yml",".github/workflows/420grow-r01-inventory.yml",".github/workflows/420grow-v2-fast.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-DEPENDENCY-INVENTORY.json","docs/audit/420GROW-PRE-TESTNET-AUDIT.md","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md","docs/audit/420GROW-V2-ROADMAP.md","scripts/grow-inventory/main.go","scripts/grow-inventory/main_test.go","scripts/grow-inventory/qualify.py"]
EXPECTED = [".github/workflows/420grow-fast.yml",".github/workflows/420grow-r01-closeout-preflight.yml",".github/workflows/420grow-r01-closeout-scope.yml",".github/workflows/420grow-r01-inventory.yml",".github/workflows/420grow-v2-fast.yml",".github/workflows/420indexer.yml",".github/workflows/docs-qualify.yml",".github/workflows/explorer-exp-2-1.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml","docs/audit/420GROW-ACCEPTANCE-REGISTER.json","docs/audit/420GROW-DEPENDENCY-INVENTORY.json","docs/audit/420GROW-PRE-TESTNET-AUDIT.md","docs/audit/420GROW-PRE-TESTNET-ROADMAP.md","docs/audit/420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md","docs/audit/420GROW-V2-ROADMAP.md","scripts/grow-inventory/main.go","scripts/grow-inventory/main_test.go","scripts/grow-inventory/qualify.py","scripts/grow-inventory/verify-closeout.py"]
QUALIFIED_CODE = [".github/workflows/420grow-fast.yml",".github/workflows/420grow-r01-inventory.yml",".github/workflows/420grow-v2-fast.yml","scripts/grow-inventory/main.go","scripts/grow-inventory/main_test.go","scripts/grow-inventory/qualify.py"]
GATE = "  grow-r01-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == 'implementation/grow-r01-inventory'\n    permissions:\n      contents: read\n    uses: ./.github/workflows/420grow-r01-closeout-scope.yml\n"
EXACT_DIR = "qualification/" + QUALIFIED + "/grow-r01-exact"
RECEIPT_DIR = "qualification/" + QUALIFIED + "/grow-r01-receipts"
MANIFESTS = {EXACT_DIR: ("cee773651f2280ac938306b981a1e344ddc69f01d8c9d6231bc4b8f9aab97f94",11), RECEIPT_DIR: ("bfc92a4ea0e9c7a8999490ec766fb3f9dbb49b8e973167ebe297fa523610699f",6)}
def require(ok, message):
    if not ok:
        raise ValueError(message)
def git_bytes(*args):
    return subprocess.check_output(["git", *args])
def git(*args):
    return git_bytes(*args).decode().strip()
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
        newneeds="    needs: ["+", ".join(deps+["grow-r01-scope"])+"]"
        b=b.replace(needs[0],newneeds,1) if needs else newneeds+"\n"+b
        cond=re.search(r"^    if: (.+)$",b,re.M)
        old=cond[1] if cond else "true"
        if old.startswith("${{") and old.endswith("}}"):
            old=old[3:-2].strip()
        if not re.search(r"\b(always|failure|cancelled|success)\s*\(",old):
            old=" && ".join([f"needs.{n}.result == 'success'" for n in deps]+["("+old+")"])
        else:
            old=old.replace("success()", "("+" && ".join([f"needs.{n}.result == 'success'" for n in deps] or ["true"])+")")
        expr="always() && !cancelled() && (needs.grow-r01-scope.result == 'skipped' || (needs.grow-r01-scope.result == 'success' && needs.grow-r01-scope.outputs.isolated != 'true')) && ("+old+")"
        b=b.replace(cond[0],"    if: "+expr,1) if cond else "    if: "+expr+"\n"+b
        return "  "+name+":\n"+b
    new,n=re.subn(r"^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)",wrap,body,flags=re.M)
    require(n>0,"no jobs")
    return prefix+"\njobs:\n"+GATE+new
def changed(base,head):
    return {p.decode() for p in git_bytes("diff","--no-renames","--name-only","-z",base,head).split(b"\0") if p}
def verify(head,base):
    require(head==git("rev-parse","HEAD"),"not exact head")
    require(base==BASELINE,"base drift: reconcile before merge")
    require(git("merge-base",base,head)==base,"base not ancestor")
    git("merge-base","--is-ancestor",RECONCILED,head)
    require(changed(base,head)==set(EXPECTED),"unexpected PR paths: "+str(sorted(changed(base,head)^set(EXPECTED))))
    require(changed(PREVIOUS_BASE,RECONCILED)==set(ORIGINAL),"reconciled paths changed")
    delta=changed(AUDITED,base)
    require(len(delta)==335 and all(p.startswith(("bong-goggles/","docs/games/","docs/BONG-GOGGLES-","qualification/ca03/","commerce/web/")) or p in (".github/workflows/bong-goggles-web.yml",".github/workflows/ca03-tabletop.yml",".github/workflows/commerce-security-readiness.yml",".github/workflows/hsm-ux01-archive.yml",".github/workflows/hsm-ux01-closeout-scope.yml",".github/workflows/hsm-ux01-showcase.yml",".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml") for p in delta),"unexpected concurrent main input")
    require(not any(p.endswith(".go") or re.search(r"(^|/)go\.(mod|sum|work)$",p) for p in delta),"Go graph changed")
    for p in ORIGINAL:
        require(git("rev-parse",RECONCILED+":"+p)==git("rev-parse",head+":"+p),"qualified/admin input changed: "+p)
    for p in QUALIFIED_CODE:
        require(git("rev-parse",QUALIFIED+":"+p)==git("rev-parse",head+":"+p),"qualified code changed: "+p)
    for p in OWNERS:
        require(git_bytes("show",head+":"+p).decode()==transform(git_bytes("show",base+":"+p).decode()),"scheduler-only transform mismatch: "+p)
    reg=json.loads(pathlib.Path("docs/audit/420GROW-ACCEPTANCE-REGISTER.json").read_text())
    q=reg["r01_acceptance"]["qualification"]
    require(q["qualified_source"]==QUALIFIED and q["run_id"]==51983811933 and q["run_result"]=="SUCCESS" and q["archive_entries_verified"]==11 and q["receipt_entries_verified"]==6 and q["receipt_archive_commit"]==ARCHIVE,"evidence identity changed")
    require(reg["release"]=="NO_GO" and reg["milestones"][0]["status"]=="IN_PROGRESS","premature release/closure")
    return {"head":head,"base":base,"audited_baseline":AUDITED,"qualified_source":QUALIFIED,"exact_paths":sorted(EXPECTED),"scheduler_owners":OWNERS,"concurrent_disjoint_paths":sorted(delta),"scope":"PASS","archive_reference":ARCHIVE}
def archive_verify():
    checks=[]
    for directory,(expected,count) in MANIFESTS.items():
        manifest=git_bytes("show",ARCHIVE+":"+directory+"/SHA256SUMS")
        require(hashlib.sha256(manifest).hexdigest()==expected,"manifest mismatch")
        lines=manifest.decode().splitlines()
        require(len(lines)==count,"manifest count")
        for line in lines:
            digest,name=line.split("  ",1)
            name=name.removeprefix("./")
            require(re.fullmatch(r"[A-Za-z0-9_.-]+",name) and name!="SHA256SUMS","unexpected evidence path")
            require(hashlib.sha256(git_bytes("show",ARCHIVE+":"+directory+"/"+name)).hexdigest()==digest,"archive digest mismatch "+name)
            checks.append({"path":directory+"/"+name,"sha256":digest})
    return checks
if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("--archive",action="store_true")
    args=parser.parse_args()
    result=verify(os.environ["HEAD"],os.environ["BASE"])
    if args.archive:
        result["archived_evidence"]=archive_verify()
    print(json.dumps(result,indent=2,sort_keys=True))
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"],"a") as f:
            f.write("isolated=true\n")
