#!/usr/bin/env python3
"""Prove 0018 -> 0019 upgrade, rollback, existing data and exact replay."""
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

check(len(records)==19 and records[-1][0]=="0019_harvest_inventory_reconciliation","ordered nineteen-migration manifest")
psql(m["script"](records[:-1]))
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="18","real R07 prefix")
psql("BEGIN; SELECT set_config('grow.tenant_id','"+tenant+"',true); INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES('"+tenant+"','Preserved upgrade tenant','CA-SK'); COMMIT;")
facility = "eeeeeeee-3333-4333-8333-333333333333"
zone = "eeeeeeee-4444-4444-8444-444444444444"
plant = "eeeeeeee-6666-4666-8666-666666666666"
harvest = "eeeeeeee-7777-4777-8777-777777777777"
lot = "eeeeeeee-8888-4888-8888-888888888888"
psql(f"""BEGIN; SET LOCAL grow.tenant_id='{tenant}';
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES('{tenant}','{facility}','Preserved facility');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name) VALUES('{tenant}','{facility}','{zone}','Preserved zone');
INSERT INTO grow_private.plants(tenant_id,facility_id,zone_id,plant_id,label,state)
 VALUES('{tenant}','{facility}','{zone}','{plant}','Legacy harvested plant','HARVESTED');
INSERT INTO grow_private.harvest_records(tenant_id,harvest_id,facility_id,zone_id,plant_id,weight_grams,harvested_at,actor_subject,source,idempotency_key)
 VALUES('{tenant}','{harvest}','{facility}','{zone}','{plant}',42.125,now(),'legacy-operator','legacy-observation','legacy-harvest');
INSERT INTO grow_private.inventory_lots_v2(tenant_id,lot_id,facility_id,zone_id,kind,unit,label,created_by)
 VALUES('{tenant}','{lot}','{facility}','{zone}','INPUT','g','Legacy supply','legacy-operator');
INSERT INTO grow_private.inventory_ledger_v2(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,occurred_at)
 VALUES('{tenant}',gen_random_uuid(),'{lot}','{facility}','{zone}','OPENING',8.125,'legacy supply','legacy-operator','legacy-fixture','legacy-opening',now());
COMMIT;""")
# Prove that drift aborts migration rather than silently rewriting it.
psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; UPDATE grow_private.inventory_lots_v2 SET balance=9 WHERE lot_id='{lot}'; COMMIT;")
psql(m["script"](records),False)
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="18","unexplained historical balance blocks upgrade")
psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; UPDATE grow_private.inventory_lots_v2 SET balance=8.125 WHERE lot_id='{lot}'; COMMIT;")
last = records[-1]
bad = last[2].rsplit("COMMIT;",1)[0] + "\nSELECT grow_private.r08_deliberate_failure();\nCOMMIT;\n"
psql(m["script"]([*records[:-1],(last[0],hashlib.sha256(bad.encode()).hexdigest(),bad)]),False)
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="18","failed migration leaves exact prefix")
check(psql("SELECT version=18 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","failed migration preserves R07 attestation")
psql(m["script"](records))
check(psql("SELECT version=19 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","upgraded attestation matches catalog")
check(psql("BEGIN; SET LOCAL grow.tenant_id='"+tenant+"'; SELECT name FROM grow_private.tenants; ROLLBACK;").splitlines()[-1]=="Preserved upgrade tenant","existing tenant survives upgrade")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT count(*) FROM grow_private.harvest_records WHERE harvest_id='{harvest}' AND weight_grams=42.125 AND actor_subject='legacy-operator'; ROLLBACK;")=="1","immutable historical harvest preserved")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT count(*) FROM grow_private.inventory_lots_v2 l JOIN grow_private.inventory_ledger_v2 e ON e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id WHERE l.harvest_id='{harvest}' AND l.balance=42.125 AND e.quantity=42.125 AND e.source='r08-migration' AND e.reference_id='{harvest}'; ROLLBACK;")=="1","missing stock reconciled from observed weight with explicit migration provenance")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT balance FROM grow_private.inventory_lots_v2 WHERE lot_id='{lot}'; ROLLBACK;")=="8.125","existing audited stock preserved")
check(psql("SELECT count(*) FROM pg_class WHERE oid IN ('grow_private.harvest_records'::regclass,'grow_private.inventory_lots_v2'::regclass,'grow_private.inventory_ledger_v2'::regclass) AND relrowsecurity AND relforcerowsecurity")=="3","all affected tables restored forced RLS")
replay = psql(m["script"](records))
check(sum(line.startswith("verified migration:") for line in replay.splitlines())==19,"exact replay verifies nineteen checksums")
