"""RM03 qualification against real TLS PostgreSQL/PostGIS. Synthetic records only."""
import hashlib
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
from uuid import uuid4
import psycopg
from psycopg import sql
from psycopg.conninfo import make_conninfo
from cryptography.exceptions import InvalidTag
from doobr.storage.persistence import (target, connect_checked, migration_plan, provision,
    migrate, validate_catalog, verify_ledger, runtime_connector, backup, restore, TABLES, ROOT)
from doobr.storage.crypto import encrypt_field, decrypt_field
from doobr.mobile_replay_storage import PostgresReplayLedger
from doobr.session_store import PostgresSessionStore
from doobr.auth import VerifiedPrincipal, Denied
from doobr.order_commands import run_command
from doobr.audit_verify import verify_chain
from doobr.outbox import claim

NAME="doobr_rm03"
RECOVERY="doobr_recovery_rm03"
STAGING="doobr_rm03_staging"
ADMIN=os.environ["RM03_ADMIN_DSN"]
T,OTHER,ACTOR,RETAILER,REGION,ORDER,DEVICE,COMMAND=[str(uuid4()) for _ in range(8)]
KEY=bytes(range(32))
STAMP=datetime.now(timezone.utc)
TOKEN="synthetic-jti"
def dsn(name=NAME,user="postgres"):
    return make_conninfo(ADMIN,dbname=name,user=user,password="ci-only-password")

def context(c,tenant=T):
    c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(tenant,))

class Issuer:
    def verify(self,token,at):
        return VerifiedPrincipal("synthetic","consumer","doobr-api",TOKEN,at+timedelta(hours=1))
    def is_revoked(self,*args):
        return False
class Evidence:
    def approve(self,**kwargs):
        return kwargs["action"]=="CANCEL"

class RM03(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with connect_checked(dsn(),NAME) as db:
            provision(db)
            with db.cursor() as c:
                c.execute("CREATE ROLE doobr_ci_runtime LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
                c.execute("CREATE ROLE doobr_ci_readonly LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
                c.execute("CREATE ROLE doobr_ci_migrator LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
                c.execute("GRANT doobr_runtime TO doobr_ci_runtime")
                c.execute("GRANT doobr_readonly TO doobr_ci_readonly")
                c.execute("GRANT doobr_migrator TO doobr_ci_migrator")
        with connect_checked(dsn(user="doobr_ci_migrator"),NAME) as db:
            migrate(db)
            migrate(db) # checksum-pinned no-op
        cls.connect=staticmethod(runtime_connector(dsn(user="doobr_ci_runtime"),NAME))
        cls.readonly=staticmethod(runtime_connector(dsn(user="doobr_ci_readonly"),NAME,readonly=True))
        with connect_checked(dsn(),NAME) as db, db.cursor() as c:
            c.execute("INSERT INTO doobr_private.tenants(tenant_id,label) VALUES(%s,'synthetic'),(%s,'other')",(T,OTHER))
            c.execute("INSERT INTO doobr_private.lifecycle_control(tenant_id,suspended,compliance_mode) VALUES(%s,false,'SYNTHETIC')",(T,))
            for actor,identity,kind in ((ACTOR,"synthetic:consumer","CONSUMER"),(RETAILER,"synthetic:retailer","RETAILER")):
                c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,%s,%s,'ACTIVE')",(T,actor,identity,kind))
            c.execute("""INSERT INTO doobr_private.service_regions(tenant_id,region_id,region_code,country_code,province_code,municipality_ref,boundary,policy_ref)
            VALUES(%s,%s,'test','CA','BC','synthetic',ST_Multi(ST_GeomFromText('POLYGON((0 0,2 0,2 2,0 2,0 0))',4326)),'fixture')""",(T,REGION))
            c.execute("INSERT INTO doobr_private.delivery_orders(tenant_id,order_id,consumer_id,retailer_id,region_id) VALUES(%s,%s,%s,%s,%s)",(T,ORDER,ACTOR,RETAILER,REGION))
            c.execute("""INSERT INTO doobr_private.identity_sessions(tenant_id,session_id,actor_id,issuer_ref,token_jti_digest,audience,expires_at)
            VALUES(%s,%s,%s,'synthetic',%s,'doobr-api',now()+interval '1 hour')""",(T,str(uuid4()),ACTOR,hashlib.sha256(TOKEN.encode()).digest()))
            for role in ("CONSUMER","SAFETY","COMPLIANCE"):
                c.execute("""INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at)
                VALUES(%s,%s,%s,%s,%s,'fixture',now()+interval '1 hour')""",(T,ACTOR,str(uuid4()),role,"order:"+ORDER))
            cipher=encrypt_field(key=KEY,tenant_id=T,order_id=ORDER,purpose="address",plaintext=b"synthetic address")
            c.execute("""INSERT INTO doobr_private.private_delivery_data(tenant_id,order_id,address_ciphertext,address_key_version,retention_until,legal_hold)
            VALUES(%s,%s,%s,'test-key-v1',now()+interval '1 day',true)""",(T,ORDER,cipher))
        cls.command_id=str(uuid4())

    def test_01_migrations_ownership_and_postgis(self):
        with connect_checked(dsn(),NAME) as db, db.cursor() as c:
            verify_ledger(c,migration_plan())
            validate_catalog(c)
            c.execute("SELECT count(*) FROM doobr_private.schema_migrations")
            self.assertEqual(c.fetchone(),(len(migration_plan()),))
            c.execute("SELECT count(*) FROM pg_roles WHERE rolname IN ('doobr_owner','doobr_migrator','doobr_runtime','doobr_readonly') AND NOT rolcanlogin AND NOT rolbypassrls AND NOT rolsuper")
            self.assertEqual(c.fetchone(),(4,))
            c.execute("SET LOCAL ROLE doobr_owner")
            c.execute("SELECT count(*) FROM doobr_private.tenants")
            self.assertEqual(c.fetchone(),(0,))
            context(c)
            c.execute("SELECT count(*) FROM doobr_private.tenants")
            self.assertEqual(c.fetchone(),(1,))

    def test_02_role_boundaries_and_tenant_context(self):
        with self.connect() as db, db.cursor() as c:
            c.execute("SELECT current_user")
            self.assertEqual(c.fetchone(),("doobr_runtime",))
            c.execute("SELECT count(*) FROM doobr_private.delivery_orders")
            self.assertEqual(c.fetchone(),(0,))
            context(c)
            c.execute("SELECT count(*) FROM doobr_private.delivery_orders")
            self.assertEqual(c.fetchone(),(1,))
            for statement in (
                "UPDATE doobr_private.role_grants SET role='OPERATOR'",
                "DELETE FROM doobr_private.private_delivery_data",
                "DELETE FROM doobr_private.operation_audit",
                "TRUNCATE doobr_private.order_commands",
                "CREATE TABLE doobr_private.forbidden(id int)",
                "INSERT INTO doobr_private.schema_migrations(version,checksum) VALUES('fake','fake')"):
                with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                    with db.transaction(): c.execute(statement)
            with self.assertRaises(psycopg.errors.RaiseException):
                with db.transaction(): c.execute("UPDATE doobr_private.actors SET actor_id=%s WHERE actor_id=%s",(str(uuid4()),ACTOR))
            with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                with db.transaction(): c.execute("INSERT INTO doobr_private.mobile_replay_receipts VALUES(%s,%s,%s,'REFRESH_STATUS','opaque-test',now())",(OTHER,DEVICE,COMMAND))
        with self.readonly() as db, db.cursor() as c:
            context(c)
            c.execute("SELECT count(*) FROM doobr_private.operation_audit")
            self.assertEqual(c.fetchone(),(0,))
            with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                with db.transaction(): c.execute("SELECT * FROM doobr_private.private_delivery_data")
            with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                with db.transaction(): c.execute("INSERT INTO doobr_private.mobile_replay_receipts VALUES(%s,%s,%s,'REFRESH_STATUS','opaque-test',now())",(T,DEVICE,COMMAND))
        with self.assertRaises(ValueError):
            runtime_connector(dsn(),NAME)()

    def test_03_ciphertext_and_retention(self):
        with self.connect() as db, db.cursor() as c:
            context(c)
            c.execute("SELECT address_ciphertext,address_key_version,retention_until,legal_hold FROM doobr_private.private_delivery_data")
            payload,key,until,hold=c.fetchone()
            self.assertEqual(key,"test-key-v1")
            self.assertGreater(until,STAMP)
            self.assertTrue(hold)
            self.assertNotIn(b"synthetic address",bytes(payload))
            self.assertEqual(decrypt_field(key=KEY,tenant_id=T,order_id=ORDER,purpose="address",payload=bytes(payload)),b"synthetic address")
            with self.assertRaises(InvalidTag):
                decrypt_field(key=KEY,tenant_id=OTHER,order_id=ORDER,purpose="address",payload=bytes(payload))
        with connect_checked(dsn(),NAME) as db, db.cursor() as c:
            with self.assertRaises(psycopg.errors.CheckViolation):
                with db.transaction(): c.execute("UPDATE doobr_private.private_delivery_data SET address_ciphertext=%s WHERE tenant_id=%s",(b'x'*48,T))
            with self.assertRaises(psycopg.errors.CheckViolation):
                with db.transaction(): c.execute("UPDATE doobr_private.private_delivery_data SET retention_until=created_at WHERE tenant_id=%s",(T,))

    def test_04_concurrent_replay_and_command_atomicity(self):
        ledger=PostgresReplayLedger(self.connect)
        def record(_):
            return ledger.record_once(tenant_id=T,device_id=DEVICE,command_id=COMMAND,kind="REFRESH_STATUS",opaque_ref="18cfda61-4b4b-4f2a-b2bc-a6b10e304e23",at=STAMP)
        with ThreadPoolExecutor(max_workers=5) as pool:
            self.assertEqual(sum(pool.map(record,range(5))),1)
        def order(_):
            try:
                return run_command(connect=self.connect,identity_issuer=Issuer(),session_store=PostgresSessionStore(self.connect),
                 signed_token="fixture",tenant_id=T,order_id=ORDER,command_id=self.command_id,action="CANCEL",
                 expected_revision=1,evidence_ref="synthetic",evidence_authority=Evidence())
            except Denied:
                return None
        with ThreadPoolExecutor(max_workers=4) as pool:
            results=list(pool.map(order,range(4)))
        self.assertEqual(sum(r is not None and not r.replay for r in results),1)
        self.assertTrue(order(0).replay)
        with self.connect() as db, db.cursor() as c:
            context(c)
            for table in ("order_commands","event_outbox","operation_audit"):
                c.execute(sql.SQL("SELECT count(*) FROM doobr_private.{}").format(sql.Identifier(table)))
                self.assertEqual(c.fetchone(),(1,))
            c.execute("SELECT state,revision FROM doobr_private.delivery_orders")
            self.assertEqual(c.fetchone(),("CANCELLED",2))
            # Explicit rollback of actual transaction, including trigger-produced rows.
            with self.assertRaises(RuntimeError):
                with db.transaction():
                    c.execute("""INSERT INTO doobr_private.order_commands(tenant_id,command_id,order_id,actor_id,action,target_state,request_digest,expected_revision,applied_revision)
                    VALUES(%s,%s,%s,%s,'CANCEL','CANCELLED',%s,2,3)""",(T,str(uuid4()),ORDER,ACTOR,b'z'*32))
                    raise RuntimeError("rollback fixture")
            for table in ("order_commands","event_outbox","operation_audit"):
                c.execute(sql.SQL("SELECT count(*) FROM doobr_private.{}").format(sql.Identifier(table)))
                self.assertEqual(c.fetchone(),(1,))
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=T)["entries"],1)
        workers=[str(uuid4()),str(uuid4())]
        with ThreadPoolExecutor(max_workers=2) as pool:
            claims=list(pool.map(lambda w:claim(connect=self.connect,tenant_id=T,worker_id=w,at=datetime.now(timezone.utc)),workers))
        self.assertEqual(sum(x is not None for x in claims),1)

    def test_05_staging_parity(self):
        with connect_checked(dsn(STAGING),STAGING) as db, db.cursor() as c:
            c.execute((ROOT/"staging/001_isolated_schema_roles.sql").read_text())
            c.execute("SET ROLE doobr_staging_owner")
            c.execute((ROOT/"staging/002_replay_receipts.sql").read_text())
            c.execute("RESET ROLE")
            c.execute("GRANT doobr_staging_runtime TO doobr_ci_runtime")
            c.execute("GRANT doobr_staging_readonly TO doobr_ci_readonly")
        def columns(conn,schema):
            with conn.cursor() as c:
                c.execute("""SELECT column_name,data_type,is_nullable,column_default FROM information_schema.columns
                 WHERE table_schema=%s AND table_name='mobile_replay_receipts' ORDER BY ordinal_position""",(schema,))
                result=c.fetchall()
                c.execute("""SELECT pg_get_constraintdef(co.oid) FROM pg_constraint co JOIN pg_class cl ON co.conrelid=cl.oid
                 JOIN pg_namespace n ON n.oid=cl.relnamespace WHERE n.nspname=%s AND cl.relname='mobile_replay_receipts' ORDER BY 1""",(schema,))
                return result,c.fetchall()
        with connect_checked(dsn(),NAME) as a,connect_checked(dsn(STAGING),STAGING) as b:
            self.assertEqual(columns(a,"doobr_private"),columns(b,"doobr_staging"))
            with b.cursor() as c:
                c.execute("SELECT relrowsecurity,relforcerowsecurity FROM pg_class WHERE oid='doobr_staging.mobile_replay_receipts'::regclass")
                self.assertEqual(c.fetchone(),(True,True))
                c.execute("SET ROLE doobr_staging_runtime")
                context(c)
                c.execute("INSERT INTO doobr_staging.mobile_replay_receipts VALUES(%s,%s,%s,'REFRESH_STATUS','opaque-test',now())",(T,DEVICE,COMMAND))
                context(c,OTHER)
                c.execute("SELECT count(*) FROM doobr_staging.mobile_replay_receipts")
                self.assertEqual(c.fetchone(),(0,))
                with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                    with b.transaction(): c.execute("INSERT INTO doobr_staging.mobile_replay_receipts VALUES(%s,%s,%s,'REFRESH_STATUS','opaque-test',now())",(T,DEVICE,str(uuid4())))

    def test_06_target_guards(self):
        self.assertRaises(ValueError,target,make_conninfo(dsn(),sslmode="require"),NAME)
        self.assertRaises(ValueError,target,make_conninfo(dsn(),channel_binding="prefer"),NAME)
        self.assertRaises(ValueError,target,make_conninfo(dsn(),options="-c sslmode=verify-full"),NAME)
        self.assertRaises(ValueError,target,dsn(),RECOVERY,recovery=True)
        self.assertRaises(ValueError,target,dsn(RECOVERY),RECOVERY)

    def test_07_encrypted_backup_restore(self):
        # Actual scripts exercise age, pg_dump/restore, owner, RLS and data.
        with connect_checked(dsn(RECOVERY),RECOVERY,recovery=True) as db:
            provision(db)
        with tempfile.TemporaryDirectory() as tmp:
            dest=Path(tmp)
            identity=dest/"identity"
            subprocess.run(["age-keygen","-o",str(identity)],check=True,stdout=subprocess.DEVNULL)
            recipient=dest/"recipient"
            with recipient.open("w") as f:
                subprocess.run(["age-keygen","-y",str(identity)],check=True,stdout=f)
            name=backup(dsn(),NAME,recipient,dest)
            encrypted=dest/(name+".age")
            checksum=dest/(name+".sha256")
            self.assertTrue(encrypted.read_bytes().startswith(b"age-encryption.org/v1"))
            self.assertEqual(encrypted.stat().st_mode&0o777,0o600)
            wrong=dest/"bad.sha256"
            wrong.write_text("0"*64)
            with self.assertRaises(ValueError):
                restore(dsn(RECOVERY),RECOVERY,encrypted,identity,wrong)
            restore(dsn(RECOVERY),RECOVERY,encrypted,identity,checksum)
            with self.assertRaises(ValueError):
                restore(dsn(RECOVERY),RECOVERY,encrypted,identity,checksum)
            with connect_checked(dsn(RECOVERY),RECOVERY,recovery=True) as restored,connect_checked(dsn(),NAME) as source:
                with restored.cursor() as c,source.cursor() as orig:
                    validate_catalog(c)
                    verify_ledger(c,migration_plan())
                    for table in TABLES|{"schema_migrations"}:
                        query=sql.SQL("SELECT count(*) FROM doobr_private.{}").format(sql.Identifier(table))
                        c.execute(query);orig.execute(query)
                        self.assertEqual(c.fetchone(),orig.fetchone(),table)
                    c.execute("SELECT address_ciphertext,legal_hold FROM doobr_private.private_delivery_data")
                    orig.execute("SELECT address_ciphertext,legal_hold FROM doobr_private.private_delivery_data")
                    self.assertEqual(c.fetchone(),orig.fetchone())
                    c.execute("SET LOCAL ROLE doobr_runtime")
                    c.execute("SELECT count(*) FROM doobr_private.delivery_orders")
                    self.assertEqual(c.fetchone(),(0,))
                    context(c)
                    c.execute("SELECT state,revision FROM doobr_private.delivery_orders")
                    self.assertEqual(c.fetchone(),("CANCELLED",2))
                    with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                        with restored.transaction(): c.execute("UPDATE doobr_private.operation_audit SET action='tamper'")
            def restored_connect():
                db=connect_checked(dsn(RECOVERY,user="doobr_ci_runtime"),RECOVERY,recovery=True)
                db.execute("SET ROLE doobr_runtime")
                db.commit()
                return db
            self.assertEqual(verify_chain(connect=restored_connect,tenant_id=T)["entries"],1)

if __name__=="__main__":
    unittest.main()
