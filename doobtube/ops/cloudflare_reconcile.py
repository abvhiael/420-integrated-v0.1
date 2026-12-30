"""Scoped Cloudflare Builds reconciliation. Never print credentials or raw logs."""
import argparse,json,os,re,urllib.request,urllib.error
from pathlib import Path

ACCOUNT="62684286fa42d945b61754a5a7a8fe93"
WORKER="doobtube"
BUILDS=("cf828fad-b90f-4eb0-a730-9c30f986cfba","21f57e81-5f19-49fd-b41e-65430f14c0c5","0c0b1f32-c44b-4ca4-8657-81479187b80b")
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):return None

def reconcile(policy,apply=False):
    token=os.environ.get("CLOUDFLARE_API_TOKEN","")
    account=os.environ.get("CLOUDFLARE_ACCOUNT_ID","")
    report={"schema":"doobtube-cloudflare-reconciliation-v1","worker":WORKER,"settings_verified":False,"settings_changed":False,"traffic_activated":False,"historical_log_classifications":[]}
    if not token or not account:
        return {**report,"status":"BLOCKED_NO_REPOSITORY_CLOUDFLARE_CREDENTIAL"}
    if account.lower()!=ACCOUNT or not re.fullmatch(r"[A-Za-z0-9_-]+",token):
        return {**report,"status":"BLOCKED_ACCOUNT_OR_CREDENTIAL_MISMATCH"}
    opener=urllib.request.build_opener(NoRedirect())
    def api(suffix,method="GET",body=None):
        req=urllib.request.Request("https://api.cloudflare.com/client/v4/accounts/"+ACCOUNT+suffix,method=method,data=None if body is None else json.dumps(body).encode(),headers={"Authorization":"Bearer "+token,"Content-Type":"application/json"})
        try:
            with opener.open(req,timeout=12) as res:
                value=json.loads(res.read(2<<20))
                return (res.status,value.get("result") if value.get("success") is True else None)
        except urllib.error.HTTPError as e:return e.code,None
        except (OSError,ValueError):return 0,None
    code,scripts=api("/workers/scripts")
    if code!=200 or not isinstance(scripts,list):return {**report,"status":"BLOCKED_WORKERS_READ","http_status":code}
    found=[s for s in scripts if s.get("id")==WORKER]
    if len(found)!=1 or not re.fullmatch(r"[0-9a-f]{32}",str(found[0].get("tag",""))):return {**report,"status":"BLOCKED_WORKER_IDENTITY"}
    path="/builds/workers/"+found[0]["tag"]
    code,current=api(path)
    if code!=200 or not isinstance(current,dict):return {**report,"status":"BLOCKED_BUILDS_CONFIGURATION_READ","http_status":code}
    repo=current.get("git_repository") or {}
    if repo.get("provider_type")!="github" or str(repo.get("provider_account_name","")).lower()!="abvhiael" or repo.get("repo_name")!="420-integrated-v0.1" or repo.get("branch")!="main":return {**report,"status":"BLOCKED_REPOSITORY_IDENTITY"}
    desired=policy["production_settings"]
    # Compare only non-secret build settings; never archive raw environment values.
    def matches(config):
        actual=config.get("production_settings") or {}
        return all(actual.get(k)==desired[k] for k in ("root_directory","build_command","deploy_command","path_includes","path_excludes")) and (actual.get("environment_variables") or {}).get("NODE_VERSION",{}).get("value")==desired["environment_variables"]["NODE_VERSION"]["value"] and config.get("previews_enabled") is False
    report["settings_verified"]=matches(current)
    report["root_directory_matches"]=current.get("production_settings",{}).get("root_directory")==desired["root_directory"]
    report["watch_paths_match"]=current.get("production_settings",{}).get("path_includes")==desired["path_includes"]
    for build in BUILDS:
        c,logs=api("/builds/builds/"+build+"/logs")
        raw=json.dumps(logs or "").lower()
        categories=[label for label,pattern in (("missing_entrypoint",r"missing entry.point|no entry.point"),("missing_wrangler_configuration",r"no wrangler|wrangler.*not found"),("missing_package_or_root",r"package.json.*not found|enoent.*package.json"),("node_version",r"unsupported node|node.js version"),("dependency_install",r"npm err|npm error")) if re.search(pattern,raw)]
        report["historical_log_classifications"].append({"build":build,"http_status":c,"classifications":categories})
    if apply and not report["settings_verified"]:
        code,_=api(path,"PATCH",{"production_settings":desired,"previews_enabled":False})
        if code not in (200,201):return {**report,"status":"BLOCKED_BUILDS_CONFIGURATION_WRITE","http_status":code}
        code,current=api(path)
        report["settings_changed"]=True
        report["settings_verified"]=code==200 and isinstance(current,dict) and matches(current)
    report["status"]="VERIFIED_UPLOAD_ONLY_SETTINGS" if report["settings_verified"] else "SETTINGS_DIFFER_OR_READBACK_UNVERIFIED"
    return report

def main():
    p=argparse.ArgumentParser();p.add_argument("--apply",action="store_true");p.add_argument("--output",required=True);a=p.parse_args()
    policy=json.loads((Path(__file__).resolve().parents[1]/"deploy/cloudflare-build.example.json").read_text())
    report=reconcile(policy,a.apply)
    Path(a.output).write_text(json.dumps(report,indent=2)+"\n")
    print(json.dumps(report))
if __name__=="__main__":main()
