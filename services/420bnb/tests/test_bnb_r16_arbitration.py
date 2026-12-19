"""R16 actual PostgreSQL and signed API authority acceptance."""
import os
import time
from uuid import uuid4
from datetime import datetime, timedelta, timezone
import jwt
import psycopg
import pytest
from fastapi.testclient import TestClient
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.hazmat.primitives import serialization
import api
from arbitration_binding import origin_object

@pytest.fixture
def scenario(monkeypatch):
    dsn=os.environ.get("BNB_DATABASE_URL")
    if not dsn: pytest.skip("requires PostgreSQL")
    key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    monkeypatch.setenv("BNB_ARBITRATION_ISSUER","https://arbitration.example.test")
    monkeypatch.setenv("BNB_ARBITRATION_AUDIENCE","bnb-r16")
    monkeypatch.setenv("BNB_ARBITRATION_PUBLIC_KEY_PEM",key.public_key().public_bytes(
        serialization.Encoding.PEM,serialization.PublicFormat.SubjectPublicKeyInfo).decode())
    prop,hold,res=uuid4(),uuid4(),uuid4()
    guest,host="r16-guest-"+uuid4().hex,"r16-host-"+uuid4().hex
    with psycopg.connect(dsn) as c:
        c.execute("INSERT INTO bnb_account(subject) VALUES (%s)",(guest,))
        c.execute("""INSERT INTO bnb_property(id,host_subject,title,public_region,status,capacity,nightly_minor,currency)
            VALUES (%s,%s,'R16 fixture','Region','published',1,100,'CAD')""",(prop,host))
        end=datetime.now(timezone.utc)-timedelta(days=1)
        c.execute("""INSERT INTO bnb_hold(id,property_id,guest_subject,period,status,expires_at,quote_total_minor,policy_snapshot)
            VALUES (%s,%s,%s,tstzrange(%s,%s,'[)'),'confirmed',now(),100,'fixture')""",(hold,prop,guest,end-timedelta(days=2),end))
        c.execute("INSERT INTO bnb_reservation(id,hold_id,property_id,guest_subject,status) VALUES (%s,%s,%s,%s,'confirmed')",(res,hold,prop,guest))
    h=lambda n:"0x"+n*64
    base=dict(reservation_id=str(res),property_id=str(prop),origin_object_id=origin_object(res,prop),
        claimant_subject=guest,respondent_subject=host,registry_verified=True,identity_binding_verified=True,
        canonical_checkpoint_verified=True,authority_revoked=False,case_id=h("1"),domain_id=h("2"),
        origin_component_id=h("3"),claim_hash=h("4"),requested_remedy_hash=h("5"),block_hash=h("6"),
        claimant_wallet="0x"+"1"*40,respondent_wallet="0x"+"2"*40,case_registry="0x"+"3"*40,
        chain_id=420,block_height=1,revision=1,round=0,state="open")
    def token(**changes):
        now=int(time.time())
        return jwt.encode(dict(base,iss="https://arbitration.example.test",aud="bnb-r16",sub="independent-arbitration",
            iat=now,nbf=now,exp=now+120,jti=uuid4().hex,purpose="case-observation")|changes,key,algorithm="RS256")
    yield res,token,dsn
    with psycopg.connect(dsn) as c:
        c.execute("DELETE FROM bnb_arbitration_receipt WHERE reservation_id=%s",(res,))
        c.execute("DELETE FROM bnb_arbitration_case WHERE reservation_id=%s",(res,))
        c.execute("DELETE FROM bnb_reservation WHERE id=%s",(res,))
        c.execute("DELETE FROM bnb_hold WHERE id=%s",(hold,))
        c.execute("DELETE FROM bnb_property WHERE id=%s",(prop,))
        c.execute("DELETE FROM bnb_account WHERE subject=%s",(guest,))

def test_signed_lifecycle_and_recovery(scenario,monkeypatch):
    res,token,dsn=scenario
    path=f"/v1/bnb/internal/arbitration/reservations/{res}/observation"
    def send(proof):
        with TestClient(api.app) as client:
            return client.post(path,headers={"x-arbitration-proof":proof})
    first=token()
    r=send(first)
    assert r.status_code==200,r.text
    assert send(first).json()["replayed"] is True
    assert send(token(property_id=str(uuid4()))).status_code==403
    assert send(token(authority_revoked=True)).status_code==403
    assert send(token(exp=int(time.time())-1)).status_code==401
    r=send(token(state="ruled",revision=2,block_height=2))
    assert r.status_code==200,r.text
    assert send(token(state="open",revision=3,block_height=3)).status_code==409
    assert send(token(state="open",round=1,revision=3,block_height=3)).status_code==200
    final=dict(state="finalized",round=1,revision=4,block_height=4,ruling_hash="0x"+"7"*64,
        remedy_commitment="0x"+"8"*64,outcome_code=1,appeal_window_closed=True,ruling_verified=True)
    assert send(token(**(final|{"ruling_verified":False}))).status_code==403
    r=send(token(**final))
    assert r.status_code==200,r.text
    assert r.json()["financial_authority"] is False
    assert send(token()).status_code==409
    with psycopg.connect(dsn) as c:
        assert c.execute("SELECT observation->>'state' FROM bnb_arbitration_case WHERE reservation_id=%s",(res,)).fetchone()==("finalized",)
        assert c.execute("SELECT count(*) FROM bnb_arbitration_receipt WHERE reservation_id=%s",(res,)).fetchone()==(4,)
    monkeypatch.delenv("BNB_ARBITRATION_PUBLIC_KEY_PEM")
    assert send(token()).status_code==503
