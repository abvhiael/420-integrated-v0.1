import unittest
from unittest.mock import patch
from resource_job_scope import domains,scope,same_job_inputs,decide
from content_gate import fingerprint

class ResourceScopeTests(unittest.TestCase):
    def test_runtime_changes_do_not_invalidate_contracts(self):
        old={"contracts/src/resource/A.sol":b"a","execution/storage/x.go":b"x"}
        new=dict(old,**{"execution/storage/x.go":b"y"})
        with patch("resource_job_scope.workflow_body",return_value="same"):
            self.assertTrue(same_job_inputs(old,new,"a","b","workflow","core","contract"))
            self.assertFalse(same_job_inputs(old,new,"a","b","workflow","runtime","runtime"))
    def test_contract_and_unknown_changes_invalidate(self):
        self.assertEqual(domains("contracts/src/vault/A.sol"),{"contract","runtime"})
        self.assertEqual(domains("unclassified"),{"contract","runtime"})
        self.assertEqual(domains("go.sum"),{"runtime"})
    def test_executable_job_change_invalidates(self):
        with patch("resource_job_scope.workflow_body",side_effect=["old","new"]):
            self.assertFalse(same_job_inputs({},{},"a","b","workflow","core","contract"))
    def test_manual_qualification(self):
        self.assertTrue(decide("repo","workflow","path","a"*40,"b"*40,1,"workflow_dispatch",{"core":"contract"})["core"]["required"])
    def test_skipped_jobs_not_reused(self):
        old="a"*40; head="b"*40; base="c"*40
        run={"id":1,"head_sha":old,"pull_requests":[{"number":1,"base":{"sha":base}}]}
        with patch("resource_job_scope.tree",return_value={}),patch("resource_job_scope.api",side_effect=[{"workflow_runs":[run]},{"jobs":[{"name":"core","status":"completed","conclusion":"skipped"}]}]),patch("resource_job_scope.subprocess.run") as git:
            git.return_value.returncode=0
            self.assertTrue(decide("repo","workflow","path",head,base,1,"pull_request",{"core":"contract"})["core"]["required"])

if __name__=="__main__":
    unittest.main()
