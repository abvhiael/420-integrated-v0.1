"""Fingerprint auth qualification inputs, including shared compiled production code."""
import hashlib
import subprocess
from dependency_scope import owner

def included(path):
    if owner(path) == "backgammon-evidence":
        return False
    if path.startswith(("scripts/qualification-policy/", ".github/workflows/auth-8-", ".github/workflows/qualification-dependency-", "services/420id/", "cmd/420id/", "cmd/bong-goggles-social/", "services/bong-goggles-account-social/")) or path in ("go.mod", "go.sum"):
        # Keep all compiled dependencies, including game tests for the full security lane.
        return True
    if path.startswith("bong-goggles/web/"):
        return not owner(path).endswith("-art") and (owner(path) == "shared-or-unknown" or any(s in path for s in ("session", "auth", "account", "security", "activation")))
    # Unknown repository-level build dependencies are conservatively included.
    return not path.startswith(("docs/", "evidence/", "qualification/"))

def fingerprint():
    digest=hashlib.sha256()
    for entry in subprocess.check_output(["git","ls-tree","-r","-z","HEAD"]).split(b"\0"):
        if entry and included(entry.split(b"\t",1)[1].decode("utf-8","surrogateescape")):
            digest.update(entry+b"\0")
    return digest.hexdigest()

if __name__ == "__main__":
    print(fingerprint())
