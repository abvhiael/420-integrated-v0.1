#!/usr/bin/env python3
"""Offline operator interface: atomic tenant bootstrap and pending member enrollment."""
import argparse
import os
from pathlib import Path
import re
import runpy
import subprocess
import uuid

ROOT = Path(__file__).resolve().parents[2]
migrate = runpy.run_path(str(ROOT / "scripts/grow-v2-migrate.py"))
SQL = r"""
\set ON_ERROR_STOP on
BEGIN;
SELECT set_config('grow.tenant_id', :'tenant', true);
SELECT set_config('grow.onboard_op', :'operation', true);
SELECT set_config('grow.onboard_subject', :'subject', true);
SELECT set_config('grow.onboard_account', :'account', true);
SELECT set_config('grow.onboard_fingerprint', :'fingerprint', true);
SELECT set_config('grow.onboard_name', :'name', true);
SELECT set_config('grow.onboard_jurisdiction', :'jurisdiction', true);
DO $onboard$
DECLARE
 tenant uuid := grow_private.current_tenant();
 local_subject text := current_setting('grow.onboard_subject');
 op text := current_setting('grow.onboard_op');
BEGIN
 IF current_user<>session_user OR NOT EXISTS(
  SELECT 1 FROM pg_namespace n JOIN pg_roles r ON n.nspowner=r.oid
  WHERE n.nspname='grow_private' AND r.rolname=current_user
  AND NOT(r.rolsuper OR r.rolbypassrls OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication)
 ) THEN RAISE EXCEPTION 'offline schema owner required'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text,420505));
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text || ':' || local_subject,420303));
 IF op='bootstrap' THEN
  INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction)
   VALUES(tenant,current_setting('grow.onboard_name'),current_setting('grow.onboard_jurisdiction'));
  INSERT INTO grow_private.memberships(tenant_id,subject_id,role,state)
   VALUES(tenant,local_subject,'OWNER','ACTIVE');
 ELSIF op='enroll' THEN
  IF NOT EXISTS(SELECT 1 FROM grow_private.memberships
   WHERE tenant_id=tenant AND subject_id=local_subject AND state='SUSPENDED')
  THEN RAISE EXCEPTION 'pending membership required'; END IF;
 ELSE RAISE EXCEPTION 'unsupported onboarding operation'; END IF;
 INSERT INTO grow_private.dashboard_identities(tenant_id,subject_id,cert_fingerprint)
  VALUES(tenant,local_subject,decode(current_setting('grow.onboard_fingerprint'),'hex'));
 INSERT INTO grow_private.dashboard_account_bindings(tenant_id,subject_id,app_subject)
  VALUES(tenant,local_subject,current_setting('grow.onboard_account')::uuid);
 INSERT INTO grow_private.audit_events(tenant_id,event_id,actor_subject,action,resource_id,outcome,revision)
  VALUES(tenant,gen_random_uuid(),current_user,'operator.'||op,local_subject,'APPLIED',1);
END $onboard$;
COMMIT;
"""

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("operation", choices=("bootstrap", "enroll"))
    parser.add_argument("--tenant", required=True)
    parser.add_argument("--subject", required=True)
    parser.add_argument("--account", required=True, help="Verified Grow-scoped 420ID UUID")
    parser.add_argument("--fingerprint", required=True, help="Verified client certificate SHA-256 hex")
    parser.add_argument("--name", default="")
    parser.add_argument("--jurisdiction", default="")
    parser.add_argument("--verified-enrollment", action="store_true", required=True,
                        help="Confirm independent certificate/SAN and scoped-account verification")
    args = parser.parse_args()
    try:
        if str(uuid.UUID(args.tenant)) != args.tenant or str(uuid.UUID(args.account)) != args.account or uuid.UUID(args.account).version != 4:
            raise ValueError()
        if not re.fullmatch(r"[A-Za-z0-9_.@:-]{1,180}", args.subject) or not re.fullmatch(r"[0-9a-f]{64}", args.fingerprint):
            raise ValueError()
        if args.operation == "bootstrap":
            if not (1 <= len(args.name) <= 160 and args.name == args.name.strip()
                    and re.fullmatch(r"[A-Z]{2}(?:-[A-Z0-9]{1,8})?", args.jurisdiction)):
                raise ValueError()
        elif args.name or args.jurisdiction:
            raise ValueError()
    except ValueError:
        parser.error("invalid onboarding fields")
    env = migrate["connection_environment"](os.environ.get("GROW_MIGRATION_DATABASE_URL", ""))
    command = ["psql", "-X", "-q", "-v", "ON_ERROR_STOP=1"]
    for key in ("operation", "tenant", "subject", "account", "fingerprint", "name", "jurisdiction"):
        command.extend(["-v", key+"="+getattr(args,key)])
    try:
        result = subprocess.run(command, input=SQL, text=True, env=env, capture_output=True, timeout=60)
    except (OSError, subprocess.TimeoutExpired):
        raise SystemExit("offline enrollment client unavailable") from None
    if result.returncode:
        raise SystemExit("onboarding rejected; no committed changes")
    print("Offline onboarding committed:", args.operation)

if __name__ == "__main__":
    main()
