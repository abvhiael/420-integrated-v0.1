"""Versioned, checksummed logical backup/restore, with transactional snapshots.

Backups contain private preferences and operational state; store them encrypted
at rest outside the service and restrict access to the backup operator.
"""
from pathlib import Path
import hashlib
import json
import os
from .schema import TABLES,COLUMNS,SCHEMA_VERSION
from .persistence import PersistenceError

MAX_BYTES=64*1024*1024
def encode(obj):
    return json.dumps(obj,sort_keys=True,separators=(",",":"),allow_nan=False).encode()
def digest(obj):return hashlib.sha256(encode(obj)).hexdigest()
def export_snapshot(store,path):
    # Repeatable-read PostgreSQL snapshot / SQLite write-lock snapshot.
    with store.tx(snapshot=True):
        store.require_schema()
        tables={};size=0
        for name in TABLES:
            cols=COLUMNS[name]
            rows=store.db.execute("SELECT "+",".join(cols)+" FROM "+name+" ORDER BY "+",".join(cols[:1])+" LIMIT 100001").fetchall()
            if len(rows)>100000:raise PersistenceError("snapshot row limit")
            tables[name]=[]
            for r in rows:
                row={k:r[k] for k in cols};size+=len(encode(row))+1
                if size>MAX_BYTES:raise PersistenceError("snapshot exceeds bounded logical backup size")
                tables[name].append(row)
        payload={"schema":SCHEMA_VERSION,"tables":tables}
    envelope={"payload":payload,"sha256":digest(payload)}
    raw=encode(envelope)
    if len(raw)>MAX_BYTES:raise PersistenceError("snapshot exceeds bounded logical backup size")
    # No replacement or symlink-following. Partial output is removed on failure.
    p=Path(path)
    fd=os.open(p,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
    try:
        with os.fdopen(fd,"wb") as f:
            f.write(raw);f.flush();os.fsync(f.fileno())
    except BaseException:
        p.unlink(missing_ok=True);raise
    return envelope["sha256"]

def restore_snapshot(store,path):
    p=Path(path)
    with p.open("rb") as f:raw=f.read(MAX_BYTES+1)
    if len(raw)>MAX_BYTES:raise PersistenceError("snapshot too large")
    def unique(items):
        out={}
        for k,v in items:
            if k in out:raise PersistenceError("duplicate snapshot key")
            out[k]=v
        return out
    env=json.loads(raw,object_pairs_hook=unique)
    if not isinstance(env,dict) or set(env)!={"payload","sha256"} or digest(env["payload"])!=env["sha256"]:raise PersistenceError("snapshot checksum mismatch")
    payload=env["payload"]
    if not isinstance(payload,dict) or set(payload)!={"schema","tables"} or payload["schema"]!=SCHEMA_VERSION or set(payload["tables"])!=set(TABLES):raise PersistenceError("incompatible snapshot")
    tables=payload["tables"]
    if tables["meta"]!=[{"k":"schema_version","v":str(SCHEMA_VERSION)}]:raise PersistenceError("invalid snapshot schema metadata")
    for name,rows in tables.items():
        if not isinstance(rows,list) or any(not isinstance(row,dict) or set(row)!=set(COLUMNS[name]) for row in rows):raise PersistenceError("invalid snapshot row")
    with store.tx():
        store.require_schema()
        if store.db.postgres:
            # Exclusive locks exclude concurrent writers while checking emptiness.
            store.db.execute("LOCK TABLE "+",".join(TABLES)+" IN ACCESS EXCLUSIVE MODE")
        for name in TABLES[1:]:
            if store.db.execute("SELECT 1 FROM "+name+" LIMIT 1").fetchone():raise PersistenceError("restore requires an empty isolated target")
        for name in TABLES[1:]:
            cols=COLUMNS[name]
            for row in tables[name]:
                store.db.execute("INSERT INTO "+name+"("+",".join(cols)+") VALUES("+",".join("?" for _ in cols)+")",tuple(row[k] for k in cols))
    return env["sha256"]
