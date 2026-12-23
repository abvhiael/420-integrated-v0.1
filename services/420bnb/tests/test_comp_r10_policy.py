"""Real PostgreSQL visibility, eligibility and guest decision fence."""
import os,time
from uuid import uuid4
import psycopg,pytest
from fastapi import HTTPException
from test_postgres_adversarial import fixture_property,api,client
import property_authority,discovery_sync

def test_policy_revision_withdrawal_and_guest_fence(fixture_property):
    pid,_=fixture_property
    dsn=os.environ["BNB_DATABASE_URL"]
    with psycopg.connect(dsn) as c:
        policy=c.execute("SELECT revision,proof_jti FROM bnb_travel_jurisdiction_policy WHERE jurisdiction_id='FIXTURE_ONLY'").fetchone()
        place=c.execute("SELECT proof_jti FROM bnb_travel_place_binding WHERE property_id=%s",(pid,)).fetchone()[0]
        c.execute("""INSERT INTO bnb_property_controller_revision(property_id,revision,controller_subject,property_version,issuer,proof_jti,place_id,jurisdiction_id,decision,evidence_reference,effective_at,expires_at)
            VALUES(%s,1,'verified-host',1,'fixture-controller',%s,'fixture-place','FIXTURE_ONLY','allowed','fixture',now()-interval '1 minute',now()+interval '1 hour')""",(pid,str(uuid4())))
        # Historical approval cannot authorize a newly managed property.
        assert not property_authority.eligible(c,pid)
        c.execute("""UPDATE bnb_compliance_eligibility SET jurisdiction_policy_revision=%s,jurisdiction_policy_jti=%s,location_proof_jti=%s,approved_place_id='fixture-place' WHERE property_id=%s""",(*policy,place,pid))
        assert property_authority.eligible(c,pid)
        fence=property_authority.guest_fence(c,pid,"guest-fixture",time.time()+100)
        assert fence["guest"]=="guest-fixture" and len(fence["authority"])==8
        first=discovery_sync.synchronize(c,pid)
        assert first["payload"]["visible"] and not first["payload"]["booking_enabled"]
    def visible():
        r=client.get("/v1/bnb/listings")
        assert r.status_code==200,r.text
        return any(x["id"]==str(pid) for x in r.json())
    assert visible()
    jti=str(uuid4())
    with psycopg.connect(dsn) as c:
        c.execute("UPDATE bnb_travel_jurisdiction_policy SET revision=revision+1,proof_jti=%s WHERE jurisdiction_id='FIXTURE_ONLY'",(jti,))
        assert not property_authority.eligible(c,pid)
        with pytest.raises(HTTPException):property_authority.guest_fence(c,pid,"guest-fixture",time.time()+100)
        second=discovery_sync.synchronize(c,pid)
        assert second["revision"]>first["revision"] and not second["payload"]["visible"]
    assert not visible()
    with psycopg.connect(dsn) as c:
        c.execute("UPDATE bnb_compliance_eligibility SET jurisdiction_policy_revision=%s,jurisdiction_policy_jti=%s WHERE property_id=%s",(policy[0]+1,jti,pid))
        assert property_authority.eligible(c,pid)
        third=discovery_sync.synchronize(c,pid)
        assert third["revision"]>second["revision"] and third["payload"]["visible"]
        assert property_authority.guest_fence(c,pid,"guest-fixture",fence["expires_at"])!=fence
        with pytest.raises(HTTPException):property_authority.guest_fence(c,pid,"guest-fixture",time.time()-1)
        c.execute("UPDATE bnb_travel_place_binding SET proof_jti=%s WHERE property_id=%s",(str(uuid4()),pid))
        assert not property_authority.eligible(c,pid)
        assert not discovery_sync.synchronize(c,pid)["payload"]["visible"]
    assert not visible()
    with psycopg.connect(dsn) as c:
        c.execute("DELETE FROM bnb_discovery_projection WHERE property_id=%s",(pid,))
        c.execute("DELETE FROM bnb_discovery_consumer WHERE property_id=%s",(pid,))
        c.execute("UPDATE bnb_travel_jurisdiction_policy SET decision='allowed' WHERE jurisdiction_id='FIXTURE_ONLY'")
