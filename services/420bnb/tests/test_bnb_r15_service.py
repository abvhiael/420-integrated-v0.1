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
                    nonce="n",operation=operation,case_id="case")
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
