import base64,hashlib,json,time
from io import BytesIO
import pytest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from fastapi import HTTPException
import communication_transport as t

def test_ciphertext_only():
    payload={"device":"device-0001","recipient_device":"device-0002","message_id":"message-0001",
      "ciphertext":base64.b64encode(b"x"*32).decode(),"iv":base64.b64encode(b"x"*12).decode(),
      "sender_revision":1,"recipient_revision":1}
    t.validate("send",payload)
    with pytest.raises(ValueError):t.validate("send",{**payload,"body":"private"})
    with pytest.raises(ValueError):t.validate("send",{**payload,"iv":"invalid"})
    with pytest.raises(ValueError):t.validate("send",{**payload,"recipient_revision":0})

@pytest.mark.parametrize("tamper",[False,True])
def test_signed_response_exact_request(monkeypatch,tamper):
    key=Ed25519PrivateKey.generate()
    monkeypatch.setattr(t,"binding",lambda service:{"origin":"https://messenger.example","service":"420Messenger",
       "key_id":"key1","manifest_sha256":"a"*64,
       "receipt_key":base64.b64encode(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)).decode()})
    class Server:
        def open(self,req,timeout):
            request=json.loads(req.data)
            now=int(time.time())
            claims={"schema":"bnb-communication-receipt/v1","service":"420Messenger","key_id":"key1",
              "request_sha256":hashlib.sha256(req.data).hexdigest(),"nonce":request["nonce"],
              "issued_at":now,"expires_at":now+30,"result":{"status":"accepted"}}
            signature=base64.b64encode(key.sign(t.encode(claims))).decode()
            if tamper:claims["result"]["status"]="delivered"
            return BytesIO(t.encode({"claims":claims,"signature":signature}))
    args=("messenger","inbox",{"context_id":"fixture"},{"device":"device-001"},"x"*32)
    if tamper:
        with pytest.raises(HTTPException):t.exchange(*args,opener=Server())
    else:assert t.exchange(*args,opener=Server())=={"status":"accepted"}

def test_notice_no_arbitrary_private_fields():
    with pytest.raises(HTTPException):t.notify("mail",{},"event-001","private message","x"*32)


@pytest.mark.parametrize("operation",["close","devices","history"])
def test_device_scoped_operations(operation):
    t.validate(operation,{"device":"device-0001"})
    with pytest.raises(ValueError):t.validate(operation,{"device":"device-0001","actor":"other"})

def test_preferences_are_boolean_and_metadata_only():
    p={"device":"device-0001","notifications":True,"mail":False}
    t.validate("preferences",p)
    with pytest.raises(ValueError):t.validate("preferences",{**p,"mail":"yes"})
    with pytest.raises(ValueError):t.validate("preferences",{**p,"address":"private@example.invalid"})

def test_rotate_requires_valid_public_point_and_positive_revision():
    from cryptography.hazmat.primitives.asymmetric import ec
    from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
    pub=ec.generate_private_key(ec.SECP256R1()).public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint)
    p={"device":"device-0001","public_key":base64.b64encode(pub).decode(),"revision":2}
    t.validate("rotate",p)
    with pytest.raises(ValueError):t.validate("rotate",{**p,"revision":0})
    with pytest.raises(ValueError):t.validate("rotate",{**p,"private_key":"forbidden"})
