"""Offline administrative migration, role grant, backup and restore entrypoint."""
import argparse
import os
from pathlib import Path
from doobtube.api.persistence import Store
from doobtube.api.backup import export_snapshot,restore_snapshot

def main(argv=None):
    parser=argparse.ArgumentParser()
    parser.add_argument("action",choices=("migrate","grant","backup","restore","verify"))
    parser.add_argument("--sqlite",help="explicit isolated database path")
    parser.add_argument("--file")
    args=parser.parse_args(argv)
    dsn=None if args.sqlite else os.environ.get("DOOBTUBE_ADMIN_DSN")
    if not args.sqlite and not dsn:parser.error("separate operator credential required")
    if args.action=="grant" and not dsn:parser.error("grant requires PostgreSQL owner")
    if args.action in ("backup","restore") and not args.file:parser.error("--file required")
    store=Store(args.sqlite or "",dsn=dsn,migrate=args.action=="migrate")
    try:
        if args.action=="grant":
            sql=(Path(__file__).resolve().parent.parent/"deploy"/"postgres-roles.sql").read_text()
            sql="\n".join(x for x in sql.splitlines() if not x.startswith("--"))
            with store.tx():
                for statement in sql.split(";"):
                    if statement.strip():store.db.execute(statement)
        elif args.action=="backup":print(export_snapshot(store,args.file))
        elif args.action=="restore":print(restore_snapshot(store,args.file))
        else:print("schema",store.require_schema())
    finally:store.close()
    return 0

if __name__=="__main__":raise SystemExit(main())
