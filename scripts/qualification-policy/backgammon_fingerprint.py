"""Fingerprint qualified source and dependency blobs, not evidence or commit IDs."""
import hashlib
import subprocess
import sys
from dependency_scope import classify
scope=sys.argv[1]
raw=subprocess.check_output(["git","ls-tree","-r","-z","HEAD"])
digest=hashlib.sha256()
for entry in raw.split(b"\0"):
    if not entry:
        continue
    meta,path=entry.split(b"\t",1)
    name=path.decode("utf-8","surrogateescape")
    if name.startswith(("bong-goggles/web/","services/bong-goggles-account-social/","scripts/qualification-policy/",".github/workflows/bg-backgammon-", ".github/workflows/qualification-dependency-")) or name in ("go.mod","go.sum"):
        if scope in classify([name])[0]:
            digest.update(entry+b"\0")
print(digest.hexdigest())
