#!/usr/bin/env python3
"""Prove 0015 -> 0016 upgrade, rollback, existing data and exact replay."""
import hashlib
import os
from pathlib import Path
import runpy
import subprocess

root = Path(__file__).resolve().parents[3]
m = runpy.run_path(str(root / "scripts/grow-v2-migrate.py"))
records = m["manifest"]()
env = m["connection_environment"](os.environ["GROW_MIGRATION_DATABASE_URL"])
tenant = "cccccccc-1111-4111-8111-111111111111"

def psql(sql, success=True):
    result = subprocess.run(["psql","-X","-Atq","-v","ON_ERROR_STOP=1"], input=sql,
                            text=True, capture_output=True, env=env, timeout=180)
    if (result.returncode == 0) != success:
        raise RuntimeError("unexpected migration qualification outcome: " + result.stderr[-1500:])
    return result.stdout.strip()

def check(ok, label):
    if not ok:
        raise RuntimeError(label)
    print("PASS:", label)

check(len(records)==16 and records[-1][0]=="0016_tenant_administration","ordered sixteen-migration manifest")
psql(m["script"](records[:-1]))
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="15","real R04 prefix")
psql("BEGIN; SELECT set_config('grow.tenant_id','"+tenant+"',true); INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES('"+tenant+"','Preserved upgrade tenant','CA-SK'); COMMIT;")
last = records[-1]
bad = last[2].rsplit("COMMIT;",1)[0] + "\nSELECT grow_private.r05_deliberate_failure();\nCOMMIT;\n"
psql(m["script"]([*records[:-1],(last[0],hashlib.sha256(bad.encode()).hexdigest(),bad)]),False)
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="15","failed migration leaves exact prefix")
check(psql("SELECT version=15 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","failed migration preserves R04 attestation")
psql(m["script"](records))
check(psql("SELECT version=16 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","upgraded attestation matches catalog")
check(psql("BEGIN; SET LOCAL grow.tenant_id='"+tenant+"'; SELECT name FROM grow_private.tenants; ROLLBACK;").splitlines()[-1]=="Preserved upgrade tenant","existing tenant survives upgrade")
replay = psql(m["script"](records))
check(sum(line.startswith("verified migration:") for line in replay.splitlines())==16,"exact replay verifies sixteen checksums")
