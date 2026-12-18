"""BNB-R4 PostgreSQL transaction fences and authenticated route inventory."""
import ast
import os
import time
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime,timedelta,timezone
from pathlib import Path
from uuid import uuid4
import psycopg
import pytest
from fastapi import HTTPException
from test_postgres_adversarial import api, client, fixture_property, make_bnb25_hold

def test_all_session_routes_fenced():
    tree=ast.parse(Path(api.__file__).read_text())
    count=0
    fenced_routes=set()
    for fn in tree.body:
        if not isinstance(fn,ast.FunctionDef) or not any(isinstance(d,ast.Call) and isinstance(d.func,ast.Attribute) and isinstance(d.func.value,ast.Name) and d.func.value.id=="app" for d in fn.decorator_list):
            continue
        calls=[n for n in ast.walk(fn) if isinstance(n,ast.Call) and isinstance(n.func,ast.Name)]
        assert not any(n.func.id=="active_subject" for n in calls),fn.name
        if not any(n.func.id=="session_proof" for n in calls):continue
        for w in (n for n in ast.walk(fn) if isinstance(n,ast.With)):
            for item in w.items:
                if isinstance(item.context_expr,ast.Call) and isinstance(item.context_expr.func,ast.Name) and item.context_expr.func.id=="db":
                    fences=[n for n in w.body if isinstance(n,ast.Expr) and isinstance(n.value,ast.Call) and isinstance(n.value.func,ast.Name) and n.value.func.id=="fence_session"]
                    assert len(fences)==1,fn.name
                    count+=1
                    fenced_routes.add(fn.name)
    assert count==72
    assert {'canonical_messenger_authorization','canonical_messenger_operation','arbitration_intent','arbitration_cases'} <= fenced_routes

def wait_for_lock(dsn,pid):
    deadline=time.monotonic()+8
    while time.monotonic()<deadline:
        with psycopg.connect(dsn) as monitor:
            row=monitor.execute("SELECT wait_event_type FROM pg_stat_activity WHERE pid=%s",(pid,)).fetchone()
            if row and row[0]=="Lock":return
        time.sleep(.025)
    pytest.fail("expected PostgreSQL lock wait")

@pytest.mark.parametrize("change",["revoke","recover","disable"])
def test_revocation_first_blocks_booking_and_listing(fixture_property,change):
    pid,headers=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    hold=make_bnb25_hold(pid,headers,"r4-quote-"+str(uuid4()),"r4-hold-"+str(uuid4()))
    assert hold.status_code==201,hold.text
    proof=api.session_proof(headers["authorization"])
    with psycopg.connect(dsn) as lock:
        lock.execute("SELECT subject FROM bnb_account WHERE subject=%s FOR UPDATE",(proof["subject"],))
        if change=="revoke":
            lock.execute("UPDATE bnb_identity_session SET revoked_at=now() WHERE subject=%s",(proof["subject"],))
        elif change=="recover":
            lock.execute("UPDATE bnb_account SET recovery_epoch=recovery_epoch+1 WHERE subject=%s",(proof["subject"],))
        else:
            # Use actual allowed account state from the schema.
            lock.execute("UPDATE bnb_account SET state='suspended' WHERE subject=%s",(proof["subject"],))
        with ThreadPoolExecutor(max_workers=2) as pool:
            a=pool.submit(client.post,"/v1/bnb/booking-requests",json={"hold_id":hold.json()["id"],"request_type":"request"},headers={**headers,"idempotency-key":"r4-book-"+str(uuid4())})
            b=pool.submit(client.post,"/v1/bnb/properties",json={"title":"R4 forbidden listing","public_region":"Fixture","capacity":1,"nightly_minor":100,"currency":"CAD"},headers=headers)
            # Neither protected endpoint may complete before the revocation commits.
            time.sleep(.15)
            lock.commit()
            assert a.result(timeout=15).status_code==401
            assert b.result(timeout=15).status_code==401
    with psycopg.connect(dsn) as c:
        assert c.execute("SELECT count(*) FROM bnb_booking_request WHERE property_id=%s",(pid,)).fetchone()[0]==0
        assert c.execute("SELECT count(*) FROM bnb_property WHERE host_subject=%s AND title='R4 forbidden listing'",(proof["subject"],)).fetchone()[0]==0

def test_mutation_first_serializes_revocation_and_rollback(fixture_property):
    _,headers=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    proof=api.session_proof(headers["authorization"])
    with psycopg.connect(dsn) as c, psycopg.connect(dsn) as revoke:
        api.fence_session(c,proof)
        event=uuid4()
        c.execute("INSERT INTO bnb_audit(id,subject,action,resource_id) VALUES (%s,%s,'bnb.r4.fixture',%s)",(event,proof["subject"],uuid4()))
        with ThreadPoolExecutor(max_workers=1) as pool:
            future=pool.submit(revoke.execute,"UPDATE bnb_identity_session SET revoked_at=now() WHERE subject=%s",(proof["subject"],))
            try:wait_for_lock(dsn,revoke.info.backend_pid)
            finally:c.rollback()
            future.result(timeout=10)
            revoke.commit()
        with pytest.raises(HTTPException,match="SESSION_NOT_ACTIVE"):
            api.fence_session(c,proof)
        c.rollback()
        assert c.execute("SELECT count(*) FROM bnb_audit WHERE id=%s",(event,)).fetchone()[0]==0


@pytest.mark.parametrize("capability",["edit_listing","edit_calendar","handle_requests"])
def test_manager_removal_serializes_with_actual_scope(fixture_property,capability):
    pid,headers=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    proof=api.session_proof(headers["authorization"])
    with psycopg.connect(dsn) as c:
        c.execute("""INSERT INTO bnb_property_grant(property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES (%s,%s,%s,now()+interval '1 hour','verified-host')""",(pid,proof["subject"],capability))
    try:
        with psycopg.connect(dsn) as c, psycopg.connect(dsn) as revoke:
            api.fence_session(c,proof)
            api.host_scope(c,pid,proof["subject"],capability)
            with ThreadPoolExecutor(max_workers=1) as pool:
                def remove():
                    revoke.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(pid,))
                    revoke.execute("UPDATE bnb_property_grant SET revoked_at=now() WHERE property_id=%s AND capability=%s",(pid,capability))
                    revoke.commit()
                future=pool.submit(remove)
                try:wait_for_lock(dsn,revoke.info.backend_pid)
                finally:c.commit()
                future.result(timeout=10)
            api.fence_session(c,proof)
            with pytest.raises(HTTPException,match="NOT_FOUND"):
                api.host_scope(c,pid,proof["subject"],capability)
            c.rollback()
    finally:
        with psycopg.connect(dsn) as c:
            c.execute("DELETE FROM bnb_property_grant WHERE property_id=%s",(pid,))

def test_recovery_epoch_and_revoked_session_cannot_reestablish(fixture_property):
    _,headers=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    proof=api.session_proof(headers["authorization"])
    with psycopg.connect(dsn) as c:
        c.execute("UPDATE bnb_account SET recovery_epoch=recovery_epoch+1 WHERE subject=%s",(proof["subject"],))
    response=client.post("/v1/bnb/account/session",headers=headers)
    assert response.status_code==401
    assert response.json()["detail"]=="SESSION_EPOCH_REVOKED"
    with psycopg.connect(dsn) as c:
        c.execute("UPDATE bnb_identity_session SET revoked_at=now() WHERE subject=%s",(proof["subject"],))
    assert client.post("/v1/bnb/account/session",headers=headers).status_code==401


def test_two_api_processes_observe_committed_revocation(fixture_property):
    import json,socket,subprocess,sys,urllib.request,urllib.error
    pid,headers=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    proof=api.session_proof(headers["authorization"])
    def port():
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            return sock.getsockname()[1]
    ports=[port(),port()]
    processes=[]
    def request(p):
        req=urllib.request.Request(f"http://127.0.0.1:{p}/v1/bnb/account/saved-stays/{pid}",
            data=b"",headers=headers,method="PUT")
        try:
            with urllib.request.urlopen(req,timeout=15) as result:return result.status
        except urllib.error.HTTPError as error:return error.code
    try:
        for p in ports:
            processes.append(subprocess.Popen([sys.executable,"-m","uvicorn","api:app","--host","127.0.0.1","--port",str(p)],
                cwd=str(Path(api.__file__).parent),env=os.environ.copy(),stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL))
        for p in ports:
            for attempt in range(80):
                try:
                    with urllib.request.urlopen(f"http://127.0.0.1:{p}/health/ready",timeout=1) as result:
                        if result.status==200:break
                except OSError:time.sleep(.15)
            else:pytest.fail("independent API did not start")
        with psycopg.connect(dsn) as c:
            c.execute("SELECT subject FROM bnb_account WHERE subject=%s FOR UPDATE",(proof["subject"],))
            c.execute("UPDATE bnb_identity_session SET revoked_at=now() WHERE subject=%s",(proof["subject"],))
            with ThreadPoolExecutor(max_workers=2) as pool:
                jobs=[pool.submit(request,p) for p in ports]
                time.sleep(.2)
                c.commit()
                assert [job.result(timeout=20) for job in jobs]==[401,401]
        with psycopg.connect(dsn) as c:
            assert c.execute("SELECT count(*) FROM bnb_guest_saved_stay WHERE property_id=%s",(pid,)).fetchone()[0]==0
    finally:
        for proc in processes:
            proc.terminate()
        for proc in processes:
            try:proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill();proc.wait()


@pytest.mark.parametrize("change",["revoke","recover","disable"])
def test_messenger_context_session_fence_precedes_resource_lookup(fixture_property,change):
    _,headers=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    proof=api.session_proof(headers["authorization"])
    url="/v1/bnb/booking-requests/"+str(uuid4())+"/messenger/authorization"
    assert client.get(url,headers=headers).status_code==404
    with psycopg.connect(dsn) as lock:
        lock.execute("SELECT subject FROM bnb_account WHERE subject=%s FOR UPDATE",(proof["subject"],))
        if change=="revoke":
            lock.execute("UPDATE bnb_identity_session SET revoked_at=now() WHERE subject=%s",(proof["subject"],))
        elif change=="recover":
            lock.execute("UPDATE bnb_account SET recovery_epoch=recovery_epoch+1 WHERE subject=%s",(proof["subject"],))
        else:
            lock.execute("UPDATE bnb_account SET state='suspended' WHERE subject=%s",(proof["subject"],))
        with ThreadPoolExecutor(max_workers=1) as pool:
            future=pool.submit(client.get,url,headers=headers)
            time.sleep(.15)
            lock.commit()
            result=future.result(timeout=15)
            assert result.status_code==401,result.text
