"""Noncustodial arbitration consumer. Independent proofs precede every write."""
import json
from fastapi import HTTPException
from arbitration_binding import validate_observation, validate_transition, origin_object, require, valid_hex, HASH, ADDRESS

def reservation(c, reservation_id):
    row=c.execute("""SELECT r.property_id,r.guest_subject,p.host_subject,r.status
        FROM bnb_reservation r JOIN bnb_property p ON p.id=r.property_id
        WHERE r.id=%s FOR UPDATE OF r""",(reservation_id,)).fetchone()
    if not row: raise HTTPException(404,"NOT_FOUND")
    return row

def ingest(c, reservation_id, claims):
    prop,guest,host,status=reservation(c,reservation_id)
    require(status in ("confirmed","recovery_required","cancelled"),"ARBITRATION_RESERVATION_INELIGIBLE")
    current=validate_observation(claims,reservation_id,prop,guest,host)
    # Serialize cross-reservation attempts at binding the same canonical case.
    c.execute("SELECT pg_advisory_xact_lock(hashtextextended(%s,0))",(str(current["chain_id"])+":"+current["case_id"],))
    old=c.execute("""SELECT reservation_id,observation FROM bnb_arbitration_case
        WHERE chain_id=%s AND case_id=%s FOR UPDATE""",(current["chain_id"],current["case_id"])).fetchone()
    if old and old[0]!=reservation_id: raise HTTPException(409,"ARBITRATION_CROSS_RESERVATION")
    validate_transition(old[1] if old else None,current)
    nonce=c.execute("""SELECT reservation_id,case_id,observation FROM bnb_arbitration_receipt
        WHERE issuer=%s AND jti=%s""",(claims["iss"],claims["jti"])).fetchone()
    if nonce:
        if nonce==(reservation_id,current["case_id"],current) and old and old[1]==current:
            return {"state":current["state"],"replayed":True,"financial_authority":False}
        raise HTTPException(409,"ARBITRATION_PROOF_REUSED")
    if old and old[1]==current:
        # Fresh signed proof for already stored canonical observation.
        replayed=True
    else:
        c.execute("""INSERT INTO bnb_arbitration_case(chain_id,case_id,reservation_id,observation)
            VALUES (%s,%s,%s,%s::jsonb) ON CONFLICT(chain_id,case_id)
            DO UPDATE SET observation=excluded.observation""",
            (current["chain_id"],current["case_id"],reservation_id,json.dumps(current)))
        replayed=False
    inserted=c.execute("""INSERT INTO bnb_arbitration_receipt(issuer,jti,reservation_id,case_id,observation)
        VALUES (%s,%s,%s,%s,%s::jsonb) ON CONFLICT DO NOTHING RETURNING jti""",
        (claims["iss"],claims["jti"],reservation_id,current["case_id"],json.dumps(current)))
    if not inserted.fetchone(): raise HTTPException(409,"ARBITRATION_PROOF_REUSED")
    return {"state":current["state"],"replayed":replayed,"financial_authority":False}

def prepare(c,reservation_id,actor,claims,claim_hash,remedy_hash):
    prop,guest,host,status=reservation(c,reservation_id)
    if actor not in (guest,host): raise HTTPException(404,"NOT_FOUND")
    require(status in ("confirmed","recovery_required","cancelled"))
    other=host if actor==guest else guest
    require(claims.get("reservation_id")==str(reservation_id) and claims.get("property_id")==str(prop)
        and claims.get("claimant_subject")==actor and claims.get("respondent_subject")==other
        and claims.get("claim_hash")==claim_hash and claims.get("requested_remedy_hash")==remedy_hash
        and claims.get("registry_verified") is True and claims.get("identity_binding_verified") is True
        and claims.get("canonical_checkpoint_verified") is True and claims.get("authority_revoked") is False
        and claims.get("policy_active") is True)
    for key in ("domain_id","origin_component_id","claim_hash","requested_remedy_hash"):
        require(valid_hex(claims.get(key),HASH))
    for key in ("claimant_wallet","respondent_wallet","case_registry"):
        require(valid_hex(claims.get(key),ADDRESS))
    require(claims["claimant_wallet"]!=claims["respondent_wallet"])
    require(type(claims.get("chain_id")) is int and claims["chain_id"]>0)
    return {"chainId":claims["chain_id"],"target":claims["case_registry"],"from":claims["claimant_wallet"],
        "contract":"ArbitrationCaseRegistry420","method":"openCase",
        "args":[claims["domain_id"],claims["respondent_wallet"],claims["origin_component_id"],
        origin_object(reservation_id,prop),claim_hash,remedy_hash],
        "requiresWalletAuthorization":True,"canonicalAuthority":False,"financial_authority":False}
