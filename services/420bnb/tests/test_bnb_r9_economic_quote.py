"""R9 economic authority: deterministic arithmetic and immutable quote admission."""
from copy import deepcopy
from datetime import datetime,timezone,timedelta
from types import SimpleNamespace
from uuid import uuid4
import os
import psycopg
import pytest
from fastapi import HTTPException
import economic_quote as e
from test_postgres_adversarial import api,client,fixture_property,make_bnb25_hold

@pytest.fixture
def economic():
    now=datetime.now(timezone.utc)
    grant=SimpleNamespace(chain_id=420,genesis_hash="fixture-genesis",test_assets={"native:$420"},expires_at=int(now.timestamp())+300)
    snapshot={"currency":"CAD","guest":"guest","property_id":"fixture","calculation":{"tax_minor":10,"total_minor":110}}
    terms={"schema":"420.bnb.economic-quote.v1","stay_digest":e.digest(snapshot),"host_subject":"host","jurisdiction_id":"fixture",
        "chain_id":420,"genesis_hash":"fixture-genesis","asset":"native:$420","tax_minor":10,"currency":"CAD",
        "expires_at":int(now.timestamp())+120,"merchant_id":"merchant","payout_controller":"host-wallet",
        "tax_revision":"tax-1","compensation_policy_version":"policy-1","conversion_quote_id":"conversion-1",
        "asset_amount":"1100","maximum_payment":"1100","route_kind":"native_420","conversion_numerator":"10","conversion_denominator":"1",
        "allocations":{"host":{"recipient":"host-wallet","amount":"900"},"tax":{"recipient":"tax-wallet","amount":"100"},
          "platform":{"recipient":"platform-wallet","amount":"70"},"developer":{"recipient":"developer-wallet","amount":"30"}}}
    return terms,snapshot,grant,now

def test_economic_conservation(economic):
    terms,snapshot,grant,now=economic
    assert e.validate_terms(terms,snapshot,"host","fixture",grant,now)==terms

@pytest.mark.parametrize("field,value",[("asset_amount","1101"),("maximum_payment","1099"),("chain_id",421),("genesis_hash","wrong"),("tax_minor",11),("host_subject","other"),("jurisdiction_id","other"),("expires_at",0),("conversion_denominator","0"),("asset_amount","01"),("asset_amount",True),("stay_digest","wrong")])
def test_reject_economic_substitution(economic,field,value):
    terms,snapshot,grant,now=economic
    terms[field]=value
    with pytest.raises(HTTPException,match="ECONOMIC_QUOTE_REAUTHORIZATION_REQUIRED"):
        e.validate_terms(terms,snapshot,"host","fixture",grant,now)

@pytest.mark.parametrize("change",["recipient","amount","tax"])
def test_reject_allocation_substitution(economic,change):
    terms,snapshot,grant,now=economic
    if change=="recipient":terms["allocations"]["developer"]["recipient"]="host-wallet"
    elif change=="amount":terms["allocations"]["developer"]["amount"]="31"
    else:
        terms["allocations"]["tax"]["amount"]="99"
        terms["allocations"]["host"]["amount"]="901"
    with pytest.raises(HTTPException):e.validate_terms(terms,snapshot,"host","fixture",grant,now)

def test_invoice_and_wallet_exact_digest(economic):
    terms,snapshot,grant,now=economic
    sha=e.digest({"economic_authority":terms})
    payload=SimpleNamespace(merchant_id=terms["merchant_id"],payout_controller=terms["payout_controller"],chain_id=420,asset=terms["asset"],asset_amount=terms["asset_amount"],pay_invoice_expires=now+timedelta(seconds=30))
    proof={"economic_quote_sha256":sha,"economic_quote_maximum_payment":"1100","economic_quote_conversion_id":"conversion-1"}
    e.validate_invoice(terms,sha,payload,proof)
    for field in proof:
        with pytest.raises(HTTPException):e.validate_invoice(terms,sha,payload,{**proof,field:"wrong"})
    wallet={"guest_wallet_economic_quote_sha256":sha,"guest_wallet_maximum_payment":"1100","guest_wallet_asset":"native:$420"}
    assert e.wallet_matches(terms,sha,wallet)
    for field in wallet:assert not e.wallet_matches(terms,sha,{**wallet,field:"wrong"})

@pytest.mark.parametrize("change",["price","property"])
def test_changed_terms_reject_booking(fixture_property,change):
    pid,headers=fixture_property
    h=make_bnb25_hold(pid,headers,"r9-quote-"+str(uuid4()),"r9-hold-"+str(uuid4()))
    assert h.status_code==201,h.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        if change=="price":c.execute("UPDATE bnb_rate_plan SET version=version+1 WHERE property_id=%s",(pid,))
        else:
            c.execute("UPDATE bnb_property SET version=version+1 WHERE id=%s",(pid,))
            c.execute("UPDATE bnb_travel_place_binding SET property_version=2 WHERE property_id=%s",(pid,))
            c.execute("UPDATE bnb_compliance_eligibility SET property_version=2 WHERE property_id=%s",(pid,))
    r=client.post("/v1/bnb/booking-requests",json={"hold_id":h.json()["id"],"request_type":"request"},headers={**headers,"idempotency-key":"r9-book-"+str(uuid4())})
    assert r.status_code==409 and r.json()["detail"]=="ECONOMIC_QUOTE_REAUTHORIZATION_REQUIRED",r.text
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        assert c.execute("SELECT count(*) FROM bnb_booking_request WHERE property_id=%s",(pid,)).fetchone()==(0,)
