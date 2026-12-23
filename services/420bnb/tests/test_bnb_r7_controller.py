"""BNB-R7 actual PostgreSQL legal-authority lifecycle and admission races."""
import os
import time
from uuid import uuid4
from concurrent.futures import ThreadPoolExecutor
import psycopg
import pytest
from fastapi import HTTPException
import property_authority as authority
import discovery_sync
import api

@pytest.fixture
def property_fixture():
    dsn=os.environ["BNB_DATABASE_URL"]
    pid=uuid4()
    owner="r7-owner-"+pid.hex
    successor="r7-successor-"+pid.hex
    jurisdiction="r7_"+pid.hex
    def connect():return psycopg.connect(dsn,options="-c statement_timeout=8000 -c lock_timeout=5000")
    with connect() as c:
        c.execute("INSERT INTO bnb_account(subject) VALUES(%s),(%s)",(owner,successor))
        c.execute("""INSERT INTO bnb_property(id,host_subject,title,public_region,status,capacity,nightly_minor,currency)
            VALUES(%s,%s,'R7 fixture','Region','published',2,100,'CAD')""",(pid,owner))
        c.execute("""INSERT INTO bnb_travel_jurisdiction_policy(jurisdiction_id,decision,issuer,proof_jti,effective_at,expires_at,revision)
            VALUES(%s,'allowed','jurisdiction',%s,now()-interval '1 minute',now()+interval '1 hour',1)""",(jurisdiction,uuid4().hex))
        c.execute("""INSERT INTO bnb_travel_place_binding(property_id,place_id,region,country,jurisdiction_id,issuer,proof_jti,proof_expires_at,property_version)
            VALUES(%s,'place','Region','CA',%s,'location',%s,now()+interval '1 hour',1)""",(pid,jurisdiction,uuid4().hex))
        c.execute("""INSERT INTO bnb_compliance_eligibility(property_id,jurisdiction_id,decision,license_reference,identity_required,issuer,proof_jti,revision,property_version,effective_at,expires_at)
            VALUES(%s,%s,'allowed','license',false,'compliance',%s,1,1,now()-interval '1 minute',now()+interval '1 hour')""",(pid,jurisdiction,uuid4().hex))
        c.execute("""UPDATE bnb_compliance_eligibility e SET jurisdiction_policy_revision=j.revision,
            jurisdiction_policy_jti=j.proof_jti,location_proof_jti=b.proof_jti,approved_place_id=b.place_id
            FROM bnb_travel_place_binding b JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=b.jurisdiction_id
            WHERE e.property_id=b.property_id AND e.property_id=%s""",(pid,))
    def claim(revision=1,**kw):
        now=int(time.time())
        return dict(property_id=str(pid),revision=revision,property_version=1,controller_subject=owner,
            previous_controller_subject=owner,place_id="place",jurisdiction_id=jurisdiction,
            evidence_reference="independent-record",sub=owner,legal_authority="property-control",
            iss="approved-property-issuer",jti=uuid4().hex,nbf=now-1,exp=now+120)|kw
    yield connect,pid,owner,successor,claim
    with connect() as c:
        for table in ("bnb_discovery_consumer","bnb_discovery_projection","bnb_property_grant","bnb_property_claim",
                      "bnb_compliance_eligibility","bnb_travel_place_binding","bnb_availability_projection","bnb_projection_work"):
            c.execute(f"DELETE FROM {table} WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_outbox WHERE payload->>'property_id'=%s",(str(pid),))
        c.execute("DELETE FROM bnb_property WHERE id=%s",(pid,))
        c.execute("DELETE FROM bnb_travel_jurisdiction_policy WHERE jurisdiction_id=%s",(jurisdiction,))
        c.execute("DELETE FROM bnb_account WHERE subject IN (%s,%s)",(owner,successor))

def test_controller_revision_and_discovery_retraction(property_fixture):
    connect,pid,owner,successor,claim=property_fixture
    with connect() as c:
        assert authority.apply(c,claim(),"verify")["revision"]==1
        assert authority.eligible(c,pid)
        assert discovery_sync.synchronize(c,pid)["payload"]["visible"]
    with connect() as c:
        authority.apply(c,claim(2),"revoke")
        assert not authority.eligible(c,pid)
        assert not discovery_sync.synchronize(c,pid)["payload"]["visible"]
        assert c.execute("SELECT status,version FROM bnb_property WHERE id=%s",(pid,)).fetchone()==("suspended",2)
    with connect() as c:
        with pytest.raises(HTTPException,match="PROPERTY_AUTHORITY_NOT_CURRENT"):
            authority.require_current(c,pid)

@pytest.mark.parametrize("change,code",[
    ({"place_id":"wrong"},"CONTROLLER_LOCATION_MISMATCH"),
    ({"revision":True},"INVALID_PROPERTY_CONTROLLER_CLAIM"),
    ({"property_version":2},"PROPERTY_CONTROLLER_VERSION_CHANGED"),
    ({"legal_authority":"software-verification"},"INVALID_PROPERTY_CONTROLLER_CLAIM"),
    ({"exp":1},"PROPERTY_PROOF_EXPIRED")])
def test_invalid_controller_claim(property_fixture,change,code):
    connect,pid,_,_,claim=property_fixture
    with connect() as c:
        with pytest.raises(HTTPException,match=code):authority.apply(c,claim()|change,"verify")
        assert c.execute("SELECT count(*) FROM bnb_property_controller_revision WHERE property_id=%s",(pid,)).fetchone()==(0,)

def test_concurrent_transfer_and_stale_revision(property_fixture):
    connect,pid,owner,successor,claim=property_fixture
    with connect() as c:
        authority.apply(c,claim(),"verify")
        c.execute("""INSERT INTO bnb_property_grant(property_id,grantee_subject,capability,expires_at,granted_by)
            VALUES(%s,%s,'edit_listing',now()+interval '1 hour',%s)""",(pid,successor,owner))
    def transfer(_):
        try:
            with connect() as c:
                authority.apply(c,claim(2,controller_subject=successor,sub=successor),"transfer")
            return True
        except HTTPException as e:
            assert e.status_code==409
            return False
    with ThreadPoolExecutor(max_workers=2) as pool:
        assert sum(pool.map(transfer,range(2)))==1
    with connect() as c:
        assert c.execute("SELECT host_subject,status,version FROM bnb_property WHERE id=%s",(pid,)).fetchone()==(successor,"suspended",2)
        assert c.execute("SELECT revoked_at IS NOT NULL FROM bnb_property_grant WHERE property_id=%s",(pid,)).fetchone()==(True,)
        assert not authority.eligible(c,pid)

@pytest.mark.parametrize("source",["controller","location","compliance","jurisdiction"])
def test_expiry_withdrawal_denies_admission(property_fixture,source):
    connect,pid,_,_,claim=property_fixture
    with connect() as c:
        authority.apply(c,claim(),"verify")
        assert authority.eligible(c,pid)
        if source=="controller":
            c.execute("UPDATE bnb_property_controller_revision SET effective_at=now()-interval '2 minutes',expires_at=now()-interval '1 minute' WHERE property_id=%s",(pid,))
        elif source=="location":
            c.execute("UPDATE bnb_travel_place_binding SET revoked_at=now() WHERE property_id=%s",(pid,))
        elif source=="compliance":
            c.execute("UPDATE bnb_compliance_eligibility SET revoked_at=now() WHERE property_id=%s",(pid,))
        else:
            c.execute("UPDATE bnb_travel_jurisdiction_policy SET revoked_at=now() WHERE jurisdiction_id=%s",(claim()["jurisdiction_id"],))
        assert not authority.eligible(c,pid)
        assert not discovery_sync.snapshot(c,pid)["visible"]

def test_production_requires_current_independent_claim(property_fixture,monkeypatch):
    connect,pid,_,_,_=property_fixture
    monkeypatch.setenv("BNB_ENV","production")
    with connect() as c:
        assert not authority.eligible(c,pid)
        with pytest.raises(HTTPException,match="PROPERTY_AUTHORITY_NOT_CURRENT"):
            authority.require_current(c,pid)
