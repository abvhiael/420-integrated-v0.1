"""Native transport/composition qualification with a local HTTP provider fixture.

This exercises real socket I/O and consumer code, not a deployed canonical node
or a real identity/notification owner.
"""
from dataclasses import replace
from datetime import datetime, timezone
from hashlib import sha256
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import threading
import unittest
from urllib.parse import urlsplit, parse_qs

from puffbuddies.api.hardening import SessionContext, DependencyUnavailable
from puffbuddies.domain.age_verification import AgeVerificationRequest, VerificationDecision
from puffbuddies.domain.eligibility_proofs import VerifiedEligibilityProof
from puffbuddies.domain.notifications_integration import (
    NotificationSeverity, NotificationsSelection, NotificationsSubscriptionSnapshot,
)
from puffbuddies.domain.premium_entitlements import PayStatus
from puffbuddies.domain.types import ProfileId
from puffbuddies.integrations.chain_reader import SERVICE_KEYS, PAYMENT_COMPONENT
from puffbuddies.integrations.composition import PrivateOwnerPorts
from puffbuddies.integrations.configuration import compose
from puffbuddies.integrations.ecosystem import SERVICE_IDS
from puffbuddies.integrations.native_transport import ProviderOrigin, ProviderUnavailable

NOW=1000
GENESIS="0x"+"11"*32
BLOCK="0x"+"22"*32
CODE_HASH="0x"+"33"*32
RUNTIME="0x6000"
PAYMENT="0x"+"44"*32
CONVERSATION="0x"+"55"*32
LABEL="0x"+"66"*32
A="0x"+"ab"*20
B="0x"+"cd"*20
MERCHANT="0x"+"ef"*20
ASSET="0x"+"12"*20
RECORD="sha256:"+"77"*32


def addr(n):
    return "0x"+format(n,"040x")


def word(v):
    if isinstance(v,str):
        return v.removeprefix("0x").rjust(64,"0")
    return format(v,"064x")


def abi(*values):
    return "0x"+"".join(word(v) for v in values)


def stamp(n):
    return datetime.fromtimestamp(n,timezone.utc).isoformat()


def pin(a):
    return {"address":a,"runtime_sha256":sha256(bytes.fromhex(RUNTIME[2:])).hexdigest(),
            "code_hash":CODE_HASH}


class Fixture:
    def __init__(self):
        self.calls=[]
        self.wrong_chain=False
        self.stale=False
        self.revision=7
        self.code=RUNTIME
        self.refund=0
        self.status=5
        self.blocked=False
        self.bad_public=False
        self.registry=addr(0x434)
        self.services={name:addr(100+i) for i,name in enumerate(SERVICE_KEYS)}
        self.services["420Registry"]=self.registry
        self.components={k:addr(200+i) for i,k in enumerate((
            "payment","messenger_endpoints","messenger_blocks","messenger_conversations"))}

    def config(self, origin):
        return {"schema":"puffbuddies-provider-composition-v1","chain_id":420,
                "genesis_hash":GENESIS,"private_rpc_origin":origin,
                "registry":pin(self.registry),
                "services":{k:{"revision":7,"contract":pin(v)} for k,v in self.services.items()},
                "components":{k:pin(v) for k,v in self.components.items()},
                "public_origins":{k:origin for k in ("420Indexer","420Explorer","420Search",
                    "420Verify","420AppStore","420Analytics")},
                "approved_analytics_metrics":["public-count"]}

    def rpc(self, req):
        method,params=req["method"],req["params"]
        self.calls.append((method,params))
        if method=="eth_chainId":
            result=hex(421 if self.wrong_chain else 420)
        elif method=="eth_getBlockByNumber":
            block=params[0]
            result={"hash":GENESIS if block=="0x0" else BLOCK,
                    "number":"0x0" if block=="0x0" else "0x64",
                    "timestamp":hex(100 if self.stale else 990)}
        elif method=="eth_getCode":
            assert params[1]=={"blockHash":BLOCK,"requireCanonical":True}
            result=self.code
        elif method=="eth_call":
            assert params[1]=={"blockHash":BLOCK,"requireCanonical":True}
            target=params[0]["to"]
            selector=params[0]["data"][2:10]
            args=params[0]["data"][10:]
            if target==self.registry and selector=="da47d856":
                name=next(k for k,v in SERVICE_KEYS.items() if v==args)
                result=abi(self.services[name],CODE_HASH,0,self.revision,950,1)
            elif target==self.registry and selector=="5c23bdf5":
                assert args==PAYMENT_COMPONENT
                result=abi(self.components["payment"])
            elif target==self.registry and selector=="965f13ab":
                result=abi(CODE_HASH)
            elif target==self.services["420Names"] and selector=="5c23bdf5":
                assert args==LABEL[2:]
                result=abi(A,0,B,123,456,1200,5)
            elif target==self.components["payment"] and selector=="e66eefc8":
                assert args==PAYMENT[2:]
                result=abi("0x"+"aa"*32,A,MERCHANT,ASSET,100,ASSET,100,1,1,1,10,
                    self.refund,self.status)
            elif target==self.services["420Messenger"]:
                component={"3e94325d":"messenger_endpoints","967ff23e":"messenger_blocks",
                           "2e1c341c":"messenger_conversations"}[selector]
                result=abi(self.components[component])
            elif target==self.components["messenger_endpoints"] and selector=="9f8a13d7":
                result=abi(1)
            elif target==self.components["messenger_blocks"] and selector=="1d67ef25":
                result=abi(int(self.blocked))
            elif target==self.components["messenger_conversations"] and selector=="8fb97598":
                assert args==CONVERSATION[2:]
                result=abi(A,B,A,9,2,1)
            else:
                raise AssertionError("unexpected read")
        else:
            raise AssertionError("unexpected RPC method")
        return {"jsonrpc":"2.0","id":req["id"],"result":result}

    def get(self,path):
        u=urlsplit(path)
        q=parse_qs(u.query)
        self.calls.append(("GET",path))
        # Public provider clients have separate configured origins in deployment.
        # The local fixture discriminates status payloads by a test selector.
        if u.path=="/v1/status" and "chainId" in q:
            return {"apiVersion":"v1","data":{"chainId":"420","indexedHead":"100",
                "indexedHeadHash":BLOCK,"indexedHeadTimestamp":"990","authoritative":False,
                "runtime":{"stale":False,"readinessReason":None},
                "finality":{"mode":"finalized","safeHead":"100"}}}
        if u.path=="/v1/capabilities":
            return {"api":"420-search-http-v1"}
        if u.path=="/v1/status":
            return {"chainId":420,"indexedHeight":100,"safeHeight":100,"finalizedHeight":100,
                "ready":True,"consistent":True,"wrongChain":False,"stale":False,"degraded":False,
                "lastIngestAt":stamp(990),"ok":True,"indexedBlockHash":BLOCK,"finalityMode":"finalized",
                "canonical":self.bad_public,"indexedAt":stamp(990),"freshUntil":stamp(1050)}
        if u.path=="/v1/apps":
            return {"items":[{"serviceId":SERVICE_IDS["420Pay"],"version":8 if self.bad_public else 7,
                 "implementation":self.services["420Pay"],"active":True,"canonical":True,
                 "curation":{"serviceId":SERVICE_IDS["420Pay"],"description":"Pay", "sponsored":False}}]}
        if u.path.startswith("/v1/verify/"):
            return {"record":{"recordHash":RECORD,"bindingKey":"binding",
                    "classification":{"class":"FULL_MATCH"},
                    "deployment":{"chainId":420,"address":self.services["420Pay"],"runtimeCodeHash":CODE_HASH}},
                "integration":{"recordHash":RECORD,"bindingKey":"binding",
                    "verificationClass":"FULL_MATCH","canonical":self.bad_public,
                    "registryAuthority":False,"walletAuthority":False}}
        if u.path=="/v1/metrics":
            return {"count":1,"items":[{"id":"public-count","canonical":False,
                "schemaVersion":"420-analytics-metric-v1","privacyClass":"public","value":"12",
                "methodology":{"version":"v1"},"window":{"kind":"time_range",
                "startTime":stamp(900),"endTime":stamp(990)},
                "provenance":{"chainId":420,"indexedHeight":100,"indexedAt":stamp(990)}}]}
        raise AssertionError("unexpected public path")


class Handler(BaseHTTPRequestHandler):
    def log_message(self,*args):
        pass

    def reply(self,value,status=200):
        raw=json.dumps(value).encode()
        self.send_response(status)
        self.send_header("Content-Type","application/json")
        self.send_header("Content-Length",str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_POST(self):
        self.reply(self.server.fixture.rpc(json.loads(self.rfile.read(
            int(self.headers["Content-Length"])))))

    def do_GET(self):
        if self.path=="/redirect":
            self.send_response(302)
            self.send_header("Location","https://example.invalid")
            self.end_headers()
            return
        self.reply(self.server.fixture.get(self.path))


class OwnerFixture:
    def authenticate(self, token, *, now_epoch):
        if token!="valid-session":
            return None
        return SessionContext("session:opaque","subject:opaque",now_epoch+60,3)

    def verify_eligibility_proof(self, challenge):
        return VerifiedEligibilityProof(challenge.profile_id,challenge.policy_version,challenge.nonce,
            challenge.audience,challenge.predicate,"420Identity","release-2","approved-scheme",
            VerificationDecision.ELIGIBLE,991,1200)

    def selected_subscription_for(self, recipient, subscription_id):
        if recipient!=ProfileId("p") or subscription_id!="sub":
            return None
        sub=NotificationsSubscriptionSnapshot("sub",frozenset({"puffbuddies"}),
            frozenset({"relationships"}),frozenset({"matched"}),NotificationSeverity.INFO,
            ("in_app",),True,False,True,False)
        return NotificationsSelection(sub,{"in_app":"private:destination"})


class CompositionTests(unittest.TestCase):
    def setUp(self):
        self.fixture=Fixture()
        self.server=ThreadingHTTPServer(("127.0.0.1",0),Handler)
        self.server.fixture=self.fixture
        self.thread=threading.Thread(target=self.server.serve_forever,kwargs={"poll_interval":.01},daemon=True)
        self.thread.start()
        self.origin="http://127.0.0.1:"+str(self.server.server_port)
        owner=OwnerFixture()
        self.cfg=self.fixture.config(self.origin)
        self.ports=PrivateOwnerPorts(owner,owner,owner,"release-2","approved-scheme")
        self.composed=compose(self.cfg,private=self.ports,clock=lambda:NOW,allow_test_loopback=True)

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join()

    def test_all_dependency_paths_have_configuration(self):
        status=self.composed.configuration_status()
        self.assertEqual(len(status),13)
        self.assertTrue(all(x=="configured_not_qualified" for x in status.values()))
        for name in SERVICE_KEYS:
            self.assertEqual(self.composed.chain.service(name).service_id,SERVICE_IDS[name])

    def test_wallet_identity_and_notification_owner_ports(self):
        c=self.composed
        self.assertEqual(c.authenticate("valid-session",now_epoch=NOW).subject_ref,"subject:opaque")
        self.assertIsNone(c.authenticate("invalid",now_epoch=NOW))
        response=c.verify_adult_eligibility(AgeVerificationRequest(ProfileId("p"),"policy",
            "0123456789abcdef",990))
        self.assertEqual(response.decision,VerificationDecision.ELIGIBLE)
        self.assertEqual(c.notifications_for(ProfileId("p")).selected_subscription("sub").subscription.subscription_id,"sub")
        self.assertIsNone(c.notifications_for(ProfileId("other")).selected_subscription("sub"))

    def test_unconfigured_private_owners_fail_closed(self):
        c=compose(self.cfg,clock=lambda:NOW,allow_test_loopback=True)
        self.assertEqual(c.configuration_status()["420Identity"],"unconfigured")
        with self.assertRaises(DependencyUnavailable):
            c.authenticate("valid-session",now_epoch=NOW)
        with self.assertRaises(ProviderUnavailable):
            c.notifications_for(ProfileId("p"))

    def test_name_and_pay_chain_reads(self):
        c=self.composed
        name=c.chain.name_resolution(LABEL)
        self.assertEqual(set(name),{"label_hash","expires_at_epoch","resolved","source_version"})
        pay=c.payment_reader_for(PAYMENT)
        row=pay.payment(PAYMENT)
        self.assertEqual(row.status,PayStatus.SETTLED)
        self.assertEqual(row.tip_amount,10)
        self.fixture.refund=110
        self.fixture.status=6
        self.assertEqual(pay.payment(PAYMENT).refunded_amount,110)
        with self.assertRaises(ProviderUnavailable):
            pay.payment(LABEL)

    def test_messenger_pair_scope(self):
        reader=self.composed.messenger_reader_for((A,B),(CONVERSATION,))
        self.assertTrue(reader.endpoint_active(A))
        self.assertFalse(reader.blocked(A,B))
        self.fixture.blocked=True
        self.assertTrue(reader.blocked(A,B))
        self.assertEqual(reader.conversation(CONVERSATION).state.value,"ACTIVE")
        with self.assertRaises(ProviderUnavailable):
            reader.endpoint_active(MERCHANT)
        with self.assertRaises(ProviderUnavailable):
            reader.conversation(PAYMENT)

    def test_public_projection_clients(self):
        p=self.composed.public
        for projection in (p.indexer(),p.explorer(),p.search()):
            self.assertEqual(projection.chain_id,420)
            self.assertFalse(projection.canonical_authority_claimed)
        self.assertEqual(p.appstore("420Pay").service_version,7)
        self.assertEqual(p.verify("420Pay").classification,"FULL_MATCH")
        self.assertEqual(p.analytics("public-count").value,12)
        with self.assertRaises(ProviderUnavailable):
            p.analytics("private-count")

    def test_wrong_network_stale_and_code_mismatch(self):
        for attr,value in (("wrong_chain",True),("stale",True),("code","0x6001")):
            old=getattr(self.fixture,attr)
            setattr(self.fixture,attr,value)
            with self.subTest(attr=attr), self.assertRaises(ProviderUnavailable):
                self.composed.chain.service("420Pay")
            setattr(self.fixture,attr,old)

    def test_revision_and_public_authority_conflicts(self):
        self.fixture.revision=8
        with self.assertRaises(PermissionError):
            self.composed.chain.service("420Pay")
        self.fixture.revision=7
        self.fixture.bad_public=True
        with self.assertRaises(PermissionError):
            self.composed.public.appstore("420Pay")
        with self.assertRaises(ProviderUnavailable):
            self.composed.public.verify("420Pay")
        with self.assertRaises(ProviderUnavailable):
            self.composed.public.analytics("public-count")

    def test_transport_rejects_redirect_and_unsafe_config(self):
        with self.assertRaises(ProviderUnavailable):
            self.composed.public.transports["420Search"].request("GET","/redirect")
        with self.assertRaises(ValueError):
            ProviderOrigin(self.origin)
        with self.assertRaises(ValueError):
            ProviderOrigin("http://example.com",True)
        with self.assertRaises(ValueError):
            ProviderOrigin("https://example.com/path")
        with self.assertRaises(ValueError):
            compose(self.cfg | {"extra":"bad"},allow_test_loopback=True)
        self.assertTrue(all(method=="GET" or method in ("eth_call","eth_chainId","eth_getBlockByNumber","eth_getCode")
                           for method,_ in self.fixture.calls))


if __name__=="__main__":
    unittest.main()
