"""Canonical economic quote validation. BnB never originates tax or Pay authority."""
import hashlib
import json
from datetime import datetime,timezone
from fastapi import HTTPException

def digest(value):
    return hashlib.sha256(json.dumps(value,sort_keys=True,separators=(",",":")).encode()).hexdigest()

def invalid():
    raise HTTPException(409,"ECONOMIC_QUOTE_REAUTHORIZATION_REQUIRED")

def uint(value):
    if type(value) is not str or not value.isascii() or not value.isdecimal() or len(value)>78 or str(int(value))!=value or int(value)>=2**256:
        invalid()
    return int(value)

def validate_terms(terms,snapshot,host,jurisdiction,grant,now):
    if not isinstance(terms,dict):invalid()
    if (terms.get("schema")!="420.bnb.economic-quote.v1" or
        terms.get("stay_digest")!=digest(snapshot) or terms.get("host_subject")!=host or
        terms.get("jurisdiction_id")!=jurisdiction or
        terms.get("chain_id")!=grant.chain_id or terms.get("genesis_hash")!=grant.genesis_hash or
        terms.get("asset") not in grant.test_assets or
        terms.get("tax_minor")!=snapshot["calculation"]["tax_minor"] or
        terms.get("currency")!=snapshot["currency"]):invalid()
    if type(terms.get("expires_at")) is not int or not now.timestamp()<terms["expires_at"]<=grant.expires_at:invalid()
    for field in ("merchant_id","payout_controller","tax_revision","compensation_policy_version","conversion_quote_id"):
        if not isinstance(terms.get(field),str) or not 1<=len(terms[field])<=200:invalid()
    total=uint(terms.get("asset_amount"))
    maximum=uint(terms.get("maximum_payment"))
    if not 0<total<=maximum:invalid()
    if terms.get("route_kind")!="native_420" or terms.get("asset")!="native:$420":invalid()
    numerator=uint(terms.get("conversion_numerator"))
    denominator=uint(terms.get("conversion_denominator"))
    if not numerator or not denominator or (snapshot["calculation"]["total_minor"]*numerator+denominator-1)//denominator!=total:invalid()
    allocation=terms.get("allocations")
    if not isinstance(allocation,dict) or set(allocation)!={"host","tax","platform","developer"}:invalid()
    recipients=[]
    amounts=[]
    for role in ("host","tax","platform","developer"):
        entry=allocation[role]
        if not isinstance(entry,dict) or set(entry)!={"recipient","amount"}:invalid()
        recipient=entry["recipient"]
        if not isinstance(recipient,str) or not 1<=len(recipient)<=200:invalid()
        recipients.append(recipient)
        amounts.append(uint(entry["amount"]))
    if recipients[0]!=terms["payout_controller"] or len(set(recipients))!=4 or sum(amounts)!=total:invalid()
    if amounts[1]!=(snapshot["calculation"]["tax_minor"]*numerator+denominator-1)//denominator:invalid()
    return terms

def current(c,quote_id,*,required=False):
    row=c.execute("""SELECT q.status,q.expires_at,q.property_version,q.rate_version,
        q.policy_snapshot,p.version,r.version,p.status,q.snapshot_sha256
        FROM bnb_price_quote q JOIN bnb_property p ON p.id=q.property_id
        JOIN bnb_rate_plan r ON r.property_id=p.id WHERE q.id=%s""",(quote_id,)).fetchone()
    if not row:return False
    snap=row[4]
    if (row[0]!="issued" or row[1]<=datetime.now(timezone.utc) or row[2]!=row[5] or
        row[3]!=row[6] or row[7]!="published" or digest(snap)!=row[8]):return False
    terms=snap.get("economic_authority")
    if required and not terms:return False
    if terms and terms["expires_at"]<=datetime.now(timezone.utc).timestamp():return False
    if terms:
        if not revision_matches(c,snap["property_id"],"tax",terms["tax_revision"],snap.get("authority_revisions",{}).get("tax",0)):return False
        if not revision_matches(c,snap["property_id"],"pay",revision_reference(terms),snap.get("authority_revisions",{}).get("pay",0)):return False
    return True

def require_current(c,quote_id,*,required=False):
    if not current(c,quote_id,required=required):invalid()

def terms_for(c,quote_id):
    row=c.execute("SELECT policy_snapshot,snapshot_sha256 FROM bnb_price_quote WHERE id=%s",(quote_id,)).fetchone()
    return (row[0].get("economic_authority"),row[1]) if row else (None,None)

def validate_invoice(terms,sha,payload,proof):
    if not terms or proof.get("economic_quote_sha256")!=sha:invalid()
    if (payload.merchant_id!=terms["merchant_id"] or payload.payout_controller!=terms["payout_controller"] or
        payload.chain_id!=terms["chain_id"] or payload.asset!=terms["asset"] or
        payload.asset_amount!=terms["asset_amount"] or payload.pay_invoice_expires.timestamp()>terms["expires_at"] or
        proof.get("economic_quote_maximum_payment")!=terms["maximum_payment"] or
        proof.get("economic_quote_conversion_id")!=terms["conversion_quote_id"]):invalid()

def wallet_matches(terms,sha,proof):
    return bool(terms and proof.get("guest_wallet_economic_quote_sha256")==sha and
        proof.get("guest_wallet_maximum_payment")==terms["maximum_payment"] and
        proof.get("guest_wallet_asset")==terms["asset"])

def authority_revision(c,property_id,kind,claims):
    revision=claims.get("revision")
    reference=claims.get("authority_reference")
    decision=claims.get("decision")
    if (type(revision) is not int or not 0<revision<2**63 or
        not isinstance(reference,str) or not 1<=len(reference)<=200 or
        decision not in ("allowed","revoked")):invalid()
    previous=c.execute("""SELECT revision,issuer FROM bnb_economic_authority_revision
        WHERE property_id=%s AND authority_kind=%s ORDER BY revision DESC LIMIT 1""",(property_id,kind)).fetchone()
    if previous and (revision<=previous[0] or claims["iss"]!=previous[1]):invalid()
    now=datetime.now(timezone.utc)
    expires=datetime.fromtimestamp(claims["exp"],timezone.utc)
    if expires<=now:invalid()
    c.execute("""INSERT INTO bnb_economic_authority_revision
        (property_id,authority_kind,revision,authority_reference,decision,issuer,proof_jti,effective_at,expires_at)
        VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s)""",
        (property_id,kind,revision,reference,decision,claims["iss"],claims["jti"],now,expires))
    return revision

def revision_matches(c,pid,kind,reference,revision=None):
    row=c.execute("""SELECT authority_reference,decision,expires_at,revision FROM bnb_economic_authority_revision
        WHERE property_id=%s AND authority_kind=%s ORDER BY revision DESC LIMIT 1""",(pid,kind)).fetchone()
    return bool(row and row[0]==reference and row[1]=="allowed" and row[2]>datetime.now(timezone.utc) and (revision is None or row[3]==revision))

def revision_reference(terms):
    return digest({k:terms[k] for k in ("merchant_id","payout_controller","chain_id","genesis_hash","asset","compensation_policy_version","allocations")})

def refund_allocations(terms,proof,sha,amount,policy):
    if (proof.get("economic_quote_sha256")!=sha or proof.get("cancellation_policy_sha256")!=digest(policy) or
        proof.get("cancellation_determination_verified") is not True):invalid()
    values=proof.get("refund_allocations")
    if not isinstance(values,dict) or set(values)!=set(terms["allocations"]):invalid()
    parsed={k:uint(v) for k,v in values.items()}
    if sum(parsed.values())!=amount or any(parsed[k]>uint(terms["allocations"][k]["amount"]) for k in parsed):invalid()
    return values

def refund_usage(c,reservation_id,terms,used):
    rows=c.execute("""SELECT a.allocations FROM bnb_refund_allocation a JOIN bnb_pay_disbursement d
        ON d.pay_operation_id=a.pay_operation_id WHERE a.reservation_id=%s AND d.state IN ('reserved','finalized')""",(reservation_id,)).fetchall()
    reversed_amount={k:0 for k in terms["allocations"]}
    for (allocation,) in rows:
        for k,v in allocation.items():reversed_amount[k]+=uint(v)
    if sum(reversed_amount.values())!=used.get("refund",0):invalid()
    for k,v in reversed_amount.items():
        disbursement_kind="retained" if k=="tax" else k
        if v+used.get(disbursement_kind,0)>uint(terms["allocations"][k]["amount"]):invalid()


def require_disbursement_authority(terms,sha,payload,proof,captured):
    """Activated routes require Pay-attested funding/delivery, not BnB custody.

    Immediate settlement cannot itself establish a deferred payout reserve.
    Failed events release existing commitments without demanding new funding.
    """
    if not terms or proof.get("economic_quote_sha256")!=sha:
        invalid()
    if payload.policy_version!=terms["compensation_policy_version"]:
        invalid()
    if payload.state=="failed":
        return
    if proof.get("pay_operation_funding_verified") is not True:
        raise HTTPException(403,"PAY_DISBURSEMENT_FUNDING_REQUIRED")
    amount=uint(proof.get("pay_operation_funded_amount"))
    if amount!=uint(payload.amount) or amount>captured:
        raise HTTPException(409,"PAY_DISBURSEMENT_FUNDING_MISMATCH")
    if payload.kind=="refund":
        if proof.get("refund_funding_source") not in ("authorized_refund_escrow","merchant_funded"):
            raise HTTPException(403,"PAY_REFUND_FUNDING_SOURCE_REQUIRED")
    elif proof.get("deferred_payout_funding_verified") is not True:
        raise HTTPException(403,"PAY_DEFERRED_PAYOUT_FUNDING_REQUIRED")
    if payload.state=="finalized" and (proof.get("pay_funds_delivered") is not True or
        proof.get("pay_delivery_receipt_hash")!=payload.receipt_hash):
        raise HTTPException(403,"PAY_DISBURSEMENT_DELIVERY_REQUIRED")


def require_canonical_settlement(terms, sha, payload, proof, invoice_id, payment_id):
    """Verify the signed Pay contract reconciliation against the frozen booking.
    This is an attestation boundary, not an on-chain query or a custody grant.
    """
    if not terms or proof.get("economic_quote_sha256") != sha:
        invalid()
    expected = {
        "canonical_invoice_id": invoice_id,
        "canonical_payment_id": payment_id,
        "canonical_merchant_id": terms["merchant_id"],
        "canonical_payout_controller": terms["payout_controller"],
        "canonical_policy_version": terms["compensation_policy_version"],
        "canonical_allocation_sha256": digest(terms["allocations"]),
        "canonical_genesis_hash": terms["genesis_hash"],
    }
    if any(proof.get(k) != v for k,v in expected.items()):
        invalid()
    if any(proof.get(k) is not True for k in (
        "pay_contract_bindings_verified", "merchant_active_verified",
        "payout_profile_active_verified", "fee_policy_approved",
        "developer_beneficiary_approved", "settlement_plan_verified")):
        raise HTTPException(403,"PAY_CANONICAL_SETTLEMENT_AUTHORITY_REQUIRED")
    if proof.get("settlement_mode") not in ("immediate_distribution", "independently_funded_deferred"):
        raise HTTPException(403,"PAY_SETTLEMENT_MODE_REQUIRED")
    if proof.get("settlement_mode") == "immediate_distribution" and proof.get("deferred_payout_funding_verified") is not True:
        raise HTTPException(409,"PAY_DEFERRED_LIABILITY_NOT_FUNDED")


def frozen_terms_match(c,quote_id):
    """Historical quote integrity only; current inventory and authority are checked separately."""
    row=c.execute("SELECT policy_snapshot,snapshot_sha256 FROM bnb_price_quote WHERE id=%s",(quote_id,)).fetchone()
    return bool(row and digest(row[0])==row[1])
