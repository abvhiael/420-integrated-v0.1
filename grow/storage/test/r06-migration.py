#!/usr/bin/env python3
"""Prove 0016 -> 0017 upgrade, rollback, existing data and exact replay."""
import hashlib
import os
from pathlib import Path
import runpy
import subprocess

root = Path(__file__).resolve().parents[3]
m = runpy.run_path(str(root / "scripts/grow-v2-migrate.py"))
records = m["manifest"]()
env = m["connection_environment"](os.environ["GROW_MIGRATION_DATABASE_URL"])
tenant = "eeeeeeee-1111-4111-8111-111111111111"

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

check(len(records)==17 and records[-1][0]=="0017_lifecycle_provenance","ordered seventeen-migration manifest")
psql(m["script"](records[:-1]))
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="16","real R05 prefix")
psql("BEGIN; SELECT set_config('grow.tenant_id','"+tenant+"',true); INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES('"+tenant+"','Preserved upgrade tenant','CA-SK'); COMMIT;")
facility = "eeeeeeee-3333-4333-8333-333333333333"
zone = "eeeeeeee-4444-4444-8444-444444444444"
parent = "eeeeeeee-6666-4666-8666-666666666666"
child = "eeeeeeee-7777-4777-8777-777777777777"
psql(f"""BEGIN; SET LOCAL grow.tenant_id='{tenant}';
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES('{tenant}','{facility}','Preserved facility');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name) VALUES('{tenant}','{facility}','{zone}','Preserved zone');
INSERT INTO grow_private.plants(tenant_id,facility_id,zone_id,plant_id,label,state) VALUES
('{tenant}','{facility}','{zone}','{parent}','Legacy parent','VEGETATIVE'),
('{tenant}','{facility}','{zone}','{child}','Legacy child','CLONE');
INSERT INTO grow_private.plant_lineage(tenant_id,child_id,parent_id,relation) VALUES('{tenant}','{child}','{parent}','CLONE_PARENT');
COMMIT;""")
last = records[-1]
bad = last[2].rsplit("COMMIT;",1)[0] + "\nSELECT grow_private.r06_deliberate_failure();\nCOMMIT;\n"
psql(m["script"]([*records[:-1],(last[0],hashlib.sha256(bad.encode()).hexdigest(),bad)]),False)
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="16","failed migration leaves exact prefix")
check(psql("SELECT version=16 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","failed migration preserves R05 attestation")
psql(m["script"](records))
check(psql("SELECT version=17 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","upgraded attestation matches catalog")
check(psql("BEGIN; SET LOCAL grow.tenant_id='"+tenant+"'; SELECT name FROM grow_private.tenants; ROLLBACK;").splitlines()[-1]=="Preserved upgrade tenant","existing tenant survives upgrade")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT count(*) FROM grow_private.plants WHERE created_by='LEGACY_UNATTRIBUTED'; ROLLBACK;")=="2","legacy origins retained without fabricated actors")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT actor_subject='LEGACY_UNATTRIBUTED' AND occurred_at IS NULL FROM grow_private.plant_lineage; ROLLBACK;")=="t","legacy lineage retained without fabricated timestamp")
replay = psql(m["script"](records))
check(sum(line.startswith("verified migration:") for line in replay.splitlines())==17,"exact replay verifies seventeen checksums")
