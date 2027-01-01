"""PB-R04 concrete domain gateway. No browser field is an authority grant."""
from dataclasses import replace, dataclass
from email.parser import BytesParser
from email import policy as mail_policy
from hashlib import sha256
import io
import base64
import re
import secrets
import time
from typing import Mapping
from PIL import Image, ImageOps, UnidentifiedImageError
from puffbuddies.api.hardening import ApiDenied, DependencyUnavailable, GatewayResult, MediaBody, ROUTES
from puffbuddies.domain.age_verification import AgeVerificationRequest, consume_verification_response
from puffbuddies.domain.eligibility_state import initial_eligibility, apply_authoritative_projection
from puffbuddies.domain.eligibility_persistence import load_eligibility, persist_eligibility
from puffbuddies.domain.eligibility_authorization import bind_current_eligibility
from puffbuddies.domain.authorization import AuthorizationContext, PrincipalKind
from puffbuddies.domain.types import ProfileId, LifecycleState, EligibilityState, IntentMode, VisibilityAudience, RelationshipState, CannabisUse
from puffbuddies.domain.profiles import (
    PROFILE_TEXT_LIMITS, PROFILE_PRESENTATION_KEYS, ProfileVisibility, create_profile, edit_profile,
    load_profile, persist_profile, persist_visibility, default_profile_visibility,
    change_profile_visibility, activate_or_reactivate_profile, deactivate_profile,
    request_profile_deletion, visible_profile_fields, encode_profile, profile_complete, EDITABLE_LIFECYCLES,
)
from puffbuddies.domain.state_machines import Authority, lifecycle_transition
from puffbuddies.domain.discovery import (
    CoarseDistanceBand, DiscoveryPreferencesRecord, DiscoverySubject, DiscoveryCandidate,
    discover, persist_discovery_preferences, load_discovery_preferences, common_modes,
)
from puffbuddies.domain.matching import (
    load_pair, load_intent, persist_pair, persist_intent, MatchingContext,
    bind_pair_relationship, record_like, record_pass, form_match, unmatch, require_consent_epoch,
)
from puffbuddies.domain.safety import block_pair, submit_report, persist_case, ReportClass
from puffbuddies.domain.messaging_eligibility import MessagingEligibilityPair, require_ordinary_messaging
from puffbuddies.domain.messenger_integration import prepare_conversation_request, MessengerAccountBinding
from puffbuddies.domain.verification_reputation import VerificationKind, load_indicator, verification_presentation
from puffbuddies.domain.premium_entitlements import PremiumFeature, PremiumDenied, load_entitlement, entitlement_features
from puffbuddies.domain.subscriptions import catalogue, active_tier, Tier
from puffbuddies.integrations.native_transport import ProviderUnavailable
from puffbuddies.persistence.revocation import DerivedAuthorityToken, next_revocation
from puffbuddies.domain.profile_details import parse_cannabis, cannabis_self, use_for, allowed_for, FIELD_MAP
from puffbuddies.storage.private_objects import PrivateObjects
from puffbuddies.domain.discovery_paging import AreaPolicy, Continuations, Position
from puffbuddies.integrations.messenger_bridge import DEVICE,PAIR
from threading import BoundedSemaphore
from puffbuddies.domain import notice_delivery as notices

REF=re.compile(r"^pb-[0-9a-f]{48}$")
OPAQUE=re.compile(r"^[A-Za-z0-9._:-]{1,160}$")
AREA=re.compile(r"^[A-Za-z0-9_-]{1,32}$")
# Private, coarse area identifiers are supplied by an authorized area catalogue,
# never inferred from a free-form address or precise coordinates.
DISTANCES={"LOCAL":CoarseDistanceBand.NEARBY,"REGIONAL":CoarseDistanceBand.REGIONAL,"WIDE":CoarseDistanceBand.DISTANT}

def shape(value, required=(), optional=()):
    if not isinstance(value,Mapping) or not set(required)<=set(value) or set(value)-set(required)-set(optional):
        raise ApiDenied("invalid request schema")
    return value

def text(value,limit,*,nonempty=False):
    if not isinstance(value,str) or len(value)>limit or "\0" in value or (nonempty and not value.strip()):
        raise ApiDenied("invalid text")
    return value

def target(value):
    if not isinstance(value,str) or not REF.fullmatch(value):
        raise ApiDenied("invalid private profile reference")
    return ProfileId(value)

@dataclass(frozen=True)
class HandoffPorts:
    """Explicit trusted adapters for owner functions implemented in PB-R10/11.

    Missing adapters are unavailable, never a permissive acknowledgement.
    Messenger bindings are transient and must be independently authorized.
    """
    messenger_bindings: object=None
    messenger_entry: object=None
    notification_feed: object=None
    notification_device: object=None
    premium_reconcile: object=None

from puffbuddies.api import reviews

class DomainGateway:
    def __init__(self,store,providers,*,eligibility_policy,premium_policy,area_cells=(),
                 ports=None,clock=time.time,area_links=(),messenger=None,notice_owner=None,billing=None):
        self.store,self.providers=store,providers
        self.policy,self.premium_policy=eligibility_policy,premium_policy
        self.cells=frozenset(area_cells)
        if len(self.cells)>256 or any(not AREA.fullmatch(x) for x in self.cells):
            raise ValueError("invalid approved coarse area catalogue")
        self.ports=ports or HandoffPorts()
        self.clock=clock
        self.messenger=messenger
        self.notice_owner=notice_owner
        self.billing=billing
        if notice_owner is not None:self.store.notification_enabled=True
        self.messenger_slots=BoundedSemaphore(4)
        self.objects=PrivateObjects(store)
        self.areas=AreaPolicy(self.cells,area_links)
        self.continuations=Continuations(clock)
        self.handlers={
            "session":self.session,"eligibility":self.eligibility,"profile_get":self.profile_get,
            "profile_put":self.profile_put,"profile_media":self.profile_media,
            "profile_preview":self.profile_preview,"media_read":self.media_read,"media_manage":self.media_manage,
            "discovery":self.discovery,"discovery_page":self.discovery_page,
            "discovery_preferences_get":self.discovery_preferences_get,"discovery_preferences_put":self.discovery_preferences_put,"relationship_action":self.relationship_action,
            "matches":self.matches,"messenger_entry":self.messenger_entry,
            "messenger_context":self.messenger_context,"messenger_exchange":None,
            "notifications":self.notifications,"notification_preferences_get":self.notification_preferences_get,
            "notification_preferences_put":self.notification_preferences_put,"notification_open":self.notification_open,"notification_device_post":self.device_post,
            "notification_device_delete":self.device_delete,"safety_action":self.safety_action,"reviews":self.reviews,
            "visibility":self.visibility,"lifecycle":self.lifecycle,
            "deletion_status":self.deletion_status,"verification":self.verification,"premium":self.premium,
            "premium_subscription":self.premium_subscription,
        }
        if set(self.handlers)!={r.route_id for r in ROUTES.values()}:
            raise ValueError("route/gateway mismatch")

    def dispatch(self,route_id,*,session,payload,request_id):
        if route_id not in self.handlers:
            raise ApiDenied("unknown route")
        if int(self.clock())>=session.expires_at_epoch or session.revoked:
            raise ApiDenied("session expired")
        if route_id=="messenger_exchange":
            return self.messenger_exchange(session,payload)
        try:
            # Dependency failure or invalid mutation rolls back local canonical writes.
            # Rate/replay reservation is separate and remains consumed on failure.
            with self.store.transaction():
                p=ProfileId(self.store.subject(session,allow_deleted=route_id in {"session","deletion_status"}))
                if self._state(p) in {LifecycleState.DELETE_REQUESTED,LifecycleState.DELETION_IN_PROGRESS,LifecycleState.DELETION_COMPLETE} and route_id not in {"session","deletion_status"}:
                    raise ApiDenied("deletion state denies participation")
                if route_id in {"premium","premium_subscription"}:
                    status,data=self.handlers[route_id](p,payload,session=session)
                else:
                    status,data=self.handlers[route_id](p,payload)
                if int(self.clock())>=session.expires_at_epoch:
                    raise ApiDenied("session expired")
                gen=self.store.marker(str(p)).generation
                return GatewayResult(status,data,gen)
        except (PermissionError,ValueError,TypeError) as exc:
            raise ApiDenied("application request denied") from None

    def _state(self,p):
        if self.store.marker(str(p)).deletion_complete:return LifecycleState.DELETION_COMPLETE
        row=self.store.get("lifecycle",str(p))
        return LifecycleState.UNREGISTERED if row is None else LifecycleState(row.values["state"])

    def _write_state(self,p,state):
        r=self.store.get("lifecycle",str(p))
        version=1 if r is None else r.values["version"]+1
        self.store.put_current("lifecycle",str(p),{"profile_id":str(p),"state":state.value,"version":version})
        if self.notice_owner is not None and state not in notices.TERMINAL:
            notices.stage(self.store,p,"account_update",state.value+":"+str(version),int(self.clock()))

    def _advance(self,p,reason):
        self.store.advance(next_revocation(str(p),self.store.marker(str(p)).generation,reason))

    def _elig(self,p):
        now=int(self.clock())
        old=load_eligibility(self.store,p)
        current=old[0] if old else initial_eligibility(p,policy_version=self.policy,now_epoch=now)
        req=AgeVerificationRequest(p,self.policy,secrets.token_hex(24),now)
        try:
            reply=self.providers.verify_adult_eligibility(req)
            checked=int(self.clock())
            projection=consume_verification_response(req,reply,now_epoch=checked)
        except Exception:
            # Do not use a cached positive eligibility result when its owner is
            # unavailable. The entire protected operation fails closed.
            raise DependencyUnavailable("current eligibility owner unavailable") from None
        record=apply_authoritative_projection(current,projection,policy_version=self.policy,
                  current_policy_version=self.policy,sequence=current.sequence+1,now_epoch=checked)
        persist_eligibility(self.store,record,expected_version=old[1] if old else None)
        if (current.state,current.policy_version,current.expires_at_epoch,current.source_version)!=(
            record.state,record.policy_version,record.expires_at_epoch,record.source_version):
            self._advance(p,"ELIGIBILITY_CHANGED")
            if self.notice_owner is not None and current.state!=record.state:
                notices.stage(self.store,p,"eligibility_update",record.state.value+":"+str(self.store.marker(str(p)).generation),checked)
        state=self._state(p)
        if state==LifecycleState.UNREGISTERED:
            state=lifecycle_transition(state,LifecycleState.ELIGIBILITY_PENDING,Authority.ENTRY)
            self._write_state(p,state)
        # A failed/pending applicant may only proceed after a new authoritative
        # conclusion. No existing suspension, restriction or deletion is lifted.
        if state==LifecycleState.ELIGIBILITY_FAILED and record.state==EligibilityState.ELIGIBLE:
            state=lifecycle_transition(state,LifecycleState.ELIGIBILITY_PENDING,Authority.ENTRY)
            self._write_state(p,state)
        if state==LifecycleState.ELIGIBILITY_PENDING and record.state==EligibilityState.INELIGIBLE:
            state=lifecycle_transition(state,LifecycleState.ELIGIBILITY_FAILED,Authority.ENTRY)
            self._write_state(p,state)
            self._advance(p,"ELIGIBILITY_FAILED")
        if state==LifecycleState.ELIGIBILITY_PENDING and record.state==EligibilityState.ELIGIBLE:
            state=lifecycle_transition(state,LifecycleState.PROFILE_INCOMPLETE,Authority.ENTRY)
            self._write_state(p,state)
            self._advance(p,"ELIGIBILITY_ADMITTED")
        return record

    def _profile(self,p,required=True):
        profile,version=load_profile(self.store,p)
        if profile is None and required:
            raise ApiDenied("profile required")
        if profile is not None and profile.lifecycle!=self._state(p):
            raise DependencyUnavailable("lifecycle/profile mismatch")
        return profile,version

    def _ordinary(self,p):
        record=self._elig(p)
        if record.state!=EligibilityState.ELIGIBLE or self._state(p)!=LifecycleState.ACTIVE:
            raise ApiDenied("current participation required")
        profile,v=self._profile(p)
        return record,profile,v

    def _policies(self,profile):
        out=[]
        for field in PROFILE_PRESENTATION_KEYS:
            row=self.store.get("visibility",f"{profile.profile_id}:{field}")
            if row is not None:
                v=row.values
                if v["profile_id"]!=str(profile.profile_id) or v["field_key"]!=field:
                    raise DependencyUnavailable("invalid visibility binding")
                out.append(ProfileVisibility(profile.profile_id,field,VisibilityAudience(v["audience"]),v["version"]))
        return tuple(out)

    def _set_policies(self,profile,previous=(),*,override=None):
        old={x.field_key:x.audience for x in previous}
        for k in PROFILE_PRESENTATION_KEYS:
            # New presentation fields default to private; explicit user
            # visibility is required before exposing a field to others.
            audience=override if override is not None else old.get(k,VisibilityAudience.PRIVATE_SELF)
            if override is not None and k in {"pronouns","relationship_intent","media_refs"}:
                audience=VisibilityAudience.PRIVATE_SELF
            item=ProfileVisibility(profile.profile_id,k,audience,profile.visibility_version)
            key=f"{profile.profile_id}:{k}"
            row=self.store.get("visibility",key)
            persist_visibility(self.store,item,expected_version=row.version if row else None)

    def _present_self(self,profile):
        if profile is None:return None
        p=profile.profile_id
        prefs,_=load_discovery_preferences(self.store,p)
        row=self.store.get("cannabis",str(p))
        return {"profileId":str(p),**{k:profile.fields.get(v,"") for k,v in FIELD_MAP.items()},
                "intent":profile.mode.value,"state":profile.lifecycle.value,
                "complete":profile_complete(profile),"mediaRefs":list(profile.media_refs),
                "coarseArea":self._location(p) or "",
                "distanceBand":next((k for k,v in DISTANCES.items() if prefs and v==prefs.max_distance_band),"LOCAL"),
                "discoveryModes":sorted(m.value for m in prefs.modes) if prefs else [profile.mode.value],
                "cannabis":cannabis_self(row.values if row else None),
                "visibility":{x.field_key:x.audience.value for x in self._policies(profile) if x.version==profile.visibility_version}}

    def session(self,p,payload):
        if payload is not None:raise ApiDenied("body denied")
        return 200,{"status":"Session current.","profileId":str(p),"state":self._state(p).value}

    def eligibility(self,p,payload):
        rec=self._elig(p)
        return 200,{"state":rec.state.value,"expiresAt":rec.expires_at_epoch,"policyVersion":rec.policy_version}

    def profile_get(self,p,payload):
        self._elig(p)
        profile,_=self._profile(p,False)
        return 200,{"profile":self._present_self(profile)}

    def profile_put(self,p,payload):
        data=shape(shape(payload,("profile",))["profile"],("displayName","intent"),
                   tuple(k for k in FIELD_MAP if k!="displayName")+("coarseArea","distanceBand","discoveryModes","cannabis"))
        rec=self._elig(p)
        if rec.state!=EligibilityState.ELIGIBLE:raise ApiDenied("eligibility required")
        mode=IntentMode(data["intent"])
        profile,version=self._profile(p,False)
        if profile is None:
            profile=create_profile(p,mode=mode,eligibility=rec.state,lifecycle=self._state(p))
        fields=profile.fields
        for k,v in FIELD_MAP.items():
            if k in data:fields[v]=text(data[k],PROFILE_TEXT_LIMITS[v],nonempty=k=="displayName")
        previous=self._policies(profile)
        out=edit_profile(profile,actor_profile_id=p,display_fields=fields,mode=mode,
                         current_generation=self.store.marker(str(p)).generation)
        persist_profile(self.store,out.profile,expected_version=version)
        self.store.advance(out.marker)
        self._set_policies(out.profile,previous)
        if "coarseArea" in data:
            area=data["coarseArea"]
            if not isinstance(area,str) or (area and area not in self.cells):raise ApiDenied("unapproved coarse area")
            old=self.store.get("location",str(p))
            if area:
                self.store.put_current("location",str(p),{"profile_id":str(p),"encrypted_location_ref":None,
                    "coarse_discovery_cell":area,"version":1 if old is None else old.version+1})
            elif old:self.store.delete("location",str(p),expected_version=old.version)
        prefs,pv=load_discovery_preferences(self.store,p)
        band=DISTANCES.get(data["distanceBand"]) if "distanceBand" in data else (prefs.max_distance_band if prefs else DISTANCES["LOCAL"])
        if band is None:raise ApiDenied("invalid distance band")
        modes=data.get("discoveryModes")
        if modes is not None:
            if not isinstance(modes,list) or not 1<=len(modes)<=3 or len(set(modes))!=len(modes):raise ApiDenied("invalid discovery modes")
            modes=frozenset(IntentMode(x) for x in modes)
        else:modes=prefs.modes if prefs and profile.mode==mode else frozenset({mode})
        old=self.store.get("cannabis",str(p))
        details=parse_cannabis(data["cannabis"]) if "cannabis" in data else cannabis_self(old.values if old else None)
        if "cannabis" in data:
            self.store.put_current("cannabis",str(p),{"profile_id":str(p),**details,"visibility_version":out.profile.visibility_version})
        persist_discovery_preferences(self.store,DiscoveryPreferencesRecord(p,modes,band,
                     allowed_for(details),1 if prefs is None else prefs.version+1),expected_version=pv)
        return 200,{"profile":self._present_self(out.profile)}

    def _media_fields(self,p,q):
        if p==q:
            if self._elig(p).state!=EligibilityState.ELIGIBLE:raise ApiDenied("eligibility required")
            profile,_=self._profile(p)
            if profile.lifecycle not in EDITABLE_LIFECYCLES:raise ApiDenied("profile unavailable")
            return profile,{"media_refs":profile.media_refs,**profile.fields,"mode":profile.mode.value}
        pair,_=load_pair(self.store,p,q)
        if pair.state==RelationshipState.MATCHED:
            mp,_,_,_,_,profile=self._matched(p,q)
            return profile,visible_profile_fields(profile,self._policies(profile),mp.right.context)
        ctx,pair,_=self._context(p,q)
        intent,_=load_intent(self.store,p,q)
        if pair.state==RelationshipState.BLOCKED or (intent is not None and intent.consent_epoch==pair.consent_epoch):raise ApiDenied("profile unavailable")
        results=discover(ctx.left,(ctx.right_as_seen_by_left,),limit=1)
        if not results:raise ApiDenied("profile unavailable")
        return ctx.right.profile,results[0].presentation

    def profile_preview(self,p,payload):
        data=shape(payload,(),("profileId","audience"))
        q=target(data["profileId"]) if "profileId" in data else p
        profile,fields=self._media_fields(p,q)
        if q==p:
            audience=data.get("audience","DISCOVERABLE")
            if audience not in ("DISCOVERABLE","MATCHED","PRIVATE_SELF"):raise ApiDenied("invalid preview audience")
            if audience!="PRIVATE_SELF":
                allowed={"DISCOVERABLE"} if audience=="DISCOVERABLE" else {"DISCOVERABLE","MATCHED"}
                keys={x.field_key for x in self._policies(profile) if x.version==profile.visibility_version and x.audience.value in allowed}
                fields={k:v for k,v in fields.items() if k in keys}
        elif "audience" in data:raise ApiDenied("foreign preview audience denied")
        return 200,{"profileId":str(q),"fields":dict(fields),"indicators":reviews.badges(self,q)}

    def media_read(self,p,payload):
        data=shape(payload,("profileId","mediaRef"))
        q=target(data["profileId"])
        profile,fields=self._media_fields(p,q)
        ref=data["mediaRef"]
        if not isinstance(ref,str) or ref not in fields.get("media_refs",()) or ref not in profile.media_refs:raise ApiDenied("media unavailable")
        raw=self.objects.read(q,ref)
        return 200,{"mediaRef":ref,"mime":"image/jpeg","data":base64.b64encode(raw).decode("ascii")}

    def media_manage(self,p,payload):
        data=shape(payload,("mediaRefs",))
        if self._elig(p).state!=EligibilityState.ELIGIBLE:raise ApiDenied("eligibility required")
        profile,v=self._profile(p)
        refs=data["mediaRefs"]
        if not isinstance(refs,list) or any(not isinstance(x,str) for x in refs) or len(refs)>6 or len(set(refs))!=len(refs) or not set(refs)<=set(profile.media_refs):
            raise ApiDenied("invalid media ordering")
        # Validate all retained objects before changing canonical references.
        for ref in refs:self.objects.read(p,ref)
        if profile.lifecycle==LifecycleState.ACTIVE and not refs:
            raise ApiDenied("deactivate before removing the final photo")
        out=edit_profile(profile,actor_profile_id=p,media_refs=refs,current_generation=self.store.marker(str(p)).generation)
        for ref in set(profile.media_refs)-set(refs):self.objects.delete(p,ref)
        persist_profile(self.store,out.profile,expected_version=v);self.store.advance(out.marker)
        return 200,{"profile":self._present_self(out.profile)}

    def profile_media(self,p,payload):
        rec=self._elig(p)
        if rec.state!=EligibilityState.ELIGIBLE:raise ApiDenied("eligibility required")
        profile,version=self._profile(p)
        if not isinstance(payload,MediaBody):raise ApiDenied("multipart media required")
        if len(payload.content_type)>256 or "\n" in payload.content_type or "\r" in payload.content_type:
            raise ApiDenied("invalid media type")
        msg=BytesParser(policy=mail_policy.default).parsebytes(
            ("Content-Type: "+payload.content_type+"\r\nMIME-Version: 1.0\r\n\r\n").encode("ascii")+payload)
        parts=list(msg.iter_parts()) if msg.is_multipart() and not msg.defects else []
        if len(parts)!=1:raise ApiDenied("one media part required")
        part=parts[0]
        if part.get_content_disposition()!="form-data" or part.get_param("name",header="content-disposition")!="media" or part.is_multipart() or part.defects or part.get("Content-Transfer-Encoding") not in (None,"binary"):
            raise ApiDenied("invalid media part")
        mime=part.get_content_type()
        formats={"image/png":"PNG","image/jpeg":"JPEG","image/webp":"WEBP"}
        raw=part.get_payload(decode=True)
        if mime not in formats or not raw or len(raw)>10*1024*1024 or len(profile.media_refs)>=6:
            raise ApiDenied("media denied")
        try:
            # Limit decoder formats before opening. Decode and re-encode clean RGB
            # pixels, discard original metadata, filenames, animation and EXIF GPS.
            with Image.open(io.BytesIO(raw),formats=[formats[mime]]) as im:
                if im.width<1 or im.height<1 or im.width*im.height>12_000_000 or getattr(im,"n_frames",1)!=1:
                    raise ApiDenied("image dimensions denied")
                im.load()
                clean=ImageOps.exif_transpose(im).convert("RGB")
                clean.thumbnail((2048,2048))
                clean.info.clear()
                buf=io.BytesIO()
                clean.save(buf,"JPEG",quality=85)
                encoded=buf.getvalue()
        except (OSError,ValueError,Image.DecompressionBombError,UnidentifiedImageError):
            raise ApiDenied("image decoding denied") from None
        if len(encoded)>5*1024*1024:raise ApiDenied("encoded image too large")
        ref="media-"+secrets.token_hex(24)
        self.objects.create(p,ref,encoded)
        out=edit_profile(profile,actor_profile_id=p,media_refs=(*profile.media_refs,ref),
                         current_generation=self.store.marker(str(p)).generation)
        persist_profile(self.store,out.profile,expected_version=version);self.store.advance(out.marker)
        return 201,{"mediaRef":ref,"status":"stored_private"}

    def _location(self,p):
        row=self.store.get("location",str(p))
        return row.values["coarse_discovery_cell"] if row else None

    def _distance(self,a,b):
        return self.areas.distance(self._location(a),self._location(b))

    def _subject(self,p,actor,record,profile,pair):
        prefs,_=load_discovery_preferences(self.store,p)
        if prefs is None:raise ApiDenied("preferences required")
        marker=self.store.marker(str(p))
        ctx=AuthorizationContext(PrincipalKind.USER,str(p),str(actor),lifecycle=profile.lifecycle)
        bound=bind_current_eligibility(ctx,record,profile_id=p,current_policy_version=self.policy,
                                      now_epoch=int(self.clock()))
        bound=bind_pair_relationship(bound,pair)
        row=self.store.get("cannabis",str(p))
        return DiscoverySubject(bound,profile,prefs,use_for(cannabis_self(row.values if row else None)),
                                DerivedAuthorityToken(str(p),marker.generation),marker)

    def _context(self,a,b,*,actor_current=None):
        if a==b or not self.store.exists(str(b)):raise ApiDenied("target unavailable")
        ar,ap,_=actor_current or self._ordinary(a)
        br,bp,_=self._ordinary(b)
        pair,version=load_pair(self.store,a,b)
        sa=self._subject(a,b,ar,ap,pair);sb=self._subject(b,a,br,bp,pair)
        dist=self._distance(a,b)
        if dist is None:raise ApiDenied("unknown proximity")
        return MatchingContext(sa,sb,DiscoveryCandidate(sb,self._policies(bp),dist),
                              DiscoveryCandidate(sa,self._policies(ap),dist)),pair,version

    @staticmethod
    def _card(p,fields):
        return {"profileId":str(p),"displayName":fields.get("display_name","Profile"),
                "summary":fields.get("bio","")}

    def discovery_preferences_get(self,p,payload):
        if self._elig(p).state!=EligibilityState.ELIGIBLE:raise ApiDenied("eligibility required")
        profile,_=self._profile(p)
        if profile.lifecycle not in EDITABLE_LIFECYCLES:raise ApiDenied("profile unavailable")
        own=self._present_self(profile)
        return 200,{"availableAreas":sorted(self.cells),"preferences":{k:own[k] for k in ("intent","coarseArea","distanceBand","discoveryModes","cannabis")}}

    def discovery_preferences_put(self,p,payload):
        data=shape(payload,(),("coarseArea","distanceBand","discoveryModes","partnerCompatibility"))
        if not data:raise ApiDenied("preferences required")
        if self._elig(p).state!=EligibilityState.ELIGIBLE:raise ApiDenied("eligibility required")
        profile,_=self._profile(p)
        update={"displayName":profile.fields.get("display_name",""),"intent":profile.mode.value}
        update.update({k:v for k,v in data.items() if k!="partnerCompatibility"})
        if "partnerCompatibility" in data:
            row=self.store.get("cannabis",str(p))
            update["cannabis"]=cannabis_self(row.values if row else None)
            update["cannabis"]["partner_compatibility"]=data["partnerCompatibility"]
        status,result=self.profile_put(p,{"profile":update})
        self.continuations.clear(p)
        own=result["profile"]
        return status,{"availableAreas":sorted(self.cells),"preferences":{k:own[k] for k in ("intent","coarseArea","distanceBand","discoveryModes","cannabis")}}

    def _recommend(self,p,payload,*,rich):
        current=self._ordinary(p)
        ar,ap,av=current
        pref,pv=load_discovery_preferences(self.store,p)
        if pref is None:raise ApiDenied("preferences required")
        area=self._location(p)
        # Cursor contains no client-readable candidate, score, position or geography.
        # Bound to current profile/preference revision and own coarse selection.
        scope=(av,pv,area)
        data=shape(payload,(),("cursor",)) if payload is not None else {}
        if "cursor" in data:
            pos=self.continuations.take(p,data["cursor"],scope)
            if pos is None:return 200,{"items":[],"nextCursor":None,"status":"REFRESH_REQUIRED"}
        else:
            self.continuations.clear(p)
            pos=Position()
        if area not in self.cells:return 200,{"items":[],"nextCursor":None,"status":"EXHAUSTED"}
        # Order by approved coarse band, then number of common intentions, then
        # canonical opaque profile key. No activity inference, exact distance,
        # hidden compatibility score or candidate count enters the response.
        out=[]
        scan_budget=256
        owner_budget=12
        bucket,after=pos.bucket,pos.after
        max_bucket=2*(int(pref.max_distance_band)+1)
        while bucket<max_bucket and scan_budget>0 and owner_budget>0 and len(out)<8:
            band=bucket//2
            shared=2-bucket%2
            rows=self.store.rows("location",limit=min(64,scan_budget),after=after)
            if not rows:
                bucket+=1;after="";continue
            for row in rows:
                if scan_budget<=0 or owner_budget<=0 or len(out)>=8:break
                scan_budget-=1;after=row.key
                q=ProfileId(row.key)
                if q==p or not self.store.exists(str(q)):continue
                dist=self.areas.distance(area,row.values["coarse_discovery_cell"])
                if dist is None or int(dist)!=band or self._state(q)!=LifecycleState.ACTIVE:continue
                try:
                    bp,_=self._profile(q)
                    qp,_=load_discovery_preferences(self.store,q)
                    if qp is None or not profile_complete(bp) or dist>qp.max_distance_band:continue
                    common=common_modes(ap.mode,pref,bp.mode,qp)
                    if len(common)!=shared:continue
                    pair,_=load_pair(self.store,p,q)
                    intent,_=load_intent(self.store,p,q)
                    if pair.state in {RelationshipState.BLOCKED,RelationshipState.MATCHED} or (intent is not None and intent.consent_epoch==pair.consent_epoch):continue
                    if not any(v.version==bp.visibility_version and v.audience==VisibilityAudience.DISCOVERABLE for v in self._policies(bp)):continue
                    # Cheap prefilters are not authorization. Revalidate the actual
                    # owner conclusion and canonical discovery gate before returning.
                    owner_budget-=1
                    ctx,_,_=self._context(p,q,actor_current=current)
                    for result in discover(ctx.left,(ctx.right_as_seen_by_left,),limit=1):
                        card=self._card(result.profile_id,result.presentation)
                        if rich:
                            card["consentEpoch"]=pair.consent_epoch
                            fields=result.presentation
                            card["presentation"]={k:fields[k] for k in ("mode","prompt_1","prompt_2","prompt_3","lifestyle","interests") if k in fields}
                        out.append(card)
                except (PermissionError,ValueError):
                    continue
            if len(out)>=8 or scan_budget<=0 or owner_budget<=0:break
        more=bucket<max_bucket
        cursor=self.continuations.issue(p,scope,Position(bucket,after)) if more else None
        return 200,{"items":out,"nextCursor":cursor,"status":"MORE" if more else "EXHAUSTED"}

    def discovery(self,p,payload):
        return self._recommend(p,None,rich=False)

    def discovery_page(self,p,payload):
        return self._recommend(p,payload,rich=True)

    def relationship_action(self,p,payload):
        data=shape(payload,("profileId","action"),("consentEpoch",))
        q=target(data["profileId"])
        action=data["action"]
        if action not in ("LIKE","PASS"):raise ApiDenied("invalid relationship action")
        if q==p or not self.store.exists(str(q)):raise ApiDenied("target unavailable")
        # The repository transaction serializes pair reads and writes across
        # connections. Check the presented epoch before any mutation.
        pair,pv=load_pair(self.store,p,q)
        require_consent_epoch(pair,data.get("consentEpoch"))
        if pair.state==RelationshipState.BLOCKED:raise ApiDenied("pair state denied")
        old,version=load_intent(self.store,p,q)
        wanted=RelationshipState.LIKED if action=="LIKE" else RelationshipState.PASSED
        if old is not None and old.consent_epoch==pair.consent_epoch:
            if old.state!=wanted:raise ApiDenied("intent already recorded")
            if pair.state==RelationshipState.MATCHED:
                self._matched(p,q)
            else:
                ctx,_,_=self._context(p,q)
                if not discover(ctx.left,(ctx.right_as_seen_by_left,),limit=1):raise ApiDenied("target unavailable")
            return 200,{"message":"Match current." if pair.state==RelationshipState.MATCHED else action+" already recorded.",
                        "matched":pair.state==RelationshipState.MATCHED,"duplicate":True,"consentEpoch":pair.consent_epoch}
        if pair.state==RelationshipState.MATCHED:raise ApiDenied("pair state denied")
        ctx,pair,pv=self._context(p,q)
        require_consent_epoch(pair,data.get("consentEpoch"))
        if not discover(ctx.left,(ctx.right_as_seen_by_left,),limit=1):raise ApiDenied("target not discoverable")
        fn=record_like if action=="LIKE" else record_pass
        intent,marker,_=fn(ctx,actor_profile_id=p,pair=pair,actor_current_generation=self.store.marker(str(p)).generation)
        persist_intent(self.store,intent,expected_version=version);self.store.advance(marker)
        opposite,_=load_intent(self.store,q,p)
        matched=False
        if action=="LIKE" and opposite is not None and opposite.state==RelationshipState.LIKED and opposite.consent_epoch==pair.consent_epoch:
            ctx,pair,pv=self._context(p,q)
            result=form_match(ctx,pair=pair,left_intent=intent,right_intent=opposite,
                left_current_generation=self.store.marker(str(pair.left_profile_id)).generation,
                right_current_generation=self.store.marker(str(pair.right_profile_id)).generation)
            persist_pair(self.store,result.pair,expected_version=pv)
            for m in result.markers:self.store.advance(m)
            matched=True
            if self.notice_owner is not None:
                for recipient,peer in ((p,q),(q,p)):
                    notices.stage(self.store,recipient,"matched","mutual-consent",int(self.clock()),peer=peer,epoch=pair.consent_epoch)
        return 200,{"message":"Match formed." if matched else action+" recorded.","matched":matched,
                    "duplicate":False,"consentEpoch":pair.consent_epoch}

    def _matched(self,p,q):
        # Matched users may be in different locations or change preferences.
        # Messaging/match viewing still requires the current consent/lifecycle/
        # eligibility and block gates, never current discovery ranking.
        ar,ap,_=self._ordinary(p);br,bp,_=self._ordinary(q)
        pair,_=load_pair(self.store,p,q)
        def bound(r,prof,actor):
            marker=self.store.marker(str(prof.profile_id))
            c=AuthorizationContext(PrincipalKind.USER,str(prof.profile_id),str(actor),lifecycle=prof.lifecycle)
            b=bind_pair_relationship(bind_current_eligibility(c,r,profile_id=prof.profile_id,
                    current_policy_version=self.policy,now_epoch=int(self.clock())),pair)
            return b,DerivedAuthorityToken(marker.subject_id,marker.generation),marker
        a,at,am=bound(ar,ap,q);b,bt,bm=bound(br,bp,p)
        mp=MessagingEligibilityPair(a,b)
        require_ordinary_messaging(mp,left_token=at,left_marker=am,right_token=bt,right_marker=bm)
        return mp,at,am,bt,bm,bp

    def matches(self,p,payload):
        self._ordinary(p)
        items=[]
        checked=0
        for row in self.store.participant_pairs(str(p),limit=50):
            v=row.values
            if not row.key.startswith("pair:") or v["state"]!="MATCHED":continue
            a,b=v["left_profile_id"],v["right_profile_id"]
            if str(p) not in (a,b):continue
            q=ProfileId(b if str(p)==a else a)
            if checked>=12:break
            checked+=1
            try:
                mp,at,am,bt,bm,bp=self._matched(p,q)
                fields=visible_profile_fields(bp,self._policies(bp),mp.right.context)
                pair,_=load_pair(self.store,p,q)
                card=self._card(q,fields)
                card["consentEpoch"]=pair.consent_epoch
                items.append(card)
            except (PermissionError,ValueError):continue
            if len(items)>=50:break
        return 200,{"items":items}

    def _messenger_scope(self,p,data,operation):
        if self.messenger is None:raise DependencyUnavailable("Messenger owner unconfigured")
        if operation in DEVICE:
            if "profileId" in data or "consentEpoch" in data:raise ApiDenied("device scope")
            self._ordinary(p)
            return {"actor":str(p),"peer":str(p),"context_id":"device"},None
        if operation not in PAIR:raise ApiDenied("invalid Messenger operation")
        q=target(data.get("profileId"))
        pair,_=load_pair(self.store,p,q)
        epoch=data.get("consentEpoch")
        if type(epoch) is not int:raise ApiDenied("consent epoch required")
        require_consent_epoch(pair,epoch)
        self._matched(p,q)
        return self.messenger.scope(str(p),str(q),epoch),epoch

    def messenger_context(self,p,payload):
        data=shape(payload,(),("profileId","consentEpoch"))
        scope,epoch=self._messenger_scope(p,data,"keys" if "profileId" in data else "devices")
        return 200,self.messenger.public_context(scope,epoch)

    def messenger_exchange(self,session,payload):
        # Never hold the canonical repository lock during an owner callback.
        if self.messenger is None or not self.messenger_slots.acquire(blocking=False):
            raise DependencyUnavailable("Messenger owner unavailable")
        try:
            data=shape(payload,("operation","payload","walletProof"),("profileId","consentEpoch"))
            operation=data["operation"]
            with self.store.transaction():
                p=ProfileId(self.store.subject(session))
                scope,_=self._messenger_scope(p,data,operation)
            result=self.messenger.exchange(scope,operation,data["payload"],data["walletProof"])
            with self.store.transaction():
                p=ProfileId(self.store.subject(session))
                if self._messenger_scope(p,data,operation)[0]!=scope or int(self.clock())>=session.expires_at_epoch:
                    raise ApiDenied("Messenger authority changed")
                if self.notice_owner is not None and operation=="send" and result.get("status")=="accepted" and re.fullmatch(r"0x[0-9a-f]{64}",str(result.get("canonical_id",""))):
                    notices.stage(self.store,ProfileId(scope["peer"]),"message_available",result["canonical_id"],int(self.clock()),peer=p,epoch=data["consentEpoch"])
                return GatewayResult(200,result,self.store.marker(str(p)).generation)
        except (PermissionError,ValueError,TypeError):
            raise ApiDenied("Messenger operation denied") from None
        finally:self.messenger_slots.release()

    def messenger_source(self,body):
        if self.messenger is None:return False
        try:
            data=shape(body,("scope","operation"))
            s=shape(data["scope"],("actor","peer","context_id"))
            p,q=target(s["actor"]),target(s["peer"])
            op=data["operation"]
            with self.store.transaction():
                if op in DEVICE and p==q and s["context_id"]=="device":
                    self._ordinary(p);return True
                if op not in PAIR or p==q:return False
                pair,_=load_pair(self.store,p,q)
                self._matched(p,q)
                return self.messenger.scope(str(p),str(q),pair.consent_epoch)==s
        except Exception:return False

    def messenger_entry(self,p,payload):
        data=shape(payload,("profileId",),("consentEpoch",))
        q=target(data["profileId"])
        pair,_=load_pair(self.store,p,q)
        require_consent_epoch(pair,data.get("consentEpoch"))
        mp,at,am,bt,bm,_=self._matched(p,q)
        if self.messenger is not None:
            scope,epoch=self._messenger_scope(p,{"profileId":str(q),"consentEpoch":data.get("consentEpoch")},"keys")
            return 200,{"allowed":True,"context":self.messenger.public_context(scope,epoch)}
        if self.ports.messenger_bindings is None or self.ports.messenger_entry is None:
            raise DependencyUnavailable("Messenger private handoff unavailable")
        a,b=self.ports.messenger_bindings(p,q)
        if not isinstance(a,MessengerAccountBinding) or not isinstance(b,MessengerAccountBinding):
            raise DependencyUnavailable("invalid Messenger binding")
        intent=prepare_conversation_request(mp,left_binding=a,right_binding=b,initiator_profile_id=p,
            context_ref="pb-"+secrets.token_hex(24),reader=self.providers.messenger_reader_for((a.account_ref,b.account_ref)),
            left_token=at,left_marker=am,right_token=bt,right_marker=bm)
        ref=self.ports.messenger_entry(intent)
        if not isinstance(ref,str) or not OPAQUE.fullmatch(ref):raise DependencyUnavailable("invalid Messenger entry reference")
        return 200,{"allowed":True,"entryRef":ref}

    def notification_preferences_get(self,p,payload):
        return 200,{"preferences":notices.preferences(self.store,p)}

    def notification_preferences_put(self,p,payload):
        return 200,{"preferences":notices.save_preferences(self.store,p,shape(payload,("preferences",))["preferences"])}

    def notification_open(self,p,payload):
        if self.notice_owner is None:raise DependencyUnavailable("Notifications owner unavailable")
        return 200,notices.open_notice(self,p,payload)

    def notifications(self,p,payload):
        if self.notice_owner is not None:return 200,notices.project(self,p)
        self._ordinary(p)
        if self.ports.notification_feed is None:raise DependencyUnavailable("Notifications feed unavailable")
        rows=self.ports.notification_feed(p)
        if not isinstance(rows,(tuple,list)) or len(rows)>50:raise DependencyUnavailable("invalid notification feed")
        items=[]
        for row in rows:
            row=shape(row,("kind",),("label",))
            if row["kind"] not in {"MATCHED","MESSAGE_AVAILABLE"}:raise DependencyUnavailable("invalid notification kind")
            items.append({"kind":row["kind"],"label":{"MATCHED":"New match","MESSAGE_AVAILABLE":"Message available"}[row["kind"]]})
        return 200,{"items":items}

    def _device(self,p,payload,operation):
        if operation=="POST":self._ordinary(p)
        data=shape(payload,("subscriptionId","deviceRef"))
        if not isinstance(data["subscriptionId"],str) or not OPAQUE.fullmatch(data["subscriptionId"]):raise ApiDenied("invalid subscription")
        if "deviceRef" in data and (not isinstance(data["deviceRef"],str) or not OPAQUE.fullmatch(data["deviceRef"])):raise ApiDenied("invalid device")
        selection=self.providers.notifications_for(p).selected_subscription(data["subscriptionId"])
        if selection is None:raise ApiDenied("subscription ownership denied")
        if operation=="POST" and (not selection.subscription.active or selection.subscription.muted or not selection.subscription.operational_consent):raise ApiDenied("consent denied")
        if self.ports.notification_device is None:raise DependencyUnavailable("Notifications device owner unavailable")
        if self.ports.notification_device(p,operation,dict(data)) is not True:raise DependencyUnavailable("device operation not confirmed")
        return 204,None

    def device_post(self,p,payload):return self._device(p,payload,"POST")
    def device_delete(self,p,payload):return self._device(p,payload,"DELETE")

    def reviews(self,p,payload):
        return 200,reviews.handle(self,p,payload)

    def safety_action(self,p,payload):
        data=shape(payload,("profileId","action"),("details","consentEpoch"))
        q=target(data["profileId"])
        if q==p or not self.store.exists(str(q)):raise ApiDenied("target unavailable")
        action=data["action"]
        if self._state(p) in {LifecycleState.UNREGISTERED,LifecycleState.ELIGIBILITY_PENDING,LifecycleState.ELIGIBILITY_FAILED,LifecycleState.DELETION_COMPLETE,LifecycleState.RETAINED_EVIDENCE_ONLY}:raise ApiDenied("safety subject unavailable")
        pair,pv=load_pair(self.store,p,q)
        args={"actor_profile_id":p,"left_current_generation":self.store.marker(str(pair.left_profile_id)).generation,
              "right_current_generation":self.store.marker(str(pair.right_profile_id)).generation}
        if action in ("BLOCK","UNMATCH"):
            if action=="BLOCK" and pair.state==RelationshipState.BLOCKED:
                return 200,{"message":"BLOCK recorded."}
            if action=="UNMATCH":
                epoch=data.get("consentEpoch")
                # A repeated unmatch for the immediately preceding epoch is a
                # no-op only while the pair remains unmatched; never terminate
                # a later match using an old request.
                if pair.state==RelationshipState.UNMATCHED and type(epoch) is int and epoch==pair.consent_epoch-1:
                    return 200,{"message":"UNMATCH recorded."}
                require_consent_epoch(pair,epoch)
            outcome=(block_pair if action=="BLOCK" else unmatch)(pair,**args)
            persist_pair(self.store,outcome.pair,expected_version=pv)
            for marker in outcome.markers:self.store.advance(marker)
            if self.notice_owner is not None:notices.suppress_pair(self.store,p,q)
        elif action=="REPORT":
            d=shape(data.get("details",{}),(),("note","category","messageId","consentEpoch"))
            note=text(d.get("note",""),600)
            category=ReportClass(d.get("category","OTHER"))
            context=reviews.context(d,pair)
            ref="report-"+secrets.token_hex(24)
            # Evidence is private and purpose-limited, never returned in any API.
            case=submit_report(case_id="case-"+secrets.token_hex(24),reporter_profile_id=p,subject_profile_id=q,
                report_class=category,evidence_digest=sha256(note.encode()).hexdigest(),evidence_ref=ref,
                policy_basis="PB-safety-v1",retention_reason="user-safety-report")
            self.store.db.execute("INSERT INTO private_evidence VALUES(?,?,?)",(ref,str(p),note))
            reviews.record_report(self,p,case,context)
            persist_case(self.store,case,expected_version=None)
            return 200,{"message":"Report filed.","caseId":case.case_id}
        else:raise ApiDenied("invalid safety action")
        return 200,{"message":action+" recorded."}

    def visibility(self,p,payload):
        data=shape(payload,("visibility",),("field",))
        val=data["visibility"]
        field=data.get("field")
        if val not in ("DISCOVERABLE","HIDDEN","PRIVATE_SELF","MATCHED") or (field is not None and field not in PROFILE_PRESENTATION_KEYS):raise ApiDenied("invalid visibility")
        if val not in ("HIDDEN","PRIVATE_SELF") and self._elig(p).state!=EligibilityState.ELIGIBLE:raise ApiDenied("eligibility required")
        profile,v=self._profile(p)
        audience=VisibilityAudience.PRIVATE_SELF if val=="HIDDEN" else VisibilityAudience(val)
        if field is None and val not in ("DISCOVERABLE","HIDDEN"):raise ApiDenied("field required")
        updated,policy,marker,_=change_profile_visibility(profile,actor_profile_id=p,field_key=field or "display_name",
                        audience=audience,current_generation=self.store.marker(str(p)).generation)
        previous=self._policies(profile)
        if field is None:self._set_policies(updated,override=audience)
        else:
            self._set_policies(updated,previous)
            key=f"{p}:{field}"
            row=self.store.get("visibility",key)
            persist_visibility(self.store,policy,expected_version=row.version if row else None)
        persist_profile(self.store,updated,expected_version=v);self.store.advance(marker)
        return 200,{"visibility":val,"profile":self._present_self(updated)}

    def lifecycle(self,p,payload):
        action=shape(payload,("action",))["action"]
        profile,v=self._profile(p)
        gen=self.store.marker(str(p)).generation
        if action=="REACTIVATE":
            rec=self._elig(p)
            gen=self.store.marker(str(p)).generation
            out=activate_or_reactivate_profile(profile,eligibility=rec.state,current_generation=gen)
        elif action=="DEACTIVATE":out=deactivate_profile(profile,actor_profile_id=p,current_generation=gen)
        elif action=="DELETE_REQUEST":out=request_profile_deletion(profile,actor_profile_id=p,current_generation=gen)
        else:raise ApiDenied("invalid lifecycle action")
        persist_profile(self.store,out.profile,expected_version=v);self._write_state(p,out.profile.lifecycle)
        self.store.advance(out.marker)
        return 200,{"state":out.profile.lifecycle.value}

    def deletion_status(self,p,payload):
        return 200,{"state":self._state(p).value}

    def verification(self,p,payload):
        self._elig(p)
        items=[r for k in VerificationKind for r,_ in (load_indicator(self.store,p,k),) if r is not None]
        presentation=verification_presentation(items,profile_id=p,audience=VisibilityAudience.PRIVATE_SELF,now_epoch=int(self.clock()))
        return 200,{"indicators":list(presentation.indicators),
                    "controls":[{"kind":x.kind.value,"visible":x.user_visible} for x in items
                        if reviews.v.effective_state(x,now_epoch=int(self.clock()))==reviews.v.VerificationState.VERIFIED]}

    def premium(self,p,payload,*,session=None):
        self._ordinary(p)
        managed=self.store.get("subscription",str(p)) is not None
        subscription=None
        if managed:
            if self.billing is None or session is None:
                raise DependencyUnavailable("subscription owner unavailable")
            try:
                subscription=self.billing.view(self.billing.reconcile(p,session))
            except ProviderUnavailable:
                raise DependencyUnavailable("current Pay reconciliation unavailable") from None
        items=[r for k in PremiumFeature for r,_ in (load_entitlement(self.store,p,k),) if r is not None]
        # Legacy grants still require their independently configured owner.
        if items and not managed:
            if self.ports.premium_reconcile is None:raise DependencyUnavailable("current Pay reconciliation unavailable")
            items=self.ports.premium_reconcile(p,tuple(items))
        allowed=entitlement_features(items,profile_id=p,lifecycle=self._state(p),
                      now_epoch=int(self.clock()),current_policy_version=self.premium_policy)
        now = int(self.clock())
        try:
            price = getattr(self.providers, "subscription_price", lambda: None)()
            offers = catalogue(price, now)
        except (ProviderUnavailable, PremiumDenied):
            price = None
            offers = catalogue(None, now)
        available=False
        pending=subscription and subscription["pending"]
        if self.billing is not None and (price is not None or pending is not None):
            try:available=self.billing.authority.ready() is True
            except (ProviderUnavailable,PremiumDenied):pass
        return 200,{"features":sorted(x.value for x in allowed),
                    "featureInventory":sorted(x.value for x in PremiumFeature),
                    "activeTier":active_tier(allowed).value,
                    "subscription":subscription,
                    "offers":offers, "checkoutAvailable":available,
                    "checkoutReason":None if available else ("PAY_OWNER_UNAVAILABLE" if price is not None else "PRICE_UNAVAILABLE")}

    def premium_subscription(self,p,payload,*,session=None):
        self._ordinary(p)
        if self.billing is None or session is None:
            raise DependencyUnavailable("approved subscription merchant unavailable")
        data=shape(payload,("action",),("tier",))
        try:
            if data["action"]=="select" and set(data)=={"action","tier"}:
                view=self.billing.select(p,session,Tier(data["tier"]))
            elif data["action"]=="cancel" and set(data)=={"action"}:
                view=self.billing.select(p,session,Tier.FREE)
            elif data["action"]=="checkout" and set(data)=={"action"}:
                view=self.billing.checkout(p,session)
            else:raise ApiDenied("invalid subscription operation")
        except ProviderUnavailable:
            raise DependencyUnavailable("current payment authority unavailable") from None
        return 200,view
