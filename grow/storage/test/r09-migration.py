#!/usr/bin/env python3
"""Upgrade the exact R08 prefix, prove rollback and preserve legacy records."""
import hashlib
import os
from pathlib import Path
import runpy
import subprocess

root = Path(__file__).resolve().parents[3]
m = runpy.run_path(str(root / "scripts/grow-v2-migrate.py"))
records = m["manifest"]()[:20]  # historical R09 prefix; later migrations are qualified separately
env = m["connection_environment"](os.environ["GROW_MIGRATION_DATABASE_URL"])
tenant = "eeeeeeee-1111-4111-8111-111111111111"
facility = "eeeeeeee-3333-4333-8333-333333333333"
zone = "eeeeeeee-4444-4444-8444-444444444444"
consent = "eeeeeeee-5555-4555-8555-555555555555"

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

check(len(records)==20 and records[-1][0]=="0020_dashboard_local_workflows","ordered twenty-migration manifest")
psql(m["script"](records[:-1]))
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="19","real R08 prefix")
psql(f"""BEGIN; SET LOCAL grow.tenant_id='{tenant}';
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES('{tenant}','Preserved tenant','CA-SK');
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES('{tenant}','{facility}','Preserved facility');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name) VALUES('{tenant}','{facility}','{zone}','Preserved zone');
INSERT INTO grow_private.ai_consents(tenant_id,consent_id,facility_id,zone_id,actor_subject,purpose,granted)
 VALUES('{tenant}','{consent}','{facility}','{zone}','legacy-user','CULTIVATION_ADVICE',true);
INSERT INTO grow_private.integration_opt_ins(tenant_id,facility_id,zone_id,actor_subject,enabled)
 VALUES('{tenant}','{facility}','{zone}','legacy-user',true);
COMMIT;""")
last=records[-1]
bad=last[2].rsplit("COMMIT;",1)[0]+"\nSELECT grow_private.r09_deliberate_failure();\nCOMMIT;\n"
psql(m["script"]([*records[:-1],(last[0],hashlib.sha256(bad.encode()).hexdigest(),bad)]),False)
check(psql("SELECT count(*) FROM grow_private.schema_migrations")=="19","failed migration retains exact prefix")
check(psql("SELECT version=19 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","failed migration retains R08 attestation")
psql(m["script"](records))
check(psql("SELECT version=20 AND fingerprint=grow_private.schema_snapshot() FROM grow_private.schema_attestation")=="t","R09 schema attestation matches catalog")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT count(*) FROM grow_private.ai_consents WHERE consent_id='{consent}' AND granted; ROLLBACK;")=="1","existing AI consent preserved")
check(psql(f"BEGIN; SET LOCAL grow.tenant_id='{tenant}'; SELECT count(*) FROM grow_private.integration_opt_ins WHERE actor_subject='legacy-user' AND enabled; ROLLBACK;")=="1","existing notification opt-in preserved")
check(psql("SELECT count(*) FROM pg_class WHERE oid IN ('grow_private.ai_consents'::regclass,'grow_private.ai_advice_jobs'::regclass,'grow_private.integration_opt_ins'::regclass,'grow_private.integration_outbox'::regclass) AND relrowsecurity AND relforcerowsecurity")=="4","affected relations retain forced RLS")
replay=psql(m["script"](records))
check(sum(line.startswith("verified migration:") for line in replay.splitlines())==20,"exact replay verifies all twenty migration checksums")
