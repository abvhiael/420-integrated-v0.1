"""PB-R10 local actual Messenger owner, contracts, TLS and PostgreSQL journey.

Uses the retained canonical EVM setup (import only, not the BnB suite).
Wallet/Identity session fixtures are the existing PB-R05 owner harness.
Approved directory enrollment and release pins are local fixture provisioning.
"""
import base64
import hashlib
import hmac
import json
import os
import secrets
import socket
import sys
import threading
import time
import unittest
from pathlib import Path
from unittest.mock import patch
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat,PrivateFormat,NoEncryption
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
from cryptography.hazmat.primitives.kdf.hkdf import HKDF
from cryptography.hazmat.primitives import hashes
from puffbuddies.integrations.messenger_bridge import MessengerBridge,encode,SOURCE
from puffbuddies.tests.test_pb_r05_postgres import PostgreSQLBackendTests
from puffbuddies.api.hardening import DependencyUnavailable

def b64(raw):return base64.b64encode(raw).decode()
def pub(key):return b64(key.public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint))
def secret_json(path,data):
    path.write_bytes(encode(data));path.chmod(0o600);return str(path)

class BridgeTests(unittest.TestCase):
    def test_receipt_binding_and_context_separation(self):
        key=Ed25519PrivateKey.generate()
        cfg={"origin":"https://messenger.example","manifest_sha256":"a"*64,"key_id":"test",
             "receipt_key":b64(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)),
             "device_proof_key":pub(ec.generate_private_key(ec.SECP256R1())),
             "targets":{k:"0x"+str(i)*40 for i,k in enumerate(("endpoints","conversations","envelopes","receipts"),1)}}
        bridge=MessengerBridge(cfg,b64(b"i"*32),"source-key-"*4,b64(b"c"*32),420,lambda:100)
        a,b="pb-"+"a"*48,"pb-"+"b"*48
        scope=bridge.scope(a,b,1)
        self.assertEqual(scope["context_id"],bridge.scope(b,a,1)["context_id"])
        self.assertNotEqual(scope["context_id"],bridge.scope(a,b,2)["context_id"])
        def signed(raw,proof):
            r=json.loads(raw)
            claims=encode({"schema":"puffbuddies-messenger-receipt/v1","service":"420Messenger","key_id":"test",
              "request_sha256":hashlib.sha256(raw).hexdigest(),"nonce":r["nonce"],"issued_at":99,"expires_at":110,
              "result":{"status":"accepted","messages":[]}})
            return {"claims":b64(claims),"signature":b64(key.sign(claims))}
        bridge._call=signed
        self.assertEqual(bridge.exchange(scope,"inbox",{"device":"device-1"},"A"*64)["messages"],[])
        def bad(raw,proof):
            row=signed(raw,proof);row["signature"]=b64(b"x"*64);return row
        bridge._call=bad
        with self.assertRaises(DependencyUnavailable):bridge.exchange(scope,"inbox",{"device":"device-1"},"A"*64)

class MessengerJourney(PostgreSQLBackendTests):
    def test_actual_owner_contracts_and_consent(self):
        import uvicorn
        import messenger_puffbuddies as owner
        from messenger_service import app,device_mac
        from eth_account import Account
        from eth_account.messages import encode_defunct
        # r15_evm runs only deployment/setup when imported without browser flags.
        original=sys.argv
        try:
            sys.argv=["r15_evm",os.environ["PB_MESSENGER_TEST_BIN"]]
            import r15_evm as t
        finally:sys.argv=original
        t.config["chain_id"]=420
        with patch.object(sys,"argv",["r15_evm",os.environ["PB_MESSENGER_TEST_BIN"]]):
            t.deploy("factory","SmartAccountFactory420",t.admin,t.contracts["capabilities"])
        factory=t.contracts["factory"]
        t.contracts.pop("factory")
        wallets={}
        for role,controller in (("alice",t.guest),("bob",t.host)):
            t.send(t.admin,{"to":factory,"data":t.hexhash(b"createAccount(address,address,bytes32)")[:10]+"".join(map(t.word,(controller,t.admin,1)))})
            account,=t.Local(t.config).read(factory,"getAddress(address,address,bytes32)",controller,t.admin,1)
            wallets[role]="0x"+t.word(account)[-40:]
            # Same funded canonical smart-account fixture as the retained browser journey.
            t.send(t.admin,{"to":wallets[role],"value":10**18})
        t.config["factory"]={"address":factory,"entry_point":t.admin,"height":0,
            "sha256":hashlib.sha256(bytes.fromhex(t.evm.get_code(factory)[2:])).hexdigest()}
        class LocalPB(owner.PuffBuddiesChain):
            rpc=t.Local.rpc
        signing=Ed25519PrivateKey.generate()
        receipt_key=b64(signing.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw))
        approval=Ed25519PrivateKey.generate()
        ingress=secrets.token_bytes(32);source_key=secrets.token_hex(32);context_key=secrets.token_bytes(32)
        checkpoint=dict(**t.config["checkpoint"],finality="finalized")
        services={name:{"identity":label,"origin":"https://messenger.example","api_version":1,"key_id":"pb-local","revoked":False}
            for name,label in (("messenger","420Messenger"),("notifications","420Notifications"),("mail","420Mail"))}
        services["messenger"].update(receipt_key=receipt_key,device_proof_key=t.public_server,factory=t.config["factory"])
        manifest=encode({"schema":"bnb-communication/v1","environment":"test","chain_id":420,
           "genesis_hash":t.config["genesis_hash"],"checkpoint":checkpoint,"expires_at":int(time.time())+3600,
           "registry_revision":1,"services":services})
        manifest_hash=hashlib.sha256(manifest).hexdigest()
        t.config.update(manifest_sha256=manifest_hash,signing_key=b64(signing.private_bytes(Encoding.Raw,PrivateFormat.Raw,NoEncryption())))
        owner_config=secret_json(self.directory/"messenger-owner.json",t.config)
        directory=Path(self.directory/"messenger-directory.json")
        local=secret_json(self.directory/"messenger-local.json",{"ingress":b64(ingress),
           "source_url":"https://"+self.host+SOURCE,"source_credential":source_key,"journal":str(self.directory/"messenger-pb.db")})
        env={"BNB_ENV":"test","BNB_COMMUNICATION_MANIFEST":b64(manifest),
             "BNB_COMMUNICATION_SIGNATURE":b64(approval.sign(manifest)),
             "BNB_COMMUNICATION_APPROVAL_KEY":b64(approval.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)),
             "BNB_COMMUNICATION_CHAIN_ID":"420","BNB_COMMUNICATION_GENESIS_HASH":t.config["genesis_hash"],
             "BNB_COMMUNICATION_CHECKPOINT":json.dumps(checkpoint),
             "PB_MESSENGER_OWNER_CONFIG":local,"PB_MESSENGER_DIRECTORY":str(directory),
             "MESSENGER_DB":str(t.path),"SSL_CERT_FILE":self.cert}
        original_read=owner.private_json
        def mounted(path):return original_read(owner_config if path=="/run/secrets/messenger.json" else path)
        self.addCleanup(patch.stopall)
        patch.dict(os.environ,env).start()
        patch.object(owner,"private_json",mounted).start()
        patch.object(owner,"PuffBuddiesChain",LocalPB).start()
        real_receive=owner.receive
        def diagnostic_receive(headers,raw):
            try:return real_receive(headers,raw)
            except Exception as exc:
                import traceback
                print("Local owner diagnostic:",type(exc).__name__,[(Path(f.filename).name,f.name,f.lineno) for f in traceback.extract_tb(exc.__traceback__)[-5:]],flush=True)
                raise
        patch.object(owner,"receive",diagnostic_receive).start()
        sock=socket.socket();sock.bind(("127.0.0.1",0));sock.listen()
        origin="https://127.0.0.1:"+str(sock.getsockname()[1])
        server=uvicorn.Server(uvicorn.Config(app,ssl_certfile=self.cert,ssl_keyfile=self.key,log_level="warning",access_log=False))
        thread=threading.Thread(target=server.run,kwargs={"sockets":[sock]},daemon=True);thread.start()
        def stop_owner():
            server.should_exit=True;thread.join(15)
        self.addCleanup(stop_owner)
        for i in range(100):
            if server.started:break
            time.sleep(.05)
        self.assertTrue(server.started)
        self.config_data["messenger"]={"origin":origin,"manifest_sha256":manifest_hash,"key_id":"pb-local",
             "receipt_key":receipt_key,"device_proof_key":t.public_server,
             "targets":{k:t.contracts[k] for k in ("endpoints","conversations","envelopes","receipts")}}
        self.config_path.write_text(json.dumps(self.config_data))
        self.env.update(PB_MESSENGER_INGRESS=b64(ingress),PB_MESSENGER_SOURCE_KEY=source_key,PB_MESSENGER_CONTEXT_KEY=b64(context_key))
        self.start_process()
        a,b="alice-token","bob-token"
        p,_=self.onboard(a,"Alice");q,_=self.onboard(b,"Bob")
        secret_json(directory,{"schema":"puffbuddies-messenger-directory/v1","chain_id":420,
            "participants":{p:{"account":wallets["alice"],"active":True},q:{"account":wallets["bob"],"active":True}}})
        self.assertEqual(self.request("/messenger/entry",a,"POST",{"profileId":q,"consentEpoch":1})[0],403)
        self.ok("/relationships/action",a,"POST",{"profileId":q,"action":"LIKE","consentEpoch":1})
        self.assertTrue(self.ok("/relationships/action",b,"POST",{"profileId":p,"action":"LIKE","consentEpoch":1})["matched"])
        contexts={a:self.ok("/messenger/entry",a,"POST",{"profileId":q,"consentEpoch":1})["context"],
                  b:self.ok("/messenger/entry",b,"POST",{"profileId":p,"consentEpoch":1})["context"]}
        self.assertEqual(contexts[a]["scope"]["context_id"],contexts[b]["scope"]["context_id"])
        devices={a:("pb-device-alice",ec.generate_private_key(ec.SECP256R1())),b:("pb-device-bob",ec.generate_private_key(ec.SECP256R1()))}
        controllers={a:t.guest,b:t.host}
        def operation(token,op,payload,*,device=False,context=None,expected=200):
            ctx=self.ok("/messenger/context",token,"POST",{}) if device else context or contexts[token]
            scope=ctx["scope"]
            args={} if device else {"profileId":scope["peer"],"consentEpoch":ctx["consentEpoch"]}
            for attempt in range(2):
                expiry=int(time.time())+110;salt=secrets.token_hex(16)
                message=encode(["PuffBuddies Messenger v1",420,manifest_hash,scope["context_id"],scope["actor"],scope["peer"],op,sorted(payload.items()),expiry,salt])
                who=controllers[token];key=t.evm.backend.account_keys[[t.admin,t.guest,t.host,t.delegate].index(who)]
                signature=Account.sign_message(encode_defunct(primitive=message),key.to_bytes()).signature
                proofs=[] if op=="revoke" else [device_mac(devices[token][1],t.public_server,message)]
                proof=b64(encode([expiry,salt,"0x"+signature.hex(),proofs]))
                body=dict(args,operation=op,payload=payload,walletProof=proof)
                status,result=self.request("/messenger/exchange",token,"POST",body)
                self.assertEqual(status,expected,(op,status,result))
                if expected!=200:return result
                if result["status"]=="accepted":return result
                self.assertEqual(attempt,0)
                tx=result["transaction"]
                inner=tx["data"][2:]
                call="0xb61d27f6"+t.word(tx["to"])+t.word(0)+t.word(96)+t.word(len(inner)//2)+inner.ljust((len(inner)+63)//64*64,"0")
                t.send(who,{"to":result["executor"],"data":call})
            self.fail("canonical operation not confirmed")
        for token,(name,key) in devices.items():
            operation(token,"register",{"device":name,"public_key":pub(key),"revision":1},device=True)
        da,db=devices[a][0],devices[b][0]
        self.assertEqual(operation(a,"request",{"device":da})["conversation_state"],"requested")
        self.assertEqual(operation(b,"accept",{"device":db})["conversation_state"],"active")
        self.assertEqual(operation(a,"keys",{"device":da})["devices"][0]["device"],db)
        def envelope(sender,receiver,message_id,body):
            sid,sk=devices[sender];rid,rk=devices[receiver]
            fields={"device":sid,"recipient_device":rid,"message_id":message_id,"sender_revision":1,"recipient_revision":1}
            scope=contexts[sender]["scope"]
            pair_scope=json.dumps([scope["context_id"],*sorted((scope["actor"],scope["peer"]))],separators=(",",":"))
            aad=json.dumps(["pb-messenger-v1",pair_scope,sid,rid,message_id,1,1],separators=(",",":")).encode()
            shared=sk.exchange(ec.ECDH(),rk.public_key())
            secret=HKDF(algorithm=hashes.SHA256(),length=32,salt=b"420Messenger/PuffBuddies/v1",info=aad).derive(shared)
            iv=secrets.token_bytes(12)
            return dict(fields,iv=b64(iv),ciphertext=b64(AESGCM(secret).encrypt(iv,body,aad))),secret,aad
        data,key,aad=envelope(a,b,"pb-message-1",b"private message")
        sent=operation(a,"send",data);self.assertTrue(sent["canonical_id"])
        self.assertEqual(operation(a,"send",data)["canonical_id"],sent["canonical_id"])
        # Bob reconnects later; canonical owner retains the encrypted envelope.
        self.stop_process();self.start_process()
        incoming=operation(b,"inbox",{"device":db})["messages"][0]
        self.assertEqual(AESGCM(key).decrypt(base64.b64decode(incoming["iv"]),base64.b64decode(incoming["ciphertext"]),aad),b"private message")
        operation(b,"ack",{"device":db,"message_id":data["message_id"],"read":True})
        self.assertTrue(operation(a,"history",{"device":da})["messages"][0]["read_at"])
        attachment=b"puffbuddies:attachment:v1:"+json.dumps({"name":"note.txt","data":b64(b"private attachment")},separators=(",",":")).encode()
        data2,key2,aad2=envelope(b,a,"pb-attachment-2",attachment)
        operation(b,"send",data2)
        row=operation(a,"inbox",{"device":da})["messages"][0]
        self.assertEqual(AESGCM(key2).decrypt(base64.b64decode(row["iv"]),base64.b64decode(row["ciphertext"]),aad2),attachment)
        status,_=self.request(SOURCE,None,"POST",{"scope":contexts[a]["scope"],"operation":"inbox"},raw_path=True)
        self.assertEqual(status,403)
        self.ok("/safety/action",a,"POST",{"profileId":q,"action":"UNMATCH","consentEpoch":1})
        operation(a,"inbox",{"device":da},expected=403)
        code,body=self.request(SOURCE,source_key,"POST",{"scope":contexts[a]["scope"],"operation":"send"},raw_path=True)
        self.assertEqual((code,body),(200,{"approved":False}))
        self.ok("/relationships/action",a,"POST",{"profileId":q,"action":"LIKE","consentEpoch":2})
        self.ok("/relationships/action",b,"POST",{"profileId":p,"action":"LIKE","consentEpoch":2})
        newer=self.ok("/messenger/context",a,"POST",{"profileId":q,"consentEpoch":2})
        self.assertNotEqual(newer["scope"]["context_id"],contexts[a]["scope"]["context_id"])
        self.ok("/safety/action",b,"POST",{"profileId":p,"action":"BLOCK"})
        code,body=self.request(SOURCE,source_key,"POST",{"scope":newer["scope"],"operation":"send"},raw_path=True)
        self.assertEqual((code,body),(200,{"approved":False}))
        self.assertEqual(self.request("/messenger/context",a,"POST",{"profileId":q,"consentEpoch":2})[0],403)
        stop_owner()
        operation(a,"devices",{"device":da},device=True,expected=503)
        print("PB-R10 actual Messenger owner TLS, real canonical EVM contracts, PostgreSQL, encrypted two-account delivery, attachment, recovery, consent revocation and outage PASS")
