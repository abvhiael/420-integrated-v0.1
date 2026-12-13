"""BNB-R8: concurrent signed provider ingress and host inventory mutations."""
import hashlib
import os
import time
import threading
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime,timedelta,timezone
from uuid import uuid4
import jwt
import psycopg
import pytest
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from fastapi.testclient import TestClient
from test_postgres_adversarial import api,fixture_property,payload

@pytest.fixture
def provider(monkeypatch):
    key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://calendar-r8.test.invalid"
    monkeypatch.setenv("BNB_CALENDAR_SYNC_ISSUER",issuer)
    monkeypatch.setenv("BNB_CALENDAR_SYNC_AUDIENCE","bnb-calendar")
    monkeypatch.setenv("BNB_CALENDAR_SYNC_PUBLIC_KEY_PEM",key.public_key().public_bytes(Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    def sign(body,private=key):
        now=int(time.time())
        claims=dict(iss=issuer,aud="bnb-calendar",sub=body["source_id"],purpose="calendar-import",jti=str(uuid4()),iat=now,nbf=now,exp=now+120,
            payload_hash=hashlib.sha256(api.CalendarSyncInput(**body).model_dump_json().encode()).hexdigest())
        claims.update({k:body[k] for k in ("property_id","unit_id","source_id","external_event_id")})
        return {"x-calendar-sync-proof":jwt.encode(claims,private,algorithm="RS256")}
    return sign

@pytest.fixture
def units(fixture_property):
    pid,headers=fixture_property
    a,b=uuid4(),uuid4()
    dsn=os.environ["BNB_DATABASE_URL"]
    with psycopg.connect(dsn) as c:
        c.execute("UPDATE bnb_property SET capacity=2 WHERE id=%s",(pid,))
        c.execute("INSERT INTO bnb_unit(id,property_id,label,quantity) VALUES(%s,%s,'A',1),(%s,%s,'B',1)",(a,pid,b,pid))
    yield pid,headers,a,b
    with psycopg.connect(dsn) as c:
        c.execute("DELETE FROM bnb_calendar_sync_event WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_hold WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_unit WHERE property_id=%s",(pid,))

def busy(pid,uid,source="provider-a",event="same-event"):
    window=payload(pid)
    return dict(property_id=str(pid),unit_id=str(uid),source_id=source,external_event_id=event,
        source_updated_at=datetime.now(timezone.utc).isoformat(),start=window["start"],end=window["end"],quantity=1)

def race(*calls):
    barrier=threading.Barrier(len(calls))
    def run(fn):
        barrier.wait(timeout=10)
        with TestClient(api.app) as client:return fn(client)
    with ThreadPoolExecutor(max_workers=len(calls)) as pool:return list(pool.map(run,calls))

def test_signed_import_races_hold_and_preserves_other_unit(units,provider):
    pid,headers,a,b=units
    body=busy(pid,a)
    booking={**payload(pid),"unit_id":str(a)}
    outcomes=race(lambda c:c.post("/v1/bnb/internal/calendar/import",json=body,headers=provider(body)),
                  lambda c:c.post("/v1/bnb/holds",json=booking,headers={**headers,"idempotency-key":"r8-import-hold-a"}))
    assert sorted(x.status_code for x in outcomes) in ([201,409],[202,409]),[x.text for x in outcomes]
    with TestClient(api.app) as c:
        other=c.post("/v1/bnb/holds",json={**payload(pid),"unit_id":str(b)},headers={**headers,"idempotency-key":"r8-other-unit-b"})
        assert other.status_code==201,other.text
        view=c.get("/v1/bnb/availability",params={k:body[k] for k in ("property_id","start","end")})
        assert view.status_code==200,view.text
        assert all(x["available"]==0 for x in view.json()["units"])
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        for uid in (a,b):
            used=api.occupancy_in_window(c,pid,uid,datetime.fromisoformat(body["start"]),datetime.fromisoformat(body["end"]))
            assert used==1

def test_concurrent_duplicate_and_source_isolation(units,provider):
    pid,_,a,b=units
    body=busy(pid,a)
    outcomes=race(*[lambda c:c.post("/v1/bnb/internal/calendar/import",json=body,headers=provider(body)) for _ in range(4)])
    assert sorted(x.status_code for x in outcomes)==[202,409,409,409],[x.text for x in outcomes]
    other=busy(pid,b,"provider-b")
    with TestClient(api.app) as c:
        wrong=rsa.generate_private_key(public_exponent=65537,key_size=2048)
        denied=c.post("/v1/bnb/internal/calendar/import",json=other,headers=provider(other,wrong))
        assert denied.status_code==401,denied.text
        accepted=c.post("/v1/bnb/internal/calendar/import",json=other,headers=provider(other))
        assert accepted.status_code==202,accepted.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        assert c.execute("SELECT count(*) FROM bnb_calendar_sync_event WHERE property_id=%s",(pid,)).fetchone()==(2,)

def test_stale_signed_source_and_projection_denial(units,provider):
    pid,_,a,_=units
    body=busy(pid,a)
    stale={**body,"source_updated_at":(datetime.now(timezone.utc)-timedelta(hours=25)).isoformat()}
    with TestClient(api.app) as c:
        result=c.post("/v1/bnb/internal/calendar/import",json=stale,headers=provider(stale))
        assert result.status_code==422,result.text
        result=c.post("/v1/bnb/internal/calendar/import",json=body,headers=provider(body))
        assert result.status_code==202,result.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("UPDATE bnb_calendar_sync_event SET source_updated_at=now()-interval '25 hours' WHERE property_id=%s",(pid,))
    with TestClient(api.app) as c:
        result=c.get("/v1/bnb/availability",params={k:body[k] for k in ("property_id","start","end")})
        assert result.status_code==503 and result.json()["detail"]=="CALENDAR_SYNC_STALE"

def test_simultaneous_host_calendar_amendments(fixture_property):
    pid,headers=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    with psycopg.connect(dsn) as c:
        c.execute("UPDATE bnb_property SET status='draft' WHERE id=%s",(pid,))
        c.execute("""INSERT INTO bnb_property_grant(property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES(%s,'guest-fixture','edit_calendar',now()+interval '1 day','verified-host')""",(pid,))
    body={k:payload(pid)[k] for k in ("start","end")}
    body.update(reason="R8 concurrent amendment",expected_version=1)
    path=f"/v1/bnb/account/properties/{pid}/calendar/blocks"
    try:
        outcomes=race(*[lambda c:c.post(path,json=body,headers=headers) for _ in range(4)])
        assert sorted(x.status_code for x in outcomes)==[201,409,409,409],[x.text for x in outcomes]
        with psycopg.connect(dsn) as c:
            assert c.execute("SELECT count(*) FROM bnb_block WHERE property_id=%s",(pid,)).fetchone()==(1,)
            assert c.execute("SELECT version FROM bnb_property WHERE id=%s",(pid,)).fetchone()==(2,)
    finally:
        with psycopg.connect(dsn) as c:
            c.execute("DELETE FROM bnb_block WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_property_grant WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))
