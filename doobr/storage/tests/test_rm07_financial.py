"""RM07 isolated actual signature/ABI, persistence and consumer projection."""
import unittest
from concurrent.futures import ThreadPoolExecutor
from doobr.auth import Denied
from doobr.financial_authority import reconcile,validate,projection,digest
from doobr.consumer_view import read_own_order
from doobr.storage.tests.financial_fixture import Fixture,h
from doobr.storage.tests import test_rm06_compliance as rm06
from doobr.storage.tests import test_rm05_lifecycle as rm05

class Wire(unittest.TestCase):
    def setUp(self):
        self.f=Fixture();self.addCleanup(self.f.close)
        self.o=rm05.uid();p=self.f.payment(self.o)
        self.f.snapshots[p]=self.f.initial(p);self.ctx=dict(tenant=rm05.uid(),order=self.o,consumer=rm05.uid(),retailer=rm05.uid(),
           seller="seller",retailer_order="order",payment=p,amount=100,currency="CAD")
    def test_actual_signature_and_current_abi(self):
        self.assertEqual(self.f.authority.observe(**self.ctx)[0]["status"],"SETTLED")
        self.assertEqual(set(self.f.calls),{"eth_chainId","eth_getBlockByNumber","eth_getCode","eth_call"})
    def test_forgery_scope_outage_finality_and_revocation(self):
        for mode in ("outage","wrong-owner","forged","expired","wrong-merchant","stale","not-settled","replay"):
            self.f.mode="ok";self.f.authority.observe(**self.ctx);self.f.mode=mode
            with self.subTest(mode=mode),self.assertRaises(Denied):self.f.authority.observe(**self.ctx)
        self.f.mode="ok";self.f.write_keys(True)
        with self.assertRaises(Denied):self.f.authority.observe(**self.ctx)
    def test_vault_exact_forwarding_and_policy(self):
        s=self.f.with_vault(self.ctx["payment"])
        self.assertEqual(self.f.authority.observe(**self.ctx)[0]["dev_minor"],1)
        self.f.mode="missing-vault"
        with self.assertRaises(Denied):self.f.authority.observe(**self.ctx)
        self.f.mode="ok";s.update(dev_minor=2,platform_minor=8)
        with self.assertRaises(Denied):self.f.authority.observe(**self.ctx)
    def test_conservation_and_protected_amounts(self):
        s=self.f.snapshots[self.ctx["payment"]]
        for changes in ({"gross_minor":True},{"retailer_minor":81},{"protected_minor":1},{"bps":1001},{"eligible_net_minor":100},{"refunded_minor":1},{"tip_units":1},{"policy_id":h("other")}):
            with self.subTest(changes=changes),self.assertRaises(Denied):validate(dict(s,**changes),100)
        for refund in (20,100):
            s=self.f.correction(self.ctx["payment"],refund)
            self.assertEqual(self.f.authority.observe(**self.ctx)[0]["refunded_minor"],refund)

class Database(rm06.RM06):
    # Reuse real qualified admission and lifecycle fixtures, but only explicitly
    # named new methods are executed by the dedicated workflow.
    def view(self,o,role="CONSUMER"):
        return read_own_order(connect=self.connect,identity_issuer=self.issuer,session_store=self.store,
            signed_token=role,tenant_id=self.t,order_id=o)
    def test_12_financial_admission_projection_reversal_and_replay(self):
        self.verified();o=self.order();self.admit(o);p=self.finance.payment(o)
        self.assertEqual(self.view(o).receipt_status,"SETTLED")
        with self.assertRaises(Denied):self.view(o,"OTHER_COURIER")
        self.assertFalse(reconcile(connect=self.connect,tenant=self.t,order=o))
        self.finance.correction(p,25)
        self.assertEqual(self.view(o).receipt_status,"NOT_VERIFIED")
        self.assertTrue(reconcile(connect=self.connect,tenant=self.t,order=o))
        self.assertEqual(self.view(o).receipt_status,"PARTIALLY_REFUNDED")
        self.finance.correction(p,100)
        self.assertTrue(reconcile(connect=self.connect,tenant=self.t,order=o))
        self.assertEqual(self.view(o).receipt_status,"REFUNDED")
        self.finance.mode="outage"
        self.assertEqual(self.view(o).receipt_status,"NOT_VERIFIED")
        self.assertEqual(self.count("financial_observations",o),3)
    def test_13_admission_denied_without_financial_authority(self):
        self.verified();o=self.order();self.connect.financial_authority=None
        with self.assertRaises(Denied):self.admit(o)
        self.assertEqual(self.state(o),("DRAFT",1));self.assertEqual(self.count("financial_observations",o),0)
    def test_14_correction_concurrency_and_rollback(self):
        self.verified();o=self.order();self.admit(o);p=self.finance.payment(o)
        self.finance.correction(p,10)
        with ThreadPoolExecutor(max_workers=4) as pool:
            results=list(pool.map(lambda _:reconcile(connect=self.connect,tenant=self.t,order=o),range(4)))
        self.assertEqual(results.count(True),1)
        self.assertEqual(self.count("financial_observations",o),2)
        self.finance.snapshots[p]=self.finance.initial(p)
        with self.assertRaises(Denied):reconcile(connect=self.connect,tenant=self.t,order=o)
        self.assertEqual(self.view(o).receipt_status,"NOT_VERIFIED")
    def test_15_cross_order_payment_and_vault_replay(self):
        self.verified();a,b=self.order(),self.order()
        self.admit(a);p=self.finance.payment(a)
        self.finance.payment=lambda _:p
        with self.assertRaises(Denied):self.admit(b)
        self.assertEqual(self.state(b),("DRAFT",1))
        self.assertEqual(self.count("financial_observations",b),0)

    def test_16_cross_tenant_global_payment_claim_and_compensation(self):
        self.verified();o=self.order();p=self.finance.payment(o)
        self.finance.snapshots[p]=self.finance.initial(p)
        first=self.finance.with_vault(p).copy()
        self.admit(o)
        self.assertEqual(self.count("financial_vault_claims",o),1)
        # An independently signed assertion cannot reuse a contribution on another order.
        other=self.order();q=self.finance.payment(other)
        self.finance.snapshots[q]=self.finance.initial(q)
        second=self.finance.with_vault(q)
        for k in ("revenue_ref","contribution_id","vault_tx"):second[k]=first[k]
        with self.assertRaises(Denied):self.admit(other)
        self.assertEqual(self.state(other),("DRAFT",1))
        # Explicit second tenant; retain the first tenant and its global claim.
        self.connect=self.raw_connect
        self.setUp();self.verified()
        other=self.order();self.finance.payment=lambda _:p
        self.finance.snapshots[p]=self.finance.initial(p)
        with self.assertRaises(Denied):self.admit(other)
        self.assertEqual(self.state(other),("DRAFT",1))
    def test_17_refund_and_outage_veto_progression(self):
        self.verified();o=self.order();self.admit(o);p=self.finance.payment(o)
        self.finance.mode="outage"
        with self.assertRaises(Denied):self.command(o,"APPROVE_ELIGIBILITY","OPERATOR",2)
        self.finance.mode="ok";self.finance.correction(p,25)
        with self.assertRaises(Denied):self.command(o,"APPROVE_ELIGIBILITY","OPERATOR",2)
        self.assertTrue(reconcile(connect=self.connect,tenant=self.t,order=o))
        with self.assertRaises(Denied):self.command(o,"APPROVE_ELIGIBILITY","OPERATOR",2)
        self.assertEqual(self.state(o),("ELIGIBILITY_PENDING",2))
