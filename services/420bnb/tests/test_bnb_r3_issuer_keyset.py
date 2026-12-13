"""BNB-R3 synchronized key rotation across independent verifier processes."""
import copy
import json
import os
import subprocess
import sys
import time
from pathlib import Path

import jwt
import pytest
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import ed25519, rsa
from fastapi import HTTPException
from test_bnb_r2_protocol_binding import release
import authority
import identity
import issuer_keyset as keys
import protocol_binding as binding

@pytest.fixture
def rotating(release, monkeypatch):
    contract, manifest, _, claims, _, root = release
    signer = ed25519.Ed25519PrivateKey.generate()
    public = signer.public_key().public_bytes(serialization.Encoding.Raw, serialization.PublicFormat.Raw)
    import hashlib
    contract["issuer_keyset"]["trust_sha256"] = hashlib.sha256(public).hexdigest()
    (root / "deployment.json").write_text(json.dumps(contract))
    (root / keys.FILES[1]).write_bytes(public)
    inventory = json.loads((root / keys.FILES[0]).read_text())["manifest"]
    old, new = (rsa.generate_private_key(public_exponent=65537,key_size=2048) for _ in range(2))
    now = int(time.time())
    def record(kid, private):
        return {"kid":kid,"pem":private.public_key().public_bytes(
            serialization.Encoding.PEM,serialization.PublicFormat.SubjectPublicKeyInfo).decode(),
            "not_before":now-300,"sign_until":now+600,"retire_at":now+900,
            "revoked":False,"purposes":["identity","pay-intent"]}
    for item in inventory["issuers"].values():
        item["keys"] = [record("old",old),record("new",new)]
    def publish(m, *, pin=True):
        tmp = root / "pending"
        tmp.write_text(json.dumps({"manifest":m,"signature":signer.sign(keys.canonical(m)).hex()}))
        tmp.replace(root / keys.FILES[0])
        if pin:
            tmp.write_text(json.dumps({"revision":m["revision"],"digest":binding.digest(m)}))
            tmp.replace(root / keys.FILES[2])
    publish(inventory)
    def token(kid="old", prefix="BNB_PAY", changes=None, headers=None):
        c=claims(prefix)
        c.update(changes or {})
        h={"kid":kid} if headers is None else headers
        return jwt.encode(c, new if kid=="new" else old, algorithm="RS256",headers=h)
    return root, inventory, publish, token, now

# Persistent independent processes exercise the actual verifier, not mocked results.
WORKER = """
import sys,json
from pathlib import Path
import issuer_keyset,protocol_binding,authority,identity
root=Path(sys.argv[1])
issuer_keyset.Path=lambda _:root
protocol_binding.Path=lambda _:root
for line in sys.stdin:
    try:
        request=json.loads(line)
        if request['prefix']=='BNB_IDENTITY':
            identity.verify_external_token(request['token'])
        else:
            authority.verify_authority(request['token'],request['prefix'],'pay-intent')
        print('ACCEPT',flush=True)
    except Exception as exc:
        print(getattr(exc,'detail','UNEXPECTED'),flush=True)
"""

def test_synchronized_rotation_and_immediate_revocation(rotating):
    root,m,publish,token,now=rotating
    env=dict(os.environ, PYTHONPATH=str(Path(__file__).resolve().parents[1]))
    workers=[subprocess.Popen([sys.executable,"-u","-c",WORKER,str(root)],stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,text=True,env=env) for _ in range(2)]
    def both(t,prefix,expected):
        for proc in workers:
            proc.stdin.write(json.dumps({"token":t,"prefix":prefix})+"\n")
            proc.stdin.flush()
        assert [proc.stdout.readline().strip() for proc in workers]==[expected,expected]
    try:
        for prefix in ("BNB_IDENTITY","BNB_PAY"):
            both(token("old",prefix),prefix,"ACCEPT")
            both(token("new",prefix),prefix,"ACCEPT")
        before=copy.deepcopy(m)
        m["revision"]+=1
        for item in m["issuers"].values():
            item["keys"][0]["revoked"]=True
        publish(m)
        for prefix in ("BNB_IDENTITY","BNB_PAY"):
            both(token("old",prefix),prefix,"ISSUER_KEY_REJECTED")
            both(token("new",prefix),prefix,"ACCEPT")
        publish(before,pin=False)
        both(token("old"),"BNB_PAY","ISSUER_KEY_REJECTED")
        both(token("new"),"BNB_PAY","ISSUER_KEY_REJECTED")
        publish(m)
        both(token("new"),"BNB_PAY","ACCEPT")
    finally:
        for proc in workers:
            proc.stdin.close()
            proc.wait(timeout=10)
            proc.stdout.close()

@pytest.mark.parametrize("damage",["missing-kid","unknown-kid","wrong-purpose","revoked",
    "retired","future","bad-signature","wrong-network","expired-set","duplicate-kid","stale-pin",
    "wrong-root","missing-set","too-many-active"])
def test_keyset_rejection(rotating,damage):
    root,m,publish,token,now=rotating
    t=token()
    if damage=="missing-kid": t=token(headers={})
    elif damage=="unknown-kid": t=token("unknown")
    elif damage=="bad-signature":
        t=jwt.encode(jwt.decode(t,options={"verify_signature":False}),rsa.generate_private_key(public_exponent=65537,key_size=2048),algorithm="RS256",headers={"kid":"old"})
    elif damage=="wrong-root": (root/keys.FILES[1]).write_bytes(b"x"*32)
    elif damage=="missing-set": (root/keys.FILES[0]).unlink()
    else:
        r=m["issuers"]["BNB_PAY"]["keys"][0]
        if damage=="wrong-purpose": r["purposes"]=["identity"]
        if damage=="revoked": r["revoked"]=True
        if damage=="retired": r.update(sign_until=now-10,retire_at=now-1)
        if damage=="future": r.update(not_before=now+10)
        if damage=="wrong-network": m["network"]["chain_id"]=421
        if damage=="expired-set": m["expires_at"]=now-1
        if damage=="duplicate-kid": m["issuers"]["BNB_PAY"]["keys"][1]["kid"]="old"
        if damage=="too-many-active":
            extra=copy.deepcopy(r);extra["kid"]="third";m["issuers"]["BNB_PAY"]["keys"].append(extra)
        m["revision"]+=1
        publish(m,pin=damage!="stale-pin")
    with pytest.raises(HTTPException) as error:
        authority.verify_authority(t,"BNB_PAY","pay-intent")
    assert error.value.status_code==401

def test_signing_cutoff_preserves_only_preexisting_assertions(rotating):
    root,m,publish,token,now=rotating
    m["issuers"]["BNB_PAY"]["keys"][0]["sign_until"]=now-1
    m["revision"]+=1
    publish(m)
    assert authority.verify_authority(token(changes={"iat":now-10,"nbf":now-10}),"BNB_PAY","pay-intent")
    with pytest.raises(HTTPException,match="ISSUER_KEY_REJECTED"):
        authority.verify_authority(token(),"BNB_PAY","pay-intent")
    assert authority.verify_authority(token("new"),"BNB_PAY","pay-intent")
