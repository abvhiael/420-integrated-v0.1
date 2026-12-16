"""Adversarial private ingress redaction and no-store acceptance."""
import logging
from fastapi.testclient import TestClient
from messenger_service import app

def test_private_validation_never_echoes_input(caplog):
    marker="R15-private-canary-9cfe12"
    client=TestClient(app)
    with caplog.at_level(logging.DEBUG):
        for path in ("/v1/bnb/communication","/v1/private/moderation"):
            for body in ([marker], marker, {"ciphertext":marker,"plaintext":marker}):
                response=client.post(path,json=body,headers={"Authorization":"Bearer "+marker})
                assert response.status_code in (403,422)
                assert response.headers["Cache-Control"]=="no-store"
                assert marker not in response.text
        assert marker not in caplog.text

def test_private_ingress_invalid_json_redacted():
    client=TestClient(app)
    response=client.post("/v1/bnb/communication",content='{"private-canary":',headers={"Content-Type":"application/json"})
    assert response.status_code==422
    assert response.json()=={"detail":"INVALID_PRIVATE_REQUEST"}
    assert response.headers["Cache-Control"]=="no-store"


def test_bnb_private_validation_and_exception_telemetry(caplog, monkeypatch):
    import api
    from fastapi.testclient import TestClient
    marker="R15-private-telemetry-canary-679fb"
    path="/v1/bnb/booking-requests/11111111-1111-1111-1111-111111111111/messenger/operation"
    client=TestClient(api.app)
    with caplog.at_level(logging.INFO,logger="bnb.operations"):
        response=client.post(path,json={"operation":marker,"payload":marker,"proof":marker})
        assert response.status_code==422
        assert marker not in response.text
        assert response.headers["Cache-Control"]=="no-store"
        def fail(*args,**kwargs):
            raise RuntimeError(marker)
        monkeypatch.setattr(api,"session_proof",fail)
        response=client.get(path.rsplit("/",1)[0]+"/authorization",headers={"Authorization":"Bearer "+marker})
        assert response.status_code==503
        assert response.json()=={"detail":"SERVICE_UNAVAILABLE"}
        assert response.headers["Cache-Control"]=="no-store"
        assert marker not in caplog.text
        for record in caplog.records:
            if record.name=="bnb.operations":
                assert marker not in repr(record.__dict__)
                assert "11111111-1111-1111-1111-111111111111" not in repr(record.__dict__)
