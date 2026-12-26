#!/usr/bin/env python3
"""Real PostgreSQL migration prefix, transaction failure and concurrency checks."""
import hashlib
import os
from pathlib import Path
import runpy
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

ROOT = Path(__file__).resolve().parents[3]
os.chdir(ROOT)
m = runpy.run_path(str(ROOT / "scripts/grow-v2-migrate.py"))
records = m["manifest"]()
env = m["connection_environment"](os.environ["GROW_MIGRATION_DATABASE_URL"])
psql = ["psql", "-X", "-Atq", "-v", "ON_ERROR_STOP=1"]

def sql(statement):
    p = subprocess.run(psql, input=statement, text=True, capture_output=True, env=env, timeout=60)
    if p.returncode:
        raise RuntimeError("qualification SQL failed")
    return p.stdout.strip()

def migration(data, success):
    p = subprocess.run(psql, input=m["script"](data), text=True, capture_output=True, env=env, timeout=180)
    if (p.returncode == 0) != success:
        raise RuntimeError("migration outcome unexpected")
    return [line for line in p.stdout.splitlines() if line.startswith(("applied migration: ", "verified migration: "))]

def check(condition, message):
    if not condition:
        raise RuntimeError(message)
    print("PASS:", message, flush=True)

check(len(records) == 15, "exact fifteen-migration manifest")
migration(records[:-1], True)
check(sql("SELECT count(*) FROM grow_private.schema_migrations;") == "14", "real fourteen-migration prefix")
last = records[-1]
bad = last[2].rsplit("COMMIT;", 1)[0] + "\nSELECT grow_private.r04_deliberate_failure();\nCOMMIT;\n"
migration([*records[:-1], (last[0], hashlib.sha256(bad.encode()).hexdigest(), bad)], False)
check(sql("SELECT count(*) FROM grow_private.schema_migrations;") == "14", "failed migration leaves committed prefix")
check(sql("SELECT to_regclass('grow_private.schema_attestation') IS NULL;") == "t", "failed migration rolls back schema DDL")
with ThreadPoolExecutor(max_workers=2) as pool:
    results = list(pool.map(lambda _: migration(records, True), range(2)))
check(sum(line.startswith("applied migration: ") for result in results for line in result) == 1, "concurrent clients apply migration exactly once")
check(all(len(result) == 15 for result in results), "both concurrent clients verify ordered prefix")
check(len([line for line in migration(records, True) if line.startswith("verified migration: ")]) == 15, "complete replay verifies all checksums")
first = records[0]
for action, undo, label in [
    ("UPDATE grow_private.schema_migrations SET checksum=repeat('0',64) WHERE version='" + first[0] + "';", "UPDATE grow_private.schema_migrations SET checksum='" + first[1] + "' WHERE version='" + first[0] + "';", "checksum drift"),
    ("DELETE FROM grow_private.schema_migrations WHERE version='" + first[0] + "';", "INSERT INTO grow_private.schema_migrations(version,checksum) VALUES('" + first[0] + "','" + first[1] + "');", "non-prefix ledger"),
    ("INSERT INTO grow_private.schema_migrations(version,checksum) VALUES('9999_unknown',repeat('0',64));", "DELETE FROM grow_private.schema_migrations WHERE version='9999_unknown';", "unknown migration"),
]:
    sql(action)
    try:
        migration(records, False)
        check(True, label + " rejected")
    finally:
        sql(undo)
check(len(migration(records, True)) == 15, "recovered exact ledger")
print("GROW-R04 migration replay and recovery: PASS")
