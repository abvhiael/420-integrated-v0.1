import unittest
from types import SimpleNamespace
from puffbuddies.domain.premium_entitlements import PremiumFeature, PremiumDenied
from puffbuddies.domain.subscriptions import (
    Tier, PLANS, PLUS, PriceObservation, estimate, catalogue, active_tier,
    TERM_SECONDS, PAY_QUOTE_SECONDS,
)
from puffbuddies.integrations.chain_reader import ContractPin, ServicePin
from puffbuddies.integrations.native_transport import ProviderUnavailable
from puffbuddies.integrations.subscription_oracle import SubscriptionOracle, ORACLE_SERVICE_KEY, READ_NUMERIC

NOW = 1000


class SubscriptionTests(unittest.TestCase):
    def test_approved_monthly_catalogue(self):
        self.assertEqual([x.usd_cents for x in PLANS.values()], [0,399,599])
        self.assertEqual(PLUS, {PremiumFeature.ADVANCED_FILTERS, PremiumFeature.LIKED_YOU, PremiumFeature.UNDO_REWIND})
        self.assertEqual(PLANS[Tier.PREMIUM].features, frozenset(PremiumFeature))
        self.assertEqual(TERM_SECONDS,2592000)
        self.assertEqual(active_tier(PLUS),Tier.PLUS)
        self.assertEqual(active_tier({PremiumFeature.LIKED_YOU}),Tier.FREE)
        self.assertEqual(active_tier(frozenset(PremiumFeature)),Tier.PREMIUM)
        self.assertEqual([x["nativeUnits"] for x in catalogue(None,NOW)],["0",None,None])

    def test_exact_conversion_and_appreciation(self):
        for cents,tier in ((399,Tier.PLUS),(599,Tier.PREMIUM)):
            cheap=estimate(tier,PriceObservation(1,2,NOW),NOW)
            expensive=estimate(tier,PriceObservation(1,0,NOW),NOW)
            self.assertEqual(cheap.native_units,cents*10**18)
            self.assertEqual(expensive.native_units,cents*10**16)
            self.assertEqual(cheap.usd_cents,expensive.usd_cents)
            self.assertEqual(cheap.expires_at,NOW+PAY_QUOTE_SECONDS)
        quote=estimate(Tier.PLUS,PriceObservation(3,0,NOW),NOW)
        self.assertGreaterEqual(quote.native_units*300,399*10**18)
        self.assertLess((quote.native_units-1)*300,399*10**18)

    def test_expiry_and_invalid_prices(self):
        for v in (0,-1,True,2**255):
            with self.assertRaises(PremiumDenied): PriceObservation(v,2,NOW)
        for stamp in (NOW-300,NOW+1):
            with self.assertRaises(PremiumDenied): estimate(Tier.PLUS,PriceObservation(1,2,stamp),NOW)
        self.assertEqual(estimate(Tier.PLUS,PriceObservation(1,2,NOW-299),NOW).expires_at,NOW+1)

    def test_canonical_oracle_binding_and_fail_closed(self):
        pin=ContractPin("0x"+"11"*20,"2"*64,"0x"+"33"*32)
        registry=SimpleNamespace(address="0x"+"44"*20)
        feed="0x"+"55"*32
        def word(n): return f"{n:064x}"
        class Chain:
            config=SimpleNamespace(registry=registry)
            clock=staticmethod(lambda:NOW)
            result=(100,NOW-1,4,9000,5,3)
            bad=False
            def finalized(self): return {"blockHash":"0x"+"66"*32,"requireCanonical":True}, NOW
            def _view(self,target,selector,args,count,block):
                if selector=="da47d856":
                    assert args==ORACLE_SERVICE_KEY and target==registry.address and count==6
                    return ("0"*24+pin.address[2:],pin.code_hash[2:],word(0),word(2),word(NOW-5),word(not self.bad))
                assert selector==READ_NUMERIC and args==feed[2:] and target==pin.address and count==6
                return tuple(word(x) for x in self.result)
            def _check_code(self,p,b): assert p==pin
        chain=Chain()
        oracle=SubscriptionOracle(chain,ServicePin(2,pin),feed)
        self.assertEqual(oracle.read(),PriceObservation(100,4,NOW-1))
        chain.bad=True
        with self.assertRaises(ProviderUnavailable):oracle.read()
        chain.bad=False
        for result in ((0,NOW,4,9000,5,3),(2**256-1,NOW,4,9000,5,3),(100,NOW-300,4,9000,5,3),(100,NOW+1,4,9000,5,3),(100,NOW,4,9000,5,0)):
            chain.result=result
            with self.assertRaises(ProviderUnavailable):oracle.read()


if __name__ == "__main__":unittest.main()
