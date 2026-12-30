"""Exact-source, non-secret runtime artifact inventory."""
import argparse
import hashlib
import json
from pathlib import Path
import re

def checksum(path):
    with path.open("rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()

def inventory(root,source):
    if not re.fullmatch(r"[0-9a-f]{40}",source):raise ValueError("exact source revision required")
    root=Path(root).resolve()
    files=[]
    for path in sorted(root.rglob("*.py")):
        rel=path.relative_to(root)
        if rel.parts[0] in ("tests","web","release") or "__pycache__" in rel.parts:continue
        if path.is_symlink():raise ValueError("runtime symlink not admitted")
        files.append({"path":rel.as_posix(),"bytes":path.stat().st_size,"sha256":checksum(path)})
    for rel in ("deploy/requirements-postgres.txt","web/dist/asset-manifest.json"):
        path=root/rel
        files.append({"path":rel,"bytes":path.stat().st_size,"sha256":checksum(path)})
    frontend=json.loads((root/"web/dist/asset-manifest.json").read_text())
    if frontend.get("sourceSha")!=source:raise ValueError("frontend and backend source differ")
    seen=set();dist=(root/"web/dist").resolve()
    for row in frontend["files"]:
        rel=Path(row["path"])
        if rel.is_absolute() or ".." in rel.parts or rel.as_posix() in seen:raise ValueError("invalid frontend asset path")
        seen.add(rel.as_posix())
        path=dist/rel
        if dist not in path.resolve().parents:raise ValueError("frontend asset escapes root")
        if path.is_symlink() or not path.is_file() or path.stat().st_size!=row["bytes"] or checksum(path)!=row["sha256"]:raise ValueError("frontend asset mismatch")
    actual={p.relative_to(dist).as_posix() for p in dist.rglob("*") if p.is_file()}-{"asset-manifest.json"}
    if actual!=seen:raise ValueError("frontend asset inventory incomplete")
    return {"schema":"doobtube-backend-build-v1","sourceSha":source,"runtime":"private-loopback","files":files}

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--source",required=True);p.add_argument("--root",required=True);p.add_argument("--manifest",required=True);p.add_argument("--verify",action="store_true")
    args=p.parse_args()
    actual=inventory(args.root,args.source)
    path=Path(args.manifest)
    if args.verify:
        if json.loads(path.read_text())!=actual:raise ValueError("runtime manifest mismatch")
    else:
        path.write_text(json.dumps(actual,indent=2,sort_keys=True)+"\n")
    print("DoobTube exact-source runtime manifest verified" if args.verify else "DoobTube exact-source runtime manifest generated")
if __name__=="__main__":main()
