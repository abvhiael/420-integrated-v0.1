"""BNB-R5: real signed JWTs exercise strict timestamps on both trust boundaries."""
import importlib.util
import sys
import time
from pathlib import Path

import jwt
import pytest
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from fastapi import HTTPException
from fastapi.testclient import TestClient

sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
import authority
import identity
import token_timestamps as timestamps
from test_bnb_r2_protocol_binding import release

@pytest.fixture
def issuer(monkeypatch):
    monkeypatch.setenv("BNB_ENV","test")
    key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    public=key.public_key().public_bytes(Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode()
    for prefix in ("BNB_IDENTITY","BNB_PAY"):
        monkeypatch.setenv(prefix+"_ISSUER","https://r5-fixture.invalid")
        monkeypatch.setenv(prefix+"_AUDIENCE","r5-local")
        monkeypatch.setenv(prefix+"_PUBLIC_KEY_PEM",public)
    now=int(time.time())
    monkeypatch.setattr(timestamps.time,"time",lambda:now)
    def claims():
        return dict(sub="r5-fixture",iss="https://r5-fixture.invalid",aud="r5-local",
            iat=now,nbf=now,exp=now+120,jti="r5-session-001",purpose="pay-intent")
    def sign(c):
        return jwt.encode(c,key,algorithm="RS256")
    return claims,sign,now

def verify(prefix,token):
    if prefix=="BNB_IDENTITY":
        return identity.verify_external_token(token)
    return authority.verify_authority(token,prefix,"pay-intent")

@pytest.mark.parametrize("prefix",["BNB_IDENTITY","BNB_PAY"])
@pytest.mark.parametrize("field",["iat","nbf","exp"])
@pytest.mark.parametrize("value",[None,True,False,"123",[],{},float("nan"),float("inf"),-float("inf"),10**400,1e300,-1])
def test_invalid_numeric_dates(issuer,prefix,field,value):
    claims,sign,_=issuer
    c=claims()
    c[field]=value
    with pytest.raises(HTTPException) as exc:
        verify(prefix,sign(c))
    assert exc.value.status_code==401

@pytest.mark.parametrize("prefix",["BNB_IDENTITY","BNB_PAY"])
@pytest.mark.parametrize("field",["iat","nbf","exp"])
def test_missing_timestamp(issuer,prefix,field):
    claims,sign,_=issuer
    c=claims()
    del c[field]
    with pytest.raises(HTTPException) as exc:
        verify(prefix,sign(c))
    assert exc.value.status_code==401

@pytest.mark.parametrize("prefix,limit",[("BNB_IDENTITY",3600),("BNB_PAY",300)])
def test_lifetime_and_ordering_boundaries(issuer,prefix,limit):
    claims,sign,now=issuer
    for changes in [
        {"iat":now+5,"nbf":now+5,"exp":now+120},
        {"nbf":now-5},
        {"exp":now+limit},
        {"iat":now-.25,"nbf":now-.25,"exp":now+120.25},
        {"iat":now-10,"nbf":now-10,"exp":now-4.5},
    ]:
        assert verify(prefix,sign({**claims(),**changes}))
    for changes in [
        {"iat":now+5.01,"nbf":now+5.01},
        {"nbf":now+5.01},
        {"nbf":now-5.01},
        {"exp":now},
        {"nbf":now+2,"exp":now+2},
        {"nbf":now+3,"exp":now+2},
        {"exp":now+limit+.01},
        {"iat":now-10,"nbf":now-10,"exp":now-5},
    ]:
        with pytest.raises(HTTPException) as exc:
            verify(prefix,sign({**claims(),**changes}))
        assert exc.value.status_code==401

@pytest.mark.parametrize("prefix",["BNB_IDENTITY","BNB_PAY"])
@pytest.mark.parametrize("token",["", "not-a-jwt", "a.b.c", "e30.e30.e30", "☃.☃.☃"])
def test_malformed_compact_token(issuer,prefix,token):
    with pytest.raises(HTTPException) as exc:
        verify(prefix,token)
    assert exc.value.status_code==401

@pytest.mark.parametrize("prefix",["BNB_IDENTITY","BNB_PAY"])
def test_signature_and_claim_checks_remain_mandatory(issuer,prefix):
    claims,sign,_=issuer
    for c in [{**claims(),"iss":"https://wrong.invalid"},{**claims(),"aud":"wrong"}]:
        with pytest.raises(HTTPException) as exc:
            verify(prefix,sign(c))
        assert exc.value.status_code==401
    foreign=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    with pytest.raises(HTTPException) as exc:
        verify(prefix,jwt.encode(claims(),foreign,algorithm="RS256"))
    assert exc.value.status_code==401
    with pytest.raises(HTTPException) as exc:
        verify(prefix,jwt.encode(claims(),"foreign-secret-long-enough-for-hs256",algorithm="HS256"))
    assert exc.value.status_code==401

@pytest.mark.parametrize("prefix",["BNB_IDENTITY","BNB_PAY"])
@pytest.mark.parametrize("field,value",[("iat",float("inf")),("nbf",[]),("exp",float("nan")),("exp",10**400)])
def test_production_keyset_and_binding_path_rejects_malformed_dates(release,prefix,field,value):
    _,_,_,claims,sign,_=release
    c=claims(prefix)
    assert verify(prefix,sign(c))
    c[field]=value
    with pytest.raises(HTTPException) as exc:
        verify(prefix,sign(c))
    assert exc.value.status_code==401

def test_http_session_and_pay_return_controlled_401_without_db(issuer,monkeypatch):
    claims,sign,_=issuer
    spec=importlib.util.spec_from_file_location("r5_http_api",Path(__file__).resolve().parents[1]/"api.py")
    api=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(api)
    def denied_db():
        pytest.fail("malformed timestamp reached database")
    monkeypatch.setattr(api,"db",denied_db)
    from uuid import uuid4
    from datetime import datetime,timedelta,timezone
    client=TestClient(api.app)
    token=sign({**claims(),"exp":float("inf")})
    result=client.post("/v1/bnb/account/session",headers={"authorization":"Bearer "+token})
    assert result.status_code==401 and result.json()["detail"]=="INVALID_IDENTITY_PROOF"
    body={"reservation_id":str(uuid4()),"quote_id":str(uuid4()),
          "merchant_id":"merchant-fixture","payout_controller":"controller-fixture",
          "chain_id":420,"asset":"native:$420","asset_amount":"1000000000000000000",
          "pay_invoice_id":"invoice-r5-fixture","pay_invoice_expires":
          (datetime.now(timezone.utc)+timedelta(minutes=10)).isoformat()}
    result=client.post("/v1/bnb/internal/pay/intents",json=body,headers={"x-pay-authority-proof":token})
    assert result.status_code==401,result.text
