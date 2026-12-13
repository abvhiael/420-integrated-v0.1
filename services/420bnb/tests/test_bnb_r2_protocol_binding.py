"""BNB-R2: actual signed provider assertions against independently signed fixtures.

Fixtures prove local verification only; no testnet deployment is asserted.
"""
import copy
import hashlib
import json
import sys
import time
from pathlib import Path

import jwt
import pytest
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import ed25519, rsa
from fastapi import HTTPException

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import authority
import identity
import production
import protocol_binding as binding
import issuer_keyset as keyset


@pytest.fixture
def release(tmp_path, monkeypatch):
    signer = ed25519.Ed25519PrivateKey.generate()
    provider = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    public = provider.public_key().public_bytes(
        serialization.Encoding.PEM, serialization.PublicFormat.SubjectPublicKeyInfo)
    issuer = {"issuer": "https://fixture.invalid", "audience": "bnb-r2-local",
              "public_key_sha256": hashlib.sha256(public).hexdigest()}
    contract = {"release_sha": "a"*40, "protocol_release": {"schema": "420.bnb.protocol-release.v1"},
                "issuers": {p: dict(issuer) for p in production.PREFIXES}}
    manifest = {"schema": "420.bnb.protocol-release.v1", "release_sha": contract["release_sha"],
                "network": {"kind": "testnet", "chain_id": 420, "genesis_hash": "b"*64},
                "checkpoint": {"height": 42, "hash": "c"*64, "finality": "finalized"},
                "contracts": {
                    "ProtocolRegistry": {"address": "0x"+"1"*40, "runtime_hash": "d"*64, "abi_version": "1.0.0"},
                    "PayRegistry": {"address": "0x"+"2"*40, "runtime_hash": "e"*64, "abi_version": "3.0.0"}},
                "authorities": {p: {**issuer, "service_id": p, "contracts":
                    ["ProtocolRegistry", "PayRegistry"] if p == "BNB_PAY" else ["ProtocolRegistry"]}
                    for p in production.PREFIXES},
                "assets": ["native:$420"]}
    root_key = ed25519.Ed25519PrivateKey.generate()
    root_public = root_key.public_key().public_bytes(serialization.Encoding.Raw, serialization.PublicFormat.Raw)
    contract['issuer_keyset'] = {'schema':'420.bnb.issuer-keyset.v1','trust_sha256':hashlib.sha256(root_public).hexdigest()}
    def publish(m):
        raw = json.dumps(m).encode()
        (tmp_path / binding.FILES[0]).write_bytes(raw)
        (tmp_path / binding.FILES[1]).write_bytes(signer.sign(raw))
        (tmp_path / binding.FILES[2]).write_bytes(signer.public_key().public_bytes(
            serialization.Encoding.Raw, serialization.PublicFormat.Raw))
        now = int(time.time())
        inventory = {'schema':'420.bnb.issuer-keyset.v1','revision':1,'release_sha':contract['release_sha'],
                     'protocol_release_hash':binding.digest(m),'network':m['network'],'issued_at':now-60,'expires_at':now+3600,
                     'issuers':{p:{'issuer':issuer['issuer'],'audience':issuer['audience'],'keys':[{'kid':'r2-fixture','pem':public.decode(),
                         'not_before':now-120,'sign_until':now+3600,'retire_at':now+3600,'revoked':False,'purposes':['identity','pay-intent']}]}
                         for p in production.PREFIXES}}
        (tmp_path / keyset.FILES[0]).write_text(json.dumps({'manifest':inventory,'signature':root_key.sign(keyset.canonical(inventory)).hex()}))
        (tmp_path / keyset.FILES[1]).write_bytes(root_public)
        (tmp_path / keyset.FILES[2]).write_text(json.dumps({'revision':1,'digest':binding.digest(inventory)}))
    publish(manifest)
    path = tmp_path / "deployment.json"
    path.write_text(json.dumps(contract))
    monkeypatch.setattr(binding, "Path", lambda _: tmp_path)
    monkeypatch.setattr(keyset, "Path", lambda _: tmp_path)
    monkeypatch.setenv("BNB_ENV", "production")
    monkeypatch.setenv("BNB_BUILD_SHA", contract["release_sha"])
    monkeypatch.setenv("BNB_DEPLOYMENT_FILE", str(path))
    for prefix in production.PREFIXES:
        monkeypatch.setenv(prefix+"_ISSUER", issuer["issuer"])
        monkeypatch.setenv(prefix+"_AUDIENCE", issuer["audience"])
        monkeypatch.setenv(prefix+"_PUBLIC_KEY_PEM", public.decode())
    def claims(prefix="BNB_PAY"):
        now = int(time.time())
        return {"iss": issuer["issuer"], "aud": issuer["audience"], "sub": "local-subject",
                "iat": now, "nbf": now, "exp": now+120, "jti": "local-proof-123",
                "purpose": "pay-intent", "protocol_release_hash": binding.digest(manifest),
                "chain_id": 420, "genesis_hash": "b"*64, "protocol_checkpoint": copy.deepcopy(manifest["checkpoint"]),
                "service_id": prefix, "protocol_contracts": {k:copy.deepcopy(manifest["contracts"][k])
                    for k in manifest["authorities"][prefix]["contracts"]},
                **({"asset":"native:$420"} if prefix == "BNB_PAY" else {})}
    def sign(c):
        return jwt.encode(c, provider, algorithm="RS256", headers={"kid":"r2-fixture"})
    return contract, manifest, publish, claims, sign, tmp_path


def test_valid_signed_authority_and_identity(release):
    contract, manifest, _, claims, sign, root = release
    assert binding.load_release(contract, root) == manifest
    for prefix in production.PREFIXES:
        c = claims(prefix)
        assert authority.verify_authority(sign(c), prefix, "pay-intent") == c
    assert identity.verify_external_token(sign(claims("BNB_IDENTITY")))["subject"] == "local-subject"


@pytest.mark.parametrize("field,bad", [
    ("chain_id", 421), ("chain_id", True), ("chain_id", "420"),
    ("genesis_hash", "f"*64), ("protocol_release_hash", "0"*64),
    ("service_id", "BNB_IDENTITY"), ("asset", "native:unapproved"),
    ("protocol_checkpoint", {"height":42,"hash":"f"*64,"finality":"finalized"}),
    ("protocol_checkpoint", {"height":42,"hash":"c"*64,"finality":"safe"}),
    ("protocol_contracts", {}),
])
def test_valid_signature_wrong_deployment(release, field, bad):
    _, _, _, claims, sign, _ = release
    c = claims()
    c[field] = bad
    with pytest.raises(HTTPException) as error:
        authority.verify_authority(sign(c), "BNB_PAY", "pay-intent")
    assert error.value.status_code == 403
    assert error.value.detail == "PROTOCOL_BINDING_INVALID"


@pytest.mark.parametrize("field,bad", [
    ("address","0x"+"3"*40), ("runtime_hash","f"*64), ("abi_version","2.0.0"),
])
def test_valid_signature_wrong_contract(release, field, bad):
    _, _, _, claims, sign, _ = release
    c = claims()
    c["protocol_contracts"]["PayRegistry"][field] = bad
    with pytest.raises(HTTPException, match="PROTOCOL_BINDING_INVALID"):
        authority.verify_authority(sign(c), "BNB_PAY", "pay-intent")


@pytest.mark.parametrize("field", ["protocol_release_hash","chain_id","genesis_hash",
    "protocol_checkpoint","service_id","protocol_contracts"])
def test_missing_binding_rejected_on_both_paths(release, field):
    _, _, _, claims, sign, _ = release
    for prefix in ("BNB_PAY","BNB_IDENTITY"):
        c = claims(prefix)
        del c[field]
        with pytest.raises(HTTPException, match="PROTOCOL_BINDING_INVALID"):
            if prefix == "BNB_IDENTITY":
                identity.verify_external_token(sign(c))
            else:
                authority.verify_authority(sign(c), prefix, "pay-intent")


@pytest.mark.parametrize("damage", ["signature","missing","duplicate","wrong_release","issuer",
    "empty_contracts","duplicate_address","unknown_contract","unsafe_checkpoint"])
def test_manifest_rejected_even_with_valid_provider_signature(release, damage):
    _, manifest, publish, claims, sign, root = release
    c = claims()
    m = copy.deepcopy(manifest)
    if damage == "signature":
        (root / binding.FILES[1]).write_bytes(b"0"*64)
    elif damage == "missing":
        (root / binding.FILES[0]).unlink()
    elif damage == "duplicate":
        # Duplicate keys are rejected by the parser even before signature acceptance.
        raw = (root / binding.FILES[0]).read_text()
        (root / binding.FILES[0]).write_text(raw.replace('"schema":', '"schema":"other","schema":', 1))
    else:
        if damage == "wrong_release": m["release_sha"] = "f"*40
        if damage == "issuer": m["authorities"]["BNB_PAY"]["issuer"] = "https://wrong.invalid"
        if damage == "empty_contracts": m["authorities"]["BNB_PAY"]["contracts"] = []
        if damage == "duplicate_address": m["contracts"]["PayRegistry"]["address"] = m["contracts"]["ProtocolRegistry"]["address"]
        if damage == "unknown_contract": m["authorities"]["BNB_PAY"]["contracts"] = ["Unknown"]
        if damage == "unsafe_checkpoint": m["checkpoint"]["finality"] = "safe"
        publish(m)
        c["protocol_release_hash"] = binding.digest(m)
    with pytest.raises(HTTPException, match="PROTOCOL_BINDING_INVALID|ISSUER_KEY_REJECTED"):
        authority.verify_authority(sign(c), "BNB_PAY", "pay-intent")


def test_manifest_rotation_invalidates_old_claims(release):
    _, manifest, publish, claims, sign, _ = release
    old = sign(claims())
    manifest["checkpoint"]["height"] += 1
    manifest["checkpoint"]["hash"] = "f"*64
    publish(manifest)
    with pytest.raises(HTTPException, match="PROTOCOL_BINDING_INVALID"):
        authority.verify_authority(old, "BNB_PAY", "pay-intent")
    assert authority.verify_authority(sign(claims()), "BNB_PAY", "pay-intent")["chain_id"] == 420
