import base64
import pytest
from messenger_journal import Journal, Conflict


def envelope():
    return dict(device="device-0001",recipient_device="device-0002",message_id="message-0001",
        ciphertext=base64.b64encode(b"x"*32).decode(),iv=base64.b64encode(b"i"*12).decode(),
        sender_revision=1,recipient_revision=1)


def commitment(row):
    return dict(canonical_id="0x"+"a"*64,checkpoint="0x"+"b"*64,digest=row["digest"],sequence=row["sequence"])


def test_restart_replay_and_finalized_visibility(tmp_path):
    p=tmp_path/"journal.db"
    e=envelope()
    j=Journal(p)
    staged=j.stage("booking","guest","host",e,0)
    assert staged["status"]=="pending"
    assert j.inbox("booking","host","device-0002",lambda *a:True)==[]
    j=Journal(p)
    assert j.stage("booking","guest","host",e,0)["digest"]==staged["digest"]
    with pytest.raises(Conflict):
        j.stage("booking","guest","host",{**e,"iv":base64.b64encode(b"z"*12).decode()},0)
    with pytest.raises(Conflict):
        j.finalize("booking","guest",e["message_id"],lambda row:{**commitment(row),"sequence":2})
    j.finalize("booking","guest",e["message_id"],commitment)
    j=Journal(p)
    assert j.inbox("booking","host","device-0002",lambda *a:True)[0]["ciphertext"]==e["ciphertext"]
    assert j.inbox("booking","stranger","device-0002",lambda *a:True)==[]
    with pytest.raises(Conflict):
        j.inbox("booking","host","device-0002",lambda *a:False)
    assert j.finalize("booking","guest",e["message_id"],lambda row:pytest.fail("replayed finalization"))["status"]=="accepted"


def test_notice_lease_restart_and_retry(tmp_path):
    import time
    p=tmp_path/"journal.db"
    j=Journal(p);e=envelope()
    j.stage("booking","guest","host",e,0)
    j.finalize("booking","guest",e["message_id"],commitment)
    now=int(time.time())
    claim=j.claim_notice(now)
    other=j.claim_notice(now)
    assert claim["channel"]!=other["channel"]
    assert j.claim_notice(now) is None
    j.finish_notice(other,now,lambda row:{"status":"suppressed","receipt":"c"*64})
    j=Journal(p)
    later=j.claim_notice(now+61)
    assert later["event_id"]==claim["event_id"]
    with pytest.raises(Conflict):
        j.finish_notice(claim,now+61,lambda row:None)
    j.finish_notice(later,now+61,lambda row:None)
    assert j.claim_notice(now+61) is None
    retry=j.claim_notice(now+100)
    j.finish_notice(retry,now+100,lambda row:{"status":"delivered","receipt":"d"*64})
    assert j.claim_notice(now+200) is None


def test_retention_and_plaintext_rejection(tmp_path):
    j=Journal(tmp_path/"journal.db")
    with pytest.raises(Conflict):
        j.stage("booking","guest","host",{**envelope(),"body":"private"},0)
    with pytest.raises(Conflict):
        j.purge(100,now=101)


def test_displaced_sequence_preserves_ciphertext_and_rejects_stale_recovery(tmp_path):
    path=tmp_path/"journal.db"
    item=envelope()
    key=("booking","guest",item["message_id"])
    j=Journal(path)
    old=j.stage("booking","guest","host",item,0)
    with pytest.raises(Conflict):
        j.rebase(*key,1,0)
    j.rebase(*key,1,2)
    j=Journal(path)
    retry=j.stage("booking","guest","host",item,2)
    assert retry["sequence"]==3 and retry["digest"]==old["digest"]
    with pytest.raises(Conflict):
        j.rebase(*key,1,3)
    j.finalize(*key,commitment)
    with pytest.raises(Conflict):
        j.rebase(*key,3,4)
    assert j.inbox("booking","host",item["recipient_device"],lambda *args:True)[0]["ciphertext"]==item["ciphertext"]
