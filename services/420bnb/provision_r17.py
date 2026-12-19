"""Prepare private, separated Compose mounts from independently supplied R17 inputs.

This is an operator-side tool, not an issuer, secret manager or deployment
approval service. It never generates issuer keys, deploys containers, or
enables booking. Run on the approved deployment host as container UID 10001.
"""
import argparse
import json
import os
import re
import shutil
import ssl
import subprocess
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlsplit

from cryptography import x509
from cryptography.x509.oid import ExtensionOID
from psycopg.conninfo import conninfo_to_dict

import release_r17 as release
from production import PREFIXES, read_mount

MOUNT = Path("/run/secrets")
SAFE_NAME = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.-]{0,127}")
SAFE_PATH = re.compile(r"/[A-Za-z0-9_./-]+")


def require(ok, code):
    if not ok:
        raise ValueError(code)


def directory(path):
    path = Path(path)
    require(path.is_absolute() and path.is_dir() and path.resolve() == path,
            "INPUT_DIRECTORY_INVALID")
    return path


def name_from_mount(value):
    path = Path(value)
    require(path.parent == MOUNT and SAFE_NAME.fullmatch(path.name),
            "MOUNT_NAME_INVALID")
    return path.name


def write(path, data, mode=0o644):
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, mode)
    with os.fdopen(fd, "wb") as stream:
        stream.write(data)
        os.fchmod(stream.fileno(), mode)


def host(value):
    # Public HTTPS routing names, not arbitrary URLs or fixture domains.
    name = urlsplit(value).hostname or ""
    require(re.fullmatch(r"[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?", name)
            and "." in name and not name.endswith((".invalid", ".test", ".example", ".localhost")),
            "PUBLIC_HOST_REQUIRED")
    return name


def dsn_input(root, filename, expected):
    raw = read_mount(str(root / filename), root, secret=True)
    values = conninfo_to_dict(raw.decode().strip())
    require(values.get("user") == expected and values.get("password")
            and values.get("host") and values.get("dbname")
            and values.get("sslmode") == "verify-full"
            and not any(k in values for k in ("hostaddr", "options", "service", "passfile",
                                             "sslkey", "sslpassword")),
            "DATABASE_BINDING_INVALID")
    ca = name_from_mount(values.get("sslrootcert", ""))
    cert = read_mount(str(root / ca), root)
    require(x509.load_pem_x509_certificates(cert), "DATABASE_CA_INVALID")
    return raw, values, ca, cert


def tls_check(path, hosts):
    certs = x509.load_pem_x509_certificates((path / "fullchain.pem").read_bytes())
    leaf = certs[0]
    now = datetime.now(timezone.utc)
    require(leaf.not_valid_before_utc <= now < leaf.not_valid_after_utc, "TLS_EXPIRED")
    names = leaf.extensions.get_extension_for_oid(
        ExtensionOID.SUBJECT_ALTERNATIVE_NAME).value.get_values_for_type(x509.DNSName)
    def matches(expected, pattern):
        pattern = pattern.lower()
        return expected == pattern or (pattern.startswith("*.")
                and expected.count(".") == pattern.count(".")
                and expected.split(".", 1)[1] == pattern[2:])
    require(all(any(matches(h, n) for n in names) for h in hosts), "TLS_HOST_MISMATCH")
    ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER).load_cert_chain(
        path / "fullchain.pem", path / "privatekey.pem")


def prepare(*, public_root, credential_root, tls_root, output, source, approval_root_sha256):
    """Validate and prepare mounts; on failure remove only this new private bundle."""
    public_root, credential_root, tls_root, source = map(directory,
        (public_root, credential_root, tls_root, source))
    output = Path(output)
    require(output.is_absolute() and SAFE_PATH.fullmatch(str(output))
            and output.parent.resolve() == output.parent, "OUTPUT_PATH_INVALID")
    require(all(SAFE_PATH.fullmatch(str(p)) for p in (source, output)), "PATH_INVALID")
    require(output not in (public_root, credential_root, tls_root, source), "OUTPUT_OVERLAP")
    output.mkdir(mode=0o700, exist_ok=False)
    try:
        runtime, migration, tls = (output / n for n in ("runtime", "migration", "tls"))
        for p in (runtime, migration, tls):
            p.mkdir(mode=0o700)
        raw = read_mount(str(public_root / "deployment.json"), public_root)
        contract = json.loads(raw, object_pairs_hook=release.unique)
        require(set(contract["issuers"]) == set(PREFIXES), "ISSUER_INVENTORY_INVALID")
        key_names = [name_from_mount(contract["issuers"][p]["public_key_file"]) for p in PREFIXES]
        public_names = ("deployment.json", *release.PUBLIC_BINDINGS, *key_names)
        require(len(set(public_names)) == len(public_names), "PUBLIC_MOUNT_COLLISION")
        for name in public_names:
            data = raw if name == "deployment.json" else read_mount(str(public_root / name), public_root)
            for dest in (runtime, migration):
                write(dest / name, data)
        # Verify against the actual bytes in the private staging directory.
        expected = release.build(contract, runtime, source=source)
        head = subprocess.check_output(["git", "-C", str(source), "rev-parse", "HEAD"],
                                       text=True).strip()
        require(head == expected["release_sha"], "SOURCE_RELEASE_MISMATCH")
        require(not subprocess.check_output(["git", "-C", str(source), "status",
                                              "--porcelain", "--untracked-files=no"],
                                             text=True).strip(), "SOURCE_WORKTREE_DIRTY")
        release.verify(expected,
            read_mount(str(public_root / "release.json"), public_root),
            read_mount(str(public_root / "release.sig"), public_root),
            read_mount(str(public_root / "release.pub"), public_root),
            approval_root_sha256)
        hosts = {k: host(v) for k, v in expected["origins"].items()}
        require(hosts["api"] != hosts["web"], "ORIGINS_NOT_DISTINCT")
        # The source credentials are exports from an external manager, not generated here.
        rs = dsn_input(credential_root, "runtime.dsn", "bnb_runtime")
        ms = dsn_input(credential_root, "migrator.dsn", "bnb_migrator")
        require((rs[1]["host"], rs[1]["dbname"], rs[1].get("port", "5432")) ==
                (ms[1]["host"], ms[1]["dbname"], ms[1].get("port", "5432"))
                and rs[1]["password"] != ms[1]["password"], "DATABASE_ROLE_SEPARATION_REQUIRED")
        for dest, filename, item in ((runtime, "runtime.dsn", rs),
                                      (migration, "migrator.dsn", ms)):
            require(item[2] not in (*public_names, "runtime.dsn", "migrator.dsn"),
                    "DATABASE_CA_COLLISION")
            write(dest / filename, item[0], 0o600)
            write(dest / item[2], item[3])
        for name, private in (("fullchain.pem", False), ("privatekey.pem", True)):
            write(tls / name, read_mount(str(tls_root / name), tls_root, secret=private),
                  0o600 if private else 0o644)
        tls_check(tls, (hosts["api"], hosts["web"]))
        release.verify_images(expected)
        values = {
            "BNB_API_IMAGE": expected["images"]["api"],
            "BNB_WEB_IMAGE": expected["images"]["web"],
            "BNB_INGRESS_IMAGE": expected["images"]["ingress"],
            "BNB_API_HOST": hosts["api"], "BNB_WEB_HOST": hosts["web"],
            "BNB_RUNTIME_BINDINGS_DIR": str(runtime),
            "BNB_MIGRATION_BINDINGS_DIR": str(migration),
            "BNB_TLS_DIRECTORY": str(tls),
            "BNB_INGRESS_CONFIG": str(source / "Caddyfile.production"),
        }
        write(output / "compose.env", "".join(f"{k}={v}\n" for k, v in values.items()).encode(), 0o600)
        return {"release_sha": expected["release_sha"], "prepared": True,
                "deployed": False, "official_testnet_accepted": False}
    except BaseException:
        shutil.rmtree(output)
        raise


def main():
    parser = argparse.ArgumentParser()
    for field in ("public-root", "credential-root", "tls-root", "output", "source"):
        parser.add_argument("--" + field, type=Path, required=True)
    parser.add_argument("--approval-root-sha256", required=True)
    args = parser.parse_args()
    require(os.geteuid() == 10001, "PROVISIONING_UID_REQUIRED")
    print(json.dumps(prepare(**vars(args)), sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except Exception:
        raise SystemExit("R17_BINDING_PREPARATION_FAILED") from None
