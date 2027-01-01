"""Focused policy checks using actual gateway persistence and wallet edge binding."""
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch
from puffbuddies.api import reviews
from puffbuddies.api.browser_auth import AuthEdge
from puffbuddies.api.gateway import DomainGateway
from puffbuddies.api.hardening import SessionContext
from puffbuddies.domain import safety as s
from puffbuddies.domain.types import ProfileId, LifecycleState, IntentMode
from puffbuddies.domain.profiles import ProfileRecord, ProfileDenied, persist_profile
from puffbuddies.storage.runtime import RuntimeStore


class Policy(TestCase):
    def setUp(self):
        temp=TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.store=RuntimeStore(temp.name)
        self.addCleanup(self.store.close)
        self.g=DomainGateway(self.store,None,eligibility_policy="test",premium_policy="test",clock=lambda:1000)
        self.session=SessionContext("session","subject",1500,1)
        edge=AuthEdge(None,self.store,None,[],None,clock=self.g.clock)
        self.p=ProfileId(edge.store_session(self.session)["profileId"])
        with self.store.transaction():
            self.q=ProfileId(self.store.subject(SessionContext("two","target",1500,1)))
            for who in (self.p,self.q):
                self.g._write_state(who,LifecycleState.ACTIVE)
                persist_profile(self.store,ProfileRecord(who,IntentMode.BOTH,LifecycleState.ACTIVE,(),()),expected_version=None)
            self.case=self.g.safety_action(self.p,dict(profileId=str(self.q),action="REPORT",
                details=dict(note="A report",category="SPAM_BOTTING_MANIPULATION")))[1]["caseId"]

    def test_wallet_hidden_expiry_and_revocation(self):
        with self.store.transaction(),patch.object(self.g,"_ordinary"):
            self.assertFalse(reviews.badges(self.g,self.p))
            self.g.reviews(self.p,dict(operation="VISIBILITY",kind="ACCOUNT_CONTROL",visible=True))
            self.assertEqual(reviews.badges(self.g,self.p),["account_control_verified"])
            self.g.clock=lambda:1500
            self.assertFalse(reviews.badges(self.g,self.p))
            reviews.wallet_proof(self.store,str(self.p),1500,1600)
            self.assertTrue(reviews.badges(self.g,self.p))
            reviews.wallet_proof(self.store,str(self.p),1501)
            self.assertFalse(reviews.badges(self.g,self.p))

    def test_separation_and_hold(self):
        with self.store.transaction(),patch.object(self.g,"_ordinary"):
            c,_=s.load_case(self.store,self.case)
            self.assertFalse(reviews.available(c,self.p,s.ModeratorRole.MODERATOR))
            self.assertFalse(reviews.available(c,self.q,s.ModeratorRole.SENIOR_MODERATOR))
            def act(role,op,version):
                with patch.object(reviews,"role_for",return_value=role):
                    return self.g.reviews(ProfileId("staff"),dict(operation=op,version=version,
                        caseId=self.case,reason="Review recorded"))
            t,m=s.ModeratorRole.TRIAGE,s.ModeratorRole.MODERATOR
            self.assertRaises(PermissionError,act,t,"OPEN",1)
            act(t,"TRIAGE",1)
            self.assertRaises(PermissionError,act,t,"REVIEW",2)
            act(m,"REVIEW",2)
            act(m,"OPEN",3)
            self.assertRaises(PermissionError,act,m,"BAN",3)
            act(m,"ELIGIBILITY_HOLD",3)
            self.assertEqual(self.g._state(self.q),LifecycleState.RESTRICTED)
            self.assertRaises(ProfileDenied,self.g.lifecycle,self.q,{"action":"DEACTIVATE"})

    def test_rate_and_block(self):
        with self.store.transaction():
            for i in range(19):
                self.g.safety_action(self.p,dict(profileId=str(self.q),action="REPORT",details={"note":str(i)}))
            with self.assertRaises(PermissionError):
                self.g.safety_action(self.p,dict(profileId=str(self.q),action="REPORT"))
            self.g.safety_action(self.p,dict(profileId=str(self.q),action="BLOCK"))
            self.assertEqual(self.store.db.execute("SELECT count(*) FROM pb_reviews").fetchone()[0],20)
