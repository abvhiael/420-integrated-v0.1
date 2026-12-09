import hashlib
import io
import unittest
import zipfile
from backgammon_reuse import find_match

class ReuseTests(unittest.TestCase):
    def check(self, fingerprint="a"*64, conclusion="success", expired=False,
              pr="17", reused=False, trusted=False, source=True, corrupt=False,
              substituted=False, status="executed", duplicate=False, receipt=None):
        buf=io.BytesIO()
        with zipfile.ZipFile(buf,"w") as z:
            z.writestr("art.sha256",fingerprint)
            z.writestr("art.status",status)
            if reused:
                z.writestr("art.reuse.json","{}")
            if duplicate:
                z.writestr("art.sha256",fingerprint)
        data=buf.getvalue()
        digest="sha256:"+hashlib.sha256(data).hexdigest()
        if substituted:
            digest="sha256:"+"b"*64
        if corrupt:
            data=b"not a zip"
        artifact={"id":2,"name":"backgammon-art-qualification","expired":expired,"digest":digest}
        return find_match("art","a"*64,[{"id":1,"head_sha":"c"*40,"status":"completed","event":"pull_request","pull_requests":[{"number":17}]}],
            lambda _: [{"name":"art","conclusion":conclusion}],
            lambda _: [artifact],lambda _:data,"9",pr,
            lambda _:trusted,lambda _:receipt(artifact) if receipt else None,lambda _:source)

    def test_exact(self): self.assertEqual(self.check()["artifact_id"],2)
    def test_changed(self): self.assertIsNone(self.check(fingerprint="b"*64))
    def test_failed(self): self.assertIsNone(self.check(conclusion="failure"))
    def test_expired(self): self.assertIsNone(self.check(expired=True))
    def test_other_pr(self): self.assertIsNone(self.check(pr="18"))
    def test_trusted_cross_pr(self): self.assertEqual(self.check(pr="18",trusted=True)["artifact_id"],2)
    def test_no_chaining(self): self.assertIsNone(self.check(reused=True))
    def test_corrupted(self): self.assertIsNone(self.check(corrupt=True))
    def test_substituted(self): self.assertIsNone(self.check(substituted=True))
    def test_source_changed(self): self.assertIsNone(self.check(source=False))
    def test_nonexecuted(self): self.assertIsNone(self.check(status="reused"))
    def test_duplicate(self): self.assertIsNone(self.check(duplicate=True))
    def record(self, artifact):
        return {"digest":artifact["digest"],"run_id":1,"artifact_id":2,
                "head_sha":"c"*40,"lane":"art","fingerprint":"a"*64,"status":"executed"}
    def test_retained(self):
        self.assertTrue(self.check(expired=True,receipt=self.record)["retained"])
    def test_retained_substitution(self):
        for key,value in [("run_id",9),("artifact_id",9),("head_sha","d"*40),
                          ("lane","ai"),("fingerprint","b"*64),("status","reused"),("digest","wrong")]:
            with self.subTest(key=key):
                self.assertIsNone(self.check(expired=True,receipt=lambda a:dict(self.record(a),**{key:value})))
    def test_retained_failed(self):
        self.assertIsNone(self.check(expired=True,receipt=self.record,conclusion="failure"))

if __name__=="__main__": unittest.main()
