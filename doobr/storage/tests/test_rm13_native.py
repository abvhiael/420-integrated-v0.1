"""RM13: actual WSGI native endpoint, signed canonical Identity, device binding and
TLS PostgreSQL replay receipts. Independent ingress/Notifications are controlled
fixtures; no production credentials or hardware attestation claim.
"""
import base64
import hashlib
import io
import json
import time
import unittest
from datetime import timedelta
from unittest.mock import Mock
from cryptography.hazmat.primitives.asymmetric import ec,ed25519
from cryptography.hazmat.primitives import hashes,serialization
from doobr.auth import Denied
from doobr.runtime import Config,Dependencies,make_app
from doobr.mobile_native import MobileNotifications,message,sha,PATH
from doobr.signed_authority import canonical
from doobr.session_lifecycle import MobileIdentity,BoundSessionStore
from doobr.storage.tests import test_rm04_authority as rm04
from doobr.storage.tests.test_rm04_authority import newid,now,TENANT,OTHER
from pathlib import Path

class Native(rm04.DatabaseAuthority):
    def setUp(self):
        super().setUp()
        self.key=ec.generate_private_key(ec.SECP256R1())
        self.spki=self.key.public_key().public_bytes(serialization.Encoding.DER,serialization.PublicFormat.SubjectPublicKeyInfo)
        self.device=newid()
        self.token=self.f.token(device=self.device,changes={"device_key_sha256":sha(self.spki)})
        self.lifecycle.enroll(self.token)
        self.csrf="c"*32
        self.transport=Mock()
        self.transport.authenticate.side_effect=self.ingress
        self.notice_key=ed25519.Ed25519PrivateKey.generate()
        self.notice_path=self.f.root/"mobile-notification-public"
        raw=self.notice_key.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
        self.notice_path.write_bytes(raw)
        self.mode="ok";self.calls=[]
        outer=Mock();outer.request.side_effect=self.provider
        self.notifications=MobileNotifications(transport=outer,key_file=self.notice_path,key_sha256=sha(raw))
        self.deps=Dependencies(connect=self.connect,issuer=self.f.identity,readiness=lambda **_:True,
            private_transport=Mock(),replay_transport=self.transport,replay_identity=MobileIdentity(self.f.identity,self.store),
            session_store=self.store,mobile_notifications=self.notifications)
        self.app=make_app(Config(TENANT,"private"),self.deps)
    def ingress(self,environ):
        if environ.get("HTTP_ORIGIN")!="https://native.example" or environ.get("HTTP_X_CSRF_TOKEN")!=self.csrf:
            raise Denied("fixture ingress denial")
        return dict(tenant_id=TENANT,bearer_token=environ["HTTP_AUTHORIZATION"][7:],device_id=self.device,origin_ok=True,device_ok=True,csrf_ok=True)
    def provider(self,body):
        self.calls.append(body["binding"])
        n=int(time.time())
        p=dict(schema="doobr-native-notification-receipt/v1",challenge=body["challenge"],
          binding_digest=sha(canonical(body["binding"])),status="REGISTERED" if body["binding"]["operation"]=="REGISTER_NOTIFICATION" else "UNREGISTERED",
          attestation_current=self.mode!="unattested",consent_current=self.mode!="no-consent",issued_at=n-1,expires_at=n+30)
        if self.mode=="scope":p["binding_digest"]="0"*64
        raw=canonical(p);key=ed25519.Ed25519PrivateKey.generate() if self.mode=="forged" else self.notice_key
        return {"payload":rm04.enc(raw),"signature":rm04.enc(key.sign(raw))}
    def call(self,body,*,key=None,stamp=None,token=None,nonce=None,**overrides):
        raw=json.dumps(body,separators=(",",":")).encode();stamp=stamp or str(int(time.time()));nonce=nonce or newid();token=token or self.token
        key=key or self.key
        signature=key.sign(message(token,self.csrf,sha(raw),stamp,nonce),ec.ECDSA(hashes.SHA256()))
        env=dict(PATH_INFO=PATH,REQUEST_METHOD="POST",QUERY_STRING="",CONTENT_TYPE="application/json",CONTENT_LENGTH=str(len(raw)),
             HTTP_AUTHORIZATION="Bearer "+token,HTTP_ORIGIN="https://native.example",HTTP_X_CSRF_TOKEN=self.csrf,
             HTTP_X_DOOBR_TIME=stamp,HTTP_X_DOOBR_NONCE=nonce,HTTP_X_DOOBR_KEY=base64.b64encode(self.spki).decode(),
             HTTP_X_DOOBR_SIGNATURE=base64.b64encode(signature).decode(),**{"wsgi.input":io.BytesIO(raw)})
        env.update(overrides);out=[];response=b"".join(self.app(env,lambda s,h:out.append((s,h))))
        self.assertEqual(dict(out[0][1])["Cache-Control"],"no-store")
        return int(out[0][0].split()[0]),json.loads(response)
    def test_native_device_proof_replay_and_revocation(self):
        body={"operation":"REPLAY","commands":[]}
        self.assertEqual(self.call(body)[0],200)
        for overrides in ({"HTTP_X_DOOBR_SIGNATURE":"invalid"},{"HTTP_X_DOOBR_KEY":"invalid"},{"HTTP_X_DOOBR_NONCE":newid()},{"HTTP_X_CSRF_TOKEN":"z"*32}):
            self.assertEqual(self.call(body,**overrides)[0],403)
        self.assertEqual(self.call(body,stamp=str(int(time.time())-90))[0],403)
        self.assertEqual(self.call(body,key=ec.generate_private_key(ec.SECP256R1()))[0],403)
        self.assertEqual(self.call(body,token="forged")[0],403)
        command={"command_id":newid(),"kind":"REFRESH_STATUS","opaque_ref":newid(),"created_at":now().isoformat()}
        data={"operation":"REPLAY","commands":[command]}
        self.assertEqual(self.call(data)[1]["processed"],[{"command_id":command["command_id"],"status":"ACCEPTED"}])
        self.app=make_app(Config(TENANT,"private"),self.deps)
        self.assertEqual(self.call(data)[1]["processed"],[{"command_id":command["command_id"],"status":"DUPLICATE"}])
        for bad in (dict(command,opaque_ref="person@example.invalid"),dict(command,kind="DELIVER"),dict(command,address="private")):
            self.assertEqual(self.call({"operation":"REPLAY","commands":[bad]})[0],403)
        stale=dict(command,command_id=newid(),created_at=(now()-timedelta(minutes=6)).isoformat())
        self.assertEqual(self.call({"operation":"REPLAY","commands":[stale]})[1]["processed"],[])
        self.lifecycle.revoke(self.token,device=True)
        self.assertEqual(self.call(body)[0],403)
    def test_native_provider_receipt_and_denial(self):
        data=dict(operation="REGISTER_NOTIFICATION",platform="ios",provider_token="a"*64,request_id=newid())
        self.assertEqual(self.call(data),(200,{"status":"REGISTERED","regulated_operations_enabled":False}))
        self.assertEqual(self.calls[-1]["device_id"],self.device)
        for mode in ("forged","scope","unattested","no-consent"):
            self.mode=mode
            self.assertNotEqual(self.call(dict(data,request_id=newid()))[0],200)
        self.mode="ok"
        self.assertEqual(self.call(dict(data,operation="UNREGISTER_NOTIFICATION",request_id=newid()))[1]["status"],"UNREGISTERED")
        self.assertEqual(self.call(dict(data,provider_token="private address"))[0],403)
        self.lifecycle.revoke(self.token)
        self.assertEqual(self.call(data)[0],403)

    def test_rm14_same_proof_rejected_after_restart(self):
        from concurrent.futures import ThreadPoolExecutor
        body={"operation":"REPLAY","commands":[]};nonce=newid();stamp=str(int(time.time()))
        # ECDSA may produce distinct signatures for the same message; nonce reuse
        # is prohibited regardless of signature representation or process identity.
        with ThreadPoolExecutor(max_workers=4) as pool:
            results=list(pool.map(lambda _:self.call(body,nonce=nonce,stamp=stamp)[0],range(4)))
        self.assertEqual(sorted(results),[200,403,403,403])
        self.app=make_app(Config(TENANT,"private"),self.deps)
        self.assertEqual(self.call(body,nonce=nonce,stamp=stamp)[0],403)
        self.assertEqual(self.call(body)[0],200)
