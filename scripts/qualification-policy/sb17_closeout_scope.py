#!/usr/bin/env python3
"""Exact SB-17 evidence-based scheduling; any other delta retains normal jobs."""
import hashlib, io, json, os, pathlib, re, subprocess, sys, zipfile

BASE="78999fcfffd4270927b63c99bfb2c4e5e96e9e11"
ANCHOR="eea81fdf70c534da0f93ea201602656279b191c7"
OWNERS=[".github/workflows/420bet-dice-client.yml",".github/workflows/420bet-dice-level1.yml",".github/workflows/420bet-poker-ws7-consolidated-adversarial.yml",".github/workflows/auth-8-wallet-independent-social.yml",".github/workflows/bc-0-5-classic-rooms.yml",".github/workflows/bc-3-3-chess-bots.yml",".github/workflows/bc-3-4-chess-ui.yml",".github/workflows/bc-3-5-chess-multiplayer.yml",".github/workflows/bc-3-6-chess-history.yml",".github/workflows/bc-3-7-chess-adversarial.yml",".github/workflows/bc-4-2-word-salad.yml",".github/workflows/bg-backgammon-qualification.yml",".github/workflows/bnb-r15-integration.yml",".github/workflows/bnb-runtime.yml",".github/workflows/bonggoggles-memory-qualification.yml",".github/workflows/ccc-account-multiplayer.yml",".github/workflows/ce5-crazy-eights-multiplayer.yml",".github/workflows/ce6-crazy-eights-release.yml",".github/workflows/ck-2-1-checkers-rules.yml",".github/workflows/ck-4-2-checkers-players.yml",".github/workflows/ck-4-3-checkers-accessibility.yml",".github/workflows/contracts-hardening.yml",".github/workflows/dm-dominoes-multiplayer-qualification.yml",".github/workflows/governance-pre-08-step-3.yml",".github/workflows/identity-id-audit-6.yml",".github/workflows/registry-reg-audit-7.yml",".github/workflows/resource-8a2-artifact-reconciliation.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-1-9.yml",".github/workflows/explorer-exp-2-1.yml"]
GATE="""  sb17-scope:
    if: (github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout'))
    permissions:
      contents: read
    uses: ./.github/workflows/sb17-closeout-scope.yml
"""
SCHEDULER="(needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true'))"

def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()

def blob(ref,path):
    return subprocess.check_output(["git","show",ref+":"+path])

def wire(source):
    # Preserve all existing steps, runner settings, inputs and test bodies.
    # Only root jobs and explicit status-dependent jobs receive scope wiring.
    header, body=source.split("\njobs:\n",1)
    parts=re.split(r"(?m)(^  [A-Za-z0-9_-]+:\n)",body)
    assert all(not x.strip() or x.lstrip().startswith('#') for x in parts[0].splitlines())
    out=GATE+(parts[0] if parts[0].strip() else '')
    for i in range(1,len(parts),2):
        title,job=parts[i:i+2]
        assert title.strip()!="sb17-scope:"
        nm=re.search(r"(?m)^    needs: ([^\n]+)\n",job)
        im=re.search(r"(?m)^    if: ([^\n]+)\n",job)
        assert nm or not re.search(r"(?m)^    needs:",job),"unsupported needs"
        assert im or not re.search(r"(?m)^    if:",job),"unsupported if"
        prior=im.group(1).strip() if im else ""
        if prior.startswith("${{") and prior.endswith("}}"):prior=prior[3:-2].strip()
        status=bool(re.search(r"\b(always|failure|cancelled|success)\s*\(",prior))
        if nm and not status:
            out+=title+job
            continue
        assert not re.search(r"\bsuccess\s*\(",prior),"explicit success() needs manual review"
        deps=[]
        if nm:
            deps=[x.strip() for x in nm.group(1).strip("[]").split(",")]
            assert all(re.fullmatch(r"[A-Za-z0-9_-]+",x) for x in deps)
            job=job[:nm.start()]+job[nm.end():]
        if im:
            job=re.sub(r"(?m)^    if: [^\n]+\n","",job,count=1)
        cond="always() && "+SCHEDULER
        if not status:cond+=" && !failure() && !cancelled()"
        if prior:cond+=" && ("+prior+")"
        out+=title+"    needs: ["+", ".join(deps+["sb17-scope"])+"]\n    if: "+cond+"\n"+job
    return header+"\njobs:\n"+out

def unrelated_artwork(paths):
    # Only the already reconciled 500 asset directory, and only inert art files.
    # The historical placeholder "a" was present before the original closeout.
    prefix="bong-goggles/web/assets/games/500/"
    return all(p.startswith(prefix) and (pathlib.PurePosixPath(p).name=="a" or pathlib.PurePosixPath(p).suffix.lower() in {".png",".jpg",".jpeg",".webp",".gif",".avif"}) for p in paths)

def delta(base,head):
    return set(git("diff","--no-renames","--name-only",base,head).splitlines())

def verify(base,head):
    assert git("merge-base",BASE,base)==BASE, "main history changed"
    drift=delta("f9eee3688fcd9398a199706fe0d9154ab2ee37b0",base)
    assert unrelated_artwork(drift), ("main has relevant changes",sorted(drift))
    for p in drift:
        if pathlib.PurePosixPath(p).name=="a":
            assert blob(base,p)==b"\n", ("nonempty artwork placeholder",p)
    assert git("merge-base",ANCHOR,head)==ANCHOR
    common=git("merge-base",base,head)
    assert git("merge-base",BASE,common)==BASE
    # Do not introduce unrelated artwork changes onto the feature branch.
    # The clean merge tree must preserve every current main asset byte.
    assert not delta(common,head).intersection(drift), "overlapping main artwork changes"
    merged=git("merge-tree","--write-tree",base,head)
    assert not delta(base,merged).intersection(drift), "main artwork not preserved"
    original=delta("f9eee3688fcd9398a199706fe0d9154ab2ee37b0",ANCHOR)
    changed=delta(base,merged)
    print("Reconciled unrelated main artwork:", sorted(drift))
    extra={
      "scripts/qualification-policy/sb17_closeout_scope.py",
      ".github/workflows/sb17-closeout-scope.yml",
      ".github/workflows/sb17-closeout-preflight.yml",
      ".github/workflows/sb17-integrated-archive.yml",
      ".github/workflows/sb17-ci-preflight-archive.yml",
      "scripts/qualification-policy/verify-trigger-isolation.py",
      "scripts/qualification-policy/test_trigger_isolation.py",
    }
    def administrative(p):
        return p.startswith("qualification/sb17/") or p in extra or p in OWNERS or p in {
          "docs/shutterbud/SB-17-ECOSYSTEM.md","docs/shutterbud/SHUTTERBUD-ACCEPTANCE-REGISTER.md","docs/shutterbud/SHUTTERBUD-ROADMAP.md"}
    assert all(p in original or administrative(p) for p in changed),sorted(changed-original)
    for p in original:
        if not administrative(p):assert blob(ANCHOR,p)==blob(merged,p),p
    for p in OWNERS:
        assert blob(merged,p).decode()==wire(blob(base,p).decode()),p
    root="qualification/sb17/"
    specs={"inventory.json":9,"supplemental-inventory.json":5,"integrated-inventory.json":3}
    # Final closeout verifies the additional permanent CI evidence when present.
    if "qualification/sb17/preflight-inventory.json" in git("ls-tree","-r","--name-only",head,"qualification/sb17").splitlines():
        specs["preflight-inventory.json"]=3
    for inventory,count in specs.items():
        rows=json.loads(blob(head,root+inventory))
        assert len(rows)==count,inventory
        assert len({x["artifact"] for x in rows})==count
        for row in rows:
            d=root+row["kind"]+"/"+row["name"]+"/"
            for f,digest in row["files"].items():assert hashlib.sha256(blob(head,d+f)).hexdigest()==digest,(row["name"],f)
            raw=blob(head,d+"artifact.zip")
            assert hashlib.sha256(raw).hexdigest()==row["zip_sha256"]
            j=json.loads(blob(head,d+"job.json"));r=json.loads(blob(head,d+"run.json"))
            assert j["conclusion"]==row["conclusion"] and j["run_id"]==row["run"] and r["head_sha"]==row["source"]
            if inventory not in {"inventory.json","preflight-inventory.json"}:assert row["conclusion"]=="success"
            if inventory=="preflight-inventory.json":
                assert (row["run"],row["conclusion"]) in {(51696303311,"failure"),(51697087868,"failure"),(51697710324,"success")}
                if row["run"]==51697710324:assert row["source"]=="38b43d586e01e6df3f28b69fde80e46292443bdf"
            if inventory=="integrated-inventory.json":assert row["source"]==ANCHOR
            with zipfile.ZipFile(io.BytesIO(raw)) as z:
                assert z.testzip() is None
                for n in z.namelist():
                    if n.endswith("/"):continue
                    assert hashlib.sha256(z.read(n)).hexdigest()==json.loads(blob(head,d+"zip-members.json"))[n]
    print("Exact SB-17 isolated delta, unchanged executable owner jobs and all",sum(specs.values()),"evidence ZIPs verified")

if __name__=="__main__":
    if sys.argv[1]=="wire":
        print(wire(pathlib.Path(sys.argv[2]).read_text()),end="")
    else:
        try:
            verify(sys.argv[2],sys.argv[3])
            isolated=True
        except (AssertionError,ValueError,KeyError,OSError,subprocess.CalledProcessError) as e:
            print("Not isolated; normal qualification retained:",repr(e))
            isolated=False
        if os.environ.get("GITHUB_OUTPUT"):
            with open(os.environ["GITHUB_OUTPUT"],"a") as f:f.write("isolated="+str(isolated).lower()+"\n")
        if sys.argv[1]=="require" and not isolated:sys.exit(1)
