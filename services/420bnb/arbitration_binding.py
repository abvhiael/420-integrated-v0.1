"""Validate independently verified Arbitration observations; never execute Pay."""
import hashlib
import re
from fastapi import HTTPException

HASH = re.compile(r"0x[0-9a-f]{64}")
ADDRESS = re.compile(r"0x[0-9a-f]{40}")

def require(condition, code="ARBITRATION_BINDING_INVALID"):
    if not condition:
        raise HTTPException(403, code)

def valid_hex(value, pattern):
    return isinstance(value,str) and pattern.fullmatch(value) is not None and int(value,16)!=0

def origin_object(reservation_id, property_id):
    return "0x"+hashlib.sha256(("420bnb.dispute.v1:"+str(reservation_id)+":"+str(property_id)).encode("ascii")).hexdigest()

def validate_observation(claims, reservation_id, property_id, guest, host):
    """The separately configured Arbitration issuer verifies Registry, chain and
    Identity wallet associations. Signed observations are not payment commands."""
    require(claims.get("reservation_id")==str(reservation_id)
            and claims.get("property_id")==str(property_id)
            and claims.get("origin_object_id")==origin_object(reservation_id,property_id))
    require(guest!=host and {claims.get("claimant_subject"),claims.get("respondent_subject")}=={guest,host})
    require(claims.get("registry_verified") is True
            and claims.get("identity_binding_verified") is True
            and claims.get("canonical_checkpoint_verified") is True
            and claims.get("authority_revoked") is False)
    for key in ("case_id","domain_id","origin_component_id","claim_hash","requested_remedy_hash","block_hash"):
        require(valid_hex(claims.get(key),HASH))
    for key in ("claimant_wallet","respondent_wallet","case_registry"):
        require(valid_hex(claims.get(key),ADDRESS))
    require(claims["claimant_wallet"]!=claims["respondent_wallet"])
    for key in ("chain_id","block_height","revision"):
        require(type(claims.get(key)) is int and 0<claims[key]<2**63)
    require(type(claims.get("round")) is int and 0<=claims["round"]<=255)
    state=claims.get("state")
    require(state in ("open","ruled","finalized"))
    if state=="finalized":
        require(claims.get("appeal_window_closed") is True and claims.get("ruling_verified") is True)
        require(valid_hex(claims.get("ruling_hash"),HASH) and valid_hex(claims.get("remedy_commitment"),HASH))
        require(type(claims.get("outcome_code")) is int and 0<=claims["outcome_code"]<2**32)
    return {k:claims[k] for k in ("case_id","revision","round","state","chain_id","block_height","block_hash",
        "domain_id","origin_component_id","origin_object_id","claim_hash","requested_remedy_hash",
        "case_registry","claimant_subject","respondent_subject","claimant_wallet","respondent_wallet")} | {
        "ruling_hash":claims["ruling_hash"] if state=="finalized" else None,
        "remedy_commitment":claims["remedy_commitment"] if state=="finalized" else None,
        "outcome_code":claims["outcome_code"] if state=="finalized" else None}

def validate_transition(previous, current):
    if previous is None:
        return
    immutable=("case_id","chain_id","domain_id","origin_component_id","origin_object_id","claim_hash",
               "requested_remedy_hash","case_registry","claimant_subject","respondent_subject","claimant_wallet","respondent_wallet")
    if any(previous[k]!=current[k] for k in immutable):
        raise HTTPException(409,"ARBITRATION_CASE_CONFLICT")
    if previous==current:
        return
    if (current["revision"]<=previous["revision"] or current["block_height"]<previous["block_height"]
        or (current["block_height"]==previous["block_height"] and current["block_hash"]!=previous["block_hash"])
        or previous["state"]=="finalized" or current["round"]<previous["round"]):
        raise HTTPException(409,"ARBITRATION_OBSERVATION_STALE")
    if current["round"]==previous["round"] and previous["state"]=="ruled" and current["state"]=="open":
        raise HTTPException(409,"ARBITRATION_APPEAL_ROUND_REQUIRED")
