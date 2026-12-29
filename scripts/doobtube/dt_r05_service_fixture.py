"""Isolated CI launcher: exercise the real DT-R05 Service with signed loopback owner fixtures.

Not a deployment entrypoint. Production ServiceConfig.load never permits
loopback owner pins. This harness only accepts the existing nonproduction test
descriptor, and uses the actual production listener, middleware and adapters.
"""
import argparse
import os
import signal
import threading
from doobtube.api import Backend,RuntimeConfig
from doobtube.integrations.discovery import Discovery
from doobtube.integrations.native import NativeRuntime
from doobtube.ops.config import NonProductionConfig
from doobtube.ops.service import Service,ServiceConfig,secret
from doobtube.security.edge import EdgeAuthority

def main():
    p=argparse.ArgumentParser();p.add_argument("--config",required=True);a=p.parse_args()
    c=NonProductionConfig.load(a.config);d=c.native_discovery
    if c.host!="127.0.0.1" or c.network!="testnet" or not c.auth_edge or d.get("allowLoopback") is not True or any(v["address"]!="127.0.0.1" for v in d["pins"].values()):raise ValueError("isolated owner fixtures only")
    cfg=ServiceConfig(c.host,c.port,c.chain_id,c.network,c.database_path,c.web_root,{},"operator:ci",12,12,15)
    native=NativeRuntime(Discovery(d["manifest"],d["publicKey"],d["publicKeySha256"],c.chain_id,c.network,d["pins"],allow_loopback=True),gateway_configured=True)
    edge=EdgeAuthority(secret("DOOBTUBE_EDGE_KEY"),c.chain_id,c.network)
    backend=Backend(RuntimeConfig(c.chain_id,c.network,c.database_path),native_runtime=native)
    service=Service(cfg,backend,edge,b"o"*32)
    stop=threading.Event()
    for sig in (signal.SIGTERM,signal.SIGINT):signal.signal(sig,lambda *_:stop.set())
    t=threading.Thread(target=service.serve_forever,kwargs={"poll_interval":.05});t.start()
    try:
        while t.is_alive() and not stop.wait(.1):pass
    finally:
        service.drain();t.join()

if __name__=="__main__":main()
