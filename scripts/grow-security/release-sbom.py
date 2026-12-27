#!/usr/bin/env python3
"""Generate release SBOM from verified binary build metadata and static artifacts."""
import hashlib
import json
import pathlib
import re
import subprocess
import sys
import urllib.parse

root = pathlib.Path(sys.argv[1])
source = sys.argv[2]
output = pathlib.Path(sys.argv[3])
def require(ok, why):
    if not ok:
        raise ValueError(why)
def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()
def purl(name, version):
    return "pkg:golang/" + urllib.parse.quote(name, safe="/") + "@" + urllib.parse.quote(version, safe=".")
def tool(cmd):
    return subprocess.check_output(cmd, text=True).strip()
require(re.fullmatch("[0-9a-f]{40}", source), "source identity")
go = tool(["go", "env", "GOVERSION"])
node = tool(["node", "--version"])
require(go == "go1.26.12" and node == "v22.22.0", "toolchain drift")
manifest = json.loads(pathlib.Path("grow/web/package.json").read_text())
lock = json.loads(pathlib.Path("grow/web/package-lock.json").read_text())
for field in ("dependencies", "devDependencies", "optionalDependencies", "peerDependencies"):
    require(not manifest.get(field) and not lock["packages"][""].get(field), "unreviewed frontend dependency")
require(set(lock["packages"]) == {""} and lock["lockfileVersion"] == 3, "frontend lock drift")
components = {}
edges = {}
app = "420Grow@" + source
toolchain = "go-toolchain@" + go
components[toolchain] = {"type": "framework", "bom-ref": toolchain, "name": "Go toolchain and standard library", "version": go}
edges[toolchain] = []
edges[app] = []
for name in ("grow-public", "grow-private", "grow-notification-worker"):
    artifact = root / name
    info = tool(["go", "version", "-m", str(artifact)])
    (output.parent / (name + "-build-info.txt")).write_text(info + "\n")
    require(go in info.splitlines()[0], "binary toolchain mismatch")
    ref = name + "@" + source
    components[ref] = {"type": "application", "bom-ref": ref, "name": name, "version": source,
                       "hashes": [{"alg": "SHA-256", "content": sha(artifact)}]}
    edges[ref] = [toolchain]
    edges[app].append(ref)
    for line in info.splitlines()[1:]:
        cols = line.strip().split("\t")
        if cols[0] == "=>":
            raise ValueError("unapproved module replacement")
        if cols[0] != "dep":
            continue
        require(len(cols) == 4 and cols[3].startswith("h1:"), "unverified module")
        _, module, version, checksum = cols
        dep = purl(module, version)
        components[dep] = {"type": "library", "bom-ref": dep, "name": module, "version": version, "purl": dep,
                           "properties": [{"name": "go:module-checksum", "value": checksum}]}
        edges[dep] = []
        edges[ref].append(dep)
web = "grow-web@" + source
components[web] = {"type": "application", "bom-ref": web, "name": manifest["name"], "version": manifest["version"],
                   "properties": [{"name": "build:node-version", "value": node},
                                  {"name": "build:lock-sha256", "value": sha(pathlib.Path("grow/web/package-lock.json"))}]}
edges[app].append(web)
edges[web] = []
for f in sorted((root / "web").rglob("*")):
    if not f.is_file():
        continue
    rel = f.relative_to(root).as_posix()
    ref = rel + "@" + source
    components[ref] = {"type": "file", "bom-ref": ref, "name": rel, "hashes": [{"alg": "SHA-256", "content": sha(f)}]}
    edges[web].append(ref)
    edges[ref] = []
require(len(edges[web]) == 11, "static build artifact set drift")
bom = {"bomFormat": "CycloneDX", "specVersion": "1.5", "version": 1,
       "metadata": {"component": {"type": "application", "bom-ref": app, "name": "420Grow", "version": source}},
       "components": [components[k] for k in sorted(components)],
       "dependencies": [{"ref": k, "dependsOn": sorted(set(v))} for k, v in sorted(edges.items())]}
output.write_text(json.dumps(bom, indent=2) + "\n")
print("PASS: CycloneDX 1.5 release SBOM from actual binaries and static build; components:", len(components))
