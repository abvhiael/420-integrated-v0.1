"""Private transactional notification outbox and canonical owner feed.

The owner receives only a recipient, opaque event commitment, allowlisted kind
and bounded lifetime. Pair/consent/case references remain inside PuffBuddies.
"""
from hashlib import sha256
import json
import re
from puffbuddies.domain.types import ProfileId,RelationshipState,LifecycleState
from puffbuddies.domain.matching import load_pair
from puffbuddies.domain.eligibility_persistence import load_eligibility
from puffbuddies.api.hardening import ApiDenied,DependencyUnavailable
from puffbuddies.integrations.native_transport import NativeTransport,ProviderOrigin

KINDS={"matched":"matches","message_available":"messages","account_update":"account","eligibility_update":"account","safety_update":"safety"}
LABELS={"matched":"New match","message_available":"Message available","account_update":"Account update","eligibility_update":"Eligibility update","safety_update":"Safety update"}
ROUTES={"matched":"matches","message_available":"matches","account_update":"settings","eligibility_update":"entry","safety_update":"safety"}
TABLE="notification_event"
PREFS="notification_preferences"
TTL=7*86400
EVENT=re.compile(r"^[0-9a-f]{64}$")
TERMINAL={LifecycleState.DELETE_REQUESTED,LifecycleState.DELETION_IN_PROGRESS,LifecycleState.DELETION_COMPLETE,LifecycleState.RETAINED_EVIDENCE_ONLY}

def stage(store,recipient,kind,source,now,*,peer=None,epoch=0):
    if kind not in KINDS or not store.exists(str(recipient)):return
    peer=peer or recipient
    if not store.exists(str(peer)):return
    eid=sha256(json.dumps(["PuffBuddies/notice/v1",str(recipient),str(peer),kind,source,epoch],separators=(",",":")).encode()).hexdigest()
    if store.get(TABLE,eid):return
    if kind in ("account_update","eligibility_update"):
        for row in store.notice_rows(str(recipient),limit=10000):
            if row.values["kind"]==kind and row.values["status"] not in ("suppressed","retired"):
                store.put(TABLE,row.key,{**row.values,"status":"suppressed"},expected_version=row.version)
    # Bounded private retention; capacity failure never rolls back a user safety action.
    if store.db.execute("SELECT count(*) FROM records WHERE tab=?",(TABLE,)).fetchone()[0]>=50000:return
    store.put(TABLE,eid,{"left_profile_id":str(recipient),"right_profile_id":str(peer),"kind":kind,"source":source,
        "epoch":epoch,"created":now,"expires":now+TTL,"status":"pending" if preferences(store,recipient)[KINDS[kind]] else "suppressed"},expected_version=None)

def preferences(store,p):
    row=store.get(PREFS,str(p))
    return {k:bool(row.values[k]) if row else True for k in ("matches","messages","account","safety")}

def save_preferences(store,p,values):
    if not isinstance(values,dict) or set(values)!={"matches","messages","account","safety"} or any(type(v) is not bool for v in values.values()):raise ApiDenied("notification preferences")
    store.put_current(PREFS,str(p),{"profile_id":str(p),**values})
    # Disabling a category invalidates pending and delivered events; reenabling
    # does not resurrect a previously suppressed notification.
    for row in store.notice_rows(str(p),limit=10000):
        if not values[KINDS[row.values["kind"]]] and row.values["status"] not in ("suppressed","retired"):
            store.put(TABLE,row.key,{**row.values,"status":"suppressed"},expected_version=row.version)
    return preferences(store,p)

def current(gateway,row):
    v=row.values;p=ProfileId(v["left_profile_id"]);q=ProfileId(v["right_profile_id"])
    if v["status"] in ("suppressed","retired") or int(gateway.clock())>=v["expires"] or not gateway.store.exists(str(p)) or gateway._state(p) in TERMINAL or not preferences(gateway.store,p)[KINDS[v["kind"]]]:return False
    if v["kind"] in ("matched","message_available"):
        if not gateway.store.exists(str(q)):return False
        pair,_=load_pair(gateway.store,p,q)
        if pair.state!=RelationshipState.MATCHED or pair.consent_epoch!=v["epoch"]:return False
        try:gateway._matched(p,q)
        except (PermissionError,ValueError):return False
    elif v["kind"]=="account_update":
        state=gateway.store.get("lifecycle",str(p))
        if state is None or gateway._state(p).value+":"+str(state.values["version"])!=v["source"]:return False
    elif v["kind"]=="eligibility_update":
        rec=gateway._elig(p)
        if rec.state.value!=v["source"].split(":",1)[0]:return False
    elif v["kind"]=="safety_update":
        # Only the recipient's generic status; no peer or report contents.
        case,_,version=v["source"].partition(":")
        row=gateway.store.get("safety",case)
        if row is None or str(row.version)!=version:return False
        data=row.values
        if str(p)!=data["actor_profile_id"] and (str(p)!=data["subject_profile_id"] or data["status"] not in ("RESTRICTED_PENDING_REVIEW","ACTIONED","APPEALED","CLOSED")):return False
    else:return False
    return True

class NotificationOwner:
    def __init__(self,origin,key,providers):
        self.providers=providers
        self.transport=NativeTransport(ProviderOrigin(origin),timeout=4,max_bytes=32768,private_path="/events/420Notifications",service_credential=key)
    def call(self,op,p,**kwargs):
        try:
            self.providers.chain.service("420Notifications")
            return self.transport.request("POST","/events/420Notifications",{"operation":op,"recipient_ref":str(p),**kwargs})
        except Exception:raise DependencyUnavailable("Notifications owner unavailable") from None
    def deliver(self,row):
        v=row.values
        out=self.call("deliver",v["left_profile_id"],event_id=row.key,kind=v["kind"],created=v["created"],expires=v["expires"])
        if set(out)!={"event_id","status"} or out["event_id"]!=row.key or out["status"] not in ("delivered","suppressed"):raise DependencyUnavailable("invalid notification receipt")
        return out["status"]
    def feed(self,p):
        out=self.call("feed",p)
        if set(out)!={"recipient_ref","items"} or out["recipient_ref"]!=str(p) or not isinstance(out["items"],list) or len(out["items"])>100:raise DependencyUnavailable("invalid feed")
        ids=set()
        for item in out["items"]:
            if not isinstance(item,dict) or set(item)!={"event_id","read"} or not isinstance(item["event_id"],str) or not EVENT.fullmatch(item["event_id"]) or type(item["read"]) is not bool or item["event_id"] in ids:raise DependencyUnavailable("invalid notice")
            ids.add(item["event_id"])
        return out["items"]
    def cancel(self,p,eid):
        out=self.call("cancel",p,event_id=eid)
        if out!={"event_id":eid,"cancelled":True}:raise DependencyUnavailable("invalid cancellation receipt")
    def read(self,p,eid):
        out=self.call("read",p,event_id=eid)
        if set(out)!={"event_id","read"} or out["event_id"]!=eid or type(out["read"]) is not bool:raise DependencyUnavailable("invalid read receipt")
        return out["read"]

def set_status(store,row,status):
    # Revalidation may itself persist an eligibility transition and suppress
    # this event. Re-read the canonical row; do not resurrect suppressed events.
    latest=store.get(TABLE,row.key)
    if latest is None:return
    old=latest.values["status"]
    if old==status or old=="retired" or old=="suppressed" and status=="delivered":return
    store.put(TABLE,row.key,{**latest.values,"status":status},expected_version=latest.version)

def flush(gateway,recipient=None,limit=8):
    # Caller owns transaction. Delivery owner has no callback to this service;
    # repeat after ambiguous response is idempotent. No user mutation depends on it.
    if gateway.notice_owner is None:return
    # Retire previously delivered/queued notices after explicit local suppression.
    for row in gateway.store.notice_rows(str(recipient) if recipient else None,status="suppressed",limit=limit):
        try:gateway.notice_owner.cancel(row.values["left_profile_id"],row.key)
        except DependencyUnavailable:continue
        set_status(gateway.store,row,"retired")
    for row in gateway.store.notice_rows(str(recipient) if recipient else None,pending=True,limit=limit):
        try:allowed=current(gateway,row)
        except DependencyUnavailable:continue
        if not allowed:status="suppressed"
        else:
            try:status=gateway.notice_owner.deliver(row)
            except DependencyUnavailable:continue
        set_status(gateway.store,row,status)

def suppress_pair(store,p,q):
    for recipient,peer in ((p,q),(q,p)):
        for row in store.notice_rows(str(recipient),limit=10000):
            v=row.values
            if v["right_profile_id"]==str(peer) and v["kind"] in ("matched","message_available") and v["status"] not in ("suppressed","retired"):
                store.put(TABLE,row.key,{**v,"status":"suppressed"},expected_version=row.version)

def project(gateway,p):
    flush(gateway,p)
    items=[]
    for notice in gateway.notice_owner.feed(p):
        row=gateway.store.get(TABLE,notice["event_id"])
        if row is None or row.values["left_profile_id"]!=str(p) or row.values["status"]!="delivered":continue
        if not current(gateway,row):
            set_status(gateway.store,row,"suppressed")
            continue
        kind=row.values["kind"]
        items.append({"notificationId":row.key,"kind":kind.upper(),"label":LABELS[kind],"read":notice["read"],"authoritative":False})
        if len(items)>=50:break
    return {"items":items,"unread":sum(not x["read"] for x in items)}

def open_notice(gateway,p,payload):
    if not isinstance(payload,dict) or set(payload)!={"notificationId"} or not isinstance(payload["notificationId"],str) or not EVENT.fullmatch(payload["notificationId"]):raise ApiDenied("notice reference")
    eid=payload["notificationId"];row=gateway.store.get(TABLE,eid)
    if row is None or row.values["left_profile_id"]!=str(p) or row.values["status"]!="delivered" or not current(gateway,row):raise ApiDenied("notice unavailable")
    if not gateway.notice_owner.read(p,eid):raise ApiDenied("notice unavailable")
    # A fixed local navigation target, not a capability, URL or relationship ID.
    return {"route":ROUTES[row.values["kind"]],"read":True,"authoritative":False}
