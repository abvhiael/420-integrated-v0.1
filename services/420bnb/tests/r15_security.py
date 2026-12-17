"""Focused integrated R15.8 acceptance; disposable six-service environment only."""
import base64
import json
import os
import secrets
import subprocess
import time
from pathlib import Path
from urllib.request import Request
from urllib.error import HTTPError

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

from communication_transport import encode
from communication_recovery import reconcile_journal
from messenger_backup import snapshot
from messenger_journal import Journal, Conflict, RETENTION_SECONDS
from messenger_delivery_worker import guarded_dispatch


def exercise(guest, host, conversation, click, path, origin, rid, tokens, stop, process, subjects, suite):
    assert os.environ["R15_DISPOSABLE_DATABASE"] == "yes"
    g, h = subjects["guest"], subjects["host"]
    journal = Journal(path)
    # Exercise keyboard reachability and accessible labels on both real pages.
    for page in (guest, host):
        panel = conversation(page)
        for width in (375, 768, 1280):
            page.set_viewport_size({"width": width, "height": 780})
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            for label in ("Encrypted message", "Message ID to report or delete", "Report reason"):
                field = panel.get_by_label(label, exact=True)
                assert field.is_visible() and field.is_enabled()
            for label in ("Block participant", "Unblock participant", "Report message", "Delete message"):
                button = panel.get_by_role("button", name=label, exact=True)
                assert button.is_visible() and button.is_enabled()
                button.focus()
                assert button.evaluate("e => document.activeElement === e")
                page.keyboard.press("Tab")
                assert page.evaluate("document.activeElement !== document.body")
            assert panel.locator("[data-messenger-status]").get_attribute("role") == "status"
    print("R15.8 PASS: authenticated responsive widths, accessible labels, status and keyboard navigation")

    canaries = []
    def message():
        value = "r15-private-" + secrets.token_hex(24)
        canaries.append(value)
        conversation(guest).get_by_label("Encrypted message", exact=True).fill(value)
        click(guest, "Send encrypted message / retry")
        click(host, "Refresh encrypted inbox")
        assert value in conversation(host).inner_text()
        with journal.tx() as db:
            row = db.execute("SELECT client_id,canonical_id FROM envelope WHERE context=? AND actor=? ORDER BY sequence DESC LIMIT 1", (rid,g)).fetchone()
        return value, row[0], row[1]

    value, mid, event = message()
    before = Path(path).with_name("r158-before.sqlite")
    snapshot(path, before)
    # Actual Wallet block must prevent both sending and background delivery.
    click(host, "Block participant")
    conversation(guest).get_by_label("Encrypted message", exact=True).fill("blocked probe")
    click(guest, "Send encrypted message / retry", success=False)
    def forbidden(*args):
        raise AssertionError("private dispatch reached gateway")
    def denied(j, eid):
        for channel in ("mail", "notifications"):
            try:
                guarded_dispatch(j, forbidden)(channel,"notify",{"recipient":h},{"event_id":eid,"kind":"message_available"},"c"*32)
            except Conflict:
                continue
            except ValueError:
                continue
            raise AssertionError("unauthorized delivery")
    denied(journal,event)
    click(host, "Unblock participant")
    click(host, "Refresh encrypted inbox")
    assert value in conversation(host).inner_text()
    conversation(host).get_by_label("Message ID to report or delete", exact=True).fill(mid)
    conversation(host).get_by_label("Report reason", exact=True).select_option("spam")
    click(host, "Report message")
    with journal.tx() as db:
        case = db.execute("SELECT id FROM abuse WHERE canonical_id=? AND reporter=?", (event,h)).fetchone()[0]
    key = Ed25519PrivateKey.generate()
    config = Path("/run/secrets/messenger-moderators.json")
    assert not config.exists()
    config.write_text(json.dumps({"r158":base64.b64encode(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)).decode()}))
    config.chmod(0o600)
    def moderation(operation, case_id, signer=key, expected=200, body=None):
        claims = dict(schema="420Messenger/moderation/v1",moderator="r158",expires=int(time.time())+30,nonce=secrets.token_hex(24),operation=operation,case_id=case_id)
        body = body or dict(claims=claims,signature=base64.b64encode(signer.sign(encode(claims))).decode())
        req = Request(process.origin+"/v1/private/moderation",data=encode(body),headers={"Content-Type":"application/json"})
        try:
            with process.opener().open(req,timeout=10) as response:
                assert response.status == expected
                result = json.load(response)
        except HTTPError as exc:
            assert exc.code == expected
            result = json.load(exc)
        assert not any(v in json.dumps(result) for v in canaries)
        return result, body
    try:
        moderation("upheld",case,Ed25519PrivateKey.generate(),403)
        result,_ = moderation("list",case)
        assert any(row["id"]==case and set(row)=={"id","canonical_id","reason","created","state"} for row in result["cases"])
        result, signed = moderation("upheld",case)
        assert result=={"state":"upheld"}
        moderation("upheld",case,expected=403,body=signed)
    finally:
        config.unlink()
    click(host,"Refresh encrypted inbox")
    assert value not in conversation(host).inner_text()
    denied(journal,event)
    with journal.tx() as db:
        assert tuple(db.execute("SELECT payload,deleted IS NOT NULL FROM envelope WHERE canonical_id=?", (event,)).fetchone()) == (None,1)
        assert {row[0] for row in db.execute("SELECT state FROM notice WHERE event_id=?", (event,))} == {"cancelled"}
    # Snapshot preceded moderation. Reconcile before restarting the real service.
    authority = Path(path).with_name("r158-authority.sqlite")
    process.halt()
    pin = snapshot(path,authority)
    reconcile_journal(before,authority,pin)
    process.start(before)
    journal = Journal(before)
    click(host,"Refresh encrypted inbox")
    assert value not in conversation(host).inner_text()
    denied(journal,event)
    print("R15.8 PASS: Wallet block, signed moderation, replay rejection and post-snapshot tombstone recovery")

    value2, mid2, event2 = message()
    with journal.tx() as db:
        # Age only the disposable fixture row; keep the production retention policy.
        db.execute("UPDATE envelope SET created=? WHERE canonical_id=?", (int(time.time())-RETENTION_SECONDS-1,event2))
    assert journal.purge(int(time.time())-RETENTION_SECONDS) >= 1
    click(host,"Refresh encrypted inbox")
    assert value2 not in conversation(host).inner_text()
    denied(journal,event2)
    value3, mid3, event3 = message()
    revoked = Path(path).with_name("r158-revoked.sqlite")
    process.halt()
    snapshot(before,revoked)
    suite.request("/v1/sso/revoke",body={"token":suite.users["host"]["access"]},backend=True)
    subprocess.run([suite.mail,"-test.run=^TestR15IdentityOperator$"],timeout=30,check=True,
                   env=dict(os.environ,R15_OPERATOR="suspend",R15_TARGET=h))
    process.start(revoked)
    journal = Journal(revoked)
    assert not suite.active("host") and suite.active("guest")
    url = origin+"/v1/bnb/booking-requests/"+rid+"/messenger/authorization"
    assert host.request.get(url,headers={"authorization":"Bearer "+tokens["host"]}).status == 401
    click(guest,"List registered devices",success=False)
    denied(journal,event3)
    for file in (Path(path),before,authority,revoked):
        raw = file.read_bytes()
        assert not any(v.encode() in raw for v in canaries)
    # Public unauthenticated projection and private unauthorized response must
    # never disclose the known plaintext or private conversation identifier.
    for route in ("/v1/bnb/listings", "/v1/bnb/search", "/v1/bnb/booking-requests/"+rid+"/messenger/authorization"):
        response = guest.request.get(origin+route)
        assert response.status in ((401,403,404) if route.endswith("/authorization") else (200,))
        assert not any(v in response.text() for v in canaries)
        assert rid not in response.text()
    print("R15.8 PASS: retention, post-snapshot current Identity revocation, private delivery denial and storage/public response canaries")
