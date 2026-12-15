"""R15 plaintext boundary regressions; does not certify Messenger transport."""
import pytest
from fastapi.testclient import TestClient
import api

@pytest.mark.parametrize("method,suffix,body",[
    ("GET","",None),
    ("POST","",{"body":"private message","nonce":"fixture-nonce"}),
    ("GET","/delivery?device_id=fixture-device",None),
    ("POST","/delivery/ack",{"device_id":"fixture-device","message_id":"00000000-0000-4000-8000-000000000001"}),
])
def test_production_plaintext_routes_fail_closed(monkeypatch,method,suffix,body):
    monkeypatch.setenv("BNB_ENV","production")
    def forbidden(*args,**kwargs):
        raise AssertionError("legacy plaintext handler reached")
    monkeypatch.setattr(api,"session_proof",forbidden)
    response=TestClient(api.app).request(method,
        "/v1/bnb/booking-requests/00000000-0000-4000-8000-000000000001/messages"+suffix,
        json=body)
    assert response.status_code==503,response.text
    assert response.json()["detail"]=="CANONICAL_MESSENGER_REQUIRED"

def test_local_legacy_transport_retained(monkeypatch):
    monkeypatch.setenv("BNB_ENV","test")
    api.require_legacy_message_transport()

def test_canonical_context_requires_authenticated_session(monkeypatch):
    from fastapi import HTTPException
    def reject(*args,**kwargs):
        raise HTTPException(401,"SESSION_REQUIRED")
    monkeypatch.setattr(api,"session_proof",reject)
    response=TestClient(api.app).get(
        "/v1/bnb/booking-requests/00000000-0000-4000-8000-000000000001/messenger/authorization")
    assert response.status_code==401
    assert response.json()["detail"]=="SESSION_REQUIRED"


@pytest.mark.parametrize("environment",[None,"development","staging","testnet","unknown"])
def test_plaintext_closed_without_explicit_test_fixture(monkeypatch,environment):
    from fastapi import HTTPException
    if environment is None:
        monkeypatch.delenv("BNB_ENV",raising=False)
    else:
        monkeypatch.setenv("BNB_ENV",environment)
    with pytest.raises(HTTPException) as rejected:
        api.require_legacy_message_transport()
    assert rejected.value.status_code==503
