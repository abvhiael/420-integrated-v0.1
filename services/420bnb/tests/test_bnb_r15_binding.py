import base64,json,time
import pytest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from fastapi import HTTPException
import communication_binding as b

@pytest.fixture
def signed(monkeypatch):
    key=Ed25519PrivateKey.generate()
    checkpoint={"height":42,"hash":"a"*64,"finality":"finalized"}
    m={"schema":"bnb-communication/v1","environment":"test","chain_id":420,
        "genesis_hash":"b"*64,"checkpoint":checkpoint,"expires_at":int(time.time())+300,
        "registry_revision":1,"services":{s:{"identity":n,"origin":"https://"+s+".example",
        "api_version":1,"key_id":s+"-1","revoked":False} for s,n in b.SERVICES.items()}}
    monkeypatch.setenv("BNB_ENV","test")
    monkeypatch.setenv("BNB_COMMUNICATION_CHAIN_ID","420")
    monkeypatch.setenv("BNB_COMMUNICATION_GENESIS_HASH","b"*64)
    monkeypatch.setenv("BNB_COMMUNICATION_CHECKPOINT",json.dumps(checkpoint))
    monkeypatch.setenv("BNB_COMMUNICATION_APPROVAL_KEY",base64.b64encode(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)).decode())
    def sign():
        raw=json.dumps(m).encode()
        monkeypatch.setenv("BNB_COMMUNICATION_MANIFEST",base64.b64encode(raw).decode())
        monkeypatch.setenv("BNB_COMMUNICATION_SIGNATURE",base64.b64encode(key.sign(raw)).decode())
    sign()
    return m,sign

@pytest.mark.parametrize("service",list(b.SERVICES))
def test_approved_service_binding(signed,service):
    assert b.binding(service)["origin"]=="https://"+service+".example"

@pytest.mark.parametrize("change",["revoked","origin","network","expired","identity","checkpoint","environment"])
def test_invalid_communication_binding(signed,change):
    m,sign=signed
    if change=="revoked":m["services"]["messenger"]["revoked"]=True
    elif change=="origin":m["services"]["messenger"]["origin"]="https://user@evil.example/path"
    elif change=="network":m["chain_id"]=421
    elif change=="expired":m["expires_at"]=0
    elif change=="identity":m["services"]["messenger"]["identity"]="420Mail"
    elif change=="checkpoint":m["checkpoint"]["finality"]="pending"
    else:m["environment"]="production"
    sign()
    with pytest.raises(HTTPException,match="COMMUNICATION_BINDING_UNAVAILABLE"):
        b.binding("messenger")

def test_bad_signature(signed,monkeypatch):
    monkeypatch.setenv("BNB_COMMUNICATION_SIGNATURE",base64.b64encode(bytes(64)).decode())
    with pytest.raises(HTTPException):b.binding("messenger")
