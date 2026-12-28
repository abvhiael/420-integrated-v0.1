"""TB-07 exact-source gate: original tests retained; unknown delta fails closed."""
import hashlib
import io
import json
import os
import subprocess
import zipfile

BASELINE = "16e5ce305486b774144a09ab8a79a6e786f963df"
INTEGRATION = "86674470c4f9c13a0a1312a0a559086a68d12b62"
QUALIFIED = "d69c3c787d5061c8392cdc42c6994040d0c427fd"
ADAPTER = "da29371ce00782736fe57429fa3017628198ac9b"
ARCHIVED = "ca73c478d95b5a21a063fcb555b5c3e2c967eccb"
ROOT = "qualification/tb07/final/"
VERIFIER = "qualification/tb07/verify-closeout.py"

def git(*args):
    return subprocess.check_output(["git", *args])

def read(ref, path):
    return git("show", ref + ":" + path)

def blob(ref, path):
    return git("rev-parse", ref + ":" + path).decode().strip()

def changes(a, b):
    return {os.fsdecode(x) for x in git("diff", "--no-renames", "--name-only", "-z", a, b).split(b"\0") if x}

def ancestor(a, b):
    git("merge-base", "--is-ancestor", a, b)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def verify():
    base, head = (os.environ[k] for k in ("BASE", "HEAD"))
    assert os.environ["EVENT"] == "pull_request"
    assert os.environ["HEAD_REF"] == "implementation/tb-07-multiplayer"
    assert git("rev-parse", "HEAD").decode().strip() == head
    for ref in (INTEGRATION, QUALIFIED, ADAPTER, ARCHIVED):
        ancestor(ref, head)
    ancestor(BASELINE, base)
    merge_base = git("merge-base", base, head).decode().strip()
    ancestor(BASELINE, merge_base)
    expected = changes(BASELINE, INTEGRATION) - {VERIFIER}
    assert len(expected) == 82, expected
    assert changes(merge_base, head) == expected | {VERIFIER}
    advanced = changes(BASELINE, base)
    assert not advanced & (expected | {VERIFIER}), advanced & expected
    # Only concurrent A Bud's Life artwork/records and isolated 420Hz service/records
    # can advance main without requiring a refreshed integration decision.
    assert all(p.startswith(("bong-goggles/web/assets/games/a-buds-life/",
        "docs/games/a-buds-life/", "qualification/abl-gfx03/",
        "hz/service/", "docs/audit/420hz-r01/",
        "docs/audit/420HZ-TESTNET-DEFERRED-INTEGRATION-ROADMAP.md")) for p in advanced), advanced
    for path in expected:
        assert blob(head, path) == blob(INTEGRATION, path), path
    # Preserve the entire qualified backend, rule engine and dependency trees.
    git("diff", "--exit-code", QUALIFIED, head, "--", "services/bong-goggles-account-social",
        "cmd/bong-goggles-social", "packages/tarabish", "go.mod", "go.sum")
    git("diff", "--exit-code", ADAPTER, head, "--", "packages/tarabish",
        "services/bong-goggles-account-social/classic_tarabish.go",
        "services/bong-goggles-account-social/classic_tarabish_bots.go",
        "services/bong-goggles-account-social/classic_tarabish_test.go")
    inventory = json.loads(read(head, ROOT + "PR-SCOPE-INVENTORY.json"))
    assert inventory["scannedPRWorkflows"] == 614
    assert len(inventory["guardedWorkflows"]) == 50
    assert set(inventory["guardedWorkflows"]) == {p for p in expected if p.startswith(".github/workflows/")} - {".github/workflows/tb07-closeout-scope.yml", ".github/workflows/hz-r02-resource-scope.yml"}
    for path in inventory["guardedWorkflows"]:
        raw = read(head, path).decode()
        if path in (".github/workflows/resource-protocol-audit.yml", ".github/workflows/resource-8a8-capacity-manifest.yml"):
            assert "uses: ./.github/workflows/hz-r02-resource-scope.yml" in raw and "implementation/tb-07-multiplayer" in raw, path
        else:
            assert "uses: ./.github/workflows/tb07-closeout-scope.yml" in raw, path
    receipt = json.loads(read(head, ROOT + "RECEIPT.json"))
    assert receipt["status"] == "QUALIFIED_INTEGRATION_PENDING" and receipt["productionActivated"] is False
    specs = {"adapter": (18023870139,52227842680,ADAPTER,"1007b2c03f7f889ace660fad9e1fb50076dbe680404c944ba2c91c2e7df51d47",7),
             "postgres": (18023037528,52228741747,QUALIFIED,"9f2ac753a1f881266106146aa7e257ae5ab1d77f7654750de9be0248fb73071a",5)}
    assert len(receipt["artifacts"]) == 2
    for record in receipt["artifacts"]:
        name = record["name"]
        artifact,run,source,digest,count = specs.pop(name)
        assert (record["artifact"],record["run"],record["source"],record["sha256"]) == (artifact,run,source,digest)
        p = ROOT + name + ".zip"
        raw = read(head,p)
        assert sha(raw) == digest and len(raw) == record["bytes"]
        assert blob(head,p) == blob(ARCHIVED,p) == record["gitBlob"]
        with zipfile.ZipFile(io.BytesIO(raw)) as z:
            assert z.testzip() is None
            assert z.read("SOURCE").decode().strip() == source
            members = {}
            for line in z.read("SHA256SUMS").decode().splitlines():
                digest_, n = line.split(maxsplit=1)
                n = n.removeprefix("./")
                assert n not in members and sha(z.read(n)) == digest_
                members[n] = digest_
            assert len(members) == count and members == record["members"]
            assert set(members) == set(z.namelist()) - {"SHA256SUMS"}
            if name == "adapter":
                r = json.loads(z.read("parity.log"))
                assert r["status"] == "PASS" and r["commands"] == 235 and r["projections"] == 940
            else:
                log = z.read("postgres.log").decode()
                assert log.count("TB07 MATRIX PASS mask=") == 5
                for marker in ("TIMEOUT PASS","PROCESS RESTART PASS","CONCURRENT ACTION PASS",
                               "IDLE ABANDONMENT AND PRESENCE PASS","EXPIRED PRIVATE INVITATION PASS"):
                    assert "TB07 " + marker in log
                assert "--- PASS: TestTB07ActivationFailClosed" in z.read("activation.log").decode()
    assert not specs
    print("TB-07 PASS: 82 integration paths, 50 guarded workflows, two original ZIPs and 12 checksums; retained backend and JS parity qualification")

if __name__ == "__main__":
    verify()
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"], "a") as f:
            f.write("isolated=true\n")
