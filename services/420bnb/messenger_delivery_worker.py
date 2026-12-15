"""Deliver finalized Messenger journal notices via approved signed service gateways.

No end-user bearer, message body, booking reference or address is persisted in
this worker. Service-specific credentials must be provisioned independently.
The receiving service is responsible for ownership, consent and verified routing.
"""
import hashlib
import re
import time
from fastapi import HTTPException
from communication_transport import exchange, encode
from messenger_journal import Conflict


def deliver_one(journal, credential, *, now=None, send=exchange):
    clock = time.time if now is None else lambda: now
    claim = journal.claim_notice(int(clock()))
    if claim is None:
        return False
    outcome = None
    try:
        channel = claim["channel"]
        if channel not in ("notifications", "mail"):
            raise Conflict("unknown channel")
        proof = credential(channel)
        event = claim["event_id"]
        result = send(channel, "notify", {"recipient": claim["recipient"]},
                      {"event_id": event, "kind": claim["kind"]}, proof)
        # A queued receipt is not delivery. The same idempotency key is used
        # on each poll/retry; only an exact signed terminal outcome settles it.
        if (type(result) is dict and set(result) == {"event_id", "recipient", "status", "delivery_id"}
                and result["event_id"] == event and result["recipient"] == claim["recipient"]
                and result["status"] in ("delivered", "suppressed", "permanent_failure")
                and isinstance(result["delivery_id"], str)
                and re.fullmatch(r"[A-Za-z0-9_.:-]{8,256}", result["delivery_id"])):
            outcome = {"status": result["status"], "receipt": hashlib.sha256(encode(result)).hexdigest()}
    except (HTTPException, Conflict, OSError, ValueError):
        pass
    journal.finish_notice(claim, int(clock()), lambda row: outcome)
    return True


def import_outbox(journal, connection):
    """Read only reviewed reservation events. Never consume another worker's cursor."""
    from messenger_journal import digest
    with connection.cursor(name="bnb_private_notices") as cursor:
        cursor.execute("""SELECT b.id,b.event_type,r.guest_subject,q.host_subject
            FROM bnb_outbox b JOIN bnb_reservation r ON b.payload->>'reservation_id'=r.id::text
            JOIN bnb_booking_request q ON q.id=r.booking_request_id
            JOIN bnb_property p ON p.id=r.property_id AND q.host_subject=p.host_subject
            WHERE b.event_type IN ('bnb.pay.failure_requires_reconciliation','bnb.pay.recovery_required',
                'bnb.pay.finalized','bnb.pay.case_reconciled','bnb.booking.replacement_requested')
            AND b.created_at>=current_timestamp-interval '90 days'""")
        while batch := cursor.fetchmany(200):
            with journal.tx() as db:
                for event, name, guest, host in batch:
                    kind = "booking_updated" if name=="bnb.pay.finalized" else "recovery_updated"
                    for subject in (guest,host):
                        eid = digest(["bnb-private/v1",str(event),subject])
                        db.execute("INSERT OR IGNORE INTO notice_kind VALUES(?,?)",(eid,kind))
                        for channel in ("notifications","mail"):
                            db.execute("""INSERT OR IGNORE INTO notice(event_id,channel,recipient,next_attempt)
                                VALUES(?,?,?,?)""",(eid,channel,subject,int(time.time())))


def reconcile(journal,config):
    from messenger_chain import Chain
    from messenger_journal import digest
    with journal.tx() as db:
        rows=db.execute("""SELECT context,actor,peer,client_id,sequence FROM envelope
            WHERE canonical_id IS NULL AND deleted IS NULL ORDER BY created LIMIT 100""").fetchall()
    if not rows:
        return
    chain=Chain(config)
    for row in rows:
        try:
            accounts = chain.resolve_participants((row["actor"], row["peer"]))
            a,b=(accounts[row[k]] for k in ("actor","peer"))
            cid,=chain.read("conversations","canonicalId(address,address,bytes32)",a,b,
                             "0x"+digest(["420BnB/v1",row["context"]]))
            if chain.read("envelopes","lastSequence(bytes32,address)",cid,a)[0]>=row["sequence"]:
                journal.finalize(row["context"],row["actor"],row["client_id"],
                                 lambda record:chain.commitment(cid,a,record))
        except (ValueError,KeyError,OSError):
            print("messenger_reconciliation_pending",flush=True)


def main():
    import os
    import psycopg, json
    from communication_binding import binding, unique
    from pathlib import Path
    from messenger_service import initialize, verify_chain_binding
    from messenger_journal import Journal
    journal = Journal(os.environ["MESSENGER_DB"])
    initialize(journal)
    def credential(channel):
        return Path("/run/secrets/bnb-"+channel+"-credential").read_text().strip()
    def dispatch(channel,operation,scope,payload,proof):
        with journal.tx() as db:
            row=db.execute("SELECT notifications,mail FROM preference WHERE subject=?",(scope["recipient"],)).fetchone()
        if not row or not row[channel]:
            raise Conflict("consent absent")
        return exchange(channel,operation,scope,payload,proof)
    sync_at = 0
    while True:
        if time.monotonic()>=sync_at:
            sync_at=time.monotonic()+60
            journal.purge(int(time.time())-90*86400)
            with journal.tx() as db:
                db.execute("""UPDATE notice SET state='consent_absent' WHERE state='pending' AND lease_until<=?
                    AND NOT EXISTS (SELECT 1 FROM preference p WHERE p.subject=notice.recipient
                    AND CASE notice.channel WHEN 'mail' THEN p.mail ELSE p.notifications END=1)""",(int(time.time()),))
            try:
                cfg=json.loads(Path("/run/secrets/messenger.json").read_bytes(),object_pairs_hook=unique)
                verify_chain_binding(cfg,binding("messenger"))
                reconcile(journal,cfg)
            except (HTTPException,ValueError,KeyError,OSError):
                print("messenger_chain_unavailable",flush=True)
            try:
                with psycopg.connect(os.environ["BNB_NOTICE_READONLY_DSN"],connect_timeout=5) as conn:
                    conn.read_only=True
                    import_outbox(journal,conn)
            except psycopg.Error:
                print("bnb_outbox_unavailable",flush=True)
        if not deliver_one(journal,credential,send=dispatch):
            time.sleep(2)


if __name__=="__main__":
    main()
