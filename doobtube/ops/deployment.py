"""Materialize and preflight only operator-supplied non-secret deployment settings."""
import argparse
import json
import os
from pathlib import Path
from urllib.parse import parse_qs,urlsplit
from doobtube.integrations.transport import strict_json
from doobtube.integrations.discovery import Discovery
from doobtube.ops.service import ServiceConfig
from doobtube.ops.telemetry import Suspension,FEATURES
from doobtube.ops.release_manifest import inventory
from doobtube.integrations.native import NativeRuntime

def read_json(path):
    with Path(path).open("rb") as f:data=f.read(65537)
    if len(data)>65536:raise ValueError("deployment input limit")
    return strict_json(data)

def materialize(inputs,config_dir,web_root,data_dir):
    keys={"schema","chainId","network","registryPublicKeySha256","pins","revisionFloors"}
    if not isinstance(inputs,dict) or set(inputs)!=keys or inputs["schema"]!="doobtube-deployment-input-v1":raise ValueError("deployment inputs schema")
    config_dir,web_root,data_dir=map(Path,(config_dir,web_root,data_dir))
    if any(not p.is_absolute() for p in (config_dir,web_root,data_dir)):raise ValueError("absolute deployment paths required")
    if not isinstance(inputs["pins"],dict) or any(not isinstance(v,dict) or set(v)!={"origin","address"} for v in inputs["pins"].values()):raise ValueError("exact non-secret pins required")
    if not isinstance(inputs["revisionFloors"],dict) or not {"420Registry","420Media"}<=set(inputs["revisionFloors"]):raise ValueError("independently admitted revision floors required")
    d={"manifest":str(config_dir/"registry.json"),"publicKey":str(config_dir/"registry-public.pem"),"publicKeySha256":inputs["registryPublicKeySha256"],"pins":inputs["pins"],"revisionFloors":inputs["revisionFloors"]}
    cfg=ServiceConfig("127.0.0.1",8420,inputs["chainId"],inputs["network"],str(data_dir/"state.sqlite"),str(web_root),d,"operator:doobtube",24,12,15,"postgresql",str(config_dir/"suspension.json"))
    cfg.validate()
    return {"schema":"doobtube-service-v1","bind":{"host":cfg.host,"port":cfg.port},"runtime":{"chainId":cfg.chain_id,"network":cfg.network,"databasePath":cfg.database_path,"webRoot":cfg.web_root,"databaseMode":cfg.database_mode},"nativeDiscovery":d,"operatorRef":cfg.operator_ref,"limits":{"connections":cfg.connections,"requestSeconds":cfg.request_seconds,"drainSeconds":cfg.drain_seconds,"suspensionFile":cfg.suspension_file}}

def verify_tls_dsn(raw):
    try:
        u=urlsplit(raw);q=parse_qs(u.query,keep_blank_values=True)
        if u.scheme not in ("postgres","postgresql") or not u.hostname or not u.username or not u.path.strip("/") or u.fragment or q.get("sslmode")!=["verify-full"] or set(q)-{"sslmode","sslrootcert","application_name","connect_timeout"} or any(len(v)!=1 for v in q.values()):raise ValueError()
    except (ValueError,TypeError):raise ValueError("deployment PostgreSQL requires verify-full TLS and isolated role") from None

def preflight(config,source,root,manifest_path,*,probe=False):
    cfg=ServiceConfig.load(config)
    if cfg.database_mode!="postgresql" or cfg.suspension_file is None:raise ValueError("production-shaped PostgreSQL and suspension configuration required")
    if Path(cfg.web_root).resolve()!=(Path(root)/"web/dist").resolve():raise ValueError("runtime web root does not match exact-source artifact")
    verify_tls_dsn(os.environ.get("DOOBTUBE_DATABASE_DSN",""))
    if read_json(manifest_path)!=inventory(root,source):raise ValueError("deployment artifact manifest mismatch")
    d=cfg.discovery
    discovery=Discovery(d["manifest"],d["publicKey"],d["publicKeySha256"],cfg.chain_id,cfg.network,d["pins"],revisions=d["revisionFloors"])
    resolved=discovery.load()
    if "420Registry" not in resolved or "420Media" not in resolved:raise ValueError("required signed owner binding unresolved")
    if not Path(cfg.suspension_file).is_file():raise ValueError("suspension state missing")
    flags=read_json(cfg.suspension_file)
    if not isinstance(flags,dict) or set(flags)!={"schema","suspended"} or flags["schema"]!="doobtube-suspension-v1" or not isinstance(flags["suspended"],list) or any(not isinstance(v,str) or v not in FEATURES for v in flags["suspended"]) or len(set(flags["suspended"]))!=len(flags["suspended"]):raise ValueError("invalid suspension state")
    if probe:
        status=NativeRuntime(discovery,gateway_configured=True).status()
        if not status["public_ready"]:raise ValueError("required live owner compatibility or capability unavailable")
    return {"schema":"doobtube-deployment-preflight-v1","sourceSha":source,"chainId":cfg.chain_id,"network":cfg.network,"configuredServices":sorted(resolved),"suspendedFeatures":sorted(Suspension(cfg.suspension_file).state()),"ownerProbe":bool(probe),"liveQualified":False}

def write_new(path,raw):
    fd=os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o640)
    try:
        with os.fdopen(fd,"wb") as f:f.write(raw);f.flush();os.fsync(f.fileno())
    except BaseException:Path(path).unlink(missing_ok=True);raise

def gateway_settings(config):
    rt=config["runtime"]
    return {"APP420_MODE":"restricted-acceptance","APP420_TLS_TERMINATION":"trusted-proxy","APP420_APP_ID":"doobtube","APP420_ORIGIN":"https://doobtube.420integrated.org","PORT":"10000","DOOBTUBE_AUTH_EDGE":"enabled","DOOBTUBE_CHAIN_ID":str(rt["chainId"]),"DOOBTUBE_NETWORK":rt["network"],"DOOBTUBE_BACKEND_URL":"http://127.0.0.1:8420","DOOBTUBE_INTROSPECTION_BIND":"127.0.0.1:8443","DOOBTUBE_INTROSPECTION_CERT":str(Path(config["nativeDiscovery"]["manifest"]).parent/"media-introspection-cert.pem"),"DOOBTUBE_INTROSPECTION_TLS_KEY":str(Path(config["nativeDiscovery"]["manifest"]).parent/"media-introspection-key.pem")}

def main():
    p=argparse.ArgumentParser();sub=p.add_subparsers(dest="command",required=True)
    m=sub.add_parser("materialize")
    for key in ("inputs","config-dir","web-root","data-dir","output"):m.add_argument("--"+key,required=True)
    m.add_argument("--gateway-output")
    v=sub.add_parser("verify")
    for key in ("config","source","root","manifest"):v.add_argument("--"+key,required=True)
    v.add_argument("--probe",action="store_true")
    a=p.parse_args()
    if a.command=="materialize":
        value=materialize(read_json(a.inputs),a.config_dir,a.web_root,a.data_dir)
        raw=(json.dumps(value,indent=2)+"\n").encode()
        if a.gateway_output and (Path(a.output).resolve()==Path(a.gateway_output).resolve() or Path(a.gateway_output).exists()):raise ValueError("gateway output must be a new file")
        settings=gateway_settings(value)
        if any(not isinstance(v,str) or any(c in v for c in "\n\r\0") for v in settings.values()):raise ValueError("invalid gateway setting")
        write_new(a.output,raw)
        if a.gateway_output:
            try:write_new(a.gateway_output,("\n".join(k+"="+v for k,v in settings.items())+"\n").encode())
            except BaseException:Path(a.output).unlink(missing_ok=True);raise
        print("Non-secret deployment runtime materialized")
    else:print(json.dumps(preflight(a.config,a.source,a.root,a.manifest,probe=a.probe),sort_keys=True))
if __name__=="__main__":
    try:main()
    except Exception:raise SystemExit("DoobTube deployment preflight rejected; inspect operator inputs privately") from None
