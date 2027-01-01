"""PB-R04 exact process/socket, schema, domain and recovery qualification.

The chain/owner endpoints here are explicit test fixtures. PB-R03's retained
actual owner-process evidence qualifies those unchanged upstream handlers.
"""
from contextlib import closing
from hashlib import sha256
from http.client import HTTPSConnection
from http.server import ThreadingHTTPServer
import io
import json
import multiprocessing
import os
from pathlib import Path
import secrets
import socket
import ssl
import tempfile
import threading
import time
import unittest
from unittest.mock import patch

from PIL import Image
from puffbuddies.api.hardening import API_BASE, ROUTES, SessionContext
from puffbuddies.api.gateway import HandoffPorts
from puffbuddies.domain.age_verification import VerificationDecision
from puffbuddies.domain.messenger_integration import MessengerAccountBinding
from puffbuddies.domain.types import ProfileId
from puffbuddies.runtime import RuntimeConfig, Runtime, main
from puffbuddies.storage.runtime import RuntimeStore
from puffbuddies.tests.test_pb_r03_provider_composition import Fixture, Handler, A, B, MERCHANT, addr, abi, pin, CODE_HASH, BLOCK

from puffbuddies.integrations.subscription_oracle import ORACLE_SERVICE_KEY, READ_NUMERIC
from puffbuddies.integrations.subscription_pay import COMPONENTS, CURRENCY_420, ZERO
from puffbuddies.domain.subscription_billing import NATIVE_ASSET
MERCHANT_KEY="test-merchant-executor-only-"*3
NAMES=("420Wallet","420Identity","420Notifications")
CREDENTIALS={n:("fixture-read-"+n+"-")*4 for n in NAMES}

def free_port():
    with closing(socket.socket()) as s:
        s.bind(("127.0.0.1",0))
        return s.getsockname()[1]

def run_process(env):
    os.environ.update(env)
    raise SystemExit(main())

class LiveClockFixture(Fixture):
    def __init__(self):
        super().__init__()
        self.decisions={}
        self.fail_identity=False
        self.fail_wallet=False
        self.fail_notifications=False
        self.revoked_tokens=set()
        self.recipient=None
        self.subscriptions=False
        self.oracle=addr(301)
        self.pay_pins={k:addr(302+i) for i,k in enumerate(("invoice","merchant","native_quote"))}
        self.feed="0x"+"77"*32
        self.merchant_id="0x"+"88"*32
        self.assets="0x"+"99"*32
        self.oracle_stamp=int(time.time())-1
        self.price=1
        self.invoices={}
        self.payments={}
        self.issued=0
        self.lose_ack=False
    def rpc(self,req):
        if self.subscriptions and req["method"]=="eth_call":
            call,block=req["params"]
            assert block=={"blockHash":BLOCK,"requireCanonical":True}
            target=call["to"]
            selector,args=call["data"][2:10],call["data"][10:]
            result=None
            if target==self.registry and selector=="da47d856" and args==ORACLE_SERVICE_KEY:
                result=abi(self.oracle,CODE_HASH,0,7,950,1)
            elif target==self.oracle and selector==READ_NUMERIC and args==self.feed[2:]:
                result=abi(self.price,self.oracle_stamp,2,10000,0,3)
            elif target==self.registry and selector=="5c23bdf5":
                for k in self.pay_pins:
                    if args==COMPONENTS[k]:result=abi(self.pay_pins[k])
            elif target==self.pay_pins["merchant"] and args==self.merchant_id[2:]:
                if selector=="20003022":result=abi(MERCHANT,0,0,1,1,1)
                elif selector=="10a76eda":result=abi(MERCHANT,1,0)
            elif target==self.pay_pins["native_quote"] and selector=="e7eceeea":
                result=abi(self.assets)
            elif target==self.pay_pins["invoice"]:
                if selector=="cb802c8b":result="0x"+"".join(self.invoices.get(args,[ZERO]*15))
                elif selector=="40aa1f40":result=abi(int(args in self.payments))
            elif target==self.components["payment"]:
                if selector=="4ae4f1c6":result=abi(sha256(args.encode()).hexdigest() if args in self.payments else 0)
                elif selector=="e66eefc8":
                    ref=next(k for k in self.payments if sha256(k.encode()).hexdigest()==args)
                    status,refund,payer=self.payments[ref]
                    amount=int(self.invoices[ref][4],16)
                    result=abi(ref,payer,MERCHANT,NATIVE_ASSET,amount,NATIVE_ASSET,amount,1,1,1,0,refund,status)
            if result is not None:return {"jsonrpc":"2.0","id":req["id"],"result":result}

        out=super().rpc(req)
        if req["method"]=="eth_getBlockByNumber" and req["params"][0]=="finalized" and not self.stale:
            self.oracle_stamp=int(time.time())-1
            out["result"]["timestamp"]=hex(self.oracle_stamp)
        return out

class OwnerRPCHandler(Handler):
    def do_POST(self):
        f=self.server.fixture
        req=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.path=="/":
            return self.reply(f.rpc(req))
        if self.path=="/private/subscription-merchant":
            if self.headers.get("Authorization")!="Bearer "+MERCHANT_KEY:return self.reply({},403)
            d=req["descriptor"];ref=req["commandId"]
            assert set(req)=={"descriptor","commandId"} and ref==d["invoiceId"]
            assert d["target"]==f.pay_pins["invoice"] and d["controller"]==MERCHANT and d["value"]=="0"
            raw=d["calldata"];assert raw[:10]=="0x0219a633" and len(raw)==10+16*64
            words=[raw[i:i+64] for i in range(10,len(raw),64)]
            assert words[0]==ref[2:] and words[4]==CURRENCY_420
            old=f.invoices.setdefault(words[0],words[1:]);assert old==words[1:]
            f.issued+=1
            if f.lose_ack:f.lose_ack=False;return self.reply({},503)
            return self.reply({"accepted":True})
        name=req["service"]
        if name not in CREDENTIALS or self.path!="/private/"+name or self.headers.get("Authorization")!="Bearer "+CREDENTIALS[name]:
            return self.reply({},403)
        now=int(time.time())
        body=req["request"]
        op=req["operation"]
        if name=="420Wallet":
            if f.fail_wallet:return self.reply({},503)
            if op=="subscription-payment-account":
                token=body["session_ref"].removeprefix("session:")
                if token not in ("alice-token","bob-token") or token in f.revoked_tokens or body["subject_ref"]!="subject:"+token or body["authority_generation"]!=1:return self.reply({},403)
                result=body | {"payer_ref":A if token=="alice-token" else B}
                envelope={k:req[k] for k in ("schema","application","service","revision","chain_id","operation","nonce")}
                envelope.update(observed_at_epoch=now,result=result)
                return self.reply(envelope)
            token=body["token"]
            active=token in ("alice-token","bob-token","charlie-token")+getattr(f,"extra_tokens",()) and token not in f.revoked_tokens
            result={"active":active,"token_sha256":sha256(token.encode()).hexdigest(),"session":None}
            if active:
                result["session"]={"session_ref":"session:"+token,"subject_ref":"subject:"+token,
                    "expires_at_epoch":now+600,"authority_generation":1,"revoked":False}
        elif name=="420Identity":
            if f.fail_identity:return self.reply({},503)
            decision=f.decisions.get(body["profile_id"],"UNKNOWN")
            result={k:body[k] for k in ("profile_id","policy_version","nonce","audience","predicate")}
            result.update(verifier_source="420Identity",verifier_version="420identity-pb-v1",
                proof_scheme="ed25519-minimum-disclosure-v1",decision=decision,verified_at_epoch=now,
                expires_at_epoch=now+600 if decision!="UNKNOWN" else None,revoked=False)
        elif name=="420Notifications":
            if f.fail_notifications:return self.reply({},503)
            owned=body["recipient_ref"]==f.recipient and body["subscription_id"]=="sub"
            result=body | {"owned":owned,"selection":None}
            if owned:
                result["selection"]={"sources":["puffbuddies"],"topics":["relationships"],
                    "events":["matched"],"minimum_severity":1,"channels":["in_app"],"active":True,
                    "muted":False,"operational_consent":True,"promotional_consent":False,
                    "destinations":{"in_app":"private:destination"}}
        else:return self.reply({},400)
        envelope={k:req[k] for k in ("schema","application","service","revision","chain_id","operation","nonce")}
        envelope.update(observed_at_epoch=now,result=result)
        return self.reply(envelope)

class BackendTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.directory=Path(self.temp.name)
        self.state=self.directory/"state"
        self.state.mkdir(mode=0o700)
        self.cert=os.environ["PB_R04_TEST_CERT"]
        self.key=os.environ["PB_R04_TEST_KEY"]
        self.fixture=LiveClockFixture()
        self.provider=ThreadingHTTPServer(("127.0.0.1",0),OwnerRPCHandler)
        self.provider.fixture=self.fixture
        server_tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        server_tls.load_cert_chain(self.cert,self.key)
        self.provider.socket=server_tls.wrap_socket(self.provider.socket,server_side=True)
        self.thread=threading.Thread(target=self.provider.serve_forever,kwargs={"poll_interval":.01},daemon=True)
        self.thread.start()
        self.addCleanup(self.stop_provider)
        self.origin="https://127.0.0.1:"+str(self.provider.server_port)
        provider_file=self.directory/"providers.json"
        provider_file.write_text(json.dumps(self.fixture.config(self.origin)))
        self.port=free_port()
        self.host="127.0.0.1:"+str(self.port)
        self.config_path=self.directory/"runtime.json"
        self.config_data={"schema":"puffbuddies-runtime-v1","bind":"127.0.0.1","port":self.port,
            "allowed_hosts":[self.host],"state_directory":str(self.state),"tls_certificate":self.cert,
            "tls_key":self.key,"provider_config":str(provider_file),
            "private_bindings":{n:{"origin":self.origin,"path":"/private/"+n} for n in NAMES},
            "eligibility_policy":"policy","premium_policy":"premium-v1","area_cells":["area-a","area-b"],
            "worker_interval":10}
        self.config_path.write_text(json.dumps(self.config_data))
        self.env={"PB_RUNTIME_CONFIG":str(self.config_path),"SSL_CERT_FILE":self.cert,"PB_LOCAL_SQLITE_QUALIFICATION":"1"}
        self.env.update({"PB_"+n.removeprefix("420").upper()+"_READ_KEY":v for n,v in CREDENTIALS.items()})
        self.process=None
        self.addCleanup(self.stop_process)

    def stop_provider(self):
        self.provider.shutdown();self.provider.server_close();self.thread.join()

    def start_process(self):
        self.process=multiprocessing.get_context("spawn").Process(target=run_process,args=(self.env,))
        self.process.start()
        deadline=time.monotonic()+20
        while time.monotonic()<deadline:
            if not self.process.is_alive():self.fail("backend process exited")
            try:
                if self.request("/readyz",token=None,raw_path=True)[0]==200:return
            except (OSError,ssl.SSLError):pass
            time.sleep(.1)
        self.fail("backend did not become ready")

    def stop_process(self):
        if self.process is not None:
            self.process.terminate()
            self.process.join(15)
            if self.process.is_alive():
                self.process.kill();self.process.join(5)
            self.process.close();self.process=None

    def request(self,path,token="alice-token",method="GET",body=None,key=None,headers=None,raw_path=False):
        conn=HTTPSConnection("127.0.0.1",self.port,timeout=15,context=ssl.create_default_context(cafile=self.cert))
        h={"Host":self.host,"Accept":"application/json"}
        if token is not None:h["Authorization"]="Bearer "+token
        if body is not None and not isinstance(body,bytes):
            h["Content-Type"]="application/json";body=json.dumps(body).encode()
        if method!="GET":h["Idempotency-Key"]=key or secrets.token_hex(20)
        h.update(headers or {})
        try:
            conn.request(method,path if raw_path else API_BASE+path,body=body,headers=h)
            res=conn.getresponse();raw=res.read()
            return res.status,json.loads(raw) if raw else None
        finally:conn.close()

    def ok(self,path,token="alice-token",method="GET",body=None,key=None,headers=None,status=200):
        code,result=self.request(path,token,method,body,key,headers)
        self.assertEqual(code,status,(path,code,result))
        if result is not None:self.assertGreaterEqual(result["authorityGeneration"],1)
        return result

    def photo(self,token):
        buf=io.BytesIO()
        Image.new("RGB",(16,16),(30,40,50)).save(buf,format="PNG")
        raw=b'--boundary\r\nContent-Disposition: form-data; name="media"; filename="photo.png"\r\nContent-Type: image/png\r\n\r\n'+buf.getvalue()+b'\r\n--boundary--\r\n'
        out=self.ok("/profile/media",token,"POST",raw,headers={"Content-Type":"multipart/form-data; boundary=boundary"},status=201)
        self.assertTrue(out["mediaRef"].startswith("media-"))
        return out["mediaRef"]

    def onboard(self,token,name,cell="area-a"):
        p=self.ok("/session",token)["profileId"]
        self.fixture.decisions[p]="ELIGIBLE"
        self.assertEqual(self.ok("/eligibility",token)["state"],"ELIGIBLE")
        data={"profile":{"displayName":name,"intent":"BOTH","about":"Private-safe bio",
                         "prompt":"A prompt","coarseArea":cell,"distanceBand":"LOCAL"}}
        self.ok("/profile",token,"PUT",data)
        self.photo(token)
        self.ok("/profile/visibility",token,"PUT",{"visibility":"DISCOVERABLE"})
        self.assertEqual(self.ok("/lifecycle",token,"POST",{"action":"REACTIVATE"})["state"],"ACTIVE")
        return p,data

    def subscription_store(self):return RuntimeStore(str(self.state))

    def test_subscription_tls_checkout_recovery(self):
        f=self.fixture;f.subscriptions=True
        cfg=f.config(self.origin);cfg["subscription_oracle"]={"feed_id":f.feed,"revision":7,"contract":pin(f.oracle)}
        Path(self.config_data["provider_config"]).write_text(json.dumps(cfg))
        self.config_data["subscription_billing"]={"merchant_id":f.merchant_id,"merchant":MERCHANT,"payout":MERCHANT,"pay_origin":self.origin,
          "pins":{k:pin(v) for k,v in f.pay_pins.items()},"execution_origin":self.origin,"execution_path":"/private/subscription-merchant","refund_seconds":2592000}
        self.config_path.write_text(json.dumps(self.config_data))
        self.env.update(PB_SUBSCRIPTION_INVOICE_KEY="a"*64,PB_SUBSCRIPTION_MERCHANT_KEY=MERCHANT_KEY)
        self.start_process()
        p,_=self.onboard("alice-token","Alice")
        q,_=self.onboard("bob-token","Bob")
        path="/premium/subscription"
        def action(body):return self.ok(path,"alice-token","POST",body)
        def premium():return self.ok("/premium/entitlements")
        data=premium()
        self.assertTrue(data["checkoutAvailable"])
        self.assertEqual(data["offers"][1]["nativeUnits"],str(399*10**18))
        pending=action({"action":"select","tier":"PLUS"})["pending"]
        f.price=10
        self.assertEqual(premium()["offers"][1]["nativeUnits"],str(399*10**17))
        f.lose_ack=True
        self.assertEqual(self.request(path,"alice-token","POST",{"action":"checkout"})[0],503)
        self.assertEqual(f.issued,1)
        ref=next(iter(f.invoices))
        result=action({"action":"checkout"})
        self.assertIn(ref,result["checkoutUrl"])
        self.assertEqual(result["pending"],pending)
        self.assertEqual(f.issued,1)
        self.assertIsNone(self.ok("/premium/entitlements","bob-token")["subscription"])
        f.payments[ref]=(4,0,A)
        self.assertEqual(premium()["features"],[])
        f.payments[ref]=(5,0,B)
        self.assertEqual(self.request("/premium/entitlements")[0],403)
        f.payments[ref]=(5,0,A)
        self.assertEqual(action({"action":"checkout"})["activeTier"],"PLUS")
        self.assertEqual(len(premium()["features"]),3)
        self.stop_process();self.start_process()
        self.assertEqual(premium()["activeTier"],"PLUS")
        self.assertEqual(action({"action":"select","tier":"PREMIUM"})["nextTier"],"PREMIUM")
        self.assertEqual(action({"action":"cancel"})["activeTier"],"PLUS")
        self.assertEqual(f.issued,1)
        self.ok("/safety/action","bob-token","POST",{"profileId":p,"action":"BLOCK"})
        self.assertEqual(self.ok("/discovery")["items"],[])
        f.payments[ref]=(7,1,A)
        self.assertEqual(premium()["features"],[])
        self.assertEqual(premium()["activeTier"],"FREE")
        f.decisions[p]="INELIGIBLE"
        self.assertEqual(self.request(path,"alice-token","POST",{"action":"select","tier":"PREMIUM"})[0],403)
        self.stop_process()
        store=self.subscription_store()
        try:
            with store.transaction():
                record=store.get("subscription",p)
                self.assertIsNone(record.values["active"])
                self.assertNotIn(ref,str(record.values))
                self.assertNotIn(A,str(record.values))
        finally:store.close()

    def test_subscription_catalogue_and_unconfigured_checkout(self):
        self.start_process()
        self.assertEqual(self.request("/premium/entitlements",token=None)[0],401)
        p,_=self.onboard("alice-token","Alice")
        premium=self.ok("/premium/entitlements")
        self.assertEqual(premium["features"],[])
        self.assertEqual([(row["tier"],row["usdCents"]) for row in premium["offers"]],[("FREE",0),("PLUS",399),("PREMIUM",599)])
        self.assertEqual([row["nativeUnits"] for row in premium["offers"]],["0",None,None])
        self.assertEqual(premium["activeTier"],"FREE")
        self.assertIs(premium["checkoutAvailable"],False)
        self.assertEqual(premium["checkoutReason"],"PRICE_UNAVAILABLE")
        self.assertEqual(set(premium["featureInventory"]),{"ADVANCED_FILTERS","LIKED_YOU","INCOGNITO","PROFILE_CUSTOMIZATION","UNDO_REWIND","COSMETIC"})
        self.fixture.decisions[p]="INELIGIBLE"
        self.assertEqual(self.request("/premium/entitlements")[0],403)

    def test_executable_backend_two_profiles_and_recovery(self):
        self.start_process()
        self.assertEqual(self.request("/healthz",token=None,raw_path=True)[0],200)
        self.assertEqual(self.request("/session",token=None)[0],401)
        self.assertEqual(self.request("/session",headers={"Origin":"https://foreign.invalid"})[0],403)
        self.assertEqual(self.request("/session?extra=1")[0],403)
        p,data=self.onboard("alice-token","Alice")
        q,_=self.onboard("bob-token","Bob")
        self.assertNotEqual(p,q)
        self.fixture.recipient=p
        self.assertEqual(self.ok("/profile")["profile"]["displayName"],"Alice")
        self.assertEqual(self.request("/profile","alice-token","PUT",{"profile":{"displayName":"X","intent":"BOTH","profileId":q}})[0],403)
        cards=self.ok("/discovery")["items"]
        self.assertEqual(cards,[{"profileId":q,"displayName":"Bob","summary":"Private-safe bio"}])
        self.assertNotIn("mediaRefs",cards[0])
        self.assertFalse(self.ok("/relationships/action","alice-token","POST",{"profileId":q,"action":"LIKE"})["matched"])
        self.assertTrue(self.ok("/relationships/action","bob-token","POST",{"profileId":p,"action":"LIKE"})["matched"])
        self.assertEqual(self.ok("/matches")["items"][0]["profileId"],q)
        self.assertEqual(self.request("/messenger/entry","alice-token","POST",{"profileId":q})[0],503)
        self.assertEqual(self.request("/notifications")[0],503)
        self.assertEqual(self.request("/notifications/device","alice-token","POST",{"subscriptionId":"sub","deviceRef":"device"})[0],503)
        self.assertEqual(self.request("/notifications/device","bob-token","POST",{"subscriptionId":"sub","deviceRef":"device"})[0],403)
        self.assertEqual(self.ok("/premium/entitlements")["features"],[])
        self.assertEqual(self.ok("/verification")["indicators"],[])
        self.fixture.decisions[q]="INELIGIBLE"
        self.assertEqual(self.ok("/matches")["items"],[])
        self.fixture.decisions[q]="ELIGIBLE"
        self.fixture.fail_identity=True
        self.assertEqual(self.request("/discovery")[0],503)
        self.assertEqual(self.request("/profile/visibility","alice-token","PUT",{"visibility":"HIDDEN"})[0],200)
        self.fixture.fail_identity=False
        self.ok("/profile/visibility","alice-token","PUT",{"visibility":"DISCOVERABLE"})
        self.assertEqual(self.ok("/matches")["items"][0]["profileId"],q)
        self.ok("/safety/action","alice-token","POST",{"profileId":q,"action":"REPORT","details":{"note":"private note"}})
        self.ok("/safety/action","alice-token","POST",{"profileId":q,"action":"UNMATCH"})
        self.assertEqual(self.ok("/matches")["items"],[])
        self.ok("/safety/action","alice-token","POST",{"profileId":q,"action":"BLOCK"})
        self.assertEqual(self.ok("/discovery","bob-token")["items"],[])
        self.fixture.revoked_tokens.add("bob-token")
        self.assertEqual(self.request("/session","bob-token")[0],401)
        self.fixture.revoked_tokens.clear()
        saved_key="replay-"+secrets.token_hex(16)
        self.ok("/profile","alice-token","PUT",data,key=saved_key)
        self.stop_process()
        self.start_process()
        self.assertEqual(self.ok("/session")["profileId"],p)
        self.assertEqual(self.ok("/profile")["profile"]["displayName"],"Alice")
        self.assertEqual(self.request("/profile","alice-token","PUT",data,key=saved_key)[0],409)
        self.assertEqual(self.ok("/lifecycle","alice-token","POST",{"action":"DELETE_REQUEST"})["state"],"DELETE_REQUESTED")
        self.assertEqual(self.ok("/deletion/status")["state"],"DELETE_REQUESTED")
        self.assertEqual(self.request("/discovery")[0],403)
        self.stop_process()
        store=RuntimeStore(str(self.state))
        try:
            with store.transaction():
                self.assertEqual(len(store.rows("safety")),1)
                self.assertEqual(store.db.execute("SELECT count(*) FROM private_evidence").fetchone()[0],1)
                self.assertEqual(store.db.execute("SELECT count(*) FROM private_media").fetchone()[0],2)
                self.assertTrue(all("alice-token" not in str(row) and "private note" not in str(row)
                     for row in store.db.execute("SELECT * FROM audit")))
        finally:store.close()
        print("PB-R04 executable TLS HTTP, domain composition, restart and fail-closed recovery PASS")

    def test_runtime_config_and_dependency_readiness(self):
        cfg=RuntimeConfig.from_env(self.env)
        self.assertEqual(cfg.hosts,frozenset({self.host}))
        bad=self.env.copy();bad["PB_IDENTITY_READ_KEY"]=bad["PB_WALLET_READ_KEY"]
        with self.assertRaises(ValueError):RuntimeConfig.from_env(bad)
        with self.assertRaises(ValueError):RuntimeConfig.from_env({})
        with patch.dict(os.environ,self.env):
            runtime=Runtime(cfg)
            try:
                self.assertEqual(set(runtime.gateway.handlers),{r.route_id for r in ROUTES.values()})
                self.assertTrue(runtime.tick())
                self.fixture.fail_identity=True
                self.assertFalse(runtime.tick())
                self.fixture.fail_identity=False
                self.assertTrue(runtime.tick())
                self.fixture.wrong_chain=True
                self.assertFalse(runtime.tick())
                self.fixture.wrong_chain=False
                self.assertTrue(runtime.tick())
            finally:runtime.close()

    def test_local_store_transaction_replay_and_worker_expiry(self):
        store=RuntimeStore(str(self.state))
        try:
            with store.transaction():
                p=store.subject(SessionContext("session:local","subject:local",200,1))
            with self.assertRaises(ValueError):
                with store.transaction():
                    store.put_current("lifecycle",p,{"profile_id":p,"state":"ACTIVE","version":1})
                    raise ValueError("rollback")
            with store.transaction():self.assertIsNone(store.get("lifecycle",p))
            self.assertTrue(store.reserve(session_ref="s",key="k",fingerprint="f",now_epoch=100))
            self.assertFalse(store.reserve(session_ref="s",key="k",fingerprint="f",now_epoch=100))
            from puffbuddies.domain.eligibility_state import EligibilityRecord
            from puffbuddies.domain.types import EligibilityState
            from puffbuddies.domain.eligibility_persistence import persist_eligibility
            with store.transaction():
                persist_eligibility(store,EligibilityRecord(ProfileId(p),EligibilityState.ELIGIBLE,"v","policy",110,1,100),expected_version=None)
            store.cleanup(111)
            with store.transaction():
                self.assertEqual(store.get("eligibility_projection",p).values["decision"],"EXPIRED")
                self.assertEqual(store.marker(p).generation,2)
        finally:store.close()

if __name__=="__main__":
    unittest.main()
