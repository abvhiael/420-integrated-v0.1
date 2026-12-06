import sqlite3
import tempfile
import unittest
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric import ed25519,x25519
from committee420 import CommitteeJournal
from durable_witness420 import DurableWitness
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

    def test_checkpoint_rejects_dealer_vote_and_abort_rollback(self):
        keys = {i: ed25519.Ed25519PrivateKey.generate() for i in (1, 2)}
        roster = {i: (key.public_key(), x25519.X25519PrivateKey.generate().public_key())
                  for i, key in keys.items()}
        ctx = context(b"e" * 32, roster, 2)
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            witness = DurableWitness(root / "witness.db")
            checkpoint = (witness, b"m" * 32, 1)
            primary = CommitteeJournal(root / "active.db", ctx, roster, 1, checkpoint)
            journals = [primary]

            def snapshot(name):
                path = root / name
                with sqlite3.connect(path) as destination:
                    primary.db.backup(destination)
                backup = CommitteeJournal(path, ctx, roster, 1, checkpoint)
                journals.append(backup)
                return backup

            def publish():
                return canonical([[1, 2]]), b'{"1":"encrypted", "2":"encrypted"}'

            try:
                empty = snapshot("before-dealer.db")
                primary.publish_dealer(keys[1], publish)
                # The outbound snapshot anchors the dealer publication before emission.
                self.assertEqual(len(primary.export()), 2)
                with self.assertRaisesRegex(RuntimeError, "checkpoint"):
                    empty.publish_dealer(keys[1], publish)

                body = canonical([[3, 4]])
                primary.ingest(2, "commitment", body,
                               keys[2].sign(primary.message(2, "commitment", body)))
                pre_vote = snapshot("before-vote.db")
                primary.vote({1: [[1, 2]], 2: [[3, 4]]}, keys[1], lambda: True)
                with self.assertRaisesRegex(RuntimeError, "checkpoint"):
                    pre_vote.export()

                pre_abort = snapshot("before-abort.db")
                body = canonical([[5, 6]])
                with self.assertRaisesRegex(ValueError, "equivocation"):
                    primary.ingest(2, "commitment", body,
                                   keys[2].sign(primary.message(2, "commitment", body)))
                with self.assertRaisesRegex(ValueError, "aborted"):
                    primary.perform_active(lambda: self.fail("aborted journal admitted a proof"))
                with self.assertRaisesRegex(RuntimeError, "checkpoint"):
                    pre_abort.export()
            finally:
                for journal in journals:
                    journal.close()
                witness.close()

    def test_checkpoint_change_while_proof_is_in_flight(self):
        signer = ed25519.Ed25519PrivateKey.generate()
        roster = {1: (signer.public_key(), x25519.X25519PrivateKey.generate().public_key())}
        namespace = b"s" * 32
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            witness = DurableWitness(root / "witness.db")
            journal = CommitteeJournal(root / "member.db", b"x" * 32, roster, 1,
                                       (witness, namespace, 1))
            try:
                journal.publish_dealer(signer, lambda: (b"commitment", b"encrypted"))
                journal.export()

                def proof():
                    old = witness.read(namespace)
                    self.assertTrue(witness.compare_and_swap(namespace, old, (7, b"a" * 32)))
                    return b"withheld-result"

                with self.assertRaisesRegex(RuntimeError, "checkpoint"):
                    journal.perform_active(proof)
            finally:
                journal.close()
                witness.close()
