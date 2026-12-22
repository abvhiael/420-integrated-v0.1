"""Publish only the already-qualified RM16 static distribution; no runtime or DNS replacement."""
import os,json,urllib.request,urllib.error,urllib.parse,subprocess,pathlib,hashlib,time,tempfile,shutil
ROOT=pathlib.Path("web/doobr/dist")
CANDIDATE="7d7c37d429f38c81b2cbf626fa9b9d25335e886e"
DOMAIN="doobr.420integrated.org"
ZONE="420integrated.org"
out={"candidate":CANDIDATE,"domain":DOMAIN,"status":"PUBLICATION_PENDING","privateRoutesDenied":False}
def record():
    pathlib.Path("rm16-publication.json").write_text(json.dumps(out,indent=2)+"\n")
def fail(msg):
    out["blocker"]=msg
    record()
    raise SystemExit("RM16_PUBLICATION_BLOCKED: "+msg)
token=os.environ.get("CLOUDFLARE_API_TOKEN","").strip()
account=os.environ.get("CLOUDFLARE_ACCOUNT_ID","").strip()
if not token or len(account)!=32 or any(c not in "0123456789abcdefABCDEF" for c in account) or any(c.isspace() for c in token):
    fail("Cloudflare credentials absent or malformed")
os.environ["CLOUDFLARE_API_TOKEN"]=token
os.environ["CLOUDFLARE_ACCOUNT_ID"]=account
DNS_TOKEN=os.environ.get("CLOUDFLARE_DNS_API_TOKEN","").strip() or token
if any(c.isspace() for c in DNS_TOKEN):fail("malformed DNS credential")
API="https://api.cloudflare.com/client/v4"
PAGES=f"/accounts/{account}/pages/projects"
class CFError(Exception):
    def __init__(self,code,operation):self.code=code;super().__init__(f"{operation} HTTP {code}")
def api(path,method="GET",data=None):
    headers={"Authorization":"Bearer "+(DNS_TOKEN if path.startswith("/zones") else token),"Content-Type":"application/json"}
    body=json.dumps(data).encode() if data is not None else None
    try:
        with urllib.request.urlopen(urllib.request.Request(API+path,data=body,headers=headers,method=method),timeout=30) as r:
            j=json.load(r)
    except urllib.error.HTTPError as e:
        raise CFError(e.code,method+" Cloudflare API") from None
    if not j.get("success"):raise CFError("unsuccessful",method+" Cloudflare API")
    return j
def list_all(path):
    rows=[]
    size=10 if path==PAGES else 100
    for page in range(1,101):
        q=path+("&" if "?" in path else "?")+f"per_page={size}&page={page}"
        j=api(q);batch=j["result"];rows.extend(batch)
        info=j.get("result_info") or {}
        if len(batch)<size or page>=(info.get("total_pages") or 101):return rows
    fail("project or DNS inventory exceeded bounded pagination")
# Resolve the one existing, previously provisioned project by its exact API resource.
# The list response is not the authoritative source for production deployment metadata.
try:
    project=api(PAGES+"/doobr")["result"]
except CFError as e:fail("exact DOOBr Pages project lookup failed: "+str(e))
if project.get("name")!="doobr":
    fail("exact project identity mismatch")
# DNS inspection precedes any canonical hostname changes. Never replace a record.
zone=None;records=None;dns_issue=None
try:
    zones=list_all("/zones?"+urllib.parse.urlencode({"name":ZONE}))
    exact=[z for z in zones if z.get("name")==ZONE]
    zones=[z for z in exact if z.get("status")=="active"]
    out["zoneDiscovery"]={"exactMatches":len(exact),"activeMatches":len(zones),"statuses":sorted({str(z.get("status")) for z in exact}),"separateDnsCredential":DNS_TOKEN!=token}
    record()
    print("RM16_ZONE_DISCOVERY",out["zoneDiscovery"])
    if len(zones)==1:
        zone=zones[0]["id"]
        records=list_all(f"/zones/{zone}/dns_records?"+urllib.parse.urlencode({"name":DOMAIN}))
        records=[r for r in records if r.get("name")==DOMAIN]
    else:dns_issue="canonical DNS zone not uniquely visible as active to authorized DNS credential"
except CFError as e:
    dns_issue="canonical DNS inspection unavailable: "+str(e)
    out["zoneDiscovery"]={"error":str(e),"separateDnsCredential":DNS_TOKEN!=token};record()
name=project.get("name");host=project.get("subdomain")
canonical=project.get("canonical_deployment") or {}
source=project.get("source") or {}
metadata=(canonical.get("deployment_trigger") or {}).get("metadata") or {}
out.update(project=name,pagesHost=host,projectCreated=False,projectValidation={
    "productionBranch":project.get("production_branch"),
    "projectUsesFunctions":project.get("uses_functions"),
    "canonicalUsesFunctions":canonical.get("uses_functions"),
    "canonicalEnvironment":canonical.get("environment"),
    "canonicalCommit":metadata.get("commit_hash"),
    "gitIntegration":bool(source),
    "automaticProductionDeployments":(source.get("config") or {}).get("production_deployments_enabled"),
    "canonicalDomainListed":DOMAIN in (project.get("domains") or [])
})
record()
print("RM16_PROJECT_METADATA",out["projectValidation"],"host",host)
if name!="doobr" or host!="doobr.pages.dev":
    fail("exact DOOBr project/Pages hostname mismatch")
if project.get("production_branch")!="main" or canonical.get("environment")!="production":
    fail("canonical deployment is not verified main production")
if metadata.get("commit_hash")!=CANDIDATE:
    fail("canonical commit differs from qualified release; no deployment overwritten")
# Previous log 158029390987 proves Wrangler compiled and uploaded the monorepo's
# root functions/travel tree. A clean directory outside the checkout is required.
out["initialFunctionsMetadata"]={"project":project.get("uses_functions"),"canonical":canonical.get("uses_functions")}
record()
print("RM16_PAGES_TARGET",name,host)
assert (ROOT/"404.html").is_file() and (ROOT/"_headers").is_file() and not (ROOT/"private").exists()
manifest={}
for line in pathlib.Path("rm16-evidence/dist-SHA256SUMS").read_text().splitlines():
    h,n=line.split(maxsplit=1);n=n.removeprefix("./");manifest[n]=h
assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob("*") if p.is_file()}
for n,h in manifest.items():assert hashlib.sha256((ROOT/n).read_bytes()).hexdigest()==h,n
def request(host,path,method="GET"):
    url="https://"+host+path
    with urllib.request.urlopen(urllib.request.Request(url,headers={"User-Agent":"DOOBr-RM16-qualification","Cache-Control":"no-cache"},method=method,data=b"{}" if method=="POST" else None),timeout=20) as r:
        if urllib.parse.urlparse(r.geturl()).hostname!=host:raise ValueError("unexpected cross-host redirect")
        return r.read(),r.headers
routes={"/":"index.html","/coverage":"coverage.html","/consumer":"consumer.html","/courier":"courier.html","/retailer":"retailer.html","/operations":"operations.html","/styles.css":"styles.css","/status-ui.mjs":"status-ui.mjs","/assets/doobr-logo-480.png":"assets/doobr-logo-480.png"}
denials=["/private/","/private/client.mjs","/private/v1/client","/checkout","/orders","/payment","/travel/api/v1/events","/travel/api/v1/places","/travel/_travel-public.js"]
expected={"x-content-type-options":"nosniff","x-frame-options":"DENY","referrer-policy":"no-referrer","permissions-policy":"geolocation=()","strict-transport-security":"max-age=","cache-control":"no-store"}
csp=["default-src 'none'","script-src 'self'","style-src 'self'","img-src 'self'","connect-src 'none'","form-action 'none'","frame-ancestors 'none'","object-src 'none'","base-uri 'none'","worker-src 'none'"]
def verify(host):
    for path,file in routes.items():
        raw,h=request(host,path)
        if hashlib.sha256(raw).hexdigest()!=manifest[file]:raise ValueError(path+" content mismatch")
        for k,v in expected.items():
            if v not in h.get(k,""):raise ValueError(path+" missing "+k)
        policies={d.strip() for d in h.get("content-security-policy","").split(";")}
        if not set(csp)<=policies:raise ValueError(path+" CSP mismatch")
    for path in denials:
        for method in ("GET","POST"):
            try:request(host,path,method);raise ValueError(path+" unexpectedly available via "+method)
            except urllib.error.HTTPError as e:
                if e.code not in ({404} if method=="GET" else {403,404,405}):raise ValueError(path+" unexpected "+method+" HTTP "+str(e.code))
def poll(host,attempts=12):
    last=""
    for i in range(attempts):
        try:verify(host);return None
        except (ValueError,urllib.error.URLError,TimeoutError) as e:
            last=str(e)
            if i+1<attempts:time.sleep(5)
    return last
def production_is_static(p):
    d=p.get("canonical_deployment") or {}
    meta=(d.get("deployment_trigger") or {}).get("metadata") or {}
    return (p.get("name")=="doobr" and p.get("subdomain")==host and p.get("production_branch")=="main"
            and d.get("environment")=="production" and d.get("branch")=="main"
            and meta.get("commit_hash")==CANDIDATE and d.get("uses_functions") is False)
if not production_is_static(project):
    # Deliberately run outside the checkout so Wrangler cannot discover repository
    # root Functions, configs, bindings, or unrelated files. Only pinned dist bytes.
    forbidden={"_worker.js","_routes.json","functions","wrangler.toml","wrangler.json","wrangler.jsonc"}
    assert not any(part in forbidden for n in manifest for part in pathlib.PurePosixPath(n).parts)
    with tempfile.TemporaryDirectory(prefix="doobr-rm16-static-",dir=os.environ.get("RUNNER_TEMP")) as tmp:
        isolated=pathlib.Path(tmp).resolve()
        checkout=pathlib.Path.cwd().resolve()
        assert not isolated.is_relative_to(checkout) and not checkout.is_relative_to(isolated)
        static=isolated/"dist"
        shutil.copytree(ROOT,static)
        assert {str(p.relative_to(static)) for p in static.rglob("*") if p.is_file()}==set(manifest)
        for n,h in manifest.items():assert hashlib.sha256((static/n).read_bytes()).hexdigest()==h,n
        assert set(p.name for p in isolated.iterdir())=={"dist"}
        command=["npx","--yes","wrangler@4.177.0","pages","deploy","dist","--project-name=doobr","--branch=main","--commit-hash="+CANDIDATE,"--commit-message=DOOBR RM16 isolated informational artifact"]
        try:
            result=subprocess.run(command,cwd=isolated,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,check=False)
        except OSError:fail("isolated Wrangler launch failed")
        # Never print credentials or arbitrary tool output into evidence.
        upload_lines=[line for line in result.stdout.splitlines() if any(k in line.lower() for k in ("uploading functions bundle","compiled worker successfully","uploading _headers","deployment complete"))]
        out["isolatedDeploy"]={"exitCode":result.returncode,"qualifiedFiles":len(manifest),"isolatedWorkingDirectory":True,"functionsBundleDetected":any("functions bundle" in l.lower() or "compiled worker" in l.lower() for l in upload_lines)}
        record()
        if result.returncode!=0 or out["isolatedDeploy"]["functionsBundleDetected"]:
            fail("isolated static deployment failed or unexpectedly compiled Functions")
    for i in range(24):
        try:project=api(PAGES+"/doobr")["result"]
        except CFError as e:fail("cannot verify isolated production metadata: "+str(e))
        if production_is_static(project):break
        if i<23:time.sleep(5)
    else:fail("Cloudflare does not yet prove isolated canonical deployment has no Functions")
    out["reusedExistingDeployment"]=False
else:out["reusedExistingDeployment"]=True
d=project["canonical_deployment"]
out["staticProduction"]={"id":d.get("id"),"branch":d.get("branch"),"environment":d.get("environment"),"usesFunctions":d.get("uses_functions"),"commit":(d.get("deployment_trigger") or {}).get("metadata",{}).get("commit_hash")}
record()
print("RM16_STATIC_DEPLOYMENT_PASS",out["staticProduction"])
problem=poll(host,12)
if problem:fail("isolated qualified Pages deployment does not match retained bytes/headers: "+problem)
out["pagesHostVerified"]=True
out["privateRoutesDenied"]=True
out["status"]="PAGES_HOST_PASS_CANONICAL_PENDING"
record()
print("RM16_PAGES_HOST_PASS",host)
try:
    domains=api(PAGES+"/"+name+"/domains")["result"]
except CFError as e:fail("cannot inspect canonical Pages domain association: "+str(e))
domain=next((d for d in domains if d.get("name")==DOMAIN),None)
out["domainStatus"]=domain.get("status") if domain else "ABSENT"
record()
print("RM16_DOMAIN_STATUS",out["domainStatus"])
if not domain or domain.get("status")!="active":
    if records and not (len(records)==1 and records[0].get("type")=="CNAME" and records[0].get("content","").rstrip(".")==host):
        fail("conflicting canonical DNS record; no record changed")
    if domain is None:
        if records is None:
            # Pages REST API attaches only; verify absence or exact target using public DNS before attaching.
            def dnsquery(kind):
                q=urllib.parse.urlencode({"name":DOMAIN,"type":kind})
                with urllib.request.urlopen(urllib.request.Request("https://cloudflare-dns.com/dns-query?"+q,headers={"Accept":"application/dns-json"}),timeout=15) as r:return json.load(r)
            try:
                answers={k:dnsquery(k) for k in ("CNAME","A","AAAA","MX","TXT","NS")}
            except (urllib.error.URLError,ValueError,TimeoutError):fail("public DNS conflict check unavailable; no association changed")
            cname=answers["CNAME"]
            exact_cname=[x for x in cname.get("Answer",[]) if x.get("type")==5 and x.get("name","").rstrip(".").lower()==DOMAIN]
            absent=all(v.get("Status")==3 for v in answers.values())
            matching=len(exact_cname)==1 and exact_cname[0].get("data","").rstrip(".").lower()==host.lower()
            if not absent and not matching:fail("DNS zone not visible and public DNS is not unambiguously absent or pointing to qualified Pages target; no association changed")
            out["publicDnsPreflight"]="NXDOMAIN" if absent else "MATCHING_CNAME";record()
        try:api(PAGES+"/"+name+"/domains","POST",{"name":DOMAIN})
        except CFError as e:fail("canonical domain association rejected: "+str(e))
        out["domainAssociated"]=True;record()
    # Pages REST association does not itself modify DNS. If DNS credentials cannot see
    # the zone, preserve the association and check whether the canonical host is already live.
    if dns_issue or zone is None or records is None:
        problem=poll(DOMAIN,3)
        if problem:fail((dns_issue or "canonical DNS unavailable")+"; Pages association retained; canonical HTTPS verification: "+problem)
        out.update(publicPaths=list(routes),headersVerified=list(expected)+["content-security-policy"],privateRoutesDenied=True,status="PASS_INFORMATIONAL_ONLY")
        out.pop("blocker",None);record();print("RM16_PUBLICATION_PASS",DOMAIN,CANDIDATE);raise SystemExit(0)
    # Re-read to avoid overwriting a concurrently provisioned DNS record.
    try:current=list_all(f"/zones/{zone}/dns_records?"+urllib.parse.urlencode({"name":DOMAIN}))
    except CFError as e:fail("canonical DNS recheck failed: "+str(e))
    current=[r for r in current if r.get("name")==DOMAIN]
    if not current:
        try:api(f"/zones/{zone}/dns_records","POST",{"type":"CNAME","name":DOMAIN,"content":host,"proxied":True,"ttl":1})
        except CFError as e:fail("canonical CNAME creation rejected: "+str(e))
        out["dnsCreated"]=True;record()
    elif not (len(current)==1 and current[0].get("type")=="CNAME" and current[0].get("content","").rstrip(".")==host):
        fail("canonical DNS changed concurrently; no record replaced")
    else:out["dnsCreated"]=False
problem=poll(DOMAIN,24)
if problem:fail("canonical domain not independently verified: "+problem)
out.update(publicPaths=list(routes),headersVerified=list(expected)+["content-security-policy"],privateRoutesDenied=True,status="PASS_INFORMATIONAL_ONLY")
out.pop("blocker",None)
record()
print("RM16_PUBLICATION_PASS",DOMAIN,CANDIDATE)
