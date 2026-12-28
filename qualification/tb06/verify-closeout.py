"""TB-06 retained exact-source integration gate; fail closed on any unknown delta."""
import hashlib
import io
import json
import os
import pathlib
import subprocess
import zipfile

BASELINE = "8afb316443965575b4df0fdec0afa386aae867f0"
INTEGRATION = "d5a23486a8bac49ccac3a7e01a4023d9669130be"
QUALIFIED = "4675eaa6eb76db83bf45f3a16147a0eaee3b5e72"
ARCHIVED = "a7cf20c64fe01ec6c9c23cd6d0a6218c851c7431"
ROOT = "qualification/tb06/final/"
VERIFIER = "qualification/tb06/verify-closeout.py"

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
    base, head, event = (os.environ[k] for k in ("BASE", "HEAD", "EVENT"))
    assert event in ("pull_request", "push")
    assert git("rev-parse", "HEAD").decode().strip() == head
    ancestor(BASELINE, base)
    ancestor(INTEGRATION, head)
    ancestor(QUALIFIED, head)
    ancestor(ARCHIVED, head)
    advanced = changes(BASELINE, base)
    assert all(p.startswith("bong-goggles/web/assets/games/a-buds-life/") for p in advanced), advanced
    actual_base = git("merge-base", base, head).decode().strip()
    ancestor(BASELINE, actual_base)
    expected = changes(BASELINE, INTEGRATION)
    assert len(expected) == 78
    assert changes(actual_base, head) == expected | {VERIFIER}
    assert not advanced & expected
    for path in expected:
        assert blob(head, path) == blob(INTEGRATION, path), path
    pins = read(head, ROOT + "source-blobs.txt").decode().splitlines()
    assert len(pins) == 17
    for line in pins:
        entry, path = line.split("\t", 1)
        mode, typ, digest = entry.split()
        assert mode == "100644" and typ == "blob"
        assert blob(QUALIFIED, path) == blob(head, path) == digest, path
    # No change to the qualified engine/AI/tabletop or its artwork dependencies.
    for path in ("packages/tarabish/engine.mjs", "packages/tarabish/ai.mjs",
                 "bong-goggles/web/assets/games/tarabish",
                 "bong-goggles/web/core/tarabish-art.js",
                 "bong-goggles/web/scripts/tarabish-art-publish.mjs",
                 "bong-goggles/web/package.json", "bong-goggles/web/package-lock.json"):
        assert blob(QUALIFIED, path) == blob(head, path), path
    raw = read(head, ROOT + "original.zip")
    assert blob(head, ROOT + "original.zip") == blob(ARCHIVED, ROOT + "original.zip")
    assert sha(raw) == "3f8b500d804381ebf61428b30fb63d9f30cf54ee21096cc40cf43286a6e7cbf3"
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        sums = z.read("SHA256SUMS")
        assert sums == read(head, ROOT + "SHA256SUMS")
        members = {}
        for line in sums.decode().splitlines():
            digest, path = line.split(maxsplit=1)
            path = path.removeprefix("./")
            assert path not in members and sha(z.read(path)) == digest
            members[path] = digest
        assert len(members) == 11
        assert set(members) == {n for n in z.namelist() if not n.endswith("/")} - {"SHA256SUMS"}
        for path in ("LOCAL.json", "BROWSER.json", "SOURCE", "source-blobs.txt", "scope.txt", "catalogue-default.log"):
            assert z.read(path) == read(head, ROOT + path)
        assert z.read("SOURCE").decode().strip() == QUALIFIED
        local, browser = (json.loads(z.read(n)) for n in ("LOCAL.json", "BROWSER.json"))
        assert local["status"] == browser["status"] == "PASS"
        assert local["checks"] == 1184 and local["commands"] == 785 and local["reloads"] == 27
        assert browser["checks"] == 114 and browser["match"]["commands"] == 242
        assert browser["browserErrors"] == browser["externalRequests"] == []
    receipt = json.loads(read(head, ROOT + "RECEIPT.json"))
    assert receipt["qualifiedSource"] == QUALIFIED and receipt["runId"] == 52218096330
    assert receipt["verifiedMembers"] == 11 and receipt["productionActivated"] is False
    assert receipt["artifactSHA256"] == sha(raw)
    print("TB-06 PASS: 78 pinned integration paths; 17 source blobs; 11 archive members; retained local and Chromium qualification")
    with open(os.environ["GITHUB_OUTPUT"], "a") as f:
        f.write("isolated=true\n")

if __name__ == "__main__":
    verify()
