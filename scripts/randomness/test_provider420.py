import unittest
from provider420 import *

class ProviderTests(unittest.TestCase):
    def test_dkg_and_subset(self):
        n,t=3,2
        dealers={i:dealer(n,t) for i in range(1,n+1)}
        commits={i:v[0] for i,v in dealers.items()}
        local=[finalize(n,t,i,commits,{j:v[1][i] for j,v in dealers.items()}) for i in range(1,n+1)]
        self.assertTrue(all(v[1]==local[0][1] for v in local))
        key=local[0][1][0]
        cfg=digest(["uint256","(uint256,uint256)[]"],[n,local[0][1]])
        address="0x"+"11"*20
        r,d,u=[keccak(x) for x in (b"r",b"d",b"u")]
        proofs=[prove(420,address,key,r,d,u,s,i,cfg) for i,(s,_) in enumerate(local,1)]
        self.assertEqual(reconstruct(proofs[:2],n,t),reconstruct(proofs[1:],n,t))
        self.assertEqual(reconstruct(proofs[:2],n,t),reconstruct([proofs[0],proofs[2]],n,t))
        with self.assertRaises(ValueError):
            reconstruct([proofs[0],proofs[0]],n,t)
        with self.assertRaises(ValueError):
            reconstruct(proofs[:1],n,t)
        received={j:v[1][1] for j,v in dealers.items()}
        received[1]=(received[1]+1)%Q
        with self.assertRaises(ValueError):
            finalize(n,t,1,commits,received)
    def test_chain_binding(self):
        key=wire(multiply(G1,17))
        args=("0x"+"11"*20,key,keccak(b"r"),keccak(b"d"),keccak(b"u"))
        self.assertNotEqual(hash_point(420,*args),hash_point(421,*args))

if __name__ == "__main__":
    unittest.main()
