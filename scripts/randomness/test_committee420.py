import tempfile
import unittest
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric import ed25519,x25519
from committee420 import CommitteeJournal
from transport420 import context,canonical,certify

class CommitteeTests(unittest.TestCase):
    def test_restart_and_equivocation(self):
        keys={i:ed25519.Ed25519PrivateKey.generate() for i in (1,2,3)}
        roster={i:(k.public_key(),x25519.X25519PrivateKey.generate().public_key()) for i,k in keys.items()}
        ctx=context(b"c"*32,roster,2)
        commits={i:[[i,i+1],[i+2,i+3]] for i in keys}
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/"journal.db"
            j=CommitteeJournal(path,ctx,roster,1)
            for i in (1,2):
                b=canonical(commits[i])
                j.ingest(i,"commitment",b,keys[i].sign(j.message(i,"commitment",b)))
            self.assertEqual(j.missing("commitment"),[3])
            j.close()
            j=CommitteeJournal(path,ctx,roster,1)
            self.assertEqual(j.missing("commitment"),[3])
            b=canonical(commits[3])
            sig=keys[3].sign(j.message(3,"commitment",b))
            j.ingest(3,"commitment",b,sig)
            j.ingest(3,"commitment",b,sig)
            s=j.vote(commits,keys[1],lambda:True)
            j.close()
            j=CommitteeJournal(path,ctx,roster,1)
            self.assertEqual(s,j.vote(commits,keys[1],lambda:True))
            b=canonical([[9,9]])
            with self.assertRaises(ValueError):
                j.ingest(3,"commitment",b,keys[3].sign(j.message(3,"commitment",b)))
            with self.assertRaises(ValueError):
                j.vote(commits,keys[1],lambda:True)
            j.close()
