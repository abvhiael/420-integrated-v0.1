"""R17 exact-source release and independent approval negative-path tests."""
import copy
import hashlib
import json
from pathlib import Path
import sys

import psycopg
import pytest
from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import release_r17 as r
import production as p
from test_bnb_r2_protocol_binding import release
from test_bnb32_infrastructure import database


@pytest.fixture
def approved_inputs(release):
    contract, _, _, _, _, root = release
    # Explicitly synthetic independent signing fixtures, never official approval.
    contract.update(schema="420.bnb.production.v1",
        images={n: f"example/{n}@sha256:"+"a"*64 for n in ("api","web","ingress")},
        origins={"api":"https://api.fixture.invalid","web":"https://web.fixture.invalid",
                 "travel":"https://travel.fixture.invalid"},
        booking_enabled=False, financial_execution=False, travel={"bnb_booking":False},
        activation=None, environment_contract={"schema":"420.bnb.environment.v1",
        "services":{"runtime":"bnb-api","worker":"bnb-worker","migration":"bnb-migrator"},
        "secret_root":"/run/secrets"})
    pem = __import__("os").environ["BNB_IDENTITY_PUBLIC_KEY_PEM"].encode()
    for name,item in contract["issuers"].items():
        filename = name.lower()+".pem"
        (root/filename).write_bytes(pem)
        item.update(public_key_file="/run/secrets/"+filename,
                    approval_reference="CI-FIXTURE-NOT-OFFICIAL")
    return contract, root


def test_signed_exact_release_and_tamper(approved_inputs):
    contract, root = approved_inputs
    manifest = r.build(contract, root)
    assert len(manifest["migrations"]) == 34
    assert manifest["migrations"][-1]["version"] == 34
    assert manifest["activation"] == {"booking_enabled":False,
        "travel_bnb_booking":False,"financial_execution":False}
    key = Ed25519PrivateKey.generate()
    pub = key.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
    raw = r.canonical(manifest)
    sig = key.sign(raw)
    assert r.verify(manifest,raw,sig,pub,r.sha256(pub)) == manifest
    with pytest.raises(InvalidSignature):
        r.verify(manifest,raw+b" ",sig,pub,r.sha256(pub))
    with pytest.raises(ValueError,match="APPROVAL_ROOT_MISMATCH"):
        r.verify(manifest,raw,sig,pub,"0"*64)
    changed = copy.deepcopy(manifest)
    changed["images"]["api"] = "example/api@sha256:"+"b"*64
    with pytest.raises(ValueError,match="RELEASE_MANIFEST_MISMATCH"):
        r.verify(changed,raw,sig,pub,r.sha256(pub))


@pytest.mark.parametrize("field,value",[
    ("release_sha","REPLACE_WITH_EXACT_QUALIFIED_RELEASE_SHA"),
    ("booking_enabled",True),
    ("images",{"api":"example/api:latest"}),
    ("activation",{"schema":"420.bnb.activation.v1"}),
])
def test_release_rejects_unapproved_inputs(approved_inputs,field,value):
    contract,root = approved_inputs
    contract[field]=value
    with pytest.raises(ValueError):
        r.build(contract,root)


def test_release_rejects_key_substitution(approved_inputs):
    contract,root = approved_inputs
    (root/"bnb_identity.pem").write_bytes(b"substituted")
    with pytest.raises(ValueError,match="PUBLIC_KEY_DIGEST_MISMATCH"):
        r.build(contract,root)


def test_equal_length_ledger_tamper_and_restart(database):
    admin,_,runtime = database
    with psycopg.connect(**admin) as c:
        original=c.execute("SELECT sha256 FROM bnb_schema_migration WHERE version=34").fetchone()[0]
        c.execute("UPDATE bnb_schema_migration SET sha256=%s WHERE version=34",("0"*64,))
    try:
        with psycopg.connect(**runtime) as c:
            with pytest.raises(p.ConfigurationError,match="DATABASE_SCHEMA_VERSION_INVALID"):
                p.verify_database(c)
    finally:
        with psycopg.connect(**admin) as c:
            c.execute("UPDATE bnb_schema_migration SET sha256=%s WHERE version=34",(original,))
    with psycopg.connect(**runtime) as c:
        p.verify_database(c)


@pytest.mark.parametrize("table",["bnb_arbitration_receipt","bnb_refund_allocation",
                                  "bnb_discovery_resync","bnb_property_controller_revision"])
def test_immutable_journal_grant_drift(database,table):
    admin,_,runtime=database
    from psycopg import sql
    with psycopg.connect(**admin) as c:
        c.execute(sql.SQL("GRANT UPDATE ON TABLE {} TO bnb_runtime").format(sql.Identifier(table)))
    try:
        with psycopg.connect(**runtime) as c:
            with pytest.raises(p.ConfigurationError,match="DATABASE_IMMUTABLE_JOURNAL_PRIVILEGE_INVALID"):
                p.verify_database(c)
    finally:
        with psycopg.connect(**admin) as c:
            c.execute(sql.SQL("REVOKE UPDATE ON TABLE {} FROM bnb_runtime").format(sql.Identifier(table)))
