"""Application-scoped ingress for the existing canonical Messenger owner."""
import base64, hashlib, hmac, json, os, re, time
from pathlib import Path
from uuid import UUID
from urllib.parse import urlparse
from urllib.request import Request, build_opener, ProxyHandler
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from fastapi.responses import JSONResponse
from communication_transport import encode, need, binary, validate, NoRedirect
from communication_binding import binding, unique
from messenger_chain import Chain, addr
from messenger_journal import Journal, digest
from messenger_service import execute, initialize, verify_chain_binding, server_key

DEVICE={"register","rotate","revoke","devices"}
PAIR={"request","accept","close","keys","send","inbox","history","ack"}
def uuid(s):
    try: return str(UUID(s))==s and UUID(s).version==4
    except (ValueError,TypeError,AttributeError): return False

class ShutterBudChain(Chain):
    context_domain="420ShutterBud/v1"
    storage_domain="shutterbud-storage/v1"
    def resolve_participants(self, subjects):
        subjects=tuple(subjects)
        need(1<=len(subjects)<=2 and len(set(subjects))==len(subjects) and all(uuid(s) for s in subjects))
        url=os.environ["SB_MESSENGER_DIRECTORY_URL"];u=urlparse(url)
        need(u.scheme=="https" and u.hostname and not u.username and not u.password and not u.query and not u.fragment and u.path=="/v1/services/shutterbud-messenger-directory")
        credential=os.environ["SB_MESSENGER_DIRECTORY_CREDENTIAL"]
        need(re.fullmatch("[A-Za-z0-9_-]{43}",credential) is not None)
        request=Request(url,data=encode({"Subjects":list(subjects),"ChainID":self.config["chain_id"]}),method="POST",headers={"Content-Type":"application/json","Authorization":"Bearer "+credential})
        with build_opener(ProxyHandler({}),NoRedirect()).open(request,timeout=5) as response:
            raw=response.read(8193)
            need(len(raw)<=8192)
            result=json.loads(raw,object_pairs_hook=unique)
        need(set(result)=={"schema","chainId","participants"} and result["schema"]=="shutterbud-messenger-directory/v1" and result["chainId"]==self.config["chain_id"])
        need(isinstance(result["participants"],dict) and set(result["participants"])==set(subjects))
        out={s:addr(result["participants"][s]) for s in subjects}
        need(len(set(out.values()))==len(subjects))
        return out

def authorize(journal, packages, chain, request, proof, approve):
    op,p,scope=request["operation"],request["payload"],request["scope"]
    need(set(scope)=={"actor","peer","context_id"})
    a,b,c=(scope[k] for k in ("actor","peer","context_id"))
    device=c=="device"
    need(uuid(a) and uuid(b) and ((device and a==b and op in DEVICE) or (uuid(c) and a!=b and op in PAIR)))
    validate(op,p)
    expiry,salt,sig,proofs=json.loads(binary(proof,64,4096),object_pairs_hook=unique)
    now=int(time.time())
    need(type(expiry) is int and now<expiry<=now+120 and isinstance(salt,str) and re.fullmatch("[0-9a-f]{32}",salt))
    msg=["ShutterBud Messenger v1",chain.config["chain_id"],request["manifest_sha256"],c,a,b,op,sorted(p.items()),expiry,salt]
    principal=chain.signer(encode(msg),sig)
    need(approve(scope,op))
    with packages.tx() as db:
        db.execute("DELETE FROM used_proof WHERE expiry<=?",(now,))
        db.execute("INSERT INTO used_proof VALUES(?,?)",(digest(msg),expiry))
    need(int(time.time())<expiry)
    result=execute(journal,chain,scope,op,p,principal,proofs,encode(msg),package_journal=packages,device_only=device,notices=False)
    if op in {"request","accept","close"} and result["status"]=="accepted":
        accounts=chain.resolve_participants((a,b))
        context="0x"+digest([chain.context_domain,c])
        cid,=chain.read("conversations","canonicalId(address,address,bytes32)",accounts[a],accounts[b],context)
        state=chain.read("conversations","conversation(bytes32)",cid)
        need(state==chain.read("conversations","conversation(bytes32)",cid,at="latest") and state[5]==1 and state[3]==int(context,16))
        result["conversation_state"]={1:"requested",2:"active",3:"closed"}[state[4]]
    need(approve(scope,op))
    return result

def receive(headers,raw):
    config=json.loads(Path("/run/secrets/messenger.json").read_bytes(),object_pairs_hook=unique)
    path=Path(os.environ["SB_MESSENGER_OWNER_CONFIG"])
    need(path.is_file() and not path.is_symlink() and path.stat().st_mode&0o077==0 and path.stat().st_size<=65536)
    local=json.loads(path.read_bytes(),object_pairs_hook=unique)
    request=json.loads(raw,object_pairs_hook=unique)
    need(set(request)=={"schema","operation","scope","payload","nonce","manifest_sha256"} and request["schema"]=="shutterbud-messenger-request/v1" and re.fullmatch("[0-9a-f]{64}",request["nonce"]))
    auth=headers["authorization"]
    need(auth.startswith("Bearer ") and len(auth)<=8199)
    proof=auth[7:]
    need(hmac.compare_digest(hmac.digest(binary(local["ingress"],32,32),raw+proof.encode(),"sha256").hex(),headers["x-shutterbud-ingress"]))
    service=binding("messenger")
    verify_chain_binding(config,service)
    need(service["manifest_sha256"]==request["manifest_sha256"])
    key=Ed25519PrivateKey.from_private_bytes(binary(config["signing_key"],32,32))
    need(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)==binary(service["receipt_key"],32,32))
    need(server_key(config).public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint)==binary(service["device_proof_key"],65,65))
    url=local["source_url"]; u=urlparse(url)
    need(u.scheme=="https" and u.hostname and not u.username and not u.password and not u.query and not u.fragment and u.path=="/api/v1/internal/messenger-source")
    secret=local["source_credential"];need(isinstance(secret,str) and 32<=len(secret)<=4096 and re.fullmatch("[!-~]+",secret))
    def approve(scope,op):
        req=Request(url,data=encode({"scope":scope,"operation":op}),method="POST",headers={"Content-Type":"application/json","Authorization":"Bearer "+secret})
        with build_opener(ProxyHandler({}),NoRedirect()).open(req,timeout=5) as resp:
            return json.loads(resp.read(4096),object_pairs_hook=unique)=={"approved":True}
    packages=Journal(os.environ["MESSENGER_DB"])
    journal=Journal(local["journal"])
    need(Path(packages.path).resolve()!=Path(journal.path).resolve())
    initialize(packages);initialize(journal)
    result=authorize(journal,packages,ShutterBudChain(config),request,proof,approve)
    now=int(time.time())
    claims=encode(dict(schema="shutterbud-messenger-receipt/v1",service="420Messenger",key_id=service["key_id"],request_sha256=hashlib.sha256(raw).hexdigest(),nonce=request["nonce"],issued_at=now,expires_at=now+30,result=result))
    return JSONResponse(dict(claims=base64.b64encode(claims).decode(),signature=base64.b64encode(key.sign(claims)).decode()),headers={"Cache-Control":"no-store"})
