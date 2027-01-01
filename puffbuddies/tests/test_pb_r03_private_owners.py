"""Private owner transport regression; local socket fixtures, not live owner proof."""
from hashlib import sha256
from http.server import ThreadingHTTPServer
import json
import threading
import unittest

from puffbuddies.domain.age_verification import AgeVerificationRequest, VerificationDecision
from puffbuddies.domain.types import ProfileId
from puffbuddies.integrations.configuration import compose
from puffbuddies.integrations.native_transport import ProviderUnavailable
from puffbuddies.api.hardening import DependencyUnavailable
from puffbuddies.tests.test_pb_r03_provider_composition import Fixture, Handler, NOW

NAMES=("420Wallet","420Identity","420Notifications")
CREDENTIALS={name:("fixture-"+name+"-")*4 for name in NAMES}
PATHS={name:"/private/"+name for name in NAMES}


class OwnerHandler(Handler):
    def do_POST(self):
        if self.path=="/":
            return super().do_POST()
        request=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        service=request["service"]
        if self.path!=PATHS[service] or self.headers.get("Authorization")!="Bearer "+CREDENTIALS[service]:
            return self.reply({},403)
        body=request["request"]
        mode=request["operation"]
        if mode=="session-introspection":
            result={"active":body["token"]=="session-test",
                "token_sha256":sha256(body["token"].encode()).hexdigest(),
                "session":None}
            if result["active"]:
                result["session"]={"session_ref":"session:opaque","subject_ref":"subject:opaque",
                    "expires_at_epoch":NOW+60,"authority_generation":4,"revoked":False}
        elif mode=="minimum-disclosure-eligibility":
            result={k:body[k] for k in ("profile_id","policy_version","nonce","audience","predicate")}
            result.update(verifier_source="420Identity",verifier_version="release-2",
                proof_scheme="approved-scheme",decision="ELIGIBLE",verified_at_epoch=NOW,
                expires_at_epoch=NOW+60,revoked=False)
            if self.server.mode=="raw":
                result["date_of_birth"]="fixture-prohibited"
        elif mode=="recipient-subscription":
            result=body | {"owned":body["recipient_ref"]=="p","selection":None}
            if result["owned"]:
                result["selection"]={"sources":["puffbuddies"],"topics":["relationships"],
                    "events":["matched"],"minimum_severity":1,"channels":["in_app"],
                    "active":True,"muted":False,"operational_consent":True,
                    "promotional_consent":False,"destinations":{"in_app":"opaque:destination"}}
            if self.server.mode=="wrong-owner":
                result["recipient_ref"]="other"
        else:
            return self.reply({},400)
        envelope={k:request[k] for k in ("schema","application","service","revision",
                                       "chain_id","operation","nonce")}
        envelope.update(observed_at_epoch=NOW,result=result)
        if self.server.mode=="wrong-application":
            envelope["application"]="another-app"
        if self.server.mode=="stale":
            envelope["observed_at_epoch"]=NOW-60
        self.reply(envelope)


class PrivateOwnerTransportTests(unittest.TestCase):
    def setUp(self):
        self.server=ThreadingHTTPServer(("127.0.0.1",0),OwnerHandler)
        self.server.fixture=Fixture()
        self.server.mode=""
        self.thread=threading.Thread(target=self.server.serve_forever,
                                     kwargs={"poll_interval":.01},daemon=True)
        self.thread.start()
        self.origin="http://127.0.0.1:"+str(self.server.server_port)
        self.cfg=self.server.fixture.config(self.origin)
        self.bindings={n:{"origin":self.origin,"path":PATHS[n]} for n in NAMES}
        self.c=compose(self.cfg,private_bindings=self.bindings,private_credentials=CREDENTIALS,
            verifier_version="release-2",proof_scheme="approved-scheme",
            clock=lambda:NOW,allow_test_loopback=True)

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join()

    def proof(self):
        return self.c.verify_adult_eligibility(AgeVerificationRequest(
            ProfileId("p"),"policy","0123456789abcdef",NOW-1))

    def test_confidential_composition_over_real_http(self):
        self.assertEqual(self.c.authenticate("session-test",now_epoch=NOW).subject_ref,"subject:opaque")
        self.assertIsNone(self.c.authenticate("unknown",now_epoch=NOW))
        self.assertEqual(self.proof().decision,VerificationDecision.ELIGIBLE)
        self.assertEqual(self.c.notifications_for(ProfileId("p")).selected_subscription("sub").destinations,
                         {"in_app":"opaque:destination"})
        self.assertIsNone(self.c.notifications_for(ProfileId("other")).selected_subscription("sub"))

    def test_scope_freshness_and_minimum_disclosure(self):
        for mode in ("wrong-application","stale"):
            self.server.mode=mode
            with self.assertRaises(DependencyUnavailable):
                self.c.authenticate("session-test",now_epoch=NOW)
        self.server.mode="raw"
        with self.assertRaises(ProviderUnavailable):
            self.proof()
        self.server.mode="wrong-owner"
        with self.assertRaises(ProviderUnavailable):
            self.c.notifications_for(ProfileId("p")).selected_subscription("sub")

    def test_credentials_are_bound_to_one_operation_and_separate(self):
        with self.assertRaises(ProviderUnavailable):
            self.c.private.wallet.client.transport.request("GET","/v1/status")
        with self.assertRaises(ValueError):
            compose(self.cfg,private_bindings=self.bindings,
                private_credentials=dict.fromkeys(NAMES,"a"*40),allow_test_loopback=True)
        with self.assertRaises(ValueError):
            compose(self.cfg,private_bindings=self.bindings,
                private_credentials=CREDENTIALS)
