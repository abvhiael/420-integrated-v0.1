"""R14 real HTTP handler, cryptography and persistent consumer restart regressions."""
import base64,json,time
from uuid import uuid4
import pytest
from fastapi.testclient import TestClient
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat,PrivateFormat,NoEncryption
import discovery_provenance as provenance
from discovery_read_consumer import create_read_app
from test_bnb55_discovery_feed import database,property_row
from test_bnb32_infrastructure import database as tls_database

def b64(b):return base64.b64encode(b).decode()
def public(k):return b64(k.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw))

def configure(monkeypatch,root,key,revision=1,key_id="first"):
    now=int(time.time())
    m={"schema":"bnb-discovery-manifest/v1","service":"420BnB","environment":"fixture",
        "origin":"https://bnb.example","web_origin":"https://stays.example","registry_revision":revision,
        "chain_id":420,"genesis_hash":"a"*64,"checkpoint":{"height":1,"hash":"b"*64,"finality":"finalized","expires_at":now+300},
        "public_key":public(key),"key_id":key_id,"revoked":False,"expires_at":now+300}
    raw=json.dumps(m).encode()
    for prefix in ("BNB_DISCOVERY","SEARCH_BNB_DISCOVERY","LOCATION_BNB_DISCOVERY"):
        for k,v in {"MANIFEST":b64(raw),"MANIFEST_SIGNATURE":b64(root.sign(raw)),"APPROVAL_KEY":public(root),
            "ENVIRONMENT":"fixture","REGISTRY_REVISION":str(revision),"CHAIN_ID":"420","GENESIS_HASH":"a"*64,
            "CHECKPOINT_HEIGHT":"1","CHECKPOINT_HASH":"b"*64,"REVOKED_KEYS":""}.items():
            monkeypatch.setenv(prefix+"_"+k,v)
    monkeypatch.setenv("BNB_DISCOVERY_SIGNING_KEY",b64(key.private_bytes(Encoding.Raw,PrivateFormat.Raw,NoEncryption())))

def eligible(conn,pid):
    j="r14_"+pid.hex
    c=conn
    c.execute("""INSERT INTO bnb_travel_jurisdiction_policy(jurisdiction_id,decision,issuer,proof_jti,effective_at,expires_at,revision)
        VALUES(%s,'allowed','fixture',%s,now()-interval '1 minute',now()+interval '1 hour',1)""",(j,j+"j"))
    c.execute("""INSERT INTO bnb_travel_place_binding(property_id,place_id,region,country,jurisdiction_id,marker_grid_lat,marker_grid_lon,
        issuer,proof_jti,proof_expires_at,property_version)
        VALUES(%s,'place','Region','CA',%s,49,-124,'fixture',%s,now()+interval '1 hour',1)""",(pid,j,j+"p"))
    c.execute("""INSERT INTO bnb_compliance_eligibility(property_id,jurisdiction_id,decision,license_reference,identity_required,
        issuer,proof_jti,revision,property_version,effective_at,expires_at)
        VALUES(%s,%s,'allowed','license',false,'fixture',%s,1,1,now()-interval '1 minute',now()+interval '1 hour')""",(pid,j,j+"e"))

def test_signed_consumers_rotation_withdrawal_restart_handoff(database,monkeypatch,tmp_path):
    import api
    connect,_,_=database
    monkeypatch.setattr(api,"db",connect)
    root=Ed25519PrivateKey.generate()
    configure(monkeypatch,root,Ed25519PrivateKey.generate())
    with connect() as c:
        pid=property_row(c)
        eligible(c,pid)
    source=TestClient(api.app)
    def fetch(url,nonce):
        r=source.get(url.removeprefix("https://bnb.example"),headers={"X-Discovery-Nonce":nonce})
        assert r.status_code==200,r.text
        return r.content,r.headers
    route="/v1/discovery/properties/"+str(pid)
    handoff="/v1/bnb/discovery/handoff/"+str(pid)
    for name in ("search","location"):
        client=TestClient(create_read_app(name,str(tmp_path/(name+".db")),fetch=fetch))
        r=client.get(route)
        assert r.status_code==200,r.text
        assert r.json()["property"]["visible"] is True
        assert "NEVER_EXPORT_PRIVATE_ADDRESS" not in r.text
    assert source.get(handoff).status_code==200
    configure(monkeypatch,root,Ed25519PrivateKey.generate(),2,"second")
    for name in ("search","location"):
        client=TestClient(create_read_app(name,str(tmp_path/(name+".db")),fetch=fetch))
        assert client.get(route).status_code==200
    with connect() as c:
        c.execute("UPDATE bnb_compliance_eligibility SET revoked_at=now() WHERE property_id=%s",(pid,))
    assert source.get(handoff).status_code==404
    for name in ("search","location"):
        client=TestClient(create_read_app(name,str(tmp_path/(name+".db")),fetch=fetch))
        r=client.get(route)
        assert r.status_code==200,r.text
        assert r.json()["revision"]==2 and r.json()["property"]["visible"] is False
        assert set(r.json()["property"])=={"property_id","visible","property_version"}
        def outage(*_):raise OSError("offline")
        restarted=TestClient(create_read_app(name,str(tmp_path/(name+".db")),fetch=outage))
        assert restarted.get(route).status_code==503

def test_policy_revision_withdrawal_of_signed_discovery(database,monkeypatch,tmp_path):
    import api
    connect,_,_=database
    monkeypatch.setattr(api,"db",connect)
    root=Ed25519PrivateKey.generate()
    configure(monkeypatch,root,Ed25519PrivateKey.generate())
    with connect() as c:
        pid=property_row(c);eligible(c,pid)
        c.execute("""UPDATE bnb_compliance_eligibility e SET jurisdiction_policy_revision=j.revision,
            jurisdiction_policy_jti=j.proof_jti,location_proof_jti=b.proof_jti,approved_place_id=b.place_id
            FROM bnb_travel_place_binding b JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=b.jurisdiction_id
            WHERE e.property_id=b.property_id AND e.property_id=%s""",(pid,))
    source=TestClient(api.app)
    def fetch(url,nonce):
        response=source.get(url.removeprefix("https://bnb.example"),headers={"X-Discovery-Nonce":nonce})
        assert response.status_code==200,response.text
        return response.content,response.headers
    route="/v1/discovery/properties/"+str(pid)
    clients=[TestClient(create_read_app(name,str(tmp_path/(name+".db")),fetch=fetch)) for name in ("search","location")]
    for client in clients:
        r=client.get(route);assert r.status_code==200 and r.json()["property"]["visible"]
    with connect() as c:
        c.execute("UPDATE bnb_travel_jurisdiction_policy SET revision=revision+1,proof_jti=%s WHERE jurisdiction_id=%s",(uuid4().hex,"r14_"+pid.hex))
    for client in clients:
        r=client.get(route);assert r.status_code==200,r.text
        assert r.json()["revision"]==2 and not r.json()["property"]["visible"]
        assert "NEVER_EXPORT_PRIVATE_ADDRESS" not in r.text

def test_old_signing_key_response_rejected_after_rotation(monkeypatch):
    root=Ed25519PrivateKey.generate()
    configure(monkeypatch,root,Ed25519PrivateKey.generate())
    nonce="c"*64
    r=provenance.signed_response({},nonce,"search:test")
    configure(monkeypatch,root,Ed25519PrivateKey.generate(),2,"second")
    from fastapi import HTTPException
    with pytest.raises(HTTPException):
        provenance.verify_response(r.body,r.headers,nonce,"search:test",prefix="SEARCH_BNB_DISCOVERY")
    fresh=provenance.signed_response({},nonce,"search:test")
    assert provenance.verify_response(fresh.body,fresh.headers,nonce,"search:test",prefix="SEARCH_BNB_DISCOVERY")=={}
    monkeypatch.setenv("SEARCH_BNB_DISCOVERY_REVOKED_KEYS","second")
    with pytest.raises(HTTPException):
        provenance.verify_response(fresh.body,fresh.headers,nonce,"search:test",prefix="SEARCH_BNB_DISCOVERY")
