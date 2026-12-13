"""BNB-R6: retired proxy credentials cannot authorize user operations."""
import ast
import hashlib
import hmac
import os
import time
from pathlib import Path
from uuid import uuid4

import psycopg
import pytest
from test_account_sessions import api, client, actor

def retired_headers(subject="forged-host"):
    secret="r6-fixture-only-secret-not-a-real-credential"
    timestamp=str(int(time.time()))
    signature=hmac.new(secret.encode(),f"bnb-v1\\n{subject}\\nhost\\n{timestamp}".encode(),hashlib.sha256).hexdigest()
    return {"x-authenticated-subject":subject,"x-authenticated-role":"host",
        "x-authenticated-signed-at":timestamp,"x-authenticated-signature":signature}

def test_runtime_has_no_legacy_auth_adapter_or_header_parameters():
    tree=ast.parse(Path(api.__file__).read_text())
    assert not hasattr(api,"principal")
    assert not any(isinstance(n,ast.Import) and any(a.name=="hmac" for a in n.names) for n in ast.walk(tree))
    assert not any(isinstance(n,ast.Name) and n.id=="principal" for n in ast.walk(tree))
    for route in api.app.routes:
        if not getattr(route,"dependant",None):
            continue
        assert not any(p.alias.lower().startswith("x-authenticated-") for p in route.dependant.header_params)

def test_even_correctly_signed_retired_headers_fail_before_database(monkeypatch):
    monkeypatch.setenv("BNB_IDENTITY_ASSERTION_SECRET","r6-fixture-only-secret-not-a-real-credential")
    monkeypatch.setenv("BNB_TRUSTED_IDENTITY_PROXY","true")
    def forbidden_db():
        pytest.fail("legacy headers reached database")
    monkeypatch.setattr(api,"db",forbidden_db)
    headers=retired_headers()
    pid=str(uuid4())
    assert client.post("/v1/bnb/account/session",headers=headers).status_code==401
    assert client.post("/v1/bnb/properties",headers=headers,json={
        "title":"Forged property","public_region":"Fixture","capacity":1,
        "nightly_minor":100,"currency":"CAD"}).status_code==401
    assert client.get(f"/v1/bnb/account/property/{pid}/access",headers=headers,
        params={"capability":"edit_listing"}).status_code==401
    assert client.put(f"/v1/bnb/account/saved-stays/{pid}",headers=headers).status_code==401
    assert client.post("/v1/bnb/account/recover",headers=headers).status_code==401

def test_valid_bearer_exclusive_identity_and_revocation(actor,monkeypatch):
    subject,headers=actor
    monkeypatch.setenv("BNB_IDENTITY_ASSERTION_SECRET","r6-fixture-only-secret-not-a-real-credential")
    forged=retired_headers("different-host")
    pid=str(uuid4())
    mixed={**headers,**forged}
    route=f"/v1/bnb/account/property/{pid}/access"
    params={"capability":"edit_listing"}
    assert client.get(route,headers=mixed,params=params).status_code==401
    session=client.post("/v1/bnb/account/session",headers=mixed)
    assert session.status_code==201,session.text
    assert session.json()["subject"]==subject
    assert session.json()["host_verified"] is False
    access=client.get(route,headers=mixed,params=params)
    assert access.status_code==200 and access.json()["allowed"] is False
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        assert c.execute("SELECT count(*) FROM bnb_account WHERE subject=%s",("different-host",)).fetchone()[0]==0
    revoked=client.post("/v1/bnb/account/sessions/"+session.json()["session_id"]+"/revoke",headers=mixed)
    assert revoked.status_code==200
    assert client.get(route,headers=mixed,params=params).status_code==401
    assert client.get(route,headers=forged,params=params).status_code==401
    assert client.post("/v1/bnb/account/session",headers=mixed).status_code==401
