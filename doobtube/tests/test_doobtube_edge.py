import base64, hashlib, hmac, json, unittest
from doobtube.security.edge import EdgeAuthority, DOMAIN
from doobtube.integrations.transport import NativeError
from doobtube.api import Backend, Request, RuntimeConfig

class EdgeTests(unittest.TestCase):
    def setUp(self):
        self.key=b"x"*32;self.auth=EdgeAuthority(self.key,420,"testnet",clock=lambda:100)
        self.body=b'{"autoplay":true}'
        self.subject="23456789-1234-4234-8234-123456789abc"
        self.a={"method":"PUT","target":"/v1/preferences","body_hash":hashlib.sha256(self.body).hexdigest(),"key":"k","subject":self.subject,"wallet":"","token":"","chain":420,"network":"testnet","expires":110,"nonce":"a"*43}
    def seal(self,**changes):
        raw=json.dumps({**self.a,**changes},separators=(",",":")).encode()
        return base64.urlsafe_b64encode(raw).decode().rstrip("=")+"."+hmac.new(self.key,DOMAIN+raw,hashlib.sha256).hexdigest()
    def verify(self,header,body=None,target="/v1/preferences",key="k"):
        return self.auth.verify(header,"PUT",target,self.body if body is None else body,key)
    def test_assertion_exact_binding_expiry_replay_and_substitution(self):
        for changes in ({"chain":421},{"network":"foreign"},{"expires":100},{"expires":111},{"subject":"foreign"},{"wallet":"0x"+"0"*40},{"token":"b"*43},{"body_hash":"wrong"},{"method":"GET"}):
            with self.assertRaises(NativeError):self.verify(self.seal(**changes))
        with self.assertRaises(NativeError):self.verify(self.seal(),b'{}')
        with self.assertRaises(NativeError):self.verify(self.seal(),target="/v1/control/rebuild")
        with self.assertRaises(NativeError):self.verify(self.seal(),key="other")
        with self.assertRaises(NativeError):self.verify(self.seal()[:-1]+"z")
        a=self.verify(self.seal());self.assertEqual(self.auth.context(a).preference_actor,"420id:"+self.subject)
        with self.assertRaisesRegex(NativeError,"AUTH_REPLAY"):self.verify(self.seal())
    def test_account_only_never_operator(self):
        b=Backend(RuntimeConfig(420,"testnet",":memory:"))
        try:
            a=self.auth.context(self.verify(self.seal()))
            req=Request("PUT","/v1/preferences",{},{"Idempotency-Key":"k"},{"autoplay":True},a)
            self.assertEqual(b.handle(req).status,200)
            self.assertEqual(b.handle(Request("GET","/v1/preferences",auth=a)).body["data"]["preferences"],{"autoplay":True})
            self.assertEqual(b.handle(Request("GET","/v1/metrics",auth=a)).status,403)
            self.assertEqual(b.handle(Request("POST","/v1/control/rebuild",auth=a)).status,403)
        finally:b.close()
