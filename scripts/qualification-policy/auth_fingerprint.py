"""Fingerprint auth qualification inputs, including shared compiled production code."""
import hashlib
import subprocess
import sys
from dependency_scope import owner

def included(path, lane='security'):
    if owner(path) == "backgammon-evidence":
        return False
    if lane == "browser" and path.startswith(("services/", "cmd/")):
        return False
    if lane == "social" and path.endswith("_test.go") and owner(path) != "shared-or-unknown":
        return False
    if lane == "social" and path.startswith("services/bong-goggles-account-social/") and path.endswith("_test.go") and path.split("/")[-1].startswith("classic_"):
        return False
    if path.startswith(("scripts/qualification-policy/", ".github/workflows/auth-8-", ".github/workflows/qualification-dependency-", "services/420id/", "cmd/420id/", "cmd/bong-goggles-social/", "services/bong-goggles-account-social/")) or path in ("go.mod", "go.sum"):
        # Keep all compiled dependencies, including game tests for the full security lane.
        return True
    if path.startswith("bong-goggles/web/"):
        return not owner(path).endswith("-art") and (owner(path) == "shared-or-unknown" or any(s in path for s in ("session", "auth", "account", "security", "activation")))
    # Unknown repository-level build dependencies are conservatively included.
    return not path.startswith(("docs/", "evidence/", "qualification/"))

def fingerprint(lane='security'):
    digest=hashlib.sha256()
    for entry in subprocess.check_output(["git","ls-tree","-r","-z","HEAD"]).split(b"\0"):
        if entry and included(entry.split(b"\t",1)[1].decode("utf-8","surrogateescape"), lane):
            digest.update(entry+b"\0")
    return digest.hexdigest()

if __name__ == "__main__":
    lane=sys.argv[1] if len(sys.argv)>1 else 'security'
    if lane not in ('security','social','browser'): raise ValueError('invalid lane')
    print(fingerprint(lane))
