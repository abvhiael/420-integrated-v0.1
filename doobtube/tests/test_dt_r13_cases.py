import unittest
from doobtube.integrations.native import MediaClient
from doobtube.integrations.transport import NativeError

class CaseRelay(unittest.TestCase):
    def test_scoped_case_response(self):
        asset="dt-"+"a"*64
        row={"asset_id":asset,"revision":1,"restricted":False,"events":[{"id":"case","case_id":"case","action":"REPORT"}]}
        class Transport:
            def request(self,method,path,**kw):
                self.last=(method,path,kw)
                return {"version":"v1","data":row}
        t=Transport();c=MediaClient(t,420,"testnet")
        with self.assertRaises(NativeError):c.publication_cases("GET",asset,None)
        self.assertEqual(c.publication_cases("GET",asset,"session")["asset_id"],asset)
        self.assertEqual(t.last[2]["token"],"session")
        with self.assertRaises(NativeError):c.publication_cases("POST",asset,"session","k",{"action":"RESTORE"})
        row["events"][0]["actor"]="review-only"
        with self.assertRaises(NativeError):c.publication_cases("GET",asset,"session")
        self.assertEqual(c.publication_cases("GET",asset,"session",review=True)["events"][0]["actor"],"review-only")
        self.assertTrue(t.last[1].endswith("/review"))
        row["asset_id"]="dt-"+"b"*64
        with self.assertRaises(NativeError):c.publication_cases("GET",asset,"session",review=True)
