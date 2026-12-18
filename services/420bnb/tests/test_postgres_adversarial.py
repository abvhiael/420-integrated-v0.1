"""Postgres-backed negative/adversarial booking invariants with signed synthetic ingress."""
import hashlib
import jwt
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
import importlib.util
import os
import time
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime,timedelta,timezone
from pathlib import Path
from uuid import uuid4
import psycopg
import pytest
from fastapi.testclient import TestClient

spec=importlib.util.spec_from_file_location("bnb_api",Path(__file__).resolve().parents[1]/"api.py")
api=importlib.util.module_from_spec(spec);spec.loader.exec_module(api)
client=TestClient(api.app)

@pytest.fixture()
def fixture_property(monkeypatch,guest_subject='guest-fixture',host_subject='verified-host',session_headers=None):
    if not os.environ.get("BNB_DATABASE_URL"):pytest.skip("Postgres integration requires BNB_DATABASE_URL")
    if session_headers is not None:
        headers=session_headers
    else:
        key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
        monkeypatch.setenv("BNB_IDENTITY_PUBLIC_KEY_PEM",key.public_key().public_bytes(Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
        monkeypatch.setenv("BNB_IDENTITY_ISSUER","https://identity.test.invalid")
        monkeypatch.setenv("BNB_IDENTITY_AUDIENCE","420bnb")
        now=int(time.time())
        token=jwt.encode(dict(sub=guest_subject,iss="https://identity.test.invalid",aud="420bnb",iat=now,nbf=now,exp=now+300,jti="bnb-fixture-session"),key,algorithm="RS256")
        headers={"authorization":"Bearer "+token}
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("INSERT INTO bnb_account(subject) VALUES (%s) ON CONFLICT DO NOTHING",(guest_subject,))
            c.execute("INSERT INTO bnb_identity_session(id,subject,issuer,issuer_session_id,expires_at) VALUES (%s,%s,'https://identity.test.invalid','bnb-fixture-session',now()+interval '5 minutes') ON CONFLICT(issuer,issuer_session_id) DO UPDATE SET expires_at=excluded.expires_at,revoked_at=NULL",(uuid4(),guest_subject))
    pid=uuid4()
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_property(id,host_subject,title,public_region,status,capacity,nightly_minor,currency)
        VALUES (%s,%s,'Synthetic suite','Public region','published',1,1000,'CAD')""",(pid,host_subject))
        # Synthetic test-only authority rows: exercise the older lifecycle under
        # its new compliance precondition; never create real issuer approvals.
        c.execute("""INSERT INTO bnb_travel_place_binding
            (property_id,place_id,region,country,jurisdiction_id,issuer,proof_jti,
             proof_expires_at,property_version)
            VALUES (%s,'fixture-place','Public region','CA','FIXTURE_ONLY',
                    'synthetic-fixture',%s,now()+interval '1 day',1)""",
            (pid,str(uuid4())))
        c.execute("""INSERT INTO bnb_travel_jurisdiction_policy
            (jurisdiction_id,decision,issuer,proof_jti,effective_at,expires_at,revision)
            VALUES ('FIXTURE_ONLY','allowed','synthetic-fixture',%s,
                    now()-interval '1 hour',now()+interval '1 day',1)
            ON CONFLICT(jurisdiction_id) DO NOTHING""",(str(uuid4()),))
        c.execute("""INSERT INTO bnb_compliance_eligibility
            (property_id,jurisdiction_id,decision,license_reference,minimum_guest_age,
             identity_required,issuer,proof_jti,revision,property_version,effective_at,expires_at)
            VALUES (%s,'FIXTURE_ONLY','allowed','synthetic-fixture-license',NULL,
                    false,'synthetic-fixture',%s,1,1,
                    now()-interval '1 hour',now()+interval '1 day')""",
            (pid,str(uuid4())))
    yield pid,headers
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("DELETE FROM bnb_outbox WHERE payload->>'hold_id' IN (SELECT id::text FROM bnb_hold WHERE property_id=%s)",(pid,))
        c.execute("DELETE FROM bnb_request_dedupe WHERE actor=%s",(guest_subject,))
        c.execute("DELETE FROM bnb_reservation WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_booking_policy WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_hold WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_price_quote WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_rate_plan WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_listing_policy WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_compliance_eligibility WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_travel_place_binding WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_property WHERE id=%s",(pid,))
        if session_headers is None:
            c.execute("DELETE FROM bnb_identity_session WHERE subject=%s",(guest_subject,))
            c.execute("DELETE FROM bnb_account WHERE subject=%s",(guest_subject,))

def auth(headers,subject="guest-fixture",role="guest"):
    return dict(headers)

def payload(pid):
    start=(datetime.now(timezone.utc)+timedelta(days=8)).replace(microsecond=0)
    return {"property_id":str(pid),"start":start.isoformat(),"end":(start+timedelta(days=2)).isoformat(),
            "units":1,"policy_snapshot":"fixture policy v1"}


def make_bnb25_hold(pid,headers,nonce,hold_key):
    """Build a real immutable local quote and quote-bound hold for lifecycle tests."""
    from zoneinfo import ZoneInfo
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_listing_policy
            (property_id,house_rules,cancellation_policy,timezone_id,min_nights)
            VALUES (%s,'Quiet hours','Fixture cancellation policy','America/Regina',1)
            ON CONFLICT(property_id) DO NOTHING""",(pid,))
        c.execute("""INSERT INTO bnb_rate_plan(property_id,cleaning_minor)
            VALUES (%s,100) ON CONFLICT(property_id) DO NOTHING""",(pid,))
    checkin=(datetime.now(ZoneInfo("America/Regina"))+timedelta(days=11)).date()
    quote=client.post("/v1/bnb/quotes",headers=headers,json={
        "property_id":str(pid),"checkin":checkin.isoformat(),
        "checkout":(checkin+timedelta(days=2)).isoformat(),"nonce":nonce,"units":1})
    assert quote.status_code==201,quote.text
    row=quote.json()
    return client.post("/v1/bnb/holds",json={
        "property_id":str(pid),"quote_id":row["id"],"start":row["start"],
        "end":row["end"],"units":1,"policy_snapshot":row["policy_snapshot_text"]},
        headers={**headers,"idempotency-key":hold_key})


def test_forged_identity_fails(fixture_property):
    pid,secret=fixture_property
    headers={"x-authenticated-subject":"other-guest"}
    headers["idempotency-key"]="forged-id-123"
    response=client.post("/v1/bnb/holds",headers=headers,json=payload(pid))
    assert response.status_code==401

def test_idempotency_and_capacity(fixture_property):
    pid,secret=fixture_property
    request=payload(pid);headers={**auth(secret),"idempotency-key":"same-hold-key-0001"}
    first=client.post("/v1/bnb/holds",json=request,headers=headers)
    assert first.status_code==201,first.text
    again=client.post("/v1/bnb/holds",json=request,headers=headers)
    assert again.status_code==201 and again.json()==first.json()
    altered=dict(request,units=2)
    reused=client.post("/v1/bnb/holds",json=altered,headers=headers)
    assert reused.status_code==409 and reused.json()["detail"]=="IDEMPOTENCY_CONFLICT"
    full=client.post("/v1/bnb/holds",json=request,headers={**auth(secret),"idempotency-key":"different-key-0002"})
    assert full.status_code==409 and full.json()["detail"]=="CAPACITY_EXHAUSTED"

def test_parallel_holds_cannot_overbook(fixture_property):
    pid,secret=fixture_property
    request=payload(pid)
    def send(i):
        return client.post("/v1/bnb/holds",json=request,
                           headers={**auth(secret),"idempotency-key":f"parallel-key-{i:04d}"})
    with ThreadPoolExecutor(max_workers=5) as pool:
        results=list(pool.map(send,range(5)))
    assert sum(x.status_code==201 for x in results)==1,[r.status_code for r in results]
    assert sum(x.status_code==409 for x in results)==4


def test_independent_http_clients_share_postgresql_capacity_lock(fixture_property):
    """Separate HTTP test clients, concurrent DB connections, one capacity slot."""
    pid,headers=fixture_property
    request=payload(pid)
    clients=[TestClient(api.app) for _ in range(8)]
    def send(i):
        return clients[i].post("/v1/bnb/holds",json=request,
            headers={**headers,"idempotency-key":f"independent-client-{i:03d}"})
    with ThreadPoolExecutor(max_workers=8) as executor:
        outcomes=list(executor.map(send,range(8)))
    assert sorted(x.status_code for x in outcomes)==[201]+[409]*7
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as connection:
        allocated=connection.execute("SELECT COALESCE(SUM(units),0) FROM bnb_hold WHERE property_id=%s",
                                     (pid,)).fetchone()[0]
        assert allocated==1


def test_two_actual_server_processes_share_postgres_lock(fixture_property):
    """Two distinct uvicorn OS processes race on one PostgreSQL capacity slot."""
    import subprocess
    import sys
    import socket
    import urllib.request
    import urllib.error
    import json
    pid,headers=fixture_property
    def free_port():
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            return sock.getsockname()[1]
    ports=[free_port(),free_port()]
    processes=[]
    service_dir=str(Path(__file__).resolve().parents[1])
    try:
        for port in ports:
            processes.append(subprocess.Popen([sys.executable,"-m","uvicorn","api:app",
                "--host","127.0.0.1","--port",str(port)],
                cwd=service_dir,env=os.environ.copy(),stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL))
        for port in ports:
            for attempt in range(60):
                try:
                    with urllib.request.urlopen(f"http://127.0.0.1:{port}/health/ready",timeout=1) as ready:
                        if ready.status==200:break
                except (OSError,urllib.error.URLError):
                    time.sleep(.2)
            else:pytest.fail(f"uvicorn instance on {port} not ready")
        body=json.dumps(payload(pid)).encode()
        def send(i):
            request=urllib.request.Request(
                f"http://127.0.0.1:{ports[i%2]}/v1/bnb/holds",data=body,
                headers={**headers,"idempotency-key":f"multiproc-lock-{i:03d}",
                         "content-type":"application/json"},method="POST")
            try:
                with urllib.request.urlopen(request,timeout=20) as response:return response.status
            except urllib.error.HTTPError as error:return error.code
        with ThreadPoolExecutor(max_workers=8) as executor:
            outcomes=list(executor.map(send,range(8)))
        assert sorted(outcomes)==[201]+[409]*7,outcomes
    finally:
        for process in processes:
            process.terminate()
        for process in processes:
            try:process.wait(timeout=5)
            except subprocess.TimeoutExpired:process.kill();process.wait()


def test_unit_specific_capacity_and_cross_unit_isolation(fixture_property):
    pid,headers=fixture_property
    unit_a,unit_b=uuid4(),uuid4()
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("UPDATE bnb_property SET capacity=3 WHERE id=%s",(pid,))
        c.execute("INSERT INTO bnb_unit(id,property_id,label,quantity) VALUES (%s,%s,'Cabin A',1),(%s,%s,'Cabin B',2)",
                  (unit_a,pid,unit_b,pid))
    try:
        base=payload(pid)
        assert client.post("/v1/bnb/holds",json=base,
            headers={**headers,"idempotency-key":"unit-missing-0001"}).status_code==422
        first=client.post("/v1/bnb/holds",json={**base,"unit_id":str(unit_a)},
            headers={**headers,"idempotency-key":"unit-a-first-0001"})
        assert first.status_code==201,first.text
        full=client.post("/v1/bnb/holds",json={**base,"unit_id":str(unit_a)},
            headers={**headers,"idempotency-key":"unit-a-full-00002"})
        assert full.status_code==409 and full.json()["detail"]=="CAPACITY_EXHAUSTED"
        second=client.post("/v1/bnb/holds",json={**base,"unit_id":str(unit_b),"units":2},
            headers={**headers,"idempotency-key":"unit-b-second-0001"})
        assert second.status_code==201,second.text
        third=client.post("/v1/bnb/holds",json={**base,"unit_id":str(unit_b)},
            headers={**headers,"idempotency-key":"unit-b-overbook-001"})
        assert third.status_code==409
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            rows=c.execute("SELECT unit_id,SUM(units) FROM bnb_hold WHERE property_id=%s GROUP BY unit_id",
                           (pid,)).fetchall()
            assert {str(unit):count for unit,count in rows}=={str(unit_a):1,str(unit_b):2}
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_outbox WHERE payload->>'hold_id' IN (SELECT id::text FROM bnb_hold WHERE property_id=%s)",(pid,))
            c.execute("DELETE FROM bnb_hold WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_unit WHERE property_id=%s",(pid,))


def test_bnb23_peak_concurrent_quantity_half_open_boundaries():
    start=datetime(2027,1,10,tzinfo=timezone.utc)
    end=start+timedelta(days=4)
    intervals=[
        (start,start+timedelta(days=2),2),
        (start+timedelta(days=2),end,2),
    ]
    assert api.peak_occupied_units(intervals,start,end)==2
    assert api.peak_occupied_units(intervals,start+timedelta(days=1),
                                   start+timedelta(days=3))==2
    assert api.peak_occupied_units([
        (start,start+timedelta(days=3),1),
        (start+timedelta(days=1),end,2),
    ],start,end)==3
    assert api.peak_occupied_units([(end,end+timedelta(days=1),5)],start,end)==0


def test_bnb23_dst_fold_gap_and_local_date():
    from calendar_engine import strict_local_instant,local_stay_window
    with pytest.raises(ValueError,match="NONEXISTENT_LOCAL_TIME"):
        strict_local_instant(datetime(2027,3,14,2,30),"America/New_York")
    with pytest.raises(ValueError,match="AMBIGUOUS_LOCAL_TIME"):
        strict_local_instant(datetime(2027,11,7,1,30),"America/New_York")
    earlier=strict_local_instant(datetime(2027,11,7,1,30),"America/New_York",fold=0)
    later=strict_local_instant(datetime(2027,11,7,1,30),"America/New_York",fold=1)
    assert later-earlier==timedelta(hours=1)
    from datetime import date
    a,z,nights=local_stay_window(date(2027,3,13),date(2027,3,15),"America/New_York")
    assert nights==2 and z>a
    with pytest.raises(ValueError,match="MINIMUM_NIGHTS"):
        local_stay_window(date(2027,3,15),date(2027,3,15),"America/New_York")


def test_bnb23_public_availability_partial_closure_release_and_privacy(fixture_property):
    pid,headers=fixture_property
    uid=uuid4()
    request=payload(pid)
    start=datetime.fromisoformat(request["start"])
    end=datetime.fromisoformat(request["end"])
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("UPDATE bnb_property SET capacity=3,private_address='never return this' WHERE id=%s",(pid,))
        c.execute("INSERT INTO bnb_unit(id,property_id,label,quantity) VALUES (%s,%s,'Suite A',3)",(uid,pid))
        c.execute("""INSERT INTO bnb_block(id,property_id,unit_id,period,reason,quantity)
            VALUES (%s,%s,%s,tstzrange(%s,%s,'[)'),'Partial closure',1)""",
            (uuid4(),pid,uid,start,end))
    try:
        route="/v1/bnb/availability"
        params={"property_id":str(pid),"start":request["start"],"end":request["end"]}
        preview=client.get(route,params=params)
        assert preview.status_code==200,preview.text
        assert preview.json()["units"][0]["available"]==2
        assert "never return this" not in preview.text
        hold=client.post("/v1/bnb/holds",headers={**headers,"idempotency-key":"availability-2.3-001"},
            json={**request,"unit_id":str(uid),"units":2})
        assert hold.status_code==201,hold.text
        assert client.get(route,params=params).json()["units"][0]["available"]==0
        overbook=client.post("/v1/bnb/holds",headers={**headers,"idempotency-key":"availability-2.3-002"},
            json={**request,"unit_id":str(uid),"units":1})
        assert overbook.status_code==409
        released=client.post("/v1/bnb/holds/"+hold.json()["id"]+"/release",headers=headers)
        assert released.status_code==200
        assert client.post("/v1/bnb/holds/"+hold.json()["id"]+"/release",headers=headers).status_code==200
        assert client.get(route,params=params).json()["units"][0]["available"]==2
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_property SET status='draft' WHERE id=%s",(pid,))
        assert client.get(route,params=params).status_code==404
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_block WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_outbox WHERE payload->>'hold_id' IN (SELECT id::text FROM bnb_hold WHERE property_id=%s)",(pid,))
            c.execute("DELETE FROM bnb_hold WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_unit WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb23_calendar_sync_has_no_self_provisioned_authority(fixture_property):
    pid,headers=fixture_property
    request=payload(pid)
    body={"property_id":str(pid),"unit_id":str(uuid4()),"source_id":"source-1",
          "external_event_id":"event-1","source_updated_at":datetime.now(timezone.utc).isoformat(),
          "start":request["start"],"end":request["end"],"quantity":1}
    assert client.post("/v1/bnb/internal/calendar/import",json=body).status_code==401
    no_issuer=client.post("/v1/bnb/internal/calendar/import",
        json=body,headers={"x-calendar-sync-proof":"forged"})
    assert no_issuer.status_code==503


def test_bnb23_authorized_calendar_sync_replay_stale_and_availability(fixture_property,monkeypatch):
    pid,headers=fixture_property
    key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://calendar-authority.test.invalid"
    monkeypatch.setenv("BNB_CALENDAR_SYNC_ISSUER",issuer)
    monkeypatch.setenv("BNB_CALENDAR_SYNC_AUDIENCE","bnb-calendar")
    monkeypatch.setenv("BNB_CALENDAR_SYNC_PUBLIC_KEY_PEM",
        key.public_key().public_bytes(Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    uid=uuid4()
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_unit(id,property_id,label,quantity) VALUES (%s,%s,'Suite',1)",(uid,pid))
    start=datetime.fromisoformat(payload(pid)["start"])
    body={"property_id":str(pid),"unit_id":str(uid),
          "source_id":"partner-calendar-01","external_event_id":"event-busy-01",
          "source_updated_at":datetime.now(timezone.utc).isoformat(),
          "start":start.isoformat(),"end":(start+timedelta(days=2)).isoformat(),"quantity":1}
    from pydantic import BaseModel
    payload_digest=hashlib.sha256(api.CalendarSyncInput(**body).model_dump_json().encode()).hexdigest()
    now=int(time.time())
    proof=jwt.encode({"iss":issuer,"aud":"bnb-calendar","sub":"external-reviewer",
        "purpose":"calendar-import","jti":"calendar-"+str(uuid4()),
        "iat":now,"nbf":now,"exp":now+120,
        "property_id":str(pid),"unit_id":str(uid),"source_id":body["source_id"],
        "external_event_id":body["external_event_id"],"payload_hash":payload_digest},key,algorithm="RS256")
    try:
        route="/v1/bnb/internal/calendar/import"
        accepted=client.post(route,json=body,headers={"x-calendar-sync-proof":proof})
        assert accepted.status_code==202,accepted.text
        assert accepted.json()["booking_authority"] is False
        repeated=client.post(route,json=body,headers={"x-calendar-sync-proof":proof})
        assert repeated.status_code==409
        view=client.get("/v1/bnb/availability",params={
            "property_id":str(pid),"start":body["start"],"end":body["end"]})
        assert view.status_code==200 and view.json()["units"][0]["available"]==0
        forged=client.post(route,json={**body,"unit_id":str(uuid4())},
                           headers={"x-calendar-sync-proof":proof})
        assert forged.status_code==403
        tampered=client.post(route,json={**body,"quantity":2},
            headers={"x-calendar-sync-proof":proof})
        assert tampered.status_code==403
        stale=client.post(route,json={**body,"source_updated_at":(
            datetime.now(timezone.utc)-timedelta(days=3)).isoformat()},
            headers={"x-calendar-sync-proof":proof})
        assert stale.status_code==403
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_calendar_sync_event WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_unit WHERE property_id=%s",(pid,))


def test_bnb23_expiry_idempotency_and_capacity_recovery(fixture_property):
    pid,headers=fixture_property
    data=payload(pid)
    key="bnb23-expiry-0001"
    created=client.post("/v1/bnb/holds",json=data,
                        headers={**headers,"idempotency-key":key})
    assert created.status_code==201,created.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("UPDATE bnb_hold SET expires_at=now()-interval '1 second' WHERE id=%s",
                  (created.json()["id"],))
    replay=client.post("/v1/bnb/holds",json=data,
                       headers={**headers,"idempotency-key":key})
    assert replay.status_code==201 and replay.json()["status"]=="expired"
    assert client.post("/v1/bnb/holds/"+created.json()["id"]+"/release",
                       headers=headers).status_code==409
    preview=client.get("/v1/bnb/availability",params={
        "property_id":str(pid),"start":data["start"],"end":data["end"]})
    assert preview.status_code==200 and preview.json()["units"][0]["available"]==1
    next_hold=client.post("/v1/bnb/holds",json=data,
                          headers={**headers,"idempotency-key":"bnb23-expiry-0002"})
    assert next_hold.status_code==201
    conflict=client.post("/v1/bnb/holds",json={**data,"units":2},
                         headers={**headers,"idempotency-key":"bnb23-expiry-0002"})
    assert conflict.status_code==409


def test_bnb23_policy_minimum_nights_guest_and_hold(fixture_property):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_listing_policy
            (property_id,house_rules,cancellation_policy,timezone_id,min_nights)
            VALUES (%s,'quiet hours','flexible','America/Regina',3)""",(pid,))
    try:
        d=payload(pid)
        short=client.post("/v1/bnb/holds",json=d,
            headers={**headers,"idempotency-key":"min-night-policy-001"})
        assert short.status_code==422
        assert short.json()["detail"]=="MINIMUM_STAY_NOT_MET"
        from zoneinfo import ZoneInfo
        local=(datetime.now(ZoneInfo("America/Regina"))+timedelta(days=12)).date()
        one=client.get("/v1/bnb/availability/local",params={
            "property_id":str(pid),"checkin":local.isoformat(),
            "checkout":(local+timedelta(days=1)).isoformat()})
        assert one.status_code==422
        three=client.get("/v1/bnb/availability/local",params={
            "property_id":str(pid),"checkin":local.isoformat(),
            "checkout":(local+timedelta(days=3)).isoformat()})
        assert three.status_code==200,three.text
        assert three.json()["nights"]==3 and three.json()["min_nights"]==3
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_listing_policy WHERE property_id=%s",(pid,))


def test_bnb24_integer_pricing_rounding_and_bounds():
    from pricing import quote_breakdown
    from datetime import date
    v=quote_breakdown(date(2027,1,1),date(2027,1,4),2,1001,
        [{"start":"2027-01-02","end":"2027-01-03","nightly_minor":2500}],
        300,750,1000,100,1)
    assert v["nightly_rates_minor"]==[1001,2500,1001]
    assert v["subtotal_minor"]==9004
    assert v["discount_minor"]==900
    assert v["taxable_minor"]==8504
    assert v["tax_minor"]==638
    assert v["total_minor"]==9142
    with pytest.raises(ValueError):
        quote_breakdown(date(2027,1,1),date(2027,1,2),1,10**16,[],0,0,0)
    with pytest.raises(ValueError):
        quote_breakdown(date(2027,1,1),date(2027,1,2),1,100,
            [{"start":"2027-01-01","end":"2027-01-03","nightly_minor":200},
             {"start":"2027-01-01","end":"2027-01-04","nightly_minor":300}],0,0,0)


def test_bnb24_immutable_quote_expiry_policy_and_nonce(fixture_property):
    pid,headers=fixture_property
    from zoneinfo import ZoneInfo
    start=(datetime.now(ZoneInfo("America/Regina"))+timedelta(days=11)).date()
    plan={"property_id":str(pid),"checkin":start.isoformat(),
        "checkout":(start+timedelta(days=3)).isoformat(),
        "units":1,"nonce":"quote-repeat-0001"}
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_listing_policy
            (property_id,house_rules,cancellation_policy,timezone_id,min_nights)
            VALUES (%s,'Quiet after 10','Refund policy A','America/Regina',2)""",(pid,))
        c.execute("""INSERT INTO bnb_rate_plan
            (property_id,cleaning_minor,service_minor,tax_bps,discount_bps)
            VALUES (%s,150,10,500,1000)""",(pid,))
    try:
        too_low=client.post("/v1/bnb/quotes",json={
            **plan,"nonce":"quote-low-max-0001","payer_max_minor":1},headers=headers)
        assert too_low.status_code==409
        assert too_low.json()["detail"]=="PAYER_MAX_EXCEEDED"
        malformed=client.post("/v1/bnb/quotes",json={
            **plan,"property_id":"not-a-uuid","nonce":"malformed-quote-0001"},headers=headers)
        assert malformed.status_code==422
        assert client.get("/v1/bnb/quotes/not-a-uuid",headers=headers).status_code==422
        quoted=client.post("/v1/bnb/quotes",json=plan,headers=headers)
        assert quoted.status_code==201,quoted.text
        uid=quoted.json()["id"]
        assert quoted.json()["calculation"]["nights"]==3
        assert quoted.json()["policy_snapshot"]["house_rules"]=="Quiet after 10"
        canonical=__import__("json").dumps(quoted.json()["policy_snapshot"],
            sort_keys=True,separators=(",",":"))
        assert hashlib.sha256(canonical.encode()).hexdigest()==quoted.json()["snapshot_sha256"]
        assert quoted.json()["currency"]=="CAD"
        assert quoted.json()["financial_finality"] is False
        again=client.post("/v1/bnb/quotes",json=plan,headers=headers)
        assert again.status_code==201 and again.json()["id"]==uid
        altered=client.post("/v1/bnb/quotes",json={**plan,"units":2},headers=headers)
        assert altered.status_code==409
        assert client.get("/v1/bnb/quotes/"+uid).status_code==401
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_rate_plan SET cleaning_minor=999,version=version+1 WHERE property_id=%s",(pid,))
            c.execute("UPDATE bnb_listing_policy SET house_rules='Changed rules' WHERE property_id=%s",(pid,))
            saved=c.execute("SELECT policy_snapshot,calculation FROM bnb_price_quote WHERE id=%s",(uid,)).fetchone()
            assert saved[0]["house_rules"]=="Quiet after 10"
            assert saved[1]["cleaning_minor"]==150
            c.execute("UPDATE bnb_price_quote SET expires_at=now()-interval '1 second' WHERE id=%s",(uid,))
        assert client.get("/v1/bnb/quotes/"+uid,headers=headers).json()["status"]=="expired"
        assert client.post("/v1/bnb/quotes",json=plan,headers=headers).json()["status"]=="expired"
        alternate={**plan,"nonce":"quote-revocable-0001"}
        newer=client.post("/v1/bnb/quotes",json=alternate,headers=headers)
        assert newer.status_code==201,newer.text
        revoked=client.post("/v1/bnb/quotes/"+newer.json()["id"]+"/revoke",headers=headers)
        assert revoked.status_code==200 and revoked.json()["status"]=="revoked"
        assert client.post("/v1/bnb/quotes/"+newer.json()["id"]+"/revoke",headers=headers).status_code==200
        assert client.get("/v1/bnb/quotes/"+newer.json()["id"],headers=headers).json()["status"]=="revoked"
        assert client.post("/v1/bnb/quotes",json=alternate,headers=headers).json()["status"]=="revoked"
        assert client.post("/v1/bnb/quotes/"+uid+"/revoke",headers=headers).status_code==409

    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_price_quote WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))
            c.execute("DELETE FROM bnb_rate_plan WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_listing_policy WHERE property_id=%s",(pid,))


def test_bnb24_quote_bound_hold_uses_exact_total_and_rejects_reuse(fixture_property):
    pid,headers=fixture_property
    from zoneinfo import ZoneInfo
    beginning=(datetime.now(ZoneInfo("America/Regina"))+timedelta(days=10)).date()
    request={"property_id":str(pid),"checkin":beginning.isoformat(),
             "checkout":(beginning+timedelta(days=2)).isoformat(),
             "nonce":"quoted-hold-00001","units":1}
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_listing_policy
            (property_id,house_rules,cancellation_policy,timezone_id,min_nights)
            VALUES (%s,'Keep quiet','Firm cancellations','America/Regina',1)""",(pid,))
        c.execute("""INSERT INTO bnb_rate_plan
            (property_id,cleaning_minor,service_minor,tax_bps,discount_bps)
            VALUES (%s,1000,200,1000,0)""",(pid,))
    try:
        q=client.post("/v1/bnb/quotes",headers=headers,json=request)
        assert q.status_code==201,q.text
        qid=q.json()["id"]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            row=c.execute("""SELECT lower(period),upper(period),policy_snapshot FROM bnb_price_quote
                WHERE id=%s""",(qid,)).fetchone()
        window={"property_id":str(pid),"start":row[0].isoformat(),
                "end":row[1].isoformat(),"units":1,
                "policy_snapshot":__import__("json").dumps(row[2],sort_keys=True,separators=(",",":"))}
        assert client.post("/v1/bnb/holds",headers={**headers,"idempotency-key":"without-quote-0001"},
                           json=window).status_code==422
        assert client.post("/v1/bnb/holds",headers={**headers,"idempotency-key":"bad-policy-00001"},
                           json={**window,"quote_id":qid,"policy_snapshot":"forged"}).status_code==409
        accepted=client.post("/v1/bnb/holds",headers={**headers,"idempotency-key":"quote-hold-000001"},
                           json={**window,"quote_id":qid})
        assert accepted.status_code==201,accepted.text
        assert accepted.json()["total_minor"]==q.json()["calculation"]["total_minor"]
        assert accepted.json()["total_minor"]>2000
        another=client.post("/v1/bnb/holds",headers={**headers,"idempotency-key":"quote-hold-000002"},
                            json={**window,"quote_id":qid})
        assert another.status_code==409
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT quote_id FROM bnb_hold WHERE id=%s",
                             (accepted.json()["id"],)).fetchone()[0]==__import__("uuid").UUID(qid)
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_outbox WHERE payload->>'hold_id' IN (SELECT id::text FROM bnb_hold WHERE property_id=%s)",(pid,))
            c.execute("DELETE FROM bnb_hold WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_price_quote WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))
            c.execute("DELETE FROM bnb_rate_plan WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_listing_policy WHERE property_id=%s",(pid,))


def test_bnb24_concurrent_quote_same_guest_nonce_is_single_immutable_row(fixture_property):
    from concurrent.futures import ThreadPoolExecutor
    from zoneinfo import ZoneInfo
    pid,headers=fixture_property
    start=(datetime.now(ZoneInfo("America/Regina"))+timedelta(days=12)).date()
    payload={"property_id":str(pid),"checkin":start.isoformat(),
             "checkout":(start+timedelta(days=2)).isoformat(),
             "units":1,"nonce":"parallel-quote-0001"}
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_listing_policy
            (property_id,house_rules,cancellation_policy,timezone_id,min_nights)
            VALUES (%s,'Quiet','Refund policy','America/Regina',1)""",(pid,))
        c.execute("""INSERT INTO bnb_rate_plan(property_id,cleaning_minor)
            VALUES (%s,150)""",(pid,))
    try:
        def send(_):
            return client.post("/v1/bnb/quotes",json=payload,headers=headers)
        with ThreadPoolExecutor(max_workers=8) as pool:
            results=list(pool.map(send,range(8)))
        assert all(x.status_code==201 for x in results),[x.text for x in results]
        assert len({x.json()["id"] for x in results})==1
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT COUNT(*) FROM bnb_price_quote WHERE property_id=%s",
                             (pid,)).fetchone()[0]==1
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_price_quote WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))
            c.execute("DELETE FROM bnb_rate_plan WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_listing_policy WHERE property_id=%s",(pid,))


def test_bnb25_request_withdraw_idempotency_and_capability(fixture_property):
    pid,headers=fixture_property
    hold=make_bnb25_hold(pid,headers,"bnb25-quote-0001","bnb25-hold-0001")
    assert hold.status_code==201,hold.text
    route="/v1/bnb/booking-requests"
    body={"hold_id":hold.json()["id"],"request_type":"request"}
    sent=client.post(route,json=body,headers={**headers,"idempotency-key":"bnb25-request-0001"})
    assert sent.status_code==201,sent.text
    assert sent.json()["state"]=="requested"
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        window=c.execute("""SELECT r.deadline,h.expires_at FROM bnb_booking_request r
            JOIN bnb_hold h ON h.id=r.hold_id WHERE r.id=%s""",
            (sent.json()["id"],)).fetchone()
    assert window[0]==window[1]
    assert client.post("/v1/bnb/holds/"+hold.json()["id"]+"/release",headers=headers).status_code==409
    again=client.post(route,json=body,headers={**headers,"idempotency-key":"bnb25-request-0001"})
    assert again.status_code==201 and again.json()["id"]==sent.json()["id"]
    collision=client.post(route,json={**body,"request_type":"instant"},
        headers={**headers,"idempotency-key":"bnb25-request-0001"})
    assert collision.status_code==409
    assert client.get(route+"/"+sent.json()["id"]).status_code==401
    assert client.post(route+"/"+sent.json()["id"]+"/accept",headers=headers).status_code==404
    abandoned=client.post(route+"/"+sent.json()["id"]+"/withdraw",headers=headers)
    assert abandoned.status_code==200 and abandoned.json()["state"]=="withdrawn"
    assert client.post(route+"/"+sent.json()["id"]+"/withdraw",headers=headers).status_code==409
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",
                         (hold.json()["id"],)).fetchone()[0]=="cancelled"
        assert c.execute("SELECT COUNT(*) FROM bnb_reservation WHERE property_id=%s",
                         (pid,)).fetchone()[0]==0
        c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb25_instant_eligibility_pending_payment_and_cancel(fixture_property):
    pid,headers=fixture_property
    first=make_bnb25_hold(pid,headers,"bnb25-quote-instant","bnb25-instant-hold")
    assert first.status_code==201
    body={"hold_id":first.json()["id"],"request_type":"instant"}
    assert client.post("/v1/bnb/booking-requests",json=body,
        headers={**headers,"idempotency-key":"bnb25-instant-disabled"}).status_code==403
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",
                  (pid,))
    try:
        accepted=client.post("/v1/bnb/booking-requests",json=body,
            headers={**headers,"idempotency-key":"bnb25-instant-allowed"})
        assert accepted.status_code==201,accepted.text
        assert accepted.json()["state"]=="accepted" and not accepted.json()["confirmed"]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            row=c.execute("SELECT id,status,pay_proof_id FROM bnb_reservation WHERE property_id=%s",
                          (pid,)).fetchone()
        assert row[1]=="payment_pending" and row[2] is None
        detail=client.get("/v1/bnb/reservations/"+str(row[0]),headers=headers)
        assert detail.status_code==200 and not detail.json()["confirmed"]
        assert client.post("/v1/bnb/reservations/"+str(row[0])+"/modify",
                           headers=headers).status_code==409
        assert client.post("/v1/bnb/reservations/"+str(row[0])+"/expire",
                           headers=headers).status_code==409
        closed=client.post("/v1/bnb/reservations/"+str(row[0])+"/cancel",headers=headers)
        assert closed.status_code==200 and closed.json()["refund_status"]=="not_applicable"
        assert client.post("/v1/bnb/reservations/"+str(row[0])+"/cancel",
                           headers=headers).status_code==200
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",
                             (first.json()["id"],)).fetchone()[0]=="cancelled"
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_reservation WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_policy WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb25_independent_host_approval_decline_and_expiry(fixture_property,monkeypatch):
    pid,_=fixture_property
    private=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    monkeypatch.setenv("BNB_IDENTITY_PUBLIC_KEY_PEM",private.public_key().public_bytes(
        Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    issuer="https://identity.test.invalid"
    guest="guest25-"+str(uuid4())
    host="host25-"+str(uuid4())
    now=int(time.time())
    def bearer(subject):
        jti="session-"+str(uuid4())
        token=jwt.encode({"sub":subject,"iss":issuer,"aud":"420bnb",
            "iat":now,"nbf":now,"exp":now+300,"jti":jti},private,algorithm="RS256")
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("INSERT INTO bnb_account(subject) VALUES (%s)",(subject,))
            c.execute("""INSERT INTO bnb_identity_session
                (id,subject,issuer,issuer_session_id,expires_at)
                VALUES (%s,%s,%s,%s,now()+interval '5 minutes')""",
                (uuid4(),subject,issuer,jti))
        return {"authorization":"Bearer "+token}
    guest_headers=bearer(guest)
    host_headers=bearer(host)
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("UPDATE bnb_property SET host_subject=%s WHERE id=%s",(host,pid))
    def make_request(suffix):
        hold=make_bnb25_hold(pid,guest_headers,"bnb25-host-quote-"+suffix,"bnb25-host-hold-"+suffix)
        assert hold.status_code==201,hold.text
        req=client.post("/v1/bnb/booking-requests",json={
            "hold_id":hold.json()["id"],"request_type":"request"},headers={
            **guest_headers,"idempotency-key":"bnb25-host-req-"+suffix})
        assert req.status_code==201,req.text
        return hold.json()["id"],req.json()["id"]
    try:
        held,rid=make_request("a")
        assert client.post("/v1/bnb/booking-requests/"+rid+"/accept",
                           headers=guest_headers).status_code==404
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_property SET host_subject='transferred-owner' WHERE id=%s",(pid,))
        assert client.post("/v1/bnb/booking-requests/"+rid+"/accept",
                           headers=host_headers).status_code==404
        assert client.get("/v1/bnb/booking-requests/"+rid,headers=host_headers).status_code==404
        assert client.get("/v1/bnb/account/booking-requests",
            params={"role":"host"},headers=host_headers).json()==[]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_property SET host_subject=%s,status='suspended' WHERE id=%s",
                      (host,pid))
        assert client.post("/v1/bnb/booking-requests/"+rid+"/accept",
                           headers=host_headers).status_code==404
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_property SET status='published' WHERE id=%s",(pid,))
        accepted=client.post("/v1/bnb/booking-requests/"+rid+"/accept",
                             headers=host_headers)
        assert accepted.status_code==200 and accepted.json()["state"]=="accepted"
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            booking=c.execute("SELECT id,status FROM bnb_reservation WHERE booking_request_id=%s",
                              (rid,)).fetchone()
        assert booking[1]=="payment_pending"
        assert client.get("/v1/bnb/reservations/"+str(booking[0]),headers=host_headers).status_code==200
        assert client.post("/v1/bnb/booking-requests/"+rid+"/accept",
                           headers=host_headers).status_code==409
        assert client.post("/v1/bnb/reservations/"+str(booking[0])+"/cancel",
                           headers=guest_headers).status_code==200
        _,second=make_request("b")
        reject=client.post("/v1/bnb/booking-requests/"+second+"/decline",
                           headers=host_headers)
        assert reject.status_code==200 and reject.json()["state"]=="declined"
        _,third=make_request("c")
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_booking_request SET deadline=now()-interval '1 second' WHERE id=%s",
                      (third,))
        expired=client.post("/v1/bnb/booking-requests/"+third+"/accept",
                            headers=host_headers)
        assert expired.status_code==200 and expired.json()["state"]=="expired"
        assert client.get("/v1/bnb/booking-requests/"+third,headers=guest_headers).json()["state"]=="expired"
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_reservation WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_outbox WHERE payload->>'hold_id' IN (SELECT id::text FROM bnb_hold WHERE property_id=%s)",(pid,))
            c.execute("DELETE FROM bnb_hold WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_price_quote WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_rate_plan WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_listing_policy WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))
            c.execute("DELETE FROM bnb_identity_session WHERE subject IN (%s,%s)",(guest,host))
            c.execute("DELETE FROM bnb_account WHERE subject IN (%s,%s)",(guest,host))
            c.execute("UPDATE bnb_property SET host_subject='verified-host' WHERE id=%s",(pid,))


def test_bnb25_expired_pending_payment_releases_capacity_once(fixture_property):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",
                  (pid,))
    try:
        hold=make_bnb25_hold(pid,headers,"bnb25-expire-quote-1","bnb25-expire-hold-1")
        assert hold.status_code==201
        booking=client.post("/v1/bnb/booking-requests",json={
            "hold_id":hold.json()["id"],"request_type":"instant"},headers={
            **headers,"idempotency-key":"bnb25-expire-request-1"})
        assert booking.status_code==201
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            rid=c.execute("SELECT id FROM bnb_reservation WHERE booking_request_id=%s",
                          (booking.json()["id"],)).fetchone()[0]
            c.execute("UPDATE bnb_hold SET expires_at=now()-interval '2 seconds' WHERE id=%s",
                      (hold.json()["id"],))
        expired=client.post(f"/v1/bnb/reservations/{rid}/expire",headers=headers)
        assert expired.status_code==200,expired.text
        assert expired.json()["state"]=="expired" and not expired.json()["confirmed"]
        assert client.post(f"/v1/bnb/reservations/{rid}/expire",headers=headers).status_code==200
        assert client.post(f"/v1/bnb/reservations/{rid}/cancel",headers=headers).status_code==409
        view=client.get(f"/v1/bnb/reservations/{rid}",headers=headers)
        assert view.status_code==200 and view.json()["status"]=="expired"
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",
                             (hold.json()["id"],)).fetchone()[0]=="expired"
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_reservation WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_policy WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb25_legacy_unpriced_hold_does_not_grant_booking_authority(fixture_property):
    pid,headers=fixture_property
    held=client.post("/v1/bnb/holds",headers={
        **headers,"idempotency-key":"bnb25-legacy-hold"},json=payload(pid))
    assert held.status_code==201,held.text
    denied=client.post("/v1/bnb/booking-requests",headers={
        **headers,"idempotency-key":"bnb25-legacy-request"},
        json={"hold_id":held.json()["id"],"request_type":"request"})
    assert denied.status_code==409 and denied.json()["detail"]=="BOOKING_QUOTE_REQUIRED"
    assert client.post("/v1/bnb/holds/"+held.json()["id"]+"/release",
                       headers=headers).status_code==200


def test_bnb25_atomic_quote_based_reservation_replacement_and_replay(fixture_property):
    from zoneinfo import ZoneInfo
    pid,headers=fixture_property
    original=make_bnb25_hold(pid,headers,"bnb25-replace-quote-1",
                            "bnb25-replace-hold-1")
    assert original.status_code==201,original.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_booking_policy(property_id,instant_enabled)
            VALUES (%s,true)""",(pid,))
    old=client.post("/v1/bnb/booking-requests",json={
        "hold_id":original.json()["id"],"request_type":"instant"},
        headers={**headers,"idempotency-key":"bnb25-replace-req-1"})
    assert old.status_code==201,old.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        old_id=c.execute("SELECT id FROM bnb_reservation WHERE booking_request_id=%s",
                         (old.json()["id"],)).fetchone()[0]
    local=(datetime.now(ZoneInfo("America/Regina"))+timedelta(days=18)).date()
    new_quote=client.post("/v1/bnb/quotes",json={
        "property_id":str(pid),"checkin":local.isoformat(),
        "checkout":(local+timedelta(days=3)).isoformat(),
        "nonce":"bnb25-replace-quote-2"},headers=headers)
    assert new_quote.status_code==201,new_quote.text
    path=f"/v1/bnb/reservations/{old_id}/replace"
    body={"new_quote_id":new_quote.json()["id"],"request_type":"instant"}
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        dates=c.execute("SELECT lower(period),upper(period) FROM bnb_price_quote WHERE id=%s",
                        (new_quote.json()["id"],)).fetchone()
        blocker=uuid4()
        c.execute("""INSERT INTO bnb_block(id,property_id,period,reason)
            VALUES (%s,%s,tstzrange(%s,%s,'[)'),'fixture-conflict')""",
            (blocker,pid,dates[0],dates[1]))
    failed=client.post(path,json=body,headers={
        **headers,"idempotency-key":"bnb25-replace-event-1"})
    assert failed.status_code==409
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        assert c.execute("SELECT status FROM bnb_reservation WHERE id=%s",
                         (old_id,)).fetchone()[0]=="payment_pending"
        assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",
                         (original.json()["id"],)).fetchone()[0]=="held"
        c.execute("DELETE FROM bnb_block WHERE id=%s",(blocker,))
    first=client.post(path,json=body,headers={
        **headers,"idempotency-key":"bnb25-replace-event-1"})
    assert first.status_code==201,first.text
    assert first.json()["original_reservation_state"]=="cancelled"
    assert first.json()["state"]=="accepted" and first.json()["confirmed"] is False
    replay=client.post(path,json=body,headers={
        **headers,"idempotency-key":"bnb25-replace-event-1"})
    assert replay.status_code==201 and replay.json()==first.json()
    altered=client.post(path,json={**body,"request_type":"request"},headers={
        **headers,"idempotency-key":"bnb25-replace-event-1"})
    assert altered.status_code==409
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        assert c.execute("SELECT status FROM bnb_reservation WHERE id=%s",
                         (old_id,)).fetchone()[0]=="cancelled"
        assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",
                         (original.json()["id"],)).fetchone()[0]=="cancelled"
        newhold=c.execute("SELECT status,quote_id FROM bnb_hold WHERE id=%s",
                          (first.json()["hold_id"],)).fetchone()
        assert newhold[0]=="held"
        assert str(newhold[1])==new_quote.json()["id"]
        assert c.execute("""SELECT COUNT(*) FROM bnb_reservation
            WHERE booking_request_id=%s AND status='payment_pending'""",
            (first.json()["replacement_request_id"],)).fetchone()[0]==1


@pytest.mark.parametrize('late_finality',[False,True],ids=['normal','expired-reallocated'])
def test_bnb26_fail_closed_unprovisioned_pay_and_signed_finality(fixture_property,monkeypatch,late_finality):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",(pid,))
    hold=make_bnb25_hold(pid,headers,"bnb26-quote-00001","bnb26-held-00001")
    assert hold.status_code==201,hold.text
    sent=client.post("/v1/bnb/booking-requests",headers={
        **headers,"idempotency-key":"bnb26-booking-00001"},json={
        "hold_id":hold.json()["id"],"request_type":"instant"})
    assert sent.status_code==201,sent.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        row=c.execute("""SELECT r.id,r.quote_id,q.calculation,p.currency,
            r.guest_subject,p.host_subject FROM bnb_reservation r
            JOIN bnb_price_quote q ON q.id=r.quote_id
            JOIN bnb_property p ON p.id=r.property_id WHERE r.booking_request_id=%s""",
            (sent.json()["id"],)).fetchone()
    reservation_id,quote_id,calc,currency,guest,host=row
    body={"reservation_id":str(reservation_id),"quote_id":str(quote_id),
          "merchant_id":"merchant-fixture","payout_controller":"controller-fixture",
          "chain_id":420,"asset":"native:$420","asset_amount":"1000000000000000000",
          "pay_invoice_id":"invoice-bnb26-001",
          "pay_invoice_expires":(datetime.now(timezone.utc)+timedelta(minutes=10)).isoformat()}
    endpoint="/v1/bnb/internal/pay/intents"
    assert client.post(endpoint,json=body).status_code==401
    assert client.post(endpoint,json=body,headers={"x-pay-authority-proof":"invalid"}).status_code==503
    private=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://pay.test.invalid"
    monkeypatch.setenv("BNB_PAY_PUBLIC_KEY_PEM",private.public_key().public_bytes(
        Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    monkeypatch.setenv("BNB_PAY_ISSUER",issuer)
    monkeypatch.setenv("BNB_PAY_AUDIENCE","bnb-pay")
    def sign(model,purpose,extra=None):
        now=int(time.time())
        claims={"iss":issuer,"aud":"bnb-pay","sub":"pay-service-fixture",
            "iat":now,"nbf":now,"exp":now+120,"jti":str(uuid4()),
            "purpose":"pay-"+purpose,"authority":"420Pay",
            "registry_version":"test-registry-v1",
            "payload_hash":hashlib.sha256(model.model_dump_json().encode()).hexdigest(),
            **(extra or {})}
        return jwt.encode(claims,private,algorithm="RS256")
    model=api.PayIntentInput(**body)
    trust={"merchant_id":body["merchant_id"],"payout_controller":body["payout_controller"],
           "merchant_activated":True,"guest_subject":guest,"host_subject":host,
           "wallet_consent_verified":True,"wallet_consent_invoice_id":body["pay_invoice_id"],
           "wallet_consent_quote_id":str(quote_id),
           "wallet_consent_reservation_id":str(reservation_id),
           "quoted_minor":calc["total_minor"],"currency":currency,
           "chain_id":420,"asset":"native:$420","asset_amount":body["asset_amount"],
           "route_kind":"native_420","native_420_route_approved":True,
           "priced_asset_conversion_approved":True}
    try:
        bad=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"quoted_minor":1})})
        assert bad.status_code==409
        wrong_chain=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"chain_id":421})})
        assert wrong_chain.status_code==403
        unapproved=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"native_420_route_approved":False})})
        assert unapproved.status_code==403
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/payment").status_code==401
        before=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert before.status_code==200 and before.json()["payment_state"]=="unavailable"
        missing_consent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"wallet_consent_verified":False})})
        assert missing_consent.status_code==403
        wrong_consent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"wallet_consent_invoice_id":"foreign-invoice"})})
        assert wrong_consent.status_code==403
        intent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(model,"intent",trust)})
        assert intent.status_code==202,intent.text
        assert intent.json()["confirmed"] is False
        pending=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert pending.status_code==200 and pending.json()["payment_state"]=="pending"
        assert not pending.json()["wallet_execution_available"]
        intent_id=intent.json()["intent_id"]
        conflicting={**body,"pay_invoice_id":"different-pay-invoice-001"}
        mismatch=client.post(endpoint,json=conflicting,headers={"x-pay-authority-proof":sign(
            api.PayIntentInput(**conflicting),"intent",{**trust,
                "wallet_consent_invoice_id":conflicting["pay_invoice_id"]})})
        assert mismatch.status_code==409
        # Same invoice identifier with mutated immutable economic terms is not an idempotent replay.
        revised={**body,"asset_amount":"2000000000000000000"}
        revised_trust={**trust,"asset_amount":revised["asset_amount"]}
        changed=client.post(endpoint,json=revised,headers={"x-pay-authority-proof":sign(
            api.PayIntentInput(**revised),"intent",revised_trust)})
        assert changed.status_code==409,changed.text
        identical=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",trust)})
        assert identical.status_code==202 and identical.json()["intent_id"]==intent_id
        claims={"reservation_id":str(reservation_id),"intent_id":intent_id,
                "pay_invoice_id":body["pay_invoice_id"],"pay_payment_id":"pay-bnb26-001",
                "receipt_hash":"0x"+"a"*64,"chain_id":420,"asset":body["asset"],
                "asset_amount":body["asset_amount"],"merchant_id":body["merchant_id"],
                "payout_controller":body["payout_controller"],"finality":"FINALIZED"}
        proof=api.PayFinalityInput(**claims)
        no_finality=client.post("/v1/bnb/internal/pay/finality",json=claims,headers={
            "x-pay-authority-proof":sign(proof,"finality",{"chain_id":420,
                "asset":body["asset"],"payment_id":claims["pay_payment_id"]})})
        assert no_finality.status_code==403
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/receipt",headers=headers).status_code==404
        authorized={"finality_verified":True,"canonical_receipt":"fixture-block-log-proof",
                    "chain_id":420,"asset":body["asset"],
                    "payment_id":claims["pay_payment_id"]}
        if late_finality:
            with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
                original=c.execute("SELECT hold_id FROM bnb_reservation WHERE id=%s",(reservation_id,)).fetchone()[0]
                c.execute("UPDATE bnb_hold SET expires_at=clock_timestamp()-interval '1 second' WHERE id=%s",(original,))
            replacement=make_bnb25_hold(pid,headers,"r8-requote-"+str(uuid4()),"r8-reallocated-"+str(uuid4()))
            assert replacement.status_code==201,replacement.text
            result=client.post("/v1/bnb/internal/pay/finality",json=claims,
                headers={"x-pay-authority-proof":sign(proof,"finality",authorized)})
            assert result.status_code==202,result.text
            assert result.json()["state"]=="recovery_required" and not result.json()["confirmed"]
            repeat=client.post("/v1/bnb/internal/pay/finality",json=claims,
                headers={"x-pay-authority-proof":sign(proof,"finality",authorized)})
            assert repeat.status_code==202 and repeat.json()["replayed"]
            with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
                assert c.execute("SELECT status FROM bnb_reservation WHERE id=%s",(reservation_id,)).fetchone()==("recovery_required",)
                assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",(original,)).fetchone()[0]!="confirmed"
                assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",(replacement.json()["id"],)).fetchone()==("held",)
                assert c.execute("SELECT count(*) FROM bnb_pay_finality_event WHERE reservation_id=%s",(reservation_id,)).fetchone()==(1,)
            return
        result=client.post("/v1/bnb/internal/pay/finality",json=claims,
            headers={"x-pay-authority-proof":sign(proof,"finality",authorized)})
        assert result.status_code==202,result.text
        assert result.json()["confirmed"] is True
        assert client.get(f"/v1/bnb/reservations/{reservation_id}",
                          headers=headers).json()["confirmed"] is True
        checked=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert checked.status_code==200 and checked.json()["confirmed"] is True
        assert checked.json()["payment_id"]==claims["pay_payment_id"]
        canonical=client.get(f"/v1/bnb/reservations/{reservation_id}/receipt",headers=headers)
        assert canonical.status_code==200
        assert canonical.json()["receipt_hash"]==claims["receipt_hash"]
        assert canonical.json()["finality"]=="FINALIZED"
        assert canonical.json()["onchain_receipt_verified_by_bnb"] is False
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/receipt").status_code==401
        assert client.post(f"/v1/bnb/reservations/{reservation_id}/cancel",
                           headers=headers).status_code==409
        assert client.post(f"/v1/bnb/reservations/{reservation_id}/expire",
                           headers=headers).status_code==409
        repeated=client.post("/v1/bnb/internal/pay/finality",json=claims,headers={
            "x-pay-authority-proof":sign(proof,"finality",authorized)})
        assert repeated.status_code==202,repeated.text
        assert repeated.json()["replayed"] is False or repeated.json()["confirmed"] is True
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT COUNT(*) FROM bnb_pay_finality_event WHERE reservation_id=%s",
                             (reservation_id,)).fetchone()[0]==1
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_pay_finality_event WHERE reservation_id=%s",
                      (reservation_id,))
            c.execute("DELETE FROM bnb_pay_intent WHERE reservation_id=%s",(reservation_id,))
            c.execute("DELETE FROM bnb_reservation WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_policy WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb27_pay_owned_split_partial_refunds_and_payout_conservation(fixture_property,monkeypatch):
    """Synthetic Pay signer tests BnB's verifier, not a real 420Pay deployment."""
    pid,guest_headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",(pid,))
    hold=make_bnb25_hold(pid,guest_headers,"bnb27-quote-0001","bnb27-hold-0001")
    assert hold.status_code==201,hold.text
    req=client.post("/v1/bnb/booking-requests",json={
        "hold_id":hold.json()["id"],"request_type":"instant"},headers={
        **guest_headers,"idempotency-key":"bnb27-request-0001"})
    assert req.status_code==201,req.text
    rid=uuid4()
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        rid=c.execute("SELECT id FROM bnb_reservation WHERE booking_request_id=%s",
                      (req.json()["id"],)).fetchone()[0]
        qid=c.execute("SELECT quote_id FROM bnb_reservation WHERE id=%s",(rid,)).fetchone()[0]
        c.execute("""INSERT INTO bnb_pay_intent(id,reservation_id,quote_id,requester,
            merchant_id,payout_controller,chain_id,asset,asset_amount,settlement_currency,
            quoted_minor,pay_invoice_id,pay_invoice_expires,state,pay_payment_id,receipt_hash)
            VALUES (%s,%s,%s,'guest-fixture','merchant','controller',420,'native:$420',
            '1000','CAD',100,'invoice-bnb27',now()+interval '10 minutes',
            'finalized','payment-bnb27',%s)""",(uuid4(),rid,qid,"0x"+"f"*64))
        c.execute("UPDATE bnb_reservation SET status='confirmed',pay_proof_id='payment-bnb27' WHERE id=%s",(rid,))
        c.execute("UPDATE bnb_hold SET status='confirmed' WHERE id=%s",(hold.json()["id"],))
    private=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://pay-settlement.test.invalid"
    monkeypatch.setenv("BNB_PAY_PUBLIC_KEY_PEM",private.public_key().public_bytes(
        Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    monkeypatch.setenv("BNB_PAY_ISSUER",issuer)
    monkeypatch.setenv("BNB_PAY_AUDIENCE","bnb-pay")
    def signed(model,purpose,extra):
        now=int(time.time())
        claim={"iss":issuer,"aud":"bnb-pay","sub":"fixture-pay","jti":str(uuid4()),
            "iat":now,"nbf":now,"exp":now+120,"purpose":"pay-"+purpose,
            "authority":"420Pay","registry_version":"fixture-v1",
            "payload_hash":hashlib.sha256(model.model_dump_json().encode()).hexdigest(),
            "settlement_authority":"420Pay","economic_event_verified":True,**extra}
        return {"x-pay-authority-proof":jwt.encode(claim,private,algorithm="RS256")}
    split={"reservation_id":str(rid),"pay_payment_id":"payment-bnb27",
        "canonical_split_id":"split-bnb27","chain_id":420,"asset":"native:$420",
        "captured_amount":"1000","host_recipient":"host-wallet",
        "platform_recipient":"platform-wallet","developer_recipient":"dev-compensation-wallet",
        "host_amount":"700","platform_amount":"150","developer_amount":"50",
        "retained_amount":"100","policy_version":"governed-v1"}
    splitproof={"payment_id":"payment-bnb27","chain_id":420,
        "asset":"native:$420","canonical_split_id":"split-bnb27",
        "policy_version":"governed-v1","developer_recipient_approved":True}
    try:
        endpoint="/v1/bnb/internal/pay/settlement-splits"
        assert client.post(endpoint,json=split).status_code==401
        invalid=client.post(endpoint,json={**split,"developer_amount":"51"},
            headers=signed(api.SettlementSplitInput(**{**split,"developer_amount":"51"}),
                           "settlement-split",splitproof))
        assert invalid.status_code==422
        ok=client.post(endpoint,json=split,headers=signed(
            api.SettlementSplitInput(**split),"settlement-split",splitproof))
        assert ok.status_code==202,ok.text
        assert ok.json()["custody"] is False
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("""UPDATE bnb_hold SET period=tstzrange(
                now()-interval '3 days',now()-interval '2 days','[)')
                WHERE id=%s""",(hold.json()["id"],))
        assert client.post(endpoint,json=split,headers=signed(
            api.SettlementSplitInput(**split),"settlement-split",splitproof)).json()["replayed"]
        route="/v1/bnb/internal/pay/disbursements"
        def event(kind,amount,recipient,operation,state="reserved",event=None,receipt=None):
            body={"reservation_id":str(rid),"kind":kind,"amount":str(amount),
                "recipient":recipient,"pay_operation_id":operation,"state":state,
                "event_id":event or str(uuid4()),"chain_id":420,
                "asset":"native:$420","policy_version":"governed-v1",
                "receipt_hash":receipt}
            extras={"pay_operation_id":operation,"pay_event_id":body["event_id"],
                "chain_id":420,"asset":"native:$420","policy_version":"governed-v1",
                "pay_beneficiary_verified":True,"fulfillment_verified":True,
                "dispute_window_complete":True,"payout_controller_approved":True,
                "original_payer_refund":True,
                "original_payer_subject":"guest-fixture",
                "original_pay_invoice_id":"invoice-bnb27",
                "original_pay_payment_id":"payment-bnb27",
                "original_payer_recipient_verified":True,
                "refund_recipient":"guest-payer-wallet",
                "receipt_finalized":state=="finalized"}
            return client.post(route,json=body,headers=signed(api.PayDisbursementInput(**body),
                "disbursement",extras))
        # Pay-owned dispute saga: caller cannot self-open or self-release.
        case_route="/v1/bnb/internal/pay/cases"
        opened={"reservation_id":str(rid),"pay_invoice_id":"invoice-bnb27",
            "pay_payment_id":"payment-bnb27","case_id":"case-bnb27",
            "event_id":"case-bnb27-open","revision":1,"state":"opened","resolution":None}
        def case_proof(item,extra):
            claims={"pay_case_verified":True,"pay_case_id":item["case_id"],
                "pay_event_id":item["event_id"],"pay_case_revision":item["revision"],
                "pay_payment_id":item["pay_payment_id"],**extra}
            return signed(api.PayCaseEventInput(**item),"case-event",claims)
        assert client.post(case_route,json=opened).status_code==401
        assert client.post(case_route,json=opened,headers=case_proof(
            opened,{"pay_case_verified":False})).status_code==403
        first_case=client.post(case_route,json=opened,headers=case_proof(opened,{}))
        assert first_case.status_code==202,first_case.text
        assert client.post(case_route,json=opened,headers=case_proof(
            opened,{})).json()["replayed"] is True
        assert event("platform",1,"platform-wallet","platform-while-disputed").status_code==409
        premature={**opened,"revision":3,"event_id":"case-bnb27-skipped",
            "state":"resolved","resolution":"upheld"}
        assert client.post(case_route,json=premature,headers=case_proof(premature,{
            "independent_dispute_resolution_verified":True,
            "case_resolution":"upheld","payout_release_verified":True})).status_code==409
        closed={**opened,"revision":2,"event_id":"case-bnb27-closed",
            "state":"resolved","resolution":"upheld"}
        signed_closed=case_proof(closed,{"independent_dispute_resolution_verified":True,
            "case_resolution":"upheld","payout_release_verified":True})
        closure=client.post(case_route,json=closed,headers=signed_closed)
        assert closure.status_code==202,closure.text
        assert closure.json()["payout_release_authorized"] is True
        assert client.post(case_route,json=closed,headers=case_proof(
            closed,{"independent_dispute_resolution_verified":True,
            "case_resolution":"upheld","payout_release_verified":True})).json()["replayed"]
        # No host payout before fulfillment even with a valid Pay-signed assertion.
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("""UPDATE bnb_hold SET period=tstzrange(
                now()+interval '5 days',now()+interval '7 days','[)')
                WHERE id=%s""",(hold.json()["id"],))
        assert event("host",1,"host-wallet","host-too-early").status_code==409
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("""UPDATE bnb_hold SET period=tstzrange(
                now()-interval '3 days',now()-interval '2 days','[)')
                WHERE id=%s""",(hold.json()["id"],))
        # R13: race independently signed requests against the same capture.
        with ThreadPoolExecutor(max_workers=4) as pool:
            outcomes=list(pool.map(lambda n:event("refund",600,"guest-payer-wallet",f"refund-r13-race-{n}"),range(4)))
        assert sorted(r.status_code for r in outcomes)==[202,409,409,409]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            winner=c.execute("SELECT pay_operation_id FROM bnb_pay_disbursement WHERE reservation_id=%s AND state='reserved'",(rid,)).fetchone()[0]
        assert event("refund",600,"guest-payer-wallet",winner,"failed").status_code==202
        assert event("refund",600,"guest-payer-wallet",winner).status_code==409
        with ThreadPoolExecutor(max_workers=2) as pool:
            outcomes=list(pool.map(lambda n:event("host",500,"host-wallet",f"host-r13-race-{n}"),range(2)))
        assert sorted(r.status_code for r in outcomes)==[202,409]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            winner=c.execute("SELECT pay_operation_id FROM bnb_pay_disbursement WHERE reservation_id=%s AND state='reserved'",(rid,)).fetchone()[0]
        assert event("host",500,"host-wallet",winner,"failed").status_code==202
        assert event("developer",1,"rotated-wallet","developer-r13-rotation").status_code==403
        assert event("refund",200,"guest-payer-wallet","refund-1").status_code==202
        assert event("refund",150,"guest-payer-wallet","refund-2").status_code==202
        assert event("host",600,"host-wallet","host-payout-1").status_code==202
        assert event("developer",50,"dev-compensation-wallet","developer-1").status_code==202
        # 350 refund reserves + 600 host + 50 developer = all 1000 captured.
        assert event("platform",1,"platform-wallet","platform-overflow").status_code==409
        assert event("refund",1,"attacker-wallet","refund-hijack").status_code==403
        assert event("host",101,"host-wallet","host-overage").status_code==409
        final=event("refund",200,"guest-payer-wallet","refund-1","finalized",
            receipt="0x"+"a"*64)
        assert final.status_code==202,final.text
        assert event("refund",150,"guest-payer-wallet","refund-2","finalized",
            receipt="0x"+"a"*64).status_code==409
        assert event("refund",200,"guest-payer-wallet","refund-1","finalized",
            receipt="0x"+"a"*64).status_code==409
        assert event("host",600,"host-wallet","host-payout-1","failed").status_code==202
        recovered=event("host",600,"host-wallet","host-payout-2")
        assert recovered.status_code==202,recovered.text
        assert event("host",600,"host-wallet","host-payout-1","reserved").status_code==409
        view=client.get(f"/v1/bnb/reservations/{rid}/settlement",headers=guest_headers)
        assert view.status_code==200,view.text
        assert view.json()["captured_amount"]=="1000"
        assert view.json()["refunded_amount"]=="200"
        assert view.json()["remaining_liability"]=="0"
        assert view.json()["bnb_custody"] is False
        assert client.get(f"/v1/bnb/reservations/{rid}/settlement").status_code==401
        # A separate Pay dispute can request refund, but it cannot declare a
        # refund complete until actual Pay disbursement-finality evidence exists.
        refund_case={**opened,"case_id":"case-bnb27-refund",
            "event_id":"case-bnb27-refund-open"}
        assert client.post(case_route,json=refund_case,headers=case_proof(
            refund_case,{})).status_code==202
        request={**refund_case,"event_id":"case-bnb27-refund-request",
                 "revision":2,"state":"refund_requested"}
        assert client.post(case_route,json=request,headers=case_proof(
            request,{"refund_request_verified":True})).status_code==403
        refund_proof={"original_payer_subject":"guest-fixture",
            "original_pay_invoice_id":"invoice-bnb27",
            "original_pay_payment_id":"payment-bnb27",
            "original_payer_refund":True}
        req=client.post(case_route,json=request,headers=case_proof(
            request,{**refund_proof,"refund_request_verified":True}))
        assert req.status_code==202,req.text
        case_view=client.get(f"/v1/bnb/reservations/{rid}/orchestration",
                             headers=guest_headers)
        assert case_view.status_code==200,case_view.text
        assert case_view.json()["state"]=="disputed"
        assert case_view.json()["confirmation_verified"] is False
        complete={**request,"event_id":"case-bnb27-refund-completed",
                  "revision":3,"state":"resolved","resolution":"refund_completed"}
        completed=client.post(case_route,json=complete,headers=case_proof(
            complete,{**refund_proof,"independent_dispute_resolution_verified":True,
                "case_resolution":"refund_completed","refund_receipt_verified":True}))
        assert completed.status_code==202,completed.text
        failure={"reservation_id":str(rid),"pay_invoice_id":"invoice-bnb27",
                 "pay_attempt_id":"attempt-bnb27","failure_code":"settlement_failed"}
        assert client.post("/v1/bnb/internal/pay/failures",json=failure).status_code==401
        assert client.post("/v1/bnb/internal/pay/failures",json=failure,headers=signed(
            api.PayFailureInput(**failure),"failure",{
            "pay_attempt_id":"attempt-bnb27","failure_code":"settlement_failed"})).status_code==409
        # Independently Pay-verified finalized-receipt reorg freezes payouts
        # without reopening confirmed inventory or accepting guest callbacks.
        reversal={**failure,"pay_attempt_id":"attempt-bnb27-reorg",
                  "failure_code":"reorg"}
        signed_reorg=signed(api.PayFailureInput(**reversal),"failure",{
            "pay_attempt_id":"attempt-bnb27-reorg","failure_code":"reorg",
            "original_pay_invoice_id":"invoice-bnb27",
            "original_pay_payment_id":"payment-bnb27",
            "original_receipt_hash":"0x"+"f"*64,"chain_id":420,"asset":"native:$420",
            "canonical_finality_revocation_verified":True})
        for wrong in ({"original_pay_payment_id":"unrelated-payment"},
                      {"original_receipt_hash":"0x"+"0"*64},{"chain_id":421},
                      {"asset":"unrelated-asset"}):
            invalid_claim={"pay_attempt_id":reversal["pay_attempt_id"],
                "failure_code":"reorg","original_pay_invoice_id":"invoice-bnb27",
                "original_pay_payment_id":"payment-bnb27","original_receipt_hash":"0x"+"f"*64,
                "chain_id":420,"asset":"native:$420",
                "canonical_finality_revocation_verified":True,**wrong}
            assert client.post("/v1/bnb/internal/pay/failures",json=reversal,
                headers=signed(api.PayFailureInput(**reversal),"failure",invalid_claim)).status_code==409
        accepted=client.post("/v1/bnb/internal/pay/failures",json=reversal,
                             headers=signed_reorg)
        assert accepted.status_code==202,accepted.text
        assert client.post("/v1/bnb/internal/pay/failures",
                           json=reversal,headers=signed(api.PayFailureInput(**reversal),
                           "failure",{"pay_attempt_id":"attempt-bnb27-reorg",
                           "failure_code":"reorg","original_pay_invoice_id":"invoice-bnb27",
                           "original_pay_payment_id":"payment-bnb27",
            "original_receipt_hash":"0x"+"f"*64,"chain_id":420,"asset":"native:$420",
            "canonical_finality_revocation_verified":True})).json()["replayed"]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            record=c.execute("""SELECT r.status,h.status,i.state
                FROM bnb_reservation r JOIN bnb_hold h ON h.id=r.hold_id
                JOIN bnb_pay_intent i ON i.reservation_id=r.id WHERE r.id=%s""",
                (rid,)).fetchone()
            assert record==("recovery_required","confirmed","recovery_required")
        assert event("platform",1,"platform-wallet","payout-during-reorg").status_code==409
        recovery_view=client.get(f"/v1/bnb/reservations/{rid}/settlement",headers=guest_headers)
        assert recovery_view.status_code==200
        assert recovery_view.json()["recovery_required"] is True
        assert recovery_view.json()["capture_requires_reconciliation"] is True
        assert recovery_view.json()["available_funds"] is None
        assert recovery_view.json()["funding_verified_by_bnb"] is False
        assert event("host",600,"host-wallet","host-payout-2","failed").status_code==202
        terminal_case={**opened,"case_id":"case-bnb27-terminal","event_id":"case-bnb27-terminal-open"}
        assert client.post(case_route,json=terminal_case,headers=case_proof(terminal_case,{})).status_code==202
        terminal_request={**terminal_case,"event_id":"case-bnb27-terminal-request","revision":2,"state":"refund_requested"}
        assert client.post(case_route,json=terminal_request,headers=case_proof(terminal_request,{**refund_proof,"refund_request_verified":True})).status_code==202
        terminal={**terminal_request,"event_id":"case-bnb27-terminal-resolve","revision":3,"state":"resolved","resolution":"refund_completed"}
        terminal_claim={**refund_proof,"independent_dispute_resolution_verified":True,
            "case_resolution":"refund_completed","refund_receipt_verified":True}
        assert client.post(case_route,json=terminal,headers=case_proof(terminal,terminal_claim)).status_code==403
        blocked=client.post(case_route,json=terminal,headers=case_proof(terminal,{**terminal_claim,
            "recovery_inventory_release_verified":True,"recovery_liabilities_reconciled":True,
            "original_receipt_hash":"0x"+"f"*64,"chain_id":420,"asset":"native:$420"}))
        assert blocked.status_code==409 and blocked.json()["detail"]=="PAY_RECOVERY_LIABILITIES_UNRESOLVED"
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",(hold.json()["id"],)).fetchone()[0]=="confirmed"

    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_pay_failure_event WHERE reservation_id=%s",(rid,))
            c.execute("DELETE FROM bnb_pay_case_event WHERE reservation_id=%s",(rid,))
            c.execute("DELETE FROM bnb_pay_disbursement_event WHERE pay_operation_id LIKE 'refund-%' OR pay_operation_id LIKE 'host-%' OR pay_operation_id LIKE 'developer-%'")
            c.execute("DELETE FROM bnb_pay_disbursement WHERE reservation_id=%s",(rid,))
            c.execute("DELETE FROM bnb_settlement_split WHERE reservation_id=%s",(rid,))
            c.execute("DELETE FROM bnb_pay_intent WHERE reservation_id=%s",(rid,))


def test_bnb27_signed_failed_payment_is_recoverable_and_replay_safe(fixture_property,monkeypatch):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",(pid,))
    held=make_bnb25_hold(pid,headers,"bnb27-failure-quote","bnb27-failure-hold")
    assert held.status_code==201
    booking=client.post("/v1/bnb/booking-requests",json={
        "hold_id":held.json()["id"],"request_type":"instant"},
        headers={**headers,"idempotency-key":"bnb27-failed-booking"})
    assert booking.status_code==201,booking.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        rid,qid=c.execute("""SELECT id,quote_id FROM bnb_reservation
            WHERE booking_request_id=%s""",(booking.json()["id"],)).fetchone()
        c.execute("""INSERT INTO bnb_pay_intent(id,reservation_id,quote_id,requester,
            merchant_id,payout_controller,chain_id,asset,asset_amount,settlement_currency,
            quoted_minor,pay_invoice_id,pay_invoice_expires,state)
            VALUES (%s,%s,%s,'guest-fixture','merchant','controller',420,'native:$420',
            '1000','CAD',100,'invoice-failed-bnb27',now()+interval '10 minutes','pending')""",
            (uuid4(),rid,qid))
    private=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://pay-failures.test.invalid"
    monkeypatch.setenv("BNB_PAY_ISSUER",issuer)
    monkeypatch.setenv("BNB_PAY_AUDIENCE","bnb-pay")
    monkeypatch.setenv("BNB_PAY_PUBLIC_KEY_PEM",private.public_key().public_bytes(
        Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    def sign(body):
        now=int(time.time())
        model=api.PayFailureInput(**body)
        claims={"iss":issuer,"aud":"bnb-pay","sub":"test-pay",
          "iat":now,"nbf":now,"exp":now+120,"jti":str(uuid4()),
          "purpose":"pay-failure","authority":"420Pay","registry_version":"test-v1",
          "settlement_authority":"420Pay","economic_event_verified":True,
          "pay_attempt_id":body["pay_attempt_id"],"failure_code":body["failure_code"],
          "payload_hash":hashlib.sha256(model.model_dump_json().encode()).hexdigest()}
        return {"x-pay-authority-proof":jwt.encode(claims,private,algorithm="RS256")}
    body={"reservation_id":str(rid),"pay_invoice_id":"invoice-failed-bnb27",
          "pay_attempt_id":"pay-attempt-failure-bnb27","failure_code":"settlement_failed"}
    path="/v1/bnb/internal/pay/failures"
    try:
        assert client.post(path,json=body).status_code==401
        sent=client.post(path,json=body,headers=sign(body))
        assert sent.status_code==202,sent.text
        assert sent.json()["state"]=="recovery_required"
        replay=client.post(path,json=body,headers=sign(body))
        assert replay.status_code==202 and replay.json()["replayed"]
        altered={**body,"failure_code":"reorg"}
        assert client.post(path,json=altered,headers=sign(altered)).status_code==409
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT state FROM bnb_pay_intent WHERE reservation_id=%s",
                             (rid,)).fetchone()[0]=="recovery_required"
            assert c.execute("SELECT status FROM bnb_reservation WHERE id=%s",
                             (rid,)).fetchone()[0]=="recovery_required"
            assert c.execute("SELECT COUNT(*) FROM bnb_pay_failure_event WHERE reservation_id=%s",
                             (rid,)).fetchone()[0]==1
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_pay_failure_event WHERE reservation_id=%s",(rid,))
            c.execute("DELETE FROM bnb_pay_intent WHERE reservation_id=%s",(rid,))


def test_bnb28_public_search_private_saved_stays_and_review_moderation(fixture_property):
    pid,headers=fixture_property
    results=client.get("/v1/bnb/search",params={"region":"Public region","min_capacity":1})
    assert results.status_code==200,results.text
    assert any(x["id"]==str(pid) for x in results.json())
    assert all("address" not in x and "host_subject" not in x for x in results.json())
    assert client.get("/v1/bnb/listings/"+str(pid)).status_code==200
    assert client.get("/v1/bnb/account/saved-stays").status_code==401
    assert client.put("/v1/bnb/account/saved-stays/"+str(pid)).status_code==401
    try:
        for _ in range(2):
            assert client.put("/v1/bnb/account/saved-stays/"+str(pid),
                              headers=headers).status_code==200
        saved=client.get("/v1/bnb/account/saved-stays",headers=headers)
        assert saved.status_code==200 and len([x for x in saved.json() if x["id"]==str(pid)])==1
        assert client.get("/v1/bnb/account/reservations").status_code==401
        assert client.post("/v1/bnb/reservations/"+str(uuid4())+"/guest-review",
                           headers=headers,json={"rating":5,"body":"Enjoyed the stay thoroughly"}).status_code==404
        assert client.delete("/v1/bnb/account/saved-stays/"+str(pid),
                             headers=headers).status_code==200
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_guest_saved_stay WHERE property_id=%s",(pid,))


def test_bnb28_guest_message_nonce_privacy_and_closed_thread(fixture_property,monkeypatch):
    monkeypatch.setenv("BNB_ENV","test")
    pid,headers=fixture_property
    held=make_bnb25_hold(pid,headers,"bnb28-msg-quote","bnb28-msg-hold")
    assert held.status_code==201,held.text
    created=client.post("/v1/bnb/booking-requests",headers={
        **headers,"idempotency-key":"bnb28-msg-request"},json={
        "hold_id":held.json()["id"],"request_type":"request"})
    assert created.status_code==201,created.text
    rid=created.json()["id"]
    msg={"body":"Is quiet parking available?","nonce":"bnb28-message-nonce"}
    try:
        assert client.post(f"/v1/bnb/booking-requests/{rid}/messages",json=msg).status_code==401
        first=client.post(f"/v1/bnb/booking-requests/{rid}/messages",headers=headers,json=msg)
        assert first.status_code==201,first.text
        replay=client.post(f"/v1/bnb/booking-requests/{rid}/messages",headers=headers,json=msg)
        assert replay.status_code==201 and replay.json()["replayed"] is True
        clash=client.post(f"/v1/bnb/booking-requests/{rid}/messages",headers=headers,
            json={**msg,"body":"Changed message"})
        assert clash.status_code==409
        listed=client.get(f"/v1/bnb/booking-requests/{rid}/messages",headers=headers)
        assert listed.status_code==200 and len(listed.json())==1
        withdrawn=client.post(f"/v1/bnb/booking-requests/{rid}/withdraw",headers=headers)
        assert withdrawn.status_code==200
        assert client.post(f"/v1/bnb/booking-requests/{rid}/messages",
                           headers=headers,json={**msg,"nonce":"bnb28-other-nonce"}).status_code==409
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_guest_message WHERE booking_request_id=%s",(rid,))
            c.execute("DELETE FROM bnb_booking_request WHERE id=%s",(rid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb28_independent_moderator_required_and_private_review_state(fixture_property):
    pid,headers=fixture_property
    rid=uuid4()
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_guest_review
            (id,reservation_id,property_id,guest_subject,rating,body)
            SELECT %s,h.id,%s,'guest-fixture',4,'This is a private pending guest review'
            FROM bnb_reservation h WHERE FALSE""",(rid,pid))
    assert client.post(f"/v1/bnb/internal/guest-reviews/{rid}/decision",
        json={"decision":"approved"}).status_code==401
    assert client.post(f"/v1/bnb/internal/guest-reviews/{rid}/decision",
        headers={"x-guest-review-proof":"forged"},json={"decision":"approved"}).status_code in (401,503)
    detail=client.get(f"/v1/bnb/listings/{pid}")
    assert detail.status_code==200 and detail.json()["reviews"]==[]


def test_bnb28_confirmed_poststay_review_requires_independent_moderator(fixture_property,monkeypatch):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",(pid,))
    hold=make_bnb25_hold(pid,headers,"bnb28-review-quote-1","bnb28-review-hold-1")
    assert hold.status_code==201,hold.text
    req=client.post("/v1/bnb/booking-requests",json={
        "hold_id":hold.json()["id"],"request_type":"instant"},headers={
        **headers,"idempotency-key":"bnb28-review-request"})
    assert req.status_code==201,req.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        reservation=c.execute("SELECT id FROM bnb_reservation WHERE booking_request_id=%s",
                              (req.json()["id"],)).fetchone()[0]
        c.execute("UPDATE bnb_reservation SET status='confirmed' WHERE id=%s",(reservation,))
        c.execute("""UPDATE bnb_hold SET status='confirmed',
            period=tstzrange(now()-interval '4 days',now()-interval '2 days','[)')
            WHERE id=%s""",(hold.json()["id"],))
    body={"rating":5,"body":"Excellent quiet stay and clear directions"}
    review_path=f"/v1/bnb/reservations/{reservation}/guest-review"
    # A completed calendar window without finalized Pay evidence is insufficient.
    unpaid=client.post(review_path,headers=headers,json=body)
    assert unpaid.status_code==409 and unpaid.json()["detail"]=="STAY_NOT_COMPLETED"
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        quote=c.execute("SELECT quote_id FROM bnb_reservation WHERE id=%s",
                        (reservation,)).fetchone()[0]
        c.execute("""INSERT INTO bnb_pay_intent(id,reservation_id,quote_id,requester,
            merchant_id,payout_controller,chain_id,asset,asset_amount,settlement_currency,
            quoted_minor,pay_invoice_id,pay_invoice_expires,state,pay_payment_id,receipt_hash)
            VALUES (%s,%s,%s,'guest-fixture','merchant','controller',420,'native:$420',
            '1000','CAD',100,'invoice-bnb28-review',now()+interval '10 minutes',
            'finalized','payment-bnb28-review',%s)""",(uuid4(),reservation,quote,"0x"+"e"*64))
        c.execute("UPDATE bnb_reservation SET pay_proof_id='payment-bnb28-review' WHERE id=%s",
                  (reservation,))
    with ThreadPoolExecutor(max_workers=2) as pool:
        attempts=list(pool.map(lambda _:client.post(review_path,headers=headers,json=body),range(2)))
    assert sorted(x.status_code for x in attempts)==[201,409], [x.text for x in attempts]
    submitted=next(x for x in attempts if x.status_code==201)
    assert submitted.status_code==201,submitted.text
    review_id=submitted.json()["id"]
    assert submitted.json()["published"] is False
    assert client.get(f"/v1/bnb/listings/{pid}").json()["reviews"]==[]
    mod_key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://moderator.test.invalid"
    monkeypatch.setenv("BNB_GUEST_REVIEW_PUBLIC_KEY_PEM",
        mod_key.public_key().public_bytes(Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    monkeypatch.setenv("BNB_GUEST_REVIEW_ISSUER",issuer)
    monkeypatch.setenv("BNB_GUEST_REVIEW_AUDIENCE","bnb-guest-review")
    def moderator(decision,nonce,subject='independent-reviewer'):
        now=int(time.time())
        token=jwt.encode({"sub":subject,"iss":issuer,
            "aud":"bnb-guest-review","iat":now,"nbf":now,"exp":now+120,"jti":nonce,
            "purpose":"guest-review","review_id":review_id,"decision":decision},
            mod_key,algorithm="RS256")
        return {"x-guest-review-proof":token}
    path=f"/v1/bnb/internal/guest-reviews/{review_id}/decision"
    try:
        for participant in ("guest-fixture","verified-host"):
            rejected=client.post(path,json={"decision":"approved"},
                                 headers=moderator("approved",str(uuid4()),participant))
            assert rejected.status_code==403,rejected.text
        approve=client.post(path,json={"decision":"approved"},headers=moderator("approved","mod-bnb28-1"))
        assert approve.status_code==200,approve.text
        assert len(client.get(f"/v1/bnb/listings/{pid}").json()["reviews"])==1
        assert client.post(path,json={"decision":"approved"},
                           headers=moderator("approved","mod-bnb28-1")).status_code==409
        revoked=client.post(path,json={"decision":"withdrawn"},
                            headers=moderator("withdrawn","mod-bnb28-2"))
        assert revoked.status_code==200
        assert client.get(f"/v1/bnb/listings/{pid}").json()["reviews"]==[]
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_guest_review_decision WHERE review_id=%s",(review_id,))
            c.execute("DELETE FROM bnb_guest_review WHERE id=%s",(review_id,))
            c.execute("DELETE FROM bnb_pay_intent WHERE reservation_id=%s",(reservation,))


def test_bnb29_host_workspace_privacy_and_financial_scope(fixture_property):
    pid,guest_headers=fixture_property
    assert client.get("/v1/bnb/account/hosting").status_code==401
    workspace=client.get("/v1/bnb/account/hosting",headers=guest_headers)
    assert workspace.status_code==200
    assert all(x["id"]!=str(pid) for x in workspace.json())
    for endpoint in ("host-reservations","host-requests","earnings","notifications","managers"):
        result=client.get(f"/v1/bnb/account/properties/{pid}/{endpoint}",
                          headers=guest_headers)
        assert result.status_code in (403,404),result.text
    assert client.get(f"/v1/bnb/account/properties/{pid}/host-reservations").status_code==401
    assert client.get(f"/v1/bnb/account/properties/{pid}/earnings").status_code==401


def test_bnb29_owner_sees_host_reservations_and_pay_only_earnings(fixture_property,monkeypatch):
    pid,_=fixture_property
    private=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://identity.test.invalid"
    monkeypatch.setenv("BNB_IDENTITY_PUBLIC_KEY_PEM",private.public_key().public_bytes(
        Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    subject="verified-host"
    now=int(time.time())
    jti="bnb29-host-"+str(uuid4())
    token=jwt.encode({"sub":subject,"iss":issuer,"aud":"420bnb",
        "iat":now,"nbf":now,"exp":now+300,"jti":jti},private,algorithm="RS256")
    headers={"authorization":"Bearer "+token}
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_account(subject) VALUES (%s) ON CONFLICT DO NOTHING",(subject,))
        c.execute("""INSERT INTO bnb_identity_session(id,subject,issuer,issuer_session_id,expires_at)
            VALUES (%s,%s,%s,%s,now()+interval '5 minutes')""",(uuid4(),subject,issuer,jti))
    try:
        dashboard=client.get("/v1/bnb/account/hosting",headers=headers)
        assert dashboard.status_code==200,dashboard.text
        assert any(row["id"]==str(pid) and row["owner"] for row in dashboard.json())
        for endpoint in ("host-reservations","host-requests","notifications","managers"):
            result=client.get(f"/v1/bnb/account/properties/{pid}/{endpoint}",headers=headers)
            assert result.status_code==200,result.text
            assert isinstance(result.json(),list)
        money=client.get(f"/v1/bnb/account/properties/{pid}/earnings",headers=headers)
        assert money.status_code==200,money.text
        assert money.json()["bnb_custody"] is False
        assert money.json()["payment_authority"]=="420Pay"
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_identity_session WHERE issuer_session_id=%s",(jti,))


def test_bnb29_delegation_expiry_revocation_and_no_financial_authority(fixture_property):
    pid,headers=fixture_property
    path=f"/v1/bnb/account/properties/{pid}"
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_property_grant
            (property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES (%s,'guest-fixture','view_reservations',now()+interval '1 day','verified-host')""",
            (pid,))
    try:
        scoped=client.get(path+"/host-reservations",headers=headers)
        assert scoped.status_code==200,scoped.text
        assert client.get(path+"/earnings",headers=headers).status_code==403
        assert client.get(path+"/host-requests",headers=headers).status_code==404
        dashboard=client.get("/v1/bnb/account/hosting",headers=headers)
        assert any(p["id"]==str(pid) and p["owner"] is False for p in dashboard.json())
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("""UPDATE bnb_property_grant SET revoked_at=now()
                WHERE property_id=%s AND grantee_subject='guest-fixture'""",(pid,))
        assert client.get(path+"/host-reservations",headers=headers).status_code==404
        assert all(p["id"]!=str(pid) for p in
                   client.get("/v1/bnb/account/hosting",headers=headers).json())
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("""DELETE FROM bnb_property_grant WHERE property_id=%s
                AND grantee_subject='guest-fixture'""",(pid,))


def test_bnb29_delegated_calendar_CAS_and_immediate_revocation(fixture_property):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("UPDATE bnb_property SET status='draft' WHERE id=%s",(pid,))
        c.execute("""INSERT INTO bnb_property_grant
            (property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES (%s,'guest-fixture','edit_calendar',now()+interval '1 day','verified-host')""",
            (pid,))
    path=f"/v1/bnb/account/properties/{pid}/calendar/blocks"
    begin=(datetime.now(timezone.utc)+timedelta(days=20)).replace(microsecond=0)
    body={"start":begin.isoformat(),"end":(begin+timedelta(days=2)).isoformat(),
          "reason":"Delegated closure","expected_version":1}
    try:
        assert client.get(f"/v1/bnb/account/properties/{pid}/calendar",
                          headers=headers).status_code==200
        first=client.post(path,headers=headers,json=body)
        assert first.status_code==201,first.text
        assert client.post(path,headers=headers,json=body).status_code==409
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("""UPDATE bnb_property_grant SET revoked_at=now()
                WHERE property_id=%s AND grantee_subject='guest-fixture'""",(pid,))
        assert client.get(f"/v1/bnb/account/properties/{pid}/calendar",
                          headers=headers).status_code==404
        assert client.post(path,headers=headers,json={
            **body,"expected_version":first.json()["version"]}).status_code==404
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_block WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_property_grant WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb29_guest_cannot_self_approve_with_delegated_host_capability(fixture_property):
    pid,headers=fixture_property
    held=make_bnb25_hold(pid,headers,"bnb29-selfquote","bnb29-selfhold")
    assert held.status_code==201,held.text
    sent=client.post("/v1/bnb/booking-requests",json={
        "hold_id":held.json()["id"],"request_type":"request"},headers={
        **headers,"idempotency-key":"bnb29-self-request"})
    assert sent.status_code==201,sent.text
    rid=sent.json()["id"]
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_property_grant
            (property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES (%s,'guest-fixture','handle_requests',now()+interval '1 day','verified-host')""",
            (pid,))
    try:
        view=client.get(f"/v1/bnb/account/properties/{pid}/host-requests",headers=headers)
        assert view.status_code==200 and any(row["id"]==rid for row in view.json())
        denied=client.post(f"/v1/bnb/booking-requests/{rid}/accept",headers=headers)
        assert denied.status_code==404
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT state FROM bnb_booking_request WHERE id=%s",
                             (rid,)).fetchone()[0]=="requested"
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_property_grant WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_request WHERE id=%s",(rid,))


def test_bnb29_published_property_calendar_closure_and_suspended_denial(fixture_property):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("""INSERT INTO bnb_property_grant
            (property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES (%s,'guest-fixture','edit_calendar',now()+interval '1 day','verified-host')""",
            (pid,))
    start=(datetime.now(timezone.utc)+timedelta(days=30)).replace(microsecond=0)
    payload={"start":start.isoformat(),"end":(start+timedelta(days=2)).isoformat(),
             "reason":"Safety maintenance","expected_version":1}
    path=f"/v1/bnb/account/properties/{pid}/calendar/blocks"
    try:
        accepted=client.post(path,headers=headers,json=payload)
        assert accepted.status_code==201,accepted.text
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_property SET status='suspended' WHERE id=%s",(pid,))
        rejected=client.post(path,headers=headers,json={
            **payload,"expected_version":accepted.json()["version"]})
        assert rejected.status_code==409
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_block WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_property_grant WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))


def test_bnb29_delegated_presentation_version_scope_and_no_financial_change(fixture_property):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("UPDATE bnb_property SET status='draft' WHERE id=%s",(pid,))
        c.execute("""INSERT INTO bnb_property_grant
            (property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES (%s,'guest-fixture','edit_listing',now()+interval '1 day','verified-host')""",
            (pid,))
    url=f"/v1/bnb/account/properties/{pid}/presentation"
    payload={"title":"Edited public title","public_region":"Public area","expected_version":1}
    try:
        result=client.put(url,headers=headers,json=payload)
        assert result.status_code==200,result.text
        assert not result.json()["publication_approval"]
        assert result.json()["financial_permissions"]==[]
        assert client.put(url,headers=headers,json=payload).status_code==409
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            fields=c.execute("""SELECT nightly_minor,currency,private_address,status
                FROM bnb_property WHERE id=%s""",(pid,)).fetchone()
            assert fields[0]==1000 and fields[1]=="CAD" and fields[2] is None
            assert fields[3]=="draft"
            c.execute("""UPDATE bnb_property_grant SET revoked_at=now()
                WHERE property_id=%s AND grantee_subject='guest-fixture'""",(pid,))
        assert client.put(url,headers=headers,json={
            **payload,"expected_version":result.json()["version"]}).status_code==404
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_property_grant WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))

def test_bnb210_authorized_discovery_freshness_and_revocation(fixture_property,monkeypatch):
    """Cross-service projection must retract immediately on policy, binding or listing state changes."""
    pid,_=fixture_property
    monkeypatch.setattr(api,"resolve_public_place",lambda _:{
        "place_id":"pub_place_1","name":"Public town","region":"Public region",
        "country":"CA","approximate":True,"latitude":None,"longitude":None})
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        version=c.execute("SELECT version FROM bnb_property WHERE id=%s",(pid,)).fetchone()[0]
        c.execute("""UPDATE bnb_travel_place_binding
           SET place_id='pub_place_1',region='Public region',country='CA',
               jurisdiction_id='CA_SK',issuer='synthetic-location-fixture',
               proof_jti=%s,proof_expires_at=now()+interval '4 minutes',
               property_version=%s,marker_grid_lat=52,marker_grid_lon=-107
           WHERE property_id=%s""",(str(uuid4()),version,pid))
        c.execute("""UPDATE bnb_compliance_eligibility
           SET jurisdiction_id='CA_SK',license_reference='synthetic-licence-fixture',
               expires_at=now()+interval '4 minutes',revoked_at=NULL
           WHERE property_id=%s""",(pid,))
        c.execute("""INSERT INTO bnb_travel_jurisdiction_policy
           (jurisdiction_id,decision,issuer,proof_jti,effective_at,expires_at,revision)
           VALUES ('CA_SK','allowed','independent-policy',%s,now()-interval '1 minute',now()+interval '4 minutes',1)
           ON CONFLICT(jurisdiction_id) DO UPDATE SET decision='allowed',issuer=excluded.issuer,
           proof_jti=excluded.proof_jti,effective_at=excluded.effective_at,
           expires_at=excluded.expires_at,revision=1,revoked_at=NULL""",(str(uuid4()),))
    try:
        path="/v1/bnb/travel/authorized?place_id=pub_place_1"
        result=client.get(path)
        assert result.status_code==200,result.text
        items=result.json()["listings"]
        assert len(items)==1 and items[0]["property_id"]==str(pid)
        assert items[0]["map_marker"]=={"latitude":52.5,"longitude":-106.5,"precision":"coarse_1_degree_grid"}
        assert "private_address" not in result.text
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_travel_jurisdiction_policy SET decision='prohibited' WHERE jurisdiction_id='CA_SK'")
        assert client.get(path).json()["listings"]==[]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_travel_jurisdiction_policy SET decision='allowed',revoked_at=now() WHERE jurisdiction_id='CA_SK'")
        assert client.get(path).json()["listings"]==[]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_travel_jurisdiction_policy SET revoked_at=NULL WHERE jurisdiction_id='CA_SK'")
            c.execute("UPDATE bnb_travel_place_binding SET revoked_at=now() WHERE property_id=%s",(pid,))
        assert client.get(path).json()["listings"]==[]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_travel_place_binding SET revoked_at=NULL WHERE property_id=%s",(pid,))
            c.execute("UPDATE bnb_property SET status='suspended' WHERE id=%s",(pid,))
        assert client.get(path).json()["listings"]==[]
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_property SET status='published',version=version+1 WHERE id=%s",(pid,))
        assert client.get(path).json()["listings"]==[]
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_travel_place_binding WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_travel_jurisdiction_policy WHERE jurisdiction_id='CA_SK'")


def test_bnb311_end_to_end_guest_host_privacy_unfunded_withdrawal(fixture_property):
    """One integrated public->private->quote->hold->request->withdraw journey.

    Synthetic signer/DB fixture is app qualification, NOT independent testnet acceptance.
    """
    pid,guest=fixture_property
    listing=client.get(f"/v1/bnb/listings/{pid}")
    assert listing.status_code==200
    assert "host_subject" not in listing.json()
    assert "address" not in listing.json()

    assert client.get("/v1/bnb/account/saved-stays").status_code==401
    assert client.put(f"/v1/bnb/account/saved-stays/{pid}",headers=guest).status_code==200
    saved=client.get("/v1/bnb/account/saved-stays",headers=guest)
    assert saved.status_code==200
    assert any(stay["id"]==str(pid) for stay in saved.json())

    hold=make_bnb25_hold(pid,guest,"bnb311-e2e-quote","bnb311-e2e-hold")
    assert hold.status_code==201,hold.text
    request=client.post("/v1/bnb/booking-requests",headers={
        **guest,"idempotency-key":"bnb311-e2e-request"},
        json={"hold_id":hold.json()["id"],"request_type":"request"})
    assert request.status_code==201,request.text
    rid=request.json()["id"]
    assert request.json()["state"]=="requested"
    assert not request.json().get("confirmed",False)
    try:
        assert client.get(f"/v1/bnb/booking-requests/{rid}").status_code==401
        assert client.post(f"/v1/bnb/booking-requests/{rid}/accept",
                           headers=guest).status_code==404
        assert client.get(f"/v1/bnb/account/properties/{pid}/earnings",
                          headers=guest).status_code in (403,404)
        assert client.get("/v1/bnb/account/reservations",headers=guest).status_code==200
        assert client.post(f"/v1/bnb/booking-requests/{rid}/withdraw",
                           headers=guest).status_code==200
        assert client.post(f"/v1/bnb/booking-requests/{rid}/withdraw",
                           headers=guest).status_code==409
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",
                             (hold.json()["id"],)).fetchone()[0]=="cancelled"
            assert c.execute("SELECT COUNT(*) FROM bnb_reservation WHERE property_id=%s",
                             (pid,)).fetchone()[0]==0
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_request_dedupe WHERE actor='guest-fixture'")
            c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))
            c.execute("DELETE FROM bnb_guest_saved_stay WHERE property_id=%s",(pid,))


def test_bnb_r1_activated_merchant_to_guest_checkout_and_signed_settlement(fixture_property,monkeypatch):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",(pid,))
    from activation import Activation,CAPABILITIES
    grant=Activation(frozenset(CAPABILITIES),int(time.time())+3600,
                     "local-test-only",420,"a"*64,("native:$420",))
    monkeypatch.setattr(api,"_release_contract",{"activation":{"schema":"420.bnb.activation.v1"}})
    monkeypatch.setattr(api,"current_activation",lambda:grant)
    private=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://pay.test.invalid"
    monkeypatch.setenv("BNB_PAY_PUBLIC_KEY_PEM",private.public_key().public_bytes(
        Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    monkeypatch.setenv("BNB_PAY_ISSUER",issuer)
    monkeypatch.setenv("BNB_PAY_AUDIENCE","bnb-pay")
    from zoneinfo import ZoneInfo
    import economic_quote
    from pricing import quote_breakdown
    tax_key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    tax_issuer="https://tax.test.invalid"
    monkeypatch.setenv("BNB_COMPLIANCE_AUTHORITY_PUBLIC_KEY_PEM",tax_key.public_key().public_bytes(Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    monkeypatch.setenv("BNB_COMPLIANCE_AUTHORITY_ISSUER",tax_issuer)
    monkeypatch.setenv("BNB_COMPLIANCE_AUTHORITY_AUDIENCE","bnb-tax")
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_listing_policy(property_id,house_rules,cancellation_policy,timezone_id,min_nights) VALUES (%s,'Quiet hours','Fixture cancellation policy','America/Regina',1)",(pid,))
        c.execute("INSERT INTO bnb_rate_plan(property_id,cleaning_minor) VALUES (%s,100)",(pid,))
    checkin=(datetime.now(ZoneInfo("America/Regina"))+timedelta(days=11)).date()
    checkout=checkin+timedelta(days=2)
    quote_body={"property_id":str(pid),"checkin":checkin.isoformat(),"checkout":checkout.isoformat(),"nonce":"bnbr1-quote-00001","units":1}
    now=int(time.time())
    calc=quote_breakdown(checkin,checkout,1,1000,[],100,0,0,0,1)
    tax_claim={"iss":tax_issuer,"aud":"bnb-tax","sub":"tax-fixture","iat":now,"nbf":now,"exp":now+240,"jti":str(uuid4()),"purpose":"bnb-tax-determination",
        "jurisdiction_id":"FIXTURE_ONLY","property_id":str(pid),"guest_subject":"guest-fixture","checkin":checkin.isoformat(),"checkout":checkout.isoformat(),"currency":"CAD","rate_version":1,
        "taxable_components":["accommodation_net","cleaning","service"],"tax_bps":0,"tax_minor":0,"revision":"tax-fixture-1"}
    snapshot={"property_id":str(pid),"unit_id":None,"guest":"guest-fixture","property_version":1,"rate_version":1,"timezone":"America/Regina","house_rules":"Quiet hours","cancellation_policy":"Fixture cancellation policy","calculation":calc,"currency":"CAD","checkin":checkin.isoformat(),"checkout":checkout.isoformat(),"payer_max_minor":None,"quantity":1,"pricing_schema":"420.bnb.stay-quote.v2","tax_authority":{"issuer":tax_issuer,"revision":"tax-fixture-1","jurisdiction_id":"FIXTURE_ONLY","tax_bps":0}}
    total=calc["total_minor"]*10
    terms={"schema":"420.bnb.economic-quote.v1","stay_digest":economic_quote.digest(snapshot),"host_subject":"verified-host","jurisdiction_id":"FIXTURE_ONLY","chain_id":420,"genesis_hash":"a"*64,"asset":"native:$420","tax_minor":0,"currency":"CAD","expires_at":now+180,"merchant_id":"merchant-fixture","payout_controller":"controller-fixture","tax_revision":"tax-fixture-1","compensation_policy_version":"fixture-policy-1","conversion_quote_id":"fixture-conversion-1","asset_amount":str(total),"maximum_payment":str(total),"route_kind":"native_420","conversion_numerator":"10","conversion_denominator":"1","allocations":{"host":{"recipient":"controller-fixture","amount":str(total-200)},"tax":{"recipient":"tax-fixture-wallet","amount":"0"},"platform":{"recipient":"platform-fixture-wallet","amount":"100"},"developer":{"recipient":"developer-fixture-wallet","amount":"100"}}}
    econ_claim={"iss":issuer,"aud":"bnb-pay","sub":"pay-service-fixture","iat":now,"nbf":now,"exp":now+240,"jti":str(uuid4()),"purpose":"pay-economic-quote","economic_terms":terms,"merchant_activated":True,"compensation_policy_approved":True}
    for kind,claim,key,reference,purpose in (("tax",tax_claim,tax_key,terms["tax_revision"],"bnb-tax-revision"),("pay",econ_claim,private,economic_quote.revision_reference(terms),"pay-economic-revision")):
        revision={**claim,"jti":str(uuid4()),"purpose":purpose,"property_id":str(pid),"revision":1,"authority_reference":reference,"decision":"allowed"}
        result=client.post(f"/v1/bnb/internal/economic-authority/{kind}/{pid}",json={"proof":jwt.encode(revision,key,algorithm="RS256")})
        assert result.status_code==202,result.text
    quote=client.post("/v1/bnb/quotes",json=quote_body,headers={**headers,"x-tax-authority-proof":jwt.encode(tax_claim,tax_key,algorithm="RS256"),"x-economic-authority-proof":jwt.encode(econ_claim,private,algorithm="RS256")})
    assert quote.status_code==201,quote.text
    frozen=quote.json()
    hold=client.post("/v1/bnb/holds",json={"property_id":str(pid),"quote_id":frozen["id"],"start":frozen["start"],"end":frozen["end"],"units":1,"policy_snapshot":frozen["policy_snapshot_text"]},headers={**headers,"idempotency-key":"bnbr1-held-00001"})
    assert hold.status_code==201,hold.text
    sent=client.post("/v1/bnb/booking-requests",headers={
        **headers,"idempotency-key":"bnbr1-booking-00001"},json={
        "hold_id":hold.json()["id"],"request_type":"instant"})
    assert sent.status_code==201,sent.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        row=c.execute("""SELECT r.id,r.quote_id,q.calculation,p.currency,
            r.guest_subject,p.host_subject FROM bnb_reservation r
            JOIN bnb_price_quote q ON q.id=r.quote_id
            JOIN bnb_property p ON p.id=r.property_id WHERE r.booking_request_id=%s""",
            (sent.json()["id"],)).fetchone()
    reservation_id,quote_id,calc,currency,guest,host=row
    import production
    monkeypatch.setattr(production,"load_activation_network",
                        lambda:{"kind":"testnet","chain_id":420,"genesis_hash":"a"*64})
    # Existing fixture authenticates the guest via a real RSA-signed Identity token.
    # Host-only endpoint scope is independently checked before using a test host.
    assert client.get(f"/v1/bnb/reservations/{reservation_id}/merchant-invoice",headers=headers).status_code==404
    # Authenticate a distinct merchant with its own signed Identity assertion.
    host_key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    with monkeypatch.context() as host_scope:
        host_scope.setenv("BNB_IDENTITY_PUBLIC_KEY_PEM",host_key.public_key().public_bytes(
            Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
        now=int(time.time())
        host_token=jwt.encode(dict(sub=host,iss=os.environ["BNB_IDENTITY_ISSUER"],
            aud=os.environ["BNB_IDENTITY_AUDIENCE"],iat=now,nbf=now,exp=now+300,
            jti="r4-merchant-"+uuid4().hex),host_key,algorithm="RS256")
        host_headers={"authorization":"Bearer "+host_token}
        session=client.post("/v1/bnb/account/session",headers=host_headers)
        assert session.status_code==201,session.text
        try:
            request=client.get(f"/v1/bnb/reservations/{reservation_id}/merchant-invoice",headers=host_headers)
            assert request.status_code==200,request.text
            draft=request.json()
        finally:
            with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
                c.execute("DELETE FROM bnb_identity_session WHERE id=%s",(session.json()["session_id"],))
    assert draft["confirmed"] is False and draft["amount_minor"]==str(calc["total_minor"])
    assert draft["invoice_id"]==api.booking_invoice_identifier(reservation_id,quote_id,grant)
    checkout_path=f"/v1/bnb/payments/intents?reservation_id={reservation_id}"
    assert client.post(checkout_path,headers=headers).status_code==409
    body={"reservation_id":str(reservation_id),"quote_id":str(quote_id),
          "merchant_id":"merchant-fixture","payout_controller":"controller-fixture",
          "chain_id":420,"asset":"native:$420","asset_amount":terms["asset_amount"],
          "pay_invoice_id":draft["invoice_id"],
          "pay_invoice_expires":min(datetime.fromisoformat(draft["expires_at"]),datetime.now(timezone.utc)+timedelta(minutes=10)).isoformat()}
    endpoint="/v1/bnb/internal/pay/intents"
    assert client.post(endpoint,json=body).status_code==401
    assert client.post(endpoint,json=body,headers={"x-pay-authority-proof":"invalid"}).status_code==401
    def sign(model,purpose,extra=None):
        now=int(time.time())
        claims={"iss":issuer,"aud":"bnb-pay","sub":"pay-service-fixture",
            "iat":now,"nbf":now,"exp":now+120,"jti":str(uuid4()),
            "purpose":"pay-"+purpose,"authority":"420Pay",
            "registry_version":"test-registry-v1",
            "payload_hash":hashlib.sha256(model.model_dump_json().encode()).hexdigest(),
            **(extra or {})}
        return jwt.encode(claims,private,algorithm="RS256")
    model=api.PayIntentInput(**body)
    trust={"merchant_id":body["merchant_id"],"payout_controller":body["payout_controller"],
           "merchant_activated":True,"guest_subject":guest,"host_subject":host,
           "merchant_wallet_publication_verified":True,"merchant_wallet_invoice_id":body["pay_invoice_id"],
           "merchant_wallet_quote_id":str(quote_id),
           "merchant_wallet_reservation_id":str(reservation_id),
           "genesis_hash":"a"*64,"invoice_finalized":True,"invoice_mode":"single_use","invoice_acceptance":"finalized",
           "quoted_minor":calc["total_minor"],"currency":currency,
           "chain_id":420,"asset":"native:$420","asset_amount":body["asset_amount"],
           "route_kind":"native_420","native_420_route_approved":True,
           "priced_asset_conversion_approved":True,"economic_quote_sha256":frozen["snapshot_sha256"],"economic_quote_maximum_payment":terms["maximum_payment"],"economic_quote_conversion_id":terms["conversion_quote_id"]}
    try:
        bad=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"quoted_minor":1})})
        assert bad.status_code==409
        wrong_chain=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"chain_id":421})})
        assert wrong_chain.status_code==403
        unapproved=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"native_420_route_approved":False})})
        assert unapproved.status_code==403
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/payment").status_code==401
        before=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert before.status_code==200 and before.json()["payment_state"]=="unavailable"
        missing_consent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"merchant_wallet_publication_verified":False})})
        assert missing_consent.status_code==403
        wrong_consent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"merchant_wallet_invoice_id":"foreign-invoice"})})
        assert wrong_consent.status_code==403
        intent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(model,"intent",trust)})
        assert intent.status_code==202,intent.text
        assert intent.json()["confirmed"] is False
        pending=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert pending.status_code==200 and pending.json()["payment_state"]=="pending"
        assert not pending.json()["confirmed"]
        checkout=client.post(checkout_path,headers=headers)
        assert checkout.status_code==200,checkout.text
        assert checkout.json()["checkout_url"]=="https://pay.420integrated.org/#pay?v=1&kind=invoice&chain=420&id="+draft["invoice_id"]
        assert checkout.json()["confirmed"] is False
        intent_id=intent.json()["intent_id"]
        conflicting={**body,"pay_invoice_id":"different-pay-invoice-001"}
        mismatch=client.post(endpoint,json=conflicting,headers={"x-pay-authority-proof":sign(
            api.PayIntentInput(**conflicting),"intent",{**trust,
                "merchant_wallet_invoice_id":conflicting["pay_invoice_id"]})})
        assert mismatch.status_code==403
        # Same invoice identifier with mutated immutable economic terms is not an idempotent replay.
        revised={**body,"asset_amount":"2000000000000000000"}
        revised_trust={**trust,"asset_amount":revised["asset_amount"]}
        changed=client.post(endpoint,json=revised,headers={"x-pay-authority-proof":sign(
            api.PayIntentInput(**revised),"intent",revised_trust)})
        assert changed.status_code==409,changed.text
        identical=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",trust)})
        assert identical.status_code==202 and identical.json()["intent_id"]==intent_id
        claims={"reservation_id":str(reservation_id),"intent_id":intent_id,
                "pay_invoice_id":body["pay_invoice_id"],"pay_payment_id":"pay-bnbr1-001",
                "receipt_hash":"0x"+"a"*64,"chain_id":420,"asset":body["asset"],
                "asset_amount":body["asset_amount"],"merchant_id":body["merchant_id"],
                "payout_controller":body["payout_controller"],"finality":"FINALIZED"}
        proof=api.PayFinalityInput(**claims)
        no_finality=client.post("/v1/bnb/internal/pay/finality",json=claims,headers={
            "x-pay-authority-proof":sign(proof,"finality",{"chain_id":420,
                "asset":body["asset"],"payment_id":claims["pay_payment_id"],"genesis_hash":"a"*64})})
        assert no_finality.status_code==403
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/receipt",headers=headers).status_code==404
        authorized={"finality_verified":True,"canonical_receipt":"fixture-block-log-proof",
                    "chain_id":420,"asset":body["asset"],
                    "payment_id":claims["pay_payment_id"],"genesis_hash":"a"*64,
                    "guest_wallet_payment_verified":True,"guest_subject":guest,
                    "guest_wallet_invoice_id":draft["invoice_id"],
                    "guest_wallet_payment_id":claims["pay_payment_id"],
                    "guest_wallet_reservation_id":str(reservation_id),"guest_wallet_economic_quote_sha256":frozen["snapshot_sha256"],"guest_wallet_maximum_payment":terms["maximum_payment"],"guest_wallet_asset":terms["asset"]}
        missing_guest=client.post("/v1/bnb/internal/pay/finality",json=claims,
            headers={"x-pay-authority-proof":sign(proof,"finality",{**authorized,"guest_wallet_payment_verified":False})})
        assert missing_guest.status_code==403,missing_guest.text
        result=client.post("/v1/bnb/internal/pay/finality",json=claims,
            headers={"x-pay-authority-proof":sign(proof,"finality",authorized)})
        assert result.status_code==202,result.text
        assert result.json()["confirmed"] is True
        assert client.get(f"/v1/bnb/reservations/{reservation_id}",
                          headers=headers).json()["confirmed"] is True
        checked=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert checked.status_code==200 and checked.json()["confirmed"] is True
        assert checked.json()["payment_id"]==claims["pay_payment_id"]
        canonical=client.get(f"/v1/bnb/reservations/{reservation_id}/receipt",headers=headers)
        assert canonical.status_code==200
        assert canonical.json()["receipt_hash"]==claims["receipt_hash"]
        assert canonical.json()["finality"]=="FINALIZED"
        assert canonical.json()["onchain_receipt_verified_by_bnb"] is False
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/receipt").status_code==401
        assert client.post(f"/v1/bnb/reservations/{reservation_id}/cancel",
                           headers=headers).status_code==409
        assert client.post(f"/v1/bnb/reservations/{reservation_id}/expire",
                           headers=headers).status_code==409
        repeated=client.post("/v1/bnb/internal/pay/finality",json=claims,headers={
            "x-pay-authority-proof":sign(proof,"finality",authorized)})
        assert repeated.status_code==202,repeated.text
        assert repeated.json()["replayed"] is False or repeated.json()["confirmed"] is True
        # Revocation denies user mutations without disabling independent Pay.
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("UPDATE bnb_identity_session SET revoked_at=now() WHERE subject=%s",(guest,))
        assert client.post(checkout_path,headers=headers).status_code==401
        assert client.post(f"/v1/bnb/reservations/{reservation_id}/cancel",headers=headers).status_code==401
        after_revocation=client.post("/v1/bnb/internal/pay/finality",json=claims,headers={
            "x-pay-authority-proof":sign(proof,"finality",authorized)})
        assert after_revocation.status_code==202,after_revocation.text
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT COUNT(*) FROM bnb_pay_finality_event WHERE reservation_id=%s",
                             (reservation_id,)).fetchone()[0]==1
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_pay_finality_event WHERE reservation_id=%s",
                      (reservation_id,))
            c.execute("DELETE FROM bnb_pay_intent WHERE reservation_id=%s",(reservation_id,))
            c.execute("DELETE FROM bnb_reservation WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_policy WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))



def test_bnb_r11_replacement_finality_notifications_and_process_restart(fixture_property,monkeypatch):
    pid,headers=fixture_property
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("INSERT INTO bnb_booking_policy(property_id,instant_enabled) VALUES (%s,true)",(pid,))
    hold=make_bnb25_hold(pid,headers,"bnbr11-quote-00001","bnbr11-held-00001")
    assert hold.status_code==201,hold.text
    sent=client.post("/v1/bnb/booking-requests",headers={
        **headers,"idempotency-key":"bnbr11-booking-00001"},json={
        "hold_id":hold.json()["id"],"request_type":"instant"})
    assert sent.status_code==201,sent.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        row=c.execute("""SELECT r.id,r.quote_id,q.calculation,p.currency,
            r.guest_subject,p.host_subject FROM bnb_reservation r
            JOIN bnb_price_quote q ON q.id=r.quote_id
            JOIN bnb_property p ON p.id=r.property_id WHERE r.booking_request_id=%s""",
            (sent.json()["id"],)).fetchone()
    reservation_id,quote_id,calc,currency,guest,host=row
    body={"reservation_id":str(reservation_id),"quote_id":str(quote_id),
          "merchant_id":"merchant-fixture","payout_controller":"controller-fixture",
          "chain_id":420,"asset":"native:$420","asset_amount":"1000000000000000000",
          "pay_invoice_id":"invoice-bnbr11-001",
          "pay_invoice_expires":(datetime.now(timezone.utc)+timedelta(minutes=10)).isoformat()}
    endpoint="/v1/bnb/internal/pay/intents"
    assert client.post(endpoint,json=body).status_code==401
    assert client.post(endpoint,json=body,headers={"x-pay-authority-proof":"invalid"}).status_code==503
    private=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    issuer="https://pay.test.invalid"
    monkeypatch.setenv("BNB_PAY_PUBLIC_KEY_PEM",private.public_key().public_bytes(
        Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
    monkeypatch.setenv("BNB_PAY_ISSUER",issuer)
    monkeypatch.setenv("BNB_PAY_AUDIENCE","bnb-pay")
    def sign(model,purpose,extra=None):
        now=int(time.time())
        claims={"iss":issuer,"aud":"bnb-pay","sub":"pay-service-fixture",
            "iat":now,"nbf":now,"exp":now+120,"jti":str(uuid4()),
            "purpose":"pay-"+purpose,"authority":"420Pay",
            "registry_version":"test-registry-v1",
            "payload_hash":hashlib.sha256(model.model_dump_json().encode()).hexdigest(),
            **(extra or {})}
        return jwt.encode(claims,private,algorithm="RS256")
    model=api.PayIntentInput(**body)
    trust={"merchant_id":body["merchant_id"],"payout_controller":body["payout_controller"],
           "merchant_activated":True,"guest_subject":guest,"host_subject":host,
           "wallet_consent_verified":True,"wallet_consent_invoice_id":body["pay_invoice_id"],
           "wallet_consent_quote_id":str(quote_id),
           "wallet_consent_reservation_id":str(reservation_id),
           "quoted_minor":calc["total_minor"],"currency":currency,
           "chain_id":420,"asset":"native:$420","asset_amount":body["asset_amount"],
           "route_kind":"native_420","native_420_route_approved":True,
           "priced_asset_conversion_approved":True}
    try:
        bad=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"quoted_minor":1})})
        assert bad.status_code==409
        wrong_chain=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"chain_id":421})})
        assert wrong_chain.status_code==403
        unapproved=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"native_420_route_approved":False})})
        assert unapproved.status_code==403
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/payment").status_code==401
        before=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert before.status_code==200 and before.json()["payment_state"]=="unavailable"
        missing_consent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"wallet_consent_verified":False})})
        assert missing_consent.status_code==403
        wrong_consent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",{**trust,"wallet_consent_invoice_id":"foreign-invoice"})})
        assert wrong_consent.status_code==403
        intent=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(model,"intent",trust)})
        assert intent.status_code==202,intent.text
        assert intent.json()["confirmed"] is False
        pending=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert pending.status_code==200 and pending.json()["payment_state"]=="pending"
        assert not pending.json()["wallet_execution_available"]
        intent_id=intent.json()["intent_id"]
        conflicting={**body,"pay_invoice_id":"different-pay-invoice-001"}
        mismatch=client.post(endpoint,json=conflicting,headers={"x-pay-authority-proof":sign(
            api.PayIntentInput(**conflicting),"intent",{**trust,
                "wallet_consent_invoice_id":conflicting["pay_invoice_id"]})})
        assert mismatch.status_code==409
        # Same invoice identifier with mutated immutable economic terms is not an idempotent replay.
        revised={**body,"asset_amount":"2000000000000000000"}
        revised_trust={**trust,"asset_amount":revised["asset_amount"]}
        changed=client.post(endpoint,json=revised,headers={"x-pay-authority-proof":sign(
            api.PayIntentInput(**revised),"intent",revised_trust)})
        assert changed.status_code==409,changed.text
        identical=client.post(endpoint,json=body,headers={"x-pay-authority-proof":sign(
            model,"intent",trust)})
        assert identical.status_code==202 and identical.json()["intent_id"]==intent_id
        claims={"reservation_id":str(reservation_id),"intent_id":intent_id,
                "pay_invoice_id":body["pay_invoice_id"],"pay_payment_id":"pay-bnbr11-001",
                "receipt_hash":"0x"+"a"*64,"chain_id":420,"asset":body["asset"],
                "asset_amount":body["asset_amount"],"merchant_id":body["merchant_id"],
                "payout_controller":body["payout_controller"],"finality":"FINALIZED"}
        proof=api.PayFinalityInput(**claims)
        no_finality=client.post("/v1/bnb/internal/pay/finality",json=claims,headers={
            "x-pay-authority-proof":sign(proof,"finality",{"chain_id":420,
                "asset":body["asset"],"payment_id":claims["pay_payment_id"]})})
        assert no_finality.status_code==403
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/receipt",headers=headers).status_code==404
        authorized={"finality_verified":True,"canonical_receipt":"fixture-block-log-proof",
                    "chain_id":420,"asset":body["asset"],
                    "payment_id":claims["pay_payment_id"]}
        result=client.post("/v1/bnb/internal/pay/finality",json=claims,
            headers={"x-pay-authority-proof":sign(proof,"finality",authorized)})
        assert result.status_code==202,result.text
        assert result.json()["confirmed"] is True
        assert client.get(f"/v1/bnb/reservations/{reservation_id}",
                          headers=headers).json()["confirmed"] is True
        checked=client.get(f"/v1/bnb/reservations/{reservation_id}/payment",headers=headers)
        assert checked.status_code==200 and checked.json()["confirmed"] is True
        assert checked.json()["payment_id"]==claims["pay_payment_id"]
        canonical=client.get(f"/v1/bnb/reservations/{reservation_id}/receipt",headers=headers)
        assert canonical.status_code==200
        assert canonical.json()["receipt_hash"]==claims["receipt_hash"]
        assert canonical.json()["finality"]=="FINALIZED"
        assert canonical.json()["onchain_receipt_verified_by_bnb"] is False
        assert client.get(f"/v1/bnb/reservations/{reservation_id}/receipt").status_code==401
        assert client.post(f"/v1/bnb/reservations/{reservation_id}/cancel",
                           headers=headers).status_code==409
        assert client.post(f"/v1/bnb/reservations/{reservation_id}/expire",
                           headers=headers).status_code==409
        repeated=client.post("/v1/bnb/internal/pay/finality",json=claims,headers={
            "x-pay-authority-proof":sign(proof,"finality",authorized)})
        assert repeated.status_code==202,repeated.text
        assert repeated.json()["replayed"] is False or repeated.json()["confirmed"] is True
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT COUNT(*) FROM bnb_pay_finality_event WHERE reservation_id=%s",
                             (reservation_id,)).fetchone()[0]==1
        # R13: retain an immutable allocation and a previously delivered payout.
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("""INSERT INTO bnb_settlement_split
                (reservation_id,pay_payment_id,chain_id,asset,captured_amount,
                 host_recipient,platform_recipient,developer_recipient,host_amount,
                 platform_amount,developer_amount,retained_amount,policy_version,canonical_split_id)
                VALUES (%s,%s,420,'native:$420',1000000000000000000,
                'host-wallet','platform-wallet','developer-wallet',700000000000000000,
                150000000000000000,50000000000000000,100000000000000000,'r13-policy','r13-recovery-split')""",
                (reservation_id,claims["pay_payment_id"]))
            c.execute("""INSERT INTO bnb_pay_disbursement
                (id,reservation_id,kind,pay_operation_id,recipient,amount,chain_id,asset,state,policy_version,pay_receipt_hash)
                VALUES (%s,%s,'developer','r13-recovery-developer','developer-wallet',50000000000000000,420,'native:$420','finalized','r13-policy',%s)""",
                (uuid4(),reservation_id,"0x"+"d"*64))
        reversal={"reservation_id":str(reservation_id),"pay_invoice_id":body["pay_invoice_id"],
                  "pay_attempt_id":"r11-revocation","failure_code":"reorg"}
        revocation={"pay_attempt_id":reversal["pay_attempt_id"],"failure_code":"reorg",
                    "canonical_finality_revocation_verified":True,
                    "original_pay_invoice_id":body["pay_invoice_id"],
                    "original_pay_payment_id":claims["pay_payment_id"],
                    "original_receipt_hash":claims["receipt_hash"],"chain_id":420,"asset":body["asset"],
                    "settlement_authority":"420Pay","economic_event_verified":True}
        def reverse():
            return client.post("/v1/bnb/internal/pay/failures",json=reversal,headers={
                "x-pay-authority-proof":sign(api.PayFailureInput(**reversal),"failure",revocation)})
        response=reverse()
        assert response.status_code==202,response.text
        assert response.json()["confirmed"] is False
        assert reverse().json()["replayed"] is True
        receipt_path=f"/v1/bnb/reservations/{reservation_id}/receipt"
        assert client.get(receipt_path,headers=headers).json()["confirmation_current"] is False
        dashboard="/v1/bnb/account/reservations"
        def notices(rows):
            row=next(x for x in rows if x["id"]==str(reservation_id))
            return row["recovery_notices"]
        before=notices(client.get(dashboard,headers=headers).json())
        assert len([n for n in before if n["type"]=="confirmation_withdrawn"])==1
        assert all(n["delivery_status"]=="in_app_only" for n in before)
        host_path=f"/v1/bnb/account/properties/{pid}/notifications"
        assert client.get(host_path,headers=headers).status_code==404
        assert client.get(dashboard).status_code==401
        host_key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
        with monkeypatch.context() as host_scope:
            host_scope.setenv("BNB_IDENTITY_PUBLIC_KEY_PEM",host_key.public_key().public_bytes(
                Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
            now=int(time.time())
            token=jwt.encode(dict(sub=host,iss=os.environ["BNB_IDENTITY_ISSUER"],
                aud=os.environ["BNB_IDENTITY_AUDIENCE"],iat=now,nbf=now,exp=now+300,
                jti="r11-host-"+uuid4().hex),host_key,algorithm="RS256")
            host_headers={"authorization":"Bearer "+token}
            host_session=client.post("/v1/bnb/account/session",headers=host_headers)
            assert host_session.status_code==201,host_session.text
            try:
                rows=client.get(host_path,headers=host_headers)
                assert rows.status_code==200,rows.text
                host_notices=[n for n in rows.json() if n.get("reservation_id")==str(reservation_id)]
                assert {n["id"] for n in host_notices}=={n["id"] for n in before}
                assert all(n["delivery_status"]=="in_app_only" for n in host_notices)
                assert client.get(dashboard,headers=host_headers).json()==[]
            finally:
                with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
                    c.execute("DELETE FROM bnb_identity_session WHERE id=%s",(host_session.json()["session_id"],))
        # Independently start and stop API processes against the same durable database.
        import subprocess,sys,socket,urllib.request,urllib.error,json
        def fresh_process_read():
            with socket.socket() as sock:
                sock.bind(("127.0.0.1",0))
                port=sock.getsockname()[1]
            process=subprocess.Popen([sys.executable,"-m","uvicorn","api:app","--host","127.0.0.1",
                "--port",str(port)],cwd=str(Path(__file__).resolve().parents[1]),
                env=os.environ.copy(),stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            try:
                root=f"http://127.0.0.1:{port}"
                for _ in range(60):
                    try:
                        with urllib.request.urlopen(root+"/health/ready",timeout=1) as ready:
                            if ready.status==200:break
                    except (OSError,urllib.error.URLError):
                        time.sleep(.2)
                else:pytest.fail("R11 API process did not become ready")
                def get(path):
                    with urllib.request.urlopen(urllib.request.Request(root+path,headers=headers),timeout=10) as res:
                        return json.load(res)
                return notices(get(dashboard)),get(receipt_path)
            finally:
                process.terminate()
                try:process.wait(timeout=5)
                except subprocess.TimeoutExpired:process.kill();process.wait()
        restarted,history=fresh_process_read()
        assert restarted==before
        assert history["confirmation_current"] is False
        replacement={**claims,"pay_payment_id":"r11-replacement-payment","receipt_hash":"0x"+"b"*64}
        replacement_proof={**authorized,"payment_id":replacement["pay_payment_id"],
            "revocation_attempt_id":reversal["pay_attempt_id"],
            "original_pay_payment_id":claims["pay_payment_id"],
            "original_receipt_hash":claims["receipt_hash"],
            "replacement_finality_verified":True,"independent_dispute_resolution_verified":True,
            "payout_release_verified":True,
            "recovery_liabilities_reconciled":True,"canonical_split_id":"r13-recovery-split",
            "replacement_same_economic_obligation_verified":True,
            "recovery_ledger_sha256":hashlib.sha256(json.dumps([{"operation_id":"r13-recovery-developer","kind":"developer","amount":"50000000000000000","state":"finalized","recipient":"developer-wallet"}],sort_keys=True,separators=(",",":")).encode()).hexdigest()}
        def replace_finality(proof):
            return client.post("/v1/bnb/internal/pay/finality",json=replacement,headers={
                "x-pay-authority-proof":sign(api.PayFinalityInput(**replacement),"finality",proof)})
        denied=replace_finality({**replacement_proof,"payout_release_verified":False})
        assert denied.status_code==409,denied.text
        assert replace_finality({**replacement_proof,"recovery_ledger_sha256":"wrong"}).status_code==409
        accepted=replace_finality(replacement_proof)
        assert accepted.status_code==202,accepted.text
        assert accepted.json()["confirmed"] is True
        assert replace_finality(replacement_proof).json()["replayed"] is True
        after,current=fresh_process_read()
        assert current["confirmation_current"] is True
        assert current["receipt_hash"]==replacement["receipt_hash"]
        assert len(after)==len(before)+1
        assert {n["id"] for n in before} < {n["id"] for n in after}
        settlement=client.get(f"/v1/bnb/reservations/{reservation_id}/settlement",headers=headers).json()
        assert settlement["payout_suspended"] is False
        assert settlement["captured_amount"]=="1000000000000000000"
        assert settlement["finalized_amount"]=="50000000000000000"
        assert settlement["available_funds"] is None
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            assert c.execute("SELECT count(*) FROM bnb_pay_finality_event WHERE reservation_id=%s",(reservation_id,)).fetchone()==(2,)
            assert c.execute("SELECT status FROM bnb_hold WHERE id=%s",(hold.json()["id"],)).fetchone()==("confirmed",)
    finally:
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
            c.execute("DELETE FROM bnb_outbox WHERE payload->>'reservation_id'=%s",(str(reservation_id),))
            c.execute("DELETE FROM bnb_pay_failure_event WHERE reservation_id=%s",(reservation_id,))
            c.execute("DELETE FROM bnb_pay_finality_event WHERE reservation_id=%s",
                      (reservation_id,))
            c.execute("DELETE FROM bnb_pay_disbursement WHERE reservation_id=%s",(reservation_id,))
            c.execute("DELETE FROM bnb_settlement_split WHERE reservation_id=%s",(reservation_id,))
            c.execute("DELETE FROM bnb_pay_intent WHERE reservation_id=%s",(reservation_id,))
            c.execute("DELETE FROM bnb_reservation WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_request WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_booking_policy WHERE property_id=%s",(pid,))
            c.execute("DELETE FROM bnb_audit WHERE resource_id=%s",(pid,))

