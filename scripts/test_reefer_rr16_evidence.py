import copy
import hashlib
import importlib.util
import json
import pathlib
import tempfile
import unittest

HERE = pathlib.Path(__file__).resolve().parent

def module(name, filename):
    spec = importlib.util.spec_from_file_location(name, HERE / filename)
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    return m

local = module("local_evidence", "verify-reefer-review-rr16-evidence.py")
live = module("live_evidence", "qualify-reefer-review-testnet.py")

class LocalEvidenceTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = pathlib.Path(self.tmp.name)
        for name in local.FILES:
            (self.root / name).write_text("fixture only")
        (self.root / "source.txt").write_text("a"*40 + "\n" + "b"*40 + "\n")
        (self.root / "binary.sha256").write_text("c"*64 + "\n")
        (self.root / "build-info.txt").write_text("vcs.revision=" + "a"*40 + "\nvcs.modified=false\n")
        cfg = {"network": "local", "chain_id": 420}
        for name in ("identity", "rights", "storage", "search", "notifications", "mail"):
            cfg[name] = {"url": "https://127.0.0.1:1234"}
        (self.root / "fixture-runtime.json").write_text(json.dumps(cfg))
        package = "github.com/420integrated/420-integrated/cmd/reefer-review"
        events = [{"Package": package, "Action": "pass", "Test": t} for t in sorted(local.REQUIRED)]
        events.append({"Package": package, "Action": "pass"})
        for marker in ("executable_publish_and_privacy", "executable_interruption_restart_and_recovery", "executable_graceful_shutdown"):
            events.append({"Package": package, "Action": "output", "Test": "TestRRR16ExecutableLifecycle", "Output": "RR16 PASS " + marker})
        self.events = events
        self.write_events()

    def write_events(self):
        (self.root / "journeys.jsonl").write_text("\n".join(map(json.dumps, self.events)) + "\n")

    def test_local_never_claims_live_and_tamper_changes_provenance(self):
        prior = local.derived(self.root)
        self.assertFalse(prior["liveQualificationComplete"])
        (self.root / "fixture-sources.json").write_text("changed")
        self.assertNotEqual(prior, local.derived(self.root))

    def test_reject_skipped_and_missing(self):
        self.events[0]["Action"] = "skip"
        self.write_events()
        with self.assertRaises(ValueError):
            local.derived(self.root)
        self.events = self.events[1:]
        self.write_events()
        with self.assertRaises(ValueError):
            local.derived(self.root)

    def test_reject_binary_sha_mismatch(self):
        (self.root / "build-info.txt").write_text("vcs.revision=" + "d"*40)
        with self.assertRaises(ValueError):
            local.derived(self.root)

class LiveEvidenceTest(unittest.TestCase):
    # Synthetic schema-validation data only; never invoke CLI or emit retained PASS.
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = pathlib.Path(self.tmp.name)
        (self.root / "live-receipts").mkdir()
        self.sha = "a"*40
        self.digest = "b"*64
        self.binding = {"repositorySha": self.sha, "manifestSha256": self.digest, "configurationSha256": "c"*64, "chainId": "420"}
        rr = {"serviceUrl": "https://reefer.invalid", "readyUrl": "https://reefer.invalid/readyz", "deploymentId": "synthetic-test"}
        approved = [{"name": n, "serviceId": s, "endpoint": "https://provider.invalid", "healthUrl": "https://provider.invalid/health", "version": "fixture-v1", "deploymentId": "fixture-id"} for n,s in live.DEPENDENCIES.items()]
        self.manifest = {"network": {"environment": "testnet", "chainId": "420"}, "reeferReviewQualification": {"repositorySha": self.sha, "configurationSha256": "c"*64, "reeferReview": rr, "dependencies": approved}}
        self.evidence = {"schema": "reefer-audit-7-live-evidence-draft-v2", "phase": "REEFER-AUDIT-7", "status": "DRAFT_REQUIRES_REAL_TESTNET_EVIDENCE", "repositorySha": self.sha, "scope": "official-public-testnet", "binding": self.binding, "review": {"status": "REVIEWED", "reviewer": "schema-test"}, "reeferReview": rr, "dependencies": [dict(d, **self.receipt(d["name"])) for d in approved], "journeys": [dict(name=n, **self.receipt(n)) for n in sorted(live.REQUIRED_JOURNEYS)]}
        for label in live.BLOCKS:
            self.evidence[label] = self.receipt(label)

    def receipt(self, label):
        p = self.root / "live-receipts" / (label.replace(" ", "_") + ".json")
        p.write_text(json.dumps({"schema": "reefer-live-observation-v1", "scope": "official-public-testnet", "status": "PASS", "criterion": label, "binding": self.binding, "observation": {"fixture": "schema test only"}, "observedAt": "2030-01-01T00:00:00Z"}))
        return {"status": "PASS", "evidence": [{"path": p.relative_to(self.root).as_posix(), "sha256": hashlib.sha256(p.read_bytes()).hexdigest()}]}

    def check(self, evidence=None):
        return live.validate(self.manifest, self.digest, self.evidence if evidence is None else evidence, self.sha, self.root)

    def test_reviewed_shape_only(self):
        self.assertEqual(self.check(), self.binding)

    def test_reject_local_scope_duplicate_and_free_text(self):
        for mutate in (lambda e: e.update(scope="local-integrated-fixtures"), lambda e: e["dependencies"].append(e["dependencies"][0]), lambda e: e["journeys"][0].update(evidence=["PASS"])):
            e = copy.deepcopy(self.evidence)
            mutate(e)
            with self.assertRaises(ValueError):
                self.check(e)

    def test_reject_wrong_version_and_tampered_receipt(self):
        e = copy.deepcopy(self.evidence)
        e["dependencies"][0]["version"] = "wrong"
        with self.assertRaises(ValueError):
            self.check(e)
        p = self.root / self.evidence["journeys"][0]["evidence"][0]["path"]
        p.write_text("changed")
        with self.assertRaises(ValueError):
            self.check()

    def test_reject_unofficial_manifest(self):
        self.manifest["network"]["environment"] = "local"
        with self.assertRaises(ValueError):
            self.check()

if __name__ == "__main__":
    unittest.main()
