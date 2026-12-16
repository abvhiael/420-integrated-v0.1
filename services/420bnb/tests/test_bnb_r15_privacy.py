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
