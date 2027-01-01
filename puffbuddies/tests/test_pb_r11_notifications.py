"""Actual PB-R11 delivery through the canonical Go Notifications owner.

The retained PB-R10 real Messenger TLS/EVM journey supplies confirmed message
receipts. Its Wallet/Identity test enrollment and network RPC remain local.
"""
import base64
from contextlib import closing
import json
from http.client import HTTPSConnection
import os
from pathlib import Path
import secrets
import ssl
import subprocess
import time
import unittest

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from puffbuddies.tests.test_pb_r10_messenger import MessengerJourney
from puffbuddies.tests.test_pb_r04_runtime import free_port
from puffbuddies.domain.safety import load_case,persist_case,advance_case,apply_action,ModeratorRole,ModerationState,SafetyAction
from puffbuddies.domain.profiles import load_profile
from puffbuddies.domain.types import ProfileId

def rawurl(value):return base64.urlsafe_b64encode(value).decode().rstrip("=")
def compact(value):return json.dumps(value,separators=(",",":"),ensure_ascii=True).encode()

class NotificationJourney(MessengerJourney):
    def setUp(self):
        super().setUp()
        self.notice_port=free_port()
        self.notice_key=secrets.token_hex(32)
        self.control_key=secrets.token_hex(32)
        self.issuer=Ed25519PrivateKey.generate()
        idkey=Ed25519PrivateKey.generate()
        for name in ("notice-owner","identity-owner"):
            (self.directory/name).mkdir(mode=0o700)
        self.notice_env=dict(os.environ,PB_OWNER_CHAIN_ID="420",PB_OWNER_BIND="127.0.0.1:"+str(self.notice_port),
            PB_OWNER_WALLET_SUBJECT_KEY=rawurl(secrets.token_bytes(32)),
            PB_OWNER_IDENTITY_PUBLIC_KEY=rawurl(idkey.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)),
            PB_OWNER_IDENTITY_ISSUER="identity-local",PB_OWNER_IDENTITY_POLICY="policy",
            PB_OWNER_IDENTITY_STATE_DIR=str(self.directory/"identity-owner"),
            PB_OWNER_NOTIFICATIONS_PUBLIC_KEY=rawurl(self.issuer.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)),
            PB_OWNER_NOTIFICATIONS_ISSUER="notice-local",PB_OWNER_NOTIFICATIONS_STATE_DIR=str(self.directory/"notice-owner"),
            PB_OWNER_NOTIFICATIONS_EVENT_KEY=self.notice_key,PB_OWNER_TLS_CERT=self.cert,PB_OWNER_TLS_KEY=self.key)
        for n in ("WALLET","IDENTITY","NOTIFICATIONS"):
            self.notice_env["PB_OWNER_"+n+"_REVISION"]="1"
            self.notice_env["PB_OWNER_"+n+"_READ_KEY"]=secrets.token_hex(32)
            self.notice_env["PB_OWNER_"+n+"_CONTROL_KEY"]=self.control_key if n=="NOTIFICATIONS" else secrets.token_hex(32)
        self.notice_env.pop("PB_OWNER_WALLET_RPC",None)
        self.env.update(PB_NOTIFICATION_EVENT_KEY=self.notice_key,PB_NOTIFICATION_EVENT_ORIGIN="https://127.0.0.1:"+str(self.notice_port))
        self.notice_process=None;self.profiles={};self.sent=set();self.match_ids={}
        self.addCleanup(self.stop_notice_owner)
        self.start_notice_owner()

    def owner_post(self,path,credential,value):
        conn=HTTPSConnection("127.0.0.1",self.notice_port,timeout=5,context=ssl.create_default_context(cafile=self.cert))
        try:
            conn.request("POST",path,body=compact(value),headers={"Authorization":"Bearer "+credential,"Content-Type":"application/json"})
            r=conn.getresponse()
            return r.status,json.loads(r.read())
        finally:conn.close()

    def start_notice_owner(self):
        self.notice_process=subprocess.Popen([os.environ["PB_R11_OWNER_BIN"]],env=self.notice_env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        for _ in range(100):
            if self.notice_process.poll() is not None:self.fail("actual Notifications owner exited")
            try:
                code,body=self.owner_post("/events/420Notifications",self.notice_key,{"operation":"feed","recipient_ref":"pb-"+"f"*48})
                if code==200 and body["items"]==[]:return
            except (OSError,ssl.SSLError):pass
            time.sleep(.05)
        self.fail("Notifications owner unavailable")

    def stop_notice_owner(self):
        if self.notice_process is not None:
            self.notice_process.terminate()
            try:self.notice_process.wait(timeout=8)
            except subprocess.TimeoutExpired:self.notice_process.kill();self.notice_process.wait(timeout=8)
            self.notice_process=None

    def grant(self,p,revision=1,revoked=False):
        now=int(time.time())
        # Go struct field ordering is part of the approved signed consent schema.
        selection={"sources":["puffbuddies"],"topics":["relationships","messages","account","safety"],
            "events":["matched","message_available","account_update","eligibility_update","safety_update"],
            "minimum_severity":1,"channels":["in_app"],"active":not revoked,"muted":False,
            "operational_consent":not revoked,"promotional_consent":False,"destinations":{"in_app":"private:local-feed"}}
        grant={"issuer":"notice-local","recipient_ref":p,"subscription_id":"sub:"+p,"revision":revision,
            "issued_at_epoch":now-1,"expires_at_epoch":now+3600,"revoked":revoked,"selection":selection}
        signature=rawurl(self.issuer.sign(b"420Notifications/PuffBuddies/recipient-consent/v1\n"+compact(grant)))
        code,result=self.owner_post("/control/420Notifications/admit",self.control_key,{"grant":grant,"signature":signature})
        self.assertEqual((code,result),(200,{"accepted":True}))

    def onboard(self,token,name,cell="area-a"):
        p=self.ok("/session",token)["profileId"]
        self.profiles[p]=token;self.grant(p)
        return super().onboard(token,name,cell)

    def feed(self,token):
        result=self.ok("/notifications",token)
        items=result["items"]
        self.assertEqual(result["unread"],sum(not x["read"] for x in items))
        for x in items:
            self.assertEqual(set(x),{"notificationId","kind","label","read","authoritative"})
            self.assertFalse(x["authoritative"])
            self.assertRegex(x["notificationId"],r"^[0-9a-f]{64}$")
        serialized=json.dumps(result)
        for p in self.profiles:self.assertNotIn(p,serialized)
        return items

    def by_kind(self,token,kind):return [x for x in self.feed(token) if x["kind"]==kind]

    def request(self,path,token="alice-token",method="GET",body=None,key=None,headers=None,raw_path=False):
        code,result=super().request(path,token,method,body,key,headers,raw_path)
        if code!=200 or not isinstance(result,dict) or not isinstance(body,dict):return code,result
        if path=="/relationships/action" and result.get("matched") is True and result.get("duplicate") is False:
            peer=self.profiles[body["profileId"]]
            for user in (token,peer):
                matches=self.by_kind(user,"MATCHED")
                self.assertEqual(len(matches),1)
                self.match_ids[user]=matches[0]["notificationId"]
            if body.get("consentEpoch",1)==1:
                eid=self.match_ids[token]
                self.assertEqual(super().request("/notifications/open",peer,"POST",{"notificationId":eid})[0],403)
                opened=self.ok("/notifications/open",token,"POST",{"notificationId":eid})
                self.assertEqual((opened["route"],opened["read"],opened["authoritative"]),("matches",True,False))
                self.assertTrue(self.by_kind(token,"MATCHED")[0]["read"])
        if path=="/messenger/exchange" and body.get("operation")=="send" and result.get("status")=="accepted":
            canonical=result["canonical_id"];peer=self.profiles[body["profileId"]]
            already=canonical in self.sent;self.sent.add(canonical)
            notices=self.by_kind(peer,"MESSAGE_AVAILABLE")
            self.assertEqual(len(notices),1)
            self.assertNotIn(canonical,json.dumps(notices))
            if not already:
                self.assertFalse(notices[0]["read"])
        if path=="/safety/action" and body.get("action") in ("UNMATCH","BLOCK"):
            for user in (token,self.profiles[body["profileId"]]):
                self.assertFalse([x for x in self.feed(user) if x["kind"] in ("MATCHED","MESSAGE_AVAILABLE")])
                if user in self.match_ids:
                    self.assertEqual(super().request("/notifications/open",user,"POST",{"notificationId":self.match_ids[user]})[0],403)
        return code,result

    def test_actual_notification_delivery(self):
        super().test_actual_owner_contracts_and_consent()
        self.assertEqual(len(self.sent),2)
        a,b="alice-token","bob-token"
        p,q=next(k for k,v in self.profiles.items() if v==a),next(k for k,v in self.profiles.items() if v==b)
        # Subscription authority and user preferences are both necessary.
        self.assertEqual(self.owner_post("/events/420Notifications",self.control_key,{"operation":"feed","recipient_ref":p})[0],403)
        self.ok("/safety/action",a,"POST",{"profileId":q,"action":"REPORT","details":{"note":"protected report evidence"}})
        notices=self.by_kind(a,"SAFETY_UPDATE");self.assertEqual(len(notices),1)
        self.assertFalse(self.by_kind(b,"SAFETY_UPDATE"))
        self.assertNotIn("protected report evidence",json.dumps(notices))
        with closing(self.database.store()) as db:
            db.notification_enabled=True
            with db.transaction():
                row=db.rows("safety",limit=1)[0]
                case,version=load_case(db,row.key)
                case=advance_case(case,target=ModerationState.TRIAGED,actor_id="local-moderator",role=ModeratorRole.MODERATOR)
                row=persist_case(db,case,expected_version=version)
                case=advance_case(case,target=ModerationState.REVIEWING,actor_id="local-moderator",role=ModeratorRole.MODERATOR)
                row=persist_case(db,case,expected_version=row.version)
                profile,_=load_profile(db,ProfileId(q))
                action=apply_action(case,profile,action=SafetyAction.WARNING,actor_id="local-moderator",role=ModeratorRole.MODERATOR,current_generation=db.marker(q).generation,human_reviewed=True)
                persist_case(db,action.case,expected_version=row.version)
                db.advance(action.subject_marker)
        self.assertEqual(len(self.by_kind(a,"SAFETY_UPDATE")),1)
        self.assertEqual(len(self.by_kind(b,"SAFETY_UPDATE")),1)
        prefs={"matches":True,"messages":True,"account":True,"safety":False}
        self.assertEqual(self.ok("/notifications/preferences",a,"PUT",{"preferences":prefs})["preferences"],prefs)
        self.assertFalse(self.by_kind(a,"SAFETY_UPDATE"))
        prefs["safety"]=True;self.ok("/notifications/preferences",a,"PUT",{"preferences":prefs})
        self.assertFalse(self.by_kind(a,"SAFETY_UPDATE"))
        # A feed recheck itself can change authoritative eligibility and supersede
        # a delivered event; no stale CAS failure or resurrection is permitted.
        self.assertEqual(len(self.by_kind(a,"ELIGIBILITY_UPDATE")),1)
        self.fixture.decisions[p]="INELIGIBLE"
        self.assertFalse(self.by_kind(a,"ELIGIBILITY_UPDATE"))
        self.assertEqual(len(self.by_kind(a,"ELIGIBILITY_UPDATE")),1)
        account=self.by_kind(a,"ACCOUNT_UPDATE")
        if account:
            self.ok("/notifications/open",a,"POST",{"notificationId":account[0]["notificationId"]})
        self.stop_notice_owner()
        self.assertEqual(self.request("/notifications",a)[0],503)
        self.start_notice_owner()
        if account:
            self.assertTrue(self.by_kind(a,"ACCOUNT_UPDATE")[0]["read"])
        self.grant(p,revision=2,revoked=True)
        self.assertEqual(self.feed(a),[])
        self.assertTrue(self.feed(b))
        print("PB-R11 actual canonical Notifications owner TLS, EVM Messenger events, PostgreSQL outbox, deduplication, unread navigation, preferences, account/safety, revocation, recovery and outage PASS")
