import tempfile
import unittest
from pathlib import Path
from durable_witness420 import DurableWitness
from witness_service420 import dispatch

class WitnessBoundaryTests(unittest.TestCase):
    def test_acl_and_cas(self):
        with tempfile.TemporaryDirectory() as d:
            w=DurableWitness(Path(d)/"w")
            ns="ab"*32
            try:
                self.assertIsNone(dispatch("/read",{"namespace":ns},[ns],w))
                data={"namespace":ns,"old":None,"new":[1,"cd"*32]}
                self.assertTrue(dispatch("/cas",data,[ns],w))
                self.assertFalse(dispatch("/cas",data,[ns],w))
                self.assertEqual(dispatch("/read",{"namespace":ns},[ns],w),[1,"cd"*32])
                with self.assertRaises(ValueError):
                    dispatch("/read",{"namespace":ns},["ef"*32],w)
                with self.assertRaises(ValueError):
                    dispatch("/read",{"namespace":ns,"extra":True},[ns],w)
            finally:
                w.close()
