import io
import unittest
import zipfile
from backgammon_reuse import find_match

class ReuseTests(unittest.TestCase):
    def check(self, fingerprint="a"*64, conclusion="success", expired=False, pr="17", reused=False):
        buf=io.BytesIO()
        with zipfile.ZipFile(buf,"w") as z:
            z.writestr("art.sha256",fingerprint)
            if reused:
                z.writestr("art.reuse.json","{}")
        return find_match("art","a"*64,[{"id":1,"status":"completed","event":"pull_request","pull_requests":[{"number":17}]}],
            lambda _: [{"name":"art","conclusion":conclusion}],
            lambda _: [{"id":2,"name":"backgammon-art-qualification","expired":expired}],
            lambda _:buf.getvalue(),"9",pr)
    def test_exact(self): self.assertEqual(self.check()["artifact_id"],2)
    def test_changed(self): self.assertIsNone(self.check(fingerprint="b"*64))
    def test_failed(self): self.assertIsNone(self.check(conclusion="failure"))
    def test_expired(self): self.assertIsNone(self.check(expired=True))
    def test_other_pr(self): self.assertIsNone(self.check(pr="18"))
    def test_cross_pr_repository_boundary(self):
        buf=io.BytesIO()
        with zipfile.ZipFile(buf,"w") as z:
            z.writestr("art.sha256","a"*64)
        run={"id":1,"status":"completed","event":"pull_request","pull_requests":[{"number":17}],"head_repository":{"full_name":"owner/repo"}}
        args=("art","a"*64,[run],lambda _: [{"name":"art","conclusion":"success"}],lambda _: [{"id":2,"name":"backgammon-art-qualification"}],lambda _:buf.getvalue(),"9","18")
        self.assertEqual(find_match(*args,"owner/repo")["artifact_id"],2)
        self.assertIsNone(find_match(*args,"owner/other"))
    def test_no_chaining(self): self.assertIsNone(self.check(reused=True))

if __name__=="__main__": unittest.main()
