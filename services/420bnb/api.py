"""420BnB bounded runtime slice. NEVER accepts client financial finality."""
import hashlib
import json
import logging
import time
import os
import sys
from pathlib import Path
from datetime import datetime, timedelta, timezone
from uuid import UUID,uuid4

import psycopg
sys.path.insert(0,str(Path(__file__).resolve().parent))
from identity import verify_external_token
from authority import verify_authority
import property_authority
import economic_quote
from calendar_engine import peak_used,strict_local_instant,local_stay_window
from availability_projection import refresh as refresh_availability_projection
from discovery_sync import synchronize as sync_discovery_projection
from casework_policy import report_retention_interval
from pricing import quote_breakdown
from travel_location import resolve_public_place, TravelLocationUnavailable
from fastapi import FastAPI, Header, HTTPException, Response
from pydantic import BaseModel, Field
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

app = FastAPI(title="420BnB", version="0.1.0")
@app.exception_handler(RequestValidationError)
async def redact_invalid_request(request, exc):
    return JSONResponse({"detail":"INVALID_REQUEST"},status_code=422)
@app.middleware("http")
async def bounded_api_security_headers(request,call_next):
    """Prevent API data caching, MIME sniffing and browser framing.
    Identity and financial actions never depend on browser session cookies.
    """
    started=time.monotonic()
    trace_id=uuid4().hex
    try:
        response=await call_next(request)
    except Exception:
        # Suppress unredacted exception tracebacks: they may contain DB parameters
        # or private guest/host identifiers. The structured signal is sufficient.
        logging.getLogger("bnb.operations").error("api_request_failed",extra={
            "route_template":"unhandled","http_method":request.method,
            "request_id":trace_id})
        response=JSONResponse({"detail":"SERVICE_UNAVAILABLE"},status_code=503)
    route=request.scope.get("route")
    template=getattr(route,"path", "unmatched")
    # No raw URL, token, guest identity, private address or request body is logged.
    logging.getLogger("bnb.operations").info("api_request",extra={
        "route_template":template,"http_method":request.method,
        "response_status":response.status_code,
        "duration_ms":round((time.monotonic()-started)*1000,2),
        "request_id":trace_id})
    response.headers["X-Request-ID"]=trace_id
    response.headers.setdefault("Cache-Control","no-store")
    response.headers["X-Content-Type-Options"]="nosniff"
    response.headers["X-Frame-Options"]="DENY"
    response.headers["Referrer-Policy"]="no-referrer"
    response.headers["Content-Security-Policy"]="default-src 'none'; frame-ancestors 'none'"
    return response


_release_contract = None
DATABASE_URL = os.getenv("BNB_DATABASE_URL", "")
if os.getenv("BNB_ENV") == "production":
    # Mandatory even when an operator starts uvicorn directly rather than the wrapper.
    try:
        from production import load_contract, verify_database
        from psycopg.conninfo import make_conninfo
        _contract, _bindings, _database_values = load_contract()
        _release_contract = _contract
        with psycopg.connect(**_database_values) as _startup_connection:
            verify_database(_startup_connection)
        os.environ.update(_bindings)
        DATABASE_URL = make_conninfo(**_database_values)
    except Exception:
        raise RuntimeError("PRODUCTION_START_FAILED") from None


def current_activation():
    from activation import Activation
    if _release_contract is None:
        return Activation()
    from production import load_activation
    return load_activation(_release_contract)


def capability_allowed(name):
    # Nonproduction isolated fixtures retain their existing rehearsal behavior.
    # No real checkout is enabled without a verified mounted grant.
    return _release_contract is None or current_activation().permits(name)


def require_capability(name):
    if not capability_allowed(name):
        raise HTTPException(503, "CAPABILITY_UNAVAILABLE")


@app.get("/v1/bnb/activation")
def activation_status():
    return {"schema":"420.bnb.activation-status.v1",
            "capabilities":current_activation().status()}


def db():
    if not DATABASE_URL:
        raise HTTPException(503, "DATABASE_UNAVAILABLE")
    return psycopg.connect(DATABASE_URL)


def session_proof(authorization):
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(401, "UNAUTHORIZED")
    return verify_external_token(authorization[7:])


def fence_session(c, proof):
    """Lock account before session; retain both locks until the caller commits.
    Recovery, establishment and revocation serialize on the same account row.
    Use wall clock after lock acquisition, not transaction-start now().
    """
    account=c.execute("""SELECT state,recovery_epoch FROM bnb_account
        WHERE subject=%s FOR UPDATE""",(proof["subject"],)).fetchone()
    if not account or account[0]!="active":
        raise HTTPException(401,"SESSION_NOT_ACTIVE")
    session=c.execute("""SELECT recovery_epoch,revoked_at,expires_at FROM bnb_identity_session
        WHERE subject=%s AND issuer=%s AND issuer_session_id=%s FOR UPDATE""",
        (proof["subject"],proof["issuer"],proof["issuer_session_id"])).fetchone()
    now=datetime.now(timezone.utc)
    if (not session or session[0]!=account[1] or session[1] is not None
        or session[2]<=now or proof["expires_at"]<=now):
        raise HTTPException(401,"SESSION_NOT_ACTIVE")
    return proof["subject"]


def active_subject(authorization):
    proof=session_proof(authorization)
    with db() as c:
        return fence_session(c,proof)



class PropertyInput(BaseModel):
    title: str = Field(min_length=3, max_length=160)
    public_region: str = Field(min_length=2, max_length=100)
    capacity: int = Field(ge=1, le=1000)
    nightly_minor: int = Field(ge=0, le=10**12, strict=True)
    currency: str = Field(pattern="^[A-Z]{3}$")


def peak_occupied_units(intervals,start,end):
    """Peak concurrent quantity within half-open [start,end), not sum of every overlap."""
    events=[]
    for left,right,units in intervals:
        left=max(start,left)
        right=min(end,right)
        if left<right:
            events.append((left,1,int(units)))
            events.append((right,0,-int(units)))
    active=peak=0
    for _,_,delta in sorted(events):
        active+=delta
        peak=max(peak,active)
    return peak


class SeasonalRate(BaseModel):
    start: str=Field(pattern=r"^\d{4}-\d{2}-\d{2}$")
    end: str=Field(pattern=r"^\d{4}-\d{2}-\d{2}$")
    nightly_minor: int=Field(ge=0,le=10**12,strict=True)


class RatePlanInput(BaseModel):
    expected_property_version: int=Field(ge=1)
    seasonal_rates: list[SeasonalRate]=Field(default_factory=list,max_length=100)
    cleaning_minor: int=Field(ge=0,le=10**12,strict=True)
    service_minor: int=Field(default=0,ge=0,le=10**12,strict=True)
    tax_bps: int=Field(default=0,ge=0,le=10000,strict=True)
    discount_bps: int=Field(default=0,ge=0,le=10000,strict=True)


class QuoteInput(BaseModel):
    property_id: str
    unit_id: str|None=None
    checkin: str=Field(pattern=r"^\d{4}-\d{2}-\d{2}$")
    checkout: str=Field(pattern=r"^\d{4}-\d{2}-\d{2}$")
    units: int=Field(default=1,ge=1,le=100,strict=True)
    payer_max_minor: int|None=Field(default=None,ge=0,le=10**15,strict=True)
    nonce: str=Field(min_length=8,max_length=128)


@app.put("/v1/bnb/account/properties/{property_id}/rate-plan")
def revise_rate_plan(property_id:str,payload:RatePlanInput,authorization:str|None=Header(None)):
    from datetime import date
    periods=[]
    for item in payload.seasonal_rates:
        try: a,z=date.fromisoformat(item.start),date.fromisoformat(item.end)
        except ValueError:raise HTTPException(422,"INVALID_SEASONAL_DATE")
        if a>=z:raise HTTPException(422,"INVALID_SEASONAL_WINDOW")
        periods.append((a,z))
    periods.sort()
    if any(periods[i][0]<periods[i-1][1] for i in range(1,len(periods))):
        raise HTTPException(422,"OVERLAPPING_SEASONAL_RATES")
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            owner_draft(c,property_id,subject,payload.expected_property_version)
            rates=[x.model_dump() for x in payload.seasonal_rates]
            row=c.execute("""INSERT INTO bnb_rate_plan
                (property_id,seasonal_rates,cleaning_minor,service_minor,tax_bps,discount_bps)
                VALUES (%s,%s::jsonb,%s,%s,%s,%s)
                ON CONFLICT(property_id) DO UPDATE SET
                version=bnb_rate_plan.version+1,seasonal_rates=EXCLUDED.seasonal_rates,
                cleaning_minor=EXCLUDED.cleaning_minor,service_minor=EXCLUDED.service_minor,
                tax_bps=EXCLUDED.tax_bps,discount_bps=EXCLUDED.discount_bps,updated_at=now()
                RETURNING version""",
                (property_id,json.dumps(rates),payload.cleaning_minor,payload.service_minor,
                 payload.tax_bps,payload.discount_bps)).fetchone()
            version=bump_property(c,property_id,subject,"bnb.rate_plan.updated")
    return {"property_id":property_id,"rate_version":row[0],
            "property_version":version,"financial_finality":False}


class EconomicAuthorityRevisionInput(BaseModel):
    proof:str=Field(min_length=1,max_length=30000)

@app.post("/v1/bnb/internal/economic-authority/{kind}/{property_id}",status_code=202)
def revise_economic_authority(kind:str,property_id:UUID,payload:EconomicAuthorityRevisionInput):
    if kind not in ("tax","pay"):raise HTTPException(404,"NOT_FOUND")
    prefix="BNB_COMPLIANCE_AUTHORITY" if kind=="tax" else "BNB_PAY"
    purpose="bnb-tax-revision" if kind=="tax" else "pay-economic-revision"
    claims=verify_authority(payload.proof,prefix,purpose)
    if claims.get("property_id")!=str(property_id):raise HTTPException(403,"ECONOMIC_PROPERTY_MISMATCH")
    with db() as c:
        with c.transaction():
            if not c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(property_id,)).fetchone():
                raise HTTPException(404,"NOT_FOUND")
            revision=economic_quote.authority_revision(c,property_id,kind,claims)
    return {"revision":revision,"decision":claims["decision"]}

@app.post("/v1/bnb/quotes",status_code=201)
def issue_quote(payload:QuoteInput,authorization:str|None=Header(None),
                x_tax_authority_proof:str|None=Header(None),x_economic_authority_proof:str|None=Header(None)):
    require_capability("reservation_requests")
    from datetime import date
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    try:
        UUID(payload.property_id)
        if payload.unit_id is not None:UUID(payload.unit_id)
    except (TypeError,ValueError):
        raise HTTPException(422,"INVALID_PROPERTY_OR_UNIT_ID")
    try:checkin=date.fromisoformat(payload.checkin);checkout=date.fromisoformat(payload.checkout)
    except ValueError:raise HTTPException(422,"INVALID_LOCAL_DATE")
    digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            # Same-guest nonce collision across distinct properties is serialized
            # before property locking, avoiding unhandled unique-constraint races.
            c.execute("SELECT subject FROM bnb_account WHERE subject=%s FOR UPDATE",(subject,))
            prop=c.execute("""SELECT capacity,nightly_minor,status,version,currency,title
                FROM bnb_property WHERE id=%s FOR UPDATE""",(payload.property_id,)).fetchone()
            if not prop or prop[2]!="published":raise HTTPException(404,"NOT_FOUND")
            property_authority.require_current(c,payload.property_id)
            prior=c.execute("""SELECT id,request_digest,expires_at,status,calculation
                FROM bnb_price_quote WHERE guest_subject=%s AND nonce=%s FOR UPDATE""",
                (subject,payload.nonce)).fetchone()
            if prior:
                if prior[1]!=digest:raise HTTPException(409,"QUOTE_NONCE_CONFLICT")
                return {"id":str(prior[0]),"status":("expired" if prior[2]<=datetime.now(timezone.utc) else prior[3]),
                        "calculation":prior[4],"financial_finality":False}
            policy=c.execute("""SELECT timezone_id,min_nights,house_rules,cancellation_policy
                FROM bnb_listing_policy WHERE property_id=%s""",
                (payload.property_id,)).fetchone()
            if not policy:raise HTTPException(503,"PRICING_POLICY_UNAVAILABLE")
            try:start,end,nights=local_stay_window(checkin,checkout,policy[0])
            except ValueError as e:raise HTTPException(422,str(e))
            validate_window(start,end)
            if nights<policy[1]:raise HTTPException(422,"MINIMUM_STAY_NOT_MET")
            rate=c.execute("""SELECT version,seasonal_rates,cleaning_minor,service_minor,
                tax_bps,discount_bps FROM bnb_rate_plan WHERE property_id=%s""",
                (payload.property_id,)).fetchone()
            if not rate:raise HTTPException(503,"RATE_PLAN_UNAVAILABLE")
            capacity=prop[0]
            if payload.unit_id:
                unit=c.execute("""SELECT quantity FROM bnb_unit WHERE property_id=%s AND id=%s""",
                               (payload.property_id,payload.unit_id)).fetchone()
                if not unit:raise HTTPException(404,"UNIT_NOT_FOUND")
                capacity=unit[0]
            elif c.execute("SELECT 1 FROM bnb_unit WHERE property_id=%s LIMIT 1",
                           (payload.property_id,)).fetchone():
                raise HTTPException(422,"UNIT_SELECTION_REQUIRED")
            used=occupancy_in_window(c,payload.property_id,payload.unit_id,start,end)
            if used is None or capacity-used<payload.units:
                raise HTTPException(409,"CAPACITY_EXHAUSTED")
            tax_bps=rate[4]
            tax=None
            if x_tax_authority_proof or _release_contract is not None:
                if not x_tax_authority_proof:raise HTTPException(403,"INDEPENDENT_TAX_AUTHORITY_REQUIRED")
                tax=verify_authority(x_tax_authority_proof,"BNB_COMPLIANCE_AUTHORITY","bnb-tax-determination")
                jurisdiction=c.execute("SELECT jurisdiction_id FROM bnb_travel_place_binding WHERE property_id=%s",(payload.property_id,)).fetchone()
                if (not jurisdiction or tax.get("jurisdiction_id")!=jurisdiction[0] or
                    tax.get("property_id")!=payload.property_id or tax.get("guest_subject")!=subject or
                    tax.get("checkin")!=payload.checkin or tax.get("checkout")!=payload.checkout or
                    tax.get("currency")!=prop[4] or tax.get("rate_version")!=rate[0] or
                    tax.get("taxable_components")!=["accommodation_net","cleaning","service"] or
                    type(tax.get("tax_bps")) is not int or not 0<=tax["tax_bps"]<=10000 or
                    not isinstance(tax.get("revision"),str) or not tax["revision"]):
                    raise HTTPException(403,"TAX_DETERMINATION_SCOPE_MISMATCH")
                tax_bps=tax["tax_bps"]
            try:
                calculation=quote_breakdown(checkin,checkout,payload.units,prop[1],
                    rate[1],rate[2],tax_bps,rate[5],rate[3],policy[1])
            except (ValueError,OverflowError) as e:raise HTTPException(422,str(e))
            if payload.payer_max_minor is not None and calculation["total_minor"]>payload.payer_max_minor:
                raise HTTPException(409,"PAYER_MAX_EXCEEDED")
            snapshot={"property_id":payload.property_id,"unit_id":payload.unit_id,
                "guest":subject,"property_version":prop[3],"rate_version":rate[0],
                "timezone":policy[0],"house_rules":policy[2],"cancellation_policy":policy[3],
                "calculation":calculation,"currency":prop[4],"checkin":payload.checkin,
                "checkout":payload.checkout,"payer_max_minor":payload.payer_max_minor,
                "quantity":payload.units,"pricing_schema":"420.bnb.stay-quote.v2"}
            if tax:
                if tax.get("tax_minor")!=calculation["tax_minor"]:raise HTTPException(409,"TAX_AMOUNT_MISMATCH")
                snapshot["tax_authority"]={"issuer":tax["iss"],"revision":tax["revision"],"jurisdiction_id":tax["jurisdiction_id"],"tax_bps":tax_bps}
            if x_economic_authority_proof or _release_contract is not None:
                if not tax or not x_economic_authority_proof:raise HTTPException(403,"INDEPENDENT_ECONOMIC_AUTHORITY_REQUIRED")
                proof=verify_authority(x_economic_authority_proof,"BNB_PAY","pay-economic-quote")
                host=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s",(payload.property_id,)).fetchone()[0]
                terms=economic_quote.validate_terms(proof.get("economic_terms"),snapshot,host,tax["jurisdiction_id"],current_activation(),datetime.now(timezone.utc))
                if terms["tax_revision"]!=tax["revision"] or proof.get("merchant_activated") is not True or proof.get("compensation_policy_approved") is not True:
                    raise HTTPException(403,"ECONOMIC_AUTHORITY_NOT_APPROVED")
                if not economic_quote.revision_matches(c,payload.property_id,"tax",terms["tax_revision"]) or not economic_quote.revision_matches(c,payload.property_id,"pay",economic_quote.revision_reference(terms)):
                    economic_quote.invalid()
                snapshot["authority_revisions"]={k:c.execute("SELECT max(revision) FROM bnb_economic_authority_revision WHERE property_id=%s AND authority_kind=%s",(payload.property_id,k)).fetchone()[0] for k in ("tax","pay")}
                snapshot["economic_authority"]=terms
            data=json.dumps(snapshot,sort_keys=True,separators=(",",":"))
            signature=hashlib.sha256(data.encode()).hexdigest()
            uid=uuid4()
            expires=datetime.now(timezone.utc)+timedelta(minutes=10)
            if tax:expires=min(expires,datetime.fromtimestamp(tax["exp"],timezone.utc))
            if snapshot.get("economic_authority"):expires=min(expires,datetime.fromtimestamp(snapshot["economic_authority"]["expires_at"],timezone.utc))
            c.execute("""INSERT INTO bnb_price_quote
                (id,guest_subject,property_id,unit_id,property_version,rate_version,
                period,checkin,checkout,currency,quantity,calculation,policy_snapshot,
                snapshot_sha256,expires_at,nonce,request_digest)
                VALUES (%s,%s,%s,%s,%s,%s,tstzrange(%s,%s,'[)'),%s,%s,%s,%s,
                %s::jsonb,%s::jsonb,%s,%s,%s,%s)""",
                (uid,subject,payload.property_id,payload.unit_id,prop[3],rate[0],
                 start,end,checkin,checkout,prop[4],payload.units,json.dumps(calculation),
                 data,signature,expires,payload.nonce,digest))
    return {"id":str(uid),"status":"issued","expires_at":expires.isoformat(),
            "snapshot_sha256":signature,"policy_snapshot":snapshot,
            "policy_snapshot_text":data,"start":start.isoformat(),"end":end.isoformat(),
            "calculation":calculation,"currency":prop[4],
            "financial_finality":False}


@app.post("/v1/bnb/quotes/{quote_id}/revoke")
def revoke_quote(quote_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            row=c.execute("""SELECT property_id,guest_subject,status,expires_at FROM
                bnb_price_quote WHERE id=%s""",(quote_id,)).fetchone()
            if not row or row[1]!=subject:raise HTTPException(404,"NOT_FOUND")
            owner_property_id=row[0]
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(owner_property_id,))
            row=c.execute("""SELECT status,expires_at FROM bnb_price_quote
                WHERE id=%s FOR UPDATE""",(quote_id,)).fetchone()
            if row[0]=="revoked":return {"id":quote_id,"status":"revoked"}
            if row[1]<=datetime.now(timezone.utc):
                raise HTTPException(409,"QUOTE_EXPIRED")
            if c.execute("SELECT 1 FROM bnb_hold WHERE quote_id=%s LIMIT 1",
                         (quote_id,)).fetchone():
                raise HTTPException(409,"QUOTE_ALREADY_USED")
            c.execute("UPDATE bnb_price_quote SET status='revoked' WHERE id=%s",(quote_id,))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.quote.revoked',%s)""",(uuid4(),subject,owner_property_id))
    return {"id":quote_id,"status":"revoked"}


@app.get("/v1/bnb/quotes/{quote_id}")
def get_quote(quote_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT guest_subject,status,expires_at,calculation,currency,
            snapshot_sha256,policy_snapshot,lower(period),upper(period) FROM bnb_price_quote WHERE id=%s""",(quote_id,)).fetchone()
        valid=bool(row and row[0]==subject and economic_quote.current(c,quote_id,required=_release_contract is not None))
    if not row or row[0]!=subject:raise HTTPException(404,"NOT_FOUND")
    state="expired" if row[2]<=datetime.now(timezone.utc) else row[1] if valid or row[1]=="revoked" else "superseded"
    return {"id":quote_id,"status":state,"expires_at":row[2].isoformat(),
            "calculation":row[3],"currency":row[4].strip(),
            "snapshot_sha256":row[5],"policy_snapshot":row[6],
            "policy_snapshot_text":json.dumps(row[6],sort_keys=True,separators=(",",":")),
            "start":row[7].isoformat(),"end":row[8].isoformat(),
            "financial_finality":False}


class HoldInput(BaseModel):
    property_id: str
    unit_id: str | None = None
    quote_id: str | None = None
    start: datetime
    end: datetime
    units: int = Field(default=1, ge=1, le=100)
    policy_snapshot: str = Field(min_length=1, max_length=20000)


def validate_window(start, end):
    if start.tzinfo is None or end.tzinfo is None:
        raise HTTPException(422, "TIMEZONE_REQUIRED")
    if not (datetime.now(timezone.utc) < start < end <= start + timedelta(days=90)):
        raise HTTPException(422, "INVALID_WINDOW")


@app.get("/health/live")
def live():
    return {"status": "live"}


@app.get("/health/ready")
def ready():
    """Ready only when the expected schema is present; fail closed on drift."""
    try:
        with db() as c:
            current=c.execute("SELECT to_regclass('public.bnb_schema_migration')").fetchone()[0]
            if current is None:
                raise HTTPException(503,"SCHEMA_NOT_MIGRATED")
            records=c.execute("SELECT version FROM bnb_schema_migration ORDER BY version").fetchall()
            if [row[0] for row in records]!=list(range(1,35)):
                raise HTTPException(503,"SCHEMA_VERSION_MISMATCH")
    except psycopg.Error:
        # A database outage or connection exhaustion is not a ready API.
        # Never leak DSNs, SQL statements, hostnames or credentials to probes.
        raise HTTPException(503,"DATABASE_UNAVAILABLE") from None
    return {"status":"ready","transactions_enabled":False,"schema_version":34}


class GuestMessageInput(BaseModel):
    body: str=Field(min_length=1,max_length=3000)
    nonce: str=Field(min_length=8,max_length=128)

class GuestReviewInput(BaseModel):
    rating: int=Field(ge=1,le=5,strict=True)
    body: str=Field(min_length=10,max_length=2000)


@app.get("/v1/bnb/search")
def guest_search(region:str="",q:str="",min_capacity:int=1,limit:int=20,offset:int=0):
    require_capability("discovery")
    if min_capacity<1 or min_capacity>1000 or limit<1 or limit>50 or offset<0 or offset>5000:
        raise HTTPException(422,"INVALID_SEARCH_WINDOW")
    if len(region)>100 or len(q)>100:raise HTTPException(422,"SEARCH_TOO_LONG")
    with db() as c:
        rows=c.execute("""SELECT id,title,public_region,capacity,nightly_minor,currency
            FROM bnb_property p WHERE p.status='published' AND (bnb_current_legal_authority(p.id) OR (NOT """+("TRUE" if os.getenv("BNB_ENV")=="production" else "FALSE")+""" AND NOT EXISTS(SELECT 1 FROM bnb_property_controller_revision ca WHERE ca.property_id=p.id))) AND EXISTS (SELECT 1 FROM bnb_compliance_eligibility e
                JOIN bnb_travel_place_binding b ON b.property_id=e.property_id
                    AND b.jurisdiction_id=e.jurisdiction_id
                JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=e.jurisdiction_id
                WHERE e.property_id=p.id AND e.decision='allowed' AND e.revoked_at IS NULL
                AND e.property_version=p.version AND e.effective_at<=now()
                AND e.expires_at>now() AND b.revoked_at IS NULL
                AND b.property_version=p.version AND b.proof_expires_at>now()
                 AND (e.jurisdiction_policy_revision IS NULL OR (e.jurisdiction_policy_revision=j.revision AND e.jurisdiction_policy_jti=j.proof_jti AND e.location_proof_jti=b.proof_jti AND e.approved_place_id=b.place_id))
                AND j.decision='allowed' AND j.revoked_at IS NULL
                AND j.effective_at<=now() AND j.expires_at>now()) AND capacity>=%s
            AND (%s='' OR public_region ILIKE %s ESCAPE '\\')
            AND (%s='' OR title ILIKE %s ESCAPE '\\')
            ORDER BY id LIMIT %s OFFSET %s""",
            (min_capacity,region,"%"+region.replace("\\","\\\\").replace("%","\\%").replace("_","\\_")+"%",
             q,"%"+q.replace("\\","\\\\").replace("%","\\%").replace("_","\\_")+"%",limit,offset)).fetchall()
    return [{"id":str(x[0]),"title":x[1],"public_region":x[2],
             "capacity":x[3],"nightly_minor":x[4],"currency":x[5]} for x in rows]


class TravelBindingProof(BaseModel):
    proof: str = Field(min_length=20,max_length=8192)

@app.post("/v1/bnb/travel/place-binding")
def ingest_travel_place_binding(payload:TravelBindingProof):
    """Accept only independently signed location/property proofs; never host self-claims."""
    claims=verify_authority(payload.proof,"BNB_LOCATION_AUTHORITY","bnb_property_place")
    try:
        property_id=UUID(claims["property_id"])
        place_id=claims["place_id"]
        if not isinstance(place_id,str) or not place_id or len(place_id)>128:
            raise ValueError()
    except (KeyError,ValueError,TypeError):
        raise HTTPException(422,"INVALID_PLACE_BINDING")
    try:
        place=resolve_public_place(place_id)
    except (ValueError,TravelLocationUnavailable):
        raise HTTPException(503,"PUBLIC_PLACE_UNAVAILABLE")
    jurisdiction=claims.get("jurisdiction_id")
    if not isinstance(jurisdiction,str) or not (1<=len(jurisdiction)<=100) or not jurisdiction.isascii() or not all(ch.isalnum() or ch in "-_" for ch in jurisdiction):
        raise HTTPException(422,"INVALID_JURISDICTION_SCOPE")
    grid_lat=claims.get("marker_grid_lat")
    grid_lon=claims.get("marker_grid_lon")
    if (grid_lat is None)!=(grid_lon is None) or (grid_lat is not None and
        (type(grid_lat)!=int or type(grid_lon)!=int or not -90<=grid_lat<=89 or not -180<=grid_lon<=179)):
        raise HTTPException(422,"INVALID_COARSE_MARKER")
    if claims.get("region")!=place["region"] or claims.get("country")!=place["country"]:
        raise HTTPException(409,"PLACE_PROVENANCE_MISMATCH")
    with db() as c:
        with c.transaction():
            prop=c.execute("SELECT version FROM bnb_property WHERE id=%s FOR UPDATE",(property_id,)).fetchone()
            if not prop or claims.get("property_version")!=prop[0]:
                raise HTTPException(409,"PROPERTY_VERSION_CHANGED")
            prior=c.execute("SELECT proof_jti FROM bnb_travel_place_binding WHERE property_id=%s FOR UPDATE",(property_id,)).fetchone()
            if prior and prior[0]==claims["jti"]:
                return {"accepted":True,"replayed":True}
            if c.execute("SELECT 1 FROM bnb_travel_place_binding WHERE proof_jti=%s",(claims["jti"],)).fetchone():
                raise HTTPException(409,"PROOF_REPLAY")
            c.execute("""INSERT INTO bnb_travel_place_binding
                (property_id,place_id,region,country,jurisdiction_id,marker_grid_lat,marker_grid_lon,issuer,proof_jti,proof_expires_at,property_version)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,to_timestamp(%s),%s)
                ON CONFLICT(property_id) DO UPDATE SET
                place_id=excluded.place_id,region=excluded.region,country=excluded.country,
                jurisdiction_id=excluded.jurisdiction_id,
                marker_grid_lat=excluded.marker_grid_lat,marker_grid_lon=excluded.marker_grid_lon,
                issuer=excluded.issuer,proof_jti=excluded.proof_jti,
                proof_expires_at=excluded.proof_expires_at,
                property_version=excluded.property_version,revoked_at=NULL,updated_at=now()""",
                (property_id,place_id,place["region"],place["country"],jurisdiction,grid_lat,grid_lon,claims["iss"],claims["jti"],claims["exp"],prop[0]))
    return {"accepted":True,"replayed":False}

@app.post("/v1/bnb/internal/property-controller/{action}")
def ingest_property_controller(action:str,payload:TravelBindingProof):
    if action not in ("verify","transfer","revoke"):
        raise HTTPException(422,"INVALID_CONTROLLER_ACTION")
    claims=verify_authority(payload.proof,"BNB_PROPERTY","property-controller-"+action)
    with db() as c:
        with c.transaction():
            return property_authority.apply(c,claims,action)


class ComplianceProofInput(BaseModel):
    proof:str=Field(min_length=32,max_length=8192)

@app.post("/v1/bnb/compliance/eligibility")
def ingest_compliance_eligibility(payload:ComplianceProofInput):
    """Only independent Compliance issuer can assert legal eligibility."""
    claims=verify_authority(payload.proof,"BNB_COMPLIANCE_AUTHORITY","bnb_accommodation_eligibility")
    try:property_id=UUID(claims["property_id"])
    except (KeyError,TypeError,ValueError):raise HTTPException(422,"INVALID_PROPERTY_ID")
    jurisdiction=claims.get("jurisdiction_id")
    decision=claims.get("decision")
    revision=claims.get("revision")
    license_ref=claims.get("license_reference")
    min_age=claims.get("minimum_guest_age")
    identity_required=claims.get("identity_required")
    if (not isinstance(jurisdiction,str) or not (1<=len(jurisdiction)<=100)
        or not jurisdiction.isascii() or not all(ch.isalnum() or ch in "-_" for ch in jurisdiction)
        or decision not in ("allowed","prohibited") or type(revision)!=int or revision<1
        or not isinstance(license_ref,str) or not (1<=len(license_ref)<=160)
        or (min_age is not None and (type(min_age)!=int or not 0<=min_age<=120))
        or type(identity_required)!=bool):
        raise HTTPException(422,"INVALID_COMPLIANCE_CLAIMS")
    with db() as c:
        with c.transaction():
            prop=c.execute("SELECT version,host_subject FROM bnb_property WHERE id=%s FOR UPDATE",(property_id,)).fetchone()
            if not prop:raise HTTPException(404,"PROPERTY_NOT_FOUND")
            if claims.get("controller_subject")!=prop[1]:
                raise HTTPException(403,"COMPLIANCE_CONTROLLER_MISMATCH")
            if claims.get("property_version")!=prop[0]:
                raise HTTPException(409,"PROPERTY_VERSION_CHANGED")
            binding=c.execute("""SELECT jurisdiction_id,place_id,proof_jti FROM bnb_travel_place_binding
                WHERE property_id=%s AND revoked_at IS NULL AND proof_expires_at>now()
                AND property_version=%s""",(property_id,prop[0])).fetchone()
            if not binding or binding[0]!=jurisdiction or claims.get("place_id")!=binding[1]:
                raise HTTPException(403,"LOCATION_COMPLIANCE_SCOPE_MISMATCH")
            policy=c.execute("""SELECT revision,proof_jti FROM bnb_travel_jurisdiction_policy
                WHERE jurisdiction_id=%s AND decision='allowed' AND revoked_at IS NULL
                AND effective_at<=clock_timestamp() AND expires_at>clock_timestamp()""",(jurisdiction,)).fetchone()
            if decision=="allowed" and (not policy or type(claims.get("jurisdiction_policy_revision"))!=int or
                claims["jurisdiction_policy_revision"]!=policy[0] or claims.get("jurisdiction_policy_jti")!=policy[1] or
                claims.get("location_proof_jti")!=binding[2]):
                raise HTTPException(403,"COMPLIANCE_PUBLICATION_BINDING_MISMATCH")
            bound=(policy[0],policy[1],binding[2],binding[1]) if decision=="allowed" else (None,None,None,None)
            prior=c.execute("""SELECT revision,issuer FROM bnb_compliance_eligibility
                WHERE property_id=%s FOR UPDATE""",(property_id,)).fetchone()
            if prior and prior[1]!=claims["iss"]:
                raise HTTPException(403,"COMPLIANCE_ISSUER_TRANSFER_REQUIRES_AUTHORIZATION")
            if prior and revision<=prior[0]:
                raise HTTPException(409,"STALE_COMPLIANCE_REVISION")
            c.execute("""INSERT INTO bnb_compliance_eligibility
                (property_id,jurisdiction_id,decision,license_reference,minimum_guest_age,
                 identity_required,issuer,proof_jti,revision,property_version,effective_at,expires_at,
                 jurisdiction_policy_revision,jurisdiction_policy_jti,location_proof_jti,approved_place_id)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,to_timestamp(%s),to_timestamp(%s),%s,%s,%s,%s)
                ON CONFLICT(property_id) DO UPDATE SET
                jurisdiction_id=excluded.jurisdiction_id,decision=excluded.decision,
                license_reference=excluded.license_reference,minimum_guest_age=excluded.minimum_guest_age,
                identity_required=excluded.identity_required,issuer=excluded.issuer,
                proof_jti=excluded.proof_jti,revision=excluded.revision,
                property_version=excluded.property_version,effective_at=excluded.effective_at,
                expires_at=excluded.expires_at,revoked_at=NULL,
                jurisdiction_policy_revision=excluded.jurisdiction_policy_revision,jurisdiction_policy_jti=excluded.jurisdiction_policy_jti,
                location_proof_jti=excluded.location_proof_jti,approved_place_id=excluded.approved_place_id""",
                (property_id,jurisdiction,decision,license_ref,min_age,identity_required,
                 claims["iss"],claims["jti"],revision,prop[0],claims["nbf"],claims["exp"],*bound))
    return {"accepted":True,"revision":revision,"legal_authority":"independent"}

@app.post("/v1/bnb/compliance/eligibility/revoke")
def revoke_compliance_eligibility(payload:ComplianceProofInput):
    claims=verify_authority(payload.proof,"BNB_COMPLIANCE_AUTHORITY","bnb_accommodation_eligibility_revoke")
    try:property_id=UUID(claims["property_id"])
    except (KeyError,TypeError,ValueError):raise HTTPException(422,"INVALID_PROPERTY_ID")
    with db() as c:
        with c.transaction():
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(property_id,))
            prior=c.execute("""SELECT issuer,revoked_at,jurisdiction_id,property_version,revision
                FROM bnb_compliance_eligibility
                WHERE property_id=%s FOR UPDATE""",(property_id,)).fetchone()
            if not prior:raise HTTPException(404,"COMPLIANCE_RECORD_NOT_FOUND")
            if prior[0]!=claims["iss"]:raise HTTPException(403,"COMPLIANCE_ISSUER_MISMATCH")
            controller=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s",(property_id,)).fetchone()
            if not controller or claims.get("controller_subject")!=controller[0]:
                raise HTTPException(403,"COMPLIANCE_CONTROLLER_MISMATCH")
            # Withdrawal is scoped to the same property-place and policy revision.
            # A stale/misrouted source event cannot revoke a different jurisdiction.
            if (claims.get("jurisdiction_id")!=prior[2]
                or claims.get("property_version")!=prior[3]
                or type(claims.get("revision"))!=int
                or claims["revision"]<prior[4]):
                raise HTTPException(403,"COMPLIANCE_REVOKE_SCOPE_MISMATCH")
            if prior[1] is not None:raise HTTPException(409,"COMPLIANCE_ALREADY_REVOKED")
            c.execute("""UPDATE bnb_compliance_eligibility SET revoked_at=now(),revision=%s
                WHERE property_id=%s""",(claims["revision"],property_id))
    return {"revoked":True}


@app.post("/v1/bnb/travel/jurisdiction-policy")
def ingest_travel_jurisdiction_policy(payload:TravelBindingProof):
    claims=verify_authority(payload.proof,"BNB_JURISDICTION_AUTHORITY","bnb_jurisdiction_policy")
    jurisdiction=claims.get("jurisdiction_id")
    decision=claims.get("decision")
    revision=claims.get("revision")
    if not isinstance(jurisdiction,str) or not (1<=len(jurisdiction)<=100) or not jurisdiction.isascii() or not all(ch.isalnum() or ch in "-_" for ch in jurisdiction) or decision not in ("allowed","prohibited") or type(revision)!=int or revision<1:
        raise HTTPException(422,"INVALID_JURISDICTION_POLICY")
    with db() as c:
        with c.transaction():
            previous=c.execute("SELECT revision,proof_jti,issuer FROM bnb_travel_jurisdiction_policy WHERE jurisdiction_id=%s FOR UPDATE",(jurisdiction,)).fetchone()
            if previous and previous[2]!=claims["iss"]:raise HTTPException(403,"POLICY_ISSUER_MISMATCH")
            if previous and revision<=previous[0]:
                raise HTTPException(409,"STALE_POLICY_REVISION")
            c.execute("""INSERT INTO bnb_travel_jurisdiction_policy
              (jurisdiction_id,decision,issuer,proof_jti,effective_at,expires_at,revision)
              VALUES (%s,%s,%s,%s,to_timestamp(%s),to_timestamp(%s),%s)
              ON CONFLICT(jurisdiction_id) DO UPDATE SET decision=excluded.decision,
              issuer=excluded.issuer,proof_jti=excluded.proof_jti,
              effective_at=excluded.effective_at,expires_at=excluded.expires_at,
              revision=excluded.revision,revoked_at=NULL""",
              (jurisdiction,decision,claims["iss"],claims["jti"],claims["nbf"],claims["exp"],revision))
    return {"accepted":True,"revision":revision}

@app.get("/v1/bnb/internal/discovery/{consumer}/{property_id}")
def internal_discovery_sync(consumer:str,property_id:UUID,
                            x_discovery_proof:str|None=Header(None)):
    require_capability("discovery")
    """Pull-time revalidation: immutable revision or immediate retraction tombstone.

    Internal consumers must present a signed external issuer capability. No public
    browsing route or arbitrary key may trigger a provider publication.
    """
    if consumer not in ("search","travel"):
        raise HTTPException(404,"CONSUMER_NOT_FOUND")
    if not x_discovery_proof:raise HTTPException(401,"DISCOVERY_PROOF_REQUIRED")
    claims=verify_authority(x_discovery_proof,"BNB_DISCOVERY_CONSUMER","discovery-read")
    if claims.get("consumer")!=consumer or claims.get("property_id")!=str(property_id):
        raise HTTPException(403,"DISCOVERY_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            result=sync_discovery_projection(c,property_id)
    return {"version":"bnb-discovery-sync/v1",**result,"consumer":consumer,
            "nonbinding":True,"transaction_enabled":False}


@app.get("/v1/bnb/travel/discovery")
def travel_discovery(destination:str="",min_capacity:int=1,limit:int=20,offset:int=0,place_id:str=""):
    require_capability("discovery")
    """Public, nonbinding Travel discovery projection; no geolocation or legal authority inferred."""
    if len(destination)>100:
        raise HTTPException(422,"DESTINATION_TOO_LONG")
    if min_capacity<1 or min_capacity>1000 or limit<1 or limit>50 or offset<0 or offset>5000:
        raise HTTPException(422,"INVALID_SEARCH_WINDOW")
    if place_id:
        try:
            resolved=resolve_public_place(place_id)
        except ValueError:
            raise HTTPException(422,"INVALID_PLACE_ID")
        except TravelLocationUnavailable:
            raise HTTPException(503,"TRAVEL_LOCATION_UNAVAILABLE")
        # A place-specific request must never fall back to a region-wide search:
        # neighboring places in the same region have different property authority.
        if offset:
            raise HTTPException(422,"PLACE_PAGINATION_UNSUPPORTED")
        authorized=travel_authorized_listings(place_id,Response(),limit=limit)
        if destination and destination.casefold() not in resolved["region"].casefold():
            return {"version":"bnb-travel-discovery/v1","destination_place_id":place_id,
                    "nonbinding":True,"transaction_enabled":False,
                    "map_precision":"region_only","jurisdiction_authority":"independently_proved",
                    "listings":[]}
        listings=[{"id":entry["property_id"],"title":entry["title"],
                   "public_region":entry["public_region"],"capacity":entry["capacity"],
                   "nightly_minor":None,"currency":None,"map_marker":entry["map_marker"]}
                  for entry in authorized["listings"] if entry["capacity"]>=min_capacity]
    else:
        listings=guest_search(region=destination,min_capacity=min_capacity,limit=limit,offset=offset)
    return {
        "version":"bnb-travel-discovery/v1",
        "destination_place_id":place_id or None,
        "nonbinding":True,
        "transaction_enabled":False,
        "map_precision":"region_only",
        "jurisdiction_authority":("independently_proved" if place_id else "unverified"),
        "listings":[{
            "property_id":entry["id"],
            "title":entry["title"],
            "public_region":entry["public_region"],
            "capacity":entry["capacity"],
            "price_preview":{"nightly_minor":entry["nightly_minor"],"currency":entry["currency"],"binding":False},
            "map_marker":entry.get("map_marker"),
            "booking_handoff":{"method":"GET","path":"/v1/bnb/listings/"+entry["id"],"side_effects":False},
            "legal_compliance_verified":False,
        } for entry in listings],
    }


@app.post("/v1/bnb/travel/place-binding/revoke")
def revoke_travel_place_binding(payload:TravelBindingProof):
    claims=verify_authority(payload.proof,"BNB_LOCATION_AUTHORITY","bnb_property_place_revoke")
    try:
        property_id=UUID(claims["property_id"])
    except (KeyError,TypeError,ValueError):
        raise HTTPException(422,"INVALID_PROPERTY_ID")
    with db() as c:
        with c.transaction():
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(property_id,))
            row=c.execute("""SELECT place_id,issuer,revoked_at FROM bnb_travel_place_binding
                WHERE property_id=%s FOR UPDATE""",(property_id,)).fetchone()
            if not row:raise HTTPException(404,"BINDING_NOT_FOUND")
            if row[0]!=claims.get("place_id") or row[1]!=claims["iss"]:
                raise HTTPException(403,"BINDING_ISSUER_MISMATCH")
            c.execute("""UPDATE bnb_travel_place_binding SET revoked_at=now(),updated_at=now()
                WHERE property_id=%s AND revoked_at IS NULL""",(property_id,))
    return {"revoked":True}

@app.post("/v1/bnb/travel/jurisdiction-policy/revoke")
def revoke_travel_jurisdiction_policy(payload:TravelBindingProof):
    claims=verify_authority(payload.proof,"BNB_JURISDICTION_AUTHORITY","bnb_jurisdiction_policy_revoke")
    jurisdiction=claims.get("jurisdiction_id")
    if not isinstance(jurisdiction,str) or not (1<=len(jurisdiction)<=100):
        raise HTTPException(422,"INVALID_JURISDICTION_SCOPE")
    with db() as c:
        with c.transaction():
            row=c.execute("""SELECT issuer FROM bnb_travel_jurisdiction_policy
                WHERE jurisdiction_id=%s FOR UPDATE""",(jurisdiction,)).fetchone()
            if not row:raise HTTPException(404,"POLICY_NOT_FOUND")
            if row[0]!=claims["iss"]:raise HTTPException(403,"POLICY_ISSUER_MISMATCH")
            c.execute("""UPDATE bnb_travel_jurisdiction_policy SET revoked_at=now()
                WHERE jurisdiction_id=%s AND revoked_at IS NULL""",(jurisdiction,))
    return {"revoked":True}


@app.get("/v1/bnb/travel/authorized")
def travel_authorized_listings(place_id:str,response:Response,limit:int=20,x_discovery_nonce:str|None=Header(None)):
    require_capability("discovery")
    """Only current approved property/place bindings with active allowed policy."""
    response.headers["Cache-Control"]="no-store, private"
    response.headers["X-Content-Type-Options"]="nosniff"
    if limit<1 or limit>50:raise HTTPException(422,"INVALID_LIMIT")
    try:place=resolve_public_place(place_id)
    except ValueError:raise HTTPException(422,"INVALID_PLACE_ID")
    except TravelLocationUnavailable:raise HTTPException(503,"PUBLIC_PLACE_UNAVAILABLE")
    with db() as c:
        rows=c.execute("""SELECT p.id,p.title,p.public_region,p.capacity,b.marker_grid_lat,b.marker_grid_lon
            FROM bnb_property p
            JOIN bnb_travel_place_binding b ON b.property_id=p.id
            JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=b.jurisdiction_id
            JOIN bnb_compliance_eligibility e ON e.property_id=p.id AND e.jurisdiction_id=b.jurisdiction_id
            WHERE p.status='published' AND (bnb_current_legal_authority(p.id) OR (NOT """+("TRUE" if os.getenv("BNB_ENV")=="production" else "FALSE")+""" AND NOT EXISTS(SELECT 1 FROM bnb_property_controller_revision ca WHERE ca.property_id=p.id))) AND b.place_id=%s
            AND b.region=%s AND b.country=%s
            AND b.property_version=p.version AND b.revoked_at IS NULL
            AND b.proof_expires_at>now()
             AND (e.jurisdiction_policy_revision IS NULL OR (e.jurisdiction_policy_revision=j.revision AND e.jurisdiction_policy_jti=j.proof_jti AND e.location_proof_jti=b.proof_jti AND e.approved_place_id=b.place_id))
                AND j.decision='allowed' AND j.revoked_at IS NULL
            AND j.effective_at<=now() AND j.expires_at>now()
            AND e.decision='allowed' AND e.revoked_at IS NULL
            AND e.property_version=p.version
            AND e.effective_at<=now() AND e.expires_at>now()
            ORDER BY p.id LIMIT %s""",
            (place_id,place["region"],place["country"],limit)).fetchall()
    payload={"version":"bnb-travel-authorized/v1","nonbinding":True,
            "transaction_enabled":False,"place_id":place_id,
            "map_precision":"region_only","listings":[
                {"property_id":str(row[0]),"title":row[1],
                 "public_region":row[2],"capacity":row[3],
                 "map_marker":({"latitude":row[4]+0.5,"longitude":row[5]+0.5,"precision":"coarse_1_degree_grid"} if row[4] is not None and row[5] is not None else None),
                 "booking_handoff":{"method":"GET","path":"/v1/bnb/listings/"+str(row[0]),"side_effects":False}}
                for row in rows]}
    if x_discovery_nonce is not None:
        from discovery_provenance import signed_response
        import discovery_sync
        with db() as c:
            verified=[]
            for item in payload["listings"]:
                current=discovery_sync.synchronize(c,item["property_id"])
                record=current["payload"]
                if record["visible"] and record["place_id"]==place_id:
                    verified.append({"property_id":record["property_id"],"title":record["title"],
                        "public_region":record["public_region"],"capacity":record["capacity"],
                        "map_marker":record["map_marker"],"publication_revision":current["revision"],
                        "booking_handoff":{"method":"GET","path":"/v1/bnb/listings/"+record["property_id"],"side_effects":False}})
            payload["listings"]=verified
            return signed_response(payload,x_discovery_nonce,"travel:"+place_id+":"+str(limit))
    return payload


@app.get("/v1/bnb/discovery/verified/{consumer}/{property_id}")
def verified_discovery_property(consumer:str,property_id:UUID,x_discovery_nonce:str=Header(...)):
    require_capability("discovery")
    if consumer not in ("search","location","travel"):
        raise HTTPException(404,"CONSUMER_NOT_FOUND")
    from discovery_provenance import signed_response
    import discovery_sync
    with db() as c:
        result=discovery_sync.synchronize(c,property_id)
        payload={"version":"bnb-discovery-verified/v1","consumer":consumer,
            "revision":result["revision"],"property":result["payload"],
            "nonbinding":True,"transaction_enabled":False,
            "onchain_verified_by_bnb":False}
        response=signed_response(payload,x_discovery_nonce,consumer+":"+str(property_id))
    return response

@app.get("/v1/bnb/discovery/handoff/{property_id}")
def discovery_handoff(property_id:UUID,response:Response):
    response.headers["Cache-Control"]="no-store"
    current=guest_listing_detail(property_id)
    return {"property":current,"nonbinding":True,"transaction_enabled":False,
            "availability_recheck_required":True,"quote_required":True}

@app.get("/v1/bnb/reputation/public/{property_id}")
def public_verified_stay_reputation(property_id:UUID,response:Response):
    require_capability("discovery")
    """420Reputation consumer-safe facts only. No scoring or authoritative profile mutation."""
    response.headers["Cache-Control"]="no-store"
    with db() as c:
        prop=c.execute("""SELECT p.status FROM bnb_property p
            JOIN bnb_compliance_eligibility e ON e.property_id=p.id
            JOIN bnb_travel_place_binding b ON b.property_id=p.id AND b.jurisdiction_id=e.jurisdiction_id
            JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=e.jurisdiction_id
            WHERE p.id=%s AND p.status='published' AND (bnb_current_legal_authority(p.id) OR (NOT """+("TRUE" if os.getenv("BNB_ENV")=="production" else "FALSE")+""" AND NOT EXISTS(SELECT 1 FROM bnb_property_controller_revision ca WHERE ca.property_id=p.id)))
            AND e.decision='allowed' AND e.revoked_at IS NULL AND e.property_version=p.version
            AND e.effective_at<=now() AND e.expires_at>now()
            AND b.revoked_at IS NULL AND b.property_version=p.version AND b.proof_expires_at>now()
             AND (e.jurisdiction_policy_revision IS NULL OR (e.jurisdiction_policy_revision=j.revision AND e.jurisdiction_policy_jti=j.proof_jti AND e.location_proof_jti=b.proof_jti AND e.approved_place_id=b.place_id))
                AND j.decision='allowed' AND j.revoked_at IS NULL
            AND j.effective_at<=now() AND j.expires_at>now()""",(property_id,)).fetchone()
        if not prop:raise HTTPException(404,"NOT_FOUND")
        rows=c.execute("""SELECT r.id,r.rating,r.created_at FROM bnb_guest_review r
            JOIN bnb_reservation v ON v.id=r.reservation_id
            JOIN bnb_hold h ON h.id=v.hold_id
            WHERE r.property_id=%s AND r.status='approved'
            AND v.status='confirmed' AND upper(h.period)<=now()
            ORDER BY r.created_at,r.id LIMIT 1000""",(property_id,)).fetchall()
    return {"version":"bnb-verified-stay-reputation/v1","property_id":str(property_id),
            "score_authority":"420Reputation","verified_stay_only":True,
            "financial_authority":False,
            "reviews":[{"review_id":str(row[0]),"rating":row[1],
                        "created_at":row[2].isoformat()} for row in rows]}


@app.get("/v1/bnb/listings/{property_id}")
def guest_listing_detail(property_id:UUID):
    require_capability("discovery")
    with db() as c:
        row=c.execute("""SELECT id,title,public_region,capacity,nightly_minor,currency
            FROM bnb_property p WHERE p.id=%s AND p.status='published' AND (bnb_current_legal_authority(p.id) OR (NOT """+("TRUE" if os.getenv("BNB_ENV")=="production" else "FALSE")+""" AND NOT EXISTS(SELECT 1 FROM bnb_property_controller_revision ca WHERE ca.property_id=p.id))) AND EXISTS (SELECT 1 FROM bnb_compliance_eligibility e
                JOIN bnb_travel_place_binding b ON b.property_id=e.property_id
                    AND b.jurisdiction_id=e.jurisdiction_id
                JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=e.jurisdiction_id
                WHERE e.property_id=p.id AND e.decision='allowed' AND e.revoked_at IS NULL
                AND e.property_version=p.version AND e.effective_at<=now()
                AND e.expires_at>now() AND b.revoked_at IS NULL
                AND b.property_version=p.version AND b.proof_expires_at>now()
                 AND (e.jurisdiction_policy_revision IS NULL OR (e.jurisdiction_policy_revision=j.revision AND e.jurisdiction_policy_jti=j.proof_jti AND e.location_proof_jti=b.proof_jti AND e.approved_place_id=b.place_id))
                AND j.decision='allowed' AND j.revoked_at IS NULL
                AND j.effective_at<=now() AND j.expires_at>now())""",(property_id,)).fetchone()
        if not row:raise HTTPException(404,"NOT_FOUND")
        reviews=c.execute("""SELECT r.rating,r.body,r.created_at,r.id,
                h.body FROM bnb_guest_review r
            JOIN bnb_reservation v ON v.id=r.reservation_id
            JOIN bnb_hold hold ON hold.id=v.hold_id
            LEFT JOIN bnb_review_host_response h ON h.review_id=r.id AND h.status='approved'
            WHERE r.property_id=%s AND r.status='approved'
            AND v.status='confirmed' AND upper(hold.period)<=now()
            ORDER BY r.created_at DESC LIMIT 20""",(property_id,)).fetchall()
    return {"id":str(row[0]),"title":row[1],"public_region":row[2],"capacity":row[3],
            "nightly_minor":row[4],"currency":row[5],
            "reviews":[{"rating":r[0],"body":r[1],"review_id":str(r[3]),"host_response":r[4]} for r in reviews]}


@app.get("/v1/bnb/account/saved-stays")
def guest_saved_stays(authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        rows=c.execute("""SELECT p.id,p.title,p.public_region FROM bnb_guest_saved_stay s
            JOIN bnb_property p ON p.id=s.property_id
            WHERE s.guest_subject=%s AND p.status='published' AND (bnb_current_legal_authority(p.id) OR (NOT """+("TRUE" if os.getenv("BNB_ENV")=="production" else "FALSE")+""" AND NOT EXISTS(SELECT 1 FROM bnb_property_controller_revision ca WHERE ca.property_id=p.id)))
            ORDER BY s.created_at DESC LIMIT 100""",(actor,)).fetchall()
    return [{"id":str(x[0]),"title":x[1],"public_region":x[2]} for x in rows]


@app.put("/v1/bnb/account/saved-stays/{property_id}")
def save_guest_stay(property_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            found=c.execute("""SELECT 1 FROM bnb_property WHERE id=%s AND status='published'""",
                            (property_id,)).fetchone()
            if not found:raise HTTPException(404,"NOT_FOUND")
            property_authority.require_current(c,property_id)
            c.execute("""INSERT INTO bnb_guest_saved_stay(guest_subject,property_id)
                VALUES (%s,%s) ON CONFLICT DO NOTHING""",(actor,property_id))
    return {"saved":True,"property_id":str(property_id)}


@app.delete("/v1/bnb/account/saved-stays/{property_id}")
def unsave_guest_stay(property_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        c.execute("DELETE FROM bnb_guest_saved_stay WHERE guest_subject=%s AND property_id=%s",
                  (actor,property_id))
    return {"saved":False,"property_id":str(property_id)}


@app.get("/v1/bnb/account/reservations")
def guest_reservation_dashboard(authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        rows=c.execute("""SELECT r.id,r.status,r.booking_request_id,p.title,p.public_region,
            lower(h.period),upper(h.period) FROM bnb_reservation r
            JOIN bnb_property p ON p.id=r.property_id
            JOIN bnb_hold h ON h.id=r.hold_id
            WHERE r.guest_subject=%s ORDER BY r.id DESC LIMIT 100""",(actor,)).fetchall()
        notices=c.execute("""SELECT b.id,CASE
                WHEN b.event_type='bnb.pay.failure_requires_reconciliation' THEN 'confirmation_withdrawn'
                WHEN b.event_type='bnb.pay.recovery_required' THEN 'payment_recovery_required'
                WHEN b.event_type='bnb.pay.finalized' THEN 'payment_finality_recorded'
                ELSE 'payment_case_reconciled' END,b.created_at,r.id
                FROM bnb_outbox b JOIN bnb_reservation r ON b.payload->>'reservation_id'=r.id::text
                WHERE b.event_type IN ('bnb.pay.failure_requires_reconciliation','bnb.pay.recovery_required',
                    'bnb.pay.finalized','bnb.pay.case_reconciled') AND r.guest_subject=%s
                ORDER BY b.created_at DESC,b.id DESC LIMIT 500""",(actor,)).fetchall()
    recovery_notices={}
    for notice in notices:
        recovery_notices.setdefault(notice[3],[]).append({"id":str(notice[0]),"type":notice[1],
            "created_at":notice[2].isoformat(),"delivery_status":"in_app_only"})
    return [{"id":str(x[0]),"state":x[1],"request_id":str(x[2]),
            "title":x[3],"public_region":x[4],"checkin":x[5].isoformat(),
            "checkout":x[6].isoformat(),"confirmed":x[1]=="confirmed",
            "recovery_notices":recovery_notices.get(x[0],[])} for x in rows]


def require_legacy_message_transport():
    # Historical regression fixtures opt in explicitly. Unset and unknown environments fail closed.
    if os.getenv("BNB_ENV")!="test":
        raise HTTPException(503,"CANONICAL_MESSENGER_REQUIRED")

def message_thread_scope(c,request_id,actor):
    """Current request participant or independent valid handle_requests grant."""
    property_ref=c.execute("SELECT property_id FROM bnb_booking_request WHERE id=%s",(request_id,)).fetchone()
    if not property_ref:raise HTTPException(404,"NOT_FOUND")
    c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(property_ref[0],)).fetchone()
    ref=c.execute("""SELECT r.property_id,r.guest_subject,r.host_subject,r.state,p.host_subject,p.status
       FROM bnb_booking_request r JOIN bnb_property p ON p.id=r.property_id
       WHERE r.id=%s FOR UPDATE OF r""",(request_id,)).fetchone()
    if not ref:raise HTTPException(404,"NOT_FOUND")
    account=c.execute("SELECT state FROM bnb_account WHERE subject=%s",(actor,)).fetchone()
    if not account or account[0]!="active":raise HTTPException(404,"NOT_FOUND")
    owner=actor==ref[2]==ref[4] and ref[5]=="published"
    if actor!=ref[1] and not owner:
        if ref[5]!="published":raise HTTPException(404,"NOT_FOUND")
        host_scope(c,ref[0],actor,"handle_requests")
    if ref[3] in ("declined","withdrawn","expired","cancelled"):
        raise HTTPException(409,"THREAD_CLOSED")
    return ref


@app.get("/v1/bnb/booking-requests/{request_id}/messenger/authorization")
def canonical_messenger_authorization(request_id:UUID,authorization:str|None=Header(None)):
    """Participant-scoped context only; never a Messenger capability or delivery receipt."""
    proof=session_proof(authorization)
    actor=proof["subject"]
    with db() as c:
        fence_session(c,proof)
        ref=message_thread_scope(c,request_id,actor)
        # Delegated property management does not confer access to private peer messages.
        if actor not in (ref[1],ref[2]) or ref[2]!=ref[4] or ref[5]!="published":
            raise HTTPException(404,"NOT_FOUND")
        import property_authority
        property_authority.require_current(c,ref[0])
        peer=ref[2] if actor==ref[1] else ref[1]
        if peer==actor or not c.execute("SELECT 1 FROM bnb_account WHERE subject=%s AND state='active'",(peer,)).fetchone():
            raise HTTPException(404,"NOT_FOUND")
    import communication_binding
    transport=communication_binding.binding("messenger")
    return {"schema":"bnb-messenger-context/v1","client_origin":transport["origin"],"context_id":str(request_id),
            "device_proof_key":transport.get("device_proof_key"),"manifest_sha256":transport["manifest_sha256"],"chain_id":transport["chain_id"],"actor_subject":actor,"peer_subject":peer,"transport_authority":"420Messenger",
            "wallet_authorization_required":True,"delivery_confirmed":False}



class CanonicalCommunicationInput(BaseModel):
    operation:str=Field(max_length=24)
    payload:dict
    wallet_proof:str=Field(min_length=32,max_length=8192)

@app.post("/v1/bnb/booking-requests/{request_id}/messenger/operation")
def canonical_messenger_operation(request_id:UUID,payload:CanonicalCommunicationInput,
                                  authorization:str|None=Header(None)):
    proof=session_proof(authorization)
    actor=proof["subject"]
    with db() as c:
        fence_session(c,proof)
        ref=message_thread_scope(c,request_id,actor)
        if actor not in (ref[1],ref[2]) or ref[2]!=ref[4] or ref[5]!="published":
            raise HTTPException(404,"NOT_FOUND")
        property_authority.require_current(c,ref[0])
        peer=ref[2] if actor==ref[1] else ref[1]
        if peer==actor or not c.execute("SELECT 1 FROM bnb_account WHERE subject=%s AND state='active'",(peer,)).fetchone():
            raise HTTPException(404,"NOT_FOUND")
        from communication_transport import messenger
        return messenger(payload.operation,{"context_id":str(request_id),"actor":actor,"peer":peer},
                         payload.payload,payload.wallet_proof)

@app.get("/v1/bnb/booking-requests/{request_id}/messages")
def guest_messages(request_id:UUID,authorization:str|None=Header(None)):
    require_legacy_message_transport()
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        message_thread_scope(c,request_id,actor)
        data=c.execute("""SELECT id,sender_subject,body,created_at FROM bnb_guest_message
            WHERE booking_request_id=%s AND moderation_status='visible' ORDER BY created_at,id LIMIT 100""",(request_id,)).fetchall()
    return [{"id":str(x[0]),"sender":("you" if x[1]==actor else "other"),
             "body":x[2],"created_at":x[3].isoformat()} for x in data]


@app.post("/v1/bnb/booking-requests/{request_id}/messages",status_code=201)
def send_guest_message(request_id:UUID,payload:GuestMessageInput,
                       authorization:str|None=Header(None)):
    require_legacy_message_transport()
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    if not payload.body.strip():raise HTTPException(422,"EMPTY_MESSAGE")
    if any(ord(ch)<32 and ch not in "\\n\\t" for ch in payload.body):raise HTTPException(422,"MESSAGE_CONTROL_CHARACTER")
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            account=c.execute("SELECT state FROM bnb_account WHERE subject=%s FOR UPDATE",(actor,)).fetchone()
            if not account or account[0]!="active":raise HTTPException(401,"ACCOUNT_REVOKED")
            message_thread_scope(c,request_id,actor)
            prior=c.execute("""SELECT id,body FROM bnb_guest_message
                WHERE booking_request_id=%s AND sender_subject=%s AND client_nonce=%s""",
                (request_id,actor,payload.nonce)).fetchone()
            if prior:
                if prior[1]!=payload.body:raise HTTPException(409,"MESSAGE_REPLAY_CONFLICT")
                return {"id":str(prior[0]),"replayed":True}
            recent=c.execute("""SELECT count(*) FROM bnb_guest_message
                WHERE sender_subject=%s AND created_at>now()-interval '1 hour'""",
                (actor,)).fetchone()[0]
            if recent>=30:raise HTTPException(429,"MESSAGE_RATE_LIMIT")
            mid=uuid4()
            c.execute("""INSERT INTO bnb_guest_message
                (id,booking_request_id,sender_subject,body,client_nonce)
                VALUES (%s,%s,%s,%s,%s)""",(mid,request_id,actor,payload.body,payload.nonce))
            import notification_delivery
            notification_delivery.enqueue_message(c,request_id,mid,actor)
            c.execute("""INSERT INTO bnb_outbox(id,event_type,payload)
                VALUES (%s,'bnb.message.created',%s::jsonb)""",
                (uuid4(),json.dumps({"request_id":str(request_id),"message_id":str(mid)})))
    return {"id":str(mid),"replayed":False}



@app.get("/v1/bnb/booking-requests/{request_id}/messages/delivery")
def message_delivery(request_id:UUID,device_id:str,limit:int=50,
                     authorization:str|None=Header(None)):
    """Authenticated, read-only multi-device recovery without public delivery."""
    require_legacy_message_transport()
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    if not 8<=len(device_id)<=128 or limit<1 or limit>100:
        raise HTTPException(422,"DELIVERY_WINDOW_INVALID")
    with db() as c:
        fence_session(c,_session_proof)
        message_thread_scope(c,request_id,actor)
        import notification_delivery
        notification_delivery.active_device(c,actor,device_id)
        last=c.execute("""SELECT last_message_id FROM bnb_message_delivery_cursor
           WHERE request_id=%s AND subject=%s AND device_id=%s""",
           (request_id,actor,device_id)).fetchone()
        data=c.execute("""SELECT id,sender_subject,body,created_at FROM bnb_guest_message
           WHERE booking_request_id=%s AND moderation_status='visible'
           AND (%s::uuid IS NULL OR (created_at,id)>(
               SELECT created_at,id FROM bnb_guest_message WHERE id=%s::uuid))
           ORDER BY created_at,id LIMIT %s""",
           (request_id,last[0] if last else None,last[0] if last else None,limit)).fetchall()
    return {"messages":[{"id":str(x[0]),"sender":"you" if x[1]==actor else "other",
                           "body":x[2],"created_at":x[3].isoformat()} for x in data],
            "nonbinding":True}


class MessageDeliveryAck(BaseModel):
    device_id:str=Field(min_length=8,max_length=128)
    message_id:UUID


@app.post("/v1/bnb/booking-requests/{request_id}/messages/delivery/ack")
def acknowledge_message_delivery(request_id:UUID,payload:MessageDeliveryAck,
                                 authorization:str|None=Header(None)):
    require_legacy_message_transport()
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            message_thread_scope(c,request_id,actor)
            import notification_delivery
            notification_delivery.active_device(c,actor,payload.device_id,lock=True)
            target=c.execute("""SELECT created_at,id FROM bnb_guest_message
             WHERE id=%s AND booking_request_id=%s AND moderation_status='visible'""",
             (payload.message_id,request_id)).fetchone()
            if not target:raise HTTPException(404,"MESSAGE_NOT_FOUND")
            prior=c.execute("""SELECT last_message_id FROM bnb_message_delivery_cursor
             WHERE request_id=%s AND subject=%s AND device_id=%s FOR UPDATE""",
             (request_id,actor,payload.device_id)).fetchone()
            if prior and prior[0]:
                older=c.execute("SELECT created_at,id FROM bnb_guest_message WHERE id=%s",(prior[0],)).fetchone()
                if older and target<older:raise HTTPException(409,"CURSOR_REWIND")
            c.execute("""INSERT INTO bnb_message_delivery_cursor(request_id,subject,device_id,last_message_id)
              VALUES(%s,%s,%s,%s) ON CONFLICT(request_id,subject,device_id)
              DO UPDATE SET last_message_id=EXCLUDED.last_message_id,updated_at=now()""",
              (request_id,actor,payload.device_id,payload.message_id))
    return {"acknowledged":True,"message_id":str(payload.message_id)}

@app.post("/v1/bnb/reservations/{reservation_id}/guest-review",status_code=201)
def submit_guest_review(reservation_id:UUID,payload:GuestReviewInput,
                        authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            ref=c.execute("""SELECT r.property_id,r.guest_subject,r.status,upper(h.period),
                    i.state,i.pay_payment_id,i.receipt_hash
                FROM bnb_reservation r JOIN bnb_hold h ON h.id=r.hold_id
                LEFT JOIN bnb_pay_intent i ON i.reservation_id=r.id
                WHERE r.id=%s FOR UPDATE OF r""",(reservation_id,)).fetchone()
            if not ref or ref[1]!=actor:raise HTTPException(404,"NOT_FOUND")
            if (ref[2]!="confirmed" or ref[3]>datetime.now(timezone.utc)
                or ref[4]!="finalized" or not ref[5] or not ref[6]):
                raise HTTPException(409,"STAY_NOT_COMPLETED")
            if c.execute("SELECT 1 FROM bnb_guest_review WHERE reservation_id=%s",
                         (reservation_id,)).fetchone():
                raise HTTPException(409,"REVIEW_ALREADY_SUBMITTED")
            review_id=uuid4()
            c.execute("""INSERT INTO bnb_guest_review
                (id,reservation_id,property_id,guest_subject,rating,body)
                VALUES (%s,%s,%s,%s,%s,%s)""",
                (review_id,reservation_id,ref[0],actor,payload.rating,payload.body))
    return {"id":str(review_id),"state":"pending_moderation","published":False}


@app.get("/v1/bnb/internal/reputation/verified-reviews/{property_id}")
def reputation_verified_review_feed(property_id:UUID,
    x_reputation_proof:str|None=Header(None)):
    """Service-to-service consumer proof; 420Reputation owns final score authority."""
    if not x_reputation_proof:raise HTTPException(401,"REPUTATION_PROOF_REQUIRED")
    proof=verify_authority(x_reputation_proof,"BNB_REPUTATION","verified-review-read")
    if proof.get("property_id")!=str(property_id):
        raise HTTPException(403,"REPUTATION_PROPERTY_SCOPE_MISMATCH")
    with db() as c:
        rows=c.execute("""SELECT r.id,r.rating,r.status,r.created_at
            FROM bnb_guest_review r
            JOIN bnb_reservation v ON v.id=r.reservation_id
            JOIN bnb_hold h ON h.id=v.hold_id
            WHERE r.property_id=%s AND v.status='confirmed'
              AND upper(h.period)<=now()
            ORDER BY r.id LIMIT 1000""",(property_id,)).fetchall()
    return {"version":"bnb-reputation-verified-stays/v1","property_id":str(property_id),
            "reputation_score_authority":"420Reputation",
            "reviews":[{"id":str(r[0]),"rating":r[1] if r[2]=="approved" else None,
                        "state":r[2],"created_at":r[3].isoformat()} for r in rows]}

@app.get("/v1/bnb/internal/reputation/stays/{reservation_id}")
def canonical_stay_evidence(reservation_id:UUID,x_reputation_proof:str|None=Header(None)):
    """Private, independently authorized evidence for canonical STAY verification."""
    if not x_reputation_proof:raise HTTPException(401,"REPUTATION_PROOF_REQUIRED")
    proof=verify_authority(x_reputation_proof,"BNB_REPUTATION","stay-evidence-read")
    if proof.get("reservation_id")!=str(reservation_id):
        raise HTTPException(403,"REPUTATION_STAY_SCOPE_MISMATCH")
    with db() as c:
        row=c.execute("""SELECT r.property_id,r.guest_subject,upper(h.period),
            r.status,i.state,i.pay_payment_id,i.receipt_hash,p.host_subject
            FROM bnb_reservation r JOIN bnb_hold h ON h.id=r.hold_id
            JOIN bnb_property p ON p.id=r.property_id
            JOIN bnb_pay_intent i ON i.reservation_id=r.id
            WHERE r.id=%s""",(reservation_id,)).fetchone()
    if not row:raise HTTPException(404,"NOT_FOUND")
    if proof.get("property_id")!=str(row[0]) or proof.get("reviewer_id")!=row[1]:
        raise HTTPException(403,"REPUTATION_STAY_SCOPE_MISMATCH")
    if (row[3]!="confirmed" or row[4]!="finalized" or not row[5] or not row[6]
        or row[2]>datetime.now(timezone.utc) or row[1]==row[7]):
        raise HTTPException(409,"STAY_NOT_COMPLETED")
    return {"Kind":"STAY","EvidenceRef":str(reservation_id),"IssuerID":"420BnB",
            "Reviewer":row[1],"ReviewerType":"PROFILE","Subject":str(row[0]),
            "SubjectType":"PROPERTY","OccurredAtUnix":int(row[2].timestamp()),"Final":True}


@app.get("/v1/bnb/internal/reputation/reviews/{review_id}")
def canonical_review_snapshot(review_id:UUID,x_reputation_proof:str|None=Header(None)):
    if not x_reputation_proof:raise HTTPException(401,"REPUTATION_PROOF_REQUIRED")
    proof=verify_authority(x_reputation_proof,"BNB_REPUTATION","review-snapshot-read")
    if proof.get("review_id")!=str(review_id):
        raise HTTPException(403,"REPUTATION_REVIEW_SCOPE_MISMATCH")
    with db() as c:
        row=c.execute("""SELECT g.property_id,g.reservation_id,g.guest_subject,
            g.rating,g.status,v.status,i.state,i.pay_payment_id,i.receipt_hash,
            upper(h.period),p.host_subject
            FROM bnb_guest_review g JOIN bnb_reservation v ON v.id=g.reservation_id
            JOIN bnb_property p ON p.id=g.property_id JOIN bnb_hold h ON h.id=v.hold_id
            LEFT JOIN bnb_pay_intent i ON i.reservation_id=v.id WHERE g.id=%s""",
            (review_id,)).fetchone()
    if not row:raise HTTPException(404,"NOT_FOUND")
    if proof.get("property_id")!=str(row[0]):
        raise HTTPException(403,"REPUTATION_PROPERTY_SCOPE_MISMATCH")
    eligible=(row[5]=="confirmed" and row[6]=="finalized" and bool(row[7])
              and bool(row[8]) and row[9]<=datetime.now(timezone.utc) and row[2]!=row[10])
    state=row[4] if eligible else "withdrawn"
    return {"id":str(review_id),"property_id":str(row[0]),"reservation_id":str(row[1]),
            "reviewer_id":row[2],"state":state,"rating":row[3] if state=="approved" else None}


class ReputationExportReceipt(BaseModel):
    review_id:UUID
    revision:int=Field(ge=1,strict=True)
    external_reference:str=Field(min_length=8,max_length=256)

@app.post("/v1/bnb/internal/reputation/export-receipt")
def acknowledge_reputation_export(payload:ReputationExportReceipt,
                                  x_reputation_proof:str|None=Header(None)):
    if not x_reputation_proof:raise HTTPException(401,"REPUTATION_PROOF_REQUIRED")
    proof=verify_authority(x_reputation_proof,"BNB_REPUTATION","review-export-receipt")
    if proof.get("review_id")!=str(payload.review_id) or proof.get("revision")!=payload.revision or proof.get("external_reference")!=payload.external_reference:
        raise HTTPException(403,"REPUTATION_RECEIPT_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            review=c.execute("SELECT property_id FROM bnb_guest_review WHERE id=%s",
                             (payload.review_id,)).fetchone()
            if not review:raise HTTPException(404,"NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(review[0],))
            prior=c.execute("SELECT last_revision,external_reference FROM bnb_reputation_export WHERE review_id=%s FOR UPDATE",
                            (payload.review_id,)).fetchone()
            if (prior and prior[0]==payload.revision and prior[1]==payload.external_reference
                and payload.external_reference=="bnb:"+str(payload.review_id)
                and proof.get("canonical_receipt_recovery") is True):
                return {"accepted":True,"revision":payload.revision,"final_score_authority":"420Reputation"}
            if prior and prior[0]>=payload.revision:raise HTTPException(409,"REPUTATION_RECEIPT_STALE")
            c.execute("""INSERT INTO bnb_reputation_export(review_id,last_revision,exported_at,external_reference)
                VALUES (%s,%s,now(),%s) ON CONFLICT(review_id) DO UPDATE
                SET last_revision=excluded.last_revision,exported_at=excluded.exported_at,
                external_reference=excluded.external_reference""",
                (payload.review_id,payload.revision,payload.external_reference))
    return {"accepted":True,"revision":payload.revision,"final_score_authority":"420Reputation"}


class HostReviewResponseInput(BaseModel):
    body: str=Field(min_length=1,max_length=2000)

@app.post("/v1/bnb/reviews/{review_id}/host-response",status_code=201)
def respond_to_guest_review(review_id:UUID,payload:HostReviewResponseInput,
                          authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    if not payload.body.strip():raise HTTPException(422,"EMPTY_RESPONSE")
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            review=c.execute("SELECT property_id,status FROM bnb_guest_review WHERE id=%s",
                             (review_id,)).fetchone()
            if not review or review[1]!="approved":raise HTTPException(404,"NOT_FOUND")
            prop=c.execute("SELECT host_subject,status FROM bnb_property WHERE id=%s FOR UPDATE",
                           (review[0],)).fetchone()
            if not prop or prop[0]!=actor or prop[1]!="published":
                raise HTTPException(404,"NOT_FOUND")
            if c.execute("SELECT 1 FROM bnb_review_host_response WHERE review_id=%s",
                         (review_id,)).fetchone():
                raise HTTPException(409,"RESPONSE_ALREADY_SUBMITTED")
            c.execute("""INSERT INTO bnb_review_host_response
                (review_id,property_id,host_subject,body) VALUES (%s,%s,%s,%s)""",
                (review_id,review[0],actor,payload.body))
    return {"review_id":str(review_id),"status":"pending_moderation","published":False}


class AbuseReportInput(BaseModel):
    target_type: str=Field(pattern="^(review|message|host_response)$")
    target_id:UUID
    reason:str=Field(pattern="^(harassment|spam|fraud|privacy|other)$")
    detail:str=Field(default="",max_length=1000)

@app.post("/v1/bnb/abuse-reports",status_code=201)
def submit_abuse_report(payload:AbuseReportInput,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            c.execute("SELECT subject FROM bnb_account WHERE subject=%s FOR UPDATE",(actor,))
            if payload.target_type=="review":
                target=c.execute("""SELECT r.property_id,r.guest_subject,p.host_subject
                    FROM bnb_guest_review r JOIN bnb_property p ON p.id=r.property_id
                    WHERE r.id=%s AND r.status='approved'""",(payload.target_id,)).fetchone()
            elif payload.target_type=="host_response":
                target=c.execute("""SELECT r.property_id,r.guest_subject,p.host_subject
                    FROM bnb_review_host_response h JOIN bnb_guest_review r ON r.id=h.review_id
                    JOIN bnb_property p ON p.id=r.property_id
                    WHERE h.review_id=%s AND h.status='approved'""",(payload.target_id,)).fetchone()
            else:
                target=c.execute("""SELECT br.property_id,br.guest_subject,br.host_subject
                    FROM bnb_guest_message m JOIN bnb_booking_request br ON br.id=m.booking_request_id
                    WHERE m.id=%s""",(payload.target_id,)).fetchone()
            if not target or actor not in (target[1],target[2]):
                raise HTTPException(404,"NOT_FOUND")
            prior=c.execute("""SELECT id,reason,detail FROM bnb_abuse_report WHERE reporter_subject=%s
                AND target_type=%s AND target_id=%s""",
                (actor,payload.target_type,payload.target_id)).fetchone()
            if prior:
                if prior[1]!=payload.reason or prior[2]!=payload.detail:
                    raise HTTPException(409,"ABUSE_REPORT_REPLAY_CONFLICT")
                return {"id":str(prior[0]),"state":"pending_or_reviewed","replayed":True}
            recent=c.execute("""SELECT count(*) FROM bnb_abuse_report
                WHERE reporter_subject=%s AND created_at>now()-interval '24 hours'""",
                (actor,)).fetchone()[0]
            if recent>=20:raise HTTPException(429,"REPORT_RATE_LIMIT")
            report_id=uuid4()
            c.execute("""INSERT INTO bnb_abuse_report
                (id,reporter_subject,property_id,target_type,target_id,reason,detail)
                VALUES (%s,%s,%s,%s,%s,%s,%s)""",
                (report_id,actor,target[0],payload.target_type,payload.target_id,payload.reason,payload.detail))
    return {"id":str(report_id),"state":"pending","replayed":False}


class AbuseReportDecision(BaseModel):
    decision:str=Field(pattern="^(accepted|dismissed)$")

@app.post("/v1/bnb/internal/abuse-reports/{report_id}/decision")
def moderate_abuse_report(report_id:UUID,payload:AbuseReportDecision,
                          x_guest_review_proof:str|None=Header(None)):
    if not x_guest_review_proof:raise HTTPException(401,"ABUSE_AUTHORITY_REQUIRED")
    proof=verify_authority(x_guest_review_proof,"BNB_GUEST_REVIEW","abuse-report")
    if proof.get("report_id")!=str(report_id) or proof.get("decision")!=payload.decision:
        raise HTTPException(403,"ABUSE_DECISION_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            report=c.execute("""SELECT ar.property_id,ar.status,ar.reporter_subject,
                p.host_subject FROM bnb_abuse_report ar JOIN bnb_property p
                  ON p.id=ar.property_id WHERE ar.id=%s""",(report_id,)).fetchone()
            if report and proof.get("sub") in (report[2],report[3]):
                raise HTTPException(403,"INDEPENDENT_CASE_REVIEWER_REQUIRED")
            if not report:raise HTTPException(404,"NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(report[0],))
            status=c.execute("SELECT status FROM bnb_abuse_report WHERE id=%s FOR UPDATE",
                             (report_id,)).fetchone()[0]
            if status!="pending":raise HTTPException(409,"ABUSE_DECISION_ALREADY_FINAL")
            if c.execute("SELECT 1 FROM bnb_review_moderation_nonce WHERE issuer=%s AND jti=%s",
                         (proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"ABUSE_DECISION_REPLAY")
            c.execute("""INSERT INTO bnb_review_moderation_nonce
                (issuer,jti,target_type,target_id,decision)
                VALUES (%s,%s,'abuse_report',%s,%s)""",
                (proof["iss"],proof["jti"],report_id,payload.decision))
            if payload.decision=="accepted":
                target=c.execute("SELECT target_type,target_id FROM bnb_abuse_report WHERE id=%s",
                                 (report_id,)).fetchone()
                if target[0]=="message":
                    c.execute("UPDATE bnb_guest_message SET moderation_status='quarantined' WHERE id=%s",
                              (target[1],))
                elif target[0]=="review":
                    c.execute("UPDATE bnb_guest_review SET status='withdrawn' WHERE id=%s AND status='approved'",
                              (target[1],))
                elif target[0]=="host_response":
                    c.execute("UPDATE bnb_review_host_response SET status='withdrawn' WHERE review_id=%s AND status='approved'",
                              (target[1],))
            c.execute("UPDATE bnb_abuse_report SET status=%s,decided_by=%s WHERE id=%s",
                      (payload.decision,proof["sub"],report_id))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,%s,%s)""",
                (uuid4(),proof["sub"],"bnb.abuse_report."+payload.decision,report[0]))
    return {"report_id":str(report_id),"state":payload.decision}



class ModerationAppealInput(BaseModel):
    grounds:str=Field(min_length=10,max_length=1000)

@app.post("/v1/bnb/abuse-reports/{report_id}/appeals",status_code=201)
def file_moderation_appeal(report_id:UUID,payload:ModerationAppealInput,
                           authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            report=c.execute("""SELECT reporter_subject,property_id,target_type,target_id,status
                FROM bnb_abuse_report WHERE id=%s FOR UPDATE""",(report_id,)).fetchone()
            if not report or actor!=report[0]:raise HTTPException(404,"NOT_FOUND")
            if report[4] not in ("accepted","dismissed"):
                raise HTTPException(409,"ABUSE_DECISION_NOT_FINAL")
            previous=c.execute("""SELECT id,grounds FROM bnb_moderation_appeal
                WHERE report_id=%s AND appellant_subject=%s""",(report_id,actor)).fetchone()
            if previous:
                if previous[1]!=payload.grounds:raise HTTPException(409,"APPEAL_REPLAY_CONFLICT")
                return {"id":str(previous[0]),"state":"pending_or_decided","replayed":True}
            appeal_id=uuid4()
            c.execute("""INSERT INTO bnb_moderation_appeal
                (id,report_id,appellant_subject,grounds)
                VALUES (%s,%s,%s,%s)""",(appeal_id,report_id,actor,payload.grounds))
            try:
                interval=report_retention_interval()
            except ValueError:
                raise HTTPException(503,"RETENTION_POLICY_UNAVAILABLE") from None
            c.execute("""INSERT INTO bnb_privacy_retention_hold(report_id,until_at,reason_code)
                VALUES (%s,now()+(%s * interval '1 second'),'appeal')
                ON CONFLICT(report_id) DO UPDATE SET
                until_at=GREATEST(bnb_privacy_retention_hold.until_at,excluded.until_at)""",
                (report_id,int(interval.total_seconds())))
    return {"id":str(appeal_id),"state":"pending","replayed":False}


class ModerationAppealDecision(BaseModel):
    decision:str=Field(pattern="^(upheld|overturned)$")

@app.post("/v1/bnb/internal/appeals/{appeal_id}/decision")
def decide_moderation_appeal(appeal_id:UUID,payload:ModerationAppealDecision,
                             x_guest_review_proof:str|None=Header(None)):
    if not x_guest_review_proof:raise HTTPException(401,"APPEAL_AUTHORITY_REQUIRED")
    proof=verify_authority(x_guest_review_proof,"BNB_GUEST_REVIEW","abuse-appeal")
    if proof.get("appeal_id")!=str(appeal_id) or proof.get("decision")!=payload.decision:
        raise HTTPException(403,"APPEAL_DECISION_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            row=c.execute("""SELECT a.report_id,a.state,r.property_id,r.reporter_subject,r.decided_by
                FROM bnb_moderation_appeal a JOIN bnb_abuse_report r ON r.id=a.report_id
                WHERE a.id=%s FOR UPDATE OF a""",(appeal_id,)).fetchone()
            if not row:raise HTTPException(404,"NOT_FOUND")
            if row[1]!="pending":raise HTTPException(409,"APPEAL_DECISION_ALREADY_FINAL")
            host=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s",
                           (row[2],)).fetchone()
            if proof.get("sub") in (row[3],row[4],host[0] if host else None):
                raise HTTPException(403,"INDEPENDENT_APPEAL_REVIEWER_REQUIRED")
            if c.execute("""SELECT 1 FROM bnb_moderation_appeal_decision_nonce
                WHERE issuer=%s AND jti=%s""",(proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"APPEAL_DECISION_REPLAY")
            c.execute("""INSERT INTO bnb_moderation_appeal_decision_nonce
                (issuer,jti,appeal_id,decision) VALUES(%s,%s,%s,%s)""",
                (proof["iss"],proof["jti"],appeal_id,payload.decision))
            c.execute("""UPDATE bnb_moderation_appeal SET state=%s,decided_at=now(),
                decided_by=%s WHERE id=%s""",(payload.decision,proof["sub"],appeal_id))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES(%s,%s,%s,%s)""",
                (uuid4(),proof["sub"],"bnb.moderation.appeal."+payload.decision,row[2]))
    return {"id":str(appeal_id),"state":payload.decision,
            "content_republished":False}


@app.post("/v1/bnb/internal/abuse-reports/{report_id}/redact")
def redact_expired_abuse_detail(report_id:UUID,x_guest_review_proof:str|None=Header(None)):
    """Redact only expired report narrative; preserve immutable audit and decisions."""
    if not x_guest_review_proof:raise HTTPException(401,"RETENTION_AUTHORITY_REQUIRED")
    proof=verify_authority(x_guest_review_proof,"BNB_GUEST_REVIEW","privacy-retention")
    if proof.get("report_id")!=str(report_id) or proof.get("operation")!="redact":
        raise HTTPException(403,"RETENTION_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            row=c.execute("""SELECT property_id,status,detail,created_at
                FROM bnb_abuse_report WHERE id=%s FOR UPDATE""",(report_id,)).fetchone()
            if not row:raise HTTPException(404,"NOT_FOUND")
            try:
                interval=report_retention_interval()
            except ValueError:
                raise HTTPException(503,"RETENTION_POLICY_UNAVAILABLE") from None
            if row[1]=="pending" or row[3]>datetime.now(timezone.utc)-interval:
                raise HTTPException(409,"RETENTION_NOT_EXPIRED")
            blocked=c.execute("""SELECT 1 FROM bnb_privacy_retention_hold
                WHERE report_id=%s AND until_at>now()""",(report_id,)).fetchone()
            appeal=c.execute("""SELECT 1 FROM bnb_moderation_appeal
                WHERE report_id=%s AND state='pending'""",(report_id,)).fetchone()
            if blocked or appeal:raise HTTPException(409,"RETENTION_HOLD_ACTIVE")
            if c.execute("""SELECT 1 FROM bnb_review_moderation_nonce
                WHERE issuer=%s AND jti=%s""",(proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"RETENTION_REPLAY")
            c.execute("""INSERT INTO bnb_review_moderation_nonce
                (issuer,jti,target_type,target_id,decision)
                VALUES (%s,%s,'abuse_report',%s,'redacted')""",
                (proof["iss"],proof["jti"],report_id))
            c.execute("UPDATE bnb_abuse_report SET detail='' WHERE id=%s",(report_id,))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.privacy.report_redacted',%s)""",
                (uuid4(),proof["sub"],row[0]))
    return {"report_id":str(report_id),"detail_redacted":True}

class ReviewModerationDecision(BaseModel):
    decision:str=Field(pattern="^(approved|rejected|withdrawn)$")

@app.post("/v1/bnb/internal/host-responses/{review_id}/decision")
def moderate_host_review_response(review_id:UUID,payload:ReviewModerationDecision,
                                  x_guest_review_proof:str|None=Header(None)):
    if not x_guest_review_proof:raise HTTPException(401,"REVIEW_AUTHORITY_REQUIRED")
    proof=verify_authority(x_guest_review_proof,"BNB_GUEST_REVIEW","host-review-response")
    if proof.get("review_id")!=str(review_id) or proof.get("decision")!=payload.decision:
        raise HTTPException(403,"REVIEW_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            row=c.execute("SELECT h.property_id,h.status,r.guest_subject,p.host_subject FROM bnb_review_host_response h JOIN bnb_guest_review r ON r.id=h.review_id JOIN bnb_property p ON p.id=h.property_id WHERE h.review_id=%s",(review_id,)).fetchone()
            if not row:raise HTTPException(404,"NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(row[0],))
            if proof.get("sub") in (row[2],row[3]):
                raise HTTPException(403,"INDEPENDENT_REVIEWER_REQUIRED")
            status=c.execute("SELECT status FROM bnb_review_host_response WHERE review_id=%s FOR UPDATE",
                             (review_id,)).fetchone()[0]
            allowed={"pending_moderation":("approved","rejected"),"approved":("withdrawn",)}
            if payload.decision not in allowed.get(status,()):
                raise HTTPException(409,"INVALID_REVIEW_RESPONSE_TRANSITION")
            if c.execute("SELECT 1 FROM bnb_review_moderation_nonce WHERE issuer=%s AND jti=%s",
                         (proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"MODERATION_REPLAY")
            c.execute("""INSERT INTO bnb_review_moderation_nonce(issuer,jti,target_type,target_id,decision)
                VALUES (%s,%s,'host_response',%s,%s)""",
                (proof["iss"],proof["jti"],review_id,payload.decision))
            c.execute("UPDATE bnb_review_host_response SET status=%s WHERE review_id=%s",
                      (payload.decision,review_id))
    return {"review_id":str(review_id),"state":payload.decision}


class GuestReviewDecision(BaseModel):
    decision: str=Field(pattern="^(approved|rejected|withdrawn)$")


@app.post("/v1/bnb/internal/guest-reviews/{review_id}/decision")
def authorized_guest_review_decision(review_id:UUID,payload:GuestReviewDecision,
                                      x_guest_review_proof:str|None=Header(None)):
    if not x_guest_review_proof:raise HTTPException(401,"REVIEW_AUTHORITY_REQUIRED")
    proof=verify_authority(x_guest_review_proof,"BNB_GUEST_REVIEW","guest-review")
    if proof.get("review_id")!=str(review_id) or proof.get("decision")!=payload.decision:
        raise HTTPException(403,"REVIEW_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            row=c.execute("""SELECT r.property_id,r.status,r.guest_subject,p.host_subject FROM bnb_guest_review r
                JOIN bnb_property p ON p.id=r.property_id WHERE r.id=%s""",(review_id,)).fetchone()
            if not row:raise HTTPException(404,"NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(row[0],))
            if proof.get("sub") in (row[2],row[3]):
                raise HTTPException(403,"INDEPENDENT_REVIEWER_REQUIRED")
            current=c.execute("SELECT status FROM bnb_guest_review WHERE id=%s FOR UPDATE",
                              (review_id,)).fetchone()[0]
            permitted={"pending_moderation":{"approved","rejected"},
                       "approved":{"withdrawn"},"rejected":set(),"withdrawn":set()}
            if payload.decision not in permitted[current]:
                raise HTTPException(409,"REVIEW_DECISION_NOT_PERMITTED")
            if c.execute("""SELECT 1 FROM bnb_guest_review_decision
                WHERE issuer=%s AND jti=%s""",(proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"REVIEW_DECISION_REPLAY")
            c.execute("""INSERT INTO bnb_guest_review_decision(issuer,jti,review_id,decision)
                VALUES (%s,%s,%s,%s)""",
                (proof["iss"],proof["jti"],review_id,payload.decision))
            c.execute("UPDATE bnb_guest_review SET status=%s WHERE id=%s",
                      (payload.decision,review_id))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,%s,%s)""",
                (uuid4(),proof["sub"],"bnb.guest_review."+payload.decision,row[0]))
    return {"review_id":str(review_id),"state":payload.decision}


@app.get("/v1/bnb/listings")
def listings():
    require_capability("discovery")
    with db() as c:
        rows = c.execute("""SELECT id,title,public_region,capacity,nightly_minor,currency,version
            FROM bnb_property p WHERE p.status='published' AND (bnb_current_legal_authority(p.id) OR (NOT """+("TRUE" if os.getenv("BNB_ENV")=="production" else "FALSE")+""" AND NOT EXISTS(SELECT 1 FROM bnb_property_controller_revision ca WHERE ca.property_id=p.id))) AND EXISTS (SELECT 1 FROM bnb_compliance_eligibility e
                JOIN bnb_travel_place_binding b ON b.property_id=e.property_id
                    AND b.jurisdiction_id=e.jurisdiction_id
                JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=e.jurisdiction_id
                WHERE e.property_id=p.id AND e.decision='allowed' AND e.revoked_at IS NULL
                AND e.property_version=p.version AND e.effective_at<=now()
                AND e.expires_at>now() AND b.revoked_at IS NULL
                AND b.property_version=p.version AND b.proof_expires_at>now()
                 AND (e.jurisdiction_policy_revision IS NULL OR (e.jurisdiction_policy_revision=j.revision AND e.jurisdiction_policy_jti=j.proof_jti AND e.location_proof_jti=b.proof_jti AND e.approved_place_id=b.place_id))
                AND j.decision='allowed' AND j.revoked_at IS NULL
                AND j.effective_at<=now() AND j.expires_at>now()) ORDER BY id LIMIT 50""").fetchall()
    return [{"id":str(x[0]),"title":x[1],"public_region":x[2],"capacity":x[3],
             "nightly_minor":x[4],"currency":x[5],"version":x[6]} for x in rows]


def occupancy_in_window(c,property_id,unit_id,start,end):
    """Count live holds, quantity closures and independently ingested busy events."""
    holds=c.execute("""SELECT lower(period),upper(period),units FROM bnb_hold
        WHERE property_id=%s AND unit_id IS NOT DISTINCT FROM %s
        AND period && tstzrange(%s,%s,'[)')
        AND (status='confirmed' OR (status='held' AND expires_at>clock_timestamp()))""",
        (property_id,unit_id,start,end)).fetchall()
    blocks=c.execute("""SELECT lower(period),upper(period),quantity FROM bnb_block
        WHERE property_id=%s AND (unit_id IS NULL OR unit_id=%s)
        AND period && tstzrange(%s,%s,'[)')""",
        (property_id,unit_id,start,end)).fetchall()
    if any(x[2] is None for x in blocks):
        return None
    synced=c.execute("""SELECT lower(period),upper(period),quantity,LEAST(received_at,source_updated_at) FROM bnb_calendar_sync_event
        WHERE property_id=%s AND (unit_id IS NULL OR unit_id=%s)
        AND period && tstzrange(%s,%s,'[)')""",
        (property_id,unit_id,start,end)).fetchall()
    if any(x[3]<datetime.now(timezone.utc)-timedelta(hours=24) for x in synced):
        raise HTTPException(503,"CALENDAR_SYNC_STALE")
    return peak_used([*holds,*blocks,*[(x[0],x[1],x[2]) for x in synced]],start,end)


class CalendarSyncInput(BaseModel):
    property_id: str
    unit_id: str
    source_id: str = Field(min_length=3,max_length=200)
    external_event_id: str = Field(min_length=3,max_length=200)
    source_updated_at: datetime
    start: datetime
    end: datetime
    quantity: int = Field(ge=1,le=1000)


@app.post("/v1/bnb/internal/calendar/import",status_code=202)
def ingest_calendar(payload:CalendarSyncInput,x_calendar_sync_proof:str|None=Header(None)):
    """Independent signed busy-calendar observations. No booking/payment authority."""
    if not x_calendar_sync_proof:raise HTTPException(401,"CALENDAR_AUTHORITY_REQUIRED")
    claim=verify_authority(x_calendar_sync_proof,"BNB_CALENDAR_SYNC","calendar-import")
    if (claim.get("property_id")!=payload.property_id or
        claim.get("unit_id")!=payload.unit_id or
        claim.get("source_id")!=payload.source_id or
        claim.get("external_event_id")!=payload.external_event_id):
        raise HTTPException(403,"CALENDAR_SCOPE_MISMATCH")
    payload_digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
    if claim.get("payload_hash")!=payload_digest:
        raise HTTPException(403,"CALENDAR_PAYLOAD_NOT_SIGNED")
    validate_window(payload.start,payload.end)
    if (payload.source_updated_at.tzinfo is None or
        payload.source_updated_at>datetime.now(timezone.utc)+timedelta(minutes=5) or
        payload.source_updated_at<datetime.now(timezone.utc)-timedelta(hours=24)):
        raise HTTPException(422,"STALE_CALENDAR_SOURCE")
    with db() as c:
        with c.transaction():
            prop=c.execute("SELECT status FROM bnb_property WHERE id=%s FOR UPDATE",
                           (payload.property_id,)).fetchone()
            if not prop:raise HTTPException(404,"NOT_FOUND")
            if payload.source_updated_at<datetime.now(timezone.utc)-timedelta(hours=24):
                raise HTTPException(422,"STALE_CALENDAR_SOURCE")
            unit=c.execute("SELECT quantity FROM bnb_unit WHERE id=%s AND property_id=%s",
                           (payload.unit_id,payload.property_id)).fetchone()
            if not unit:raise HTTPException(404,"UNIT_NOT_FOUND")
            if payload.quantity>unit[0]:raise HTTPException(422,"SYNC_QUANTITY_EXCEEDS_CAPACITY")
            if c.execute("""SELECT 1 FROM bnb_calendar_sync_event WHERE
                (external_issuer=%s AND jti=%s) OR
                (external_issuer=%s AND source_id=%s AND external_event_id=%s)""",
                (claim["iss"],claim["jti"],claim["iss"],payload.source_id,payload.external_event_id)).fetchone():
                raise HTTPException(409,"CALENDAR_SYNC_REPLAY")
            prior=occupancy_in_window(c,payload.property_id,payload.unit_id,payload.start,payload.end)
            if prior is None or prior+payload.quantity>unit[0]:
                raise HTTPException(409,"SYNC_CAPACITY_CONFLICT")
            uid=uuid4()
            c.execute("""INSERT INTO bnb_calendar_sync_event
                (id,property_id,unit_id,external_issuer,source_id,external_event_id,
                jti,period,quantity,source_updated_at)
                VALUES (%s,%s,%s,%s,%s,%s,%s,tstzrange(%s,%s,'[)'),%s,%s)""",
                (uid,payload.property_id,payload.unit_id,claim["iss"],payload.source_id,
                 payload.external_event_id,claim["jti"],payload.start,payload.end,
                 payload.quantity,payload.source_updated_at))
    return {"id":str(uid),"state":"busy_imported","booking_authority":False}


@app.get("/v1/bnb/availability")
def guest_availability(property_id:str,start:datetime,end:datetime):
    require_capability("discovery")
    """Public published-only read. No address, guest identity or booking commitment."""
    validate_window(start,end)
    with db() as c:
        row=c.execute("""SELECT id,title,public_region,capacity,status,version
            FROM bnb_property WHERE id=%s""",(property_id,)).fetchone()
        if not row or row[4]!="published":raise HTTPException(404,"NOT_FOUND")
        property_authority.require_current(c,property_id)
        units=c.execute("""SELECT id,label,quantity FROM bnb_unit WHERE property_id=%s
            ORDER BY label,id""",(property_id,)).fetchall()
        if not units:units=[(None,"Entire property",row[3])]
        result=[]
        for uid,label,capacity in units:
            peak=occupancy_in_window(c,property_id,uid,start,end)
            result.append({"unit_id":str(uid) if uid else None,"label":label,
                           "capacity":capacity,"available":0 if peak is None else max(0,capacity-peak)})
    return {"property_id":str(row[0]),"title":row[1],"public_region":row[2],
            "start":start.isoformat(),"end":end.isoformat(),"property_version":row[5],
            "units":result,"nonbinding":True,
            "as_of":datetime.now(timezone.utc).isoformat()}



@app.get("/v1/bnb/availability/projected")
def projected_availability(property_id:UUID,start:datetime,end:datetime):
    require_capability("discovery")
    """Nonbinding, revisioned live-source projection; refreshes under property lock.

    The read model never grants calendar/provider authority or admits a booking.
    """
    validate_window(start,end)
    with db() as c:
        with c.transaction():
            prop=c.execute("SELECT status,capacity FROM bnb_property WHERE id=%s",(property_id,)).fetchone()
            if not prop or prop[0]!="published":raise HTTPException(404,"NOT_FOUND")
            property_authority.require_current(c,property_id)
            units=c.execute("SELECT id FROM bnb_unit WHERE property_id=%s ORDER BY id LIMIT 101",(property_id,)).fetchall()
            if len(units)>100:raise HTTPException(422,"PROJECTION_UNIT_LIMIT")
            current=[x[0] for x in units] if units else [None]
            result=[refresh_availability_projection(c,property_id,uid,start,end,occupancy=occupancy_in_window)
                    for uid in current]
    return {"property_id":str(property_id),"units":result,"nonbinding":True,
            "start":start.isoformat(),"end":end.isoformat()}

@app.get("/v1/bnb/availability/local")
def guest_local_availability(property_id:str,checkin:str,checkout:str):
    require_capability("discovery")
    from datetime import date
    try:
        begin=date.fromisoformat(checkin)
        finish=date.fromisoformat(checkout)
    except ValueError:raise HTTPException(422,"INVALID_LOCAL_DATE")
    with db() as c:
        prop=c.execute("SELECT status FROM bnb_property WHERE id=%s",(property_id,)).fetchone()
        if not prop or prop[0]!="published":raise HTTPException(404,"NOT_FOUND")
        policy=c.execute("SELECT timezone_id,min_nights FROM bnb_listing_policy WHERE property_id=%s",
                         (property_id,)).fetchone()
        if not policy:raise HTTPException(503,"PROPERTY_TIMEZONE_UNAVAILABLE")
    try:start,end,nights=local_stay_window(begin,finish,policy[0])
    except ValueError as e:raise HTTPException(422,str(e))
    if nights<policy[1]:raise HTTPException(422,"MINIMUM_STAY_NOT_MET")
    result=guest_availability(property_id,start,end)
    return {**result,"timezone_id":policy[0],"nights":nights,"min_nights":policy[1]}


@app.post("/v1/bnb/properties", status_code=201)
def create_property(payload: PropertyInput, authorization: str | None = Header(None)):
    """Authenticated draft intake only. No verified host or publication grant."""
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    uid=uuid4()
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            c.execute("""INSERT INTO bnb_property
                (id,host_subject,title,public_region,capacity,nightly_minor,currency)
                VALUES (%s,%s,%s,%s,%s,%s,%s)""",
                (uid,subject,payload.title,payload.public_region,payload.capacity,
                 payload.nightly_minor,payload.currency))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.property.draft_created',%s)""",(uuid4(),subject,uid))
    return {"id":str(uid),"status":"draft","version":1,"published":False}


class PropertyRevision(PropertyInput):
    expected_version: int = Field(ge=1)


def host_scope(c,property_id,actor,capability):
    """Current owner or fresh, unrevoked, scoped nonfinancial delegation."""
    owner=c.execute("SELECT host_subject,status FROM bnb_property WHERE id=%s FOR UPDATE",
                    (property_id,)).fetchone()
    if not owner:raise HTTPException(404,"NOT_FOUND")
    if owner[1]!="draft" or owner[0]!=actor:
        property_authority.require_current(c,property_id)
    if owner[0]==actor:return owner
    grant=c.execute("""SELECT 1 FROM bnb_property_grant g
        JOIN bnb_account a ON a.subject=g.grantee_subject
        WHERE g.property_id=%s AND g.grantee_subject=%s AND g.capability=%s
        AND g.revoked_at IS NULL AND g.expires_at>clock_timestamp() AND a.state='active'
        AND g.granted_by=%s FOR UPDATE OF g""",(property_id,actor,capability,owner[0])).fetchone()
    if not grant:raise HTTPException(404,"NOT_FOUND")
    return owner


def calendar_draft(c,property_id,actor,expected_version):
    row=c.execute("""SELECT host_subject,status,version,capacity FROM bnb_property
        WHERE id=%s FOR UPDATE""",(property_id,)).fetchone()
    if not row:raise HTTPException(404,"NOT_FOUND")
    host_scope(c,property_id,actor,"edit_calendar")
    if row[1] not in ("draft","published"):
        raise HTTPException(409,"PROPERTY_NOT_CALENDAR_EDITABLE")
    if row[2]!=expected_version:raise HTTPException(409,"VERSION_CONFLICT")
    return row


@app.get("/v1/bnb/account/hosting")
def host_dashboard(authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        rows=c.execute("""SELECT DISTINCT p.id,p.title,p.public_region,p.status,p.version,
            (p.host_subject=%s) AS owner FROM bnb_property p
            LEFT JOIN bnb_property_grant g ON g.property_id=p.id
            AND g.grantee_subject=%s
            AND g.granted_by=p.host_subject AND g.revoked_at IS NULL AND g.expires_at>now()
            WHERE p.host_subject=%s OR
              (g.property_id IS NOT NULL AND EXISTS(SELECT 1 FROM bnb_account a
               WHERE a.subject=%s AND a.state='active'))
            ORDER BY p.id LIMIT 100""",(actor,actor,actor,actor)).fetchall()
    with db() as c:
        fence_session(c,_session_proof)
        grants=c.execute("""SELECT g.property_id,g.capability FROM bnb_property_grant g
            JOIN bnb_property p ON p.id=g.property_id
            JOIN bnb_account a ON a.subject=g.grantee_subject
            WHERE g.grantee_subject=%s AND g.granted_by=p.host_subject
            AND g.revoked_at IS NULL AND g.expires_at>now() AND a.state='active'
            ORDER BY g.property_id,g.capability""",(actor,)).fetchall()
    permissions={}
    for pid,cap in grants:permissions.setdefault(str(pid),[]).append(cap)
    return [{"id":str(x[0]),"title":x[1],"public_region":x[2],"status":x[3],
             "version":x[4],"owner":x[5],
             "capabilities":(["owner"] if x[5] else permissions.get(str(x[0]),[]))}
            for x in rows]


class HostPresentationInput(BaseModel):
    title: str=Field(min_length=3,max_length=160)
    public_region: str=Field(min_length=2,max_length=160)
    expected_version: int=Field(ge=1,strict=True)


@app.put("/v1/bnb/account/properties/{property_id}/presentation")
def update_host_presentation(property_id:UUID,payload:HostPresentationInput,
                             authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            row=c.execute("""SELECT host_subject,status,version FROM bnb_property
                WHERE id=%s FOR UPDATE""",(property_id,)).fetchone()
            if not row:raise HTTPException(404,"NOT_FOUND")
            host_scope(c,property_id,actor,"edit_listing")
            if row[1]!="draft":raise HTTPException(409,"LISTING_REVIEW_REQUIRED")
            if row[2]!=payload.expected_version:raise HTTPException(409,"VERSION_CONFLICT")
            c.execute("""UPDATE bnb_property SET title=%s,public_region=%s,
                version=version+1 WHERE id=%s""",
                (payload.title,payload.public_region,property_id))
            version=c.execute("SELECT version FROM bnb_property WHERE id=%s",
                              (property_id,)).fetchone()[0]
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.host.presentation_updated',%s)""",
                (uuid4(),actor,property_id))
    return {"id":str(property_id),"version":version,"publication_approval":False,
            "financial_permissions":[]}


@app.get("/v1/bnb/account/properties/{property_id}/host-requests")
def host_booking_inbox(property_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        owner=host_scope(c,property_id,actor,"handle_requests")
        if owner[1]!="published":raise HTTPException(404,"NOT_FOUND")
        rows=c.execute("""SELECT id,state,request_type,deadline,hold_id FROM
            bnb_booking_request WHERE property_id=%s AND host_subject=%s
            ORDER BY created_at DESC LIMIT 100""",(property_id,owner[0])).fetchall()
    return [{"id":str(x[0]),"state":x[1],"type":x[2],
             "deadline":x[3].isoformat(),"hold_id":str(x[4])} for x in rows]


@app.get("/v1/bnb/account/properties/{property_id}/host-reservations")
def host_reservations(property_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        host_scope(c,property_id,actor,"view_reservations")
        rows=c.execute("""SELECT r.id,r.status,r.booking_request_id,lower(h.period),
            upper(h.period),h.units FROM bnb_reservation r
            JOIN bnb_hold h ON h.id=r.hold_id
            WHERE r.property_id=%s ORDER BY r.created_at DESC LIMIT 100""",
            (property_id,)).fetchall()
    return [{"id":str(x[0]),"state":x[1],"request_id":str(x[2]) if x[2] else None,
             "checkin":x[3].isoformat(),"checkout":x[4].isoformat(),
             "units":x[5],"confirmed":x[1]=="confirmed"} for x in rows]


@app.get("/v1/bnb/account/properties/{property_id}/earnings")
def host_earnings(property_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        owner=host_scope(c,property_id,actor,"view_reservations")
        if owner[0]!=actor:raise HTTPException(403,"FINANCIAL_SCOPE_RESTRICTED")
        rows=c.execute("""SELECT s.asset,s.chain_id,s.host_amount,
            COALESCE(SUM(d.amount) FILTER
                (WHERE d.kind='host' AND d.state='finalized'),0),
            COALESCE(SUM(d.amount) FILTER
                (WHERE d.kind='host' AND d.state='reserved'),0)
            FROM bnb_settlement_split s
            JOIN bnb_reservation r ON r.id=s.reservation_id
            LEFT JOIN bnb_pay_disbursement d ON d.reservation_id=r.id
            WHERE r.property_id=%s
            GROUP BY s.reservation_id,s.asset,s.chain_id,s.host_amount""",
            (property_id,)).fetchall()
    return {"payment_authority":"420Pay","bnb_custody":False,"rows":[
        {"asset":x[0],"chain_id":x[1],"host_allocated":str(x[2]),
         "payout_finalized":str(x[3]),"payout_reserved":str(x[4])} for x in rows]}


@app.get("/v1/bnb/account/properties/{property_id}/notifications")
def host_notifications(property_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        host_scope(c,property_id,actor,"view_reservations")
        events=c.execute("""SELECT id,action,happened_at FROM bnb_audit
            WHERE resource_id=%s ORDER BY happened_at DESC,id LIMIT 100""",
            (property_id,)).fetchall()
        notices=c.execute("""SELECT b.id,CASE
                WHEN b.event_type='bnb.pay.failure_requires_reconciliation' THEN 'confirmation_withdrawn'
                WHEN b.event_type='bnb.pay.recovery_required' THEN 'payment_recovery_required'
                WHEN b.event_type='bnb.pay.finalized' THEN 'payment_finality_recorded'
                ELSE 'payment_case_reconciled' END,b.created_at,r.id
                FROM bnb_outbox b JOIN bnb_reservation r ON b.payload->>'reservation_id'=r.id::text
                WHERE b.event_type IN ('bnb.pay.failure_requires_reconciliation','bnb.pay.recovery_required',
                    'bnb.pay.finalized','bnb.pay.case_reconciled') AND r.property_id=%s
                ORDER BY b.created_at DESC,b.id DESC LIMIT 100""",(property_id,)).fetchall()
    entries=[{"id":str(x[0]),"type":x[1],"created_at":x[2].isoformat(),
             "delivery_status":"in_app_only"} for x in events]
    entries.extend({"id":str(x[0]),"type":x[1],"created_at":x[2].isoformat(),
             "reservation_id":str(x[3]),"delivery_status":"in_app_only"} for x in notices)
    return sorted(entries,key=lambda x:(x["created_at"],x["id"]),reverse=True)[:100]


@app.get("/v1/bnb/account/properties/{property_id}/managers")
def host_manager_grants(property_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        owner=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s",
                        (property_id,)).fetchone()
        if not owner or owner[0]!=actor:raise HTTPException(404,"NOT_FOUND")
        rows=c.execute("""SELECT grantee_subject,capability,expires_at
            FROM bnb_property_grant WHERE property_id=%s AND granted_by=%s
            AND revoked_at IS NULL AND expires_at>now()
            ORDER BY grantee_subject,capability LIMIT 100""",
            (property_id,actor)).fetchall()
    return [{"subject":x[0],"capability":x[1],
             "expires_at":x[2].isoformat(),"financial_permissions":[]} for x in rows]


@app.get("/v1/bnb/account/properties")
def my_properties(authorization: str | None = Header(None)):
    """Return own drafts, never any private address or third-party inventory."""
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        rows=c.execute("""SELECT id,title,public_region,status,version FROM bnb_property
            WHERE host_subject=%s ORDER BY created_at,id LIMIT 100""",(subject,)).fetchall()
    return [{"id":str(row[0]),"title":row[1],"public_region":row[2],
             "status":row[3],"version":row[4]} for row in rows]


@app.put("/v1/bnb/account/properties/{property_id}")
def revise_draft_property(property_id: str, payload: PropertyRevision,
                          authorization: str | None = Header(None)):
    """Optimistic version lock; no mutation of externally reviewed/public property."""
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            row=c.execute("""SELECT host_subject,status,version FROM bnb_property
                WHERE id=%s FOR UPDATE""",(property_id,)).fetchone()
            if not row or row[0]!=subject:
                raise HTTPException(404,"NOT_FOUND")
            if row[1]!="draft":
                raise HTTPException(409,"PROPERTY_NOT_DRAFT")
            if row[2]!=payload.expected_version:
                raise HTTPException(409,"VERSION_CONFLICT")
            existing_units=c.execute("SELECT COALESCE(SUM(quantity),0) FROM bnb_unit WHERE property_id=%s",
                                     (property_id,)).fetchone()[0]
            if payload.capacity<existing_units:
                raise HTTPException(409,"UNIT_CAPACITY_EXCEEDED")
            new=c.execute("""UPDATE bnb_property SET title=%s,public_region=%s,
                capacity=%s,nightly_minor=%s,currency=%s,version=version+1
                WHERE id=%s AND host_subject=%s AND status='draft' AND version=%s
                RETURNING version""",(payload.title,payload.public_region,payload.capacity,
                payload.nightly_minor,payload.currency,property_id,subject,
                payload.expected_version)).fetchone()
            if not new:
                raise HTTPException(409,"VERSION_CONFLICT")
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.property.draft_updated',%s)""",(uuid4(),subject,property_id))
    return {"id":property_id,"status":"draft","version":new[0],"published":False}


class ManagerGrantInput(BaseModel):
    subject: str = Field(min_length=1,max_length=256)
    capability: str
    expires_at: datetime


def require_verified_property_owner(c, property_id: str, subject: str):
    owner=c.execute("""SELECT host_subject FROM bnb_property WHERE id=%s FOR UPDATE""",
                    (property_id,)).fetchone()
    if not owner or owner[0]!=subject:
        raise HTTPException(404,"NOT_FOUND")
    if property_authority.required(c,property_id):
        property_authority.require_current(c,property_id)
        return
    verified=c.execute("""SELECT 1 FROM bnb_property_claim WHERE
        property_id=%s AND subject=%s AND state='verified' AND
        expires_at>now() AND reviewed_at IS NOT NULL LIMIT 1""",
        (property_id,subject)).fetchone()
    if not verified:
        raise HTTPException(403,"PROPERTY_AUTHORITY_NOT_VERIFIED")


@app.post("/v1/bnb/account/properties/{property_id}/managers", status_code=201)
def grant_property_manager(property_id: str, payload: ManagerGrantInput,
                           authorization: str | None = Header(None)):
    """No grants without independently reviewed ownership and fresh actor session."""
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    if payload.capability not in ("view_reservations","edit_calendar","edit_listing","handle_requests"):
        raise HTTPException(422,"INVALID_CAPABILITY")
    if payload.subject==subject:
        raise HTTPException(422,"SELF_GRANT_NOT_ALLOWED")
    if payload.expires_at.tzinfo is None or not (
        datetime.now(timezone.utc)<payload.expires_at<=datetime.now(timezone.utc)+timedelta(days=90)
    ):
        raise HTTPException(422,"INVALID_GRANT_EXPIRY")
    with db() as c:
        # Multi-account operation: acquire account locks in canonical order before property.
        c.execute("SELECT subject FROM bnb_account WHERE subject=ANY(%s) ORDER BY subject FOR UPDATE",([subject,payload.subject],)).fetchall()
        fence_session(c,_session_proof)
        with c.transaction():
            require_verified_property_owner(c,property_id,subject)
            account=c.execute("SELECT state FROM bnb_account WHERE subject=%s FOR UPDATE",
                             (payload.subject,)).fetchone()
            if not account or account[0]!="active":
                raise HTTPException(404,"GRANTEE_NOT_FOUND")
            exists=c.execute("""SELECT 1 FROM bnb_property_grant WHERE property_id=%s
                AND grantee_subject=%s AND capability=%s""",
                (property_id,payload.subject,payload.capability)).fetchone()
            if exists:
                raise HTTPException(409,"GRANT_ALREADY_EXISTS")
            c.execute("""INSERT INTO bnb_property_grant(property_id,grantee_subject,
                capability,expires_at,granted_by) VALUES (%s,%s,%s,%s,%s)""",
                (property_id,payload.subject,payload.capability,payload.expires_at,subject))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.property.manager_granted',%s)""",(uuid4(),subject,property_id))
    return {"property_id":property_id,"capability":payload.capability,
            "grantee_subject":payload.subject,"financial_permissions":[]}


@app.delete("/v1/bnb/account/properties/{property_id}/managers/{grantee_subject}/{capability}")
def revoke_property_manager(property_id: str,grantee_subject: str,capability: str,
                            authorization: str | None = Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            require_verified_property_owner(c,property_id,subject)
            changed=c.execute("""UPDATE bnb_property_grant SET revoked_at=now()
                WHERE property_id=%s AND grantee_subject=%s AND capability=%s
                AND revoked_at IS NULL RETURNING capability""",
                (property_id,grantee_subject,capability)).fetchone()
            if not changed:raise HTTPException(404,"GRANT_NOT_FOUND")
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.property.manager_revoked',%s)""",(uuid4(),subject,property_id))
    return {"revoked":True}


class ListingPolicyInput(BaseModel):
    expected_version: int = Field(ge=1)
    min_nights: int = Field(default=1,ge=1,le=90)
    house_rules: str = Field(min_length=1,max_length=4000)
    cancellation_policy: str = Field(min_length=1,max_length=4000)
    timezone_id: str = Field(min_length=1,max_length=100)


class ListingMediaInput(BaseModel):
    expected_version: int = Field(ge=1)
    asset_url: str = Field(min_length=12,max_length=2000)
    alt_text: str = Field(min_length=8,max_length=300)
    rights_statement: str = Field(min_length=8,max_length=500)


@app.put("/v1/bnb/account/properties/{property_id}/policy")
def update_listing_policy(property_id:str,payload:ListingPolicyInput,
                          authorization:str|None=Header(None)):
    from zoneinfo import ZoneInfo, ZoneInfoNotFoundError
    try:
        zone=ZoneInfo(payload.timezone_id)
    except (ZoneInfoNotFoundError,ValueError,KeyError):
        raise HTTPException(422,"INVALID_IANA_TIMEZONE")
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            owner_draft(c,property_id,subject,payload.expected_version)
            c.execute("""INSERT INTO bnb_listing_policy(property_id,house_rules,cancellation_policy,timezone_id,min_nights)
                VALUES (%s,%s,%s,%s,%s) ON CONFLICT(property_id) DO UPDATE
                SET house_rules=EXCLUDED.house_rules,cancellation_policy=EXCLUDED.cancellation_policy,
                timezone_id=EXCLUDED.timezone_id,min_nights=EXCLUDED.min_nights""",
                (property_id,payload.house_rules,payload.cancellation_policy,payload.timezone_id,payload.min_nights))
            version=bump_property(c,property_id,subject,"bnb.listing.policy_updated")
    return {"version":version,"timezone_id":zone.key,"min_nights":payload.min_nights,"status":"draft"}


@app.post("/v1/bnb/account/properties/{property_id}/media",status_code=201)
def submit_listing_media(property_id:str,payload:ListingMediaInput,
                         authorization:str|None=Header(None)):
    from urllib.parse import urlsplit
    url=urlsplit(payload.asset_url)
    if url.scheme!="https" or not url.netloc or url.username or url.password or url.fragment:
        raise HTTPException(422,"INVALID_MEDIA_URL")
    # Store a reference only; publication and remote fetching require independent
    # rights moderation and a separately approved asset provider.
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            owner_draft(c,property_id,subject,payload.expected_version)
            mid=uuid4()
            c.execute("""INSERT INTO bnb_listing_media(id,property_id,asset_url,alt_text,rights_statement)
                VALUES (%s,%s,%s,%s,%s)""",
                (mid,property_id,payload.asset_url,payload.alt_text,payload.rights_statement))
            version=bump_property(c,property_id,subject,"bnb.listing.media_submitted")
    return {"id":str(mid),"version":version,"moderation_state":"pending","published":False}


class MediaDecisionInput(BaseModel):
    decision: str
    reason: str = Field(min_length=8,max_length=500)


@app.post("/v1/bnb/internal/media/{media_id}/decision")
def decide_media(media_id:str,payload:MediaDecisionInput,
                 x_media_review_proof:str|None=Header(None)):
    """Separate signed reviewer authority; never trust host-controlled claims."""
    if payload.decision not in ("approved","rejected","revoked"):
        raise HTTPException(422,"INVALID_MEDIA_DECISION")
    if not x_media_review_proof:
        raise HTTPException(401,"REVIEW_AUTHORITY_REQUIRED")
    proof=verify_authority(x_media_review_proof,"BNB_MEDIA_REVIEW","media-review")
    if proof.get("media_id")!=media_id or proof.get("decision")!=payload.decision:
        raise HTTPException(403,"REVIEW_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            row=c.execute("""SELECT moderation_state,property_id FROM bnb_listing_media
                WHERE id=%s FOR UPDATE""",(media_id,)).fetchone()
            if not row:raise HTTPException(404,"MEDIA_NOT_FOUND")
            allowed={"pending":("approved","rejected"),"approved":("revoked",),
                     "rejected":(),"revoked":()}
            if payload.decision not in allowed[row[0]]:
                raise HTTPException(409,"MEDIA_REVIEW_TRANSITION_DENIED")
            replay=c.execute("SELECT 1 FROM bnb_media_review_nonce WHERE issuer=%s AND jti=%s",
                             (proof["iss"],proof["jti"])).fetchone()
            if replay:raise HTTPException(409,"MEDIA_REVIEW_REPLAY")
            c.execute("INSERT INTO bnb_media_review_nonce(issuer,jti,media_id) VALUES (%s,%s,%s)",
                      (proof["iss"],proof["jti"],media_id))
            c.execute("""UPDATE bnb_listing_media SET moderation_state=%s
                WHERE id=%s""",(payload.decision,media_id))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,%s,%s)""",
                (uuid4(),proof["sub"],"bnb.media."+payload.decision,row[1]))
    return {"media_id":media_id,"state":payload.decision}


class UnitInput(BaseModel):
    label: str = Field(min_length=1,max_length=100)
    quantity: int = Field(ge=1,le=1000)
    expected_version: int = Field(ge=1)


class CalendarBlockInput(BaseModel):
    quantity: int | None = Field(default=None,ge=1,le=1000)
    start: datetime
    end: datetime
    reason: str = Field(min_length=1,max_length=160)
    expected_version: int = Field(ge=1)


class ReviewInput(BaseModel):
    expected_version: int = Field(ge=1)


def owner_draft(c,property_id,subject,expected_version):
    row=c.execute("""SELECT host_subject,status,version,capacity FROM bnb_property
        WHERE id=%s FOR UPDATE""",(property_id,)).fetchone()
    if not row or row[0]!=subject:raise HTTPException(404,"NOT_FOUND")
    if row[1]!="draft":raise HTTPException(409,"PROPERTY_NOT_DRAFT")
    if row[2]!=expected_version:raise HTTPException(409,"VERSION_CONFLICT")
    return row


def bump_property(c,property_id,subject,action):
    version=c.execute("""UPDATE bnb_property SET version=version+1
        WHERE id=%s RETURNING version""",(property_id,)).fetchone()[0]
    c.execute("INSERT INTO bnb_audit(id,subject,action,resource_id) VALUES (%s,%s,%s,%s)",
              (uuid4(),subject,action,property_id))
    return version


@app.post("/v1/bnb/account/properties/{property_id}/units",status_code=201)
def create_unit(property_id:str,payload:UnitInput,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            row=owner_draft(c,property_id,subject,payload.expected_version)
            total=c.execute("SELECT COALESCE(SUM(quantity),0) FROM bnb_unit WHERE property_id=%s",
                            (property_id,)).fetchone()[0]
            if total+payload.quantity>row[3]:raise HTTPException(409,"UNIT_CAPACITY_EXCEEDED")
            uid=uuid4()
            if c.execute("SELECT 1 FROM bnb_unit WHERE property_id=%s AND label=%s",
                         (property_id,payload.label)).fetchone():
                raise HTTPException(409,"UNIT_LABEL_EXISTS")
            c.execute("INSERT INTO bnb_unit(id,property_id,label,quantity) VALUES (%s,%s,%s,%s)",
                      (uid,property_id,payload.label,payload.quantity))
            version=bump_property(c,property_id,subject,"bnb.unit.created")
    return {"id":str(uid),"property_id":property_id,"version":version,"status":"draft"}


@app.get("/v1/bnb/account/properties/{property_id}/units")
def host_units(property_id:str,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        owner=c.execute("SELECT 1 FROM bnb_property WHERE id=%s AND host_subject=%s",
                        (property_id,subject)).fetchone()
        if not owner:raise HTTPException(404,"NOT_FOUND")
        rows=c.execute("SELECT id,label,quantity,version FROM bnb_unit WHERE property_id=%s ORDER BY label",
                       (property_id,)).fetchall()
    return [{"id":str(x[0]),"label":x[1],"quantity":x[2],"version":x[3]} for x in rows]


@app.post("/v1/bnb/account/properties/{property_id}/calendar/blocks",status_code=201)
def block_unit_dates(property_id:str,payload:CalendarBlockInput,unit_id:str|None=None,
                     authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    validate_window(payload.start,payload.end)
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            calendar_draft(c,property_id,subject,payload.expected_version)
            policy=c.execute("SELECT timezone_id FROM bnb_listing_policy WHERE property_id=%s",
                             (property_id,)).fetchone()
            if policy:
                from zoneinfo import ZoneInfo
                zone=ZoneInfo(policy[0])
                # UTC instants must correspond to local check-in/check-out times.
                # Clients need the explicit IANA zone to detect DST transitions.
                if ((payload.start.utcoffset()!=timedelta(0) and payload.start.astimezone(zone).utcoffset()!=payload.start.utcoffset()) or
                    (payload.end.utcoffset()!=timedelta(0) and payload.end.astimezone(zone).utcoffset()!=payload.end.utcoffset())):
                    raise HTTPException(422,"PROPERTY_TIMEZONE_OFFSET_MISMATCH")
            if unit_id:
                unit=c.execute("SELECT quantity FROM bnb_unit WHERE id=%s AND property_id=%s",
                               (unit_id,property_id)).fetchone()
                if not unit:raise HTTPException(404,"UNIT_NOT_FOUND")
                capacity=unit[0]
            else:
                # A property-wide closure is all-or-nothing; partial closure is
                # unit scoped because quantity mapping to units is ambiguous.
                if payload.quantity is not None:
                    raise HTTPException(422,"PROPERTY_BLOCK_MUST_BE_FULL")
                capacity=None
            closure=payload.quantity if payload.quantity is not None else capacity
            if unit_id:
                existing=occupancy_in_window(c,property_id,unit_id,payload.start,payload.end)
                if existing is None or existing+closure>capacity:
                    raise HTTPException(409,"CALENDAR_CAPACITY_CONFLICT")
            else:
                other=c.execute("""SELECT 1 FROM bnb_hold WHERE property_id=%s
                    AND period && tstzrange(%s,%s,'[)')
                    AND (status='confirmed' OR (status='held' AND expires_at>clock_timestamp())) LIMIT 1""",
                    (property_id,payload.start,payload.end)).fetchone()
                if other:raise HTTPException(409,"EXISTING_BOOKING_CONFLICT")
            bid=uuid4()
            c.execute("""INSERT INTO bnb_block(id,property_id,unit_id,period,reason,created_by,
                property_version,quantity) VALUES (%s,%s,%s,tstzrange(%s,%s,'[)'),%s,%s,%s,%s)""",
                (bid,property_id,unit_id,payload.start,payload.end,payload.reason,
                 subject,payload.expected_version,closure))
            version=bump_property(c,property_id,subject,"bnb.calendar.block_created")
    return {"id":str(bid),"version":version,"status":"blocked"}


@app.put("/v1/bnb/account/properties/{property_id}/calendar/blocks/{block_id}")
def revise_calendar_block(property_id:str,block_id:str,payload:CalendarBlockInput,
                          authorization:str|None=Header(None)):
    """Atomic rescheduling under the same property-row inventory lock."""
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    validate_window(payload.start,payload.end)
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            calendar_draft(c,property_id,subject,payload.expected_version)
            old=c.execute("""SELECT unit_id,reason,created_by FROM bnb_block
                WHERE property_id=%s AND id=%s FOR UPDATE""",(property_id,block_id)).fetchone()
            if not old:raise HTTPException(404,"BLOCK_NOT_FOUND")
            owner=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s",(property_id,)).fetchone()[0]
            if old[2]!=subject and owner!=subject:raise HTTPException(404,"BLOCK_NOT_FOUND")
            unit_id=old[0]
            if unit_id is not None:
                cap=c.execute("SELECT quantity FROM bnb_unit WHERE id=%s AND property_id=%s",
                              (unit_id,property_id)).fetchone()
                if not cap:raise HTTPException(404,"UNIT_NOT_FOUND")
                closure=payload.quantity if payload.quantity is not None else cap[0]
            else:
                if payload.quantity is not None:raise HTTPException(422,"PROPERTY_BLOCK_MUST_BE_FULL")
                closure=None
            # Deleting within a transaction preserves original block on failure.
            c.execute("DELETE FROM bnb_block WHERE id=%s",(block_id,))
            if unit_id is not None:
                used=occupancy_in_window(c,property_id,unit_id,payload.start,payload.end)
                if used is None or used+closure>cap[0]:
                    raise HTTPException(409,"CALENDAR_CAPACITY_CONFLICT")
            elif c.execute("""SELECT 1 FROM bnb_hold WHERE property_id=%s AND
                  period && tstzrange(%s,%s,'[)') AND
                  (status='confirmed' OR (status='held' AND expires_at>now())) LIMIT 1""",
                  (property_id,payload.start,payload.end)).fetchone():
                raise HTTPException(409,"EXISTING_BOOKING_CONFLICT")
            c.execute("""INSERT INTO bnb_block(id,property_id,unit_id,period,reason,
                created_by,property_version,quantity)
                VALUES (%s,%s,%s,tstzrange(%s,%s,'[)'),%s,%s,%s,%s)""",
                (block_id,property_id,unit_id,payload.start,payload.end,payload.reason,
                 subject,payload.expected_version,closure))
            version=bump_property(c,property_id,subject,"bnb.calendar.block_rescheduled")
    return {"id":block_id,"version":version,"status":"blocked"}


@app.get("/v1/bnb/account/properties/{property_id}/calendar")
def property_calendar(property_id:str,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        host_scope(c,property_id,subject,"edit_calendar")
        rows=c.execute("""SELECT id,unit_id,lower(period),upper(period),reason
            FROM bnb_block WHERE property_id=%s ORDER BY lower(period) LIMIT 500""",
            (property_id,)).fetchall()
    return [{"id":str(x[0]),"unit_id":str(x[1]) if x[1] else None,
             "start":x[2].isoformat(),"end":x[3].isoformat(),"reason":x[4]} for x in rows]


@app.delete("/v1/bnb/account/properties/{property_id}/calendar/blocks/{block_id}")
def remove_calendar_block(property_id:str,block_id:str,expected_version:int,
                          authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            calendar_draft(c,property_id,subject,expected_version)
            deleted=c.execute("""DELETE FROM bnb_block WHERE id=%s AND property_id=%s
                AND (created_by=%s OR (SELECT host_subject FROM bnb_property WHERE id=%s)=%s) RETURNING id""",(block_id,property_id,subject,property_id,subject)).fetchone()
            if not deleted:raise HTTPException(404,"BLOCK_NOT_FOUND")
            version=bump_property(c,property_id,subject,"bnb.calendar.block_removed")
    return {"removed":True,"version":version}


@app.post("/v1/bnb/account/properties/{property_id}/review",status_code=202)
def request_listing_review(property_id:str,payload:ReviewInput,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            row=owner_draft(c,property_id,subject,payload.expected_version)
            units=c.execute("SELECT label,quantity FROM bnb_unit WHERE property_id=%s ORDER BY label",
                            (property_id,)).fetchall()
            if not units or sum(x[1] for x in units)!=row[3]:
                raise HTTPException(409,"UNIT_INVENTORY_INCOMPLETE")
            if c.execute("SELECT 1 FROM bnb_listing_review WHERE property_id=%s AND state='pending'",
                         (property_id,)).fetchone():
                raise HTTPException(409,"REVIEW_ALREADY_PENDING")
            details=c.execute("""SELECT title,public_region,capacity,nightly_minor,currency
                FROM bnb_property WHERE id=%s""",(property_id,)).fetchone()
            policy=c.execute("""SELECT house_rules,cancellation_policy,timezone_id
                FROM bnb_listing_policy WHERE property_id=%s""",(property_id,)).fetchone()
            media=c.execute("""SELECT COUNT(*) FROM bnb_listing_media
                WHERE property_id=%s AND moderation_state='approved'""",(property_id,)).fetchone()[0]
            # A pending review may include incomplete moderation evidence; it
            # never represents publication approval or a verified host.
            snapshot={"property_id":property_id,"title":details[0],"public_region":details[1],
                "capacity":details[2],"nightly_minor":details[3],"currency":details[4],
                "version":payload.expected_version,
                "policy":({"house_rules":policy[0],"cancellation_policy":policy[1],"timezone_id":policy[2]} if policy else None),
                "approved_media_count":media,
                "units":[{"label":x[0],"quantity":x[1]} for x in units]}
            encoded=json.dumps(snapshot,sort_keys=True,separators=(",",":"))
            digest=hashlib.sha256(encoded.encode()).hexdigest()
            review_id=uuid4()
            c.execute("""INSERT INTO bnb_listing_review
                (id,property_id,requested_by,property_version,snapshot,snapshot_hash)
                VALUES (%s,%s,%s,%s,%s::jsonb,%s)""",
                (review_id,property_id,subject,payload.expected_version,encoded,digest))
            c.execute("INSERT INTO bnb_audit(id,subject,action,resource_id) VALUES (%s,%s,%s,%s)",
                      (uuid4(),subject,"bnb.listing.review_requested",property_id))
    return {"review_id":str(review_id),"state":"pending","published":False,
            "snapshot_hash":digest}


@app.post("/v1/bnb/account/properties/{property_id}/reviews/{review_id}/withdraw")
def withdraw_listing_review(property_id:str,review_id:str,
                            authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            owner=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s FOR UPDATE",
                            (property_id,)).fetchone()
            if not owner or owner[0]!=subject:raise HTTPException(404,"NOT_FOUND")
            result=c.execute("""UPDATE bnb_listing_review SET state='withdrawn'
                WHERE id=%s AND property_id=%s AND requested_by=%s AND state='pending'
                RETURNING id""",(review_id,property_id,subject)).fetchone()
            if not result:raise HTTPException(409,"REVIEW_NOT_PENDING")
            c.execute("INSERT INTO bnb_audit(id,subject,action,resource_id) VALUES (%s,%s,%s,%s)",
                      (uuid4(),subject,"bnb.listing.review_withdrawn",property_id))
    return {"state":"withdrawn","published":False}


@app.get("/v1/bnb/account/properties/{property_id}/reviews")
def my_listing_reviews(property_id:str,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        if not c.execute("SELECT 1 FROM bnb_property WHERE id=%s AND host_subject=%s",
                         (property_id,subject)).fetchone():
            raise HTTPException(404,"NOT_FOUND")
        rows=c.execute("""SELECT id,state,property_version,snapshot_hash FROM
            bnb_listing_review WHERE property_id=%s ORDER BY created_at,id""",
            (property_id,)).fetchall()
    return [{"id":str(x[0]),"state":x[1],"version":x[2],"snapshot_hash":x[3]} for x in rows]


class BookingRequestInput(BaseModel):
    hold_id: UUID
    request_type: str=Field(pattern="^(request|instant)$")


class BookingPolicyInput(BaseModel):
    expected_version: int=Field(ge=1)
    instant_enabled: bool=False


@app.put("/v1/bnb/account/properties/{property_id}/booking-policy")
def set_booking_policy(property_id:UUID,payload:BookingPolicyInput,
                       authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            owner_draft(c,str(property_id),subject,payload.expected_version)
            c.execute("""INSERT INTO bnb_booking_policy(property_id,instant_enabled)
                VALUES (%s,%s) ON CONFLICT(property_id) DO UPDATE
                SET instant_enabled=EXCLUDED.instant_enabled,updated_at=now()""",
                (property_id,payload.instant_enabled))
            version=bump_property(c,str(property_id),subject,"bnb.booking_policy.updated")
    return {"property_id":str(property_id),"instant_enabled":payload.instant_enabled,
            "version":version,"publication_approval":False}


def require_guest_accommodation_eligibility(c,property_id,guest,age_identity_proof):
    """Fail-closed signed license/jurisdiction and per-guest age/identity authorization."""
    row=c.execute("""SELECT e.jurisdiction_id,e.minimum_guest_age,e.identity_required
        FROM bnb_compliance_eligibility e
        JOIN bnb_travel_place_binding b ON b.property_id=e.property_id
            AND b.jurisdiction_id=e.jurisdiction_id
        JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=e.jurisdiction_id
        JOIN bnb_property p ON p.id=e.property_id
        WHERE e.property_id=%s AND e.decision='allowed' AND e.revoked_at IS NULL
        AND e.property_version=p.version AND e.effective_at<=now() AND e.expires_at>now()
        AND b.revoked_at IS NULL AND b.proof_expires_at>now()
        AND b.property_version=p.version
         AND (e.jurisdiction_policy_revision IS NULL OR (e.jurisdiction_policy_revision=j.revision AND e.jurisdiction_policy_jti=j.proof_jti AND e.location_proof_jti=b.proof_jti AND e.approved_place_id=b.place_id))
                AND j.decision='allowed' AND j.revoked_at IS NULL
        AND j.effective_at<=now() AND j.expires_at>now()""",
        (property_id,)).fetchone()
    if not row:raise HTTPException(403,"ACCOMMODATION_NOT_AUTHORIZED")
    jurisdiction,min_age,identity_required=row
    managed=property_authority.required(c,property_id)
    if managed:property_authority.require_current(c,property_id)
    proof_expiry=None
    if min_age is not None or identity_required:
        if not age_identity_proof:raise HTTPException(403,"GUEST_ELIGIBILITY_PROOF_REQUIRED")
        claims=verify_authority(age_identity_proof,"BNB_GUEST_ELIGIBILITY",
                                "bnb_guest_accommodation_eligibility",guest)
        if (claims.get("property_id")!=str(property_id) or
            claims.get("jurisdiction_id")!=jurisdiction or
            claims.get("identity_verified") is not True):
            raise HTTPException(403,"GUEST_ELIGIBILITY_SCOPE_MISMATCH")
        if managed:
            proof_expiry=claims.get("exp")
            if type(proof_expiry) not in (int,float) or proof_expiry<=datetime.now(timezone.utc).timestamp():
                raise HTTPException(403,"GUEST_ELIGIBILITY_EXPIRED")
            revisions=c.execute("""SELECT a.revision,e.revision,j.revision,p.version
                FROM bnb_current_property_controller a JOIN bnb_property p ON p.id=a.property_id
                JOIN bnb_compliance_eligibility e ON e.property_id=p.id
                JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=e.jurisdiction_id
                WHERE p.id=%s""",(property_id,)).fetchone()
            if not revisions or tuple(claims.get(k) for k in
                ("controller_revision","compliance_revision","jurisdiction_revision","property_version"))!=revisions:
                raise HTTPException(403,"GUEST_ELIGIBILITY_REVISION_MISMATCH")
        if min_age is not None:
            verified_age=claims.get("verified_minimum_age")
            if type(verified_age)!=int or verified_age<min_age:
                raise HTTPException(403,"GUEST_AGE_NOT_VERIFIED")
    if managed:return property_authority.guest_fence(c,property_id,guest,proof_expiry)


@app.post("/v1/bnb/booking-requests",status_code=201)
def submit_booking_request(payload:BookingRequestInput,
                           idempotency_key:str=Header(min_length=8,max_length=128),
                           authorization:str|None=Header(None),
                           x_guest_eligibility_proof:str|None=Header(None)):
    require_capability("reservation_requests")
    _session_proof=session_proof(authorization)
    guest=_session_proof["subject"]
    digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            # Lock ordering mirrors hold admission / cancellation.
            ref=c.execute("SELECT property_id,guest_subject FROM bnb_hold WHERE id=%s",
                          (payload.hold_id,)).fetchone()
            if not ref or ref[1]!=guest:raise HTTPException(404,"HOLD_NOT_FOUND")
            prop=c.execute("""SELECT host_subject,status FROM bnb_property
                WHERE id=%s FOR UPDATE""",(ref[0],)).fetchone()
            if not prop or prop[1]!="published":raise HTTPException(404,"NOT_FOUND")
            property_authority.require_current(c,ref[0])
            guest_fence=require_guest_accommodation_eligibility(c,ref[0],guest,x_guest_eligibility_proof)
            prior=c.execute("""SELECT digest,result FROM bnb_request_dedupe
                WHERE actor=%s AND operation='booking_request' AND key=%s FOR UPDATE""",
                (guest,idempotency_key)).fetchone()
            if prior:
                if prior[0]!=digest:raise HTTPException(409,"IDEMPOTENCY_CONFLICT")
                state=c.execute("SELECT state FROM bnb_booking_request WHERE id=%s",
                                (prior[1]["id"],)).fetchone()
                if not state:raise HTTPException(409,"REQUEST_NO_LONGER_AVAILABLE")
                return {**prior[1],"state":state[0]}
            hold=c.execute("""SELECT status,expires_at,quote_id,policy_snapshot FROM bnb_hold
                WHERE id=%s FOR UPDATE""",(payload.hold_id,)).fetchone()
            if hold[0]!="held" or hold[1]<=datetime.now(timezone.utc):
                raise HTTPException(409,"HOLD_INACTIVE")
            if c.execute("SELECT 1 FROM bnb_booking_request WHERE hold_id=%s",
                         (payload.hold_id,)).fetchone():
                raise HTTPException(409,"HOLD_ALREADY_REQUESTED")
            if hold[2] is None:
                raise HTTPException(409,"BOOKING_QUOTE_REQUIRED")
            if hold[2]:
                quote=c.execute("""SELECT status,expires_at FROM bnb_price_quote
                    WHERE id=%s""",(hold[2],)).fetchone()
                if not quote or quote[0]!="issued" or quote[1]<=datetime.now(timezone.utc):
                    raise HTTPException(409,"PRICE_QUOTE_INVALID")
                economic_quote.require_current(c,hold[2],required=_release_contract is not None)
            policy=c.execute("SELECT instant_enabled FROM bnb_booking_policy WHERE property_id=%s",
                             (ref[0],)).fetchone()
            if payload.request_type=="instant" and (not policy or not policy[0]):
                raise HTTPException(403,"INSTANT_BOOK_NOT_ENABLED")
            deadline=min(hold[1],datetime.now(timezone.utc)+timedelta(minutes=10))
            if guest_fence is not None:
                deadline=min(deadline,datetime.fromtimestamp(guest_fence["expires_at"],timezone.utc))
                if deadline<=datetime.now(timezone.utc):raise HTTPException(403,"GUEST_ELIGIBILITY_EXPIRED")
            # The request cannot retain inventory beyond its own approval
            # deadline; occupancy projections already ignore expired holds.
            c.execute("UPDATE bnb_hold SET expires_at=%s WHERE id=%s",
                      (deadline,payload.hold_id))
            request_id=uuid4()
            state="accepted" if payload.request_type=="instant" else "requested"
            c.execute("""INSERT INTO bnb_booking_request
                (id,hold_id,property_id,guest_subject,host_subject,request_type,
                state,deadline,expected_quote_id,decided_at,guest_eligibility_fence)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s::jsonb)""",
                (request_id,payload.hold_id,ref[0],guest,prop[0],payload.request_type,
                 state,deadline,hold[2],datetime.now(timezone.utc) if state=="accepted" else None,
                 json.dumps(guest_fence) if guest_fence is not None else None))
            if state=="accepted":
                c.execute("""INSERT INTO bnb_reservation
                    (id,hold_id,property_id,guest_subject,status,booking_request_id,
                     policy_snapshot,quote_id,booking_public_id)
                    VALUES (%s,%s,%s,%s,'payment_pending',%s,%s,%s,%s)""",
                    (uuid4(),payload.hold_id,ref[0],guest,request_id,hold[3],hold[2],uuid4()))
            response={"id":str(request_id),"hold_id":str(payload.hold_id),
                      "state":state,"payment_status":"unavailable","confirmed":False}
            c.execute("""INSERT INTO bnb_request_dedupe(actor,operation,key,digest,result)
                VALUES (%s,'booking_request',%s,%s,%s::jsonb)""",
                (guest,idempotency_key,digest,json.dumps(response)))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.booking.request_created',%s)""",(uuid4(),guest,ref[0]))
    return response


@app.post("/v1/bnb/booking-requests/{request_id}/{decision}")
def decide_booking_request(request_id:UUID,decision:str,
                           authorization:str|None=Header(None)):
    if decision=="accept":require_capability("reservation_requests")
    if decision not in ("accept","decline","withdraw"):
        raise HTTPException(422,"INVALID_BOOKING_DECISION")
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            info=c.execute("""SELECT property_id FROM bnb_booking_request
                WHERE id=%s""",(request_id,)).fetchone()
            if not info:raise HTTPException(404,"NOT_FOUND")
            current_property=c.execute("""SELECT host_subject,status FROM bnb_property
                WHERE id=%s FOR UPDATE""",(info[0],)).fetchone()
            record=c.execute("""SELECT hold_id,guest_subject,host_subject,state,deadline,
                property_id,expected_quote_id FROM bnb_booking_request
                WHERE id=%s FOR UPDATE""",(request_id,)).fetchone()
            if decision=="withdraw":
                if actor!=record[1]:raise HTTPException(404,"NOT_FOUND")
            else:
                # Separation of duties: a guest cannot approve their own stay,
                # including through a legitimate delegated host capability.
                if (actor==record[1] or not current_property or
                    current_property[0]!=record[2] or current_property[1]!="published"):
                    raise HTTPException(404,"NOT_FOUND")
                host_scope(c,info[0],actor,"handle_requests")
                if decision=="accept":
                    property_authority.require_current(c,info[0])
                    property_authority.require_guest_fence(c,info[0],request_id,record[1])
            if record[3]!="requested":
                raise HTTPException(409,"REQUEST_NOT_PENDING")
            h=c.execute("""SELECT status,expires_at,policy_snapshot FROM bnb_hold
                WHERE id=%s FOR UPDATE""",(record[0],)).fetchone()
            now=datetime.now(timezone.utc)
            q_invalid=False
            if record[6] is not None:
                q=c.execute("SELECT status,expires_at FROM bnb_price_quote WHERE id=%s",
                            (record[6],)).fetchone()
                q_invalid=not q or q[0]!="issued" or q[1]<=now or not economic_quote.current(c,record[6],required=_release_contract is not None)
            if now>=record[4] or h[0]!="held" or h[1]<=now or q_invalid:
                c.execute("""UPDATE bnb_booking_request SET state='expired',
                    decided_at=now(),version=version+1 WHERE id=%s""",(request_id,))
                if h[0]=="held":c.execute("UPDATE bnb_hold SET status='expired' WHERE id=%s",(record[0],))
                result="expired"
            else:
                result={"accept":"accepted","decline":"declined","withdraw":"withdrawn"}[decision]
                c.execute("""UPDATE bnb_booking_request SET state=%s,decided_at=now(),
                    version=version+1 WHERE id=%s""",(result,request_id))
                if result=="accepted":
                    c.execute("""INSERT INTO bnb_reservation
                        (id,hold_id,property_id,guest_subject,status,booking_request_id,
                         policy_snapshot,quote_id,booking_public_id)
                        VALUES (%s,%s,%s,%s,'payment_pending',%s,%s,%s,%s)""",
                        (uuid4(),record[0],record[5],record[1],request_id,
                         h[2],record[6],uuid4()))
                else:
                    c.execute("UPDATE bnb_hold SET status='cancelled' WHERE id=%s",(record[0],))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,%s,%s)""",(uuid4(),actor,"bnb.booking."+result,record[5]))
    return {"id":str(request_id),"state":result,"confirmed":False,
            "payment_status":"unavailable"}


@app.get("/v1/bnb/account/booking-requests")
def list_my_booking_requests(role:str="guest",authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    if role not in ("guest","host"):raise HTTPException(422,"INVALID_ROLE")
    with db() as c:
        fence_session(c,_session_proof)
        if role=="guest":
            records=c.execute("""SELECT id,state,request_type,deadline,property_id,hold_id
                FROM bnb_booking_request WHERE guest_subject=%s
                ORDER BY created_at DESC LIMIT 100""",(actor,)).fetchall()
        else:
            records=c.execute("""SELECT r.id,r.state,r.request_type,r.deadline,
                r.property_id,r.hold_id FROM bnb_booking_request r
                JOIN bnb_property p ON p.id=r.property_id
                WHERE r.host_subject=%s AND p.host_subject=%s AND p.status='published'
                ORDER BY r.created_at DESC LIMIT 100""",(actor,actor)).fetchall()
    return [{"id":str(x[0]),"state":("expired" if x[1]=="requested" and
            x[3]<=datetime.now(timezone.utc) else x[1]),
            "type":x[2],"deadline":x[3].isoformat(),
            "property_id":str(x[4]),"hold_id":str(x[5]),
            "confirmed":False} for x in records]


@app.get("/v1/bnb/booking-requests/{request_id}")
def read_booking_request(request_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT r.guest_subject,r.host_subject,r.state,r.request_type,
            r.deadline,r.hold_id,p.host_subject,p.status FROM bnb_booking_request r
            JOIN bnb_property p ON p.id=r.property_id WHERE r.id=%s""",
            (request_id,)).fetchone()
    if not row or (actor!=row[0] and not (actor==row[1] and
            actor==row[6] and row[7]=="published")):
        raise HTTPException(404,"NOT_FOUND")
    effective="expired" if row[2]=="requested" and row[4]<=datetime.now(timezone.utc) else row[2]
    return {"id":str(request_id),"state":effective,"type":row[3],
            "hold_id":str(row[5]),"confirmed":False,"payment_status":"unavailable"}


class PayIntentInput(BaseModel):
    reservation_id: UUID
    quote_id: UUID
    merchant_id: str=Field(min_length=1,max_length=200)
    payout_controller: str=Field(min_length=1,max_length=200)
    chain_id: int=Field(gt=0,strict=True)
    asset: str=Field(min_length=1,max_length=120)
    asset_amount: str=Field(pattern=r"^[1-9][0-9]{0,77}$")
    pay_invoice_id: str=Field(min_length=1,max_length=200)
    pay_invoice_expires: datetime
    conversion_route_id: str|None=None
    conversion_quote_id: str|None=None
    conversion_expires: datetime|None=None
    minimum_received: str|None=Field(default=None,pattern=r"^[1-9][0-9]{0,77}$")
    payer_max: str|None=Field(default=None,pattern=r"^[1-9][0-9]{0,77}$")


class PayFinalityInput(BaseModel):
    reservation_id: UUID
    intent_id: UUID
    pay_invoice_id: str
    pay_payment_id: str
    receipt_hash: str=Field(min_length=32,max_length=200)
    chain_id: int=Field(gt=0,strict=True)
    asset: str
    asset_amount: str
    merchant_id: str
    payout_controller: str
    finality: str=Field(pattern="^(FINALIZED|SETTLED)$")


def signed_pay_claim(token,purpose,payload):
    if not token:raise HTTPException(401,"PAY_PROOF_REQUIRED")
    proof=verify_authority(token,"BNB_PAY","pay-"+purpose)
    digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
    if proof.get("payload_hash")!=digest:
        raise HTTPException(403,"PAY_PAYLOAD_MISMATCH")
    if proof.get("authority")!="420Pay" or not proof.get("registry_version"):
        raise HTTPException(403,"CANONICAL_PAY_AUTHORITY_REQUIRED")
    return proof


@app.post("/v1/bnb/internal/pay/intents",status_code=202)
def ingest_pay_intent(payload:PayIntentInput,x_pay_authority_proof:str|None=Header(None)):
    """Only an independently authorized 420Pay invoice issuer may bind an intent."""
    require_capability("test_asset_payments")
    if _release_contract is not None:
        grant=current_activation()
        if not grant.permits("test_asset_payments") or payload.chain_id!=grant.chain_id or payload.asset not in grant.test_assets:
            raise HTTPException(403,"PAY_ACTIVATION_DOMAIN_MISMATCH")
    proof=signed_pay_claim(x_pay_authority_proof,"intent",payload)
    if _release_contract is not None:
        if (proof.get("genesis_hash")!=grant.genesis_hash or
            payload.pay_invoice_id!=booking_invoice_identifier(payload.reservation_id,payload.quote_id,grant) or
            proof.get("invoice_finalized") is not True or
            proof.get("invoice_mode")!="single_use" or proof.get("invoice_acceptance")!="finalized" or
            payload.pay_invoice_expires.timestamp()>grant.expires_at):
            raise HTTPException(403,"PAY_CANONICAL_INVOICE_BINDING_REQUIRED")
    now=datetime.now(timezone.utc)
    if (payload.pay_invoice_expires.tzinfo is None or
        payload.pay_invoice_expires<=now or
        payload.pay_invoice_expires>now+timedelta(hours=1)):
        raise HTTPException(422,"INVALID_PAY_INVOICE_EXPIRY")
    # Merchant publication and guest payment are separate Wallet approvals.
    if _release_contract is not None:
        if (proof.get("merchant_wallet_publication_verified") is not True or
            proof.get("merchant_wallet_invoice_id")!=payload.pay_invoice_id or
            proof.get("merchant_wallet_quote_id")!=str(payload.quote_id) or
            proof.get("merchant_wallet_reservation_id")!=str(payload.reservation_id)):
            raise HTTPException(403,"PAY_MERCHANT_WALLET_PUBLICATION_NOT_VERIFIED")
    elif (proof.get("wallet_consent_verified") is not True or
        proof.get("wallet_consent_invoice_id")!=payload.pay_invoice_id or
        proof.get("wallet_consent_quote_id")!=str(payload.quote_id) or
        proof.get("wallet_consent_reservation_id")!=str(payload.reservation_id)):
        raise HTTPException(403,"PAY_WALLET_CONSENT_NOT_VERIFIED")
    if (proof.get("chain_id")!=payload.chain_id or
        proof.get("asset")!=payload.asset or
        proof.get("asset_amount")!=payload.asset_amount):
        raise HTTPException(403,"PAY_ASSET_CHAIN_ROUTE_MISMATCH")
    kind=proof.get("route_kind")
    swap=payload.conversion_route_id is not None
    if swap and kind!="pay_swap":
        raise HTTPException(403,"SWAP_MUST_USE_CANONICAL_PAY_ROUTER")
    if not swap and (kind!="native_420" or payload.asset!="native:$420" or
                     proof.get("native_420_route_approved") is not True or
                     proof.get("priced_asset_conversion_approved") is not True):
        raise HTTPException(403,"NATIVE_420_PAY_ROUTE_NOT_APPROVED")
    if swap:
        if (not payload.conversion_quote_id or payload.conversion_expires is None or
            payload.minimum_received is None or payload.payer_max is None or
            payload.conversion_expires.tzinfo is None or
            payload.conversion_expires<=now or
            payload.conversion_expires>payload.pay_invoice_expires or
            proof.get("pay_bound_swap_approved") is not True or
            proof.get("conversion_route_id")!=payload.conversion_route_id or
            proof.get("conversion_quote_id")!=payload.conversion_quote_id or
            proof.get("minimum_received")!=payload.minimum_received or
            proof.get("payer_max")!=payload.payer_max):
            raise HTTPException(403,"PAY_SWAP_ROUTE_NOT_APPROVED")
    elif any(x is not None for x in (payload.conversion_quote_id,
                                     payload.conversion_expires,payload.minimum_received,
                                     payload.payer_max)):
        raise HTTPException(422,"UNBOUND_SWAP_FIELDS")
    with db() as c:
        with c.transaction():
            ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",
                          (payload.reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"RESERVATION_NOT_FOUND")
            prop=c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",
                           (ref[0],)).fetchone()
            property_authority.require_current(c,ref[0])
            row=c.execute("""SELECT r.guest_subject,r.status,r.quote_id,
                h.expires_at,h.status,q.calculation,q.currency,p.host_subject
                FROM bnb_reservation r JOIN bnb_hold h ON h.id=r.hold_id
                JOIN bnb_price_quote q ON q.id=r.quote_id
                JOIN bnb_property p ON p.id=r.property_id
                WHERE r.id=%s FOR UPDATE OF r,h""",(payload.reservation_id,)).fetchone()
            if not row or row[1]!="payment_pending" or row[4]!="held" or row[3]<=now:
                raise HTTPException(409,"RESERVATION_NOT_PAYMENT_ELIGIBLE")
            if row[2]!=payload.quote_id:raise HTTPException(409,"QUOTE_MISMATCH")
            if property_authority.required(c,ref[0]):
                booking=c.execute("SELECT booking_request_id FROM bnb_reservation WHERE id=%s",(payload.reservation_id,)).fetchone()
                property_authority.require_guest_fence(c,ref[0],booking[0] if booking else None,row[0])
            economic_quote.require_current(c,payload.quote_id,required=_release_contract is not None)
            terms,sha=economic_quote.terms_for(c,payload.quote_id)
            if terms or _release_contract is not None:economic_quote.validate_invoice(terms,sha,payload,proof)
            if _release_contract is not None and payload.pay_invoice_expires>row[3]:
                raise HTTPException(409,"INVOICE_EXCEEDS_HOLD_EXPIRY")
            if row[5]["total_minor"]<0 or payload.merchant_id!=proof.get("merchant_id") or (
                payload.payout_controller!=proof.get("payout_controller") or
                proof.get("merchant_activated") is not True):
                raise HTTPException(403,"PAY_MERCHANT_NOT_AUTHORIZED")
            if proof.get("guest_subject")!=row[0] or proof.get("host_subject")!=row[7]:
                raise HTTPException(403,"PAY_PRINCIPAL_MISMATCH")
            if proof.get("quoted_minor")!=row[5]["total_minor"] or proof.get("currency")!=row[6].strip():
                raise HTTPException(409,"INVOICE_QUOTE_AMOUNT_MISMATCH")
            existing=c.execute("""SELECT id,pay_invoice_id,quote_id,merchant_id,
                payout_controller,chain_id,asset,asset_amount,pay_invoice_expires,
                conversion_route_id,conversion_quote_id,conversion_expires,
                minimum_received,payer_max,state
                FROM bnb_pay_intent WHERE reservation_id=%s FOR UPDATE""",
                (payload.reservation_id,)).fetchone()
            if existing:
                immutable=(payload.pay_invoice_id,payload.quote_id,payload.merchant_id,
                    payload.payout_controller,payload.chain_id,payload.asset,
                    payload.asset_amount,payload.pay_invoice_expires,
                    payload.conversion_route_id,payload.conversion_quote_id,
                    payload.conversion_expires,payload.minimum_received,payload.payer_max)
                if tuple(existing[1:14])!=immutable:
                    raise HTTPException(409,"PAY_INTENT_ALREADY_BOUND")
                return {"intent_id":str(existing[0]),"state":existing[14],
                        "confirmed":False}
            intent_id=uuid4()
            inserted=c.execute("""INSERT INTO bnb_pay_intent
              (id,reservation_id,quote_id,requester,merchant_id,payout_controller,
               chain_id,asset,asset_amount,settlement_currency,quoted_minor,
               pay_invoice_id,pay_invoice_expires,conversion_route_id,
               conversion_quote_id,conversion_expires,minimum_received,payer_max)
              VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)
              ON CONFLICT DO NOTHING RETURNING id""",
              (intent_id,payload.reservation_id,payload.quote_id,row[0],
               payload.merchant_id,payload.payout_controller,payload.chain_id,
               payload.asset,payload.asset_amount,row[6],row[5]["total_minor"],
               payload.pay_invoice_id,payload.pay_invoice_expires,
               payload.conversion_route_id,payload.conversion_quote_id,
               payload.conversion_expires,payload.minimum_received,payload.payer_max)).fetchone()
            if inserted is None:
                raise HTTPException(409,"PAY_INVOICE_ALREADY_CONSUMED")
            c.execute("""INSERT INTO bnb_outbox(id,event_type,payload)
                VALUES (%s,'bnb.pay.intent_bound',%s::jsonb)""",
                (uuid4(),json.dumps({"reservation_id":str(payload.reservation_id),
                    "intent_id":str(intent_id)})))
    return {"intent_id":str(intent_id),"state":"pending",
            "invoice_id":payload.pay_invoice_id,"confirmed":False}


@app.get("/v1/bnb/reservations/{reservation_id}/payment")
def guest_payment_projection(reservation_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT r.guest_subject,r.status,i.id,i.state,i.pay_invoice_id,
            i.asset,i.asset_amount,i.chain_id,i.pay_invoice_expires,i.pay_payment_id
            FROM bnb_reservation r LEFT JOIN bnb_pay_intent i ON i.reservation_id=r.id
            WHERE r.id=%s""",(reservation_id,)).fetchone()
    if not row or actor!=row[0]:raise HTTPException(404,"NOT_FOUND")
    return {"reservation_id":str(reservation_id),"reservation_status":row[1],
            "invoice_authorized":row[2] is not None,
            "pay_intent_id":str(row[2]) if row[2] else None,
            "payment_state":row[3] if row[2] else "unavailable",
            "pay_invoice_id":row[4],"asset":row[5],
            "asset_amount":row[6],"chain_id":row[7],
            "invoice_expires":row[8].isoformat() if row[8] else None,
            "payment_id":row[9],
            "confirmed":row[1]=="confirmed",
            "wallet_execution_available":False}


@app.get("/v1/bnb/reservations/{reservation_id}/receipt")
def guest_canonical_receipt(reservation_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        record=c.execute("""SELECT r.guest_subject,r.status,e.issuer,e.pay_payment_id,
            e.pay_invoice_id,e.receipt_hash,e.chain_id,e.finality,e.received_at,i.asset,
            i.asset_amount,i.merchant_id
            FROM bnb_reservation r
            LEFT JOIN bnb_pay_intent i ON i.reservation_id=r.id
            LEFT JOIN bnb_pay_finality_event e ON e.reservation_id=r.id AND e.pay_payment_id=i.pay_payment_id
            WHERE r.id=%s""",(reservation_id,)).fetchone()
    if not record or record[0]!=actor:raise HTTPException(404,"NOT_FOUND")
    if record[2] is None:raise HTTPException(404,"FINALIZED_PAY_RECEIPT_NOT_AVAILABLE")
    return {"reservation_id":str(reservation_id),"reservation_status":record[1],
            "issuer":record[2],"payment_id":record[3],"invoice_id":record[4],
            "receipt_hash":record[5],"chain_id":record[6],"finality":record[7],
            "recorded_at":record[8].isoformat(),"asset":record[9],
            "asset_amount":record[10],"merchant_id":record[11],
            "source":"420Pay_authorized_assertion",
            "confirmation_current":record[1]=="confirmed",
            "onchain_receipt_verified_by_bnb":False}


@app.post("/v1/bnb/internal/pay/finality",status_code=202)
def ingest_pay_finality(payload:PayFinalityInput,x_pay_authority_proof:str|None=Header(None)):
    """Finality only from independently authorized canonical Pay signer, no callback shortcuts."""
    proof=signed_pay_claim(x_pay_authority_proof,"finality",payload)
    if _release_contract is not None:
        from production import load_activation_network
        # A finality report is recovery evidence even after revocation; the
        # independent network binding is not the current capability grant.
        network=load_activation_network()
        if not network or proof.get("genesis_hash")!=network.get("genesis_hash") or payload.chain_id!=network.get("chain_id"):
            raise HTTPException(403,"PAY_FINALITY_NETWORK_MISMATCH")
    if proof.get("finality_verified") is not True or not proof.get("canonical_receipt"):
        raise HTTPException(403,"FINALITY_NOT_INDEPENDENTLY_VERIFIED")
    with db() as c:
        with c.transaction():
            ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",
                          (payload.reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"RESERVATION_NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            record=c.execute("""SELECT i.reservation_id,i.pay_invoice_id,i.chain_id,i.asset,
                i.asset_amount,i.merchant_id,i.payout_controller,i.state,
                i.pay_invoice_expires,i.conversion_expires,i.pay_payment_id,
                r.status,r.hold_id,h.status,h.expires_at
                FROM bnb_pay_intent i JOIN bnb_reservation r ON r.id=i.reservation_id
                JOIN bnb_hold h ON h.id=r.hold_id
                WHERE i.id=%s AND i.reservation_id=%s FOR UPDATE OF i,r,h""",
                (payload.intent_id,payload.reservation_id)).fetchone()
            if not record:raise HTTPException(404,"PAY_INTENT_NOT_FOUND")
            if _release_contract is not None:
                guest=c.execute("SELECT guest_subject FROM bnb_reservation WHERE id=%s",
                                (payload.reservation_id,)).fetchone()[0]
                if (proof.get("guest_wallet_payment_verified") is not True or
                    proof.get("guest_subject")!=guest or
                    proof.get("guest_wallet_invoice_id")!=payload.pay_invoice_id or
                    proof.get("guest_wallet_payment_id")!=payload.pay_payment_id or
                    proof.get("guest_wallet_reservation_id")!=str(payload.reservation_id)):
                    raise HTTPException(403,"PAY_GUEST_WALLET_CONSENT_NOT_VERIFIED")
            if (record[1]!=payload.pay_invoice_id or record[2]!=payload.chain_id or
                record[3]!=payload.asset or record[4]!=payload.asset_amount or
                record[5]!=payload.merchant_id or record[6]!=payload.payout_controller):
                raise HTTPException(409,"CANONICAL_PAY_INVOICE_MISMATCH")
            if proof.get("chain_id")!=payload.chain_id or proof.get("asset")!=payload.asset or (
                proof.get("payment_id")!=payload.pay_payment_id):
                raise HTTPException(403,"PAY_FINALITY_DOMAIN_MISMATCH")
            duplicate=c.execute("""SELECT pay_payment_id,receipt_hash FROM bnb_pay_finality_event
                WHERE issuer=%s AND jti=%s""",(proof["iss"],proof["jti"])).fetchone()
            if duplicate:
                if duplicate==(payload.pay_payment_id,payload.receipt_hash):
                    return {"state":record[7],"confirmed":record[11]=="confirmed","replayed":True}
                raise HTTPException(409,"PAY_EVENT_REPLAY_CONFLICT")
            previous_payment=c.execute("""SELECT pay_invoice_id,reservation_id,receipt_hash,
                chain_id,finality FROM bnb_pay_finality_event
                WHERE pay_payment_id=%s""",(payload.pay_payment_id,)).fetchone()
            if previous_payment:
                if (previous_payment[0]!=payload.pay_invoice_id or
                    previous_payment[1]!=payload.reservation_id or
                    previous_payment[2]!=payload.receipt_hash or
                    previous_payment[3]!=payload.chain_id or
                    previous_payment[4]!=payload.finality):
                    raise HTTPException(409,"PAY_PAYMENT_REPLAY_CONFLICT")
                return {"state":record[7],"confirmed":record[11]=="confirmed",
                        "replayed":True}
            receipt_owner=c.execute("""SELECT pay_payment_id,reservation_id
                FROM bnb_pay_finality_event WHERE issuer=%s AND receipt_hash=%s""",
                (proof["iss"],payload.receipt_hash)).fetchone()
            if receipt_owner and (receipt_owner[0]!=payload.pay_payment_id or
                                  receipt_owner[1]!=payload.reservation_id):
                raise HTTPException(409,"CANONICAL_RECEIPT_ALREADY_CLAIMED")
            replacement=bool(record[10] and record[10]!=payload.pay_payment_id)
            if replacement:
                prior=c.execute("""SELECT receipt_hash FROM bnb_pay_finality_event
                    WHERE reservation_id=%s AND pay_payment_id=%s""",
                    (payload.reservation_id,record[10])).fetchone()
                revoked=c.execute("""SELECT 1 FROM bnb_pay_failure_event
                    WHERE reservation_id=%s AND pay_attempt_id=%s
                    AND failure_code IN ('reorg','finality_revoked')""",
                    (payload.reservation_id,proof.get("revocation_attempt_id"))).fetchone()
                current_receipt=c.execute("SELECT receipt_hash FROM bnb_pay_intent WHERE id=%s",(payload.intent_id,)).fetchone()[0]
                if (record[7]!="recovery_required" or record[11]!="recovery_required"
                    or record[13]!="confirmed" or not prior or not revoked
                    or prior[0]!=current_receipt
                    or proof.get("original_pay_payment_id")!=record[10]
                    or proof.get("original_receipt_hash")!=current_receipt
                    or proof.get("replacement_finality_verified") is not True
                    or proof.get("independent_dispute_resolution_verified") is not True
                    or proof.get("payout_release_verified") is not True):
                    raise HTTPException(409,"PAY_REPLACEMENT_AUTHORITY_REQUIRED")
                # Preserve the original immutable split; replacement is a new
                # finality observation of the same economic obligation, not a second capture.
                split=c.execute("""SELECT pay_payment_id,canonical_split_id,captured_amount
                    FROM bnb_settlement_split WHERE reservation_id=%s FOR UPDATE""",
                    (payload.reservation_id,)).fetchone()
                if split:
                    ops=c.execute("""SELECT pay_operation_id,kind,amount,state,recipient
                        FROM bnb_pay_disbursement WHERE reservation_id=%s
                        ORDER BY pay_operation_id FOR UPDATE""",(payload.reservation_id,)).fetchall()
                    ledger=[{"operation_id":x[0],"kind":x[1],"amount":str(x[2]),
                        "state":x[3],"recipient":x[4]} for x in ops]
                    ledger_digest=hashlib.sha256(json.dumps(ledger,sort_keys=True,separators=(",",":")).encode()).hexdigest()
                    if (int(split[2])!=int(record[4])
                        or proof.get("recovery_liabilities_reconciled") is not True
                        or proof.get("canonical_split_id")!=split[1]
                        or proof.get("recovery_ledger_sha256")!=ledger_digest
                        or proof.get("replacement_same_economic_obligation_verified") is not True
                        or any(x[3]=="reserved" for x in ops)
                        or sum(int(x[2]) for x in ops if x[3]=="finalized")>int(split[2])):
                        raise HTTPException(409,"PAY_REPLACEMENT_LIABILITY_RECONCILIATION_REQUIRED")
                unresolved=c.execute("""SELECT 1 FROM (
                    SELECT DISTINCT ON (case_id) event_state,resolution,payout_release_authorized
                    FROM bnb_pay_case_event WHERE reservation_id=%s ORDER BY case_id,revision DESC
                    ) latest WHERE NOT (event_state='resolved' AND resolution='upheld'
                    AND payout_release_authorized) LIMIT 1""",(payload.reservation_id,)).fetchone()
                if unresolved:
                    raise HTTPException(409,"PAY_REPLACEMENT_CASE_RECONCILIATION_REQUIRED")
            now=datetime.now(timezone.utc)
            viable=(property_authority.eligible(c,ref[0]) and capability_allowed("booking_confirmation") and ((replacement and record[13]=="confirmed") or (record[11]=="payment_pending" and record[13]=="held" and
                    record[14]>now and record[8]>now and
                    (record[9] is None or record[9]>now))))
            if viable and not replacement and property_authority.required(c,ref[0]):
                booking=c.execute("SELECT booking_request_id,guest_subject FROM bnb_reservation WHERE id=%s",(payload.reservation_id,)).fetchone()
                try:
                    property_authority.require_guest_fence(c,ref[0],booking[0],booking[1])
                except HTTPException as error:
                    if error.status_code!=403:raise
                    # Preserve independently observed money; do not authorize the stay.
                    viable=False
            if viable:
                quote_id=c.execute("SELECT quote_id FROM bnb_reservation WHERE id=%s",(payload.reservation_id,)).fetchone()[0]
                terms,sha=economic_quote.terms_for(c,quote_id)
                # Replacement reconciles a previously authorized obligation, not a new quote.
                # Expiry or beneficiary rotation must not rewrite the historical allocation.
                viable=(economic_quote.frozen_terms_match(c,quote_id) if replacement else
                        economic_quote.current(c,quote_id,required=_release_contract is not None))
                if terms or _release_contract is not None:viable=viable and economic_quote.wallet_matches(terms,sha,proof)
            if viable:
                # Revalidate inventory at finality under the same property lock.
                # Stale external observations must not discard genuine Pay evidence.
                inventory=c.execute("""SELECT h.unit_id,lower(h.period),upper(h.period),
                    h.units,p.capacity,p.status,u.quantity FROM bnb_hold h
                    JOIN bnb_property p ON p.id=h.property_id
                    LEFT JOIN bnb_unit u ON u.id=h.unit_id AND u.property_id=p.id
                    WHERE h.id=%s""",(record[12],)).fetchone()
                if not inventory or inventory[5]!="published":
                    viable=False
                else:
                    unit,left,right,quantity,property_capacity,_,unit_capacity=inventory
                    capacity=property_capacity if unit is None else unit_capacity
                    try:
                        used=occupancy_in_window(c,ref[0],unit,left,right)
                    except HTTPException as error:
                        if error.detail!="CALENDAR_SYNC_STALE":raise
                        used=None
                    viable=(capacity is not None and used is not None and
                            quantity<=used<=capacity and right>datetime.now(timezone.utc) and (replacement or record[14]>datetime.now(timezone.utc)))
            if replacement and not viable:
                raise HTTPException(409,"PAY_REPLACEMENT_INVENTORY_OR_AUTHORITY_INVALID")
            next_state="finalized" if viable else "recovery_required"
            c.execute("""INSERT INTO bnb_pay_finality_event
                (issuer,jti,pay_payment_id,pay_invoice_id,reservation_id,
                 receipt_hash,chain_id,finality)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s)""",
                (proof["iss"],proof["jti"],payload.pay_payment_id,payload.pay_invoice_id,
                 payload.reservation_id,payload.receipt_hash,payload.chain_id,payload.finality))
            c.execute("""UPDATE bnb_pay_intent SET state=%s,pay_payment_id=%s,receipt_hash=%s
                WHERE id=%s""",(next_state,payload.pay_payment_id,payload.receipt_hash,
                               payload.intent_id))
            if viable:
                c.execute("UPDATE bnb_hold SET status='confirmed' WHERE id=%s",(record[12],))
                c.execute("""UPDATE bnb_reservation SET status='confirmed',pay_proof_id=%s
                    WHERE id=%s""",(payload.pay_payment_id,payload.reservation_id))
            else:
                c.execute("""UPDATE bnb_reservation SET status='recovery_required'
                    WHERE id=%s AND status='payment_pending'""",(payload.reservation_id,))
            c.execute("""INSERT INTO bnb_outbox(id,event_type,payload)
                VALUES (%s,%s,%s::jsonb)""",(uuid4(),"bnb.pay."+next_state,
                    json.dumps({"reservation_id":str(payload.reservation_id),
                                "payment_id":payload.pay_payment_id})))
    return {"state":next_state,"confirmed":viable,"replayed":False}


class PayFailureInput(BaseModel):
    reservation_id: UUID
    pay_invoice_id: str=Field(min_length=3,max_length=200)
    pay_attempt_id: str=Field(min_length=3,max_length=200)
    failure_code: str=Field(pattern="^(declined|provider_unavailable|settlement_failed|reorg|finality_revoked)$")


@app.post("/v1/bnb/internal/pay/failures",status_code=202)
def ingest_pay_failure(payload:PayFailureInput,x_pay_authority_proof:str|None=Header(None)):
    proof=financial_claim(payload,x_pay_authority_proof,"failure")
    if proof.get("pay_attempt_id")!=payload.pay_attempt_id or (
        proof.get("failure_code")!=payload.failure_code):
        raise HTTPException(403,"PAY_FAILURE_DOMAIN_MISMATCH")
    with db() as c:
        with c.transaction():
            ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",
                          (payload.reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"RESERVATION_NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            row=c.execute("""SELECT i.pay_invoice_id,i.state,r.status,i.pay_payment_id,i.receipt_hash,i.chain_id,i.asset
                FROM bnb_pay_intent i JOIN bnb_reservation r ON r.id=i.reservation_id
                WHERE i.reservation_id=%s FOR UPDATE OF i,r""",
                (payload.reservation_id,)).fetchone()
            if not row or row[0]!=payload.pay_invoice_id:
                raise HTTPException(404,"PAY_INVOICE_NOT_FOUND")
            digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
            prior=c.execute("""SELECT reservation_id,pay_invoice_id,failure_code,digest
                FROM bnb_pay_failure_event WHERE pay_attempt_id=%s""",
                (payload.pay_attempt_id,)).fetchone()
            if prior:
                if prior!=(payload.reservation_id,payload.pay_invoice_id,
                          payload.failure_code,digest):
                    raise HTTPException(409,"PAY_FAILURE_REPLAY_CONFLICT")
                return {"state":row[1],"replayed":True,"confirmed":row[2]=="confirmed"}
            reversal=payload.failure_code in ("reorg","finality_revoked")
            if row[3] or row[1]=="finalized" or row[2]=="confirmed":
                if (not reversal or proof.get("canonical_finality_revocation_verified") is not True or
                    proof.get("original_pay_invoice_id")!=payload.pay_invoice_id or
                    not row[3] or not row[4] or
                    proof.get("original_pay_payment_id")!=row[3] or
                    proof.get("original_receipt_hash")!=row[4] or
                    proof.get("chain_id")!=row[5] or proof.get("asset")!=row[6]):
                    raise HTTPException(409,"FINALIZED_PAYMENT_REQUIRES_PAY_RECOVERY")
                if _release_contract is not None:
                    from production import load_activation_network
                    network=load_activation_network()
                    if not network or proof.get("genesis_hash")!=network.get("genesis_hash") or row[5]!=network.get("chain_id"):
                        raise HTTPException(403,"PAY_RECOVERY_NETWORK_MISMATCH")
            if row[2] not in ("payment_pending","confirmed","recovery_required"):
                raise HTTPException(409,"PAY_RECOVERY_RESERVATION_TERMINAL")
            if c.execute("""SELECT 1 FROM bnb_pay_failure_event WHERE issuer=%s AND jti=%s""",
                         (proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"PAY_FAILURE_JTI_REUSED")
            c.execute("""INSERT INTO bnb_pay_failure_event
                (issuer,jti,pay_attempt_id,reservation_id,pay_invoice_id,failure_code,digest)
                VALUES (%s,%s,%s,%s,%s,%s,%s)""",
                (proof["iss"],proof["jti"],payload.pay_attempt_id,
                 payload.reservation_id,payload.pay_invoice_id,payload.failure_code,digest))
            c.execute("""UPDATE bnb_pay_intent SET state='recovery_required'
                WHERE reservation_id=%s""",(payload.reservation_id,))
            c.execute("""UPDATE bnb_reservation SET status='recovery_required'
                WHERE id=%s AND status IN ('payment_pending','confirmed')""",
                (payload.reservation_id,))
            # Preserve the confirmed hold as an inventory fence until Pay and
            # independent dispute/recovery authority reconcile the reorganization.
            # Do not reopen availability on an unfinalized reversal.
            c.execute("""INSERT INTO bnb_outbox(id,event_type,payload)
                VALUES (%s,'bnb.pay.failure_requires_reconciliation',%s::jsonb)""",
                (uuid4(),json.dumps({"reservation_id":str(payload.reservation_id),
                    "pay_attempt_id":payload.pay_attempt_id,
                    "failure_code":payload.failure_code})))
    return {"state":"recovery_required","replayed":False,"confirmed":False}


class SettlementSplitInput(BaseModel):
    reservation_id: UUID
    pay_payment_id: str=Field(min_length=3,max_length=200)
    canonical_split_id: str=Field(min_length=3,max_length=200)
    chain_id: int=Field(gt=0,strict=True)
    asset: str=Field(min_length=1,max_length=120)
    captured_amount: str=Field(pattern=r"^[1-9][0-9]{0,76}$")
    host_recipient: str=Field(min_length=3,max_length=200)
    platform_recipient: str=Field(min_length=3,max_length=200)
    developer_recipient: str=Field(min_length=3,max_length=200)
    host_amount: str=Field(pattern=r"^(0|[1-9][0-9]{0,76})$")
    platform_amount: str=Field(pattern=r"^(0|[1-9][0-9]{0,76})$")
    developer_amount: str=Field(pattern=r"^(0|[1-9][0-9]{0,76})$")
    retained_amount: str=Field(pattern=r"^(0|[1-9][0-9]{0,76})$")
    policy_version: str=Field(min_length=1,max_length=100)


class PayDisbursementInput(BaseModel):
    reservation_id: UUID
    pay_operation_id: str=Field(min_length=3,max_length=200)
    kind: str=Field(pattern="^(refund|host|platform|developer|retained)$")
    recipient: str=Field(min_length=3,max_length=200)
    amount: str=Field(pattern=r"^[1-9][0-9]{0,76}$")
    chain_id: int=Field(gt=0,strict=True)
    asset: str=Field(min_length=1,max_length=120)
    policy_version: str=Field(min_length=1,max_length=100)
    state: str=Field(pattern="^(reserved|finalized|failed)$")
    event_id: str=Field(min_length=3,max_length=200)
    receipt_hash: str|None=Field(default=None,min_length=32,max_length=200)


def financial_claim(payload,token,action):
    proof=signed_pay_claim(token,action,payload)
    if proof.get("settlement_authority")!="420Pay" or proof.get("economic_event_verified") is not True:
        raise HTTPException(403,"PAY_SETTLEMENT_AUTHORITY_REQUIRED")
    return proof


@app.post("/v1/bnb/internal/pay/settlement-splits",status_code=202)
def ingest_settlement_split(payload:SettlementSplitInput,x_pay_authority_proof:str|None=Header(None)):
    """Immutable Pay-authorized economic allocations, without BnB custody."""
    proof=financial_claim(payload,x_pay_authority_proof,"settlement-split")
    amount=int(payload.captured_amount)
    components=(int(payload.host_amount),int(payload.platform_amount),
                int(payload.developer_amount),int(payload.retained_amount))
    if sum(components)!=amount:raise HTTPException(422,"SPLIT_NOT_CONSERVED")
    if (proof.get("payment_id")!=payload.pay_payment_id or
        proof.get("chain_id")!=payload.chain_id or proof.get("asset")!=payload.asset or
        proof.get("canonical_split_id")!=payload.canonical_split_id or
        proof.get("policy_version")!=payload.policy_version or
        proof.get("developer_recipient_approved") is not True):
        raise HTTPException(403,"PAY_SPLIT_DOMAIN_MISMATCH")
    with db() as c:
        with c.transaction():
            ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",
                          (payload.reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"RESERVATION_NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            item=c.execute("""SELECT r.status,i.pay_payment_id,i.chain_id,i.asset,
                i.asset_amount,i.merchant_id,i.payout_controller,i.state
                FROM bnb_reservation r JOIN bnb_pay_intent i ON i.reservation_id=r.id
                WHERE r.id=%s FOR UPDATE OF r,i""",(payload.reservation_id,)).fetchone()
            if not item or item[0]!="confirmed" or item[7]!="finalized":
                raise HTTPException(409,"PAY_NOT_FINALIZED")
            if (item[1]!=payload.pay_payment_id or item[2]!=payload.chain_id or
                item[3]!=payload.asset or int(item[4])!=amount):
                raise HTTPException(409,"CAPTURE_MISMATCH")
            quote_id=c.execute("SELECT quote_id FROM bnb_reservation WHERE id=%s",(payload.reservation_id,)).fetchone()[0]
            terms,sha=economic_quote.terms_for(c,quote_id)
            if terms:
                a=terms["allocations"]
                if (proof.get("economic_quote_sha256")!=sha or payload.policy_version!=terms["compensation_policy_version"] or
                    tuple(components)!=tuple(int(a[k]["amount"]) for k in ("host","platform","developer","tax")) or
                    (payload.host_recipient,payload.platform_recipient,payload.developer_recipient)!=tuple(a[k]["recipient"] for k in ("host","platform","developer"))):
                    economic_quote.invalid()
            elif _release_contract is not None:economic_quote.invalid()
            if _release_contract is not None:
                invoice_id=c.execute("SELECT pay_invoice_id FROM bnb_pay_intent WHERE reservation_id=%s",(payload.reservation_id,)).fetchone()[0]
                economic_quote.require_canonical_settlement(terms,sha,payload,proof,invoice_id,item[1])
            previous=c.execute("""SELECT canonical_split_id,host_amount,platform_amount,
                developer_amount,retained_amount,host_recipient,platform_recipient,
                developer_recipient,policy_version FROM bnb_settlement_split
                WHERE reservation_id=%s""",(payload.reservation_id,)).fetchone()
            values=(payload.canonical_split_id,*components[:3],components[3],
                    payload.host_recipient,payload.platform_recipient,
                    payload.developer_recipient,payload.policy_version)
            if previous:
                if tuple(previous)!=values:raise HTTPException(409,"SPLIT_REPLAY_CONFLICT")
                return {"state":"recorded","replayed":True,"custody":False}
            c.execute("""INSERT INTO bnb_settlement_split
                (reservation_id,pay_payment_id,chain_id,asset,captured_amount,
                 host_recipient,platform_recipient,developer_recipient,
                 host_amount,platform_amount,developer_amount,retained_amount,
                 policy_version,canonical_split_id)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)""",
                (payload.reservation_id,payload.pay_payment_id,payload.chain_id,
                 payload.asset,amount,payload.host_recipient,payload.platform_recipient,
                 payload.developer_recipient,*components,payload.policy_version,
                 payload.canonical_split_id))
    return {"state":"recorded","replayed":False,"custody":False}


@app.post("/v1/bnb/internal/pay/disbursements",status_code=202)
def ingest_pay_disbursement(payload:PayDisbursementInput,
                            x_pay_authority_proof:str|None=Header(None)):
    """Pay alone authorizes economic reservations and terminal disbursements."""
    proof=financial_claim(payload,x_pay_authority_proof,"disbursement")
    if (proof.get("pay_operation_id")!=payload.pay_operation_id or
        proof.get("pay_event_id")!=payload.event_id or
        proof.get("chain_id")!=payload.chain_id or
        proof.get("asset")!=payload.asset or
        proof.get("policy_version")!=payload.policy_version or
        proof.get("pay_beneficiary_verified") is not True):
        raise HTTPException(403,"PAY_DISBURSEMENT_DOMAIN_MISMATCH")
    if payload.state=="finalized" and (not payload.receipt_hash or
        proof.get("receipt_finalized") is not True):
        raise HTTPException(403,"DISBURSEMENT_FINALITY_REQUIRED")
    if payload.state!="finalized" and payload.receipt_hash:
        raise HTTPException(422,"UNFINALIZED_RECEIPT")
    digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
    with db() as c:
        with c.transaction():
            ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",
                          (payload.reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"RESERVATION_NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            split=c.execute("""SELECT captured_amount,host_amount,platform_amount,
                developer_amount,retained_amount,host_recipient,platform_recipient,
                developer_recipient,chain_id,asset,policy_version
                FROM bnb_settlement_split WHERE reservation_id=%s FOR UPDATE""",
                (payload.reservation_id,)).fetchone()
            if not split:raise HTTPException(409,"SPLIT_NOT_AUTHORIZED")
            quote_id=c.execute("SELECT quote_id FROM bnb_reservation WHERE id=%s",(payload.reservation_id,)).fetchone()[0]
            terms,sha=economic_quote.terms_for(c,quote_id)
            if _release_contract is not None:
                economic_quote.require_disbursement_authority(terms,sha,payload,proof,split[0])
                identity=c.execute("SELECT pay_invoice_id,pay_payment_id FROM bnb_pay_intent WHERE reservation_id=%s",(payload.reservation_id,)).fetchone()
                if not identity: economic_quote.invalid()
                if payload.state!="failed":
                    economic_quote.require_canonical_settlement(terms,sha,payload,proof,*identity)
            # Pay-signed financial instructions remain authoritative, but BnB
            # must not admit fresh non-refund liability while a booking's
            # canonical Pay finality is under dispute/reorganization recovery.
            financial_state=c.execute("""SELECT r.status,i.state
                FROM bnb_reservation r JOIN bnb_pay_intent i
                  ON i.reservation_id=r.id
                WHERE r.id=%s FOR UPDATE OF r,i""",
                (payload.reservation_id,)).fetchone()
            if (not financial_state or
                financial_state!=("confirmed","finalized")):
                if payload.kind!="refund" and payload.state!="failed":
                    raise HTTPException(409,"PAY_RECOVERY_PAYOUT_FROZEN")
                if payload.kind=="refund" and proof.get("pay_recovery_refund_approved") is not True:
                    raise HTTPException(403,"PAY_RECOVERY_REFUND_AUTHORITY_REQUIRED")
            active_case=c.execute("""SELECT 1 FROM (
                SELECT DISTINCT ON (case_id) case_id,event_state,resolution,
                    payout_release_authorized
                FROM bnb_pay_case_event WHERE reservation_id=%s
                ORDER BY case_id,revision DESC
                ) latest WHERE NOT (event_state='resolved'
                       AND payout_release_authorized) LIMIT 1""",
                (payload.reservation_id,)).fetchone()
            if active_case and payload.kind!="refund" and payload.state!="failed":
                raise HTTPException(409,"PAY_DISPUTE_PAYOUT_FROZEN")
            if (split[8]!=payload.chain_id or split[9]!=payload.asset or
                split[10]!=payload.policy_version):
                raise HTTPException(409,"DISBURSEMENT_ASSET_POLICY_MISMATCH")
            if payload.kind=="host" and payload.state!="failed":
                checkout=c.execute("""SELECT upper(h.period) FROM bnb_reservation r
                    JOIN bnb_hold h ON h.id=r.hold_id WHERE r.id=%s""",
                    (payload.reservation_id,)).fetchone()
                if (not checkout or checkout[0]>datetime.now(timezone.utc) or
                    proof.get("fulfillment_verified") is not True or
                    proof.get("dispute_window_complete") is not True or
                    proof.get("payout_controller_approved") is not True):
                    raise HTTPException(409,"HOST_PAYOUT_NOT_ELIGIBLE")
            if payload.kind in ("host","platform","developer"):
                dest={"host":split[5],"platform":split[6],"developer":split[7]}[payload.kind]
                if payload.recipient!=dest:raise HTTPException(403,"PAYOUT_BENEFICIARY_MISMATCH")
            elif payload.kind=="refund":
                payer=c.execute("""SELECT i.requester,i.pay_invoice_id,i.pay_payment_id
                    FROM bnb_pay_intent i WHERE i.reservation_id=%s FOR UPDATE""",
                    (payload.reservation_id,)).fetchone()
                if (not payer or not payer[2] or
                    proof.get("original_payer_refund") is not True or
                    proof.get("original_payer_subject")!=payer[0] or
                    proof.get("original_pay_invoice_id")!=payer[1] or
                    proof.get("original_pay_payment_id")!=payer[2] or
                    proof.get("refund_recipient")!=payload.recipient or
                    proof.get("original_payer_recipient_verified") is not True):
                    raise HTTPException(403,"ORIGINAL_PAYER_REFUND_REQUIRED")
            else:
                if terms and payload.recipient!=terms["allocations"]["tax"]["recipient"]:
                    raise HTTPException(403,"TAX_BENEFICIARY_MISMATCH")
                if proof.get("retained_distribution_approved") is not True:
                    raise HTTPException(403,"RETAINED_DISTRIBUTION_NOT_APPROVED")
            prior_event=c.execute("""SELECT event_digest FROM bnb_pay_disbursement_event
                WHERE issuer=%s AND jti=%s""",(proof["iss"],proof["jti"])).fetchone()
            if prior_event:
                if prior_event[0]!=digest:raise HTTPException(409,"PAY_EVENT_REPLAY_CONFLICT")
                return {"state":payload.state,"replayed":True,"custody":False}
            if c.execute("SELECT 1 FROM bnb_pay_disbursement_event WHERE event_id=%s",
                         (payload.event_id,)).fetchone():
                raise HTTPException(409,"PAY_EVENT_ID_REUSED")
            existing=c.execute("""SELECT kind,recipient,amount,state,chain_id,asset,policy_version,reservation_id
                FROM bnb_pay_disbursement WHERE pay_operation_id=%s FOR UPDATE""",
                (payload.pay_operation_id,)).fetchone()
            amount=int(payload.amount)
            refund_allocation=None
            if terms and payload.kind=="refund":
                policy=c.execute("SELECT policy_snapshot FROM bnb_price_quote WHERE id=%s",(quote_id,)).fetchone()[0]["cancellation_policy"]
                refund_allocation=economic_quote.refund_allocations(terms,proof,sha,amount,policy)
                if existing:
                    frozen=c.execute("SELECT allocations FROM bnb_refund_allocation WHERE pay_operation_id=%s",(payload.pay_operation_id,)).fetchone()
                    if not frozen or frozen[0]!=refund_allocation:economic_quote.invalid()
            if existing:
                if (existing[0]!=payload.kind or existing[1]!=payload.recipient or
                    existing[2]!=amount or existing[4]!=payload.chain_id or
                    existing[5]!=payload.asset or existing[6]!=payload.policy_version or
                    existing[7]!=payload.reservation_id):
                    raise HTTPException(409,"PAY_OPERATION_MUTATED")
                if existing[3]=="finalized" or (existing[3]=="failed" and
                    payload.state!="failed"):
                    raise HTTPException(409,"PAY_OPERATION_TERMINAL")
                if existing[3]=="reserved" and payload.state=="reserved":
                    raise HTTPException(409,"DUPLICATE_ECONOMIC_RESERVATION")
            else:
                if payload.state!="reserved":
                    raise HTTPException(409,"UNKNOWN_DISBURSEMENT")
                c.execute("""INSERT INTO bnb_pay_disbursement
                    (id,reservation_id,kind,pay_operation_id,recipient,amount,
                     chain_id,asset,state,policy_version)
                    VALUES (%s,%s,%s,%s,%s,%s,%s,%s,'reserved',%s)""",
                    (uuid4(),payload.reservation_id,payload.kind,
                     payload.pay_operation_id,payload.recipient,amount,
                     payload.chain_id,payload.asset,payload.policy_version))
            if refund_allocation is not None and not existing:
                c.execute("INSERT INTO bnb_refund_allocation(pay_operation_id,reservation_id,quote_sha256,allocations) VALUES (%s,%s,%s,%s::jsonb)",(payload.pay_operation_id,payload.reservation_id,sha,json.dumps(refund_allocation)))
            if payload.receipt_hash:
                c.execute("SELECT pg_advisory_xact_lock(hashtextextended(%s, 13))",(payload.receipt_hash,))
            if payload.receipt_hash and c.execute("""SELECT 1 FROM bnb_pay_disbursement
                WHERE pay_receipt_hash=%s AND pay_operation_id!=%s""",
                (payload.receipt_hash,payload.pay_operation_id)).fetchone():
                raise HTTPException(409,"PAY_RECEIPT_REUSED")
            if existing and payload.state!=existing[3]:
                c.execute("""UPDATE bnb_pay_disbursement SET state=%s,pay_event_id=%s,
                    pay_receipt_hash=%s,updated_at=now() WHERE pay_operation_id=%s""",
                    (payload.state,payload.event_id,payload.receipt_hash,
                     payload.pay_operation_id))
            usage=c.execute("""SELECT kind,COALESCE(sum(amount),0) FROM bnb_pay_disbursement
                WHERE reservation_id=%s AND state IN ('reserved','finalized')
                GROUP BY kind""",(payload.reservation_id,)).fetchall()
            used=dict(usage)
            if terms:economic_quote.refund_usage(c,payload.reservation_id,terms,used)
            if sum(used.values())>split[0]:
                raise HTTPException(409,"OVERALLOCATED_CAPTURE")
            limits={"host":split[1],"platform":split[2],"developer":split[3],"retained":split[4]}
            if any(used.get(k,0)>v for k,v in limits.items()):
                raise HTTPException(409,"PAYOUT_SHARE_EXCEEDED")
            c.execute("""INSERT INTO bnb_pay_disbursement_event
                (issuer,jti,pay_operation_id,event_id,event_digest,state)
                VALUES (%s,%s,%s,%s,%s,%s)""",
                (proof["iss"],proof["jti"],payload.pay_operation_id,
                 payload.event_id,digest,payload.state))
    return {"state":payload.state,"replayed":False,"custody":False}


@app.get("/v1/bnb/reservations/{reservation_id}/settlement")
def read_settlement_projection(reservation_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT r.guest_subject,p.host_subject,s.captured_amount,
            s.asset,s.chain_id,s.host_amount,s.platform_amount,s.developer_amount,r.status
            FROM bnb_reservation r JOIN bnb_property p ON p.id=r.property_id
            LEFT JOIN bnb_settlement_split s ON s.reservation_id=r.id
            WHERE r.id=%s""",(reservation_id,)).fetchone()
        if not row or actor not in (row[0],row[1]):raise HTTPException(404,"NOT_FOUND")
        ops=c.execute("""SELECT kind,amount,state FROM bnb_pay_disbursement
            WHERE reservation_id=%s ORDER BY created_at""",(reservation_id,)).fetchall()
        active_case=c.execute("""SELECT 1 FROM (
            SELECT DISTINCT ON (case_id) case_id,event_state,payout_release_authorized
            FROM bnb_pay_case_event WHERE reservation_id=%s
            ORDER BY case_id,revision DESC
            ) latest WHERE NOT (event_state='resolved' AND payout_release_authorized)
            LIMIT 1""",(reservation_id,)).fetchone()
    pending=sum(int(x[1]) for x in ops if x[2]=="reserved")
    paid=sum(int(x[1]) for x in ops if x[2]=="finalized")
    captured=int(row[2]) if row[2] is not None else 0
    return {"reservation_id":str(reservation_id),"asset":row[3],"chain_id":row[4],
            "captured_amount":str(captured),"reserved_amount":str(pending),
            "finalized_amount":str(paid),
            "remaining_liability":str(captured-pending-paid),
            "reservation_status":row[8],
            "recovery_required":row[8]=="recovery_required",
            "capture_requires_reconciliation":row[8]=="recovery_required",
            "payout_suspended":row[8]!="confirmed" or bool(active_case),
            "refunded_amount":str(sum(int(x[1]) for x in ops if x[0]=="refund" and x[2]=="finalized")),
            "disbursements":[{"kind":k,"amount":str(a),"state":state} for k,a,state in ops],
            "canonical_pay_source":True,"bnb_custody":False,
            "available_funds":None,"funding_verified_by_bnb":False,
            "accounting_only":True}


@app.post("/v1/bnb/reservations/{reservation_id}/expire")
def expire_payment_pending_reservation(reservation_id:UUID,
                                       authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",
                          (reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"NOT_FOUND")
            host=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s FOR UPDATE",
                           (ref[0],)).fetchone()
            row=c.execute("""SELECT r.hold_id,r.guest_subject,r.status,r.pay_proof_id,
                h.expires_at FROM bnb_reservation r
                JOIN bnb_hold h ON h.id=r.hold_id
                WHERE r.id=%s FOR UPDATE OF r,h""",(reservation_id,)).fetchone()
            if actor not in (row[1],host[0]):raise HTTPException(404,"NOT_FOUND")
            if row[2]=="expired":return {"id":str(reservation_id),"state":"expired",
                                         "confirmed":False}
            if row[2]!="payment_pending" or row[3] is not None:
                raise HTTPException(409,"PAY_FINALITY_RECONCILIATION_REQUIRED")
            if row[4]>datetime.now(timezone.utc):
                raise HTTPException(409,"PAYMENT_DEADLINE_NOT_REACHED")
            c.execute("UPDATE bnb_reservation SET status='expired' WHERE id=%s",
                      (reservation_id,))
            c.execute("""UPDATE bnb_hold SET status='expired'
                WHERE id=%s AND status='held'""",(row[0],))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.reservation.expired',%s)""",
                (uuid4(),actor,ref[0]))
    return {"id":str(reservation_id),"state":"expired","confirmed":False}


@app.post("/v1/bnb/reservations/{reservation_id}/cancel")
def cancel_pending_reservation(reservation_id:UUID,authorization:str|None=Header(None)):
    """Pre-payment cancellation only; canonical funded refunds require 420Pay."""
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",
                          (reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"NOT_FOUND")
            prop=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s FOR UPDATE",
                           (ref[0],)).fetchone()
            row=c.execute("""SELECT hold_id,guest_subject,status,booking_request_id
                FROM bnb_reservation WHERE id=%s FOR UPDATE""",(reservation_id,)).fetchone()
            if actor not in (row[1],prop[0]):raise HTTPException(404,"NOT_FOUND")
            if row[2]=="cancelled":return {"id":str(reservation_id),"state":"cancelled",
                                            "refund_status":"not_applicable"}
            if row[2]!="payment_pending":
                raise HTTPException(409,"CANONICAL_PAY_CANCELLATION_REQUIRED")
            c.execute("UPDATE bnb_reservation SET status='cancelled' WHERE id=%s",
                      (reservation_id,))
            c.execute("""UPDATE bnb_hold SET status='cancelled'
                WHERE id=%s AND status='held'""",(row[0],))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.reservation.prepayment_cancelled',%s)""",
                (uuid4(),actor,ref[0]))
    return {"id":str(reservation_id),"state":"cancelled",
            "refund_status":"not_applicable","confirmed":False}


class ReservationReplaceInput(BaseModel):
    new_quote_id: UUID
    request_type: str=Field(pattern="^(request|instant)$")


@app.post("/v1/bnb/reservations/{reservation_id}/replace",status_code=201)
def replace_pending_reservation(reservation_id:UUID,payload:ReservationReplaceInput,
    idempotency_key:str=Header(min_length=8,max_length=128),
    authorization:str|None=Header(None)):
    require_capability("reservation_requests")
    """Atomic consented prepayment replacement; never rewrite frozen terms."""
    _session_proof=session_proof(authorization)
    guest=_session_proof["subject"]
    digest=hashlib.sha256(json.dumps({"original":str(reservation_id),
        "quote":str(payload.new_quote_id),"type":payload.request_type},
        sort_keys=True).encode()).hexdigest()
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            source=c.execute("""SELECT property_id FROM bnb_reservation WHERE id=%s""",
                             (reservation_id,)).fetchone()
            if not source:raise HTTPException(404,"NOT_FOUND")
            prop=c.execute("""SELECT host_subject,status,capacity FROM bnb_property
                WHERE id=%s FOR UPDATE""",(source[0],)).fetchone()
            if not prop or prop[1]!="published":raise HTTPException(409,"LISTING_NOT_PUBLISHED")
            property_authority.require_current(c,source[0])
            prior=c.execute("""SELECT digest,result FROM bnb_request_dedupe
                WHERE actor=%s AND operation='reservation_replace' AND key=%s FOR UPDATE""",
                (guest,idempotency_key)).fetchone()
            if prior:
                if prior[0]!=digest:raise HTTPException(409,"IDEMPOTENCY_CONFLICT")
                return prior[1]
            old=c.execute("""SELECT hold_id,guest_subject,status,pay_proof_id
                FROM bnb_reservation WHERE id=%s FOR UPDATE""",(reservation_id,)).fetchone()
            if not old or old[1]!=guest:raise HTTPException(404,"NOT_FOUND")
            if old[2]!="payment_pending" or old[3] is not None:
                raise HTTPException(409,"PAY_FINALITY_RECONCILIATION_REQUIRED")
            previous=c.execute("""SELECT status,expires_at FROM bnb_hold
                WHERE id=%s FOR UPDATE""",(old[0],)).fetchone()
            if previous[0]!="held" or previous[1]<=datetime.now(timezone.utc):
                raise HTTPException(409,"ORIGINAL_HOLD_INACTIVE")
            quote=c.execute("""SELECT guest_subject,property_id,unit_id,
                lower(period),upper(period),quantity,status,expires_at,
                policy_snapshot,calculation FROM bnb_price_quote WHERE id=%s FOR UPDATE""",
                (payload.new_quote_id,)).fetchone()
            now=datetime.now(timezone.utc)
            if not quote or quote[0]!=guest or quote[1]!=source[0]:
                raise HTTPException(404,"NEW_QUOTE_NOT_FOUND")
            if quote[6]!="issued" or quote[7]<=now:
                raise HTTPException(409,"NEW_QUOTE_EXPIRED_OR_REVOKED")
            economic_quote.require_current(c,payload.new_quote_id,required=_release_contract is not None)
            if c.execute("SELECT 1 FROM bnb_hold WHERE quote_id=%s LIMIT 1",
                         (payload.new_quote_id,)).fetchone():
                raise HTTPException(409,"NEW_QUOTE_ALREADY_USED")
            enabled=c.execute("SELECT instant_enabled FROM bnb_booking_policy WHERE property_id=%s",
                              (source[0],)).fetchone()
            if payload.request_type=="instant" and (not enabled or not enabled[0]):
                raise HTTPException(403,"INSTANT_BOOK_NOT_ENABLED")
            cap=prop[2]
            if quote[2] is not None:
                unit=c.execute("""SELECT quantity FROM bnb_unit
                    WHERE id=%s AND property_id=%s""",(quote[2],source[0])).fetchone()
                if not unit:raise HTTPException(404,"UNIT_NOT_FOUND")
                cap=unit[0]
            elif c.execute("SELECT 1 FROM bnb_unit WHERE property_id=%s LIMIT 1",
                           (source[0],)).fetchone():
                raise HTTPException(422,"UNIT_SELECTION_REQUIRED")
            c.execute("UPDATE bnb_hold SET status='cancelled' WHERE id=%s",(old[0],))
            used=occupancy_in_window(c,source[0],quote[2],
                                     quote[3],quote[4])
            if used is None or used+quote[5]>cap:
                raise HTTPException(409,"REPLACEMENT_CAPACITY_EXHAUSTED")
            expiry=min(now+timedelta(minutes=10),quote[7])
            if expiry<=now:raise HTTPException(409,"REPLACEMENT_DEADLINE_EXPIRED")
            hold_id=uuid4()
            frozen=json.dumps(quote[8],sort_keys=True,separators=(",",":"))
            c.execute("""INSERT INTO bnb_hold(id,property_id,unit_id,guest_subject,
                period,units,status,expires_at,quote_total_minor,policy_snapshot,quote_id)
                VALUES (%s,%s,%s,%s,tstzrange(%s,%s,'[)'),%s,'held',%s,%s,%s,%s)""",
                (hold_id,source[0],quote[2],guest,quote[3],quote[4],
                 quote[5],expiry,quote[9]["total_minor"],frozen,payload.new_quote_id))
            c.execute("UPDATE bnb_reservation SET status='cancelled' WHERE id=%s",
                      (reservation_id,))
            request_id=uuid4()
            state="accepted" if payload.request_type=="instant" else "requested"
            c.execute("""INSERT INTO bnb_booking_request(id,hold_id,property_id,
                guest_subject,host_subject,request_type,state,deadline,expected_quote_id,decided_at)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)""",
                (request_id,hold_id,source[0],guest,prop[0],payload.request_type,
                 state,expiry,payload.new_quote_id,now if state=="accepted" else None))
            if state=="accepted":
                c.execute("""INSERT INTO bnb_reservation(id,hold_id,property_id,
                    guest_subject,status,booking_request_id,policy_snapshot,quote_id,booking_public_id)
                    VALUES (%s,%s,%s,%s,'payment_pending',%s,%s,%s,%s)""",
                    (uuid4(),hold_id,source[0],guest,request_id,frozen,
                     payload.new_quote_id,uuid4()))
            response={"replacement_request_id":str(request_id),
                      "hold_id":str(hold_id),"state":state,
                      "original_reservation_state":"cancelled",
                      "confirmed":False,"payment_status":"unavailable"}
            c.execute("""INSERT INTO bnb_request_dedupe(actor,operation,key,digest,result)
                VALUES (%s,'reservation_replace',%s,%s,%s::jsonb)""",
                (guest,idempotency_key,digest,json.dumps(response)))
            c.execute("""INSERT INTO bnb_outbox(id,event_type,payload)
                VALUES (%s,'bnb.booking.replacement_requested',%s::jsonb)""",
                (uuid4(),json.dumps({"reservation_id":str(reservation_id),
                 "replacement_request_id":str(request_id),"new_hold_id":str(hold_id)})))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.reservation.replaced_pre_payment',%s)""",
                (uuid4(),guest,source[0]))
    return response


@app.post("/v1/bnb/reservations/{reservation_id}/modify")
def modification_requires_new_quote(reservation_id:UUID,authorization:str|None=Header(None)):
    """Never mutate an accepted frozen stay or price in place."""
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT r.guest_subject,p.host_subject FROM bnb_reservation r
            JOIN bnb_property p ON p.id=r.property_id WHERE r.id=%s""",
            (reservation_id,)).fetchone()
    if not row or actor not in row:raise HTTPException(404,"NOT_FOUND")
    raise HTTPException(409,"NEW_QUOTE_AND_REQUEST_REQUIRED")


@app.get("/v1/bnb/reservations/{reservation_id}")
def read_booking_reservation(reservation_id:UUID,authorization:str|None=Header(None)):
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT r.guest_subject,p.host_subject,r.status,
            r.booking_request_id,r.policy_snapshot,r.booking_public_id FROM bnb_reservation r
            JOIN bnb_property p ON p.id=r.property_id WHERE r.id=%s""",
            (reservation_id,)).fetchone()
    if not row or actor not in (row[0],row[1]):raise HTTPException(404,"NOT_FOUND")
    return {"id":str(reservation_id),"booking_public_id":str(row[5]),
            "request_id":str(row[3]),"status":row[2],"confirmed":row[2]=="confirmed",
            "payment_status":"unavailable","policy_snapshot":row[4]}


@app.post("/v1/bnb/holds", status_code=201)
def hold(payload: HoldInput, idempotency_key: str = Header(min_length=8,max_length=128),
         authorization: str | None = Header(None)):
    require_capability("reservation_requests")
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    role="guest"
    if role!="guest": raise HTTPException(403,"FORBIDDEN")
    validate_window(payload.start,payload.end)
    digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            # Serialize all inventory mutations via property-scoped lock.
            property_row=c.execute("""SELECT capacity, nightly_minor, status FROM bnb_property
                WHERE id=%s FOR UPDATE""",(payload.property_id,)).fetchone()
            if not property_row or property_row[2]!="published":
                raise HTTPException(404,"NOT_FOUND")
            property_authority.require_current(c,payload.property_id)
            old=c.execute("""SELECT digest,result FROM bnb_request_dedupe
                WHERE actor=%s AND operation='hold' AND key=%s FOR UPDATE""",
                (subject,idempotency_key)).fetchone()
            if old:
                if old[0]!=digest:raise HTTPException(409,"IDEMPOTENCY_CONFLICT")
                cached=old[1]
                prior=c.execute("""SELECT status,expires_at FROM bnb_hold
                    WHERE id=%s AND guest_subject=%s""",
                    (cached["id"],subject)).fetchone()
                if not prior:raise HTTPException(409,"IDEMPOTENCY_RESOURCE_MISSING")
                if prior[0]=="held" and prior[1]<=datetime.now(timezone.utc):
                    return {**cached,"status":"expired","confirmed":False}
                if prior[0]=="cancelled":
                    return {**cached,"status":"cancelled","confirmed":False}
                return cached
            configured=c.execute("SELECT 1 FROM bnb_rate_plan WHERE property_id=%s",
                                 (payload.property_id,)).fetchone()
            if configured:
                if not payload.quote_id:raise HTTPException(422,"PRICE_QUOTE_REQUIRED")
                quote=c.execute("""SELECT guest_subject,unit_id,lower(period),upper(period),
                    quantity,expires_at,status,property_version,rate_version,
                    policy_snapshot,calculation FROM bnb_price_quote
                    WHERE id=%s AND property_id=%s FOR UPDATE""",
                    (payload.quote_id,payload.property_id)).fetchone()
                if not quote or quote[0]!=subject:raise HTTPException(404,"QUOTE_NOT_FOUND")
                if quote[5]<=datetime.now(timezone.utc) or quote[6]!="issued":
                    raise HTTPException(409,"QUOTE_EXPIRED_OR_REVOKED")
                economic_quote.require_current(c,payload.quote_id,required=_release_contract is not None)
                if (str(quote[1]) if quote[1] else None)!=payload.unit_id or (
                    quote[2]!=payload.start.astimezone(timezone.utc) or
                    quote[3]!=payload.end.astimezone(timezone.utc) or quote[4]!=payload.units
                ):raise HTTPException(409,"QUOTE_STAY_MISMATCH")
                if payload.policy_snapshot!=json.dumps(quote[9],sort_keys=True,separators=(",",":")):
                    raise HTTPException(409,"QUOTE_POLICY_SNAPSHOT_MISMATCH")
            elif payload.quote_id or _release_contract is not None:
                raise HTTPException(409,"QUOTE_NOT_CONFIGURED")
            unit_capacity=property_row[0]
            if payload.unit_id:
                unit=c.execute("""SELECT quantity FROM bnb_unit
                    WHERE property_id=%s AND id=%s""",
                    (payload.property_id,payload.unit_id)).fetchone()
                if not unit:raise HTTPException(404,"UNIT_NOT_FOUND")
                unit_capacity=unit[0]
            elif c.execute("SELECT 1 FROM bnb_unit WHERE property_id=%s LIMIT 1",
                           (payload.property_id,)).fetchone():
                raise HTTPException(422,"UNIT_SELECTION_REQUIRED")
            used=occupancy_in_window(c,payload.property_id,payload.unit_id,
                                      payload.start,payload.end)
            if used is None:
                raise HTTPException(409,"PROPERTY_BLOCKED")
            if used+payload.units>unit_capacity:
                raise HTTPException(409,"CAPACITY_EXHAUSTED")
            if configured and c.execute("SELECT 1 FROM bnb_hold WHERE quote_id=%s LIMIT 1",
                                        (payload.quote_id,)).fetchone():
                raise HTTPException(409,"QUOTE_ALREADY_CONSUMED")
            uid=uuid4()
            # Explicitly nonbinding quote; no payments permitted in this stage.
            policy=c.execute("SELECT timezone_id,min_nights FROM bnb_listing_policy WHERE property_id=%s",
                             (payload.property_id,)).fetchone()
            if policy:
                from zoneinfo import ZoneInfo
                nights=(payload.end.astimezone(ZoneInfo(policy[0])).date()-
                        payload.start.astimezone(ZoneInfo(policy[0])).date()).days
                if nights<policy[1]:raise HTTPException(422,"MINIMUM_STAY_NOT_MET")
            else:
                nights=(payload.end.date()-payload.start.date()).days
            if nights<=0:raise HTTPException(422,"MINIMUM_NIGHTS")
            total=quote[10]["total_minor"] if configured else nights*property_row[1]*payload.units
            c.execute("""INSERT INTO bnb_hold
                (id,property_id,unit_id,guest_subject,period,units,status,expires_at,
                quote_total_minor,policy_snapshot,quote_id)
                VALUES (%s,%s,%s,%s,tstzrange(%s,%s,'[)'),%s,'held',now()+interval '15 minutes',%s,%s,%s)""",
                (uid,payload.property_id,payload.unit_id,subject,payload.start,payload.end,
                 payload.units,total,payload.policy_snapshot,payload.quote_id))
            result={"id":str(uid),"status":"held","total_minor":total,
                    "payment_status":"unavailable","confirmed":False}
            c.execute("""INSERT INTO bnb_request_dedupe(actor,operation,key,digest,result)
                VALUES (%s,'hold',%s,%s,%s::jsonb)""",
                (subject,idempotency_key,digest,json.dumps(result)))
            c.execute("INSERT INTO bnb_outbox(id,event_type,payload) VALUES (%s,%s,%s::jsonb)",
                      (uuid4(),"bnb.hold.created",json.dumps({"hold_id":str(uid)})))
            return result


@app.post("/v1/bnb/holds/{hold_id}/release")
def release_hold(hold_id:str,authorization:str|None=Header(None)):
    """Owner releases a nonbinding hold atomically; cannot cancel confirmed stays."""
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            ref=c.execute("SELECT property_id,guest_subject FROM bnb_hold WHERE id=%s",
                          (hold_id,)).fetchone()
            if not ref or ref[1]!=subject:raise HTTPException(404,"NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            row=c.execute("""SELECT status,expires_at FROM bnb_hold WHERE id=%s FOR UPDATE""",
                          (hold_id,)).fetchone()
            if c.execute("""SELECT 1 FROM bnb_booking_request
                WHERE hold_id=%s AND state IN ('requested','accepted') LIMIT 1""",
                (hold_id,)).fetchone():
                raise HTTPException(409,"BOOKING_REQUEST_MUST_BE_RESOLVED")
            if row[0]=="confirmed":raise HTTPException(409,"CONFIRMED_HOLD_PROTECTED")
            if row[0]=="cancelled":return {"id":hold_id,"status":"cancelled"}
            if row[0]!="held" or row[1]<=datetime.now(timezone.utc):
                raise HTTPException(409,"HOLD_NOT_ACTIVE")
            c.execute("UPDATE bnb_hold SET status='cancelled' WHERE id=%s",(hold_id,))
            c.execute("INSERT INTO bnb_audit(id,subject,action,resource_id) VALUES (%s,%s,%s,%s)",
                      (uuid4(),subject,"bnb.hold.released",ref[0]))
    return {"id":hold_id,"status":"cancelled"}


@app.get("/v1/bnb/holds/{hold_id}")
def get_hold(hold_id: str, authorization: str | None=Header(None)):
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        h=c.execute("SELECT guest_subject,status,expires_at FROM bnb_hold WHERE id=%s",
                    (hold_id,)).fetchone()
    if not h or h[0]!=subject:raise HTTPException(404,"NOT_FOUND")
    return {"id":hold_id,"status":("expired" if h[1]=="held" and h[2]<datetime.now(timezone.utc) else h[1])}


def booking_invoice_identifier(reservation_id,quote_id,grant):
    """Stable, domain-separated invoice identity; no guest or host secrets."""
    return "0x"+hashlib.sha256(
        ("420bnb.invoice.v1:"+str(grant.chain_id)+":"+grant.genesis_hash+
         ":"+str(reservation_id)+":"+str(quote_id)).encode("ascii")).hexdigest()


@app.get("/v1/bnb/reservations/{reservation_id}/merchant-invoice")
def merchant_invoice_request(reservation_id:UUID,authorization:str|None=Header(None)):
    """Host-only immutable invoice request; merchant publishes in canonical Pay."""
    grant=current_activation()
    if not grant.permits("test_asset_payments"):
        raise HTTPException(503,"PAYMENT_UNAVAILABLE")
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",(reservation_id,)).fetchone()
        if ref:
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            property_authority.require_current(c,ref[0])
        row=c.execute("""SELECT p.host_subject,r.guest_subject,r.status,r.quote_id,
            q.calculation,q.currency,h.status,h.expires_at,i.pay_invoice_id
            FROM bnb_reservation r JOIN bnb_property p ON p.id=r.property_id
            JOIN bnb_hold h ON h.id=r.hold_id JOIN bnb_price_quote q ON q.id=r.quote_id
            LEFT JOIN bnb_pay_intent i ON i.reservation_id=r.id WHERE r.id=%s""",
            (reservation_id,)).fetchone()
        if row and row[0]==actor and row[1]!=actor:
            economic_quote.require_current(c,row[3],required=_release_contract is not None)
            terms,sha=economic_quote.terms_for(c,row[3])
            quote_expiry=c.execute("SELECT expires_at FROM bnb_price_quote WHERE id=%s",(row[3],)).fetchone()[0]
    if not row or row[0]!=actor or row[1]==actor:
        raise HTTPException(404,"NOT_FOUND")
    now=datetime.now(timezone.utc)
    expiry=min(row[7],quote_expiry,now+timedelta(hours=1),datetime.fromtimestamp(grant.expires_at,timezone.utc))
    if row[2]!="payment_pending" or row[6]!="held" or expiry<=now or row[4]["total_minor"]<=0:
        raise HTTPException(409,"RESERVATION_NOT_PAYMENT_ELIGIBLE")
    return {"schema":"420.bnb.merchant-invoice.v1","reservation_id":str(reservation_id),
            "quote_id":str(row[3]),"invoice_id":booking_invoice_identifier(reservation_id,row[3],grant),
            "currency":row[5].strip(),"amount_minor":str(row[4]["total_minor"]),
            "expires_at":expiry.isoformat(),"chain_id":grant.chain_id,
            "mode":"single_use","acceptance":"finalized","already_bound":row[8] is not None,
            "merchant_console":"https://pay.420integrated.org/#business",
            "economic_quote_sha256":sha,"economic_authority":terms,"confirmed":False}


@app.post("/v1/bnb/payments/intents")
def payment_disabled(reservation_id:UUID|None=None,authorization:str|None=Header(None)):
    # Existing independently authorized Pay invoice only; never mint an invoice,
    # sign a transaction, or accept a client-provided destination or amount.
    grant=current_activation()
    if not grant.permits("test_asset_payments") or not grant.permits("booking_confirmation"):
        raise HTTPException(503,"PAYMENT_UNAVAILABLE")
    if reservation_id is None:
        raise HTTPException(422,"RESERVATION_REQUIRED")
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        ref=c.execute("SELECT property_id FROM bnb_reservation WHERE id=%s",(reservation_id,)).fetchone()
        if ref:
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            property_authority.require_current(c,ref[0])
        row=c.execute("""SELECT r.guest_subject,r.status,i.pay_invoice_id,i.state,
            i.chain_id,i.asset,i.pay_invoice_expires,h.status,h.expires_at
            FROM bnb_reservation r JOIN bnb_hold h ON h.id=r.hold_id
            LEFT JOIN bnb_pay_intent i ON i.reservation_id=r.id
            WHERE r.id=%s""",(reservation_id,)).fetchone()
        if row and row[0]==actor:
            quote_id=c.execute("SELECT quote_id FROM bnb_reservation WHERE id=%s",(reservation_id,)).fetchone()[0]
            economic_quote.require_current(c,quote_id,required=_release_contract is not None)
            terms,sha=economic_quote.terms_for(c,quote_id)
    if not row or row[0]!=actor:
        raise HTTPException(404,"NOT_FOUND")
    now=datetime.now(timezone.utc)
    if (row[1]!="payment_pending" or row[3]!="pending" or row[4]!=grant.chain_id
        or row[5] not in grant.test_assets or row[5]!="native:$420" or not row[6] or row[6]<=now
        or row[7]!="held" or row[8]<=now):
        raise HTTPException(409,"PAY_INVOICE_NOT_CHECKOUT_ELIGIBLE")
    import re
    if not isinstance(row[2],str) or not re.fullmatch(r"0x[0-9a-f]{64}",row[2]) or int(row[2],16)==0:
        raise HTTPException(409,"CANONICAL_INVOICE_ID_REQUIRED")
    from urllib.parse import urlencode
    # Canonical Pay hosted invoice grammar; Wallet performs review and signing.
    return {"checkout_url":"https://pay.420integrated.org/#pay?"+urlencode(
        {"v":"1","kind":"invoice","chain":grant.chain_id,"id":row[2]}),
        "reservation_id":str(reservation_id),"economic_quote_sha256":sha,"economic_authority":terms,"confirmed":False,
        "expires_at":min(row[6],row[8],datetime.fromtimestamp(grant.expires_at,timezone.utc)).isoformat()}


@app.post("/v1/bnb/account/session", status_code=201)
def establish_session(authorization: str | None = Header(None)):
    """Exchange independently signed Identity assertion for scoped local session."""
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(401,"UNAUTHORIZED")
    proof=verify_external_token(authorization[7:])
    sid=uuid4()
    with db() as c:
        with c.transaction():
            c.execute("""INSERT INTO bnb_account(subject) VALUES (%s)
                ON CONFLICT (subject) DO NOTHING""",(proof["subject"],))
            state=c.execute("SELECT state FROM bnb_account WHERE subject=%s FOR UPDATE",
                            (proof["subject"],)).fetchone()
            if not state or state[0]!="active":
                raise HTTPException(403,"ACCOUNT_DISABLED")
            if proof["expires_at"]<=datetime.now(timezone.utc):
                raise HTTPException(401,"SESSION_NOT_ACTIVE")
            existing=c.execute("""SELECT id,revoked_at,subject,recovery_epoch,expires_at FROM bnb_identity_session
                WHERE issuer=%s AND issuer_session_id=%s FOR UPDATE""",
                (proof["issuer"],proof["issuer_session_id"])).fetchone()
            if existing:
                # Never resurrect a revoked issuer session.
                if existing[1]:raise HTTPException(401,"SESSION_REVOKED")
                if existing[2]!=proof["subject"]:
                    raise HTTPException(401,"SESSION_SUBJECT_MISMATCH")
                epoch=c.execute("SELECT recovery_epoch FROM bnb_account WHERE subject=%s",(proof["subject"],)).fetchone()[0]
                if existing[3]!=epoch:
                    raise HTTPException(401,"SESSION_EPOCH_REVOKED")
                if existing[4]<=datetime.now(timezone.utc):
                    raise HTTPException(401,"SESSION_NOT_ACTIVE")
                sid=existing[0]
            else:
                c.execute("""INSERT INTO bnb_identity_session
                  (id,subject,issuer,issuer_session_id,expires_at)
                  VALUES (%s,%s,%s,%s,%s)""",
                  (sid,proof["subject"],proof["issuer"],proof["issuer_session_id"],proof["expires_at"]))
                c.execute("UPDATE bnb_identity_session SET recovery_epoch=(SELECT recovery_epoch FROM bnb_account WHERE subject=%s) WHERE id=%s",(proof["subject"],sid))
    return {"session_id":str(sid),"subject":proof["subject"],"expires_at":proof["expires_at"].isoformat(),
            "host_verified":False,"financial_permissions":[]}


@app.post("/v1/bnb/account/sessions/{session_id}/revoke")
def revoke_session(session_id: str,authorization: str | None = Header(None)):
    """Revocation may only be requested by the bearer of independent Identity proof."""
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(401,"UNAUTHORIZED")
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    proof=_session_proof
    with db() as c:
        fence_session(c,_session_proof)
        result=c.execute("""UPDATE bnb_identity_session SET revoked_at=now()
            WHERE id=%s AND subject=%s AND revoked_at IS NULL
              AND issuer=%s AND expires_at>now() RETURNING id""",
              (session_id,proof["subject"],proof["issuer"])).fetchone()
    if not result:raise HTTPException(404,"NOT_FOUND")
    return {"revoked":True}


@app.get("/v1/bnb/account/property/{property_id}/access")
def check_property_access(property_id: str,capability: str,
                          authorization: str | None = Header(None)):
    """Read-only property permission check; never grants ownership or payouts."""
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(401,"UNAUTHORIZED")
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    proof=verify_external_token(authorization[7:])
    if capability not in ("view_reservations","edit_calendar","edit_listing","handle_requests"):
        raise HTTPException(422,"INVALID_CAPABILITY")
    with db() as c:
        fence_session(c,_session_proof)
        active=c.execute("""SELECT 1 FROM bnb_identity_session WHERE
            issuer=%s AND issuer_session_id=%s AND subject=%s
            AND revoked_at IS NULL AND expires_at>now()""",
            (proof["issuer"],proof["issuer_session_id"],proof["subject"])).fetchone()
        if not active:raise HTTPException(401,"SESSION_NOT_ACTIVE")
        # A locally entered host_subject is an unverified claim, not authority.
        # Both owner and manager permissions require an independently reviewed,
        # currently valid property-control claim for the recorded controller.
        verified=c.execute("""SELECT 1 FROM bnb_property p JOIN bnb_property_claim pc
            ON pc.property_id=p.id AND pc.subject=p.host_subject
            WHERE p.id=%s AND pc.state='verified' AND pc.expires_at>now()
              AND pc.reviewed_at IS NOT NULL LIMIT 1""",(property_id,)).fetchone()
        if property_authority.required(c,property_id):
            verified=property_authority.eligible(c,property_id)
        host=c.execute("""SELECT 1 FROM bnb_property WHERE id=%s AND host_subject=%s""",
                       (property_id,proof["subject"])).fetchone() if verified else None
        delegated=c.execute("""SELECT 1 FROM bnb_property_grant WHERE property_id=%s
            AND grantee_subject=%s AND capability=%s AND revoked_at IS NULL AND expires_at>now()
            AND granted_by=(SELECT host_subject FROM bnb_property WHERE id=bnb_property_grant.property_id)""",
            (property_id,proof["subject"],capability)).fetchone() if verified else None
    return {"allowed":bool(host or delegated),"capability":capability,"property_id":property_id}


@app.post("/v1/bnb/account/recover")
def recover_account(authorization: str | None = Header(None),
                    x_recovery_proof: str | None = Header(None)):
    """Fresh separate recovery credential invalidates every old local session."""
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(401,"UNAUTHORIZED")
    identity=verify_external_token(authorization[7:])
    if not x_recovery_proof:
        raise HTTPException(401,"RECOVERY_PROOF_REQUIRED")
    claim=verify_authority(x_recovery_proof,"BNB_RECOVERY","account-recovery",identity["subject"])
    with db() as c:
        with c.transaction():
            state=c.execute("SELECT state FROM bnb_account WHERE subject=%s FOR UPDATE",
                            (identity["subject"],)).fetchone()
            if not state or state[0]!="active":
                raise HTTPException(403,"ACCOUNT_DISABLED")
            inserted=c.execute("""INSERT INTO bnb_authority_proof_used(authority,issuer,proof_jti,subject)
                  VALUES ('recovery',%s,%s,%s) ON CONFLICT DO NOTHING RETURNING proof_jti""",
                  (claim["iss"],claim["jti"],identity["subject"])).fetchone()
            if not inserted:
                raise HTTPException(409,"RECOVERY_PROOF_REPLAY")
            c.execute("UPDATE bnb_account SET recovery_epoch=recovery_epoch+1 WHERE subject=%s",
                      (identity["subject"],))
            c.execute("UPDATE bnb_identity_session SET revoked_at=now() WHERE subject=%s AND revoked_at IS NULL",
                      (identity["subject"],))
    return {"recovered":True,"sessions_revoked":True}


@app.post("/v1/bnb/account/properties/{property_id}/claims",status_code=202)
def submit_property_claim(property_id: str, authorization: str | None = Header(None),
                          x_property_proof: str | None = Header(None)):
    """Record external proof only; never auto-publish or grant financial rights."""
    _session_proof=session_proof(authorization)
    subject=_session_proof["subject"]
    if not x_property_proof:
        raise HTTPException(401,"PROPERTY_PROOF_REQUIRED")
    claim=verify_authority(x_property_proof,"BNB_PROPERTY","property-control",subject)
    if claim.get("property_id")!=property_id:
        raise HTTPException(403,"PROPERTY_MISMATCH")
    with db() as c:
        fence_session(c,_session_proof)
        with c.transaction():
            owner=c.execute("SELECT host_subject FROM bnb_property WHERE id=%s FOR UPDATE",
                            (property_id,)).fetchone()
            if not owner or owner[0]!=subject:
                raise HTTPException(404,"NOT_FOUND")
            used=c.execute("""INSERT INTO bnb_authority_proof_used(authority,issuer,proof_jti,subject)
               VALUES ('property',%s,%s,%s) ON CONFLICT DO NOTHING RETURNING proof_jti""",
               (claim["iss"],claim["jti"],subject)).fetchone()
            if not used:raise HTTPException(409,"PROPERTY_PROOF_REPLAY")
            c.execute("""INSERT INTO bnb_property_claim(property_id,subject,external_issuer,
                  external_claim_id,state,expires_at)
                  VALUES (%s,%s,%s,%s,'pending',to_timestamp(%s))""",
                  (property_id,subject,claim["iss"],claim["jti"],claim["exp"]))
    return {"status":"pending","published":False}



@app.get("/v1/bnb/reservations/{reservation_id}/orchestration")
def read_booking_orchestration(reservation_id:UUID,authorization:str|None=Header(None)):
    """Read-only authenticated saga projection; Pay/Wallet remain execution owners."""
    from booking_saga import project_saga
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT r.guest_subject,p.host_subject,r.status,h.status,
            i.state,i.pay_payment_id,s.captured_amount,s.host_amount,
            s.platform_amount,s.developer_amount,s.retained_amount
            FROM bnb_reservation r JOIN bnb_property p ON p.id=r.property_id
            JOIN bnb_hold h ON h.id=r.hold_id
            LEFT JOIN bnb_pay_intent i ON i.reservation_id=r.id
            LEFT JOIN bnb_settlement_split s ON s.reservation_id=r.id
            WHERE r.id=%s""",(reservation_id,)).fetchone()
        if not row or actor not in (row[0],row[1]):
            raise HTTPException(404,"NOT_FOUND")
        operations=c.execute("""SELECT kind,amount,state FROM bnb_pay_disbursement
            WHERE reservation_id=%s ORDER BY created_at,id""",(reservation_id,)).fetchall()
        failures=c.execute("""SELECT failure_code FROM bnb_pay_failure_event
            WHERE reservation_id=%s ORDER BY received_at, pay_attempt_id""",
            (reservation_id,)).fetchall()
        case_rows=c.execute("""SELECT event_state,resolution,payout_release_authorized
            FROM (SELECT DISTINCT ON (case_id) case_id,event_state,resolution,
                  payout_release_authorized
                  FROM bnb_pay_case_event WHERE reservation_id=%s
                  ORDER BY case_id,revision DESC) latest ORDER BY case_id""",
            (reservation_id,)).fetchall()
    split=(dict(zip(("captured","host","platform","developer","retained"),row[6:11]))
           if row[6] is not None else None)
    view=project_saga(reservation_state=row[2],hold_state=row[3],
                      intent_state=row[4],payment_id=row[5],split=split,
                      disbursements=[{"kind":k,"amount":amount,"state":state}
                                     for k,amount,state in operations],
                      pay_failures=[code for (code,) in failures],
                      pay_cases=[{"state":state,"resolution":resolution,
                                  "payout_release_authorized":release}
                                 for state,resolution,release in case_rows])
    return {"reservation_id":str(reservation_id),**view,
            "provider_acceptance":"testnet_gated","payment_execution_available":False}


class PayCaseEventInput(BaseModel):
    """Noncustodial, Pay-issued dispute/refund case transition."""
    reservation_id: UUID
    pay_invoice_id: str=Field(min_length=3,max_length=200)
    pay_payment_id: str=Field(min_length=3,max_length=200)
    case_id: str=Field(min_length=3,max_length=200)
    event_id: str=Field(min_length=3,max_length=200)
    revision: int=Field(gt=0,strict=True)
    state: str=Field(pattern="^(opened|refund_requested|resolved)$")
    resolution: str|None=Field(default=None,pattern="^(upheld|refund_completed)$")


@app.post("/v1/bnb/internal/pay/cases",status_code=202)
def ingest_pay_case_event(payload:PayCaseEventInput,
                          x_pay_authority_proof:str|None=Header(None)):
    """Only canonical Pay may attest economic case lifecycle; BnB cannot adjudicate."""
    proof=financial_claim(payload,x_pay_authority_proof,"case-event")
    if (proof.get("pay_case_verified") is not True or
        proof.get("pay_case_id")!=payload.case_id or
        proof.get("pay_event_id")!=payload.event_id or
        proof.get("pay_case_revision")!=payload.revision or
        proof.get("pay_payment_id")!=payload.pay_payment_id):
        raise HTTPException(403,"PAY_CASE_AUTHORITY_MISMATCH")
    if (payload.state=="resolved")!=(payload.resolution is not None):
        raise HTTPException(422,"PAY_CASE_RESOLUTION_INVALID")
    digest=hashlib.sha256(payload.model_dump_json().encode()).hexdigest()
    with db() as c:
        with c.transaction():
            ref=c.execute("""SELECT property_id FROM bnb_reservation WHERE id=%s""",
                          (payload.reservation_id,)).fetchone()
            if not ref:raise HTTPException(404,"RESERVATION_NOT_FOUND")
            c.execute("SELECT id FROM bnb_property WHERE id=%s FOR UPDATE",(ref[0],))
            record=c.execute("""SELECT r.status,i.state,i.pay_invoice_id,
                i.pay_payment_id,i.requester FROM bnb_reservation r
                JOIN bnb_pay_intent i ON i.reservation_id=r.id
                WHERE r.id=%s FOR UPDATE OF r,i""",
                (payload.reservation_id,)).fetchone()
            if (not record or record[2]!=payload.pay_invoice_id or
                record[3]!=payload.pay_payment_id):
                raise HTTPException(409,"CANONICAL_PAY_CASE_PAYMENT_MISMATCH")
            previous_event=c.execute("""SELECT event_digest,case_id,revision
                FROM bnb_pay_case_event WHERE event_id=%s""",
                (payload.event_id,)).fetchone()
            if previous_event:
                if previous_event!=(digest,payload.case_id,payload.revision):
                    raise HTTPException(409,"PAY_CASE_EVENT_REPLAY_CONFLICT")
                return {"state":payload.state,"replayed":True,"custody":False}
            if c.execute("""SELECT 1 FROM bnb_pay_case_event
                WHERE issuer=%s AND jti=%s""",
                (proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"PAY_CASE_PROOF_REUSED")
            previous=c.execute("""SELECT revision,event_state,resolution,
                reservation_id,pay_invoice_id,pay_payment_id
                FROM bnb_pay_case_event WHERE case_id=%s
                ORDER BY revision DESC LIMIT 1""",(payload.case_id,)).fetchone()
            if not previous:
                if payload.revision!=1 or payload.state!="opened":
                    raise HTTPException(409,"PAY_CASE_FIRST_EVENT_REQUIRED")
                if (record[0],record[1]) not in (
                    ("confirmed","finalized"),("recovery_required","recovery_required")):
                    raise HTTPException(409,"PAY_CASE_NOT_ELIGIBLE")
            else:
                if (previous[3]!=payload.reservation_id or
                    previous[4]!=payload.pay_invoice_id or
                    previous[5]!=payload.pay_payment_id):
                    raise HTTPException(409,"PAY_CASE_CROSS_PAYMENT_REUSE")
                if payload.revision!=previous[0]+1:
                    raise HTTPException(409,"PAY_CASE_REVISION_OUT_OF_ORDER")
                if previous[1]=="resolved" or payload.state=="opened":
                    raise HTTPException(409,"PAY_CASE_TERMINAL_OR_DUPLICATE")
                if payload.state=="refund_requested" and previous[1]!="opened":
                    raise HTTPException(409,"PAY_CASE_REFUND_ALREADY_REQUESTED")
            if payload.state=="refund_requested" or payload.resolution=="refund_completed":
                if (proof.get("original_payer_subject")!=record[4] or
                    proof.get("original_pay_invoice_id")!=record[2] or
                    proof.get("original_pay_payment_id")!=record[3] or
                    proof.get("original_payer_refund") is not True):
                    raise HTTPException(403,"PAY_CASE_ORIGINAL_PAYER_REQUIRED")
            if payload.state=="refund_requested" and (
                proof.get("refund_request_verified") is not True):
                raise HTTPException(403,"PAY_CASE_REFUND_REQUEST_NOT_VERIFIED")
            if payload.state=="resolved":
                if (payload.resolution=="refund_completed" and
                    (not previous or previous[1]!="refund_requested")):
                    raise HTTPException(409,"PAY_CASE_REFUND_REQUEST_REQUIRED")
                if proof.get("independent_dispute_resolution_verified") is not True or (
                    proof.get("case_resolution")!=payload.resolution):
                    raise HTTPException(403,"PAY_CASE_RESOLUTION_NOT_VERIFIED")
                if payload.resolution=="refund_completed":
                    refunded=c.execute("""SELECT COALESCE(sum(amount),0)
                        FROM bnb_pay_disbursement WHERE reservation_id=%s
                        AND kind='refund' AND state='finalized'""",
                        (payload.reservation_id,)).fetchone()[0]
                    if not refunded or proof.get("refund_receipt_verified") is not True:
                        raise HTTPException(409,"PAY_REFUND_NOT_FINALIZED")
            terminal_recovery=(record[0]=="recovery_required" and record[1]=="recovery_required"
                and payload.state=="resolved" and payload.resolution=="refund_completed")
            if terminal_recovery:
                if proof.get("recovery_inventory_release_verified") is not True:
                    raise HTTPException(403,"PAY_RECOVERY_INVENTORY_RELEASE_REQUIRED")
                binding=c.execute("""SELECT i.receipt_hash,i.chain_id,i.asset,r.hold_id,h.status
                    FROM bnb_pay_intent i JOIN bnb_reservation r ON r.id=i.reservation_id
                    JOIN bnb_hold h ON h.id=r.hold_id
                    WHERE r.id=%s FOR UPDATE OF h""",(payload.reservation_id,)).fetchone()
                if (not binding or proof.get("original_receipt_hash")!=binding[0]
                    or proof.get("chain_id")!=binding[1] or proof.get("asset")!=binding[2]
                    or proof.get("recovery_liabilities_reconciled") is not True):
                    raise HTTPException(403,"PAY_RECOVERY_RESOLUTION_BINDING_REQUIRED")
                if _release_contract is not None:
                    from production import load_activation_network
                    network=load_activation_network()
                    if not network or proof.get("genesis_hash")!=network.get("genesis_hash") or binding[1]!=network.get("chain_id"):
                        raise HTTPException(403,"PAY_RECOVERY_NETWORK_MISMATCH")
                balances=c.execute("""SELECT s.captured_amount,
                    COALESCE(sum(d.amount) FILTER (WHERE d.state='reserved'),0),
                    COALESCE(sum(d.amount) FILTER (WHERE d.state='finalized' AND d.kind='refund'),0),
                    COALESCE(sum(d.amount) FILTER (WHERE d.state='finalized' AND d.kind!='refund'),0)
                    FROM bnb_settlement_split s LEFT JOIN bnb_pay_disbursement d ON d.reservation_id=s.reservation_id
                    WHERE s.reservation_id=%s GROUP BY s.captured_amount""",(payload.reservation_id,)).fetchone()
                if (not balances or balances[1]!=0 or balances[2]!=balances[0] or balances[3]!=0):
                    raise HTTPException(409,"PAY_RECOVERY_LIABILITIES_UNRESOLVED")
                if binding[4]!="confirmed":
                    raise HTTPException(409,"PAY_RECOVERY_INVENTORY_NOT_FENCED")
                c.execute("UPDATE bnb_hold SET status='cancelled' WHERE id=%s",(binding[3],))
                c.execute("UPDATE bnb_reservation SET status='cancelled' WHERE id=%s",(payload.reservation_id,))
                c.execute("UPDATE bnb_pay_intent SET state='expired' WHERE reservation_id=%s",(payload.reservation_id,))
            release=(payload.state=="resolved" and payload.resolution=="upheld" and
                     proof.get("payout_release_verified") is True)
            if payload.state=="resolved" and payload.resolution=="upheld" and not release:
                raise HTTPException(403,"PAY_CASE_PAYOUT_RELEASE_REQUIRED")
            c.execute("""INSERT INTO bnb_pay_case_event
                (issuer,jti,event_id,case_id,revision,reservation_id,pay_invoice_id,
                 pay_payment_id,event_state,resolution,payout_release_authorized,event_digest)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)""",
                (proof["iss"],proof["jti"],payload.event_id,payload.case_id,
                 payload.revision,payload.reservation_id,payload.pay_invoice_id,
                 payload.pay_payment_id,payload.state,payload.resolution,release,digest))
            c.execute("""INSERT INTO bnb_outbox(id,event_type,payload)
                VALUES (%s,'bnb.pay.case_reconciled',%s::jsonb)""",
                (uuid4(),json.dumps({"reservation_id":str(payload.reservation_id),
                    "case_id":payload.case_id,"revision":payload.revision,
                    "state":payload.state})))
    return {"state":payload.state,"replayed":False,"custody":False,
            "payout_release_authorized":release}


@app.get("/v1/bnb/reservations/{reservation_id}/host-casework")
def host_casework_view(reservation_id:UUID,authorization:str|None=Header(None)):
    """Host-only minimized dispute status, never a reviewer or Pay authority."""
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as c:
        fence_session(c,_session_proof)
        row=c.execute("""SELECT p.host_subject,r.status,r.property_id
            FROM bnb_reservation r JOIN bnb_property p ON p.id=r.property_id
            WHERE r.id=%s""",(reservation_id,)).fetchone()
        if not row:raise HTTPException(404,"NOT_FOUND")
        if actor!=row[0]:
            manager=c.execute("""SELECT 1 FROM bnb_property_grant g
                JOIN bnb_account a ON a.subject=g.grantee_subject
                WHERE g.property_id=%s AND g.grantee_subject=%s
                AND g.capability='view_reservations' AND g.revoked_at IS NULL
                AND g.expires_at>now() AND a.state='active'""",
                (row[2],actor)).fetchone()
            if not manager:raise HTTPException(404,"NOT_FOUND")
        cases=c.execute("""SELECT case_id,revision,event_state,resolution,
            payout_release_authorized FROM (
                SELECT DISTINCT ON (case_id) case_id,revision,event_state,
                    resolution,payout_release_authorized
                FROM bnb_pay_case_event WHERE reservation_id=%s
                ORDER BY case_id,revision DESC
            ) latest ORDER BY case_id""",(reservation_id,)).fetchall()
    # No guest subject, payer wallet, private address, invoice, receipt, or
    # unredacted evidence is returned to the host operations interface.
    return {"reservation_id":str(reservation_id),"booking_status":row[1],
            "cases":[{"case_id":case_id,"revision":revision,"state":state,
                      "resolution":resolution,"payout_release_authorized":release}
                     for case_id,revision,state,resolution,release in cases],
            "reviewer_authority":False,"pay_authority":False,
            "refund_execution_available":False,"bnb_custody":False}


@app.get("/v1/bnb/internal/casework/abuse-reports/{report_id}")
def independent_abuse_case_view(report_id:UUID,
                               x_guest_review_proof:str|None=Header(None)):
    """Case-scoped externally authorized reviewer; never financial disposition."""
    if not x_guest_review_proof:
        raise HTTPException(401,"CASE_REVIEW_AUTHORITY_REQUIRED")
    proof=verify_authority(x_guest_review_proof,"BNB_GUEST_REVIEW","casework-read")
    if (proof.get("report_id")!=str(report_id) or
        proof.get("casework_scope")!="read" or not proof.get("sub") or
        proof.get("current_reviewer_grant_verified") is not True or
        proof.get("reviewer_revoked") is not False):
        raise HTTPException(403,"CASE_REVIEW_SCOPE_MISMATCH")
    with db() as c:
        with c.transaction():
            row=c.execute("""SELECT a.property_id,a.reporter_subject,a.target_type,
                a.reason,a.status,a.decided_by,p.host_subject
                FROM bnb_abuse_report a JOIN bnb_property p ON p.id=a.property_id
                WHERE a.id=%s""",(report_id,)).fetchone()
            if not row:raise HTTPException(404,"NOT_FOUND")
            if proof["sub"] in (row[1],row[5],row[6]):
                raise HTTPException(403,"INDEPENDENT_CASE_REVIEWER_REQUIRED")
            appeals=c.execute("""SELECT a.id,a.state,a.decided_by
                FROM bnb_moderation_appeal a WHERE a.report_id=%s
                ORDER BY a.created_at""",(report_id,)).fetchall()
            if any(proof["sub"]==a[2] for a in appeals):
                raise HTTPException(403,"PRIOR_CASE_REVIEWER_REUSE")
            hold=c.execute("""SELECT reason_code,until_at FROM bnb_privacy_retention_hold
                WHERE report_id=%s AND until_at>now()""",(report_id,)).fetchone()
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.casework.authorized_read',%s)""",
                (uuid4(),proof["sub"],row[0]))
    return {"report_id":str(report_id),"target_type":row[2],
            "reason":row[3],"state":row[4],
            "appeals":[{"id":str(a[0]),"state":a[1]} for a in appeals],
            "retention_hold_active":bool(hold),
            "financial_authority":False,"escrow_authority":False,
            "republish_authorized":False}


class PrivacyHoldInput(BaseModel):
    duration_days:int=Field(ge=90,le=3650,strict=True)
    reason:str=Field(pattern="^(legal_hold|appeal)$")


@app.post("/v1/bnb/internal/casework/abuse-reports/{report_id}/hold",status_code=202)
def independent_case_privacy_hold(report_id:UUID,payload:PrivacyHoldInput,
                                  x_guest_review_proof:str|None=Header(None)):
    if not x_guest_review_proof:
        raise HTTPException(401,"CASE_HOLD_AUTHORITY_REQUIRED")
    proof=verify_authority(x_guest_review_proof,"BNB_GUEST_REVIEW","privacy-hold")
    if (proof.get("report_id")!=str(report_id) or
        proof.get("hold_days")!=payload.duration_days or
        proof.get("reason")!=payload.reason or
        proof.get("legal_privacy_authority_verified") is not True or
        proof.get("current_reviewer_grant_verified") is not True or
        proof.get("reviewer_revoked") is not False):
        raise HTTPException(403,"INDEPENDENT_HOLD_AUTHORITY_REQUIRED")
    try:
        min_days=report_retention_interval().days
    except ValueError:
        raise HTTPException(503,"RETENTION_POLICY_UNAVAILABLE") from None
    if payload.duration_days<min_days:
        raise HTTPException(422,"HOLD_SHORTER_THAN_POLICY")
    with db() as c:
        with c.transaction():
            report=c.execute("""SELECT r.property_id,r.reporter_subject,p.host_subject
                FROM bnb_abuse_report r JOIN bnb_property p ON p.id=r.property_id
                WHERE r.id=%s FOR UPDATE OF r""",(report_id,)).fetchone()
            if not report:raise HTTPException(404,"NOT_FOUND")
            if proof.get("sub") in (report[1],report[2]):
                raise HTTPException(403,"INDEPENDENT_CASE_REVIEWER_REQUIRED")
            if c.execute("""SELECT 1 FROM bnb_review_moderation_nonce
                WHERE issuer=%s AND jti=%s""",(proof["iss"],proof["jti"])).fetchone():
                raise HTTPException(409,"CASE_HOLD_REPLAY")
            c.execute("""INSERT INTO bnb_review_moderation_nonce
                (issuer,jti,target_type,target_id,decision)
                VALUES (%s,%s,'privacy_hold',%s,%s)""",
                (proof["iss"],proof["jti"],report_id,payload.reason))
            c.execute("""INSERT INTO bnb_privacy_retention_hold
                (report_id,until_at,reason_code) VALUES
                (%s,now()+(%s*interval '1 day'),%s)
                ON CONFLICT(report_id) DO UPDATE
                SET until_at=GREATEST(bnb_privacy_retention_hold.until_at,excluded.until_at),
                    reason_code=CASE WHEN bnb_privacy_retention_hold.reason_code='legal_hold'
                                   THEN 'legal_hold' ELSE excluded.reason_code END""",
                (report_id,payload.duration_days,payload.reason))
            c.execute("""INSERT INTO bnb_audit(id,subject,action,resource_id)
                VALUES (%s,%s,'bnb.casework.privacy_hold',%s)""",
                (uuid4(),proof["sub"],report[0]))
    return {"report_id":str(report_id),"hold_applied":True,
            "financial_authority":False,"legal_approval_minted":False}


def discovery_feed_claim(proof,consumer,action,scope):
    if consumer not in ("search","travel"):raise HTTPException(404,"CONSUMER_NOT_FOUND")
    if not proof:raise HTTPException(401,"DISCOVERY_PROOF_REQUIRED")
    claims=verify_authority(proof,"BNB_DISCOVERY_CONSUMER",action)
    if (claims.get("consumer")!=consumer or not claims.get("sub")
        or claims.get("current_consumer_grant_verified") is not True
        or claims.get("consumer_revoked") is not False
        or any(claims.get(key)!=value for key,value in scope.items())):
        raise HTTPException(403,"DISCOVERY_SCOPE_MISMATCH")
    return claims

@app.get("/v1/bnb/internal/discovery-feeds/{consumer}")
def internal_incremental_discovery(consumer:str,after:int=0,limit:int=50,
        until:int|None=None,epoch:str|None=None,x_discovery_proof:str|None=Header(None)):
    require_capability("discovery")
    from discovery_feed import page
    discovery_feed_claim(x_discovery_proof,consumer,"discovery-feed",
        {"after":after,"limit":limit,"until":until,"epoch":epoch})
    with db() as c:
        return page(c,consumer,after=after,limit=limit,until=until,epoch=epoch)

@app.post("/v1/bnb/internal/discovery-feeds/{consumer}/resync",status_code=201)
def internal_discovery_resync(consumer:str,x_discovery_proof:str|None=Header(None)):
    require_capability("discovery")
    from discovery_feed import begin_resync
    claims=discovery_feed_claim(x_discovery_proof,consumer,"discovery-resync",
        {"resync_requested":True})
    with db() as c:
        return begin_resync(c,consumer,actor=claims["sub"],request_key=claims["jti"],
            authorize=lambda actor,action,target:actor==claims["sub"] and target==consumer and action=="resync")

@app.get("/v1/bnb/internal/discovery-feeds/{consumer}/resync/{resync_id}")
def internal_discovery_resync_page(consumer:str,resync_id:UUID,
        after_property:str|None=None,limit:int=50,x_discovery_proof:str|None=Header(None)):
    require_capability("discovery")
    from discovery_feed import resync_page
    claims=discovery_feed_claim(x_discovery_proof,consumer,"discovery-resync-read",
        {"resync_id":str(resync_id),"after_property":after_property,"limit":limit})
    with db() as c:
        return resync_page(c,consumer,resync_id,actor=claims["sub"],
            after_property=after_property,limit=limit,
            authorize=lambda actor,action,target:actor==claims["sub"] and target==consumer and action=="resync-read")


@app.post("/v1/bnb/internal/discovery-consumers/{consumer}/accept",status_code=201)
def internal_discovery_consumer_accept(consumer:str,payload:dict,
        x_discovery_proof:str|None=Header(None)):
    """Repository-controlled transactional consumer ingress, not external publication.

    A signed, short-lived, exact-envelope consumer grant is mandatory. Database
    context exit commits before FastAPI returns the acceptance response. Replays
    are rejected by the canonical consumer checkpoint's monotone revision fence.
    """
    from discovery_transport import accept_repository_consumer
    if consumer not in ("search","travel"):
        raise HTTPException(404,"CONSUMER_NOT_FOUND")
    digest=payload.get("transport_digest") if isinstance(payload,dict) else None
    if not isinstance(digest,str) or len(digest)!=64:
        raise HTTPException(422,"TRANSPORT_DIGEST_REQUIRED")
    claims=discovery_feed_claim(x_discovery_proof,consumer,"discovery-accept",
        {"transport_digest":digest,"epoch":payload.get("epoch"),
         "cursor":payload.get("cursor"),"property_id":payload.get("property_id"),
         "revision":payload.get("revision")})
    with db() as c:
        outcome=accept_repository_consumer(c,consumer,payload,
            authorize=lambda target,action:target==consumer and action=="discovery-accept"
                and claims["consumer"]==target)
    # No BnB-issued provider token, signing key, or claim of external acceptance.
    return outcome


# BNB-5.8: authenticated local recovery. No push/provider activation.
class DeviceRegistration(BaseModel):
    device_id:str=Field(min_length=8,max_length=128)
    expires_at:datetime

class DevicePreference(BaseModel):
    enabled:bool

@app.post("/v1/bnb/account/notification-devices",status_code=201)
def register_notification_device(payload:DeviceRegistration,authorization:str|None=Header(None)):
    import notification_delivery as delivery
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as conn:
        fence_session(conn,_session_proof)
        with conn.transaction():
            account=conn.execute("SELECT state FROM bnb_account WHERE subject=%s FOR UPDATE",(actor,)).fetchone()
            if not account or account[0]!="active":raise HTTPException(403,"ACCOUNT_REVOKED")
            return delivery.register(conn,actor,payload.device_id,payload.expires_at)

@app.post("/v1/bnb/account/notification-devices/{device_id}/preferences")
def set_notification_preferences(device_id:str,payload:DevicePreference,
                                 authorization:str|None=Header(None)):
    import notification_delivery as delivery
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as conn:
        fence_session(conn,_session_proof)
        with conn.transaction():
            return delivery.preferences(conn,actor,device_id,payload.enabled)

@app.delete("/v1/bnb/account/notification-devices/{device_id}")
def revoke_notification_device(device_id:str,authorization:str|None=Header(None)):
    import notification_delivery as delivery
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as conn:
        fence_session(conn,_session_proof)
        with conn.transaction():
            return delivery.revoke(conn,actor,device_id)

@app.get("/v1/bnb/account/notification-devices/{device_id}/notices")
def pending_notification_notices(device_id:str,limit:int=50,
                                  authorization:str|None=Header(None)):
    import notification_delivery as delivery
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as conn:
        fence_session(conn,_session_proof)
        return delivery.pending(conn,actor,device_id,limit=limit)

@app.post("/v1/bnb/account/notification-devices/{device_id}/notices/{notice_id}/ack")
def ack_notification_notice(device_id:str,notice_id:UUID,
                             authorization:str|None=Header(None)):
    import notification_delivery as delivery
    _session_proof=session_proof(authorization)
    actor=_session_proof["subject"]
    with db() as conn:
        fence_session(conn,_session_proof)
        with conn.transaction():
            return delivery.ack(conn,actor,device_id,notice_id)


# BNB-5.9: private operator surface; never uses caller supplied approval flags.
class OperationalReplayRequest(BaseModel):
    reason:str=Field(min_length=8,max_length=200)

@app.get("/v1/bnb/internal/operations/health")
def operations_health(authorization:str|None=Header(None)):
    import operational_controls as ops
    with db() as c:
        with c.transaction():
            actor,_=ops.operator(c,authorization,"health")
            result=ops.counts(c)
            ops.audit_read(c,actor,"health")
            return result

@app.get("/v1/bnb/internal/operations/dead-letters")
def operations_dead_letters(limit:int=25,authorization:str|None=Header(None)):
    import operational_controls as ops
    with db() as c:
        with c.transaction():
            actor,_=ops.operator(c,authorization,"dead_letters")
            result=ops.dead_letters(c,limit=limit)
            ops.audit_read(c,actor,"dead_letters")
            return result

@app.get("/v1/bnb/internal/operations/reconciliation/{action}")
def operations_reconciliation(action:str,authorization:str|None=Header(None)):
    import operational_controls as ops
    with db() as c:
        with c.transaction():
            actor,_=ops.operator(c,authorization,"reconciliation")
            return ops.assess(c,actor,action)

@app.post("/v1/bnb/internal/operations/dead-letters/{event_id}/replay")
def operations_replay(event_id:UUID,payload:OperationalReplayRequest,
                      authorization:str|None=Header(None)):
    import operational_controls as ops
    with db() as c:
        with c.transaction():
            actor,proof=ops.operator(c,authorization,"replay")
            return ops.manual_replay(c,actor,proof,event_id,payload.reason)

@app.post("/v1/bnb/internal/operations/consumers/{consumer}/dead-letters/{event_id}/replay")
def operations_consumer_replay(consumer:str,event_id:UUID,payload:OperationalReplayRequest,
                               authorization:str|None=Header(None)):
    import operational_controls as ops
    with db() as c:
        with c.transaction():
            actor,proof=ops.operator(c,authorization,"replay")
            return ops.manual_replay(c,actor,proof,event_id,payload.reason,consumer=consumer)


@app.get("/v1/bnb/internal/operations/synchronization")
def operator_synchronization(stale_seconds:int=300,backlog_limit:int=100,
                             authorization:str|None=Header(None)):
    """Fail-closed operator-only monitoring; never asserts external provider health."""
    import operational_controls as ops
    import synchronization_monitor as monitor
    with db() as c:
        with c.transaction():
            actor,_=ops.operator(c,authorization,"health")
            result=monitor.snapshot(c,stale_seconds=stale_seconds,backlog_limit=backlog_limit)
            ops.audit_read(c,actor,"health")
            return result


@app.get("/v1/bnb/internal/operations/synchronization/readiness")
def operator_synchronization_readiness(authorization:str|None=Header(None)):
    """Operator-only synchronization gate: unhealthy consumers never return 200."""
    import operational_controls as ops
    import synchronization_monitor as monitor
    with db() as c:
        with c.transaction():
            actor,_=ops.operator(c,authorization,"health")
            result=monitor.snapshot(c)
            ops.audit_read(c,actor,"health")
            if not result["ready"]:
                from fastapi.responses import JSONResponse
                return JSONResponse(status_code=503,content={"ready":False,"alerts":result["alerts"]})
            return {"ready":True}


# R16: private canonical Arbitration consumer; Pay remains a separate authority.
class ArbitrationIntentInput(BaseModel):
    claim_hash:str=Field(pattern="^0x[0-9a-f]{64}$")
    remedy_hash:str=Field(pattern="^0x[0-9a-f]{64}$")

@app.post("/v1/bnb/reservations/{reservation_id}/arbitration/intent")
def arbitration_intent(reservation_id:UUID,payload:ArbitrationIntentInput,
    authorization:str|None=Header(None),x_arbitration_proof:str|None=Header(None)):
    import arbitration_runtime
    session=session_proof(authorization)
    if not x_arbitration_proof:raise HTTPException(401,"ARBITRATION_PROOF_REQUIRED")
    claims=verify_authority(x_arbitration_proof,"BNB_ARBITRATION","case-intent",subject=session["subject"])
    with db() as c:
        fence_session(c,session)
        actor=session["subject"]
        return arbitration_runtime.prepare(c,reservation_id,actor,claims,payload.claim_hash,payload.remedy_hash)

@app.post("/v1/bnb/internal/arbitration/reservations/{reservation_id}/observation")
def arbitration_observation(reservation_id:UUID,x_arbitration_proof:str|None=Header(None)):
    import arbitration_runtime
    if not x_arbitration_proof:raise HTTPException(401,"ARBITRATION_PROOF_REQUIRED")
    claims=verify_authority(x_arbitration_proof,"BNB_ARBITRATION","case-observation")
    with db() as c:
        return arbitration_runtime.ingest(c,reservation_id,claims)

@app.get("/v1/bnb/reservations/{reservation_id}/arbitration")
def arbitration_cases(reservation_id:UUID,authorization:str|None=Header(None)):
    import arbitration_runtime
    session=session_proof(authorization)
    with db() as c:
        fence_session(c,session)
        actor=session["subject"]
        _,guest,host,_=arbitration_runtime.reservation(c,reservation_id)
        if actor not in (guest,host):raise HTTPException(404,"NOT_FOUND")
        rows=c.execute("SELECT observation FROM bnb_arbitration_case WHERE reservation_id=%s ORDER BY chain_id,case_id",(reservation_id,)).fetchall()
    return {"cases":[{k:r[0][k] for k in ("case_id","chain_id","state","round","revision","ruling_hash","outcome_code")} for r in rows],
            "financial_authority":False}
