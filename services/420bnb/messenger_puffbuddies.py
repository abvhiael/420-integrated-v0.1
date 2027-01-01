"""Application-scoped ingress to the canonical Messenger owner.

Directory enrollment is independently owner-provisioned, never client supplied.
Existing device, commitment, endpoint, block and signature checks stay authoritative.
"""
import base64,hashlib,hmac,json,os,re,time
from pathlib import Path
from urllib.parse import urlparse
from urllib.request import Request,build_opener,ProxyHandler
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from fastapi.responses import JSONResponse
from communication_transport import encode,need,binary,validate,NoRedirect
from communication_binding import binding,unique
from messenger_chain import Chain,addr
from messenger_journal import Journal,digest
from messenger_service import execute,initialize,verify_chain_binding,server_key

DEVICE={"register","rotate","revoke","devices"}
PAIR={"request","accept","close","keys","send","inbox","history","ack"}
def profile(s):return isinstance(s,str) and re.fullmatch(r"pb-[0-9a-f]{48}",s) is not None

def private_json(path):
    p=Path(path)
    need(p.is_absolute() and p.is_file() and not p.is_symlink() and p.stat().st_mode&0o077==0 and p.stat().st_size<=1048576)
    return json.loads(p.read_bytes(),object_pairs_hook=unique)

class PuffBuddiesChain(Chain):
    context_domain="420PuffBuddies/v1"
    storage_domain="puffbuddies-storage/v1"
    def resolve_participants(self,subjects):
        directory=private_json(os.environ["PB_MESSENGER_DIRECTORY"])
        need(set(directory)=={"schema","chain_id","participants"} and directory["schema"]=="puffbuddies-messenger-directory/v1" and directory["chain_id"]==self.config["chain_id"])
        need(isinstance(directory["participants"],dict) and 1<=len(subjects)<=2 and len(set(subjects))==len(subjects))
        out={}
        for s in subjects:
            need(profile(s))
            value=directory["participants"][s]
            need(isinstance(value,dict) and set(value)=={"account","active"} and value["active"] is True)
            out[s]=addr(value["account"])
        need(len(set(out.values()))==len(subjects))
        return out

def authorize(journal,packages,chain,request,proof,approve):
    op,p,scope=request["operation"],request["payload"],request["scope"]
    need(set(scope)=={"actor","peer","context_id"})
    a,b,c=(scope[k] for k in ("actor","peer","context_id"))
    device=c=="device"
    need(profile(a) and profile(b) and ((device and a==b and op in DEVICE) or (isinstance(c,str) and re.fullmatch(r"[0-9a-f]{64}",c) and a!=b and op in PAIR)))
    validate(op,p)
    expiry,salt,sig,proofs=json.loads(binary(proof,64,4096),object_pairs_hook=unique)
    now=int(time.time())
    need(type(expiry) is int and now<expiry<=now+120 and isinstance(salt,str) and re.fullmatch("[0-9a-f]{32}",salt))
    msg=["PuffBuddies Messenger v1",chain.config["chain_id"],request["manifest_sha256"],c,a,b,op,sorted(p.items()),expiry,salt]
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
    config=private_json("/run/secrets/messenger.json")
    local=private_json(os.environ["PB_MESSENGER_OWNER_CONFIG"])
    request=json.loads(raw,object_pairs_hook=unique)
    need(set(request)=={"schema","operation","scope","payload","nonce","manifest_sha256"} and request["schema"]=="puffbuddies-messenger-request/v1" and re.fullmatch("[0-9a-f]{64}",request["nonce"]))
    auth=headers["authorization"];need(auth.startswith("Bearer ") and len(auth)<=8199)
    proof=auth[7:]
    need(hmac.compare_digest(hmac.digest(binary(local["ingress"],32,32),raw+proof.encode(),"sha256").hex(),headers["x-puffbuddies-ingress"]))
    service=binding("messenger");verify_chain_binding(config,service)
    need(service["manifest_sha256"]==request["manifest_sha256"])
    key=Ed25519PrivateKey.from_private_bytes(binary(config["signing_key"],32,32))
    need(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)==binary(service["receipt_key"],32,32))
    need(server_key(config).public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint)==binary(service["device_proof_key"],65,65))
    url=local["source_url"];u=urlparse(url)
    need(u.scheme=="https" and u.hostname and not u.username and not u.password and not u.query and not u.fragment and u.path=="/private/puffbuddies/messenger-source")
    secret=local["source_credential"];need(isinstance(secret,str) and re.fullmatch("[!-~]{32,256}",secret))
    def approve(scope,op):
        req=Request(url,data=encode({"scope":scope,"operation":op}),method="POST",headers={"Content-Type":"application/json","Authorization":"Bearer "+secret})
        with build_opener(ProxyHandler({}),NoRedirect()).open(req,timeout=5) as resp:
            raw=resp.read(4097);need(len(raw)<=4096)
            return json.loads(raw,object_pairs_hook=unique)=={"approved":True}
    packages=Journal(os.environ["MESSENGER_DB"]);journal=Journal(local["journal"])
    need(Path(packages.path).resolve()!=Path(journal.path).resolve())
    initialize(packages);initialize(journal)
    result=authorize(journal,packages,PuffBuddiesChain(config),request,proof,approve)
    now=int(time.time())
    claims=encode(dict(schema="puffbuddies-messenger-receipt/v1",service="420Messenger",key_id=service["key_id"],request_sha256=hashlib.sha256(raw).hexdigest(),nonce=request["nonce"],issued_at=now,expires_at=now+30,result=result))
    return JSONResponse(dict(claims=base64.b64encode(claims).decode(),signature=base64.b64encode(key.sign(claims)).decode()),headers={"Cache-Control":"no-store"})
