"""RM05: isolated synthetic lifecycle integrity. No real delivery or financial effects."""
import os
import unittest
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime,timezone,timedelta
from uuid import uuid4
from psycopg import errors
from psycopg.conninfo import make_conninfo
from doobr.auth import Denied,Session,Grant,VerifiedPrincipal
from doobr.order_commands import run_command
from doobr.dispatch import offer,decide,release_assignment,match_couriers
from doobr.custody import apply_custody
from doobr.returns import transition_return
from doobr.tracking import permission_change,record_location
from doobr.audit_verify import verify_chain
from doobr.storage.crypto import encrypt_field
from doobr.storage.persistence import connect_checked,provision,migrate,migration_plan,runtime_connector,validate_catalog,verify_ledger

def uid():return str(uuid4())
def now():return datetime.now(timezone.utc)
class Issuer:
    revoked=False
    def verify(self,t,at):return VerifiedPrincipal("fixture","subject","doobr-api",t,at+timedelta(hours=1))
    def is_revoked(self,*args):return self.revoked
class Store:
    def __init__(self,tenant,actors):self.tenant,self.actors=tenant,actors;self.resources=[]
    def resolve(self,subject,token,tenant):
        if token not in self.actors:return None
        return Session(self.tenant,self.actors[token],subject,"fixture",token,now()+timedelta(hours=1),False,None)
    def grants(self,tenant,actor):
        role=next(r for r,a in self.actors.items() if a==actor)
        return [Grant("COURIER" if role=="OTHER_COURIER" else role,"order:"+o,now()+timedelta(hours=1),False) for o in self.resources]
class Authority:
    def __init__(self,allow=True,callback=None):self.allow,self.callback=allow,callback
    def approve(self,**kw):
        if self.callback:self.callback()
        return self.allow
def encrypt(**kw):
    return encrypt_field(key=bytes(range(32)),tenant_id=kw["tenant_id"],order_id=kw["order_id"],
                         purpose="custody",plaintext=b"synthetic evidence"),"test-v1"

class RM05(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.name="doobr_rm05";cls.dsn=os.environ["RM05_ADMIN_DSN"]
        with connect_checked(cls.dsn,cls.name) as db:
            provision(db)
            with db.cursor() as c:
                c.execute("CREATE ROLE doobr_ci_rm05 LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
                c.execute("GRANT doobr_runtime TO doobr_ci_rm05")
            migrate(db)
        cls.connect=staticmethod(runtime_connector(make_conninfo(cls.dsn,user="doobr_ci_rm05"),cls.name))
    def setUp(self):
        self.t,self.r=uid(),uid();self.actors={k:uid() for k in ("CONSUMER","RETAILER","COURIER","OTHER_COURIER","OPERATOR")}
        self.issuer=Issuer();self.store=Store(self.t,self.actors);self.good=Authority()
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("INSERT INTO doobr_private.tenants(tenant_id,label) VALUES(%s,'synthetic')",(self.t,))
            c.execute("INSERT INTO doobr_private.lifecycle_control(tenant_id,suspended,compliance_mode) VALUES(%s,false,'SYNTHETIC')",(self.t,))
            for role,actor in self.actors.items():
                c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,%s,%s,'ACTIVE')",
                    (self.t,actor,role,"COURIER" if role=="OTHER_COURIER" else role))
            c.execute("""INSERT INTO doobr_private.service_regions(tenant_id,region_id,region_code,country_code,province_code,municipality_ref,boundary,policy_ref)
              VALUES(%s,%s,'fixture','CA','BC','synthetic',ST_Multi(ST_GeomFromText('POLYGON((0 0,2 0,2 2,0 2,0 0))',4326)),'fixture')""",(self.t,self.r))
            c.execute("""INSERT INTO doobr_private.courier_region_presence(tenant_id,courier_id,region_id,capacity,eligibility_verified_at,updated_at,expires_at)
                VALUES(%s,%s,%s,1,now(),now(),now()+interval '10 minutes')""",(self.t,self.actors["COURIER"],self.r))
    def order(self,state="DRAFT"):
        o=uid();self.store.resources.append(o)
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("INSERT INTO doobr_private.delivery_orders(tenant_id,order_id,consumer_id,retailer_id,region_id,state) VALUES(%s,%s,%s,%s,%s,%s)",
                (self.t,o,self.actors["CONSUMER"],self.actors["RETAILER"],self.r,state))
        return o
    def common(self,o,role):return dict(connect=self.connect,issuer=self.issuer,store=self.store,token=role,tenant_id=self.t,order_id=o)
    def state(self,o):
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT state,revision FROM doobr_private.delivery_orders WHERE tenant_id=%s AND order_id=%s",(self.t,o))
            return c.fetchone()
    def command(self,o,action,role,rev,cmd=None,authority=None):
        return run_command(connect=self.connect,identity_issuer=self.issuer,session_store=self.store,
            signed_token=role,tenant_id=self.t,order_id=o,command_id=cmd or uid(),action=action,
            expected_revision=rev,evidence_ref="synthetic",evidence_authority=authority or self.good)
    def make_offer(self,o,offer_id=None,rev=1):
        return offer(**self.common(o,"OPERATOR"),courier_id=self.actors["COURIER"],offer_id=offer_id or uid(),
            expected_revision=rev,requested_units=1,expires_at=now()+timedelta(minutes=5),eligibility=self.good)
    def accept(self,o,f,accept=True):return decide(**self.common(o,"COURIER"),offer_id=f,accept=accept,eligibility=self.good)
    def assigned(self):
        o=self.order("RETAILER_READY");f=self.make_offer(o);self.accept(o,f);return o
    def pickup(self,o,rev=3,role="COURIER",action="PICKUP",cmd=None,evidence=None):
        return apply_custody(**self.common(o,role),command_id=cmd or uid(),evidence_id=evidence or uid(),
            action=action,expected_revision=rev,package_seal_ref="synthetic",issuer_evidence_ref="synthetic",
            recipient_id_ref="synthetic",recipient_name_ref="synthetic",signature_ref="synthetic",
            authority=self.good,encrypt=encrypt)
    def count(self,table,o):
        from psycopg import sql
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute(sql.SQL("SELECT count(*) FROM doobr_private.{} WHERE tenant_id=%s AND order_id=%s").format(sql.Identifier(table)),(self.t,o))
            return c.fetchone()[0]
    def test_01_catalogue_and_fabricated_transitions(self):
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            validate_catalog(c);verify_ledger(c,migration_plan())
            self.assertEqual(len(migration_plan()),21)
        o=self.order()
        for target in ("ASSIGNED","CLOSED","ELIGIBILITY_PENDING","CANCELLED"):
            with self.assertRaises(errors.RaiseException):
                with self.connect() as db,db.cursor() as c:
                    c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
                    c.execute("UPDATE doobr_private.delivery_orders SET state=%s,revision=2 WHERE tenant_id=%s AND order_id=%s",(target,self.t,o))
        self.assertEqual(self.state(o),("DRAFT",1))
        self.assertEqual(self.count("lifecycle_history",o),0)
        with self.assertRaises(errors.RaiseException):
            with self.connect() as db,db.cursor() as c:
                c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
                c.execute("""INSERT INTO doobr_private.order_commands(tenant_id,command_id,order_id,actor_id,action,target_state,request_digest,expected_revision,applied_revision)
                    VALUES(%s,%s,%s,%s,'CANCEL','CANCELLED',%s,1,2)""",(self.t,uid(),o,self.actors["CONSUMER"],b'x'*32))
        self.assertEqual(self.count("order_commands",o),0)
    def test_02_cancel_concurrency_terminal_audit_and_revocation(self):
        o=self.order();command=uid()
        def attempt(_):
            try:return self.command(o,"CANCEL","CONSUMER",1,command)
            except Denied:return None
        with ThreadPoolExecutor(max_workers=5) as pool: results=list(pool.map(attempt,range(5)))
        self.assertEqual(sum(x is not None and not x.replay for x in results),1)
        self.assertTrue(self.command(o,"CANCEL","CONSUMER",1,command).replay)
        self.assertEqual(self.state(o),("CANCELLED",2))
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",2)
        for table in ("lifecycle_history","order_commands","event_outbox","operation_audit"):
            self.assertEqual(self.count(table,o),1)
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],1)
        self.issuer.revoked=True
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1,command)
    def test_03_scheduling_capacity_decline_and_release(self):
        a,b=self.order("RETAILER_READY"),self.order("RETAILER_READY")
        self.assertEqual(match_couriers(**self.common(a,"OPERATOR"),eligibility=self.good),((self.actors["COURIER"],1),))
        fa,fb=self.make_offer(a),self.make_offer(b)
        def try_accept(pair):
            try:return self.accept(*pair)
            except Denied:return None
        with ThreadPoolExecutor(max_workers=2) as pool:result=list(pool.map(try_accept,[(a,fa),(b,fb)]))
        self.assertEqual(result.count("ASSIGNED"),1)
        winner,loser=(a,b) if result[0] else (b,a)
        lf=fb if result[0] else fa
        self.assertEqual(release_assignment(**self.common(winner,"OPERATOR"),eligibility=self.good,reason="synthetic interruption"),"RETAILER_READY")
        self.assertEqual(self.accept(loser,lf,False),"RETAILER_READY")
        self.assertEqual(self.state(winner),("RETAILER_READY",4))
        self.assertEqual(self.state(loser),("RETAILER_READY",3))
        self.assertEqual(self.count("lifecycle_history",winner),3)
    def test_04_custody_tracking_and_terminal_cleanup(self):
        o=self.assigned();p=uid()
        for action in ("PICKUP","DELIVER","RETURN","ASSIGN"):
            with self.assertRaises(Denied):self.command(o,action,"COURIER",3)
        with self.assertRaises(Denied):self.pickup(o,role="OTHER_COURIER")
        with self.assertRaises(Denied):self.command(o,"START_TRANSIT","OTHER_COURIER",3)
        permission_change(**self.common(o,"COURIER"),permission_id=p,grant=True,authority=self.good,expires_at=now()+timedelta(minutes=5))
        def track(seq):return record_location(**self.common(o,"COURIER"),permission_id=p,sequence=seq,
            observed_at=now(),latitude=1,longitude=1,encrypt=encrypt,geofence=self.good)
        self.assertEqual(track(1)["sequence"],1)
        with self.assertRaises(Denied):track(1)
        command,evidence=uid(),uid()
        self.assertFalse(self.pickup(o,cmd=command,evidence=evidence)["replay"])
        self.assertTrue(self.pickup(o,cmd=command,evidence=evidence)["replay"])
        self.command(o,"START_TRANSIT","COURIER",4);self.command(o,"START_HANDOFF","COURIER",5)
        self.pickup(o,rev=6,action="DELIVER")
        self.assertEqual(self.state(o),("DELIVERED",7))
        with self.assertRaises(Denied):track(2)
        self.command(o,"CLOSE","OPERATOR",7)
        self.assertEqual(self.state(o),("CLOSED",8))
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT state FROM doobr_private.dispatch_assignments WHERE order_id=%s",(o,))
            self.assertEqual(c.fetchone(),("RELEASED",))
            c.execute("SELECT state FROM doobr_private.location_permissions WHERE order_id=%s",(o,))
            self.assertEqual(c.fetchone(),("REVOKED",))
        self.assertEqual(self.count("custody_evidence",o),2)
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],5)
    def test_05_exception_return_recovery(self):
        o=self.assigned();self.pickup(o);self.command(o,"START_TRANSIT","COURIER",4);self.command(o,"START_HANDOFF","COURIER",5)
        deadline=now()+timedelta(hours=1)
        def ret(action,role,rev,cmd=None,event=None,auth=None):
            return transition_return(**self.common(o,role),command_id=cmd or uid(),event_id=event or uid(),
                action=action,expected_revision=rev,reason="NO_SHOW",policy_ref="synthetic",deadline_at=deadline,
                proof_ref="synthetic",authority=auth or self.good,encrypt=encrypt)
        with self.assertRaises(Denied):ret("FAIL_DELIVERY","COURIER",6,auth=Authority(False))
        self.assertEqual(self.state(o),("HANDOFF_PENDING",6))
        self.assertEqual(self.count("return_events",o),0)
        ret("FAIL_DELIVERY","COURIER",6);ret("REQUIRE_RETURN","OPERATOR",7)
        with self.assertRaises(Denied):ret("RETURN","OTHER_COURIER",8)
        ret("RETURN","COURIER",8)
        cmd,event=uid(),uid()
        ret("RECONCILE","OPERATOR",9,cmd,event)
        self.assertTrue(ret("RECONCILE","OPERATOR",9,cmd,event)["replay"])
        self.assertEqual(self.state(o),("RECONCILED",10))
        self.assertEqual(self.count("return_events",o),4)
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],7)
    def test_06_suspension_missing_control_and_mid_command_revocation(self):
        o=self.order()
        def suspend(value):
            with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
                c.execute("UPDATE doobr_private.lifecycle_control SET suspended=%s WHERE tenant_id=%s",(value,self.t))
        suspend(True)
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1)
        suspend(False)
        with self.assertRaises(Denied):
            self.command(o,"CANCEL","CONSUMER",1,authority=Authority(callback=lambda:setattr(self.issuer,"revoked",True)))
        self.issuer.revoked=False
        self.assertEqual(self.state(o),("DRAFT",1))
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            with self.assertRaises(errors.InsufficientPrivilege):
                with db.transaction():c.execute("UPDATE doobr_private.lifecycle_control SET suspended=false")
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("DELETE FROM doobr_private.lifecycle_control WHERE tenant_id=%s",(self.t,))
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1)
        self.assertEqual(self.count("lifecycle_history",o),0)

if __name__=="__main__":unittest.main()
