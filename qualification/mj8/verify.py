"""Verify permanent MJ-8 evidence without rerunning implementation qualification."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import zipfile

root = Path(__file__).resolve().parent
manifest_path = root / "FINAL-ACCEPTANCE.json"
initial = "e46948d2803c80f04e96e4df5b9478920ec0533e"
corrected = "3198429e00e083f66c8d16c8093e612cab0a346b"
base = "cb9fc71e72cf99ec9c6c89b42a89cba8b619e2b1"
repo = "abvhiael/420-integrated-v0.1"
def sha(p): return hashlib.sha256(p.read_bytes()).hexdigest()
def git(*args): return subprocess.check_output(["git", *args], text=True).strip()
def load(p): return json.loads(p.read_text())
def checked_members(folder, expected=None):
    assert folder.is_dir()
    sums = folder / "SHA256SUMS"
    if expected: assert sha(sums) == expected
    checked = {}
    for line in sums.read_text().splitlines():
        digest, name = line.split(maxsplit=1)
        name = name.removeprefix("./")
        assert Path(name).name == name and name not in checked and name != "SHA256SUMS"
        assert sha(folder / name) == digest, name
        checked[name] = digest
    assert set(checked) == {p.name for p in folder.iterdir() if p.name != "SHA256SUMS"}
    return checked
prior = [
    dict(label="initial",artifact_id=17597935053,run=51174739603,head=initial,bytes=1482497,sha256="7d82bba078c3b95a91c46684d3a5a33225c2b90fa220a58db1ba0b6e4fad20cb",manifest_sha256="fa676a88b1561037e051d05c1d0ba218e38957c4436708ffc3247319f789fc12",checks=8),
    dict(label="corrected",artifact_id=17600136115,run=51179857403,head=corrected,bytes=14921914,sha256="8fef0ea400a41f14555ed228617ed3cafd9f9115748162205c29093e677dc23e",manifest_sha256="2459fe7814d2b55bfbdf2986545d73a34759ecc4f72b90197a932b823178c83b",checks=24),
    dict(label="terminal-retained",artifact_id=17604025452,run=51188837736,head="b2bafda4a406db3ce16439fc35ef146226680bf1",bytes=579588,sha256="0b6b79a2162ce6d17353f1b2903888c41a616ee769735117c2ff81c5b3b60e16",manifest_sha256="77611c03e3990021e4fdcc38d7cd7a9bb4354fc71120d9864304375b5f84ba59",checks=5),
]
def verify(m):
    assert m["status"] in ("QUALIFIED_ARCHIVED_PENDING_MERGE","CLOSED_REPOSITORY_QUALIFIED")
    assert len(m["artifacts"]) == 4
    assert m["artifacts"][:3] == prior
    count=0
    for a in m["artifacts"]:
        folder=root/"evidence"/a["label"]
        checks=checked_members(folder,a["manifest_sha256"])
        assert len(checks)==a["checks"]
        assert (folder/"head.txt").read_text().strip()==a["head"]
        count+=len(checks)
    assert count==m["internal_checksums"]
    f=root/"evidence"/"initial"
    assert "# pass 8" in (f/"tabletop.log").read_text()
    assert "MJ8 COMPILE PASS" in (f/"compile.log").read_text()
    assert "Chromium full-screen entry and exit" in load(f/"MATRIX.json")["scenarios"]
    assert (f/"local-chromium-1920x1080.png").exists()
    c=root/"evidence"/"corrected"
    matrix=load(c/"MATRIX.json")
    assert len(matrix["viewports"])==7 and all(v["status"]=="PASS" for v in matrix["viewports"])
    assert len(matrix["compatibility"])==2 and all(v["status"]=="PASS" for v in matrix["compatibility"])
    assert matrix["externalRequests"]==0
    assert "online discard serialized behind in-flight authoritative poll" in matrix["scenarios"]
    assert "mobile online connection loss and recovery" in matrix["scenarios"]
    assert "mobile computer worker responsiveness and recovery" in matrix["scenarios"]
    assert len(matrix["errors"])==4 and all("Refused to apply a stylesheet" in e for e in matrix["errors"])
    assert [x["name"] for x in matrix["failures"]]==["local terminal match"]
    completion=load(c/"ONLINE-COMPLETE.json")
    assert completion["status"]=="PASS" and not completion["errors"] and completion["externalRequests"]==0
    assert "MJ8 ONLINE SETTLEMENT PASS hands=30 rotations=16" in (c/"browser.log").read_text()
    f=root/"evidence"/"terminal-retained"
    final=load(f/"FINAL-GATES.json")
    assert final["status"]=="FAIL" and len(final["errors"])==1 and "due to access control checks" in final["errors"][0] and not final["failures"] and final["externalRequests"]==0
    assert {(x["engine"],x["mode"],x["status"]) for x in final["compatibility"]}=={(e,m,"PASS") for e in ("chromium","firefox","webkit") for m in ("local","online")}
    assert any("sixteenth-rotation browser win" in x for x in final["scenarios"])
    assert final["cspControl"]["engine"]=="webkit" and any("Refused to apply a stylesheet" in x for x in final["cspControl"]["messages"])
    assert (f/"local-complete.png").exists()
    f=root/"evidence"/"final"
    console=load(f/"CONSOLE.json")
    assert console["status"]=="PASS" and not console["errors"] and not console["failures"] and console["externalRequests"]==0
    assert {(x["engine"],x["mode"],x["status"]) for x in console["compatibility"]}=={(e,"online","PASS") for e in ("chromium","firefox","webkit")}
    assert all(x["authoritativeReads"]>=2 for x in console["compatibility"])
    assert "MJ8 CONSOLE PASS" in (f/"browser.log").read_text()
    for path,pin in m["source_pins"].items(): assert git("hash-object","--",path)==pin,path
    print("MJ8 INDEPENDENT EVIDENCE VERIFICATION PASS",count,"internal checksums; 7 viewports; online completion; final local and CSP gates")
def prepare():
    candidate=os.environ["GITHUB_SHA"]
    assert git("rev-parse","HEAD")==candidate
    # The prior passing implementation and its security policy are unchanged.
    assert not git("diff","--name-only",corrected,candidate,"--","bong-goggles/web/core","bong-goggles/web/_headers","go.mod","go.sum")
    f=root/"evidence"/"final"
    # Downloaded original final ZIP is independently validated before committing its members.
    meta=load(Path(os.environ["RUNNER_TEMP"])/"mj8-final-metadata.json")
    raw=Path(os.environ["RUNNER_TEMP"])/"mj8-final-original.zip"
    assert meta["workflow_run"]["head_sha"]==candidate
    assert meta["workflow_run"]["id"]==int(os.environ["GITHUB_RUN_ID"])
    assert raw.stat().st_size==meta["size_in_bytes"] and sha(raw)==meta["digest"].removeprefix("sha256:")
    with zipfile.ZipFile(raw) as z:
        assert z.testzip() is None and len(set(z.namelist()))==len(z.namelist())
        assert set(z.namelist())=={p.name for p in f.iterdir()}
        for n in z.namelist(): assert z.read(n)==(f/n).read_bytes(),n
    current=dict(label="final",artifact_id=meta["id"],run=meta["workflow_run"]["id"],head=candidate,bytes=meta["size_in_bytes"],sha256=sha(raw),manifest_sha256=sha(f/"SHA256SUMS"),checks=len(checked_members(f)))
    paths=git("diff","--name-only",base,candidate).splitlines()
    pins={p:git("rev-parse",candidate+":"+p) for p in paths if not p.startswith("docs/") and p!="qualification/mj8/FINAL-ACCEPTANCE.json"}
    m=dict(status="QUALIFIED_ARCHIVED_PENDING_MERGE",candidate=candidate,artifacts=prior+[current],internal_checksums=sum(a["checks"] for a in prior+[current]),source_pins=pins,production_activation=False,original_archive_format="Original artifact members; exact SHA-256 ZIP and member checksums pinned",archive_run=int(os.environ["GITHUB_RUN_ID"]))
    verify(m)
    manifest_path.write_text(json.dumps(m,indent=2)+"\n")
def close():
    m=load(manifest_path);verify(m)
    assert m["status"]=="QUALIFIED_ARCHIVED_PENDING_MERGE"
    m["status"]="CLOSED_REPOSITORY_QUALIFIED"
    m["archive_readback_commit"]=os.environ["MJ8_ARCHIVE_HEAD"]
    manifest_path.write_text(json.dumps(m,indent=2)+"\n")
    doc=Path("docs/games/classics/MJ-8-RESPONSIVE.md")
    s=doc.read_text();old="**OPEN — responsive implementation and qualification pending.**";assert s.count(old)==1
    s=s.replace(old,"**CLOSED — repository-qualified and permanently archived.**")
    s=s.replace("| Pending |","| PASS |")
    s+="\n## Final acceptance\n\nAll seven Chromium local and authenticated online viewport pairs passed (Full-HD local retained); Firefox and WebKit functional compatibility passed. Eight tabletop tests, compilation and module budgets were retained. The online 30-hand match completed all 16 rotations and its browser scorecard and reload passed. The final local browser won the sixteenth dealer rotation from a validated replay journal, persisted the exact canonical state and recovered the final standings. The four previous stylesheet errors were traced to the pinned Playwright WebKit screenshot implementation; an isolated control reproduces the injection, and the actual application passed all six functional CSP checks; the retained report had one isolated match API access-control console error. A separate native same-origin HTTPS console qualification across all three online engines verified successful authoritative reads and zero console or request errors across reload and teardown. Previously captured WebKit screenshots are retained without repeating screenshot-induced styles. No CSP exception or production activation.\n\nQualified candidate `"+m["candidate"]+"`; permanent [evidence](../../../qualification/mj8/) contains four verified original artifact member sets and "+str(m["internal_checksums"])+" member checksums. Readback verified before merge. Archive run [#"+str(m["archive_run"])+"](https://github.com/"+repo+"/actions/runs/"+str(m["archive_run"])+").\n"
    doc.write_text(s)
    road=Path("docs/BONG-GOGGLES-CLASSICS-ROADMAP.md");s=road.read_text()
    old="| BC-14 / MJ-8 | OPEN — device and browser qualification | [Register](games/classics/MJ-8-RESPONSIVE.md) | — | Responsive implementation; qualification pending |"
    assert s.count(old)==1
    road.write_text(s.replace(old,"| BC-14 / MJ-8 | CLOSED — repository-qualified | [Register](games/classics/MJ-8-RESPONSIVE.md) | [Evidence](../qualification/mj8/) | Seven local/online Chromium viewports, Firefox/WebKit compatibility, strict CSP, complete local and online settlements and independent evidence verification PASS; production separately gated |"))
if sys.argv[1:]==["prepare"]: prepare()
elif sys.argv[1:]==["close"]: close()
elif sys.argv[1:]==["verify"]: verify(load(manifest_path))
else: raise SystemExit("specify prepare, verify, or close")
