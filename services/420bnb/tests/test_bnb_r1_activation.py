import sys
from pathlib import Path
import pytest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from activation import Activation, ActivationError, CAPABILITIES, canonical, verify

@pytest.fixture
def signed():
    key=Ed25519PrivateKey.generate()
    network={"kind":"testnet","chain_id":420,"genesis_hash":"a"*64}
    images={name:"example/"+name+"@sha256:"+"b"*64 for name in ("api","web","ingress")}
    manifest={"schema":"420.bnb.activation.v1","release_sha":"c"*40,
              "images":images,"network":network,"capabilities":dict.fromkeys(CAPABILITIES,True),
              "authorization_id":"test-grant-1","approval_reference":"local-test-only",
              "issued_at":100,"expires_at":200,"test_assets":["native:$420"]}
    context=dict(release_sha="c"*40,images=images,network=network,revoked_ids=[],now=150)
    return key,manifest,context

def test_default_deny():
    assert not any(Activation().status().values())

def test_valid_and_expiry(signed):
    key,m,c=signed
    grant=verify(m,key.sign(canonical(m)),key.public_key().public_bytes_raw(),**c)
    assert all(grant.permits(x,150) for x in CAPABILITIES)
    assert not any(grant.permits(x,200) for x in CAPABILITIES)

@pytest.mark.parametrize("field,value",[("now",200),("revoked_ids",["test-grant-1"]),
                                        ("release_sha","d"*40),("images",{}),
                                        ("network",{"kind":"testnet","chain_id":421,"genesis_hash":"a"*64})])
def test_context_mismatch(signed,field,value):
    key,m,c=signed
    signature=key.sign(canonical(m))
    c[field]=value
    with pytest.raises(ActivationError):
        verify(m,signature,key.public_key().public_bytes_raw(),**c)

def test_tamper_and_wrong_signer(signed):
    key,m,c=signed
    sig=key.sign(canonical(m))
    m["approval_reference"]="altered"
    with pytest.raises(ActivationError):
        verify(m,sig,key.public_key().public_bytes_raw(),**c)
    with pytest.raises(ActivationError):
        verify(m,key.sign(canonical(m)),Ed25519PrivateKey.generate().public_key().public_bytes_raw(),**c)

def test_dependency_and_boolean_validation(signed):
    key,m,c=signed
    for invalid in (False,1):
        m["capabilities"]["discovery"]=invalid
        with pytest.raises(ActivationError):
            verify(m,key.sign(canonical(m)),key.public_key().public_bytes_raw(),**c)

def test_discovery_only(signed):
    key,m,c=signed
    m["capabilities"]={name:name=="discovery" for name in CAPABILITIES}
    m["test_assets"]=[]
    grant=verify(m,key.sign(canonical(m)),key.public_key().public_bytes_raw(),**c)
    assert grant.permits("discovery",150)
    assert not grant.permits("reservation_requests",150)


def test_bnb_invoice_identity_and_disabled_checkout(monkeypatch):
    import api
    from uuid import uuid4
    from fastapi import HTTPException
    r,q=uuid4(),uuid4()
    grant=Activation(chain_id=420,genesis_hash="a"*64)
    invoice=api.booking_invoice_identifier(r,q,grant)
    assert len(invoice)==66 and invoice.startswith("0x")
    assert invoice==api.booking_invoice_identifier(r,q,grant)
    assert invoice!=api.booking_invoice_identifier(r,uuid4(),grant)
    assert invoice!=api.booking_invoice_identifier(r,q,Activation(chain_id=421,genesis_hash="a"*64))
    monkeypatch.setattr(api,"current_activation",lambda:Activation())
    for operation in (api.merchant_invoice_request,api.payment_disabled):
        with pytest.raises(HTTPException) as exc:
            operation(r,None)
        assert exc.value.status_code==503
