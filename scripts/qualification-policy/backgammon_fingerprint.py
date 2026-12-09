"""Fingerprint qualified source and dependency blobs, not evidence or commit IDs."""
import hashlib
import subprocess
import sys
from dependency_scope import classify
def fingerprint(scope, ref="HEAD"):
    raw=subprocess.check_output(["git","ls-tree","-r","-z",ref])
    digest=hashlib.sha256()
    for entry in raw.split(b"\0"):
        if not entry:
            continue
        meta,path=entry.split(b"\t",1)
        name=path.decode("utf-8","surrogateescape")
        if name.startswith(("bong-goggles/web/","services/bong-goggles-account-social/","cmd/bong-goggles-social/","scripts/qualification-policy/",".github/workflows/bg-backgammon-", ".github/workflows/qualification-dependency-")) or name in ("go.mod","go.sum"):
            # The integration lane builds the shared service and consumes real browser assets.
            # Include every tracked service/command file even if another game owns it;
            # the shared Go package is compiled together and fixtures use shared migrations.
            if scope in classify([name])[0] or (scope == "backgammon-integration" and name.startswith(("services/bong-goggles-account-social/", "cmd/bong-goggles-social/"))):
                digest.update(entry+b"\0")
    return digest.hexdigest()

if __name__ == "__main__":
    print(fingerprint(sys.argv[1]))
