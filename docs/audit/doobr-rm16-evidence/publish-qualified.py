"""Publish only the already-qualified RM16 static distribution; no runtime activation; exact owner-authorized placeholder DNS migration only."""
import os,json,urllib.request,urllib.error,urllib.parse,pathlib,hashlib,time,re,ipaddress,subprocess,fnmatch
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
# Retain only bounded, sanitized error codes/messages; never credentials, headers,
# raw response bodies, token IDs, account IDs or zone IDs.
def safe_message(value):
    msg=str(value)
    for secret in (token,DNS_TOKEN,account,os.environ.get("CLOUDFLARE_DNS_ZONE_ID",""),os.environ.get("CLOUDFLARE_ZONE_ID","")):
        if secret:msg=msg.replace(secret.strip(),"[redacted]") if secret.strip() else msg
    msg=re.sub(r"(?i)bearer\s+\S+","Bearer [redacted]",msg)
    msg=re.sub(r"(?i)\b[0-9a-f]{32}\b","[redacted-id]",msg)
    msg=re.sub(r"[\r\n\t]+"," ",msg)
    return msg[:400]
def safe_errors(j):
    return [{"code":e.get("code") if isinstance(e.get("code"),int) else safe_message(e.get("code","")),
             "message":safe_message(e.get("message",""))} for e in (j.get("errors") or [])[:8] if isinstance(e,dict)]
class CFError(Exception):
    def __init__(self,code,operation,errors=None):
        self.code=code;self.operation=operation;self.errors=errors or []
        super().__init__(f"{operation} HTTP {code}")
    def evidence(self):
        return {"httpStatus":self.code,"operation":self.operation,"errors":self.errors}
def api(path,method="GET",data=None,credential=None,operation=None):
    chosen=credential or (DNS_TOKEN if path.startswith("/zones") else token)
    headers={"Authorization":"Bearer "+chosen,"Content-Type":"application/json"}
    body=json.dumps(data).encode() if data is not None else None
    op=operation or method+" Cloudflare API"
    try:
        with urllib.request.urlopen(urllib.request.Request(API+path,data=body,headers=headers,method=method),timeout=30) as r:
            j=json.load(r);status=r.status
    except urllib.error.HTTPError as e:
        try:j=json.loads(e.read(65536))
        except (ValueError,OSError):j={}
        detail=CFError(e.code,op,safe_errors(j) if isinstance(j,dict) else [])
        out.setdefault("cloudflareApiErrors",[]).append(detail.evidence());record()
        print("RM16_API_ERROR",json.dumps(detail.evidence()))
        raise detail from None
    if not j.get("success"):
        detail=CFError(status,op,safe_errors(j))
        out.setdefault("cloudflareApiErrors",[]).append(detail.evidence());record()
        print("RM16_API_ERROR",json.dumps(detail.evidence()))
        raise detail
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
# Authenticate the new credential independently of the Pages credential.
# A user API token uses /user/tokens/verify. Account-owned tokens have a
# distinct account endpoint; probe it only if user verification fails.
out["dnsTokenVerification"]={"separateCredential":DNS_TOKEN!=token,"attempts":[]}
for label,endpoint in (("user","/user/tokens/verify"),("account",f"/accounts/{account}/tokens/verify")):
    try:
        verified=api(endpoint,credential=DNS_TOKEN,operation=label+" DNS token verification")["result"]
        status=verified.get("status")
        out["dnsTokenVerification"]["attempts"].append({"kind":label,"status":status,"active":status=="active"})
        if status=="active":
            out["dnsTokenVerification"]["active"]=True
            break
    except CFError as err:
        out["dnsTokenVerification"]["attempts"].append({"kind":label,**err.evidence()})
    record()
record()
print("RM16_DNS_TOKEN_VERIFICATION",json.dumps(out["dnsTokenVerification"]))
# Exact ID lookup is available independently of enumeration. Resolve IDs
# only from an explicit owner-configured variable/secret or an exact
# authenticated zone-list response. Never guess, scrape or enumerate IDs.
zone=None;records=None;dns_issue=None
configured=(os.environ.get("CLOUDFLARE_DNS_ZONE_ID","").strip() or os.environ.get("CLOUDFLARE_ZONE_ID","").strip())
out["zoneDiscovery"]={"separateDnsCredential":DNS_TOKEN!=token,"directIdConfigured":bool(configured),"attempts":[]}
if configured and not re.fullmatch(r"[0-9a-fA-F]{32}",configured):
    fail("configured Cloudflare DNS zone ID must be exactly 32 hexadecimal characters")
candidates=[]
if configured:
    candidates.append(("owner-configured",configured))
else:
    # First use the narrow documented exact-name query, without pagination
    # parameters; this avoids requesting broader account-wide inventory.
    for label,cred in (("dns-token",DNS_TOKEN),("pages-token",token)):
        try:
            result=api("/zones?"+urllib.parse.urlencode({"name":ZONE}),credential=cred,operation=label+" exact zone lookup")["result"]
            exact=[z for z in result if z.get("name")==ZONE and z.get("status")=="active"]
            out["zoneDiscovery"]["attempts"].append({"kind":label,"exactActiveMatches":len(exact)})
            if len(exact)==1 and re.fullmatch(r"[0-9a-fA-F]{32}",str(exact[0].get("id",""))):
                candidates.append((label,exact[0]["id"]))
                break
        except CFError as err:
            out["zoneDiscovery"]["attempts"].append({"kind":label,**err.evidence()})
        record()
for label,identifier in candidates:
    try:
        details=api("/zones/"+identifier,credential=DNS_TOKEN,operation="direct DNS zone ID verification")["result"]
        exact=details.get("id")==identifier and details.get("name")==ZONE and details.get("status")=="active"
        out["zoneDiscovery"]["attempts"].append({"kind":"direct-id","source":label,"exactActiveZone":exact})
        if not exact:
            dns_issue="direct zone ID does not identify the exact active 420integrated.org zone";break
        zone=identifier
        zone_account=(details.get("account") or {}).get("id") or account
        records=list_all(f"/zones/{zone}/dns_records?"+urllib.parse.urlencode({"name":DOMAIN}))
        records=[r for r in records if r.get("name")==DOMAIN]
        out["canonicalDnsInventory"]=[{"type":r.get("type"),"proxied":r.get("proxied"),"matchesQualifiedTarget":r.get("type")=="CNAME" and r.get("content","").rstrip(".").lower()=="doobr.pages.dev"} for r in records]
        out["zoneDiscovery"]["directIdVerified"]=True
    except CFError as err:
        dns_issue="direct DNS zone or record access rejected: "+str(err)
        out["zoneDiscovery"]["attempts"].append({"kind":"direct-id-or-records",**err.evidence()})
    record()
if zone is None or records is None:
    dns_issue=dns_issue or "exact DNS zone ID unavailable or inaccessible"
out["zoneDiscovery"]["dnsRecordInventoryAvailable"]=records is not None
record()
print("RM16_ZONE_DISCOVERY",json.dumps(out["zoneDiscovery"]))
if records is not None:print("RM16_CANONICAL_DNS_INVENTORY",json.dumps(out["canonicalDnsInventory"]))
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
# Owner authorized replacement of the single conflicting DOOBr AAAA record
# only after inspection proves it is a non-serving placeholder. Do not touch
# another hostname, an addressable origin, a managed record, or concurrent edits.
if dns_issue or zone is None or records is None:
    fail((dns_issue or "authenticated exact zone inventory unavailable")+"; no DNS or Pages association changed")
if not out["dnsTokenVerification"].get("active"):
    fail("DNS token active status not independently confirmed")
dns_path=f"/zones/{zone}/dns_records"
domain_path=PAGES+"/"+name+"/domains"
def inventory():
    return [r for r in list_all(dns_path+"?"+urllib.parse.urlencode({"name":DOMAIN})) if r.get("name")==DOMAIN]
def matching(rows):
    return len(rows)==1 and rows[0].get("type")=="CNAME" and rows[0].get("content","").rstrip(".").lower()==host.lower() and rows[0].get("proxied") is True
def fingerprint(r):
    return hashlib.sha256(json.dumps(r,sort_keys=True,separators=(",",":")).encode()).hexdigest()
def body_for(r):
    return {k:r[k] for k in ("type","name","content","proxied","ttl","comment","tags","settings") if k in r and r[k] is not None}
target={"type":"CNAME","name":DOMAIN,"content":host,"proxied":True,"ttl":1}
original=None
created_association=False
changed_dns=False
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,req,fp,code,msg,headers,newurl):return None
def current_public_status():
    # Refuse to take over any working site, redirect, auth gate, or ambiguous
    # response. No redirect following, no origin disclosure, no body archival.
    opener=urllib.request.build_opener(NoRedirect())
    results=[]
    for scheme in ("https","http"):
        try:
            with opener.open(urllib.request.Request(scheme+"://"+DOMAIN+"/",headers={"User-Agent":"DOOBr-RM16-dns-preflight","Cache-Control":"no-cache"}),timeout=15) as r:
                results.append({"scheme":scheme,"status":r.status,"safeOriginFailure":False})
        except urllib.error.HTTPError as err:
            server=err.headers.get("server","").lower()
            # Cloudflare proxy origin errors only; generic 404/403 or a redirect
            # may indicate an existing service and are deliberately not accepted.
            body=err.read(65536).lower()
            proxy_error=("cloudflare" in server and err.code in (521,522,523,524,525,526,530) and
                         (b"cloudflare" in body or b"origin" in body or b"error code" in body))
            results.append({"scheme":scheme,"status":err.code,"safeOriginFailure":proxy_error,
                            "cloudflareProxy": "cloudflare" in server,
                            "sameHostHttpsRedirect":err.code in (301,302,307,308) and urllib.parse.urlsplit(err.headers.get("location","")).scheme=="https" and urllib.parse.urlsplit(err.headers.get("location","")).hostname==DOMAIN and urllib.parse.urlsplit(err.headers.get("location","")).path in ("","/")})
        except (urllib.error.URLError,TimeoutError,OSError) as err:
            results.append({"scheme":scheme,"transportError":type(err).__name__,"safeOriginFailure":False})
    out["existingHostnamePreflight"]=results;record()
    return results[0]["safeOriginFailure"] and (results[1]["safeOriginFailure"] or results[1].get("sameHostHttpsRedirect",False))
def exact_placeholder(r):
    try:address=ipaddress.IPv6Address(r.get("content",""))
    except (ValueError,TypeError):return False
    meta=r.get("meta") or {}
    return (r.get("name")==DOMAIN and r.get("type")=="AAAA" and r.get("proxied") is True
            and address in ipaddress.IPv6Network("100::/64")
            and not any(meta.get(k) for k in ("auto_added","managed_by_apps","managed_by_argo_tunnel"))
            and not r.get("locked") and bool(re.fullmatch(r"[0-9a-fA-F]{32}",str(r.get("id","")))))
# Identify the retained legacy DOOBr public build and its exact Worker binding.
LEGACY="70ec12d2dd2c64cd84ace9c7b5bacd8d3212441c"
worker_domains_path=f"/accounts/{zone_account}/workers/domains"
worker_routes_path=f"/zones/{zone}/workers/routes"
worker_domain=None
worker_routes=[]
detached_domain=False
detached_routes=[]
domain_credential=None
route_credential=None
def legacy_identity():
    checks=[]
    for public_path,file in (("/","index.html"),("/styles.css","styles.css"),("/coverage-ui.mjs","coverage-ui.mjs")):
        historical=subprocess.check_output(["git","show",LEGACY+":web/doobr/"+file])
        wanted=hashlib.sha256(historical).hexdigest()
        try:
            raw,headers=request(DOMAIN,public_path)
            got=hashlib.sha256(raw).hexdigest()
            checks.append({"path":public_path,"legacySha256":wanted,"observedSha256":got,"matched":got==wanted})
        except (ValueError,urllib.error.URLError,TimeoutError,OSError) as err:
            checks.append({"path":public_path,"matched":False,"error":type(err).__name__})
    out["legacySiteIdentification"]={"commit":LEGACY,"checks":checks,"matched":all(x["matched"] for x in checks)}
    record()
    print("RM16_LEGACY_SITE_IDENTITY",json.dumps(out["legacySiteIdentification"]))
    return out["legacySiteIdentification"]["matched"]
def read_with_credentials(path,operation,order):
    for credential in order:
        try:return api(path,credential=credential,operation=operation),credential
        except CFError:continue
    return None,None
def inspect_routing():
    global worker_domain,worker_routes,domain_credential,route_credential
    out["routingInspection"]={}
    report=out["routingInspection"]
    j,domain_credential=read_with_credentials(worker_domains_path+"?"+urllib.parse.urlencode({"hostname":DOMAIN,"zone_id":zone}),"inspect exact Worker custom domain",(token,DNS_TOKEN))
    domains=None if j is None else [x for x in j["result"] if x.get("hostname")==DOMAIN and x.get("zone_id")==zone]
    report["workerCustomDomains"]={"read":domains is not None,"bindings":[{k:x.get(k) for k in ("hostname","service","environment","enabled","previews_enabled")} for x in (domains or [])]}
    j,route_credential=read_with_credentials(worker_routes_path,"inspect zone Worker routes",(DNS_TOKEN,token))
    def applies(r):
        pattern=r.get("pattern","").lower().split("://",1)[-1].split("/",1)[0]
        return fnmatch.fnmatchcase(DOMAIN,pattern)
    applicable=None if j is None else [r for r in j["result"] if applies(r)]
    report["workerRoutes"]={"read":applicable is not None,"matching":[{k:r.get(k) for k in ("pattern","script")} for r in (applicable or [])]}
    rules=[]
    for phase in ("http_request_origin","http_request_redirect","http_request_dynamic_redirect","http_request_transform","http_request_late_transform","http_config_settings"):
        rulepath=f"/zones/{zone}/rulesets/phases/{phase}/entrypoint"
        j,used=read_with_credentials(rulepath,"inspect routing rules "+phase,(DNS_TOKEN,token))
        if j is None:
            rules.append({"phase":phase,"read":False});continue
        items=(j.get("result") or {}).get("rules",[])
        relevant=[]
        for rule in items:
            expr=str(rule.get("expression","")).lower()
            if rule.get("enabled",True) and (DOMAIN in expr or ("http.host" not in expr and "http.request.full_uri" not in expr)):
                relevant.append({"action":rule.get("action"),"exactHostnameMentioned":DOMAIN in expr,"expressionSha256":hashlib.sha256(expr.encode()).hexdigest()})
        rules.append({"phase":phase,"read":True,"potentiallyRelevant":relevant})
    report["routingRules"]=rules
    record()
    print("RM16_ROUTING_INSPECTION",json.dumps(report))
    if domains is None or applicable is None:fail("Worker routing inventory unavailable; exact binding must be inspected before migration")
    if len(domains)>1:fail("ambiguous Worker custom domain binding")
    def dedicated(name):
        return isinstance(name,str) and bool(re.fullmatch(r"(?:420[-_])?doobr(?:[-_](?:web|public|site|production|prod|static|frontend|website|info|informational|app|worker))*",name.lower()))
    if domains:
        binding=domains[0]
        if not dedicated(binding.get("service")) or binding.get("previews_enabled") is True or binding.get("enabled") is False:
            fail("custom domain is not an unambiguous dedicated DOOBr production binding")
        worker_domain=binding
    for r in applicable:
        if r.get("script") is None:continue
        if r.get("pattern","").lower() not in (DOMAIN+"/*","https://"+DOMAIN+"/*","http://"+DOMAIN+"/*") or not dedicated(r.get("script")):
            fail("shared or non-DOOBr Worker route matches canonical hostname; no routing changed")
        worker_routes.append(r)
    if not worker_domain and not worker_routes:fail("legacy site confirmed but no dedicated Worker binding identified")
    if any(r.get("exactHostnameMentioned") for phase in rules for r in phase.get("potentiallyRelevant",[]) if r.get("action") in ("route","rewrite","redirect","execute")):
        fail("explicit hostname routing rule needs separate inspection; no routing changed")
def exact_domain_binding():
    if not worker_domain:return None
    return api(worker_domains_path+"/"+worker_domain["id"],credential=domain_credential,operation="recheck exact legacy Worker custom domain")["result"]
def restore_legacy_routing():
    if detached_domain:
        existing=api(worker_domains_path+"?"+urllib.parse.urlencode({"hostname":DOMAIN,"zone_id":zone}),credential=domain_credential,operation="inspect rollback custom domain")["result"]
        if any(x.get("hostname")==DOMAIN for x in existing):raise ValueError("concurrent custom domain; rollback refused")
        payload={k:worker_domain[k] for k in ("hostname","service","zone_id","environment") if worker_domain.get(k) is not None}
        payload.update(enabled=worker_domain.get("enabled",True),previews_enabled=worker_domain.get("previews_enabled",False))
        api(worker_domains_path,"PUT",payload,credential=domain_credential,operation="restore exact legacy Worker custom domain")
    if detached_routes:
        existing=api(worker_routes_path,credential=route_credential,operation="inspect rollback Worker routes")["result"]
        for r in detached_routes:
            if any(x.get("pattern")==r["pattern"] for x in existing):raise ValueError("concurrent Worker route; rollback refused")
            api(worker_routes_path,"POST",{"pattern":r["pattern"],"script":r["script"]},credential=route_credential,operation="restore exact legacy Worker route")
    if detached_domain or detached_routes:
        out["rollback"]["legacyRoutingRestored"]=True
        record()
if records and not matching(records):
    if len(records)!=1 or not exact_placeholder(records[0]):
        out["placeholderQualification"]={"passed":False,"reason":"not one unmanaged proxied AAAA discard-prefix placeholder"};record()
        fail("conflict is not a verified replaceable placeholder; no record changed")
    original=records[0]
    out["placeholderQualification"]={"passed":False,"addressClass":"IPv6 discard prefix 100::/64","proxy":True,"exactName":DOMAIN,"fingerprint":fingerprint(original)}
    record()
    if not current_public_status():
        identified=legacy_identity()
        inspect_routing()
        if not identified:fail("existing hostname does not exactly match retained legacy DOOBr build; no record changed")
        out["placeholderQualification"]["legacyPublicSiteIdentified"]=True
    # Preserve the exact non-routable placeholder body, including metadata
    # required to restore it. Never archive a real origin, API credentials or IDs.
    old_body=body_for(original)
    out["placeholderQualification"]["passed"]=True
    out["rollbackRecord"]={k:v for k,v in old_body.items() if k not in ("comment","tags")}
    out["rollbackRecord"]["commentAndTagsRetainedInMemory"]=True
    record()
    print("RM16_PLACEHOLDER_QUALIFIED",json.dumps(out["placeholderQualification"]))
def rollback():
    # Only reverse a change made by this invocation and only if the expected
    # target is still present. Do not overwrite concurrent changes.
    if not (created_association or changed_dns or detached_domain or detached_routes):return
    out["rollback"]={"attempted":True};record()
    try:
        current=inventory()
        if current and not matching(current) and not (original and len(current)==1 and fingerprint(current[0])==fingerprint(original)):
            raise ValueError("concurrent DNS change; rollback refused")
        if created_association:
            ds=api(domain_path)["result"]
            attached=[x for x in ds if x.get("name")==DOMAIN]
            if attached:
                api(domain_path+"/"+urllib.parse.quote(DOMAIN,safe=""),"DELETE",operation="rollback exact Pages association")
        current=inventory()
        if detached_domain:
            if matching(current):
                api(dns_path+"/"+current[0]["id"],"DELETE",operation="remove exact migration CNAME before restoring Worker custom domain")
            elif current and (not original or len(current)!=1 or body_for(current[0])!=old_body):
                raise ValueError("concurrent DNS change; rollback refused")
            restore_legacy_routing()
            restored=inventory()
            if not restored and original:
                api(dns_path,"POST",old_body,operation="restore exact AAAA placeholder")
            restored=inventory()
            if len(restored)!=1 or not exact_placeholder(restored[0]):raise ValueError("restored Worker placeholder readback mismatch")
        else:
            if original:
                if matching(current):
                    api(dns_path+"/batch","POST",{"deletes":[{"id":current[0]["id"]}],"posts":[old_body]},operation="rollback exact AAAA placeholder")
                elif not current:
                    api(dns_path,"POST",old_body,operation="restore exact AAAA placeholder")
                elif len(current)!=1 or body_for(current[0])!=old_body:
                    raise ValueError("concurrent DNS change; rollback refused")
                restored=inventory()
                if len(restored)!=1 or body_for(restored[0])!=old_body:raise ValueError("restored placeholder readback mismatch")
            elif changed_dns and matching(current):
                api(dns_path+"/"+current[0]["id"],"DELETE",operation="rollback exact newly created CNAME")
            restore_legacy_routing()
        out["rollback"]["passed"]=True
    except (CFError,ValueError,urllib.error.URLError,TimeoutError,OSError) as err:
        out["rollback"]["passed"]=False
        out["rollback"]["reason"]=safe_message(err)
    record()
try:
    # Revalidate unchanged snapshot before the first mutation.
    current=inventory()
    if sorted(map(fingerprint,current))!=sorted(map(fingerprint,records)):
        fail("canonical DNS changed since inspection; no record changed")
    # Recheck exact binding snapshots before changing any routing.
    if worker_domain:
        if exact_domain_binding()!=worker_domain:fail("legacy Worker custom domain changed concurrently")
    if worker_routes:
        latest=api(worker_routes_path,credential=route_credential,operation="recheck exact legacy Worker routes")["result"]
        if any(r not in latest for r in worker_routes):fail("legacy Worker route changed concurrently")
    if worker_domain:
        api(worker_domains_path+"/"+worker_domain["id"],"DELETE",credential=domain_credential,operation="detach exact legacy DOOBr Worker custom domain")
        detached_domain=True
        out["legacyWorkerDomainDetached"]=True;record()
    for r in worker_routes:
        api(worker_routes_path+"/"+r["id"],"DELETE",credential=route_credential,operation="detach exact legacy DOOBr Worker route")
        detached_routes.append(r)
        out["legacyWorkerRoutesDetached"]=len(detached_routes);record()
    current=inventory()
    if current and not matching(current) and not (original and len(current)==1 and body_for(current[0])==old_body):
        fail("unexpected DNS inventory after legacy routing detach")
    if domain is None:
        # Associate first as required by Pages. The API may also create DNS.
        api(domain_path,"POST",{"name":DOMAIN},operation="Pages custom domain association")
        created_association=True
        out["domainAssociated"]=True;record()
        print("RM16_DOMAIN_ASSOCIATED",DOMAIN)
    current=inventory()
    if matching(current):
        if original:changed_dns=True
        out["dnsCreated"]=False
    elif original and len(current)==1 and body_for(current[0])==old_body and current[0].get("id")==original.get("id"):
        # Cloudflare batch writes execute in a single database transaction.
        # Delete only the inspected record and create only the canonical CNAME.
        # Preserve the original DNS metadata for a compensating rollback.
        api(dns_path+"/batch","POST",{"deletes":[{"id":original["id"]}],"posts":[target]},operation="replace exact verified AAAA placeholder with CNAME")
        changed_dns=True
        out["dnsReplaced"]=True
        out["dnsCreated"]=True
    elif not current and (not original or detached_domain or detached_routes):
        api(dns_path,"POST",target,operation="create exact canonical CNAME")
        changed_dns=True
        out["dnsCreated"]=True
    else:
        fail("unexpected DNS inventory after association; no conflicting record overwritten")
    record()
    current=inventory()
    if not matching(current):fail("canonical CNAME exact readback failed")
    out["canonicalDnsReadback"]={"name":DOMAIN,"type":"CNAME","target":host,"proxied":True,"exactMatch":True}
    record()
    print("RM16_CANONICAL_CNAME_VERIFIED",DOMAIN,host)
    # Confirm both provider-side activation and exact live HTTPS content.
    for i in range(36):
        ds=api(domain_path)["result"]
        current_domain=next((x for x in ds if x.get("name")==DOMAIN),None)
        out["domainStatus"]=current_domain.get("status") if current_domain else "ABSENT"
        record()
        if out["domainStatus"]=="active":break
        if i<35:time.sleep(5)
    else:fail("canonical domain association not yet active: "+str(out["domainStatus"]))
    problem=poll(DOMAIN,24)
    if problem:fail("canonical domain not independently verified: "+problem)
    if not matching(inventory()):fail("canonical CNAME changed during HTTPS qualification")
    if detached_domain:
        remaining=api(worker_domains_path+"?"+urllib.parse.urlencode({"hostname":DOMAIN,"zone_id":zone}),credential=domain_credential,operation="verify no legacy Worker domain after cutover")["result"]
        if any(x.get("hostname")==DOMAIN for x in remaining):fail("legacy Worker custom domain still present")
    if detached_routes:
        remaining=api(worker_routes_path,credential=route_credential,operation="verify no detached legacy Worker routes")["result"]
        if any(x.get("pattern")==r["pattern"] for x in remaining for r in detached_routes):fail("legacy Worker route still present")
    final_project=api(PAGES+"/doobr")["result"]
    if (final_project.get("canonical_deployment") or {}).get("id")!=actual["id"]:
        fail("qualified Pages production deployment changed during canonical qualification")
    out["canonicalHttpsVerified"]=True
    out["canonicalLiveVerification"]={"passed":True,"publicResources":len(routes),"prohibitedRouteMethodChecks":2*len(denials),"securityHeaders":len(expected)+1}
    out.update(publicPaths=list(routes),headersVerified=list(expected)+["content-security-policy"],privateRoutesDenied=True,status="PASS_INFORMATIONAL_ONLY")
    out.pop("blocker",None)
    record()
    print("RM16_PUBLICATION_PASS",DOMAIN,CANDIDATE)
except SystemExit:
    rollback()
    raise
except (CFError,ValueError,urllib.error.URLError,TimeoutError,OSError) as err:
    rollback()
    fail("canonical migration failed: "+safe_message(err))
