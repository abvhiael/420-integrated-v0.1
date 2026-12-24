"""Retain and independently verify SP-3.7 original and corrective evidence."""
import hashlib, json, pathlib, re, subprocess, sys, zipfile

ROOT = pathlib.Path(__file__).resolve().parent
ORIGINAL = "ae49fb37c502257fb9b358125d97cad77ebf0ce9"
FAILED_RETRY = "7a1de51c3232d52e7afb4e00c72eb1ebfd68d85a"
CORRECTIVE = "5bee6e770ab1ab65e2af6b18d71505eea5771f0a"
ORIGINAL_ARCHIVE = "37e41fa14b1adfa99dc575deea760258e03e5af0"
EXPECTED_ORIGINAL_DIGEST = "6a5259d9ac85eea726f40735e83edbbc1dfb89158490cc78735ac86bcdb52b37"
RUNS = {"original": (51472249044, 159064079114, ORIGINAL, "failure"),
        "corrective-failed": (51474730509, 159072446221, FAILED_RETRY, "failure"),
        "corrective": (51478330396, 159084448532, CORRECTIVE, "success")}
VIEWPORTS = {(1440,900), (768,1024), (390,844), (320,640)}
RETRY_FILES = {".github/workflows/bong-goggles-web.yml",
               "bong-goggles/web/core/spades-tabletop.js",
               "bong-goggles/web/scripts/qualify-sp37-browser.mjs"}

def digest(data):
    return hashlib.sha256(data).hexdigest()

def check(condition, message):
    if not condition:
        raise RuntimeError(message)

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)

def load(path):
    return json.loads(path.read_text(encoding="utf-8"))

def verify(mode):
    check(set(git("diff","--name-only",ORIGINAL,FAILED_RETRY).decode().splitlines()) == RETRY_FILES,
          "corrective commit changed more than the scoped browser files")
    check(set(git("diff","--name-only",ORIGINAL_ARCHIVE,CORRECTIVE).decode().splitlines()) == {".github/workflows/bong-goggles-web.yml","bong-goggles/web/scripts/qualify-sp37-browser.mjs"}, "second correction changed files outside browser fixture and workflow")
    for line in git("show", ORIGINAL_ARCHIVE+":qualification/sp3.7/ARCHIVE-SHA256SUMS").decode().splitlines():
        sha, name = line.split(maxsplit=1)
        old = git("show", ORIGINAL_ARCHIVE+":qualification/sp3.7/"+name)
        check(digest(old) == sha, "original archived object: "+name)
        if name.startswith("original/"):
            check((ROOT/name).read_bytes() == old, "original evidence altered: "+name)
    selected = {k:v for k,v in RUNS.items() if k != "corrective"} if mode.startswith("failure-") else RUNS
    for label, (run_id, job_id, commit, conclusion) in selected.items():
        d = ROOT / label
        run = load(d / "run.json")
        job = load(d / "job.json")
        art = load(d / "artifact.json")
        check(run["id"] == run_id and run["head_sha"] == commit and run["conclusion"] == conclusion,
              f"{label}: run identity or conclusion")
        check(job["id"] == job_id and job["run_id"] == run_id and job["conclusion"] == conclusion,
              f"{label}: job identity or conclusion")
        check(art["workflow_run"]["id"] == run_id and art["workflow_run"]["head_sha"] == commit and
              art["name"] == "sp37-hand-completion-qualification", f"{label}: artifact identity")
        data = (d / "artifact.zip").read_bytes()
        check(len(data) == art["size_in_bytes"] and art["digest"] == "sha256:" + digest(data),
              f"{label}: original ZIP digest or length")
        if label == "original":
            check(art["id"] == 17722890274 and digest(data) == EXPECTED_ORIGINAL_DIGEST,
                  "original fixed archive digest")
        steps = {s["name"]: s["conclusion"] for s in job["steps"]}
        browser = "SP-3.7 published automatic settlement modal and card review"
        check(steps[browser] == conclusion, f"{label}: browser conclusion")
        for name in ("SP-3.7 JavaScript settlement and affected tabletop regression",
                     "SP-3.7 Go settlement and original hand review"):
            check(steps[name] == ("success" if label == "original" else "skipped"),
                  f"{label}: {name}")
        if label == "corrective-failed":
            check(art["id"] == 17723167775 and digest(data) == "a47b518443758eff4443015aecee0b9dfd94f0419772c92c7d84f60c948d9c1e", "first corrective fixed archive digest")
        if label == "corrective":
            check(steps["SP-3.7 qualification evidence and published module identity"] == "success",
                  "published identity check")
        with zipfile.ZipFile(d / "artifact.zip") as z:
            names = z.namelist()
            check(len(names) == len(set(names)) and all(re.fullmatch(r"[A-Za-z0-9._-]+", n) and n not in (".","..") for n in names),
                  f"{label}: archive member safety")
            check(z.testzip() is None, f"{label}: ZIP CRC")
            check(z.read("source-sha.txt").decode().strip() == commit, f"{label}: source SHA")
            if label == "original":
                check(len(names) == 13, "original member count")
                check(b"# pass 12" in z.read("js-settlement.log") and b"# fail 0" in z.read("js-settlement.log"),
                      "original JS result")
                go = z.read("go-settlement.log")
                check(go.count(b"--- PASS: TestSettlement") == 3 and b"\nPASS\n" in go, "original Go result")
                report = json.loads(z.read("partial-browser-report.json"))
                check("false !== true" in report["error"] and "failure.png" in names, "original failure retention")
            elif label == "corrective-failed":
                check(len(names) == 4 and "failure.png" in names, "first corrective archive members")
                report = json.loads(z.read("partial-browser-report.json"))
                check("false !== true" in report["error"] and ":26:276" in report["stack"], "first corrective image failure retained")
            else:
                check(z.read("prior-engine-source-sha.txt").decode().strip() == ORIGINAL, "prior source link")
                report = json.loads(z.read("browser-report.json"))
                check(report["commit"] == commit and len(report["results"]) == 5 and
                      all(row["status"] == "PASS" for row in report["results"]) and
                      any(row["scenario"] == "published deterministic preview and reset" for row in report["results"]),
                      "corrective browser report")
                members = {}
                for line in z.read("SHA256SUMS").decode().splitlines():
                    sha, name = line.split(maxsplit=1)
                    check(name in names and digest(z.read(name)) == sha, "corrective member checksum: " + name)
                    members[name] = sha
                check(set(members) == set(names) - {"SHA256SUMS"}, "corrective manifest coverage")
                sources = {}
                for line in z.read("SOURCE-SHA256SUMS").decode().splitlines():
                    sha, name = line.split(maxsplit=1)
                    sources[name] = sha
                    if "/dist/" not in name:
                        check(digest(git("show", CORRECTIVE + ":" + name)) == sha, "source identity: " + name)
                for name in ("spades-settlement.js","spades-tabletop.js","spades.css"):
                    prefix = "bong-goggles/web/"
                    check(sources[prefix+"core/"+name] == sources[prefix+"dist/core/"+name],
                          "published module digest: " + name)
            check({(row["width"],row["height"]) for row in report["results"] if "width" in row} == (set() if label == "corrective-failed" else VIEWPORTS)
                  and all(row["status"] == "PASS" for row in report["results"]), f"{label}: viewport results")
            members_dir = d / "members"
            if mode.endswith("extract"):
                members_dir.mkdir(exist_ok=True)
                for name in names:
                    (members_dir / name).write_bytes(z.read(name))
            check(set(x.name for x in members_dir.iterdir()) == set(names), f"{label}: extracted member coverage")
            for name in names:
                check((members_dir / name).read_bytes() == z.read(name), f"{label}: member readback {name}")
        check((d / "job.log").stat().st_size > 0, f"{label}: original job log")
    files = sorted(p for p in ROOT.rglob("*") if p.is_file() and p.name != "ARCHIVE-SHA256SUMS")
    manifest = "".join(digest(p.read_bytes()) + "  " + p.relative_to(ROOT).as_posix() + "\n" for p in files)
    if mode.endswith("extract"):
        (ROOT / "ARCHIVE-SHA256SUMS").write_text(manifest, encoding="utf-8")
    check((ROOT / "ARCHIVE-SHA256SUMS").read_text() == manifest, "permanent archive manifest")
    if mode.endswith("readback"):
        for p in files + [ROOT/"ARCHIVE-SHA256SUMS"]:
            rel = "qualification/sp3.7/" + p.relative_to(ROOT).as_posix()
            check(git("show", "FETCH_HEAD:" + rel) == p.read_bytes(), "independent Git blob readback: " + rel)
    print("SP-3.7 original + corrective archive verification PASS:", mode, len(files), "files")

verify(sys.argv[1])
