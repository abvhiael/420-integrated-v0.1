"""Durable subscription lifecycle; the payment owner is always canonical 420Pay.

Only a private random operation nonce and product period are retained. Invoice
identifiers are derived with an operator-held key; wallet/payment/receipt
identities are never written to PuffBuddies. A pending *quote* is erased on
completion. No background charge, transaction signature, or custody is performed.
"""
from dataclasses import dataclass
from hashlib import sha256
import hmac
import re
import secrets

from puffbuddies.domain.premium_entitlements import (
    PremiumDenied, PremiumEntitlement, EntitlementState, PayStatus,
    PaymentSettlementSnapshot, PremiumFeature, load_entitlement, persist_entitlement,
    MAX_PAYMENT_OBSERVATION_AGE_SECONDS,
)
from puffbuddies.domain.subscriptions import Tier, PLANS, TERM_SECONDS, estimate

INVOICE_SECONDS = 300
NATIVE_ASSET = "0x" + "0"*40
NONCE = re.compile(r"^[0-9a-f]{64}$")
DECIMAL = re.compile(r"^[1-9][0-9]{0,77}$")


@dataclass(frozen=True)
class InvoiceObservation:
    """Result of a single finalized canonical invoice/payment snapshot."""
    observed_at: int
    amount: int | None
    expires_at: int | None
    closed: bool
    payment: PaymentSettlementSnapshot | None


def _empty(profile):
    return {"profile_id":str(profile), "desired_tier":Tier.FREE.value,
            "active":None, "pending":None, "version":0}


def _period(value, pending):
    if value is None:
        return
    keys = {"tier","nonce","start"} | ({"units","cancelled"} if pending else set())
    if not isinstance(value,dict) or set(value)!=keys:
        raise PremiumDenied("invalid private subscription period")
    if (value["tier"] not in (Tier.PLUS.value,Tier.PREMIUM.value)
            or not isinstance(value["nonce"],str) or not NONCE.fullmatch(value["nonce"])
            or type(value["start"]) is not int or not 0 <= value["start"] < 2**64-TERM_SECONDS):
        raise PremiumDenied("invalid private subscription term")
    if pending and (not isinstance(value["units"],str) or not DECIMAL.fullmatch(value["units"])
                    or int(value["units"])>=2**256 or type(value["cancelled"]) is not bool):
        raise PremiumDenied("invalid private pending quote")


class SubscriptionBilling:
    def __init__(self, store, authority, price_reader, invoice_key, policy, clock):
        if not isinstance(invoice_key,bytes) or len(invoice_key)!=32:
            raise ValueError("independent stable invoice derivation key required")
        self.store,self.authority,self.price_reader=store,authority,price_reader
        self.key,self.policy,self.clock=invoice_key,policy,clock

    def _load(self, profile):
        row=self.store.get("subscription",str(profile))
        if row is None:
            return _empty(profile),None
        state=dict(row.values)
        if set(state)!=set(_empty(profile)) or state["profile_id"]!=str(profile):
            raise PremiumDenied("invalid subscription subject")
        if type(state["version"]) is not int or state["version"]!=row.version:
            raise PremiumDenied("subscription version mismatch")
        Tier(state["desired_tier"])
        _period(state["active"],False)
        _period(state["pending"],True)
        if state["active"] is not None and state["pending"] is not None:
            raise PremiumDenied("overlapping billing periods denied")
        return state,row.version

    def _save(self, profile, state, version):
        state["version"]=1 if version is None else version+1
        self.store.put("subscription",str(profile),state,expected_version=version)

    def _invoice(self, profile, period):
        # Do not disclose profile, nonce or invoice derivation key to Pay.
        raw=("puffbuddies/subscription/invoice/v1:"+str(profile)+":"+period["tier"]+":"+str(period["start"])+":"+period["nonce"]).encode()
        return "0x"+hmac.new(self.key,raw,sha256).hexdigest()

    def _observe(self,profile,period,now):
        ref=self._invoice(profile,period)
        obs=self.authority.read(ref)
        if not isinstance(obs,InvoiceObservation) or type(obs.observed_at) is not int or not 0 <= now-obs.observed_at <= MAX_PAYMENT_OBSERVATION_AGE_SECONDS:
            raise PremiumDenied("current canonical Pay observation required")
        if obs.amount is None:
            if obs.payment is not None or obs.expires_at is not None:
                raise PremiumDenied("payment without canonical invoice")
        elif (type(obs.amount) is not int or obs.amount<=0
              or obs.expires_at!=period["start"]+INVOICE_SECONDS
              or ("units" in period and obs.amount!=int(period["units"]))):
            raise PremiumDenied("canonical invoice terms differ from locked quote")
        if obs.payment is not None:
            p=obs.payment
            if (not isinstance(p,PaymentSettlementSnapshot) or p.invoice_ref!=ref
                    or p.settlement_asset_ref!=NATIVE_ASSET or p.settlement_amount!=obs.amount
                    or p.merchant_ref!=self.authority.merchant or p.tip_amount!=0
                    or p.observed_at_epoch!=obs.observed_at):
                raise PremiumDenied("canonical subscription settlement mismatch")
        return obs

    def _verify_payer(self,session,profile,payment):
        binding=self.authority.payer(session,profile)
        if binding.profile_id!=profile or binding.payer_ref!=payment.payer_ref:
            raise PremiumDenied("current authorized Wallet payer does not match payment")

    def _sync(self,profile,period,payment,now,terminal=None):
        features=PLANS[Tier(period["tier"])].features if period is not None else frozenset()
        for feature in PremiumFeature:
            old,version=load_entitlement(self.store,profile,feature)
            if feature in features and terminal is None:
                start=period["start"]
                offer_id="PB-"+period["tier"]+"-MONTHLY"
                # An old or refunded term can never become active again.
                if old is not None and old.issued_at_epoch>=start:
                    if (old.issued_at_epoch==start and old.offer_id==offer_id
                            and old.expires_at_epoch==start+TERM_SECONDS
                            and old.policy_version==self.policy and old.state is EntitlementState.ACTIVE):
                        continue
                    raise PremiumDenied("subscription term replay or conflicting entitlement")
                row=PremiumEntitlement(profile,feature,offer_id,EntitlementState.ACTIVE,
                    self.policy,payment.source_version,start,start+TERM_SECONDS,
                    1 if old is None else old.version+1)
                persist_entitlement(self.store,row,expected_version=version)
            elif old is not None and old.state is EntitlementState.ACTIVE:
                from dataclasses import replace
                state=terminal or (EntitlementState.EXPIRED if now>=old.expires_at_epoch else EntitlementState.REVOKED)
                persist_entitlement(self.store,replace(old,state=state,version=old.version+1),expected_version=version)

    def reconcile(self,profile,session):
        """Call only in the gateway's authenticated storage transaction."""
        state,version=self._load(profile)
        if version is None:
            return state
        now=int(self.clock())
        before=repr(state)
        active=state["active"]
        if active is not None:
            if now>=active["start"]+TERM_SECONDS:
                self._sync(profile,None,None,now,EntitlementState.EXPIRED)
                state["active"]=None
            else:
                obs=self._observe(profile,active,now)
                p=obs.payment
                if p is None:
                    raise PremiumDenied("current active payment unavailable")
                self._verify_payer(session,profile,p)
                if p.status in {PayStatus.REFUNDED,PayStatus.PARTIALLY_REFUNDED,PayStatus.FAILED} or p.refunded_amount:
                    self._sync(profile,None,None,now,EntitlementState.REVOKED)
                    state["active"]=None
                elif p.status is not PayStatus.SETTLED:
                    raise PremiumDenied("active payment is not settled")
                else:
                    # Enforce policy version and terminal-state monotonicity.
                    self._sync(profile,active,p,now)
        pending=state["pending"]
        if pending is not None:
            obs=self._observe(profile,pending,now)
            p=obs.payment
            if p is not None:
                self._verify_payer(session,profile,p)
                if p.status is PayStatus.SETTLED and not p.refunded_amount:
                    period={k:pending[k] for k in ("tier","nonce","start")}
                    if now<period["start"]+TERM_SECONDS:
                        self._sync(profile,period,p,now)
                        state["active"]=period
                    state["pending"]=None
                elif p.status in {PayStatus.REFUNDED,PayStatus.PARTIALLY_REFUNDED} or p.refunded_amount:
                    state["pending"]=None
                # FAILED or unresolved settlement remains pending for owner recovery.
            elif (obs.closed or obs.observed_at>=pending["start"]+INVOICE_SECONDS):
                # Finalized chain past the invoice deadline: no late payment can
                # successfully enter a single-use invoice with these exact terms.
                state["pending"]=None
        if repr(state)!=before:
            self._save(profile,state,version)
        return state

    def select(self,profile,session,tier):
        tier=Tier(tier)
        self.reconcile(profile,session)
        state,version=self._load(profile)
        if version is None:
            now=int(self.clock())
            for feature in PremiumFeature:
                old,_=load_entitlement(self.store,profile,feature)
                if old is not None and old.state is EntitlementState.ACTIVE and now<old.expires_at_epoch:
                    raise PremiumDenied("existing legacy paid entitlement requires owner reconciliation")
        state["desired_tier"]=tier.value
        if state["pending"] is not None:
            if tier is Tier.FREE:
                state["pending"]=dict(state["pending"],cancelled=True)
            elif tier.value!=state["pending"]["tier"]:
                raise PremiumDenied("resolve the existing checkout before switching plans")
        elif state["active"] is None and tier is not Tier.FREE:
            # No overlapping periods, automatic spending or unapproved proration.
            if not self.authority.ready():
                raise PremiumDenied("approved 420Pay merchant unavailable")
            now=int(self.clock())
            price=self.price_reader()
            quote=estimate(tier,price,now)
            state["pending"]={"tier":tier.value,"nonce":secrets.token_hex(32),
                              "start":now,"units":str(quote.native_units),"cancelled":False}
        self._save(profile,state,version)
        return self.view(state)

    def checkout(self,profile,session):
        self.reconcile(profile,session)
        state,_=self._load(profile)
        pending=state["pending"]
        if pending is None:
            return self.view(state)
        if pending["cancelled"]:
            raise PremiumDenied("no payable subscription quote")
        now=int(self.clock())
        deadline=pending["start"]+INVOICE_SECONDS
        if now>=deadline:
            raise PremiumDenied("subscription invoice expired; refresh for recovery")
        ref=self._invoice(profile,pending)
        obs=self._observe(profile,pending,now)
        if obs.payment is not None:
            return self.view(state)
        if obs.amount is None:
            # The pending request was committed by the separate select operation.
            # Signer commands are keyed by the same opaque invoice on every retry.
            self.authority.issue(ref,int(pending["units"]),deadline)
            obs=self._observe(profile,pending,int(self.clock()))
        view=self.view(state)
        if obs.amount is not None and not obs.closed and obs.payment is None and int(self.clock())<deadline:
            view["checkoutUrl"]=self.authority.hosted_checkout(ref)
        return view

    def view(self,state):
        active,pending=state["active"],state["pending"]
        return {"activeTier":active["tier"] if active else Tier.FREE.value,
                "activeUntil":active["start"]+TERM_SECONDS if active else None,
                "nextTier":state["desired_tier"],
                "pending":None if pending is None else {
                    "tier":pending["tier"],"usdCents":PLANS[Tier(pending["tier"])].usd_cents,
                    "nativeUnits":pending["units"],"expiresAt":pending["start"]+INVOICE_SECONDS,
                    "cancelled":pending["cancelled"]},
                "renewal":"MANUAL"}
