import unittest
from doobtube.integrations.native import MediaClient
from doobtube.integrations.transport import NativeError
class DeletionRelay(unittest.TestCase):
    def test_scope_and_confirmation(self):
        asset="dt-"+"a"*64;wallet="0x"+"b"*40
        view={"asset_id":asset,"owner_ref":wallet,"state":"RETENTION_PENDING","immutable_records_retained":True,"legal_hold":False,"original_retired":False,"derivatives_retired":False,"local_artifacts_removed":False}
        class T:
            def request(self,method,path,**kw):
                self.last=(method,path,kw)
                return {"version":"v1","data":view}
        t=T();c=MediaClient(t,420,"testnet");path="publications/"+asset+"/deletion"
        with self.assertRaises(NativeError):c.deletion("GET",path,wallet=wallet)
        self.assertEqual(c.deletion("POST",path,session="fixture",key="k",wallet=wallet,payload={"version":1})["state"],"RETENTION_PENDING")
        self.assertEqual(t.last[2]["token"],"fixture")
        with self.assertRaises(NativeError):c.deletion("GET",path,session="fixture",wallet="0x"+"c"*40)
        view["state"]="RETIRED"
        with self.assertRaises(NativeError):c.deletion("GET",path,session="fixture",wallet=wallet)
        for k in ("original_retired","derivatives_retired","local_artifacts_removed"):view[k]=True
        self.assertEqual(c.deletion("GET",path,session="fixture",wallet=wallet)["state"],"RETIRED")
