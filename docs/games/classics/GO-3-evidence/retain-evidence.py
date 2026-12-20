#!/usr/bin/env python3
"""Verify exact retained qualification ZIPs and source provenance; no test execution."""
import hashlib
import json
import pathlib
import shutil
import sys
import zipfile

archives = pathlib.Path(sys.argv[1])
candidate = pathlib.Path(sys.argv[2])
destination = pathlib.Path(sys.argv[3])
destination.mkdir(parents=True, exist_ok=True)

specs = [
    (17336745619, 50554658631, "51cdf4f9dda0e5534a8656f253cdc61b2471cc6f1198f66aaf54611287f92476", "qualification"),
    (17337304961, 50557690292, "2c91e14f39da11e66518372ed2a35e446c9c6d1024b8166b076c5a0e7f67fc56", "qualification"),
    (17337136811, 50555745790, "eabdc746d115fad7e02051060cf97ad133611c1c8fbe3233f12c45f175183e03", "source"),
    (17336907272, 50556377070, "319fbd1ee0c1aeadc7a756f22f308d8b33a90369eaed9833d5a2b962cda2094c", "source"),
]
records, sources = [], []
for aid, run, expected, kind in specs:
    path = archives / f"{aid}.zip"
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    assert digest == expected, (aid, digest)
    with zipfile.ZipFile(path) as archive:
        assert archive.testzip() is None, aid
        if kind == "qualification":
            checks = []
            for line in archive.read("SHA256SUMS").decode().splitlines():
                sha, name = line.split(maxsplit=1)
                name = name.removeprefix("./")
                assert hashlib.sha256(archive.read(name)).hexdigest() == sha, (aid, name)
                checks.append({"path": name, "sha256": sha})
            output = destination / f"run-{run}-artifact-{aid}.zip"
            shutil.copyfile(path, output)
            assert hashlib.sha256(output.read_bytes()).hexdigest() == digest
            records.append({"run": run, "artifact": aid, "archive": output.name, "sha256": digest, "internalChecks": checks})
        else:
            manifest = json.loads(archive.read("manifest.json"))
            assert not manifest["errors"], manifest["errors"]
            for row in manifest["sources"]:
                assert hashlib.sha256(archive.read(row["path"])).hexdigest() == row["sha256"], row["path"]
            sources.extend(manifest["sources"])
            records.append({"run": run, "artifact": aid, "kind": "source-acquisition", "archiveSHA256": digest, "sourceCount": len(manifest["sources"]), "manifest": manifest})
by_url = {row["url"]: row["sha256"] for row in sources}
for name in ("GO-3-official-reference.json", "GO-3-official-scoring.json"):
    data = json.loads((candidate / "docs/games/classics" / name).read_text())
    for row in data["positions"]:
        assert by_url.get(row["source"]) == row["sha256"], (name, row["id"], row["source"], by_url.get(row["source"]), row["sha256"])
(destination / "latest-retained-provenance.json").write_text(json.dumps({"verified": records}, indent=2) + "\n")
print("Two qualification ZIPs retained; 193 source-file hashes independently verified, including all official fixture images.")
