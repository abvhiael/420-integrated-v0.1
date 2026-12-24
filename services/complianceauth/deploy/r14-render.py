#!/usr/bin/env python3
"""Render an inert, scoped testnet deployment bundle. No deployment or activation."""
import argparse, ipaddress, json, pathlib, re, sys

def unique(pairs):
    d={}
    for k,v in pairs:
        if k in d: raise ValueError("duplicate field")
        d[k]=v
    return d

def load(path):
    raw=pathlib.Path(path).read_bytes()
    if len(raw)>65536: raise ValueError("manifest too large")
    return json.loads(raw,object_pairs_hook=unique)

def exact(d, fields):
    if not isinstance(d,dict) or set(d)!=set(fields): raise ValueError("unexpected or missing fields")

def name(v):
    if not isinstance(v,str) or not re.fullmatch(r"[a-z0-9](?:[a-z0-9-]{0,51}[a-z0-9])?",v): raise ValueError("invalid resource name")
    return v

def sha(v):
    if not isinstance(v,str) or not re.fullmatch(r"[0-9a-f]{64}",v): raise ValueError("invalid digest")
    return v

def image(v):
    if not isinstance(v,str) or not re.fullmatch(r"[a-z0-9][a-z0-9./:_-]*@sha256:[0-9a-f]{64}",v) or "/" not in v.split("@")[0]: raise ValueError("immutable registry reference required")
    return v

def cidrs(values):
    if not isinstance(values,list) or not 1<=len(values)<=32: raise ValueError("bounded explicit networks required")
    nets=[]
    for value in values:
        n=ipaddress.ip_network(value,strict=True)
        if n.prefixlen<(24 if n.version==4 else 64) or n.is_unspecified or n.is_multicast or n.is_loopback or n.is_link_local: raise ValueError("network too broad or unsafe")
        if str(n) in nets: raise ValueError("duplicate CIDR")
        nets.append(str(n))
    return nets

def rule(values,port,protocol="TCP",direction="to"):
    return {direction:[{"ipBlock":{"cidr":n}} for n in cidrs(values)],"ports":[{"protocol":protocol,"port":port}]}

def render(m):
    exact(m,["schema","environment","release_enabled","implementation_sha","migration_inventory_sha256","runtime_image","maintenance_image","namespace","runtime_secret_provider","monitor_secret_provider","history_claim","networks","approval_reference"])
    if m["schema"]!="420compliance-release/v1" or m["environment"]!="testnet" or m["release_enabled"] is not False: raise ValueError("testnet preparation only")
    if not isinstance(m["implementation_sha"],str) or not re.fullmatch(r"[0-9a-f]{40}",m["implementation_sha"]): raise ValueError("exact implementation SHA required")
    sha(m["migration_inventory_sha256"])
    runtime=image(m["runtime_image"]); maintenance=image(m["maintenance_image"])
    if runtime.split("@")[1]==maintenance.split("@")[1]: raise ValueError("separate maintenance image required")
    ns=name(m["namespace"])
    if not ns.startswith("compliance-testnet-"): raise ValueError("isolated namespace required")
    approved=m["approval_reference"]
    if not isinstance(approved,str) or not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._/-]{2,95}",approved): raise ValueError("approved infrastructure reference required")
    n=m["networks"];exact(n,["ingress","dns","managed_authority_sources","application_database","recovery_database"])
    for v in n.values(): cidrs(v)
    if any(ipaddress.ip_network(a).overlaps(ipaddress.ip_network(b)) for a in n["application_database"] for b in n["recovery_database"] if ipaddress.ip_network(a).version==ipaddress.ip_network(b).version): raise ValueError("separate recovery network required")
    if name(m["runtime_secret_provider"])==name(m["monitor_secret_provider"]): raise ValueError("separate monitoring credential projection")
    labels={"app":"420compliance","component":"runtime"}
    mon={"app":"420compliance","component":"monitor"}
    def meta(nm,lab=None): return {"name":nm,"namespace":ns,**({"labels":lab} if lab else {})}
    def secret(provider):return {"name":"protected","csi":{"driver":"secrets-store.csi.k8s.io","readOnly":True,"volumeAttributes":{"secretProviderClass":name(provider)}}}
    security={"runAsNonRoot":True,"runAsUser":65532,"runAsGroup":65532,"seccompProfile":{"type":"RuntimeDefault"}}
    container_security={"allowPrivilegeEscalation":False,"readOnlyRootFilesystem":True,"capabilities":{"drop":["ALL"]}}
    mount={"name":"protected","mountPath":"/run/compliance","readOnly":True}
    def probe(kind):return {"exec":{"command":["/420compliance","-config","/run/compliance/runtime.json","-probe",kind,"-probe-ca","/run/compliance/server-ca.crt"]},"timeoutSeconds":13,"periodSeconds":15,"failureThreshold":3}
    r={"name":"runtime","image":runtime,"imagePullPolicy":"IfNotPresent","args":["-config","/run/compliance/runtime.json"],"ports":[{"name":"tls","containerPort":8443}],"securityContext":container_security,"volumeMounts":[mount,{"name":"history","mountPath":"/var/lib/compliance/history"}],"resources":{"requests":{"cpu":"500m","memory":"512Mi"},"limits":{"cpu":"2","memory":"1Gi"}},"startupProbe":{**probe("live"),"failureThreshold":8},"livenessProbe":probe("live"),"readinessProbe":probe("ready")}
    pod={"automountServiceAccountToken":False,"securityContext":security,"terminationGracePeriodSeconds":75,"containers":[r],"volumes":[secret(m["runtime_secret_provider"]),{"name":"history","persistentVolumeClaim":{"claimName":name(m["history_claim"])}}]}
    deploy={"apiVersion":"apps/v1","kind":"Deployment","metadata":meta("compliance-runtime"),"spec":{"replicas":0,"strategy":{"type":"Recreate"},"selector":{"matchLabels":labels},"template":{"metadata":{"labels":labels},"spec":pod}}}
    svc={"apiVersion":"v1","kind":"Service","metadata":meta("compliance-runtime"),"spec":{"type":"ClusterIP","selector":labels,"ports":[{"name":"tls","port":8443,"targetPort":"tls"}]}}
    def policy(nm,lab,ingress,egress):return {"apiVersion":"networking.k8s.io/v1","kind":"NetworkPolicy","metadata":meta(nm),"spec":{"podSelector":{"matchLabels":lab},"policyTypes":["Ingress","Egress"],"ingress":ingress,"egress":egress}}
    dns=[rule(n["dns"],53,"UDP"),rule(n["dns"],53)]
    runtime_net=policy("runtime-allowlist",labels,[rule(n["ingress"],8443,direction="from")],dns+[rule(n["managed_authority_sources"],443),rule(n["application_database"],5432),rule(n["recovery_database"],5432)])
    monitor_net=policy("monitor-allowlist",mon,[],dns+[rule(n["application_database"],5432)])
    default=policy("default-deny",{},[],[])
    mc={"name":"monitor","image":maintenance,"args":["monitor","/run/compliance/monitor.json"],"securityContext":container_security,"volumeMounts":[mount],"resources":{"requests":{"cpu":"100m","memory":"64Mi"},"limits":{"cpu":"500m","memory":"256Mi"}}}
    cron={"apiVersion":"batch/v1","kind":"CronJob","metadata":meta("compliance-monitor"),"spec":{"schedule":"*/2 * * * *","suspend":True,"concurrencyPolicy":"Forbid","successfulJobsHistoryLimit":1,"failedJobsHistoryLimit":3,"jobTemplate":{"spec":{"backoffLimit":0,"activeDeadlineSeconds":60,"template":{"metadata":{"labels":mon},"spec":{"restartPolicy":"Never","automountServiceAccountToken":False,"securityContext":security,"containers":[mc],"volumes":[secret(m["monitor_secret_provider"])]}}}}}}
    return {"apiVersion":"v1","kind":"List","items":[default,runtime_net,monitor_net,svc,deploy,cron]}

def main():
    p=argparse.ArgumentParser();p.add_argument("manifest");p.add_argument("output");a=p.parse_args()
    try:
        output=render(load(a.manifest))
        with open(a.output,"x",encoding="utf-8") as f: json.dump(output,f,indent=2);f.write("\n")
    except (ValueError,TypeError,KeyError,OSError) as e:
        print("deployment manifest refused",file=sys.stderr);return 1
    return 0

if __name__=="__main__": sys.exit(main())
