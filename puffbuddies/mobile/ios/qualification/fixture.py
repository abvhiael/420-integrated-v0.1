"""iOS simulator HTTPS fixture adapted from the qualified PB-R15 fixture. Never bundled in the app."""
import base64, hashlib, hmac, json, ssl, sys, time, io
from http.server import ThreadingHTTPServer, BaseHTTPRequestHandler
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.kdf.hkdf import HKDF
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
from PIL import Image

A="pb-"+"a"*48
B="pb-"+"b"*48
C="pb-"+"c"*48
TOKEN="7"*64
CHALLENGE="8"*64
ADDRESS="0x"+"1"*40
NOTICE="d"*64
CONTEXT="e"*64
TARGETS={k:"0x"+str(i+2)*40 for i,k in enumerate(("endpoints","conversations","envelopes","receipts"))}
server_key=ec.generate_private_key(ec.SECP256R1())
peer_key=ec.generate_private_key(ec.SECP256R1())
def enc(v):return json.dumps(v,separators=(",",":"),ensure_ascii=True).encode()
def b64(v):return base64.b64encode(v).decode()
def pub(k):return b64(k.public_key().public_bytes(serialization.Encoding.X962,serialization.PublicFormat.UncompressedPoint))
def shared(key,point):return key.exchange(ec.ECDH(),ec.EllipticCurvePublicKey.from_encoded_point(ec.SECP256R1(),base64.b64decode(point)))
def hkdf(secret,salt,info):return HKDF(algorithm=hashes.SHA256(),length=32,salt=salt.encode(),info=info).derive(secret)
def aad(e):return enc(["pb-messenger-v1",enc([CONTEXT,A,B]).decode(),e["device"],e["recipient_device"],e["message_id"],e["sender_revision"],e["recipient_revision"]])
def context(device):return {"scope":{"actor":A,"peer":A if device else B,"context_id":"device" if device else CONTEXT},"consentEpoch":None if device else 2,"chain_id":420,"manifest_sha256":"f"*64,"device_proof_key":pub(server_key),"targets":TARGETS}
def card(pid,name):return {"profileId":pid,"displayName":name,"summary":"Music and gardening","consentEpoch":2,"presentation":{"mode":"BOTH"}}
state={"block_count":0,"post_block_sessions":0,"post_block_match_reads":0,"visibility":None,"signed":False,"eligible":False,"lifecycle":"ELIGIBILITY_PENDING","generation":1,"profile":None,"liked":False,"passed":False,"matched":False,"blocked":False,"read":False,"device":None,"sent":None,"reported":False,"denied":False}
pic=io.BytesIO();Image.new("RGB",(40,40),(80,130,95)).save(pic,"JPEG");photo=b64(pic.getvalue())
def mutate():state["generation"]+=1
class Handler(BaseHTTPRequestHandler):
    def log_message(self,*a):pass
    def do_GET(self):self.handle_request()
    def do_POST(self):self.handle_request()
    def do_PUT(self):self.handle_request()
    def reply(self,d,status=200):
        raw=enc(dict(d,authorityGeneration=state["generation"]))
        self.send_response(status);self.send_header("Content-Type","application/json");self.send_header("Cache-Control","no-store");self.send_header("Content-Length",str(len(raw)));self.end_headers();self.wfile.write(raw)
    def handle_request(self):
        try:
            path=self.path
            if path=="/__fixture/eligible":
                state["eligible"]=True;state["lifecycle"]="PROFILE_INCOMPLETE";mutate();return self.reply({"ok":True})
            if path=="/__fixture/deny":
                state["denied"]=True;return self.reply({"ok":True})
            if path=="/__fixture/before-block":
                assert state["matched"] and not state["blocked"] and state["block_count"]==0
                return self.reply({"ok":True})
            if path=="/__fixture/blocked":
                assert state["blocked"] and not state["matched"] and state["block_count"]==1 and state["post_block_match_reads"]>=1
                return self.reply({"ok":True})
            if path=="/__fixture/resumed":
                assert state["blocked"] and not state["matched"] and state["post_block_sessions"]>=2 and state["post_block_match_reads"]>=2
                return self.reply({"ok":True})
            if path=="/__fixture/hidden":
                assert state["visibility"]=="HIDDEN"
                return self.reply({"ok":True})
            if path=="/__fixture/assert":
                assert state["profile"]["displayName"]=="Test member" and state["profile"]["mediaRefs"] and state["passed"] and state["liked"] and state["sent"] and state["reported"] and state["blocked"] and state["read"] and state["visibility"]=="HIDDEN" and state["block_count"]==1 and state["post_block_sessions"]>=2 and not state["signed"]
                return self.reply({"ok":True})
            assert path.startswith("/api/puffbuddies/v1/")
            path=path.removeprefix("/api/puffbuddies/v1")
            method=self.command
            raw=self.rfile.read(int(self.headers.get("Content-Length","0")))
            d=json.loads(raw) if raw and self.headers.get("Content-Type")=="application/json" else {}
            assert self.headers.get("X-PuffBuddies-Client")=="ios-v1"
            assert not self.headers.get("Cookie")
            if method!="GET":assert self.headers.get("Idempotency-Key")
            if path=="/native-auth/config":return self.reply({"chainId":420,"adultFloor":18,"walletProofRequired":True})
            if path=="/native-auth/challenge":
                assert d=={"address":ADDRESS,"kind":"eoa","chainId":420}
                expiry=int(time.time())+110
                msg=f"420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: https://puffbuddies.420integrated.org\nApplication: puffbuddies\nChain ID: 420\nWallet: {ADDRESS}\nWallet Kind: eoa\nNonce: {CHALLENGE}\nExpires (Unix): {expiry}\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority."
                return self.reply({"challengeId":CHALLENGE,"message":msg,"expiresAt":expiry})
            if path=="/native-auth/complete":
                assert d=={"challengeId":CHALLENGE,"signature":"0x"+"ab"*65}
                state["signed"]=True
                return self.reply({"profileId":A,"token":TOKEN,"expiresAt":int(time.time())+800})
            if not state["signed"] or self.headers.get("Authorization")!="Bearer "+TOKEN:return self.reply({"error":"denied"},401)
            if path in ("/native-auth/sign-out","/native-auth/sign-out-all"):
                state["signed"]=False;return self.reply({"signedOut":True})
            if path=="/session":
                if state["blocked"]:state["post_block_sessions"]+=1
                return self.reply({"profileId":A,"state":state["lifecycle"]})
            if path=="/eligibility":return self.reply({"state":"ELIGIBLE" if state["eligible"] else "UNKNOWN"})
            if path=="/profile":
                if method=="PUT":
                    p=d["profile"];assert "displayName" in p and "intent" in p and "walletAddress" not in p
                    state["profile"]={**(state["profile"] or {}),**p,"profileId":A,"state":state["lifecycle"],"mediaRefs":(state["profile"] or {}).get("mediaRefs",[]),"complete":bool((state["profile"] or {}).get("mediaRefs"))};mutate()
                return self.reply({"profile":state["profile"]})
            if path=="/profile/media":
                p=state["profile"]
                if method=="POST":
                    assert "multipart/form-data; boundary=" in self.headers.get("Content-Type","")
                    assert b'name="media"' in raw and ((b'Content-Type: image/png' in raw and b'\x89PNG' in raw) or (b'Content-Type: image/jpeg' in raw and b'\xff\xd8' in raw))
                    p["mediaRefs"].append("photo-"+str(len(p["mediaRefs"])+1));p["complete"]=True
                    mutate();return self.reply({"mediaRef":p["mediaRefs"][-1]})
                assert set(d["mediaRefs"])<=set(p["mediaRefs"]);p["mediaRefs"]=d["mediaRefs"];mutate();return self.reply({"profile":p})
            if path=="/profile/media/read":
                assert d["profileId"] in (A,B,C) and d["mediaRef"];return self.reply({"mime":"image/jpeg","data":photo})
            if path=="/profile/preview":
                target=d.get("profileId",A)
                return self.reply({"profileId":target,"fields":{"display_name":"Cedar" if target==B else state["profile"]["displayName"],"bio":"Authorized bio","media_refs":["photo-1"]},"indicators":["ADULT_VERIFIED"]})
            if path=="/profile/visibility":
                if "field" not in d:state["visibility"]=d["visibility"]
                mutate();return self.reply({"visibility":d["visibility"],"profile":state["profile"]})
            if path=="/verification":return self.reply({"indicators":["ADULT_VERIFIED"],"controls":[]})
            if path=="/lifecycle":
                state["lifecycle"]={"REACTIVATE":"ACTIVE","DEACTIVATE":"DEACTIVATED","DELETE_REQUEST":"DELETE_REQUESTED"}[d["action"]]
                state["profile"]["state"]=state["lifecycle"];mutate();return self.reply({"state":state["lifecycle"]})
            if path=="/deletion/status":return self.reply({"state":state["lifecycle"]})
            if path=="/discovery/preferences":return self.reply({"availableAreas":["AREA-A"],"preferences":{"intent":"BOTH","coarseArea":"","distanceBand":"LOCAL","discoveryModes":["BOTH"],"cannabis":{}}})
            if path=="/discovery/page":
                assert state["lifecycle"]=="ACTIVE"
                if state["denied"]:state["denied"]=False;return self.reply({"error":"denied"},403)
                return self.reply({"items":[*([card(B,"Cedar")] if not state["liked"] else []),*([card(C,"Juniper")] if not state["passed"] else [])],"nextCursor":None,"status":"EXHAUSTED"})
            if path=="/relationships/action":
                assert d["consentEpoch"]==2
                if d["action"]=="PASS":assert d["profileId"]==C;state["passed"]=True
                else:assert d["action"]=="LIKE" and d["profileId"]==B;state["liked"]=True;state["matched"]=True
                mutate();return self.reply({"matched":d["action"]=="LIKE"})
            if path=="/matches":
                if state["blocked"]:state["post_block_match_reads"]+=1
                return self.reply({"items":[card(B,"Cedar")] if state["matched"] and not state["blocked"] else []})
            if path=="/messenger/entry":
                assert state["matched"] and not state["blocked"] and d=={"profileId":B,"consentEpoch":2}
                return self.reply({"allowed":True,"context":context(False)})
            if path=="/messenger/context":
                if d:assert state["matched"] and not state["blocked"] and d=={"profileId":B,"consentEpoch":2}
                return self.reply(context(not d))
            if path=="/messenger/exchange":
                op,payload=d["operation"],d["payload"];device="profileId" not in d
                ctx=context(device);expiry,salt,sig,proofs=json.loads(base64.b64decode(d["walletProof"]))
                assert int(time.time())<expiry<=int(time.time())+121 and sig=="0x"+"ab"*65
                msg=enc(["PuffBuddies Messenger v1",420,"f"*64,ctx["scope"]["context_id"],A,ctx["scope"]["peer"],op,[[k,payload[k]] for k in sorted(payload)],expiry,salt])
                key=payload["public_key"] if op=="register" else state["device"]["public_key"]
                expected=hmac.digest(hkdf(shared(server_key,key),"420Messenger/BnB/device/v1",b"proof"),msg,"sha256")
                assert proofs==[b64(expected)]
                if op=="register":state["device"]=payload
                if op=="keys":return self.reply({"status":"accepted","devices":[{"device":"peer-device","revision":1,"public_key":pub(peer_key)}]})
                if op=="send":
                    assert "Hello Cedar" not in raw.decode()
                    key=hkdf(shared(peer_key,state["device"]["public_key"]),"420Messenger/PuffBuddies/v1",aad(payload))
                    plaintext=AESGCM(key).decrypt(base64.b64decode(payload["iv"]),base64.b64decode(payload["ciphertext"]),aad(payload))
                    assert plaintext==b"Hello Cedar"
                    state["sent"]={**payload,"recipient_public_key":pub(peer_key)}
                if op=="history":return self.reply({"status":"accepted","messages":[state["sent"]]})
                if op=="inbox":return self.reply({"status":"accepted","messages":[]})
                return self.reply({"status":"accepted"})
            if path=="/notifications":return self.reply({"items":[{"notificationId":NOTICE,"kind":"MATCHED","label":"You have a new match","read":state["read"],"authoritative":False}],"unread":0 if state["read"] else 1})
            if path=="/notifications/open":
                assert d["notificationId"]==NOTICE;state["read"]=True;return self.reply({"authoritative":False,"read":True,"route":"matches"})
            if path=="/notifications/preferences":return self.reply({"preferences":d.get("preferences",{"matches":True,"messages":True,"account":True,"safety":True})})
            if path=="/safety/action":
                assert d["profileId"]==B
                if d["action"]=="REPORT":assert d["details"]["note"]=="Fixture report";state["reported"]=True
                elif d["action"]=="BLOCK":state["blocked"]=True;state["matched"]=False;state["block_count"]+=1;mutate()
                else:raise AssertionError("unexpected safety operation")
                return self.reply({"message":"Accepted"})
            if path=="/premium/entitlements":return self.reply({"features":[],"offers":[{"tier":"FREE","usdCents":0,"nativeUnits":"0","features":[]},{"tier":"PLUS","usdCents":399,"nativeUnits":"3990000000000000000","features":["ADVANCED_FILTERS"]},{"tier":"PREMIUM","usdCents":599,"nativeUnits":"5990000000000000000","features":["INCOGNITO"]}],"checkoutAvailable":False})
            raise AssertionError("unexpected route "+path)
        except Exception as e:
            print("PB_R16_FIXTURE_FAILURE",self.path,type(e).__name__,str(e),flush=True)
            self.reply({"error":"fixture_failure"},500)

if __name__=="__main__":
    server=ThreadingHTTPServer(("127.0.0.1",18766),Handler)
    ssl_context=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);ssl_context.load_cert_chain(sys.argv[1],sys.argv[2])
    server.socket=ssl_context.wrap_socket(server.socket,server_side=True)
    print("PB_R16_FIXTURE_READY",flush=True);server.serve_forever()
