import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from backgammon_fingerprint import fingerprint

class FingerprintTests(unittest.TestCase):
    def test_git_tree_changes(self):
        previous=os.getcwd()
        with tempfile.TemporaryDirectory() as directory:
            try:
                os.chdir(directory)
                def git(*args):
                    return subprocess.check_output(["git",*args],stderr=subprocess.DEVNULL,text=True).strip()
                def put(path, content):
                    p=Path(path)
                    p.parent.mkdir(parents=True,exist_ok=True)
                    p.write_text(content)
                def commit():
                    git("add",".")
                    git("commit","-m","fixture")
                    return git("rev-parse","HEAD")
                git("init")
                git("config","user.name","test")
                git("config","user.email","test@example.invalid")
                put("go.mod","module test")
                put("bong-goggles/web/core/backgammon-ui.js","original")
                put("services/bong-goggles-account-social/classic_backgammon_rules.go","original")
                first=commit()
                scopes=("backgammon-art","backgammon-rules","backgammon-ai","backgammon-web","backgammon-backend","backgammon-integration")
                original={s:fingerprint(s,first) for s in scopes}
                put("qualification/bg-10.1/logs/security.log","evidence")
                second=commit()
                self.assertNotEqual(first,second)
                self.assertEqual(original,{s:fingerprint(s,second) for s in scopes})
                put("bong-goggles/web/core/backgammon-ui.js","changed")
                third=commit()
                self.assertEqual({s for s in scopes if fingerprint(s,third)!=original[s]},
                                 {"backgammon-web","backgammon-integration"})
                put("go.mod","module changed")
                fourth=commit()
                self.assertTrue(all(fingerprint(s,fourth)!=fingerprint(s,third) for s in scopes))
            finally:
                os.chdir(previous)

if __name__=="__main__": unittest.main()
