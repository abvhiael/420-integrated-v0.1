#!/usr/bin/env python3
"""Exercise the actual historical prefix, rollback, upgrade and replay."""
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
facility = "eeeeeeee-3333-4333-8333-333333333333"
zone = "eeeeeeee-4444-4444-8444-444444444444"
device = "eeeeeeee-0000-4000-8000-000000000012"
event = "eeeeeeee-0000-4000-8000-000000000013"

def psql(sql, success=True):
    p = subprocess.run(["psql","-X","-Atq","-v","ON_ERROR_STOP=1"], input=sql, text=True, capture_output=True, env=env, timeout=180)
    if (p.returncode == 0) != success:
        raise RuntimeError("unexpected migration outcome: " + p.stderr[-1500:])
    return p.stdout.strip()

def check(ok, label):
    if not ok:
        raise RuntimeError(label)
    print("PASS:", label)

check(len(records)==21 and records[-1][0]=="0021_notification_delivery", "ordered R12 migration manifest")
psql(m["script"](records[:-1]))
check(psql("SELECT version=20 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t", "exact R09 schema prefix")
psql(f"""BEGIN; SET LOCAL grow.tenant_id='{tenant}';
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES('{tenant}','Preserved tenant','CA-SK');
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES('{tenant}','{facility}','Preserved facility');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name) VALUES('{tenant}','{facility}','{zone}','Preserved zone');
INSERT INTO grow_private.equipment(tenant_id,facility_id,zone_id,device_id,device_type,safe_minimum,safe_maximum) VALUES('{tenant}','{facility}','{zone}','{device}','sensor',0,100);
INSERT INTO grow_private.integration_opt_ins(tenant_id,facility_id,zone_id,actor_subject,enabled) VALUES('{tenant}','{facility}','{zone}','legacy',true);
INSERT INTO grow_private.integration_outbox(tenant_id,event_id,facility_id,zone_id,kind,source_id,requested_by,state,created_at,accepted_at) VALUES('{tenant}','{event}','{facility}','{zone}','EQUIPMENT_ALERT','{device}','legacy','ACCEPTED',now(),now());
COMMIT;""")
last=records[-1]
bad=last[2].rsplit("COMMIT;",1)[0]+"\nSELECT grow_private.r12_deliberate_failure();\nCOMMIT;\n"
psql(m["script"]([*records[:-1],(last[0],hashlib.sha256(bad.encode()).hexdigest(),bad)]),False)
check(psql("SELECT version=20 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","rollback preserves prior attestation")
psql(m["script"](records))
check(psql("SELECT version=21 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","R12 fingerprint")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT state||':'||receipt_status FROM grow_private.integration_outbox WHERE event_id='{event}'; ROLLBACK;")=="ACCEPTED:","legacy acceptance not falsely upgraded to delivered")
check(sum(x.startswith("verified migration:") for x in psql(m["script"](records)).splitlines())==21,"all migration checksums replayed")
