"""Separate trusted operator worker, no browser or public ingestion route."""
import argparse
import os
import signal
import threading
import time
import uuid
from doobtube.api import Backend,RuntimeConfig
from doobtube.api.persistence import Store
from doobtube.integrations.discovery import Discovery
from doobtube.integrations.native import NativeRuntime
from doobtube.integrations.history import MediaHistory
from doobtube.api.synchronizer import Synchronizer
from doobtube.ops.service import ServiceConfig

def main(argv=None):
    p=argparse.ArgumentParser();p.add_argument("--config",required=True);p.add_argument("--once",action="store_true");args=p.parse_args(argv)
    cfg=ServiceConfig.load(args.config)
    if cfg.database_mode!="postgresql":raise ValueError("distributed projector requires PostgreSQL")
    dsn=os.environ.get("DOOBTUBE_DATABASE_DSN");token=os.environ.get("DOOBTUBE_MEDIA_HISTORY_TOKEN")
    if not dsn or not token:raise ValueError("runtime and independent Media history credentials required")
    d=cfg.discovery
    native=NativeRuntime(Discovery(d["manifest"],d["publicKey"],d["publicKeySha256"],cfg.chain_id,cfg.network,d["pins"],revisions=d["revisionFloors"]))
    store=Store(cfg.database_path,dsn=dsn)
    try:
        store.verify_runtime_role()
        backend=Backend(RuntimeConfig(cfg.chain_id,cfg.network,cfg.database_path),store=store,native_runtime=native)
        source=MediaHistory(native.media(),token);worker=Synchronizer(backend,source)
        stop=threading.Event()
        for sig in (signal.SIGINT,signal.SIGTERM):signal.signal(sig,lambda *_:stop.set())
        identity="projector-"+uuid.uuid4().hex
        while not stop.is_set():
            try:
                worker.run_rebuild_jobs(identity)
                worker.sync()
            except Exception:
                # No endpoint, credential, historical metadata or SQL in logs.
                print("projection synchronization unavailable",flush=True)
                if args.once:return 1
            if args.once:return 0
            stop.wait(5)
    finally:store.close()
    return 0
if __name__=="__main__":raise SystemExit(main())
