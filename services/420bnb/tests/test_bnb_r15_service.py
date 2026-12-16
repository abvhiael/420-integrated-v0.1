import base64
import sqlite3
import time
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from cryptography.exceptions import InvalidSignature
import pytest
from messenger_service import Journal, initialize, moderate, encode
from messenger_chain import word


def test_moderation_scope_replay_and_redaction(tmp_path):
    journal = Journal(tmp_path/"journal.db")
    initialize(journal)
    with journal.tx() as db:
        db.execute("INSERT INTO abuse VALUES('case','private-reporter','canonical','spam',1,'open')")
    signing = Ed25519PrivateKey.generate()
    keys = {"operator":base64.b64encode(signing.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)).decode()}
    def request(operation):
        claims=dict(schema="420Messenger/moderation/v1",moderator="operator",expires=int(time.time())+30,
                    nonce="nonce-fixture-"+operation,operation=operation,case_id="case")
        return dict(claims=claims,signature=base64.b64encode(signing.sign(encode(claims))).decode())
    listing = request("list")
    with pytest.raises(KeyError):
        moderate(journal,{},listing)
    tampered = request("list")
    tampered["claims"]["operation"]="upheld"
    with pytest.raises(InvalidSignature):
        moderate(journal,keys,tampered)
    cases=moderate(journal,keys,listing)["cases"]
    assert len(cases)==1 and "private-reporter" not in str(cases)
    with pytest.raises(sqlite3.IntegrityError):
        moderate(journal,keys,listing)
    assert moderate(journal,keys,request("dismissed"))=={"state":"dismissed"}
    with pytest.raises(ValueError):
        moderate(journal,keys,request("upheld"))


def test_abi_word():
    assert word(1)=="0"*63+"1"
    for invalid in (True,-1,2**256,"0x1234"):
        with pytest.raises(ValueError):
            word(invalid)


def test_backup_restore_and_expiry(tmp_path):
    import hashlib
    from messenger_backup import snapshot
    from test_bnb_r15_messenger_journal import envelope
    source=tmp_path/"journal.db"
    destination=tmp_path/"backup.db"
    journal=Journal(source)
    journal.stage("ctx","guest","host",envelope(),0)
    assert snapshot(source,destination)==hashlib.sha256(destination.read_bytes()).hexdigest()
    with pytest.raises(FileExistsError):
        snapshot(source,destination)
    restored=Journal(destination)
    assert restored.stage("ctx","guest","host",envelope(),0)["sequence"]==1
    now=int(time.time())+91*86400
    assert restored.purge(now-90*86400,now)==1
    with restored.tx() as db:
        assert db.execute("SELECT payload FROM envelope").fetchone()[0] is None


def test_chain_binding_rejects_network_substitution():
    from copy import deepcopy
    from messenger_service import verify_chain_binding
    approved = dict(factory=dict(address="0x"+"1"*40,sha256="e"*64,height=1,entry_point="0x"+"2"*40),manifest_sha256="a"*64, chain_id=420,
                    genesis_hash="b"*64, checkpoint=dict(height=12, hash="c"*64))
    verify_chain_binding(deepcopy(approved), approved)
    for field, value in (("manifest_sha256", "d"*64), ("chain_id", 421),
                         ("genesis_hash", "d"*64), ("checkpoint", dict(height=13, hash="c"*64)),
                         ("checkpoint", dict(height=12, hash="d"*64)),
                         ("factory", {}), ("executors", {}), ("account_code_sha256", {}), ("accounts", {}), ("require_smart_accounts", False)):
        candidate = deepcopy(approved)
        candidate[field] = value
        with pytest.raises(ValueError):
            verify_chain_binding(candidate, approved)
