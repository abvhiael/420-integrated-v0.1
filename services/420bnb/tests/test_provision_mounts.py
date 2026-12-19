"""R17.2 local preparation tests; no fixture approval is an operational approval."""
from datetime import datetime, timedelta, timezone
from pathlib import Path
import json
import os
import subprocess
import sys

import pytest
from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ed25519, rsa
from cryptography.x509.oid import NameOID

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import provision_r17 as provision
import release_r17 as r
from test_bnb_r2_protocol_binding import release


@pytest.fixture
def inputs(release, monkeypatch):
    contract, protocol, publish, _, _, root = release
    source = Path(__file__).resolve().parents[1]
    sha = subprocess.check_output(["git", "-C", str(source), "rev-parse", "HEAD"], text=True).strip()
    contract.update(schema="420.bnb.production.v1", release_sha=sha,
        images={n:f"example/{n}@sha256:"+"a"*64 for n in ("api","web","ingress")},
        origins={n:f"https://{n}.bnb-fixture.example.org" for n in ("api","web","travel")},
        booking_enabled=False, financial_execution=False, travel={"bnb_booking":False},
        activation=None, environment_contract={"schema":"420.bnb.environment.v1",
            "services":{"runtime":"bnb-api","worker":"bnb-worker","migration":"bnb-migrator"},
            "secret_root":"/run/secrets"})
    protocol["release_sha"] = sha
    publish(protocol)
    pem = os.environ["BNB_IDENTITY_PUBLIC_KEY_PEM"].encode()
    for name, item in contract["issuers"].items():
        filename = name.lower()+".pem"
        (root/filename).write_bytes(pem)
        item.update(public_key_file="/run/secrets/"+filename, approval_reference="CI-FIXTURE-NOT-OFFICIAL")
    (root/"deployment.json").write_text(json.dumps(contract))
    expected = r.build(contract, root, source=source)
    signer = ed25519.Ed25519PrivateKey.generate()
    pub = signer.public_key().public_bytes(serialization.Encoding.Raw, serialization.PublicFormat.Raw)
    raw = r.canonical(expected)
    (root/"release.json").write_bytes(raw)
    (root/"release.sig").write_bytes(signer.sign(raw))
    (root/"release.pub").write_bytes(pub)
    credentials, tls = root/"credentials", root/"tls-input"
    credentials.mkdir()
    tls.mkdir()
    key = rsa.generate_private_key(public_exponent=65537,key_size=2048)
    name = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME,"R17.2 isolated test fixture")])
    now = datetime.now(timezone.utc)
    certificate = (x509.CertificateBuilder().subject_name(name).issuer_name(name)
        .public_key(key.public_key()).serial_number(x509.random_serial_number())
        .not_valid_before(now-timedelta(minutes=5)).not_valid_after(now+timedelta(hours=1))
        .add_extension(x509.SubjectAlternativeName([x509.DNSName(f"{n}.bnb-fixture.example.org")
            for n in ("api","web")]),critical=False)
        .add_extension(x509.BasicConstraints(ca=True,path_length=None),critical=True)
        .sign(key,hashes.SHA256())).public_bytes(serialization.Encoding.PEM)
    (credentials/"ca.pem").write_bytes(certificate)
    (tls/"fullchain.pem").write_bytes(certificate)
    (tls/"privatekey.pem").write_bytes(key.private_bytes(serialization.Encoding.PEM,
        serialization.PrivateFormat.PKCS8,serialization.NoEncryption()))
    (tls/"privatekey.pem").chmod(0o600)
    for filename, role in (("runtime.dsn","bnb_runtime"),("migrator.dsn","bnb_migrator")):
        p = credentials/filename
        p.write_text(f"host=db.fixture.invalid dbname=bnb user={role} password={role}-fixture sslmode=verify-full sslrootcert=/run/secrets/ca.pem")
        p.chmod(0o600)
    # Registry pull is covered by the retained R17 Compose rehearsal. This test
    # exercises actual signed-file preparation, not live registry publication.
    observed = []
    monkeypatch.setattr(r,"verify_images",lambda manifest: observed.append(manifest))
    args = dict(public_root=root,credential_root=credentials,tls_root=tls,
        output=root/"prepared",source=source,approval_root_sha256=r.sha256(pub))
    return args, expected, observed


def test_prepare_signed_mounts(inputs):
    args, expected, observed = inputs
    result = provision.prepare(**args)
    assert result == {"release_sha":expected["release_sha"],"prepared":True,
        "deployed":False,"official_testnet_accepted":False}
    assert observed == [expected]
    output = args["output"]
    assert (output/"runtime/runtime.dsn").stat().st_mode & 0o777 == 0o600
    assert (output/"migration/migrator.dsn").stat().st_mode & 0o777 == 0o600
    assert not (output/"runtime/migrator.dsn").exists()
    assert not (output/"migration/runtime.dsn").exists()
    assert not (output/"runtime/privatekey.pem").exists()
    assert not (output/"migration/privatekey.pem").exists()
    assert (output/"tls/privatekey.pem").stat().st_mode & 0o777 == 0o600
    env = (output/"compose.env").read_text()
    assert "BNB_API_HOST=api.bnb-fixture.example.org" in env
    assert "password=" not in env
    with pytest.raises(FileExistsError):
        provision.prepare(**args)
    assert (output/"runtime/runtime.dsn").exists()


@pytest.mark.parametrize("damage",["signature","root","issuer","dsn_mode","dsn_role",
    "shared_password","tls_key","tls_host","registry","public_symlink"])
def test_preparation_failure_is_closed(inputs, damage, monkeypatch):
    args, _, observed = inputs
    root, credentials, tls = (args[k] for k in ("public_root","credential_root","tls_root"))
    if damage == "signature":
        (root/"release.sig").write_bytes(b"0"*64)
    if damage == "root":
        args["approval_root_sha256"] = "0"*64
    if damage == "issuer":
        (root/"bnb_identity.pem").write_bytes(b"tamper")
    if damage == "dsn_mode":
        (credentials/"runtime.dsn").chmod(0o644)
    if damage == "dsn_role":
        p = credentials/"runtime.dsn"
        p.write_text(p.read_text().replace("user=bnb_runtime","user=bnb_migrator"))
    if damage == "shared_password":
        p = credentials/"migrator.dsn"
        p.write_text(p.read_text().replace("password=bnb_migrator-fixture","password=bnb_runtime-fixture"))
    if damage == "tls_key":
        key = rsa.generate_private_key(public_exponent=65537,key_size=2048)
        (tls/"privatekey.pem").write_bytes(key.private_bytes(serialization.Encoding.PEM,
            serialization.PrivateFormat.PKCS8,serialization.NoEncryption()))
    if damage == "tls_host":
        # Check the real hostname verifier independently of signing fixture.
        with pytest.raises(ValueError,match="TLS_HOST_MISMATCH"):
            provision.tls_check(tls,("unapproved.example.org",))
        return
    if damage == "registry":
        def reject(_):
            raise ValueError("REGISTRY_DIGEST_MISMATCH")
        monkeypatch.setattr(r,"verify_images",reject)
    if damage == "public_symlink":
        p = root/"bnb_identity.pem"
        p.rename(root/"other.pem")
        p.symlink_to(root/"other.pem")
    with pytest.raises(Exception):
        provision.prepare(**args)
    assert not args["output"].exists()
    assert not observed


def test_fixture_and_local_origin_rejected():
    for name in ("https://api.fixture.invalid","https://localhost","https://foo.test"):
        with pytest.raises(ValueError,match="PUBLIC_HOST_REQUIRED"):
            provision.host(name)
