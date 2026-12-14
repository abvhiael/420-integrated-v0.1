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

def test_refund_reversals_bind_frozen_policy(economic):
    terms,snapshot,grant,now=economic
    policy="Fixture cancellation policy"
    sha=e.digest(snapshot)
    proof={"economic_quote_sha256":sha,"cancellation_policy_sha256":e.digest(policy),"cancellation_determination_verified":True,
           "refund_allocations":{"host":"90","tax":"10","platform":"7","developer":"3"}}
    assert e.refund_allocations(terms,proof,sha,110,policy)==proof["refund_allocations"]
    for change in ({"cancellation_policy_sha256":"wrong"},{"cancellation_determination_verified":False},{"refund_allocations":{"host":"110","tax":"0","platform":"0","developer":"1"}}):
        with pytest.raises(HTTPException):e.refund_allocations(terms,{**proof,**change},sha,110,policy)

def test_authority_revision_and_revocation(fixture_property):
    pid,_=fixture_property
    now=int(datetime.now(timezone.utc).timestamp())
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
        c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(pid,))
        claims={"iss":"independent-fixture","jti":str(uuid4()),"exp":now+180,"revision":1,"authority_reference":"tax-1","decision":"allowed"}
        assert e.authority_revision(c,pid,"tax",claims)==1
        assert e.revision_matches(c,pid,"tax","tax-1")
        assert not e.revision_matches(c,pid,"tax","tax-2")
        with pytest.raises(HTTPException):e.authority_revision(c,pid,"tax",claims)
        with pytest.raises(HTTPException):e.authority_revision(c,pid,"tax",{**claims,"revision":2,"iss":"unapproved"})
        assert e.authority_revision(c,pid,"tax",{**claims,"revision":2,"jti":str(uuid4()),"decision":"revoked"})==2
        assert not e.revision_matches(c,pid,"tax","tax-1")
        assert e.authority_revision(c,pid,"tax",{**claims,"revision":3,"jti":str(uuid4()),"authority_reference":"tax-2"})==3
        assert not e.revision_matches(c,pid,"tax","tax-1")
        assert e.revision_matches(c,pid,"tax","tax-2")


@pytest.mark.parametrize("kind",["refund","host","platform","developer","retained"])
@pytest.mark.parametrize("state",["reserved","finalized","failed"])
def test_r13_funding_and_delivery_contract(economic,kind,state):
    terms,snapshot,grant,now=economic
    sha=e.digest(snapshot)
    payload=SimpleNamespace(kind=kind,state=state,amount="100",policy_version="policy-1",receipt_hash="receipt-fixture")
    proof={"economic_quote_sha256":sha,"pay_operation_funding_verified":True,
           "pay_operation_funded_amount":"100","refund_funding_source":"merchant_funded",
           "deferred_payout_funding_verified":True,"pay_funds_delivered":True,
           "pay_delivery_receipt_hash":"receipt-fixture"}
    e.require_disbursement_authority(terms,sha,payload,proof,1100)
    with pytest.raises(HTTPException):e.require_disbursement_authority(terms,sha,payload,{**proof,"economic_quote_sha256":"wrong"},1100)
    if state!="failed":
        for change in ({"pay_operation_funding_verified":False},{"pay_operation_funded_amount":"99"},
                       {"refund_funding_source":"unfunded"} if kind=="refund" else {"deferred_payout_funding_verified":False}):
            with pytest.raises(HTTPException):e.require_disbursement_authority(terms,sha,payload,{**proof,**change},1100)
    if state=="finalized":
        for change in ({"pay_funds_delivered":False},{"pay_delivery_receipt_hash":"other"}):
            with pytest.raises(HTTPException):e.require_disbursement_authority(terms,sha,payload,{**proof,**change},1100)


def test_r13_canonical_settlement_and_rotation(economic):
    terms,snapshot,grant,now=economic
    sha=e.digest(snapshot)
    proof={"economic_quote_sha256":sha,"canonical_invoice_id":"invoice","canonical_payment_id":"payment",
           "canonical_merchant_id":terms["merchant_id"],"canonical_payout_controller":terms["payout_controller"],
           "canonical_policy_version":terms["compensation_policy_version"],"canonical_allocation_sha256":e.digest(terms["allocations"]),
           "canonical_genesis_hash":terms["genesis_hash"],"pay_contract_bindings_verified":True,"merchant_active_verified":True,
           "payout_profile_active_verified":True,"fee_policy_approved":True,"developer_beneficiary_approved":True,
           "settlement_plan_verified":True,"settlement_mode":"immediate_distribution","deferred_payout_funding_verified":True}
    e.require_canonical_settlement(terms,sha,None,proof,"invoice","payment")
    for key in proof:
        if key=="settlement_mode": bad="unsupported"
        elif key=="deferred_payout_funding_verified": bad=False
        else: bad=None
        with pytest.raises(HTTPException):
            e.require_canonical_settlement(terms,sha,None,{**proof,key:bad},"invoice","payment")
    rotated=deepcopy(terms)
    rotated["allocations"]["developer"]["recipient"]="new-wallet"
    assert e.revision_reference(rotated)!=e.revision_reference(terms)
    with pytest.raises(HTTPException):
        e.require_canonical_settlement(rotated,sha,None,proof,"invoice","payment")
