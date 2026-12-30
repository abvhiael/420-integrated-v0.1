"""Native HTTP clients using actual Media and Search owner contracts.

No invented Wallet/Rights/Resource HTTP route, no direct Pay/Compute calls.
Caller-supplied session bearer is forwarded only to the pinned Media origin.
The launcher deliberately exposes public reads only until DT-R04.
"""
from __future__ import annotations
from urllib.parse import quote,urlencode
import re
import threading
import time
from datetime import datetime, timezone
from .transport import Transport, NativeError
from .ecosystem import SERVICE_IDS, assert_direct_call_allowed

def obj(value):
    if not isinstance(value,dict): raise NativeError("UPSTREAM_SCHEMA",502)
    return value

def segment(value):
    if not isinstance(value,str) or not re.fullmatch(r"[A-Za-z0-9._:-]{1,160}",value) or value in (".",".."):
        raise NativeError("INVALID_RESOURCE_ID",400)
    return quote(value,safe="")

def page_query(cursor="",limit=24,*,max_cursor=4096):
    if type(limit) is not int or not 1<=limit<=100 or not isinstance(cursor,str) or len(cursor.encode())>max_cursor:
        raise NativeError("INVALID_PAGE",400)
    return urlencode({"limit":limit,**({"cursor":cursor} if cursor else {})})

def media_page(data):
    data=obj(data)
    if not isinstance(data.get("items"),list) or len(data["items"])>200 or not isinstance(data.get("next_cursor",""),str):
        raise NativeError("UPSTREAM_SCHEMA",502)
    if any(not isinstance(x,dict) for x in data["items"]): raise NativeError("UPSTREAM_SCHEMA",502)
    return data

class MediaClient:
    def __init__(self, transport, chain_id, network, *, guard=None):
        self.transport,self.chain_id,self.network=transport,chain_id,network
        self.guard=guard

    def _call(self,method,path,*,payload=None,session=None,key=None):
        if self.guard: self.guard()
        if method!="GET" and not session: raise NativeError("MEDIA_SESSION_REQUIRED",401)
        if method in ("POST","DELETE") and not key: raise NativeError("IDEMPOTENCY_REQUIRED",400)
        value=self.transport.request(method,path,payload=payload,token=session,key=key)
        envelope=obj(value)
        if envelope.get("version")!="v1" or "data" not in envelope: raise NativeError("MEDIA_API_VERSION",502)
        return obj(envelope["data"])

    def compatibility(self):
        c=self._call("GET","/v1/compatibility")
        if (c.get("service_id")!=SERVICE_IDS["420Media"] or c.get("api_version")!="v1"
            or type(c.get("compatibility_major")) is not int or c["compatibility_major"]!=1
            or type(c.get("minimum_client_major")) is not int or c["minimum_client_major"]!=1
            or type(c.get("chain_id")) is not int or c["chain_id"]!=self.chain_id or c.get("network")!=self.network):
            raise NativeError("MEDIA_COMPATIBILITY_MISMATCH",502)
        return c

    def capabilities(self):
        c=self._call("GET","/v1/capabilities")
        if (c.get("service_id")!=SERVICE_IDS["420Media"] or c.get("api_version")!="v1"
            or type(c.get("compatibility_major")) is not int or c["compatibility_major"]!=1
            or not isinstance(c.get("features"),dict) or not isinstance(c.get("resources"),list)):
            raise NativeError("MEDIA_CAPABILITY_MISMATCH",502)
        return c

    def assets(self,cursor="",limit=24):
        return media_page(self._call("GET","/v1/assets?"+page_query(cursor,limit,max_cursor=512)))

    def channel(self,creator,cursor="",limit=24):
        if not re.fullmatch(r"0x[0-9a-f]{40}",creator):raise NativeError("INVALID_CREATOR",400)
        p=media_page(self._call("GET","/v1/channel-publications/"+creator+"?"+page_query(cursor,limit,max_cursor=512)))
        if len(p["items"])>limit or any(x.get("owner_ref")!=creator or x.get("status")!="PUBLISHED" or x.get("visibility")!="PUBLIC" for x in p["items"]):raise NativeError("CHANNEL_SCOPE_MISMATCH",502)
        return p

    def library(self,cursor,limit,session,wallet):
        if not session or not re.fullmatch(r"0x[0-9a-f]{40}",wallet):raise NativeError("MEDIA_SESSION_REQUIRED",401)
        p=media_page(self._call("GET","/v1/library?"+page_query(cursor,limit,max_cursor=512),session=session))
        if len(p["items"])>limit or any(x.get("owner_ref")!=wallet or not re.fullmatch(r"dt-[0-9a-f]{64}",str(x.get("id",""))) for x in p["items"]):raise NativeError("LIBRARY_SCOPE_MISMATCH",502)
        return p

    def asset(self,asset_id):
        if isinstance(asset_id,str) and re.fullmatch(r"dt-[0-9a-f]{64}",asset_id):return self.publication("GET","publications/"+asset_id)
        item=self._call("GET","/v1/assets/"+segment(asset_id))
        if item.get("id")!=asset_id: raise NativeError("MEDIA_ASSET_SUBSTITUTION",502)
        return item

    def search(self,query,cursor="",limit=24):
        if not isinstance(query,str) or not query.strip() or len(query.encode())>512: raise NativeError("INVALID_QUERY",400)
        # Media exposes an owner projection page, not a text query.
        data=media_page(self._call("GET","/v1/search?"+page_query(cursor,limit,max_cursor=512)))
        terms=query.casefold().split()
        def matches(item):
            parts=[item.get(k,"") for k in ("id","title","subtitle","snippet")]
            tags=item.get("tags",[])
            if isinstance(tags,list): parts+=tags
            return all(term in " ".join(x for x in parts if isinstance(x,str)).casefold() for term in terms)
        return {"items":[x for x in data["items"] if matches(x)],"next_cursor":data.get("next_cursor","")}

    def scoped_upload(self,method,path,payload,session,key):
        if not session or not ((method=="POST" and (path=="uploads/admit" or re.fullmatch(r"uploads/[0-9a-f]{64}/(chunk|finish|abandon)",path))) or (method=="GET" and re.fullmatch(r"uploads/[0-9a-f]{64}",path))):
            raise NativeError("INVALID_UPLOAD_OPERATION",400)
        value=self._call(method,"/v1/"+path,payload=payload,session=session,key=key)
        if not re.fullmatch(r"[0-9a-f]{64}",str(value.get("upload_id",""))) or not isinstance(value.get("asset_id"),str) or type(value.get("offset")) is not int or type(value.get("size_bytes")) is not int or not 0<=value["offset"]<=value["size_bytes"]<=16<<20 or value.get("chunk_bytes")!=48<<10:
            raise NativeError("UPLOAD_RESPONSE_MISMATCH",502)
        if path!="uploads/admit" and value["upload_id"]!=path.split("/")[1]:raise NativeError("UPLOAD_RESPONSE_SUBSTITUTION",502)
        return value

    def published(self,cursor="",limit=24):
        return media_page(self._call("GET","/v1/publications?"+page_query(cursor,limit,max_cursor=512)))

    def deletion(self,method,path,*,payload=None,session=None,key=None,wallet=None):
        m=re.fullmatch(r"publications/(dt-[0-9a-f]{64})/(deletion|export|hold)",path)
        if not m or not session or method not in ("GET","POST") or method=="POST" and (not key or m[2]=="export"):raise NativeError("INVALID_DELETION_REQUEST",400)
        asset,action=m.groups()
        data=self._call(method,"/v1/"+path,payload=payload,session=session,key=key)
        view=data
        if action=="export":
            if data.get("schema")!="420/media/publication-export/v1" or data.get("chain_id")!=self.chain_id or data.get("network")!=self.network or data.get("provenance_status")!="OWNER_RECORDED_CANONICAL_REFERENCES" or not isinstance(data.get("derivatives"),list):raise NativeError("EXPORT_SCHEMA",502)
            pub=obj(data.get("publication"))
            if pub.get("id")!=asset or pub.get("owner_ref")!=wallet:raise NativeError("EXPORT_SCOPE",502)
            view=obj(data.get("deletion"))
        if view.get("asset_id")!=asset or action!="hold" and view.get("owner_ref")!=wallet or view.get("state") not in ("NOT_REQUESTED","RETENTION_PENDING","LEGAL_OR_CASE_HOLD","PENDING_CANONICAL_RETIREMENT","RETIRED") or view.get("immutable_records_retained") is not True:raise NativeError("DELETION_SCOPE",502)
        for field in ("legal_hold","original_retired","derivatives_retired","local_artifacts_removed"):
            if type(view.get(field)) is not bool:raise NativeError("DELETION_SCHEMA",502)
        if view["state"]=="RETIRED" and not all(view[x] for x in ("original_retired","derivatives_retired","local_artifacts_removed")):raise NativeError("DELETION_INCOMPLETE",502)
        return data

    def publication(self,method,path,*,payload=None,session=None,key=None):
        if not re.fullmatch(r"publications/dt-[0-9a-f]{64}(?:/locator)?",path) or method not in ("GET","POST") or method=="POST" and path.endswith("/locator"):
            raise NativeError("INVALID_PUBLICATION",400)
        value=self._call(method,"/v1/"+path,payload=payload,session=session,key=key)
        asset=path.split("/")[1]
        if path.endswith("/locator"):
            pattern=r"/v1/playback/"+asset+r"/[A-Za-z0-9_-]{1,512}\.[A-Za-z0-9_-]{43}"
            if not re.fullmatch(pattern,str(value.get("path",""))) or type(value.get("version")) is not int or value.get("mime_type") not in ("video/mp4","video/webm"):raise NativeError("PLAYBACK_LOCATOR_MISMATCH",502)
            try:
                expires=datetime.fromisoformat(value["expires_at"].replace("Z","+00:00"))
                if not 0<(expires-datetime.now(timezone.utc)).total_seconds()<=121:raise ValueError()
            except (ValueError,TypeError,KeyError,AttributeError):raise NativeError("PLAYBACK_EXPIRY",502) from None
            return {**value,"path":"/native/media"+value["path"]}
        if value.get("id")!=asset or value.get("status") not in ("DRAFT","PENDING","PROCESSING","READY","PUBLISHED","UNAVAILABLE") or value.get("visibility") not in ("PUBLIC","PRIVATE","UNLISTED") or type(value.get("version")) is not int or value["version"]<=0:
            raise NativeError("PUBLICATION_RESPONSE_MISMATCH",502)
        return value

    def playback(self,method,path,session,byte_range):
        if self.guard:self.guard()
        return self.transport.playback(method,"/v1/"+path,token=session,byte_range=byte_range)

    def prepare_upload(self,payload,session,key):
        data=self._call("POST","/v1/uploads/prepare",payload=payload,session=session,key=key)
        asset=obj(data.get("asset"))
        if asset.get("id")!=payload.get("id") or asset.get("owner_ref")!=payload.get("owner_ref") or not data.get("upload_id"):
            raise NativeError("UPLOAD_RESPONSE_SUBSTITUTION",502)
        return data

    def broadcast(self,method,path,*,payload=None,session=None,key=None,wallet=None):
        uid=r"[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}"
        owner=(path=="broadcasts" or re.fullmatch(r"broadcasts/"+uid+r"(?:/(?:grant|clip|stop))?",path))
        if owner and not session:raise NativeError("MEDIA_SESSION_REQUIRED",401)
        if not owner and not (method=="GET" and path=="broadcast-viewers"):raise NativeError("INVALID_BROADCAST",400)
        if not ((method=="GET" and (path in ("broadcasts","broadcast-viewers") or re.fullmatch(r"broadcasts/"+uid,path))) or (method=="POST" and (path=="broadcasts" or re.fullmatch(r"broadcasts/"+uid+r"/(?:grant|clip|stop)",path)))):raise NativeError("INVALID_BROADCAST",400)
        value=self._call(method,"/v1/"+path,payload=payload,session=session,key=key)
        def view(v):
            if (not isinstance(v,dict) or not re.fullmatch(uid,str(v.get("id",""))) or
                not re.fullmatch(r"0x[0-9a-f]{40}",str(v.get("controller",""))) or
                not re.fullmatch(r"0x[0-9a-f]{64}",str(v.get("stream_ref",""))) or
                v.get("protocol")!="webm-clip-v1" or v.get("status") not in ("CREATED","WAITING","LIVE","INTERRUPTED","CLOSED","EXPIRED","UNAVAILABLE") or
                type(v.get("sequence")) is not int or not 0<=v["sequence"]<=900 or
                not isinstance(v.get("title"),str) or len(v["title"].encode())>120 or
                set(v)-{"id","controller","stream_ref","status","protocol","title","sequence","expires_at","updated_at"}):
                raise NativeError("BROADCAST_RESPONSE_SCHEMA",502)
            if owner and v["controller"]!=wallet:raise NativeError("BROADCAST_OWNER_MISMATCH",502)
            if path=="broadcast-viewers" and (v["status"]!="LIVE" or v["sequence"]<1):raise NativeError("BROADCAST_DISCOVERY_MISMATCH",502)
            return v
        if method=="GET" and path in ("broadcasts","broadcast-viewers"):
            p=media_page(value)
            if len(p["items"])>(128 if owner else 4) or p.get("next_cursor",""):raise NativeError("BROADCAST_PAGE_LIMIT",502)
            return {"items":[view(v) for v in p["items"]],"next_cursor":""}
        if path.endswith("/grant"):
            if set(value)!={"session","credential","expires_at"} or not re.fullmatch(r"[A-Za-z0-9_-]{43}",str(value.get("credential",""))):raise NativeError("BROADCAST_GRANT_SCHEMA",502)
            v=view(value["session"])
            try:
                expiry=datetime.fromisoformat(value["expires_at"].replace("Z","+00:00"))
                if not 0<(expiry-datetime.now(timezone.utc)).total_seconds()<=91:raise ValueError()
            except (ValueError,TypeError,AttributeError,KeyError):raise NativeError("BROADCAST_GRANT_EXPIRY",502) from None
            if v["id"]!=path.split("/")[1]:raise NativeError("BROADCAST_ID_MISMATCH",502)
            return value
        v=view(value)
        if path=="broadcasts" and (v["id"]!=payload.get("id") or v["stream_ref"]!=payload.get("stream_ref")) or path!="broadcasts" and v["id"]!=path.split("/")[1]:raise NativeError("BROADCAST_ID_MISMATCH",502)
        return v

    def livestream_create(self,payload,session,key):
        data=self._call("POST","/v1/livestreams",payload=payload,session=session,key=key)
        if data.get("id")!=payload.get("id") or data.get("controller")!=payload.get("controller"):
            raise NativeError("LIVESTREAM_RESPONSE_SUBSTITUTION",502)
        return data

    def livestream(self,session_id,controller,session):
        if not session:raise NativeError("MEDIA_SESSION_REQUIRED",401)
        data=self._call("GET","/v1/livestreams/"+segment(session_id)+"?"+urlencode({"controller":controller}),session=session)
        if data.get("id")!=session_id or data.get("controller")!=controller:raise NativeError("LIVESTREAM_RESPONSE_SUBSTITUTION",502)
        return data

    def livestream_action(self,session_id,action,payload,session,key):
        if action not in ("start","stop"): raise NativeError("INVALID_ACTION",400)
        data=self._call("POST","/v1/livestreams/"+segment(session_id)+"/"+action,payload=payload,session=session,key=key)
        if data.get("id")!=session_id or data.get("controller")!=payload.get("controller"):
            raise NativeError("LIVESTREAM_RESPONSE_SUBSTITUTION",502)
        return data

    def subscribe(self,payload,session,key):
        data=self._call("POST","/v1/notifications/subscriptions",payload=payload,session=session,key=key)
        if any(data.get(k)!=payload.get(k) for k in ("id","user_ref","topic","channel","promotional_opt_in")):
            raise NativeError("SUBSCRIPTION_RESPONSE_SUBSTITUTION",502)
        return data

    def unsubscribe(self,subscription_id,user_ref,session,key):
        segment(user_ref)
        data=self._call("DELETE","/v1/notifications/subscriptions/"+segment(subscription_id)+"?"+urlencode({"user_ref":user_ref}),session=session,key=key)
        if data.get("id")!=subscription_id or data.get("deleted") is not True:
            raise NativeError("UNSUBSCRIBE_RESPONSE_MISMATCH",502)
        return data

    def signing_intent(self,payload,session,key):
        if payload.get("chain_id")!=self.chain_id or payload.get("network")!=self.network:
            raise NativeError("SIGNING_NETWORK_MISMATCH",409)
        value=self._call("POST","/v1/signing/intents",payload=payload,session=session,key=key)
        if value.get("domain")!="420/MEDIA/API/SIGNING/V1" or any(value.get(k)!=payload.get(k) for k in ("wallet","chain_id","network","action","resource_id","payload_hash")) or not value.get("nonce") or not value.get("expires_at"):
            raise NativeError("SIGNING_INTENT_MISMATCH",502)
        try:
            expiry=datetime.fromisoformat(value["expires_at"].replace("Z","+00:00"))
            if expiry.tzinfo is None or expiry<=datetime.now(timezone.utc): raise ValueError()
        except (ValueError,TypeError,AttributeError):
            raise NativeError("SIGNING_INTENT_EXPIRED",502) from None
        return value

    def publication_cases(self,method,asset_id,session,key=None,payload=None,review=False):
        if not session or not isinstance(asset_id,str) or not re.fullmatch(r"dt-[0-9a-f]{64}",asset_id) or method not in ("GET","POST"):
            raise NativeError("INVALID_CASE_REQUEST",400)
        if method=="POST" and (not key or not isinstance(payload,dict) or payload.get("action") not in (("HIDE","TAKEDOWN","AGE_RESTRICT","DISMISS","RESTORE","UPHOLD") if review else ("REPORT","APPEAL"))):
            raise NativeError("INVALID_CASE_REQUEST",400)
        data=self._call(method,"/v1/moderation/cases/"+asset_id+("/review" if review else ""),payload=payload,session=session,key=key)
        if data.get("asset_id")!=asset_id or type(data.get("revision")) is not int or not 0<=data["revision"]<=64 or type(data.get("restricted")) is not bool or not isinstance(data.get("events"),list) or len(data["events"])>64:
            raise NativeError("CASE_RESPONSE_SCOPE",502)
        for event in data["events"]:
            if not isinstance(event,dict) or not review and any(k in event for k in ("actor","digest","previous")) or not isinstance(event.get("id"),str) or not isinstance(event.get("case_id"),str):
                raise NativeError("CASE_RESPONSE_SCOPE",502)
        return data

    def moderation_queue(self,cursor,limit,session):
        if not session:raise NativeError("MODERATOR_SESSION_REQUIRED",401)
        p=media_page(self._call("GET","/v1/moderation/queue?"+page_query(cursor,limit,max_cursor=512),session=session))
        if len(p["items"])>limit or any(not re.fullmatch(r"dt-[0-9a-f]{64}",str(x.get("asset_id",""))) or type(x.get("revision")) is not int or type(x.get("restricted")) is not bool for x in p["items"]):raise NativeError("CASE_QUEUE_SCOPE",502)
        return p

    def report(self,payload,session,key):
        return self._call("POST","/v1/moderation/reports",payload=payload,session=session,key=key)

    def appeal(self,decision_id,payload,session,key):
        return self._call("POST","/v1/moderation/decisions/"+segment(decision_id)+"/appeals",payload=payload,session=session,key=key)

class SearchClient:
    def __init__(self,transport,chain_id,guard=None): self.transport,self.chain_id,self.guard=transport,chain_id,guard

    def _snapshot(self,s):
        s=obj(s)
        chain,head,safe,finalized,confirmations=(s.get("chainId"),s.get("indexedHeight"),s.get("safeHeight",0),s.get("finalizedHeight",0),s.get("confirmations",0))
        if any(type(x) is not int for x in (chain,head,safe,finalized,confirmations)) or chain!=self.chain_id or head<=0 or not 0<=finalized<=safe<=head:
            raise NativeError("SEARCH_CHECKPOINT_MISMATCH",502)
        block=s.get("indexedBlockHash","")
        if not isinstance(block,str) or not re.fullmatch(r"0x[0-9a-fA-F]{64}",block) or int(block,16)==0:
            raise NativeError("SEARCH_CHECKPOINT_MISMATCH",502)
        mode=s.get("finalityMode")
        if not ((mode=="head" and safe==finalized==confirmations==0) or (mode=="confirmations" and safe>0 and finalized==0 and confirmations>0) or (mode=="finalized" and finalized>0 and confirmations==0)):
            raise NativeError("SEARCH_CHECKPOINT_MISMATCH",502)
        return s

    def readiness(self):
        if self.guard: self.guard()
        c=obj(self.transport.request("GET","/v1/capabilities"))
        if c.get("api")!="420-search-http-v1" or not isinstance(c.get("endpoints"),list) or "search" not in c["endpoints"]:
            raise NativeError("SEARCH_API_MISMATCH",502)
        s=obj(self.transport.request("GET","/v1/readiness"))
        if s.get("ok") is not True: raise NativeError("SEARCH_UNREADY")
        self._snapshot(s)
        return s

    def search(self,query,cursor="",limit=24):
        if not isinstance(query,str) or not query.strip() or len(query.encode())>512: raise NativeError("INVALID_QUERY",400)
        if self.guard: self.guard()
        data=obj(self.transport.request("GET","/v1/search?"+page_query(cursor,limit)+"&"+urlencode({"q":query})))
        if not isinstance(data.get("results"),list) or len(data["results"])>limit or not isinstance(data.get("snapshot"),dict) or data.get("nextCursor") is not None and not isinstance(data.get("nextCursor"),str):
            raise NativeError("SEARCH_SCHEMA",502)
        self._snapshot(data["snapshot"])
        return data

class NotificationsClient:
    def __init__(self,transport,chain_id,network,guard=None):
        self.transport,self.chain_id,self.network,self.guard=transport,chain_id,network,guard
    def _call(self,method,path,*,payload=None,session=None,key=None):
        if self.guard:self.guard()
        if path!="/v1/doobtube/capabilities" and not session:raise NativeError("NOTIFICATIONS_SESSION_REQUIRED",401)
        if method!="GET" and not key:raise NativeError("IDEMPOTENCY_REQUIRED",400)
        e=obj(self.transport.request(method,path,payload=payload,token=session,key=key))
        if e.get("version")!="v1":raise NativeError("NOTIFICATIONS_VERSION",502)
        return obj(e.get("data"))
    def capabilities(self):
        d=self._call("GET","/v1/doobtube/capabilities")
        if d.get("service_id")!=SERVICE_IDS["420Notifications"] or d.get("api_version")!="v1" or type(d.get("chain_id")) is not int or d["chain_id"]!=self.chain_id or d.get("network")!=self.network or d.get("creator_subscriptions") is not True or d.get("in_app_pull") is not True or d.get("external_delivery") is not False:
            raise NativeError("NOTIFICATIONS_SCOPE_MISMATCH",502)
        return d
    def _view(self,v,wallet):
        import hashlib
        v=obj(v)
        creator=v.get("creator_ref")
        if not isinstance(creator,str) or not re.fullmatch(r"0x[0-9a-f]{40}",creator) or v.get("user_ref")!=wallet or type(v.get("revision")) is not int or v["revision"]<1 or type(v.get("active")) is not bool or v.get("channel")!="in_app" or v.get("promotional_consent") is not False or v.get("delivery_status")!=("not_checked" if v["active"] else "cancelled"):
            raise NativeError("NOTIFICATIONS_RESPONSE_SCOPE",502)
        material=json_bytes(["420/NOTIFICATIONS/DOOBTUBE/SUBSCRIPTION/V1",self.chain_id,self.network,wallet,creator,"in_app"])
        if v.get("id")!="dt-sub-"+hashlib.sha256(material).hexdigest():raise NativeError("NOTIFICATIONS_ID_MISMATCH",502)
        if set(v)!={"id","user_ref","creator_ref","revision","active","consent_at","updated_at","channel","promotional_consent","delivery_status"}:raise NativeError("NOTIFICATIONS_RESPONSE_SCHEMA",502)
        return v
    def subscriptions(self,method,path,*,wallet,session,key=None,payload=None,revision=None):
        if not isinstance(wallet,str) or not re.fullmatch(r"0x[0-9a-f]{40}",wallet):raise NativeError("NOTIFICATIONS_WALLET",401)
        base="/v1/doobtube/subscriptions"
        if method=="GET" and path=="creator-subscriptions":
            p=media_page(self._call("GET",base,session=session))
            if len(p["items"])>64 or p.get("next_cursor",""):raise NativeError("NOTIFICATIONS_LIST_LIMIT",502)
            items=[self._view(x,wallet) for x in p["items"]]
            if len({x["id"] for x in items})!=len(items):raise NativeError("NOTIFICATIONS_DUPLICATE",502)
            return {"items":items,"next_cursor":""}
        if method=="POST" and path=="creator-subscriptions":
            if not isinstance(payload,dict) or set(payload)!={"creator_ref","consent","expected_revision"} or payload["consent"] is not True or type(payload["expected_revision"]) is not int or payload["expected_revision"]<0:raise NativeError("INVALID_CONSENT",400)
            v=self._view(self._call("POST",base,payload=payload,session=session,key=key),wallet)
            if v["creator_ref"]!=payload["creator_ref"] or not v["active"]:raise NativeError("NOTIFICATIONS_CONSENT_MISMATCH",502)
            return v
        m=re.fullmatch(r"creator-subscriptions/(dt-sub-[0-9a-f]{64})(/notices)?",path)
        if not m:raise NativeError("INVALID_SUBSCRIPTION",400)
        sid,notices=m.groups()
        if method=="DELETE" and not notices and isinstance(revision,str) and re.fullmatch(r"[1-9][0-9]{0,19}",revision):
            v=self._view(self._call("DELETE",base+"/"+sid+"?"+urlencode({"revision":revision}),session=session,key=key),wallet)
            if v["id"]!=sid or v["active"]:raise NativeError("NOTIFICATIONS_CANCEL_MISMATCH",502)
            return v
        if method=="GET" and notices:
            p=self._call("GET",base+"/"+sid+"/notices",session=session)
            if set(p)!={"items","more","delivery_status"} or not isinstance(p["items"],list) or len(p["items"])>24 or type(p["more"]) is not bool or p["delivery_status"]!=("available_in_app" if p["items"] else "no_new_updates"):raise NativeError("NOTIFICATIONS_NOTICE_SCHEMA",502)
            for v in p["items"]:
                if not isinstance(v,dict) or set(v)!={"id","asset_id","creator_ref","version","updated_at"} or not re.fullmatch(r"dt-notice-[0-9a-f]{64}",str(v.get("id",""))) or not re.fullmatch(r"dt-[0-9a-f]{64}",str(v.get("asset_id",""))) or not re.fullmatch(r"0x[0-9a-f]{40}",str(v.get("creator_ref",""))) or type(v.get("version")) is not int or v["version"]<1:raise NativeError("NOTIFICATIONS_NOTICE_SCHEMA",502)
            return p
        raise NativeError("INVALID_SUBSCRIPTION",400)

def json_bytes(value):
    import json
    return json.dumps(value,ensure_ascii=False,separators=(",",":")).encode()

class NativeRuntime:
    def __init__(self,discovery,*,gateway_configured=False):
        self.discovery=discovery
        self.gateway_configured=gateway_configured
        self.transports={}
        self.lock=threading.Lock()

    def _client(self,name,services):
        assert_direct_call_allowed(name)
        service=services.get(name)
        if not service or not service.endpoint: raise NativeError("DEPENDENCY_UNRESOLVED")
        with self.lock:
            transport=self.transports.get(name)
            if not transport or transport.endpoint!=service.endpoint:
                transport=Transport(service.endpoint)
                self.transports[name]=transport
        def guard():
            latest=self.discovery.load().get(name)
            if latest is None or latest.revision!=service.revision or latest.endpoint!=service.endpoint:
                raise NativeError("DEPENDENCY_ADMISSION_CHANGED")
        if name=="420Media": return MediaClient(transport,self.discovery.chain_id,self.discovery.network,guard=guard)
        if name=="420Search": return SearchClient(transport,self.discovery.chain_id,guard=guard)
        if name=="420Notifications": return NotificationsClient(transport,self.discovery.chain_id,self.discovery.network,guard=guard)
        raise NativeError("NO_NATIVE_HTTP_CONTRACT")

    def media(self):
        client=self._client("420Media",self.discovery.load())
        client.compatibility()
        return client

    def search(self):
        client=self._client("420Search",self.discovery.load())
        client.readiness()
        return client

    def notifications(self):
        client=self._client('420Notifications',self.discovery.load())
        client.capabilities()
        return client

    def status(self):
        deps={name:False for name in SERVICE_IDS}
        discovered=[]
        caps={}
        try:
            services=self.discovery.load()
            discovered=sorted(services)
            deps["420Registry"]=True
            try:
                media=self._client("420Media",services)
                media.compatibility()
                caps=media.capabilities()
                deps["420Media"]=True
            except NativeError: pass
            try:
                self._client("420Search",services).readiness()
                deps["420Search"]=True
            except NativeError: pass
            try:
                self._client("420Notifications",services).capabilities()
                deps["420Notifications"]=True
            except NativeError: pass
        except NativeError: pass
        media_ready=deps["420Registry"] and deps["420Media"]
        resources=caps.get("resources",[])
        features=caps.get("features",{})
        # Signed records alone do not prove owner health, user authorization,
        # storage commitments or downstream payment/compute readiness.
        workflows={
            "public_read":media_ready and "assets" in resources,
            "media_search":media_ready and "search" in resources,
            "ecosystem_search":deps["420Registry"] and deps["420Search"],
            "identity_profile":False,
            "upload":bool(media_ready and self.gateway_configured and features.get("media.scoped_upload_v1") is True),"livestream":bool(media_ready and self.gateway_configured and features.get("media.browser_broadcast_v1") is True),"subscriptions":bool(media_ready and self.gateway_configured and deps["420Notifications"] and features.get("media.channel_publications_v1") is True),
            "moderation":bool(media_ready and self.gateway_configured and features.get("media.publication_cases_v1") is True),"preferences":self.gateway_configured,
        }
        return {"dependencies":deps,"discovered":discovered,"workflows":workflows,
                "media_features":{k:v for k,v in features.items() if isinstance(k,str) and type(v) is bool},
                "degraded":not all(workflows.values()),
                "mutation_gateway":"CONFIGURED_NOT_LIVE_QUALIFIED" if self.gateway_configured else "UNAVAILABLE",
                "public_ready":workflows["public_read"]}
