"""RM09 exact stale revision and runtime immutability qualification."""
from psycopg.errors import InsufficientPrivilege
from doobr.storage.tests import test_rm09_notifications as primary

class Stale(primary.Database):
    def test_stale_order_and_immutable_event(self):
        order=self.order("ELIGIBILITY_PENDING")
        self.command(order,"APPROVE_ELIGIBILITY","OPERATOR",1)
        self.command(order,"CANCEL","CONSUMER",2)
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT event_id,order_revision FROM doobr_private.event_outbox WHERE tenant_id=%s AND order_id=%s ORDER BY order_revision",(self.t,order))
            rows=c.fetchall()
        self.assertEqual([r[1] for r in rows],[2,3])
        old,new=(str(r[0]) for r in rows)
        for column,value in (("event_id",primary.rm05.uid()),("order_revision",99),("event_type","ORDER_DELIVER")):
            from psycopg import sql
            with self.assertRaises(InsufficientPrivilege):
                with self.connect() as db,db.cursor() as c:
                    c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
                    c.execute(sql.SQL("UPDATE doobr_private.event_outbox SET {}=%s WHERE tenant_id=%s AND event_id=%s").format(sql.Identifier(column)),(value,self.t,old))
        self.at=primary.rm05.now()+primary.timedelta(seconds=1)
        self.fixture.mode="SUPPRESSED"
        self.assertEqual(self.dispatch(),"DEAD")
        self.assertTrue(self.fixture.calls[-1]["reconcile_only"])
        self.assertEqual(self.fixture.calls[-1]["event"]["event_id"],old)
        self.assertEqual(self.state_event(old)[1],[])
        self.fixture.mode="DELIVERED"
        self.assertEqual(self.dispatch(),"DELIVERED")
        self.assertFalse(self.fixture.calls[-1]["reconcile_only"])
        self.assertEqual(self.fixture.calls[-1]["event"]["event_id"],new)
        self.assertEqual(len(self.state_event(new)[1]),1)
        self.assertIsNone(self.dispatch())
