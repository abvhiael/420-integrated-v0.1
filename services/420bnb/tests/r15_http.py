"""Authenticated Chromium fixture. Run only against a disposable migrated database."""
import os
import socket
import threading
import time
from uuid import uuid4

import jwt
import psycopg
import pytest
import uvicorn
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from fastapi.responses import FileResponse
from fastapi.staticfiles import StaticFiles
from pathlib import Path


def start(subjects=None, suite=None):
    if os.getenv("R15_DISPOSABLE_DATABASE") != "yes" or os.getenv("BNB_ENV")=="production":
        raise RuntimeError("R15 browser qualification requires an isolated test database")
    import test_postgres_adversarial as fixtures
    managed=subjects is not None
    subjects=subjects or dict(guest='guest-fixture',host='verified-host',other='second-host')
    guest,host,other_subject=(subjects[k] for k in ('guest','host','other'))
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
        if db.execute("SELECT EXISTS(SELECT 1 FROM bnb_account)").fetchone()[0]:
            raise RuntimeError("Expected empty BnB account table")
    patch=pytest.MonkeyPatch()
    controller_key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
    def approve_controller(pid, subject):
        if not managed:
            return
        issuer="https://r15-property-issuer.test.invalid"
        audience="420bnb-property"
        patch.setenv("BNB_PROPERTY_ISSUER",issuer)
        patch.setenv("BNB_PROPERTY_AUDIENCE",audience)
        patch.setenv("BNB_PROPERTY_PUBLIC_KEY_PEM",controller_key.public_key().public_bytes(
            Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
        now=int(time.time())
        claims=dict(iss=issuer,aud=audience,sub=subject,iat=now,nbf=now-1,
                    exp=now+240,jti=str(uuid4()),purpose="property-controller-verify",
                    property_id=str(pid),revision=1,property_version=1,
                    controller_subject=subject,previous_controller_subject=subject,
                    place_id="fixture-place",jurisdiction_id="FIXTURE_ONLY",
                    evidence_reference="disposable-r15-controller",
                    legal_authority="property-control")
        proof=jwt.encode(claims,controller_key,algorithm="RS256")
        result=fixtures.client.post("/v1/bnb/internal/property-controller/verify",json={"proof":proof})
        assert result.status_code==200,result.text
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
            # Reissue the isolated test fixture against its exact current policy and place.
            db.execute("""UPDATE bnb_compliance_eligibility e SET jurisdiction_policy_revision=j.revision,
                jurisdiction_policy_jti=j.proof_jti,location_proof_jti=b.proof_jti,approved_place_id=b.place_id
                FROM bnb_travel_place_binding b JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=b.jurisdiction_id
                WHERE e.property_id=b.property_id AND e.property_id=%s""",(pid,))
            assert db.execute("SELECT bnb_current_legal_authority(%s)",(pid,)).fetchone()==(True,)
    session_headers = None
    if suite:
        tokens = suite.exchange(fixtures.client, patch)
        session_headers = {"authorization":"Bearer "+tokens["guest"]}
    fixture=fixtures.fixture_property.__wrapped__(patch,guest_subject=guest,host_subject=host,session_headers=session_headers)
    pid,headers=next(fixture)
    approve_controller(pid,host)
    held=fixtures.make_bnb25_hold(pid,headers,"r15-browser-quote","r15-browser-hold")
    assert held.status_code==201,held.text
    created=fixtures.client.post("/v1/bnb/booking-requests",headers={
        **headers,"idempotency-key":"r15-browser-request"},json={
        "hold_id":held.json()["id"],"request_type":"request"})
    assert created.status_code==201,created.text
    rid=created.json()["id"]
    other_fixture=fixtures.fixture_property.__wrapped__(patch,guest_subject=guest,host_subject=other_subject,session_headers=session_headers)
    other_pid,other_headers=next(other_fixture)
    approve_controller(other_pid,other_subject)
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
        db.execute("INSERT INTO bnb_account(subject) VALUES (%s) ON CONFLICT DO NOTHING",(other_subject,))
    other_hold=fixtures.make_bnb25_hold(other_pid,other_headers,"r15-other-quote","r15-other-hold")
    assert other_hold.status_code==201,other_hold.text
    other=fixtures.client.post("/v1/bnb/booking-requests",headers={
        **other_headers,"idempotency-key":"r15-other-request"},json={
        "hold_id":other_hold.json()["id"],"request_type":"request"})
    assert other.status_code==201,other.text
    other_id=other.json()["id"]
    if not suite:
        key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
        patch.setenv("BNB_IDENTITY_PUBLIC_KEY_PEM",key.public_key().public_bytes(
            Encoding.PEM,PublicFormat.SubjectPublicKeyInfo).decode())
        issuer=os.environ["BNB_IDENTITY_ISSUER"]
        # Disposable qualification spans hundreds of real Wallet approvals. Match
        # the isolated session lifetime to the bounded 35-minute CI job; production
        # authentication, revocation and expiry checks are unchanged.
        tokens={}
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
            for actor,subject in (("guest",guest),("host",host),("other",other_subject)):
                sid=str(uuid4())
                now=int(time.time())
                tokens[actor]=jwt.encode(dict(sub=subject,iss=issuer,aud="420bnb",iat=now,
                    nbf=now,exp=now+2100,jti=sid),key,algorithm="RS256")
                db.execute("INSERT INTO bnb_account(subject) VALUES (%s) ON CONFLICT DO NOTHING",(subject,))
                db.execute("""INSERT INTO bnb_identity_session(id,subject,issuer,issuer_session_id,expires_at)
                    VALUES (%s,%s,%s,%s,now()+interval '35 minutes')""",(uuid4(),subject,issuer,sid))
    from fastapi import FastAPI
    app=FastAPI()
    if suite:
        from fastapi.responses import Response
        @app.middleware("http")
        async def enforce_sso(request, call_next):
            bearer = request.headers.get("authorization")
            if bearer:
                role = next((k for k,v in tokens.items() if bearer == "Bearer "+v), None)
                if role is None or not suite.active(role):
                    return Response(status_code=401)
            return await call_next(request)
    web=Path(__file__).resolve().parents[3]/"web/bnb"
    @app.get("/")
    def full_page():
        return FileResponse(web/"index.html",headers={"Cache-Control":"no-store"})
    if (web/"assets").is_dir():
        app.mount("/assets",StaticFiles(directory=web/"assets"),name="bnb-assets")
    app.mount("/",fixtures.api.app)
    class Listener:
        def __init__(self):
            self.port=0
            self.start()
        def start(self):
            sock=socket.socket()
            sock.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
            sock.bind(("127.0.0.1",self.port))
            self.port=sock.getsockname()[1]
            self.server=uvicorn.Server(uvicorn.Config(app,access_log=False,log_level="warning"))
            self.thread=threading.Thread(target=self.server.run,kwargs={"sockets":[sock]},daemon=True)
            self.thread.start()
            for _ in range(200):
                if self.server.started:
                    break
                time.sleep(.025)
            assert self.server.started
        def halt(self):
            self.server.should_exit=True
            self.thread.join(10)
            assert not self.thread.is_alive()
    listener=Listener()
    origin="http://127.0.0.1:"+str(listener.port)
    stopped=False
    def stop():
        nonlocal stopped
        if stopped:
            return
        stopped=True
        try:
            listener.halt()
        finally:
            try:
                other_fixture.close()
            finally:
                try:
                    fixture.close()
                finally:
                    patch.undo()
    stop.listener=listener
    return origin,rid,other_id,tokens,stop
