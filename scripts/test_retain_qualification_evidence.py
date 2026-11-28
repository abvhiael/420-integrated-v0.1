import importlib.util
import pathlib
import tempfile
import unittest
import zipfile

spec = importlib.util.spec_from_file_location("retain", pathlib.Path(__file__).with_name("retain_qualification_evidence.py"))
retain = importlib.util.module_from_spec(spec)
spec.loader.exec_module(retain)
SHA = "a" * 40

def run(workflow=1, rid=10, conclusion="success", status="completed", sha=SHA, event="pull_request"):
    return dict(workflow_id=workflow, id=rid, conclusion=conclusion, status=status, head_sha=sha, event=event)

class QualificationTests(unittest.TestCase):
    def test_exact_successful_set(self):
        self.assertEqual(retain.select_runs([run(), run(2, 11)], SHA, {1, 2}), [run(), run(2, 11)])
    def test_missing_extra_or_failed_gate(self):
        for runs, expected in [([run()], {1, 2}), ([run(), run(2, 11)], {1}), ([run(conclusion="failure")], {1}), ([run(status="queued", conclusion=None)], {1}), ([run(conclusion="skipped")], {1}), ([run(sha="b"*40)], {1})]:
            with self.subTest(runs=runs), self.assertRaises(ValueError):
                retain.select_runs(runs, SHA, expected)
    def test_latest_run_must_pass(self):
        with self.assertRaises(ValueError):
            retain.select_runs([run(), run(rid=12, conclusion="failure")], SHA, {1})
    def test_zip_and_digest(self):
        with tempfile.TemporaryDirectory() as directory:
            path = pathlib.Path(directory) / "evidence.zip"
            with zipfile.ZipFile(path, "w") as archive:
                archive.writestr("result.txt", "PASS")
            retain.verify_zip(path, "sha256:" + retain.digest(path))
            with self.assertRaises(ValueError):
                retain.verify_zip(path, "sha256:" + "0"*64)

if __name__ == "__main__":
    unittest.main()
