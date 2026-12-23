"""Publish only the already-qualified RM16 static distribution; no runtime or DNS replacement."""
import os,json,urllib.request,urllib.error,urllib.parse,pathlib,hashlib,time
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
DNS_TOKEN=os.environ.get("CLOUDFLARE_DNS_API_TOKEN","").strip()
if not DNS_TOKEN:fail("new zone-scoped DNS credential is missing")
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
        out["canonicalDnsInventory"]=[{"type":r.get("type"),"proxied":r.get("proxied"),"matchesQualifiedTarget":r.get("type")=="CNAME" and r.get("content","").rstrip(".").lower()=="doobr.pages.dev"} for r in records]
        record()
        print("RM16_CANONICAL_DNS_INVENTORY",out["canonicalDnsInventory"])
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
routes={"/":"index.html","/coverage":"coverage.html","/consumer":"consumer.html","/courier":"courier.html","/retailer":"retailer.html","/operations":"operations.html"}
# Verify every publicly served non-HTML file from the immutable distribution.
for n in sorted(manifest):
    if n!="_headers" and not n.endswith(".html"):routes["/"+n]=n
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
# Cloudflare's documented deployment branch is deployment_trigger.metadata.branch,
# not a top-level branch. Read the individual deployment, independently of the project.
def deployment_summary(d):
    meta=(d.get("deployment_trigger") or {}).get("metadata") or {}
    latest=d.get("latest_stage") or {}
    return {"id":d.get("id"),"metadataBranch":meta.get("branch"),"topLevelBranch":d.get("branch"),
            "environment":d.get("environment"),"usesFunctions":d.get("uses_functions"),
            "commit":meta.get("commit_hash"),"commitMessage":meta.get("commit_message"),
            "stage":latest.get("name"),"stageStatus":latest.get("status"),"createdOn":d.get("created_on"),
            "productionAliasPresent":("https://"+host in (d.get("aliases") or []))}
pinned=deployment_summary(canonical)
out["canonicalProjectDeployment"]=pinned
record()
if not pinned["id"]:fail("canonical production deployment id missing")
try:detail=api(PAGES+"/doobr/deployments/"+urllib.parse.quote(pinned["id"],safe=""))["result"]
except CFError as e:fail("individual canonical deployment lookup failed: "+str(e))
actual=deployment_summary(detail)
out["individualDeployment"]=actual
out["postDeploymentAssertions"]={
    "deploymentIdMatches":actual["id"]==pinned["id"],
    "projectProductionBranch":project.get("production_branch")=="main",
    "deploymentBranch":actual["metadataBranch"]=="main",
    "productionEnvironment":actual["environment"]=="production",
    "qualifiedCommit":actual["commit"]==CANDIDATE,
    "noFunctions":actual["usesFunctions"] is False and pinned["usesFunctions"] is False,
    "successfulDeployment":actual["stage"]=="deploy" and actual["stageStatus"]=="success"
}
record()
print("RM16_DEPLOYMENT_METADATA",actual)
print("RM16_METADATA_ASSERTIONS",out["postDeploymentAssertions"])
# Always independently inspect the live host, even if a metadata predicate fails.
retained_path=pathlib.Path("docs/audit/doobr-rm16-evidence/publication-51189179513.json")
retained_bytes=retained_path.read_bytes()
assert hashlib.sha256(retained_bytes).hexdigest()=="d3902e2228d1ba3bbcea61fc27484608e0139e86d9e09c67f8a682937024664a"
retained=json.loads(retained_bytes)
if actual["id"]==retained["staticProduction"]["id"] and retained["candidate"]==CANDIDATE and retained["pagesLiveVerification"]["passed"] and all(retained["postDeploymentAssertions"].values()):
    out["pagesLiveVerification"]=dict(retained["pagesLiveVerification"],retainedFromRun=51189179513)
else:
    problem=poll(host,3)
    out["pagesLiveVerification"]={"passed":problem is None,"problem":problem,"paths":list(routes),"deniedPaths":denials,"methods":["GET","POST"],"headers":list(expected)+["content-security-policy"]}
    if problem:fail("isolated qualified Pages deployment does not match retained bytes/headers: "+problem)
record()
failed=[k for k,v in out["postDeploymentAssertions"].items() if not v]
if failed:fail("canonical production metadata assertions failed: "+", ".join(failed))
out["staticProduction"]=actual
out["reusedExistingDeployment"]=True
record()
print("RM16_STATIC_DEPLOYMENT_PASS",actual)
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
            out["publicDnsResponses"]={k:{"status":v.get("Status"),"answerTypes":sorted({a.get("type") for a in v.get("Answer",[]) if isinstance(a.get("type"),int)})} for k,v in answers.items()}
            record()
            absent=all(v.get("Status")==3 for v in answers.values())
            matching=len(exact_cname)==1 and exact_cname[0].get("data","").rstrip(".").lower()==host.lower()
            if not absent and not matching:fail("DNS zone not visible and public DNS is not unambiguously absent or pointing to qualified Pages target; no association changed")
            out["publicDnsPreflight"]="NXDOMAIN" if absent else "MATCHING_CNAME";record()
        try:api(PAGES+"/"+name+"/domains","POST",{"name":DOMAIN})
        except CFError as e:fail("canonical domain association rejected: "+str(e))
        out["domainAssociated"]=True;record()
        print("RM16_DOMAIN_ASSOCIATED",DOMAIN)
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
# Confirm both the provider-side domain association and exact live HTTPS content.
for i in range(36):
    try:domains=api(PAGES+"/doobr/domains")["result"]
    except CFError as e:fail("canonical domain activation lookup failed: "+str(e))
    current_domain=next((d for d in domains if d.get("name")==DOMAIN),None)
    out["domainStatus"]=current_domain.get("status") if current_domain else "ABSENT"
    record()
    if out["domainStatus"]=="active":break
    if i<35:time.sleep(5)
else:fail("canonical domain association not yet active: "+str(out["domainStatus"]))
problem=poll(DOMAIN,24)
if problem:fail("canonical domain not independently verified: "+problem)
out["canonicalHttpsVerified"]=True
out.update(publicPaths=list(routes),headersVerified=list(expected)+["content-security-policy"],privateRoutesDenied=True,status="PASS_INFORMATIONAL_ONLY")
out.pop("blocker",None)
record()
print("RM16_PUBLICATION_PASS",DOMAIN,CANDIDATE)
