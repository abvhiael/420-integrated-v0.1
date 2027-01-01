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



class BillingLifecycleTests(unittest.TestCase):
    def test_full_lifecycle_and_new_invoice_each_term(self):
        import tempfile
        from puffbuddies.storage.runtime import RuntimeStore
        from puffbuddies.domain.types import ProfileId
        from puffbuddies.domain.premium_entitlements import (PaymentAccountBinding, PaymentSettlementSnapshot,
            PayStatus, EntitlementState, load_entitlement)
        from puffbuddies.domain.subscription_billing import SubscriptionBilling, InvoiceObservation, NATIVE_ASSET, INVOICE_SECONDS
        clock=[NOW]
        class Authority:
            merchant="merchant"
            rows={}
            calls=[]
            def ready(self):return True
            def issue(self,ref,units,expiry):
                self.calls.append(ref)
                self.rows.setdefault(ref,(units,expiry,None,0))
            def read(self,ref):
                if ref not in self.rows:return InvoiceObservation(clock[0],None,None,False,None)
                amount,expiry,status,refund=self.rows[ref]
                p=None if status is None else PaymentSettlementSnapshot("payment-"+ref,ref,"payer",self.merchant,NATIVE_ASSET,amount,refund,status,"7",clock[0])
                return InvoiceObservation(clock[0],amount,expiry,p is not None,p)
            def payer(self,session,profile):return PaymentAccountBinding(profile,"payer")
            def hosted_checkout(self,ref):return ref
        auth=Authority()
        with tempfile.TemporaryDirectory() as path:
            store=RuntimeStore(path)
            try:
                profile=ProfileId("profile")
                def new_billing():return SubscriptionBilling(store,auth,lambda:PriceObservation(1,2,clock[0]),b"k"*32,"policy",lambda:clock[0])
                b=new_billing()
                def select(t):
                    with store.transaction():return b.select(profile,None,t)
                def checkout():
                    with store.transaction():return b.checkout(profile,None)
                def status():
                    with store.transaction():return b.view(b.reconcile(profile,None))
                select(Tier.PLUS)
                first=checkout()["checkoutUrl"]
                self.assertEqual(checkout()["checkoutUrl"],first)
                self.assertEqual(auth.calls,[first])
                amount,expiry,_,_=auth.rows[first]
                auth.rows[first]=(amount,expiry,PayStatus.FAILED,0)
                self.assertEqual(status()["activeTier"],"FREE")
                self.assertIsNotNone(status()["pending"])
                auth.rows[first]=(amount,expiry,PayStatus.SETTLED,0)
                self.assertEqual(status()["activeTier"],"PLUS")
                self.assertEqual(select(Tier.PREMIUM)["nextTier"],"PREMIUM")
                self.assertEqual(status()["activeTier"],"PLUS")
                clock[0]+=TERM_SECONDS
                self.assertEqual(status()["activeTier"],"FREE")
                select(Tier.PREMIUM)
                second=checkout()["checkoutUrl"]
                self.assertNotEqual(first,second)
                amount,expiry,_,_=auth.rows[second]
                auth.rows[second]=(amount,expiry,PayStatus.SETTLED,0)
                self.assertEqual(status()["activeTier"],"PREMIUM")
                self.assertEqual(select(Tier.PLUS)["nextTier"],"PLUS")
                self.assertEqual(select(Tier.FREE)["activeTier"],"PREMIUM")
                clock[0]+=TERM_SECONDS
                self.assertEqual(status()["activeTier"],"FREE")
                self.assertEqual(status()["nextTier"],"FREE")
                select(Tier.PLUS)
                third=checkout()["checkoutUrl"]
                self.assertNotIn(third,(first,second))
                amount,expiry,_,_=auth.rows[third]
                clock[0]+=INVOICE_SECONDS
                self.assertIsNone(status()["pending"])
                select(Tier.PLUS)
                fourth=checkout()["checkoutUrl"]
                self.assertNotEqual(fourth,third)
                amount,expiry,_,_=auth.rows[fourth]
                auth.rows[fourth]=(amount,expiry,PayStatus.SETTLED,0)
                self.assertEqual(status()["activeTier"],"PLUS")
                auth.rows[fourth]=(amount,expiry,PayStatus.REFUNDED,amount)
                self.assertEqual(status()["activeTier"],"FREE")
                with store.transaction():
                    for feature in PLUS:
                        item,_=load_entitlement(store,profile,feature)
                        self.assertEqual(item.state,EntitlementState.REVOKED)
                    state=store.get("subscription",str(profile)).values
                    self.assertIsNone(state["active"])
                    self.assertIsNone(state["pending"])
                    self.assertNotIn(fourth,str(state))
            finally:store.close()

if __name__ == "__main__":unittest.main()
