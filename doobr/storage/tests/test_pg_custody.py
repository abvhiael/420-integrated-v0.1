import unittest
from datetime import datetime,timedelta,timezone
from doobr.storage.tests.lifecycle_fixture import fixture_database, remove_fixture_role
from doobr.storage.crypto import encrypt_field
from doobr.custody import apply_custody
from doobr.order_commands import run_command
from uuid import uuid4
from doobr.auth import Denied,Session,Grant,VerifiedPrincipal
T="00000000-0000-4000-8000-000000004001"
C="00000000-0000-4000-8000-000000004002"
B="00000000-0000-4000-8000-000000004003"
S="00000000-0000-4000-8000-000000004004"
R="00000000-0000-4000-8000-000000004005"
O="00000000-0000-4000-8000-000000004006"
F="00000000-0000-4000-8000-000000004007"
class Issuer:
 def verify(self,token,now):return VerifiedPrincipal("issuer","subject","doobr-api","jti",now+timedelta(minutes=5))
 def is_revoked(self,*a):return False
class Store:
 def resolve(self,subject,token,tenant):return Session(T,C,subject,"issuer","jti",datetime.now(timezone.utc)+timedelta(minutes=5),False,None)
 def grants(self,tenant,actor):return [Grant("COURIER","order:"+O,datetime.now(timezone.utc)+timedelta(minutes=5),False)]
class Approve:
 def approve(self,**kwargs):return True
class Reject:
 def approve(self,**kwargs):return False
class PG(unittest.TestCase):
 @classmethod
 def setUpClass(cls):
  cls.admin,cls.connect=fixture_database("doobr_r02_9","doobr_r029_user")
  with cls.admin.transaction(),cls.admin.cursor() as c:
   c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(T,))
   c.execute("INSERT INTO doobr_private.tenants(tenant_id,label) VALUES(%s,'tenant')",(T,))
   c.execute("INSERT INTO doobr_private.lifecycle_control(tenant_id,suspended,compliance_mode) VALUES(%s,false,'SYNTHETIC')",(T,))
   for actor,kind in ((C,'COURIER'),(B,'CONSUMER'),(S,'RETAILER')):
    c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,%s,%s,'ACTIVE')",(T,actor,kind+actor,kind))
   c.execute("""INSERT INTO doobr_private.service_regions
     (tenant_id,region_id,region_code,country_code,province_code,municipality_ref,boundary,policy_ref)
     VALUES(%s,%s,'test','CA','BC','Vancouver',ST_Multi(ST_GeomFromText('POLYGON((-123 49,-122 49,-122 50,-123 50,-123 49))',4326)),'policy')""",(T,R))
   c.execute("INSERT INTO doobr_private.delivery_orders(tenant_id,order_id,consumer_id,retailer_id,region_id,state) VALUES(%s,%s,%s,%s,%s,'ASSIGNED')",(T,O,B,S,R))
   c.execute("""INSERT INTO doobr_private.dispatch_offers
    (tenant_id,offer_id,order_id,courier_id,region_id,requested_units,offered_at,expires_at,state)
    VALUES(%s,%s,%s,%s,%s,1,now(),now()+interval '1 hour','ACCEPTED')""",(T,F,O,C,R))
   c.execute("""INSERT INTO doobr_private.dispatch_assignments
    (tenant_id,order_id,courier_id,offer_id,reserved_units,state) VALUES(%s,%s,%s,%s,1,'ACTIVE')""",(T,O,C,F))
 @classmethod
 def tearDownClass(cls):
  remove_fixture_role(cls.admin,"doobr_r029_user")
 def command(self,action,command_id,evidence_id,revision,authority=None,**override):
  args=dict(connect=self.connect,issuer=Issuer(),store=Store(),
   token='valid',tenant_id=T,order_id=O,command_id=command_id,evidence_id=evidence_id,
   action=action,expected_revision=revision,package_seal_ref='sealed',
   issuer_evidence_ref='verified-retailer-custody',recipient_id_ref='verified-id',
   recipient_name_ref='verified-name',signature_ref='verified-signature',
   authority=authority or Approve(),encrypt=lambda **kw:(encrypt_field(key=bytes(range(32)),tenant_id=kw["tenant_id"],order_id=kw["order_id"],purpose="custody",plaintext=b"synthetic fixture"),'key-v1'))
  return apply_custody(**(args|override))
 def test_atomic_pickup_replay_and_handoff_rejection(self):
  cmd='00000000-0000-4000-8000-000000004011'
  evidence='00000000-0000-4000-8000-000000004012'
  result=self.command('PICKUP',cmd,evidence,1)
  self.assertEqual((result['state'],result['revision'],result['replay']),('PICKED_UP',2,False))
  self.assertTrue(self.command('PICKUP',cmd,evidence,1)['replay'])
  with self.assertRaises(Denied):self.command('PICKUP',cmd,evidence,1,package_seal_ref='changed')
  # Exercise actual intermediate commands; no privileged state jump.
  for action,revision in (("START_TRANSIT",2),("START_HANDOFF",3)):
   run_command(connect=self.connect,identity_issuer=Issuer(),session_store=Store(),signed_token="valid",
       tenant_id=T,order_id=O,command_id=str(uuid4()),action=action,expected_revision=revision,
       evidence_ref="synthetic-authority",evidence_authority=Approve())
  cmd2='00000000-0000-4000-8000-000000004013'
  ev2='00000000-0000-4000-8000-000000004014'
  with self.assertRaises(Denied):self.command('DELIVER',cmd2,ev2,4,authority=Reject())
  with self.admin.cursor() as c:
   c.execute("SELECT count(*) FROM doobr_private.custody_evidence WHERE tenant_id=%s AND evidence_id=%s",(T,ev2))
   self.assertEqual(c.fetchone()[0],0)
  self.assertEqual(self.command('DELIVER',cmd2,ev2,4)['state'],'DELIVERED')
  self.assertTrue(self.command('DELIVER',cmd2,ev2,4)['replay'])
  with self.admin.cursor() as c:
   c.execute("SELECT count(*) FROM doobr_private.custody_evidence WHERE tenant_id=%s AND order_id=%s",(T,O))
   self.assertEqual(c.fetchone()[0],2)
   c.execute("SELECT state FROM doobr_private.dispatch_assignments WHERE tenant_id=%s AND order_id=%s",(T,O))
   self.assertEqual(c.fetchone(),("RELEASED",))
if __name__=='__main__':unittest.main()
