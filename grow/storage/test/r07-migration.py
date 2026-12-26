#!/usr/bin/env python3
"""Prove 0017 -> 0018 upgrade, rollback, existing data and exact replay."""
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

check(len(records)==18 and records[-1][0]=="0018_authenticated_observations","ordered eighteen-migration manifest")
psql(m["script"](records[:-1]))
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="17","real R06 prefix")
psql("BEGIN; SELECT set_config('grow.tenant_id','"+tenant+"',true); INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES('"+tenant+"','Preserved upgrade tenant','CA-SK'); COMMIT;")
facility = "eeeeeeee-3333-4333-8333-333333333333"
zone = "eeeeeeee-4444-4444-8444-444444444444"
observation = "eeeeeeee-6666-4666-8666-666666666666"
equipment = "eeeeeeee-7777-4777-8777-777777777777"
psql(f"""BEGIN; SET LOCAL grow.tenant_id='{tenant}';
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES('{tenant}','{facility}','Preserved facility');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name) VALUES('{tenant}','{facility}','{zone}','Preserved zone');
INSERT INTO grow_private.observations(tenant_id,observation_id,facility_id,zone_id,kind,reading,unit,measured_at,source,sensor_id)
 VALUES('{tenant}','{observation}','{facility}','{zone}','temperature',20,'C',now(),'historical','legacy:unknown');
INSERT INTO grow_private.equipment(tenant_id,facility_id,zone_id,device_id,device_type,safe_minimum,safe_maximum,online)
 VALUES('{tenant}','{facility}','{zone}','{equipment}','Legacy monitor',0,100,true);
COMMIT;""")
last = records[-1]
bad = last[2].rsplit("COMMIT;",1)[0] + "\nSELECT grow_private.r07_deliberate_failure();\nCOMMIT;\n"
psql(m["script"]([*records[:-1],(last[0],hashlib.sha256(bad.encode()).hexdigest(),bad)]),False)
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="17","failed migration leaves exact prefix")
check(psql("SELECT version=17 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","failed migration preserves R06 attestation")
psql(m["script"](records))
check(psql("SELECT version=18 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","upgraded attestation matches catalog")
check(psql("BEGIN; SET LOCAL grow.tenant_id='"+tenant+"'; SELECT name FROM grow_private.tenants; ROLLBACK;").splitlines()[-1]=="Preserved upgrade tenant","existing tenant survives upgrade")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT count(*) FROM grow_private.observations WHERE registered_sensor_id IS NULL AND device_signature IS NULL AND source='historical'; ROLLBACK;")=="1","historical observations survive without fabricated credentials")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT count(*) FROM grow_private.equipment; ROLLBACK;")=="1","existing equipment preserved")
check(psql("SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid='grow_private.sensor_registry'::regclass")=="t","new sensor registry forced RLS")
replay = psql(m["script"](records))
check(sum(line.startswith("verified migration:") for line in replay.splitlines())==18,"exact replay verifies eighteen checksums")
