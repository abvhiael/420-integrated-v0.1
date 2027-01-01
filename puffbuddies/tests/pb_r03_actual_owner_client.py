"""Actual Go owner TLS integration; invoked by the Go owner HTTP test."""
import os
import threading
from http.server import ThreadingHTTPServer
from hashlib import sha256
from puffbuddies.domain.age_verification import AgeVerificationRequest, VerificationDecision
from puffbuddies.domain.types import ProfileId
from puffbuddies.integrations.configuration import compose
from puffbuddies.tests.test_pb_r03_provider_composition import Fixture, Handler, NOW

def main():
    server=ThreadingHTTPServer(("127.0.0.1",0),Handler)
    server.fixture=Fixture()
    thread=threading.Thread(target=server.serve_forever,kwargs={"poll_interval":.01},daemon=True)
    thread.start()
    try:
        origin=os.environ["PB_R03_OWNER_ORIGIN"]
        rpc="http://127.0.0.1:"+str(server.server_port)
        bindings={n:{"origin":origin,"path":"/private/"+n} for n in
                  ("420Wallet","420Identity","420Notifications")}
        creds={n:os.environ["PB_R03_"+n.removeprefix("420").upper()+"_READ"] for n in bindings}
        c=compose(server.fixture.config(rpc),private_bindings=bindings,private_credentials=creds,
                  verifier_version="420identity-pb-v1",proof_scheme="ed25519-minimum-disclosure-v1",
                  clock=lambda:NOW,allow_test_loopback=True)
        token=os.environ["PB_R03_TEST_TOKEN"]
        session=c.authenticate(token,now_epoch=NOW)
        assert session and session.subject_ref.startswith("pb:") and session.session_ref!=token
        assert c.authenticate("a"*64,now_epoch=NOW) is None
        req=AgeVerificationRequest(ProfileId("p"),"policy","0123456789abcdef",NOW-1)
        assert c.verify_adult_eligibility(req).decision==VerificationDecision.ELIGIBLE
        unknown=AgeVerificationRequest(ProfileId("other"),"policy","0123456789abcdef",NOW-1)
        assert c.verify_adult_eligibility(unknown).decision==VerificationDecision.UNKNOWN
        selection=c.notifications_for(ProfileId("p")).selected_subscription("sub")
        assert selection and selection.subscription.operational_consent
        assert selection.destinations=={"in_app":"private:destination"}
        assert c.notifications_for(ProfileId("other")).selected_subscription("sub") is None
        print("PASS: actual TLS Wallet grant, signed Identity assertion, and Notifications owner selection through Python composition; canonical RPC remains fixture")
    finally:
        server.shutdown()
        server.server_close()
        thread.join()
if __name__=="__main__":
    main()
