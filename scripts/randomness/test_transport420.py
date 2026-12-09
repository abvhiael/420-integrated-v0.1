import unittest
from cryptography.exceptions import InvalidSignature, InvalidTag
from transport420 import *
from provider420 import dealer, finalize

class TransportTests(unittest.TestCase):
    def test_encrypted_dkg_and_transcript(self):
        signing={i:ed25519.Ed25519PrivateKey.generate() for i in range(1,4)}
        exchange={i:x25519.X25519PrivateKey.generate() for i in signing}
        roster={i:(signing[i].public_key(),exchange[i].public_key()) for i in signing}
        ctx=context(b"x"*32,roster,2)
        dealers={i:dealer(3,2) for i in roster}
        commits={i:v[0] for i,v in dealers.items()}
        results=[]
        for receiver in roster:
            received={}
            for sender,(cs,shares) in dealers.items():
                e=seal(ctx,sender,receiver,cs,shares[receiver],signing[sender],exchange[sender],roster)
                received[sender]=open_share(ctx,sender,receiver,cs,e,exchange[receiver],roster)
                with self.assertRaises((InvalidSignature,InvalidTag)):
                    open_share(b"z"*32,sender,receiver,cs,e,exchange[receiver],roster)
                with self.assertRaises(InvalidSignature):
                    open_share(ctx,sender,receiver,cs,(e[0],e[1][:-1]+bytes([e[1][-1]^1]),e[2]),exchange[receiver],roster)
            results.append(finalize(3,2,receiver,commits,received))
        self.assertTrue(all(v[1]==results[0][1] for v in results))
        t=transcript(ctx,commits,roster)
        sigs={i:signing[i].sign(b"420-transcript-v1"+t) for i in roster}
        self.assertEqual(certify(ctx,commits,roster,sigs),t)
        with self.assertRaises(ValueError):
            certify(ctx,commits,roster,{1:sigs[1]})
        with self.assertRaises(InvalidSignature):
            certify(ctx,{**commits,1:commits[2]},roster,sigs)
