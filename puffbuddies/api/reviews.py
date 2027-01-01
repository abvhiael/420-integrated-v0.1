"""Case operations run inside the gateway's serialized subject transaction."""
from dataclasses import replace
from hashlib import sha256
import json
import os
import secrets
from uuid import UUID

from puffbuddies.domain import safety as s, verification_reputation as v
from puffbuddies.domain.profiles import persist_profile
from puffbuddies.domain.state_machines import lifecycle_transition, Authority
from puffbuddies.domain.types import LifecycleState as Life, RelationshipState, VisibilityAudience

State, Role, Action = s.ModerationState, s.ModeratorRole, s.SafetyAction
SANCTIONS = {"BAN": Life.BANNED, "SUSPENSION": Life.SUSPENDED,
             "ELIGIBILITY_HOLD": Life.RESTRICTED}


def require(condition):
    if not condition:
        raise PermissionError("review unavailable")


def context(details, pair):
    if "messageId" not in details:
        return "profile"
    mid = details["messageId"]
    require(pair.state == RelationshipState.MATCHED and isinstance(mid, str)
            and str(UUID(mid)) == mid and details.get("consentEpoch") == pair.consent_epoch)
    return "reported message " + sha256(mid.encode()).hexdigest()


def log(g, p, case, op, reason=""):
    g.store.db.execute("INSERT INTO pb_reviews VALUES(?,?,?,?,?,?)",
                       (secrets.token_hex(24), case.case_id, str(p), op, int(g.clock()), reason))


def record_report(g, p, case, source):
    count = g.store.db.execute(
        "SELECT count(*) FROM pb_reviews WHERE actor=? AND operation='REPORT' AND stamp>?",
        (str(p), int(g.clock())-3600)).fetchone()[0]
    require(count < 20)
    log(g, p, case, "REPORT", source)


def role_for(g, p):
    roles = json.loads(os.environ.get("PB_REVIEW_ROLES", "{}"))
    require(isinstance(roles, dict) and str(p) in roles)
    g._ordinary(p)
    return Role(roles[str(p)])


def available(case, p, role):
    if p in (case.reporter_profile_id, case.subject_profile_id):
        return []
    if case.state == State.APPEALED:
        if role == Role.APPEALS and case.moderator_actor_id != str(p):
            return ["UPHOLD", "REVERSE"]
        return []
    if role == Role.APPEALS:
        return []
    if case.state == State.RECEIVED:
        return ["TRIAGE"]
    if role == Role.TRIAGE:
        return []
    if case.state == State.TRIAGED:
        return ["REVIEW"]
    if case.state == State.REVIEWING:
        return ["DISMISS","WARNING","ELIGIBILITY_HOLD","SUSPENSION"] + (
            ["BAN"] if role == Role.SENIOR_MODERATOR else [])
    return []


def summary(c, operations):
    return dict(caseId=c.case_id, category=c.report_class.value, state=c.state.value,
                action=c.action.value, priority=s.case_priority(c), version=c.version,
                operations=operations)


def page(g, p, role, cursor):
    require(isinstance(cursor, str) and len(cursor)<=128)
    items = []
    rows = g.store.rows("safety", limit=101, after=cursor)
    for row in rows[:100]:
        c = s.decode_case(row.values, case_id=row.key)
        if role is None:
            if p == c.subject_profile_id and c.action != Action.NONE:
                items.append(summary(c, ["APPEAL"] if c.state == State.ACTIONED else []))
        elif ops := available(c,p,role):
            items.append(dict(summary(c, ops),canOpen=role!=Role.TRIAGE))
            log(g,p,c,"LIST")
    items.sort(key=lambda item:item["priority"] != "HIGH")
    return {"items":items, "next":rows[99].key if len(rows)>100 else None}


def badges(g, p):
    if g._state(p) != Life.ACTIVE:
        return []
    records = [v.load_indicator(g.store,p,k)[0] for k in v.VerificationKind]
    return list(v.verification_presentation([x for x in records if x],profile_id=p,
        audience=VisibilityAudience.DISCOVERABLE,now_epoch=int(g.clock())).indicators)


def handle(g, p, data):
    require(isinstance(data, dict) and isinstance(data.get("operation"), str))
    op = data["operation"]
    if op == "VISIBILITY":
        require(set(data)=={"operation","kind","visible"} and type(data["visible"]) is bool)
        g._ordinary(p)
        item, version = v.load_indicator(g.store,p,v.VerificationKind(data["kind"]))
        require(item and (not data["visible"] or v.effective_state(item, now_epoch=int(g.clock())) == v.VerificationState.VERIFIED))
        change = v.set_indicator_visibility(item, actor_profile_id=p,user_visible=data["visible"],
                                            current_generation=g.store.marker(str(p)).generation)
        v.persist_indicator(g.store,change.indicator,expected_version=version)
        g.store.advance(change.marker)
        return {"indicators":badges(g,p)}
    role = None if op in ("MINE","APPEAL") else role_for(g,p)
    if op in ("QUEUE","MINE"):
        require(set(data)<= {"operation","after"})
        return page(g,p,role,data.get("after",""))
    require(set(data)=={"operation","caseId","version","reason"} and
            isinstance(data["caseId"],str) and len(data["caseId"])<=128 and type(data["version"]) is int)
    c, version = s.load_case(g.store,data["caseId"])
    require(c and c.version == data["version"])
    reason = data["reason"]
    require(isinstance(reason,str) and len(reason)<=600 and "\0" not in reason)
    q = c.subject_profile_id
    who = dict(actor_id=str(p),role=role)
    if op == "OPEN":
        require(available(c,p,role) and role != Role.TRIAGE)
        evidence = g.store.db.execute("SELECT data FROM private_evidence WHERE ref=? AND profile=?",
                                     (c.evidence_ref,str(c.reporter_profile_id))).fetchone()
        require(evidence and sha256(evidence[0].encode()).hexdigest()==c.evidence_digest)
        history = g.store.db.execute(
            "SELECT operation,reason,stamp FROM pb_reviews WHERE case_id=? AND operation NOT IN ('LIST','OPEN') ORDER BY stamp",
            (c.case_id,)).fetchall()
        log(g,p,c,op)
        return {"statement":evidence[0],"history":[list(row) for row in history]}
    require(reason.strip())
    if op in ("UPHOLD","REVERSE","DISMISS","WARNING",*SANCTIONS):
        require(g.store.db.execute(
            "SELECT 1 FROM pb_reviews WHERE case_id=? AND actor=? AND operation='OPEN' AND stamp>=?",
            (c.case_id,str(p),int(g.clock())-1800)).fetchone())
    if op == "APPEAL":
        updated = s.request_appeal(c,subject_profile_id=p)
    else:
        require(op in available(c,p,role))
        if op in ("TRIAGE","REVIEW"):
            updated=s.advance_case(c,target=State.TRIAGED if op=="TRIAGE" else State.REVIEWING,**who)
        elif op in ("UPHOLD","REVERSE","DISMISS"):
            updated=c
            if op != "UPHOLD":
                updated=s.no_action(c,**who)
            if op=="REVERSE" and c.action.value in SANCTIONS and g._state(q)==SANCTIONS[c.action.value]:
                # Never restore discovery automatically or undo another case.
                others=g.store.db.execute(
                    "SELECT count(*) FROM records WHERE tab='safety' AND key<>? AND value LIKE ? AND (value LIKE ? OR value LIKE ? OR value LIKE ?)",
                    (c.case_id,'%"subject_profile_id":"'+str(q)+'"%',*['%"action":"'+k+'"%' for k in SANCTIONS])).fetchone()[0]
                if not others:
                    profile,pv=g._profile(q)
                    review=lifecycle_transition(profile.lifecycle,Life.APPEAL_REVIEW,Authority.REVIEW)
                    dest=lifecycle_transition(review,Life.DEACTIVATED,Authority.REVIEW)
                    persist_profile(g.store,replace(profile,lifecycle=dest),expected_version=pv)
                    g._write_state(q,dest)
                    g._advance(q,"SAFETY_REVIEW")
            updated=s.close_case(updated,**who)
        else:
            profile,pv=g._profile(q)
            if op in SANCTIONS:
                require(profile.lifecycle in (Life.ACTIVE,Life.DEACTIVATED))
            change=s.apply_action(c,profile,action=Action(op),current_generation=g.store.marker(str(q)).generation,
                                  human_reviewed=True,**who)
            updated=change.case
            if profile.lifecycle!=change.lifecycle:
                persist_profile(g.store,replace(profile,lifecycle=change.lifecycle),expected_version=pv)
                g._write_state(q,change.lifecycle)
            g.store.advance(change.subject_marker)
    log(g,p,c,op,reason)
    s.persist_case(g.store,updated,expected_version=version)
    return {"state":updated.state.value}


def wallet_proof(store, profile, now, expiry=None):
    """Only invoked by the authenticated wallet edge. No identity claim."""
    p=s.ProfileId(profile)
    kind=v.VerificationKind.ACCOUNT_CONTROL
    old, version=v.load_indicator(store,p,kind)
    gen=store.marker(str(p)).generation
    if expiry is None:
        if not old:
            return
        change=v.revoke_indicator(old,source=v.VerificationSource.WALLET,current_generation=gen)
    else:
        change=v.issue_indicator(profile_id=p,kind=kind,source=v.VerificationSource.WALLET,
            source_version="wallet-challenge-v1",issued_at_epoch=now,expires_at_epoch=expiry,
            current_generation=gen,user_visible=bool(old and old.user_visible))
    indicator=replace(change.indicator,version=(old.version+1 if old else 1))
    v.persist_indicator(store,indicator,expected_version=version)
    store.advance(change.marker)
