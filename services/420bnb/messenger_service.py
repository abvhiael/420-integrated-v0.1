"""Private Messenger ingress. Run with uvicorn messenger_service:app behind TLS."""
import base64
import hashlib
import hmac
import json
import os
import time
from pathlib import Path
from fastapi import FastAPI, Request, HTTPException
from fastapi.responses import JSONResponse
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from communication_binding import binding, unique
from communication_transport import encode, need, validate, binary
from messenger_chain import Chain, addr
from messenger_journal import Journal, digest, erase_envelope, RETENTION_SECONDS

app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None)

from fastapi.exceptions import RequestValidationError

@app.exception_handler(RequestValidationError)
async def private_validation_error(request, exc):
    # FastAPI's default error serialization includes the rejected input.
    return JSONResponse({"detail":"INVALID_PRIVATE_REQUEST"},status_code=422,
                        headers={"Cache-Control":"no-store"})

@app.middleware("http")
async def private_response_boundary(request, call_next):
    try:
        response = await call_next(request)
    except Exception:
        # Never let an exception containing a private request reach ASGI logs.
        response = JSONResponse({"detail":"PRIVATE_SERVICE_UNAVAILABLE"},status_code=503)
    response.headers["Cache-Control"]="no-store"
    return response

ACTIONS = dict(register="MANAGE_ENDPOINT",rotate="MANAGE_ENDPOINT",revoke="MANAGE_ENDPOINT",
               devices="MANAGE_ENDPOINT",block="SET_BLOCK",send="SEND_MESSAGE",ack="ACK_MESSAGE",
               keys="SEND_MESSAGE",inbox="ACK_MESSAGE",history="SEND_MESSAGE",
               request="MANAGE_CONVERSATION",accept="MANAGE_CONVERSATION",close="MANAGE_CONVERSATION")
OWNER_ONLY = {"preferences","report","delete"}


def initialize(journal):
    with journal.tx() as db:
        db.executescript("""
        CREATE TABLE IF NOT EXISTS package(account TEXT, hash TEXT, body BLOB NOT NULL,
            PRIMARY KEY(account,hash));
        CREATE TABLE IF NOT EXISTS used_proof(id TEXT PRIMARY KEY, expiry INTEGER NOT NULL);
        CREATE TABLE IF NOT EXISTS preference(subject TEXT PRIMARY KEY, notifications INTEGER, mail INTEGER);
        CREATE TABLE IF NOT EXISTS abuse(id TEXT PRIMARY KEY, reporter TEXT, canonical_id TEXT, reason TEXT,
            created INTEGER, state TEXT DEFAULT 'open');
        """)


def package(journal, chain, account):
    endpoint = chain.read("endpoints","endpoint(address)",account)
    need(endpoint == chain.read("endpoints","endpoint(address)",account,at="latest"))
    key, transport, revision, active = endpoint
    if not revision:
        need(endpoint == [0,0,0,0])
        return {}, 0
    need(active == 1 and transport == int(chain.config["transport_hash"],16))
    with journal.tx() as db:
        row = db.execute("SELECT body FROM package WHERE account=? AND hash=?",
                         (account,f"{key:064x}")).fetchone()
    need(row and hashlib.sha256(row[0]).hexdigest() == f"{key:064x}")
    content = json.loads(row[0])
    need(content["revision"] == revision and content["account"] == account)
    return content["devices"], revision


def update_package(journal, chain, account, op, p, devices, revision):
    device = p["device"]
    old = devices.get(device)
    if op == "revoke":
        need(old)
        if old["revoked"]:
            return None
        old["revoked"] = True
    else:
        if old:
            need(not old["revoked"])
            if p["revision"] == len(old["keys"]):
                need(p["public_key"] == old["keys"][-1])
                return None
            need(op == "rotate" and p["revision"] == len(old["keys"])+1
                 and p["public_key"] not in old["keys"])
            old["keys"].append(p["public_key"])
        else:
            need(op == "register" and p["revision"] == 1 and len(devices)<100)
            devices[device] = {"keys":[p["public_key"]],"revoked":False}
    content = dict(account=account,revision=revision+1,devices=devices)
    with journal.tx() as db:
        db.execute("INSERT OR IGNORE INTO package VALUES(?,?,?)",(account,digest(content),encode(content)))
    return chain.transaction("endpoints","setEndpointAtRevision(address,bytes32,bytes32,uint64)",account,
                             "0x"+digest(content),chain.config["transport_hash"],revision)


def device_mac(private, public, message):
    from cryptography.hazmat.primitives import hashes
    from cryptography.hazmat.primitives.asymmetric import ec
    from cryptography.hazmat.primitives.kdf.hkdf import HKDF
    remote=ec.EllipticCurvePublicKey.from_encoded_point(ec.SECP256R1(),binary(public,65,65))
    secret=private.exchange(ec.ECDH(),remote)
    key=HKDF(algorithm=hashes.SHA256(),length=32,salt=b"420Messenger/BnB/device/v1",info=b"proof").derive(secret)
    return base64.b64encode(hmac.digest(key,message,"sha256")).decode()


def server_key(config):
    from cryptography.hazmat.primitives.asymmetric import ec
    return ec.derive_private_key(int.from_bytes(binary(config["device_secret"],32,32),"big"),ec.SECP256R1())


def execute(journal, chain, scope, op, p, principal, proofs, message, delegate=None, *, package_journal=None, device_only=False, notices=True):
    actor, peer, context = (scope[k] for k in ("actor","peer","context_id"))
    packages = package_journal if package_journal is not None else journal
    if device_only:
        need(actor==peer and delegate is None and op in ('register','rotate','revoke','devices'))
    subjects = (actor,) if device_only else ((actor, peer) if delegate is None else (actor, peer, delegate))
    accounts = chain.resolve_participants(subjects)
    a, b = addr(accounts[actor]), addr(accounts[peer])
    need(device_only or a != b)
    principal=chain.controller(principal,a,accounts[delegate] if delegate is not None else a)
    if op in OWNER_ONLY:
        need(principal == a)
    else:
        chain.authorize(principal,a,ACTIONS[op])
    def done(**values):
        return dict(status="accepted",**values)
    def pending(tx):
        return dict(status="wallet_transaction",transaction=tx,executor=principal)
    own, revision = package(packages,chain,a)
    device = p["device"]
    need(type(proofs) is list)
    if op=="revoke":
        need(principal==a and not proofs)
    else:
        private=server_key(chain.config)
        if op in ("register","rotate"):
            need(len(proofs)==(2 if op=="rotate" else 1))
            need(hmac.compare_digest(device_mac(private,p["public_key"],message),proofs[-1]))
        if op!="register":
            need(device in own and not own[device]["revoked"])
            keys=own[device]["keys"]
            index=-1
            if op=="rotate" and len(keys)==p["revision"]:
                need(len(keys)>=2 and keys[-1]==p["public_key"])
                index=-2
            need(len(proofs)==(2 if op=="rotate" else 1))
            need(hmac.compare_digest(device_mac(private,keys[index],message),proofs[0]))
    if op in ("register","rotate","revoke"):
        tx = update_package(packages,chain,a,op,p,own,revision)
        return pending(tx) if tx else done()
    need(device in own and not own[device]["revoked"])
    if op == "devices":
        return done(devices=[dict(device=k,revision=len(v["keys"]),revoked=v["revoked"]) for k,v in own.items()])
    if op == "preferences":
        with journal.tx() as db:
            db.execute("INSERT OR REPLACE INTO preference VALUES(?,?,?)",(actor,p["notifications"],p["mail"]))
        return done()
    if op == "block":
        if all(chain.read("blocks","blocked(address,address)",a,b,at=at)==[int(p["blocked"])] for at in (chain.pin,"latest")):
            return done()
        return pending(chain.transaction("blocks","setBlocked(address,address,bool)",a,b,int(p["blocked"])))
    context_hash = "0x"+digest([getattr(chain,"context_domain","420BnB/v1"),context])
    cid, = chain.read("conversations","canonicalId(address,address,bytes32)",a,b,context_hash)
    if op in ("report","delete"):
        with journal.tx() as db:
            row = db.execute("""SELECT canonical_id FROM envelope WHERE context=? AND actor=? AND peer=?
                AND client_id=? AND canonical_id IS NOT NULL""",(context,peer,actor,p["message_id"])).fetchone()
            need(row)
            if op=="report":
                case = digest([actor,row[0],p["reason"]])
                db.execute("INSERT OR IGNORE INTO abuse(id,reporter,canonical_id,reason,created) VALUES(?,?,?,?,?)",
                           (case,actor,row[0],p["reason"],int(time.time())))
                return done(case_id=case)
            erase_envelope(db,row[0],int(time.time()))
        return done()
    if op in ("request","accept","close"):
        def confirmed_transition(state):
            need(state==chain.read("conversations","conversation(bytes32)",cid,at="latest"))
            need(state[5]==1 and state[3]==int(context_hash,16))
            if not notices:
                return done()
            kind={"request":"conversation_requested","accept":"conversation_accepted",
                  "close":"conversation_closed"}[op]
            event=digest(["bnb-conversation/v1",context,cid,kind,peer])
            with journal.tx() as db:
                db.execute("INSERT OR IGNORE INTO notice_kind VALUES(?,?)",(event,kind))
                db.execute("INSERT OR IGNORE INTO notice_scope VALUES(?,?,?,?)",(event,context,actor,peer))
                for channel in ("notifications","mail"):
                    db.execute("""INSERT OR IGNORE INTO notice(event_id,channel,recipient,next_attempt)
                        VALUES(?,?,?,?)""",(event,channel,peer,int(time.time())))
            return done()
        if op=="request":
            # A successful eth_call computes the id without changing state.
            tx = chain.transaction("conversations","request(address,address,bytes32)",a,b,context_hash)
            try:
                need(int(chain.rpc("eth_call",{**tx,"from":principal},chain.pin),16)==cid)
            except (ValueError,KeyError):
                state = chain.read("conversations","conversation(bytes32)",cid)
                need(state[2]==int(a,16) and state[4] in (1,2))
                return confirmed_transition(state) if state[4]==1 else done()
            return pending(tx)
        state = chain.read("conversations","conversation(bytes32)",cid)
        if state[4] == (2 if op=="accept" else 3):
            if op=="accept":
                need(state[2]==int(b,16))
            return confirmed_transition(state)
        need(state[4] in (1,2))
        if op=="accept":
            need(state[2]==int(b,16))
        return pending(chain.transaction("conversations",op+"(bytes32,address)",cid,a))
    for at in (chain.pin,"latest"):
        need(chain.read("router","canSend(bytes32,address)",cid,a,at=at)==[1])
    other, _ = package(packages,chain,b)
    if op=="keys":
        choices = [dict(device=k,revision=len(v["keys"]),public_key=v["keys"][-1])
                   for k,v in other.items() if not v["revoked"]]
        need(choices)
        return done(peer_subject=peer,devices=choices,own_devices=[dict(device=k,revision=len(v["keys"]),public_key=v["keys"][-1]) for k,v in own.items() if not v["revoked"] and k!=device],**choices[0])
    if op=="send":
        target = other.get(p["recipient_device"]) or own.get(p["recipient_device"])
        need(target is not None and p["recipient_device"]!=device)
        need(not target["revoked"] and len(target["keys"])==p["recipient_revision"]
             and len(own[device]["keys"])==p["sender_revision"])
        last, = chain.read("envelopes","lastSequence(bytes32,address)",cid,a)
        staged = journal.stage(context,actor,peer,p,last)
        if staged["status"]=="pending" and staged["sequence"]<=last and chain.displaced(cid,a,staged):
            journal.rebase(context,actor,p["message_id"],staged["sequence"],last)
            staged["sequence"]=last+1
        if staged["sequence"] > last:
            need(staged["sequence"]==last+1)
            ref = "0x"+digest([getattr(chain,"storage_domain","bnb-storage/v1"),context,actor,p["message_id"]])
            return pending(chain.transaction("envelopes","commit(address,bytes32,uint64,bytes32,bytes32)",
                           a,cid,last+1,"0x"+staged["digest"],ref))
        return journal.finalize(context,actor,p["message_id"],lambda row:chain.commitment(cid,a,row), notify=notices)
    outgoing = op=="history"
    sender,recipient = (actor,peer) if outgoing else (peer,actor)
    with journal.tx() as db:
        rows = db.execute("""SELECT * FROM envelope WHERE context=? AND actor=? AND peer=?
            AND canonical_id IS NOT NULL AND deleted IS NULL AND created>? AND sequence<?
            ORDER BY sequence DESC""",(context,sender,recipient,int(time.time())-90*86400,
            p.get("before",2**53))).fetchall()
    messages = []
    next_before = None
    for row in rows:
        m = json.loads(row["payload"])
        need(digest(dict(context=context,actor=sender,peer=recipient,envelope=m))==row["digest"])
        if outgoing:
            if m["device"] != device and m["recipient_device"] != device:
                continue
        elif m["recipient_device"] != device:
            continue
        if op=="ack" and m["message_id"]!=p["message_id"]:
            continue
        mid = row["canonical_id"]
        need(chain.commitment(cid,a if outgoing else b,row)["canonical_id"]==mid)
        if op in ("ack","history"):
            delivered, read = chain.read("receipts","receipt(bytes32)",mid)
            if op=="ack":
                if read or (delivered and not p["read"]):
                    return done()
                return pending(chain.transaction("receipts","acknowledge(address,bytes32,bool)",a,mid,int(p["read"])))
            m.update(delivered_at=delivered,read_at=read,
                     recipient_public_key=(other.get(m["recipient_device"]) or own[m["recipient_device"]])["keys"][m["recipient_revision"]-1],
                     sender_public_key=own[m["device"]]["keys"][m["sender_revision"]-1])
        else:
            m.update(sender_public_key=other[m["device"]]["keys"][m["sender_revision"]-1])
        item = dict(**m,sender_subject=sender,canonical_id=mid)
        if len(encode(messages))+len(encode(item))>230000 or len(messages)==100:
            # Exclusive cursor refers to the last returned sequence, never the
            # first omitted one. Other devices' ciphertext remains inaccessible.
            need(messages)
            next_before=last_returned
            break
        messages.append(item)
        last_returned=row["sequence"]
    need(op in ("inbox","history"))
    return done(messages=messages,**({"next_before":next_before} if next_before is not None else {}))


def verify_chain_binding(config, service):
    """Reject RPC configuration which disagrees with independently signed network pins."""
    need(config["manifest_sha256"] == service["manifest_sha256"])
    need(config["chain_id"] == service["chain_id"])
    need(config["genesis_hash"] == service["genesis_hash"])
    for field in ("height", "hash"):
        need(config["checkpoint"][field] == service["checkpoint"][field])
    need(not {"accounts","executors","account_code_sha256"} & config.keys())
    need(config.get("require_smart_accounts", True) is True)
    need(config["factory"] == service["factory"] and type(service["factory"]) is dict)


def authorize_request(journal,chain,request,proof):
    op,p,scope = request["operation"], request["payload"], request["scope"]
    validate(op,p)
    need(set(scope)=={"actor","peer","context_id"})
    parts = json.loads(binary(proof,64,4096))
    need(type(parts) is list and len(parts) in (4,5))
    expiry,salt,signature,proofs = parts[:4]
    if len(parts)==5:
        need(type(parts[4]) is str and parts[4] not in (scope["actor"],scope["peer"]))
    now = int(time.time())
    need(type(expiry) is int and now<expiry<=now+120 and isinstance(salt,str) and len(salt)==32)
    message = ["420BnB Messenger v1",chain.config["chain_id"],request["manifest_sha256"],
               scope["context_id"],scope["actor"],scope["peer"],op,sorted(p.items()),expiry,salt]+parts[4:]
    principal = chain.signer(encode(message),signature)
    with journal.tx() as db:
        db.execute("DELETE FROM used_proof WHERE expiry<=?",(now,))
        db.execute("INSERT INTO used_proof VALUES(?,?)",(digest(message),expiry))
    need(int(time.time())<expiry)
    return execute(journal,chain,scope,op,p,principal,proofs,encode(message),*parts[4:])


@app.post("/v1/bnb/communication")
def receive(request:Request, body:dict):
    try:
        config = json.loads(Path("/run/secrets/messenger.json").read_bytes(),object_pairs_hook=unique)
        raw = encode(body)
        need(len(raw)<=65536 and body["schema"]=="bnb-communication-request/v1")
        service = binding("messenger")
        need(server_key(config).public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint)==binary(service["device_proof_key"],65,65))
        verify_chain_binding(config, service)
        need(body["manifest_sha256"]==config["manifest_sha256"]==service["manifest_sha256"])
        proof = request.headers["authorization"].removeprefix("Bearer ")
        mac = hmac.digest(binary(config["ingress"],32,32), raw+proof.encode(),"sha256").hex()
        need(hmac.compare_digest(mac,request.headers["x-bnb-ingress"]))
        key = Ed25519PrivateKey.from_private_bytes(binary(config["signing_key"],32,32))
        need(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)==binary(service["receipt_key"],32,32))
        journal = Journal(os.environ["MESSENGER_DB"])
        initialize(journal)
        result = authorize_request(journal,Chain(config),body,proof)
        now = int(time.time())
        claims = dict(schema="bnb-communication-receipt/v1",service=service["service"],key_id=service["key_id"],
                      request_sha256=hashlib.sha256(raw).hexdigest(),nonce=body["nonce"],
                      issued_at=now,expires_at=now+30,result=result)
        return JSONResponse(dict(claims=claims,signature=base64.b64encode(key.sign(encode(claims))).decode()),
                            headers={"Cache-Control":"no-store"})
    except Exception:
        raise HTTPException(403,"COMMUNICATION_REJECTED") from None


def moderate(journal, keys, body):
    """A moderator may inspect report metadata and resolve a case, never fetch ciphertext."""
    from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
    need(type(body) is dict and set(body)=={"claims","signature"})
    claims = body["claims"]
    need(set(claims)=={"schema","moderator","expires","nonce","operation","case_id"})
    need(claims["schema"]=="420Messenger/moderation/v1")
    from communication_transport import token
    need(token(claims["nonce"]))
    now=int(time.time())
    need(type(claims["expires"]) is int and now<claims["expires"]<=now+60)
    key=Ed25519PublicKey.from_public_bytes(binary(keys[claims["moderator"]],32,32))
    key.verify(binary(body["signature"],64,64),encode(claims))
    op=claims["operation"]
    with journal.tx() as db:
        db.execute("INSERT INTO used_proof VALUES(?,?)",(digest(claims),claims["expires"]))
        db.execute("""CREATE TABLE IF NOT EXISTS moderation_audit
            (proof TEXT PRIMARY KEY, moderator TEXT, operation TEXT, case_id TEXT, created INTEGER)""")
        db.execute("INSERT INTO moderation_audit VALUES(?,?,?,?,?)",
                   (digest(claims),claims["moderator"],op,claims["case_id"],now))
        if op=="list":
            return {"cases":[dict(x) for x in db.execute(
                "SELECT id,canonical_id,reason,created,state FROM abuse WHERE state='open' ORDER BY created LIMIT 100")]}
        need(op in ("dismissed","upheld"))
        case=db.execute("SELECT canonical_id FROM abuse WHERE id=? AND state='open'",(claims["case_id"],)).fetchone()
        need(case)
        need(db.execute("UPDATE abuse SET state=? WHERE id=? AND state='open'",(op,claims["case_id"])).rowcount==1)
        if op=="upheld":
            erase_envelope(db,case[0],now)
        return {"state":op}


@app.post("/v1/private/moderation")
def moderation(body:dict):
    try:
        keys=json.loads(Path("/run/secrets/messenger-moderators.json").read_bytes(),object_pairs_hook=unique)
        journal=Journal(os.environ["MESSENGER_DB"])
        initialize(journal)
        return JSONResponse(moderate(journal,keys,body),headers={"Cache-Control":"no-store"})
    except Exception:
        raise HTTPException(403,"MODERATION_REJECTED") from None


@app.post("/v1/smoke-signals/communication")
async def receive_smoke_signals(request:Request):
    from starlette.concurrency import run_in_threadpool
    from messenger_smokesignals import receive
    try:
        raw=bytearray()
        async for chunk in request.stream():
            raw.extend(chunk)
            need(len(raw)<=65536)
        return await run_in_threadpool(receive,request.headers,bytes(raw))
    except Exception:
        raise HTTPException(403,"COMMUNICATION_REJECTED") from None

@app.post("/v1/shutterbud/communication")
async def receive_shutterbud(request:Request):
    from starlette.concurrency import run_in_threadpool
    from messenger_shutterbud import receive
    try:
        raw=bytearray()
        async for chunk in request.stream():
            raw.extend(chunk)
            need(len(raw)<=65536)
        return await run_in_threadpool(receive,request.headers,bytes(raw))
    except Exception:
        raise HTTPException(403,"COMMUNICATION_REJECTED") from None

@app.post("/v1/puffbuddies/communication")
async def receive_puffbuddies(request:Request):
    from starlette.concurrency import run_in_threadpool
    from messenger_puffbuddies import receive
    try:
        raw=bytearray()
        async for chunk in request.stream():
            raw.extend(chunk)
            need(len(raw)<=65536)
        return await run_in_threadpool(receive,request.headers,bytes(raw))
    except Exception:
        raise HTTPException(403,"COMMUNICATION_REJECTED") from None
