#!/usr/bin/env python3
"""Serialize ordered, checksummed Grow migrations on one PostgreSQL connection."""
import hashlib
import os
from pathlib import Path
import re
import subprocess
from urllib.parse import urlsplit, parse_qs, unquote

ROOT = Path(__file__).resolve().parents[1]
DIR = ROOT / "grow/storage/migrations"
NAMES = (
    "0001_initial", "0002_rooms", "0003_plant_lifecycle", "0004_telemetry",
    "0005_equipment", "0006_cultivation_history", "0007_harvest_analytics",
    "0008_harvest_plans", "0009_inventory_ledger", "0010_ai_assistance",
    "0011_ecosystem_outbox", "0012_dashboard_sessions",
    "0013_dashboard_certificates", "0014_dashboard_dual_identity",
    "0015_database_isolation", "0016_tenant_administration", "0017_lifecycle_provenance", "0018_authenticated_observations", "0019_harvest_inventory_reconciliation", "0020_dashboard_local_workflows", "0021_notification_delivery",
)

def connection_environment(dsn):
    try:
        u = urlsplit(dsn)
        opts = parse_qs(u.query, strict_parsing=True, keep_blank_values=True)
        host, user, name = u.hostname, unquote(u.username or ""), unquote(u.path[1:])
        if (u.scheme not in ("postgres", "postgresql") or not host or u.fragment
                or not re.fullmatch(r"[A-Za-z0-9_.-]+", user)
                or not re.fullmatch(r"[A-Za-z0-9_.-]+", name)
                or any(len(v) != 1 for v in opts.values())
                or set(opts) - {"sslmode", "sslrootcert", "connect_timeout", "application_name"}):
            raise ValueError()
        mode = opts.get("sslmode", ["prefer"])[0]
        # Existing disposable CI uses loopback. Every remote target requires
        # explicit hostname-verified TLS; no service/option override.
        if mode != "verify-full" and not (host in ("localhost", "127.0.0.1", "::1")
                and mode in ("disable", "prefer", "require")):
            raise ValueError()
        env = {k: v for k, v in os.environ.items()
               if not k.startswith("PG") and k != "GROW_MIGRATION_DATABASE_URL"}
        env.update(PGHOST=host, PGPORT=str(u.port or 5432), PGUSER=user,
                   PGDATABASE=name, PGPASSWORD=unquote(u.password or ""),
                   PGSSLMODE=mode, PGCONNECT_TIMEOUT=opts.get("connect_timeout", ["8"])[0],
                   PGAPPNAME=opts.get("application_name", ["grow-migration"])[0])
        if "sslrootcert" in opts:
            env["PGSSLROOTCERT"] = opts["sslrootcert"][0]
        return env
    except (ValueError, TypeError):
        raise SystemExit("invalid explicit PostgreSQL migration target") from None

def manifest(directory=DIR):
    actual = sorted(x.name for x in directory.glob("*.up.sql"))
    if actual != [name + ".up.sql" for name in NAMES]:
        raise SystemExit("unexpected migration manifest")
    records = []
    for name in NAMES:
        data = (directory / (name + ".up.sql")).read_bytes()
        sql = data.decode("utf-8")
        if not sql.startswith(("-- GROW-V2-", "-- GROW-R03", "-- GROW-R04", "-- GROW-R05", "-- GROW-R06", "-- GROW-R07", "-- GROW-R08", "-- GROW-R09", "-- GROW-R12")) or not sql.rstrip().endswith("COMMIT;"):
            raise SystemExit("migration must be explicitly transactional")
        records.append((name, hashlib.sha256(data).hexdigest(), sql))
    return records

def script(records):
    # Session lock spans ledger inspection, every migration commit, and replay
    # verification. Session close releases it after any failure.
    expected = ", ".join("('%s','%s',%d)" % (n, h, i) for i, (n, h, _) in enumerate(records, 1))
    parts = [r"""\set ON_ERROR_STOP on
SET lock_timeout = '30s';
SELECT pg_advisory_lock(420203);
DO $guard$
BEGIN
 IF to_regclass('grow_private.schema_migrations') IS NULL THEN
  IF to_regnamespace('grow_private') IS NOT NULL THEN
   RAISE EXCEPTION 'untracked Grow schema';
  END IF;
 ELSE
  IF NOT EXISTS (SELECT 1 FROM grow_private.schema_migrations) THEN
   RAISE EXCEPTION 'empty migration ledger';
  END IF;
  IF EXISTS (
    WITH expected(version,checksum,position) AS (VALUES """ + expected + r""")
    SELECT 1 FROM grow_private.schema_migrations l
    LEFT JOIN expected e USING(version)
    WHERE e.version IS NULL OR e.checksum<>l.checksum
       OR e.position>(SELECT count(*) FROM grow_private.schema_migrations)
  ) THEN RAISE EXCEPTION 'migration ledger drift or non-prefix'; END IF;
 END IF;
END $guard$;
"""]
    for i, (name, digest, sql) in enumerate(records):
        if i == 0:
            parts.append("SELECT to_regclass('grow_private.schema_migrations') IS NULL AS apply \\gset\n")
        else:
            parts.append("SELECT NOT EXISTS (SELECT 1 FROM grow_private.schema_migrations WHERE version='%s') AS apply \\gset\n" % name)
        parts.append("\\if :apply\n")
        parts.append(sql.rsplit("COMMIT;", 1)[0])
        parts.append("\nINSERT INTO grow_private.schema_migrations(version,checksum) VALUES ('%s','%s');\nCOMMIT;\n" % (name, digest))
        parts.append("\\echo applied migration: " + name + "\n\\else\n\\echo verified migration: " + name + "\n\\endif\n")
    parts.append("SELECT pg_advisory_unlock(420203);\n")
    return "".join(parts)

def main():
    env = connection_environment(os.getenv("GROW_MIGRATION_DATABASE_URL", ""))
    try:
        p = subprocess.run(["psql", "-X", "-At", "-v", "ON_ERROR_STOP=1"],
                           input=script(manifest()), text=True, capture_output=True,
                           timeout=180, env=env)
    except (OSError, subprocess.TimeoutExpired):
        raise SystemExit("Grow migration client unavailable or timed out") from None
    # Never emit SQL errors containing private record values or connection secrets.
    for line in p.stdout.splitlines():
        if line.startswith(("applied migration: ", "verified migration: ")):
            print(line)
    if p.returncode:
        raise SystemExit("Grow database migration/inspection failed; committed prefix retained")

if __name__ == "__main__":
    main()
