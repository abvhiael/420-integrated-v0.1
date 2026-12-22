import os,json,urllib.request,urllib.error,subprocess,pathlib,hashlib,time
# Only an existing explicitly named informational Pages project may be published.
token=os.environ.get("CLOUDFLARE_API_TOKEN","").strip()
account=os.environ.get("CLOUDFLARE_ACCOUNT_ID","").strip()
if not token or not account:raise SystemExit("RM16_PUBLICATION_BLOCKED: configured Cloudflare credential absent")
if len(account)!=32 or any(c not in "0123456789abcdefABCDEF" for c in account) or any(c.isspace() for c in token):raise SystemExit("RM16_PUBLICATION_BLOCKED: malformed Cloudflare credential")
api=f"https://api.cloudflare.com/client/v4/accounts/{account}/pages/projects/doobr"
def get(url):
    try:
        with urllib.request.urlopen(urllib.request.Request(url,headers={"Authorization":"Bearer "+token}),timeout=30) as r: data=json.load(r)
    except urllib.error.HTTPError as e:raise SystemExit(f"RM16_PUBLICATION_BLOCKED: Cloudflare project lookup HTTP {e.code}")
    if not data.get("success"):raise SystemExit("RM16_PUBLICATION_BLOCKED: Cloudflare project lookup failed")
    return data["result"]
project=get(api)
if project.get("name")!="doobr" or project.get("production_branch")!="main":raise SystemExit("RM16_PUBLICATION_BLOCKED: existing project or production branch does not match")
domain="doobr.420integrated.org"
domains=get(api+"/domains")
if not any(x.get("name")==domain and x.get("status")=="active" for x in domains):raise SystemExit("RM16_PUBLICATION_BLOCKED: canonical public domain is not active on existing project")
root=pathlib.Path("web/doobr/dist")
assert (root/"404.html").is_file() and (root/"_headers").is_file() and not (root/"private").exists()
os.environ["CLOUDFLARE_API_TOKEN"]=token
os.environ["CLOUDFLARE_ACCOUNT_ID"]=account
subprocess.run(["npx","--yes","wrangler@4","pages","deploy",str(root),"--project-name=doobr","--branch=main","--commit-hash="+os.environ["GITHUB_SHA"],"--commit-message=DOOBR RM16 informational-only publication"],check=True)
paths=["/","/coverage","/consumer.html","/courier.html","/retailer.html","/operations.html","/styles.css","/status-ui.mjs","/assets/doobr-logo-480.png"]
expected={"content-security-policy":"connect-src 'none'","x-content-type-options":"nosniff","x-frame-options":"DENY","referrer-policy":"no-referrer","permissions-policy":"geolocation=()","strict-transport-security":"max-age="}
def verify():
    for p in paths:
        with urllib.request.urlopen("https://"+domain+p,timeout=20) as r:
            if r.geturl().split("/")[2]!=domain:raise ValueError("unexpected redirect")
            b=r.read()
            for k,v in expected.items():
                if v not in r.headers.get(k,""):raise ValueError(p+" missing "+k)
            file="index.html" if p in ("/","/coverage") else p.lstrip("/")
            if p.endswith(".png") or p.endswith(".css") or p.endswith(".mjs"):
                if b!=(root/file).read_bytes():raise ValueError(p+" content mismatch")
            elif b"Information only" not in b or b"Pre-testnet" not in b:raise ValueError(p+" missing safe status")
    for p in ["/private/","/private/client.mjs","/private/v1/client","/checkout","/orders","/payment"]:
        try:
            urllib.request.urlopen("https://"+domain+p,timeout=20)
            raise ValueError(p+" unexpectedly available")
        except urllib.error.HTTPError as e:
            if e.code!=404:raise ValueError(p+" unexpected HTTP "+str(e.code))
for i in range(12):
    try:
        verify()
        break
    except (ValueError,urllib.error.URLError) as e:
        if i==11:raise
        time.sleep(5)
out={"domain":domain,"candidate":os.environ["GITHUB_SHA"],"publicPaths":paths,"headersVerified":list(expected),"privateRoutesDenied":True,"status":"PASS_INFORMATIONAL_ONLY"}
pathlib.Path("rm16-publication.json").write_text(json.dumps(out,indent=2)+"\n")
print("RM16_PUBLICATION_PASS",domain,os.environ["GITHUB_SHA"])
