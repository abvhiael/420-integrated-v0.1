"""Isolated CI deployment rehearsal, not official testnet acceptance.

Starts the real production topology with registry-resolved images, separately
mounted DB credentials, real TLS, two API replicas and the public web image.
No official credentials, transactions or live activation are used.
"""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import time
from datetime import datetime, timedelta, timezone
from uuid import uuid4

import psycopg
from psycopg.conninfo import make_conninfo
import pytest
from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import rsa, ed25519
from cryptography.x509.oid import NameOID

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

import release_r17 as r
from test_bnb_r2_protocol_binding import release
from test_bnb_r17_release import approved_inputs
from test_bnb32_infrastructure import database

pytestmark = pytest.mark.skipif(os.getenv("BNB_R17_REHEARSAL") != "1",
                                reason="requires isolated R17 Docker rehearsal")


def command(*args, env=None, capture=False, check=True):
    return subprocess.run(args, env=env, check=check, text=True,
                          stdout=subprocess.PIPE if capture else None,
                          timeout=180)


def await_ready(env, compose, endpoint, *, attempts=60):
    for _ in range(attempts):
        result = subprocess.run(
            ["curl", "--noproxy", "*", "--fail", "--silent", "--max-time", "5",
             "--cacert", str(Path(env["BNB_TLS_DIRECTORY"])/"fullchain.pem"),
             "--resolve", "api.fixture.invalid:443:127.0.0.1",
             "--resolve", "web.fixture.invalid:443:127.0.0.1", endpoint],
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
        if result.returncode == 0:
            return result.stdout
        time.sleep(1)
    compose("ps")
    pytest.fail("R17 HTTPS readiness deadline exceeded")


def tls_material(directory):
    directory.mkdir(mode=0o755)
    key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    subject = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, "R17 isolated CI ingress")])
    now = datetime.now(timezone.utc)
    cert = (x509.CertificateBuilder().subject_name(subject).issuer_name(subject)
            .public_key(key.public_key()).serial_number(x509.random_serial_number())
            .not_valid_before(now-timedelta(minutes=1)).not_valid_after(now+timedelta(hours=4))
            .add_extension(x509.BasicConstraints(ca=True,path_length=0),critical=True)
            .add_extension(x509.SubjectAlternativeName([x509.DNSName("api.fixture.invalid"),
                x509.DNSName("web.fixture.invalid")]),critical=False)
            .sign(key,hashes.SHA256()))
    (directory/"fullchain.pem").write_bytes(cert.public_bytes(serialization.Encoding.PEM))
    (directory/"privatekey.pem").write_bytes(key.private_bytes(serialization.Encoding.PEM,
        serialization.PrivateFormat.PKCS8,serialization.NoEncryption()))
    private = directory/"privatekey.pem"
    private.chmod(0o600)
    command("sudo","chown","10001:10001",str(private))


def provision_mount(directory, db, purpose):
    dsn = directory / ("runtime.dsn" if purpose=="runtime" else "migrator.dsn")
    shutil.copyfile(db["sslrootcert"],directory/"database-ca.pem")
    values = dict(db,host="bnb-r17-db",port="5432",sslrootcert="/run/secrets/database-ca.pem",
                  sslmode="verify-full",channel_binding="require")
    values.pop("hostaddr",None)
    values.pop("options",None)
    dsn.write_text(make_conninfo(**values))
    dsn.chmod(0o600)
    command("sudo","chown","10001:10001",str(dsn))
    directory.chmod(0o755)


def test_production_topology_recovery(approved_inputs, release, database, tmp_path_factory):
    contract,root=approved_inputs
    _,protocol,publish,_,_,_=release
    admin,migrator,runtime=database
    head=os.environ["BNB_R17_HEAD"]
    contract["release_sha"]=head
    protocol["release_sha"]=head
    contract["images"]={n:os.environ["BNB_"+n.upper()+"_IMAGE"] for n in ("api","web","ingress")}
    publish(protocol)
    (root/"deployment.json").write_bytes(r.canonical(contract))
    manifest=r.build(contract,root)
    # Independent fixture approval: never retained as official authority.
    signing=ed25519.Ed25519PrivateKey.generate()
    pub=signing.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
    raw=r.canonical(manifest)
    r.verify(manifest,raw,signing.sign(raw),pub,r.sha256(pub))
    r.verify_images(manifest)
    base=tmp_path_factory.mktemp("r17-deploy")
    runtime_root=base/"runtime"
    migration_root=base/"migration"
    shutil.copytree(root,runtime_root)
    shutil.copytree(root,migration_root)
    provision_mount(runtime_root,runtime,"runtime")
    provision_mount(migration_root,migrator,"migration")
    tls=base/"tls"
    tls_material(tls)
    env=dict(os.environ,BNB_RUNTIME_BINDINGS_DIR=str(runtime_root),
             BNB_MIGRATION_BINDINGS_DIR=str(migration_root),
             BNB_INGRESS_CONFIG=str(ROOT/"Caddyfile.production"),BNB_TLS_DIRECTORY=str(tls),
             BNB_API_HOST="api.fixture.invalid",BNB_WEB_HOST="web.fixture.invalid")
    project="bnb-r17"
    pg=os.environ["BNB32_POSTGRES_CONTAINER"]
    def compose(*args,check=True,capture=False):
        return command("docker","compose","-p",project,"-f",str(ROOT/"compose.production.yml"),
                       *args,env=env,check=check,capture=capture)
    endpoint="https://api.fixture.invalid/health/ready"
    def ready():
        doc=json.loads(await_ready(env,compose,endpoint))
        assert doc["status"]=="ready"
        assert doc["schema_version"]==len(manifest["migrations"])
    def connect_db():
        for _ in range(45):
            try:
                with psycopg.connect(**runtime) as c:
                    from production import verify_database
                    verify_database(c)
                return
            except psycopg.OperationalError:
                time.sleep(1)
        pytest.fail("database restart recovery deadline exceeded")
    marker=uuid4()
    observations=[]
    try:
        compose("create","api-a","api-b","web","ingress")
        command("docker","network","connect","--alias","bnb-r17-db",project+"_backend",pg)
        compose("--profile","migration","run","--rm","--no-deps","migrate")
        compose("up","-d","--wait","--wait-timeout","120","api-a","api-b","web","ingress")
        ready()
        assert "420BnB" in await_ready(env,compose,"https://web.fixture.invalid/")
        activation=json.loads(await_ready(env,compose,"https://api.fixture.invalid/v1/bnb/activation"))
        assert not any(activation["capabilities"].values())
        observations.append("digest_pinned_two_replica_tls_deployment")
        # Durable fixture marker, committed using the actual least-privileged role.
        with psycopg.connect(**runtime) as c:
            c.execute("""INSERT INTO bnb_outbox(id,event_type,payload)
                         VALUES (%s,'bnb.ops.r17_rehearsal',%s::jsonb)""",
                      (marker,'{"fixture":true}'))
        for down,up in (("api-a","api-b"),("api-b","api-a")):
            compose("stop",down)
            ready()
            assert compose("ps","--status","running","-q",up,capture=True).stdout.strip()
            compose("up","-d","--wait","--wait-timeout","120",down)
            ready()
        observations.append("both_api_replica_failovers_and_restarts")
        command("docker","restart",pg)
        connect_db()
        ready()
        with psycopg.connect(**runtime) as c:
            assert c.execute("SELECT count(*) FROM bnb_outbox WHERE id=%s",(marker,)).fetchone()==(1,)
        observations.append("postgres_restart_persistent_committed_state")
        # A same-length forged migration ledger must prevent a replacement API
        # from starting. Restore the exact original ledger and redeploy the same
        # immutable release. This is a rollback safety fence, not a cross-release
        # rollback certification.
        compose("stop","api-a","api-b")
        with psycopg.connect(**admin) as c:
            original=c.execute("SELECT sha256 FROM bnb_schema_migration WHERE version=33").fetchone()[0]
            c.execute("UPDATE bnb_schema_migration SET sha256=%s WHERE version=33",("0"*64,))
        try:
            rejected=compose("run","--rm","--no-deps","api-a","python","production.py","validate",
                             check=False,capture=True)
            assert rejected.returncode!=0
        finally:
            with psycopg.connect(**admin) as c:
                c.execute("UPDATE bnb_schema_migration SET sha256=%s WHERE version=33",(original,))
        compose("up","-d","--wait","--wait-timeout","120","api-a","api-b")
        ready()
        observations.append("tampered_ledger_startup_rejected_and_exact_release_recovered")
        with psycopg.connect(**runtime) as c:
            assert c.execute("SELECT count(*) FROM bnb_outbox WHERE id=%s",(marker,)).fetchone()==(1,)
        evidence=Path(os.environ["BNB_R17_EVIDENCE"])
        evidence.mkdir(parents=True,exist_ok=True)
        (evidence/"rehearsal.json").write_bytes(r.canonical({
            "source_sha":head,"scope":"isolated_ci_only","release_manifest_sha256":hashlib.sha256(raw).hexdigest(),
            "images":manifest["images"],"migration_count":len(manifest["migrations"]),
            "observations":observations,"official_testnet_accepted":False,
            "cross_release_rollback_accepted":False}))
        (evidence/"fixture-release.json").write_bytes(raw)
    finally:
        command("docker","network","disconnect",project+"_backend",pg,check=False)
        compose("down","--volumes","--remove-orphans",check=False)
        with psycopg.connect(**runtime) as c:
            c.execute("DELETE FROM bnb_outbox WHERE id=%s",(marker,))
