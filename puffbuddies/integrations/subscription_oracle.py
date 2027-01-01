"""Read the approved native-420/USD feed through the canonical 420Oracle router.

The operator must pin a reviewed feed ID, network, router release and runtime.
Neither a browser-supplied price nor an arbitrary external URL is accepted.
"""
from dataclasses import dataclass
from puffbuddies.domain.subscriptions import PriceObservation, PRICE_MAX_AGE_SECONDS
from puffbuddies.integrations.chain_reader import ServicePin, address, boolean
from puffbuddies.integrations.native_transport import ProviderUnavailable, hex_value, integer

# keccak256("420/service/oracle/v1"), readNumeric(bytes32)
ORACLE_SERVICE_KEY = "f7eb34223bbbfc75993efa928d694bd20d0fcd4c847525257956de86732df3ce"
READ_NUMERIC = "f2a8c053"


@dataclass(frozen=True)
class SubscriptionOracle:
    chain: object
    router: ServicePin
    feed_id: str

    def __post_init__(self):
        hex_value(self.feed_id, 32, nonzero=True)
        if not isinstance(self.router, ServicePin):
            raise ValueError("approved Oracle router required")

    def read(self):
        block, stamp = self.chain.finalized()
        now = int(self.chain.clock())
        # Same Registry release and finalized runtime verification as existing readers.
        row = self.chain._view(self.chain.config.registry.address, "da47d856",
                               ORACLE_SERVICE_KEY, 6, block)
        impl, code_hash, _, revision, activated_at, active = row
        pin = self.router.contract
        if (address(impl) != pin.address.lower()
                or "0x" + code_hash != pin.code_hash.lower()
                or int(revision, 16) != self.router.revision
                or int(activated_at, 16) > stamp or not boolean(active)):
            raise ProviderUnavailable("unapproved 420Oracle release")
        self.chain._check_code(pin, block)
        value, updated, decimals, confidence, spread, sources = (
            int(word, 16) for word in self.chain._view(
                pin.address, READ_NUMERIC, self.feed_id.lower()[2:], 6, block))
        # int256 positive only; a negative two's-complement value is rejected.
        if not 0 < value < 2**255:
            raise ProviderUnavailable("nonpositive Oracle price")
        if (not 0 <= now - updated < PRICE_MAX_AGE_SECONDS or updated > stamp
                or not 0 <= decimals <= 18 or not 1 <= sources <= 16
                or not 0 <= confidence <= 10000 or not 0 <= spread <= 65535):
            raise ProviderUnavailable("invalid or stale canonical Oracle result")
        integer(updated, bits=64)
        return PriceObservation(value, decimals, updated)
