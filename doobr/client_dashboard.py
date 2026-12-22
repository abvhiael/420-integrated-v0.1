"""RM12 authenticated, read-only role dashboards on the private listener.

The browser cannot select a tenant, actor, grant or authorization decision.
All rows are intersected with current exact grants and authoritative ownership.
"""
from dataclasses import asdict
from uuid import UUID
from .auth import Denied, authenticate_session
from .runtime_contract import ORDER_STATES
from .consumer_view import read_own_order
from .courier_journey import read_journey
from .retailer_queue import read_retailer_order, RETAILER_STATES
from .console_cases import PURPOSES
from .private_authority import DurableCaseAuthority
from .operations import snapshot

ROLES=("CONSUMER","COURIER","RETAILER","OPERATOR","SAFETY","COMPLIANCE")
CASE_ROLES={"OPERATOR","SAFETY","COMPLIANCE"}
LIMIT=50
class InvalidSession(Denied): pass

def identifier(value):
    try:
        if str(UUID(value))!=value:raise ValueError()
        return value
    except (ValueError,TypeError,AttributeError):raise Denied("invalid resource") from None

def resource_ids(grants,role,prefix):
    values=set()
    for g in grants:
        if g.role!=role or not g.resource.startswith(prefix):continue
        try:values.add(identifier(g.resource[len(prefix):]))
        except Denied:continue
    return sorted(values)

def dashboard(*,connect,issuer,store,token,tenant,at,role=None,order_id=None,case_authority=None,arbitration_available=False,clock=None):
    def current(check_at):
        try:return authenticate_session(issuer=issuer,store=store,signed_token=token,tenant_id=tenant,now=check_at)
        except Denied:raise InvalidSession("authentication required") from None
    session,expiry=current(at)
    actor=identifier(session.actor_id)
    def grants_now(check_at):
        return [g for g in store.grants(tenant,actor) if not g.revoked and g.expires_at>check_at]
    grants=grants_now(at)
    with connect() as db,db.transaction(),db.cursor() as c:
        c.execute("SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY")
        c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(tenant,))
        c.execute("SELECT kind FROM doobr_private.actors WHERE tenant_id=%s AND actor_id=%s AND state='ACTIVE'",(tenant,actor))
        row=c.fetchone()
        if row is None or row[0] not in ROLES:raise InvalidSession("authentication required")
        kind=row[0]
        roles=[kind] if kind!="OPERATOR" else [r for r in ROLES if r in CASE_ROLES and any(g.role==r for g in grants)]
        if not roles:raise Denied("no authorized workspace")
        if role is None:role=roles[0]
        if role not in roles:raise Denied("workspace not granted")
        if order_id is not None and role not in ("CONSUMER","COURIER","RETAILER"):raise Denied("invalid selection")
        ids=resource_ids(grants,role,"order:")
        incidents=resource_ids(grants,role,"incident:")
        records=[];proposals=[];detail=None;operations=None;account={}
        if role in ("CONSUMER","RETAILER"):
            owner="consumer_id" if role=="CONSUMER" else "retailer_id"
            states=ORDER_STATES if role=="CONSUMER" else RETAILER_STATES
            c.execute("SELECT order_id,state,revision FROM doobr_private.delivery_orders WHERE tenant_id=%s AND "+owner+
                      "=%s AND order_id=ANY(%s::uuid[]) AND state=ANY(%s::text[]) ORDER BY updated_at DESC,order_id LIMIT %s",
                      (tenant,actor,ids,sorted(states),LIMIT+1))
            records=[dict(id=str(i),state=s,revision=v) for i,s,v in c.fetchall()]
            account={"wallet_consent_active":bool(session.wallet_consent_until and session.wallet_consent_until>at)} if role=="CONSUMER" else {"intake":"CLOSED","licence":"INDEPENDENT_VERIFICATION_REQUIRED","dispatch":"DISABLED"}
        elif role=="COURIER":
            c.execute("""SELECT o.order_id,o.state,o.revision FROM doobr_private.delivery_orders o
              WHERE o.tenant_id=%s AND o.order_id=ANY(%s::uuid[]) AND
              (EXISTS(SELECT 1 FROM doobr_private.dispatch_assignments a WHERE a.tenant_id=o.tenant_id AND a.order_id=o.order_id AND a.courier_id=%s AND a.state='ACTIVE')
              OR EXISTS(SELECT 1 FROM doobr_private.dispatch_offers f WHERE f.tenant_id=o.tenant_id AND f.order_id=o.order_id AND f.courier_id=%s AND f.state='OFFERED' AND f.expires_at>%s))
              ORDER BY o.updated_at DESC,o.order_id LIMIT %s""",(tenant,ids,actor,actor,at,LIMIT+1))
            records=[dict(id=str(i),state=s,revision=v) for i,s,v in c.fetchall()]
            # Stored credential references are not independently current legal authority.
            rows=[]
            if "courier:"+actor in {g.resource for g in grants if g.role==role}:
                c.execute("""SELECT kind,valid_until,revoked_at,verified_at,valid_from FROM doobr_private.courier_credentials
                             WHERE tenant_id=%s AND courier_id=%s""",(tenant,actor))
                rows=c.fetchall()
            account={"enrollment":"CLOSED","availability":"OFFLINE","credentials":"REVIEW_REQUIRED" if any(rev or end<=at or start>at for _,end,rev,_,start in rows) else "INDEPENDENT_VERIFICATION_REQUIRED"}
        else:
            c.execute("""SELECT case_id,purpose,state,revision,expires_at,requester_id,requester_subject
                FROM doobr_private.console_cases WHERE tenant_id=%s AND case_id=ANY(%s::uuid[])
                AND (%s='OPERATOR' OR (%s='SAFETY' AND purpose IN ('SAFETY_HOLD','INCIDENT_ESCALATION'))
                     OR (%s='COMPLIANCE' AND purpose='COMPLIANCE_REVIEW'))
                ORDER BY created_at DESC,case_id LIMIT %s""",(tenant,incidents,role,role,role,LIMIT+1))
            for i,p,s,v,e,requester,subject in c.fetchall():
                actions=[]
                if role=="OPERATOR":
                    if s=="PENDING" and e>at:actions.append("reject")
                    if s in {"PENDING","APPROVED"} and e<=at:actions.append("expire")
                    if s=="APPROVED" and e>at and str(requester)==actor and isinstance(case_authority,DurableCaseAuthority):actions.append("execute")
                elif s=="PENDING" and e>at and str(requester)!=actor and subject!=session.subject and isinstance(case_authority,DurableCaseAuthority):
                    actions.append("approve")
                records.append(dict(id=str(i),state=s,revision=v,purpose=p,expired=e<=at,actions=actions))
            if role=="OPERATOR":
                c.execute("SELECT case_id FROM doobr_private.console_cases WHERE tenant_id=%s AND case_id=ANY(%s::uuid[])",(tenant,incidents))
                existing={str(i) for (i,) in c.fetchall()}
                proposals=[i for i in incidents if i not in existing][:LIMIT]
        more=len(records)>LIMIT;records=records[:LIMIT]
    if role=="OPERATOR" and any(g.role=="OPERATOR" and g.resource=="operations:"+tenant for g in grants):
        operations=snapshot(connect=connect,tenant_id=tenant,at=at)["ready"] is True
    if order_id is not None:
        identifier(order_id)
        if order_id not in {x["id"] for x in records}:raise Denied("record unavailable")
        common=dict(connect=connect,issuer=issuer,store=store,token=token,tenant_id=tenant,order_id=order_id,at=at)
        if role=="CONSUMER":
            detail=asdict(read_own_order(connect=connect,identity_issuer=issuer,session_store=store,signed_token=token,tenant_id=tenant,order_id=order_id,at=at))
        elif role=="COURIER":
            detail=asdict(read_journey(**common))
            if detail["offer_expires_at"] is not None:detail["offer_expires_at"]=detail["offer_expires_at"].isoformat()
        else:detail=asdict(read_retailer_order(**common,retailer_id=actor))
    # Fail closed if access changed during projection. No role or grant is cached.
    finished=clock() if clock else at
    fresh,fresh_expiry=current(finished)
    if fresh.actor_id!=actor or set(grants_now(finished))!=set(grants):raise Denied("workspace authorization changed")
    return dict(schema="doobr-client/v1",roles=roles,role=role,expires_at=min(expiry,fresh_expiry).isoformat(),
                account=account,records=records,more=more,detail=detail,proposal_ids=proposals,operations_ready=operations,
                arbitration_available=role=="OPERATOR" and arbitration_available is True,regulated_operations_enabled=False)
