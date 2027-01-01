"""PB-R05 real PostgreSQL and independent recovery-fence qualification.

Only disposable loopback CI databases created by this test are mutated.
"""
from contextlib import closing
from dataclasses import replace
from pathlib import Path
from hashlib import sha256
import os
import secrets
import tempfile
import threading
import unittest
import time

import psycopg
from psycopg import sql
from psycopg.conninfo import make_conninfo,conninfo_to_dict
from puffbuddies.storage.postgres import PostgresStore, RecoveryDenied, connect
from puffbuddies.api.hardening import SessionContext
from puffbuddies.domain.repositories import VersionConflict, InvalidRecord
from puffbuddies.domain.types import ProfileId, LifecycleState, IntentMode, EligibilityState, VisibilityAudience, RelationshipState
from puffbuddies.domain.profiles import ProfileRecord, persist_profile, load_profile, ProfileVisibility, persist_visibility
from puffbuddies.domain.eligibility_state import EligibilityRecord
from puffbuddies.domain.eligibility_persistence import persist_eligibility, load_eligibility
from puffbuddies.domain.matching import PairRelationship, DirectedIntent, persist_pair, persist_intent, load_pair
from puffbuddies.domain.safety import submit_report, persist_case, load_case, advance_case, request_appeal, apply_action, ModeratorRole, ModerationState, SafetyAction, ReportClass
from puffbuddies.domain.verification_reputation import issue_indicator, persist_indicator, load_indicator, VerificationKind, VerificationSource
from puffbuddies.domain.premium_entitlements import PremiumEntitlement, PremiumFeature, EntitlementState, persist_entitlement, load_entitlement
from puffbuddies.persistence.schema import TABLES
from puffbuddies.persistence.revocation import next_revocation
from puffbuddies.tests import test_pb_r04_runtime as r04

class DatabaseFixture:
    def __init__(self):
        self.admin=os.environ["PB_R05_TEST_DSN"]
        opts=conninfo_to_dict(self.admin)
        if opts.get("host")!="127.0.0.1" or opts.get("dbname")!="postgres" or opts.get("sslmode")!="disable":
            raise ValueError("disposable loopback PostgreSQL fixture required")
        self.names=[]
        self.temp=tempfile.TemporaryDirectory()
        self.fence=Path(self.temp.name)/"fence"
        self.fence.mkdir(mode=0o700)
        self.dsn,self.name=self.create()
    def create(self,template=None):
        name="pb_r05_"+secrets.token_hex(8)
        with connect(self.admin,allow_local=True) as c:
            q=sql.SQL("CREATE DATABASE {}").format(sql.Identifier(name))
            if template:
                q+=sql.SQL(" TEMPLATE {}").format(sql.Identifier(template))
            c.execute(q)
        self.names.append(name)
        return make_conninfo(self.admin,dbname=name),name
    def close(self):
        with connect(self.admin,allow_local=True) as c:
            for name in reversed(self.names):
                c.execute(sql.SQL("DROP DATABASE {} WITH (FORCE)").format(sql.Identifier(name)))
        self.temp.cleanup()
    def store(self,**kw):
        return PostgresStore(self.dsn,str(self.fence),allow_local=True,**kw)

class PersistenceTests(unittest.TestCase):
    def setUp(self):
        self.fixture=DatabaseFixture()
        self.addCleanup(self.fixture.close)
        self.store=self.fixture.store(initialize=True)
        self.addCleanup(self.store.close)

    def seed(self):
        s=self.store
        now=int(time.time())
        with s.transaction():
            p=ProfileId(s.subject(SessionContext("local-session-a","local-subject-a",now+3600,1)))
            q=ProfileId(s.subject(SessionContext("local-session-b","local-subject-b",now+3600,1)))
            for x in (p,q):
                record=ProfileRecord(x,IntentMode.BOTH,LifecycleState.ACTIVE,(("display_name","Fixture"),),(),1)
                persist_profile(s,record,expected_version=None)
                s.put_current("lifecycle",x,{"profile_id":x,"state":"ACTIVE","version":1})
                persist_eligibility(s,EligibilityRecord(x,EligibilityState.ELIGIBLE,"source","policy",now+600,1,now),expected_version=None)
                persist_visibility(s,ProfileVisibility(x,"display_name",VisibilityAudience.DISCOVERABLE,1),expected_version=None)
            return p,q,now

    def test_schema_concurrency_and_rollback(self):
        s=self.store
        p,q,now=self.seed()
        with s.transaction():
            self.assertEqual(s.conn.execute("SELECT version FROM schema_migrations ORDER BY version").fetchall(),[(1,),(2,),(3,),(4,)])
            self.assertEqual({x[0] for x in s.conn.execute("SELECT relname FROM pg_class WHERE relnamespace='puffbuddies'::regnamespace AND relispartition AND relkind='r'").fetchall()},{"record_"+t for t in TABLES})
            original=s.get("profile",p)
        with self.assertRaises(InvalidRecord):
            with s.transaction():
                s.put("profile",p,dict(original.values)|{"raw_identity":"not allowed"},expected_version=original.version)
        with self.assertRaises(RuntimeError):
            with s.transaction():
                s.put("profile",p,dict(original.values)|{"mode":"BUDDY"},expected_version=original.version)
                raise RuntimeError("rollback")
        with s.transaction():self.assertEqual(s.get("profile",p),original)
        contender=self.fixture.store()
        try:
            barrier=threading.Barrier(2)
            outcomes=[]
            def write(store,mode):
                barrier.wait(timeout=5)
                try:
                    with store.transaction():
                        store.put("profile",p,dict(original.values)|{"mode":mode},expected_version=original.version)
                    outcomes.append("committed")
                except VersionConflict:outcomes.append("conflict")
                except Exception as e:outcomes.append(type(e).__name__)
            threads=[threading.Thread(target=write,args=(s,"BUDDY")),threading.Thread(target=write,args=(contender,"DATING"))]
            for t in threads:t.start()
            for t in threads:t.join(20)
            self.assertEqual(sorted(outcomes),["committed","conflict"])
            with s.transaction():self.assertEqual(s.get("profile",p).version,original.version+1)
        finally:contender.close()
        self.assertTrue(s.reserve(session_ref="s",key="a",fingerprint="f",now_epoch=now))
        self.assertFalse(s.reserve(session_ref="s",key="a",fingerprint="f",now_epoch=now))
        s.close()
        s2=self.fixture.store()
        try:
            with s2.transaction():
                self.assertEqual(load_eligibility(s2,p)[0].state,EligibilityState.ELIGIBLE)
                self.assertEqual(load_profile(s2,p)[1],original.version+1)
            self.assertFalse(s2.reserve(session_ref="s",key="a",fingerprint="f",now_epoch=now))
        finally:s2.close()

    def test_canonical_persistence_and_deletion(self):
        s=self.store
        p,q,now=self.seed()
        left,right=sorted((p,q))
        with s.transaction():
            pair=PairRelationship(left,right,RelationshipState.MATCHED,1)
            persist_pair(s,pair,expected_version=None)
            persist_intent(s,DirectedIntent(p,q,RelationshipState.LIKED,1),expected_version=None)
            persist_intent(s,DirectedIntent(q,p,RelationshipState.LIKED,1),expected_version=None)
            case=submit_report(case_id="case-1",reporter_profile_id=q,subject_profile_id=p,report_class=ReportClass.OTHER,
                               evidence_digest=sha256(b"note").hexdigest(),evidence_ref="report-1",policy_basis="policy",retention_reason="safety")
            v=persist_case(s,case,expected_version=None)
            case=advance_case(case,target=ModerationState.TRIAGED,actor_id="moderator",role=ModeratorRole.MODERATOR)
            v=persist_case(s,case,expected_version=v.version)
            case=advance_case(case,target=ModerationState.REVIEWING,actor_id="moderator",role=ModeratorRole.MODERATOR)
            v=persist_case(s,case,expected_version=v.version)
            profile,_=load_profile(s,p)
            result=apply_action(case,profile,action=SafetyAction.WARNING,actor_id="moderator",role=ModeratorRole.MODERATOR,current_generation=s.marker(p).generation,human_reviewed=True)
            v=persist_case(s,result.case,expected_version=v.version)
            s.advance(result.subject_marker)
            case=request_appeal(result.case,subject_profile_id=p)
            persist_case(s,case,expected_version=v.version)
            indicator=issue_indicator(profile_id=p,kind=VerificationKind.ACCOUNT_CONTROL,source=VerificationSource.WALLET,source_version="v1",issued_at_epoch=now,expires_at_epoch=now+100,current_generation=s.marker(p).generation)
            persist_indicator(s,indicator.indicator,expected_version=None)
            s.advance(indicator.marker)
            ent=PremiumEntitlement(p,PremiumFeature.COSMETIC,"offer",EntitlementState.ACTIVE,"policy","pay",now,now+100)
            persist_entitlement(s,ent,expected_version=None)
            s.db.execute("INSERT INTO private_evidence VALUES(?,?,?)",("report-1",q,"note"))
            s.db.execute("INSERT INTO private_media VALUES(?,?,?,?)",("media-1",p,"image/jpeg",b"fixture"))
            s.db.execute("INSERT INTO private_evidence VALUES(?,?,?)",("orphan-1",p,"orphan"))
        s.close()
        s=self.fixture.store()
        try:
            with s.transaction():
                self.assertEqual(load_pair(s,p,q)[0].state,RelationshipState.MATCHED)
                self.assertEqual(load_case(s,"case-1")[0].state,ModerationState.APPEALED)
                self.assertIsNotNone(load_indicator(s,p,VerificationKind.ACCOUNT_CONTROL)[0])
                self.assertEqual(load_entitlement(s,p,PremiumFeature.COSMETIC)[0],ent)
                profile,pv=load_profile(s,p)
                persist_profile(s,replace(profile,lifecycle=LifecycleState.DELETE_REQUESTED),expected_version=pv)
                s.put_current("lifecycle",p,{"profile_id":p,"state":"DELETE_REQUESTED","version":2})
                s.advance(next_revocation(p,s.marker(p).generation,"DELETE_REQUESTED"))
                peer_generation=s.marker(q).generation
            s.process_deletions()
            with s.transaction():
                self.assertEqual(s.get("lifecycle",p).values["state"],"DELETION_IN_PROGRESS")
            s.close()
            s=self.fixture.store()
            s.process_deletions()
            with s.transaction():
                self.assertTrue(s.marker(p).deletion_complete)
                self.assertFalse(s.exists(p))
                self.assertGreater(s.marker(q).generation,peer_generation)
                for table in TABLES:
                    if table=="safety":continue
                    for row in s.rows(table,limit=100):
                        self.assertNotIn(p,[row.values.get(k) for k in ("profile_id","left_profile_id","right_profile_id")])
                self.assertEqual(s.db.execute("SELECT count(*) FROM private_media WHERE profile=?",(p,)).fetchone()[0],0)
                self.assertEqual(s.db.execute("SELECT count(*) FROM private_evidence").fetchone()[0],1)
                self.assertEqual(load_case(s,"case-1")[0].state,ModerationState.APPEALED)
                self.assertEqual(s.subject(SessionContext("s","local-subject-a",now+3600,1),allow_deleted=True),p)
                with self.assertRaises(PermissionError):s.subject(SessionContext("s","local-subject-a",now+3600,1))
            s.process_deletions()
            with s.transaction():self.assertTrue(s.marker(p).deletion_complete)
        finally:s.close()

    def test_actual_database_restore_and_reconnect(self):
        s=self.store
        p,q,now=self.seed()
        s.close()
        stale_dsn,_=self.fixture.create(template=self.fixture.name)
        s=self.fixture.store()
        try:
            with s.transaction():
                s.advance(next_revocation(p,s.marker(p).generation,"REVOKED"))
                expected=s.marker(p)
            s.close()
            # PostgreSQL's actual template clone captures physical schema/data.
            # The older clone must not become authoritative against the same
            # independent watermark, even though its schema is valid.
            with self.assertRaises(RecoveryDenied):
                PostgresStore(stale_dsn,str(self.fixture.fence),allow_local=True)
            current_dsn,_=self.fixture.create(template=self.fixture.name)
            clone=PostgresStore(current_dsn,str(self.fixture.fence),allow_local=True)
            try:
                with clone.transaction():self.assertEqual(clone.marker(p),expected)
                clone.conn.close()
                self.assertTrue(clone.healthy())
            finally:clone.close()
            # Exact-current restore does not implicitly initialize a new authority.
            with self.assertRaises(RecoveryDenied):
                PostgresStore(current_dsn,str(self.fixture.fence),allow_local=True,initialize=True)
        finally:s.close()

    def test_database_configuration_and_migration_integrity(self):
        s=self.store
        with self.assertRaises(ValueError):
            connect(self.fixture.dsn)
        s.close()
        with connect(self.fixture.dsn,allow_local=True) as c:
            c.execute("UPDATE puffbuddies.schema_migrations SET digest=%s WHERE version=2",("0"*64,))
        with self.assertRaises(RecoveryDenied):self.fixture.store()

class PostgreSQLBackendTests(r04.BackendTests):
    """Reuse the qualified HTTPS backend harness with PostgreSQL, not SQLite."""
    def setUp(self):
        super().setUp()
        self.database=DatabaseFixture()
        self.addCleanup(self.database.close)
        with closing(self.database.store(initialize=True)):pass
        self.env.pop("PB_LOCAL_SQLITE_QUALIFICATION",None)
        self.env.update(PB_DATABASE_URL=self.database.dsn,PB_DATABASE_FENCE_DIR=str(self.database.fence),PB_LOCAL_POSTGRES_QUALIFICATION="1")
        # Cleanup must stop the backend before dropping its isolated database.
        self.addCleanup(self.stop_process)

    def subscription_store(self):return self.database.store()

    def test_executable_backend_two_profiles_and_recovery(self):
        self.start_process()
        p,_=self.onboard("alice-token","Alice")
        q,_=self.onboard("bob-token","Bob")
        self.assertEqual(self.ok("/discovery")["items"][0]["profileId"],q)
        self.assertFalse(self.ok("/relationships/action","alice-token","POST",{"profileId":q,"action":"LIKE"})["matched"])
        self.assertTrue(self.ok("/relationships/action","bob-token","POST",{"profileId":p,"action":"LIKE"})["matched"])
        self.stop_process()
        self.start_process()
        self.assertEqual(self.ok("/session")["profileId"],p)
        self.assertEqual(self.ok("/matches")["items"][0]["profileId"],q)
        self.fixture.fail_identity=True
        self.assertEqual(self.request("/discovery")[0],503)
        self.fixture.fail_identity=False
        self.assertEqual(self.ok("/matches")["items"][0]["profileId"],q)
        self.ok("/safety/action","alice-token","POST",{"profileId":q,"action":"REPORT","details":{"note":"private note"}})
        self.ok("/lifecycle","alice-token","POST",{"action":"DELETE_REQUEST"})
        self.stop_process()
        with closing(self.database.store()) as s:
            s.process_deletions()
            s.process_deletions()
        self.start_process()
        self.assertEqual(self.ok("/deletion/status")["state"],"DELETION_COMPLETE")
        self.assertEqual(self.request("/profile")[0],403)
        self.assertEqual(self.ok("/matches","bob-token")["items"],[])
        self.stop_process()
        print("PB-R05 actual executable HTTPS/PostgreSQL restart, match and deletion qualification PASS")

    def test_local_store_transaction_replay_and_worker_expiry(self):
        with closing(self.database.store()) as s:
            with s.transaction():
                p=ProfileId(s.subject(SessionContext("s","p",200,1)))
                persist_eligibility(s,EligibilityRecord(p,EligibilityState.ELIGIBLE,"v","policy",110,1,100),expected_version=None)
            s.cleanup(111)
            with s.transaction():
                self.assertEqual(load_eligibility(s,p)[0].state,EligibilityState.EXPIRED)
                self.assertEqual(s.marker(p).generation,2)
