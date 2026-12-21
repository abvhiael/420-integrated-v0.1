"""Canonical isolated PostgreSQL setup for legacy lifecycle regressions.

Requires a disposable CI database and certificate-verified TLS DSN. Never
applies a partial schema or grants owner privileges to an application login.
"""
import os
from psycopg import sql
from psycopg.conninfo import make_conninfo
from doobr.storage.persistence import connect_checked, provision, migrate, runtime_connector

def fixture_database(name, role):
    admin_dsn = make_conninfo(os.environ["DOOBR_LIFECYCLE_TEST_ADMIN_DSN"], dbname=name)
    with connect_checked(admin_dsn, name) as db:
        provision(db)
        migrate(db)
        with db.cursor() as c:
            c.execute(sql.SQL("CREATE ROLE {} LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS").format(sql.Identifier(role)))
            c.execute(sql.SQL("GRANT doobr_runtime TO {}").format(sql.Identifier(role)))
    admin=connect_checked(admin_dsn,name)
    admin.autocommit=True
    return admin, staticmethod(runtime_connector(make_conninfo(admin_dsn,user=role),name))

def remove_fixture_role(admin,role):
    with admin.cursor() as c:
        c.execute(sql.SQL("REVOKE doobr_runtime FROM {}").format(sql.Identifier(role)))
        c.execute(sql.SQL("DROP ROLE {}").format(sql.Identifier(role)))
    admin.close()
