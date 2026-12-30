#!/usr/bin/env python3
"""DT-R20 repository evidence reconciliation. No network, deployment or secrets."""
import argparse
import hashlib
import json
import re
import subprocess
import zipfile
from pathlib import Path

SHA = re.compile(r"^[0-9a-f]{40}$")
DIGEST = re.compile(r"^[0-9a-f]{64}$")
ROOT = Path(__file__).resolve().parents[2]
MERGES = [
    "70a9f7a8438f83602b0ecb571fbedc1733d789ed",
    "920de3c5a2a76bcf6b77b34389ef595c64142cfd",
    "920de3c5a2a76bcf6b77b34389ef595c64142cfd",
    "019ce55f27d727d35564b7febecb0c7a7c6f04a8",
    "019ce55f27d727d35564b7febecb0c7a7c6f04a8",
    "326066fd07192a5532fee8a4d6afa42f45fcca99",
    "6b688c04cfdc2ad9c0b5824c5fae6306990f33e8",
    "ce2e4385321f5061fede9dd7a9aa9887f90e831e",
    "172cbde9ed17f116138b4abb671a3a97b92e964a",
    "15b89a80fda551e38537d342fda230dccb45421c",
    "dfd4fe13e97da533d4287843c3bdc34886a1c45f",
    "995542ce3747fd098e242bf00bf1ecc8800f6b0c",
    None,
    "c0e2aaf2cc4a241acf40bc6ad447fe8b2d0b7e9a",
    "a097cade63a3ab03b37b2a6d3864579345e57658",
    "96d02232c5ee3be4a94a657e06773955b9db9b88",
    "949b3a97fffd607fd9e88e64eeb53822828f8c52",
    "5bba9540b14205fa37b3c9707006c2244870250f",
    "c73c03326b31188503094eb5895665e7a3deeec9",
]
SOURCE_KEYS = {"source", "source_sha", "qualified_source", "qualified_final", "qualified_code",
               "qualified_production_source", "qualified_media_source", "qualified_application_browser_source",
               "backend_qualified_code", "retained_backend_source", "last_qualification_source",
               "qualified_branch", "qualified_candidate", "candidate", "build_source",
               "corrective_test_source", "previous_source", "original_source_sha", "latest_qualified_source"}

def git(*args, check=True):
    return subprocess.run(["git", *args], cwd=ROOT, check=check, stdout=subprocess.PIPE, stderr=subprocess.PIPE)

def read(path):
    return json.loads(path.read_text(encoding="utf-8"))

def objects(value):
    if isinstance(value, dict):
        yield value
        for item in value.values():
            yield from objects(item)
    elif isinstance(value, list):
        for item in value:
            yield from objects(item)

def hash_file(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()

def ancestor(revision, source):
    return bool(SHA.fullmatch(revision)) and git("merge-base", "--is-ancestor", revision, source, check=False).returncode == 0

def existing_commit(revision):
    return bool(SHA.fullmatch(revision)) and git("cat-file", "-e", revision+"^{commit}", check=False).returncode == 0

def row_hash(row):
    v = row.get("sha256") or row.get("digest")
    if isinstance(v, str):
        v = v.removeprefix("sha256:")
        if DIGEST.fullmatch(v):
            return v
    return None

def row_source(row):
    return next((row[k] for k in ("source", "source_sha", "qualified_source", "candidate")
                 if isinstance(row.get(k), str) and SHA.fullmatch(row[k])), None)

def git_blob_at(source, path):
    r = git("rev-parse", source+":"+path, check=False)
    return r.stdout.decode().strip() if r.returncode == 0 else None

def check_archive(p, rows, sums, source, merge, errors):
    rel = p.relative_to(ROOT).as_posix()
    data = p.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    identity = blob(data)
    matches = []
    for row in rows:
        path = row.get("path")
        name = row.get("name")
        recorded_blob = row.get("git_blob") or row.get("blob_sha")
        if ((isinstance(path, str) and (path == rel or path == p.name))
            or (isinstance(name, str) and (name == p.name or
                                           (p.name == "original.zip" and name == p.parent.name)))
            or recorded_blob == identity):
            if row_hash(row):
                matches.append(row)
    expected = {row_hash(r) for r in matches}
    expected.update(sums.get(rel, set()))
    if expected and digest not in expected:
        errors.append("archive digest mismatch: "+rel)
    for row in matches:
        v = row.get("git_blob") or row.get("blob_sha")
        if isinstance(v, str) and SHA.fullmatch(v) and v != identity:
            errors.append("archive blob mismatch: "+rel)
    historical = git_blob_at(merge, rel) if merge else None
    if not expected and historical != identity:
        errors.append("archive has neither retained checksum nor matching merge blob: "+rel)
    embedded = set()
    with zipfile.ZipFile(p) as z:
        bad = z.testzip()
        if bad:
            errors.append("archive CRC mismatch: "+rel)
        for n in z.namelist():
            name = Path(n).name.lower().replace("_", "-")
            if name in {"source.txt","source-sha.txt","source-sha","source-sha256.txt"}:
                if z.getinfo(n).file_size < 1024:
                    value = z.read(n).decode("utf-8", errors="replace").strip()
                    if SHA.fullmatch(value):
                        embedded.add(value)
    expected_sources = {v for r in matches if (v := row_source(r))}
    if embedded and expected_sources and not embedded.intersection(expected_sources):
        errors.append("archive source mismatch: "+rel)
    return {"path":rel, "bytes":len(data), "sha256":digest, "git_blob":identity,
            "checksum_basis":"retained_checksum" if expected else "historical_merge_blob",
            "expected_source_shas":sorted(expected_sources), "embedded_source_shas":sorted(embedded),
            "source_attribution":"embedded_source_and_receipt" if embedded and expected_sources else
                "embedded_source" if embedded else "retained_milestone_receipt_and_ancestor",
            "source_objects":{v:existing_commit(v) for v in sorted(embedded | expected_sources)}}

def reconcile(source):
    errors, phases, archives, files, superseded = [], [], [], [], []
    for number in range(1,20):
        milestone = f"DT-R{number:02d}"
        a = ROOT/"docs/doobtube"/(milestone+("-CLOSURE-RECEIPT.json" if number == 1 else "-ACCEPTANCE.json"))
        accepted = read(a)
        status = accepted["status"]
        if not status.startswith("CLOSED"):
            errors.append(milestone+" not closed")
        merge = MERGES[number-1]
        if merge is None:
            merge = accepted.get("merge")
            if isinstance(merge, dict):
                merge = merge.get("merge")
        if not isinstance(merge, str) or not ancestor(merge,source):
            errors.append(milestone+" merge not an ancestor")
        if number == 14:
            supplemental = accepted["supplemental_owner_lifecycle"]["merge"]
            if not ancestor(supplemental,source):
                errors.append("DT-R14 supplemental owner lifecycle not integrated")
        evidence_dir = ROOT/"qualification"/f"doobtube-dt-r{number:02d}"
        if not evidence_dir.is_dir():
            errors.append(milestone+" evidence directory missing")
            continue
        paths = sorted(p for p in evidence_dir.rglob("*") if p.is_file())
        manifests = [accepted]
        for p in paths:
            if p.suffix == ".json" and ("receipt" in p.name.lower() or "manifest" in p.name.lower()):
                manifests.append(read(p))
        rows = [row for m in manifests for row in objects(m)]
        source_shas = {v for row in rows for k,v in row.items()
                       if k in SOURCE_KEYS and isinstance(v,str) and SHA.fullmatch(v)}
        sums = {}
        for p in paths:
            if "SHA256SUMS" not in p.name:
                continue
            for line in p.read_text().splitlines():
                m = re.match(r"^([a-f0-9]{64})\s+\*?(.+)$",line.strip())
                if not m:
                    continue
                for target in (p.parent/m[2], ROOT/m[2]):
                    target=target.resolve()
                    if target.is_relative_to(evidence_dir) and target.is_file():
                        break
                else:
                    errors.append("checksum target missing: "+str(p.relative_to(ROOT))+" "+m[2])
                    continue
                rel=target.relative_to(ROOT).as_posix()
                sums.setdefault(rel,set()).add(m[1])
                if hash_file(target)!=m[1]:
                    # Closure receipts may have received later, separately committed
                    # integration fields. Verify the historical bytes, never waive
                    # a checksum for original ZIPs or executable evidence.
                    found=None
                    if target.suffix==".json" and "receipt" in target.name.lower():
                        revs=git("log","--format=%H",source,"--",rel).stdout.decode().splitlines()
                        for rev in revs:
                            old=git("show",rev+":"+rel,check=False)
                            if old.returncode==0 and hashlib.sha256(old.stdout).hexdigest()==m[1]:
                                found=rev
                                break
                    if found:
                        superseded.append({"path":rel,"historical_sha256":m[1],"historical_commit":found,"current_sha256":hash_file(target)})
                    else:
                        errors.append("checksum mismatch: "+rel)
        before=len(archives)
        for p in paths:
            rel=p.relative_to(ROOT).as_posix()
            data=p.read_bytes()
            identity=blob(data)
            if git_blob_at(source,rel)!=identity:
                errors.append("checkout blob mismatch: "+rel)
            files.append({"path":rel,"bytes":len(data),"sha256":hashlib.sha256(data).hexdigest(),"git_blob":identity})
            if p.suffix==".zip":
                archives.append(check_archive(p,rows,sums,source,merge,errors))
        phases.append({"milestone":milestone,"acceptance":a.relative_to(ROOT).as_posix(),
                       "acceptance_blob":git_blob_at(source,a.relative_to(ROOT).as_posix()),
                       "status":status,"merge":merge,"merge_ancestor":ancestor(merge,source) if isinstance(merge,str) else False,
                       "source_objects":{s:existing_commit(s) for s in sorted(source_shas)},
                       "evidence_files":len(paths),"archives":len(archives)-before})
    for p in sorted((ROOT/"qualification").glob("doobtube-dt-r*-merge-receipt.json")):
        rel=p.relative_to(ROOT).as_posix()
        data=p.read_bytes()
        if git_blob_at(source,rel)!=blob(data):
            errors.append("merge receipt blob mismatch: "+rel)
        files.append({"path":rel,"bytes":len(data),"sha256":hashlib.sha256(data).hexdigest(),"git_blob":blob(data)})
    findings=(ROOT/"docs/doobtube/DOOBTUBE-FINDINGS-REGISTER.md").read_text()
    ids=re.findall(r"^\|\s*(DT-F\d{2})\s*\|",findings,re.M)
    if sorted(ids)!=[f"DT-F{i:02d}" for i in range(1,37)]:
        errors.append("findings inventory incomplete or duplicated")
    release=read(ROOT/"doobtube/release/manifest-v1.json")
    for key in ("production","testnet_ready","genesis_ready","production_ready"):
        if release[key] is not False:
            errors.append("release flag not fail closed: "+key)
    if release["contracts"] or release["reserved_addresses"] or release["service_identity"]["doobtube"] is not None:
        errors.append("unexpected DoobTube authority")
    return {"schema":"doobtube-dt-r20-retained-evidence-v1","source":source,"phases":phases,
            "original_archives":archives,"files":files,"historical_receipt_checksums":superseded,
            "findings":ids,"historical_raw_evidence":"Pre-DT-R01 historical raw artifacts remain unavailable as recorded; no recovery claimed.",
            "errors":errors,"pass":not errors}

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--source",required=True)
    p.add_argument("--output",required=True,type=Path)
    args=p.parse_args()
    if not SHA.fullmatch(args.source) or git("rev-parse","HEAD").stdout.decode().strip()!=args.source:
        raise SystemExit("exact checkout required")
    report=reconcile(args.source)
    args.output.write_text(json.dumps(report,indent=2,sort_keys=True)+"\n")
    print(json.dumps({"phases":len(report["phases"]),"archives":len(report["original_archives"]),
                      "files":len(report["files"]),"findings":len(report["findings"]),"errors":report["errors"]}))
    if not report["pass"]:
        raise SystemExit(1)
if __name__=="__main__":
    main()
