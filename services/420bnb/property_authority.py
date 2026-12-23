"""BNB-R7 legal authority; never infer rights from software verification."""
import os
from uuid import UUID
from fastapi import HTTPException

def required(c,pid):
    # Legacy isolated fixtures may exercise historical paths; all managed
    # properties and every production property require the new authority.
    return os.getenv("BNB_ENV")=="production" or c.execute(
        "SELECT EXISTS(SELECT 1 FROM bnb_property_controller_revision WHERE property_id=%s)",(pid,)).fetchone()[0]

def eligible(c,pid):
    return not required(c,pid) or c.execute("SELECT bnb_current_legal_authority(%s)",(pid,)).fetchone()[0]

def require_current(c,pid):
    if not eligible(c,pid):
        raise HTTPException(403,"PROPERTY_AUTHORITY_NOT_CURRENT")

def apply(c,claims,action):
    from datetime import datetime,timezone
    try:
        pid=UUID(claims["property_id"])
        revision=claims["revision"]
        version=claims["property_version"]
        controller=claims["controller_subject"]
        previous=claims["previous_controller_subject"]
        place=claims["place_id"]
        jurisdiction=claims["jurisdiction_id"]
        evidence=claims["evidence_reference"]
        if (type(revision)!=int or not 0<revision<2**63 or type(version)!=int or not 0<version<2**63
            or any(not isinstance(x,str) or not 1<=len(x)<=n for x,n in
            ((controller,256),(previous,256),(place,128),(jurisdiction,100),(evidence,160)))):
            raise ValueError()
        if claims["sub"]!=controller or claims.get("legal_authority")!="property-control":
            raise ValueError()
    except (KeyError,TypeError,ValueError):
        raise HTTPException(422,"INVALID_PROPERTY_CONTROLLER_CLAIM") from None
    # Account locks precede property locks, as in the session/delegation path.
    if action=="transfer":
        accounts=c.execute("SELECT subject,state FROM bnb_account WHERE subject=ANY(%s) ORDER BY subject FOR UPDATE",
            ([previous,controller],)).fetchall()
        if not any(x==(controller,"active") for x in accounts):
            raise HTTPException(409,"CONTROLLER_ACCOUNT_NOT_ACTIVE")
    prop=c.execute("SELECT host_subject,version FROM bnb_property WHERE id=%s FOR UPDATE",(pid,)).fetchone()
    if not prop:raise HTTPException(404,"PROPERTY_NOT_FOUND")
    if prop!=(previous,version):raise HTTPException(409,"PROPERTY_CONTROLLER_VERSION_CHANGED")
    prior=c.execute("SELECT revision,issuer,controller_subject,place_id,jurisdiction_id FROM bnb_current_property_controller WHERE property_id=%s",(pid,)).fetchone()
    if prior and (revision<=prior[0] or prior[1]!=claims["iss"]):
        raise HTTPException(409,"STALE_OR_FOREIGN_CONTROLLER_REVISION")
    if action=="transfer":
        if not prior or controller==previous:raise HTTPException(409,"INVALID_CONTROLLER_TRANSFER")
    elif controller!=previous:raise HTTPException(403,"CONTROLLER_MISMATCH")
    if action=="revoke":
        if not prior or (prior[2],prior[3],prior[4])!=(controller,place,jurisdiction):
            raise HTTPException(403,"CONTROLLER_REVOCATION_SCOPE_MISMATCH")
    else:
        binding=c.execute("""SELECT 1 FROM bnb_travel_place_binding WHERE property_id=%s
            AND place_id=%s AND jurisdiction_id=%s AND property_version=%s
            AND revoked_at IS NULL AND proof_expires_at>clock_timestamp()""",(pid,place,jurisdiction,version)).fetchone()
        if not binding:raise HTTPException(403,"CONTROLLER_LOCATION_MISMATCH")
    if claims["exp"]<=datetime.now(timezone.utc).timestamp():
        raise HTTPException(401,"PROPERTY_PROOF_EXPIRED")
    if action=="verify" and prior and (prior[3],prior[4])!=(place,jurisdiction):
        raise HTTPException(409,"CONTROLLER_LOCATION_CHANGE_REQUIRES_REVIEW")
    # Transfer or withdrawal suspends publication and prevents old quotes,
    # grants and pending booking commitments from being reused.
    if action in ("transfer","revoke"):
        c.execute("UPDATE bnb_property SET host_subject=%s,status='suspended',version=version+1 WHERE id=%s",(controller,pid))
        version+=1
        c.execute("UPDATE bnb_property_grant SET revoked_at=clock_timestamp() WHERE property_id=%s AND revoked_at IS NULL",(pid,))
        c.execute("UPDATE bnb_property_claim SET state='revoked' WHERE property_id=%s AND state<>'revoked'",(pid,))
        c.execute("UPDATE bnb_price_quote SET status='revoked' WHERE property_id=%s AND status='issued'",(pid,))
        c.execute("UPDATE bnb_booking_request SET state='expired',version=version+1,decided_at=clock_timestamp() WHERE property_id=%s AND state='requested'",(pid,))
        c.execute("UPDATE bnb_reservation SET status='recovery_required' WHERE property_id=%s AND status='payment_pending'",(pid,))
        c.execute("UPDATE bnb_hold SET status='cancelled' WHERE property_id=%s AND status='held'",(pid,))
    inserted=c.execute("""INSERT INTO bnb_property_controller_revision
       (property_id,revision,controller_subject,property_version,issuer,proof_jti,place_id,jurisdiction_id,
        decision,evidence_reference,effective_at,expires_at)
       VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,to_timestamp(%s),to_timestamp(%s))
       ON CONFLICT DO NOTHING RETURNING revision""",
       (pid,revision,controller,version,claims["iss"],claims["jti"],place,jurisdiction,
        "revoked" if action=="revoke" else "allowed",evidence,claims["nbf"],claims["exp"])).fetchone()
    if not inserted:raise HTTPException(409,"CONTROLLER_PROOF_REPLAY")
    c.execute("INSERT INTO bnb_audit(id,subject,action,resource_id) VALUES(gen_random_uuid(),%s,%s,%s)",
        (controller,"bnb.property.controller_"+action,pid))
    return {"accepted":True,"revision":revision,"property_version":version,"published":False}

def guest_fence(c,pid,guest,proof_expiry):
    """Bind the independently verified guest decision to current legal sources.
    Persist commitments and expiry only, never raw identity proof or age."""
    from datetime import datetime,timezone
    row=c.execute("""SELECT p.version,a.revision,e.revision,j.revision,j.proof_jti,b.proof_jti,
          e.proof_jti,a.proof_jti,
          extract(epoch FROM least(a.expires_at,b.proof_expires_at,e.expires_at,j.expires_at))
        FROM bnb_property p
        JOIN bnb_current_property_controller a ON a.property_id=p.id
        JOIN bnb_compliance_eligibility e ON e.property_id=p.id
        JOIN bnb_travel_place_binding b ON b.property_id=p.id
        JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=b.jurisdiction_id
        WHERE p.id=%s AND bnb_current_legal_authority(p.id)""",(pid,)).fetchone()
    if not row:raise HTTPException(403,"PROPERTY_AUTHORITY_NOT_CURRENT")
    expiry=float(row[8])
    if proof_expiry is not None:expiry=min(expiry,proof_expiry)
    if expiry<=datetime.now(timezone.utc).timestamp():raise HTTPException(403,"GUEST_ELIGIBILITY_EXPIRED")
    return {"property_id":str(pid),"guest":guest,"authority":list(row[:8]),"expires_at":expiry}

def require_guest_fence(c,pid,request_id,guest):
    if not required(c,pid):return
    from datetime import datetime,timezone
    row=c.execute("""SELECT guest_eligibility_fence FROM bnb_booking_request
        WHERE id=%s AND property_id=%s AND guest_subject=%s""",(request_id,pid,guest)).fetchone()
    old=row[0] if row else None
    if not isinstance(old,dict) or type(old.get("expires_at")) not in (int,float) or old["expires_at"]<=datetime.now(timezone.utc).timestamp():
        raise HTTPException(403,"GUEST_ELIGIBILITY_EXPIRED")
    if guest_fence(c,pid,guest,old["expires_at"])!=old:
        raise HTTPException(403,"GUEST_ELIGIBILITY_REVISION_MISMATCH")
