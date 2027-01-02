"""Stage only the canonical native Pay contracts and their exact import closure."""
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess
import sys

repo=Path(__file__).resolve().parents[2]
dest=Path(sys.argv[1]).resolve()
seen={}
def copy(path):
    path=path.resolve()
    rel=path.relative_to(repo).as_posix()
    if rel in seen:return
    if not rel.startswith("contracts/") or path.suffix!=".sol":raise ValueError("invalid source import")
    data=path.read_bytes()
    seen[rel]={"gitBlob":subprocess.check_output(["git","hash-object",str(path)],cwd=repo,text=True).strip(),
               "sha256":hashlib.sha256(data).hexdigest()}
    out=dest/rel
    out.parent.mkdir(parents=True,exist_ok=True)
    out.write_bytes(data)
    content=re.sub(r'/\*.*?\*/|//[^\n]*','',data.decode(),flags=re.S)
    for item in re.finditer(r'\bimport\b[^;]*?["\']([^"\']+)["\']\s*;',content,re.S):
        if not item.group(1).startswith("."):raise ValueError("external import")
        copy(path.parent/item.group(1))
for p in ["contracts/src/apps/ProtocolRegistry.sol","contracts/src/pay/PaymentRouter420.sol",
          "contracts/src/pay/RefundManager420.sol","contracts/test/helpers/GenesisMocks420.sol"]:
    copy(repo/p)
shutil.copyfile(repo/"contracts/foundry.toml",dest/"contracts/foundry.toml")
Path(sys.argv[2]).write_text(json.dumps({"scope":"canonical native Pay and exact imports; test-only Genesis helpers", "files":seen},indent=2)+"\n")
print("Scoped Solidity sources:",len(seen))
