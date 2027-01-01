"""Owner-approved monthly catalogue and exact USD/native-420 price arithmetic.

A displayed estimate is not an invoice, a settlement or a grant. Only canonical
420Pay settlement may activate a paid feature.
"""
from dataclasses import dataclass
from enum import Enum
from types import MappingProxyType
from puffbuddies.domain.premium_entitlements import PremiumFeature, PremiumDenied

TERM_SECONDS = 30 * 24 * 60 * 60
PAY_QUOTE_SECONDS = 42
PRICE_MAX_AGE_SECONDS = 300
NATIVE_SCALE = 10**18
UINT256_MAX = 2**256 - 1


class Tier(str, Enum):
    FREE = "FREE"
    PLUS = "PLUS"
    PREMIUM = "PREMIUM"


@dataclass(frozen=True)
class SubscriptionPlan:
    tier: Tier
    usd_cents: int
    features: frozenset[PremiumFeature]


PLUS = frozenset({PremiumFeature.ADVANCED_FILTERS, PremiumFeature.LIKED_YOU,
                  PremiumFeature.UNDO_REWIND})
PLANS = MappingProxyType({
    Tier.FREE: SubscriptionPlan(Tier.FREE, 0, frozenset()),
    Tier.PLUS: SubscriptionPlan(Tier.PLUS, 399, PLUS),
    Tier.PREMIUM: SubscriptionPlan(Tier.PREMIUM, 599, frozenset(PremiumFeature)),
})


@dataclass(frozen=True)
class PriceObservation:
    usd_per_token: int
    decimals: int
    observed_at: int

    def __post_init__(self):
        if (type(self.usd_per_token) is not int or not 0 < self.usd_per_token < 2**255
                or type(self.decimals) is not int or not 0 <= self.decimals <= 18
                or type(self.observed_at) is not int or not 0 <= self.observed_at < 2**64):
            raise PremiumDenied("invalid canonical USD/native-420 price")


@dataclass(frozen=True)
class PriceEstimate:
    tier: Tier
    usd_cents: int
    native_units: int
    expires_at: int


def estimate(tier: Tier, price: PriceObservation, now: int) -> PriceEstimate:
    if not isinstance(tier, Tier) or not isinstance(price, PriceObservation):
        raise PremiumDenied("canonical subscription and price required")
    if type(now) is not int or not 0 <= now - price.observed_at < PRICE_MAX_AGE_SECONDS:
        raise PremiumDenied("stale or future USD/native-420 price")
    plan = PLANS[tier]
    numerator = plan.usd_cents * 10**price.decimals * NATIVE_SCALE
    denominator = 100 * price.usd_per_token
    units = (numerator + denominator - 1) // denominator
    if units > UINT256_MAX or (tier is not Tier.FREE and units <= 0):
        raise PremiumDenied("native amount outside settlement bounds")
    return PriceEstimate(tier, plan.usd_cents, units,
                         min(now + PAY_QUOTE_SECONDS, price.observed_at + PRICE_MAX_AGE_SECONDS))


def active_tier(features) -> Tier:
    features = frozenset(features)
    if PLANS[Tier.PREMIUM].features <= features:
        return Tier.PREMIUM
    if PLUS <= features:
        return Tier.PLUS
    return Tier.FREE


def catalogue(price: PriceObservation | None, now: int):
    """JSON-safe exact native base units. Null means no trusted current price."""
    rows = []
    for tier, plan in PLANS.items():
        quote = None if price is None else estimate(tier, price, now)
        rows.append({
            "tier": tier.value, "usdCents": plan.usd_cents,
            "nativeUnits": "0" if tier is Tier.FREE else (
                str(quote.native_units) if quote is not None else None),
            "estimateExpiresAt": None if quote is None or tier is Tier.FREE else quote.expires_at,
            "billingPeriod": "monthly" if tier is not Tier.FREE else None,
            "termSeconds": TERM_SECONDS if tier is not Tier.FREE else None,
            "features": sorted(feature.value for feature in plan.features),
        })
    return rows
