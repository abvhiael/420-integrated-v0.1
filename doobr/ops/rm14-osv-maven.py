"""Query OSV for the resolved DOOBr release Maven graph, without building the app."""
import json
import sys
import urllib.request
from pathlib import Path

ENDPOINT="https://api.osv.dev/v1/querybatch"
def query(items):
    req=urllib.request.Request(ENDPOINT,data=json.dumps({"queries":items},separators=(",",":")).encode(),
        headers={"Content-Type":"application/json","Accept":"application/json"},method="POST")
    with urllib.request.urlopen(req,timeout=30) as response:
        if response.geturl()!=ENDPOINT or response.status!=200:raise ValueError("OSV query failed")
        raw=response.read(4*1024*1024+1)
    if len(raw)>4*1024*1024:raise ValueError("OSV response bound exceeded")
    obj=json.loads(raw)
    if set(obj)!={"results"} or not isinstance(obj["results"],list) or len(obj["results"])!=len(items):
        raise ValueError("Incomplete OSV query")
    return obj["results"]

def main():
    inventory=json.loads(Path(sys.argv[1]).read_text())
    if not isinstance(inventory,list) or not 1<=len(inventory)<=1000:raise ValueError("Invalid inventory")
    seen=set();results=[]
    for row in inventory:
        if set(row)!={"name","version","ecosystem"} or row["ecosystem"]!="Maven" or not all(isinstance(v,str) and 1<=len(v)<=256 for v in row.values()):
            raise ValueError("Invalid Maven coordinate")
        key=(row["name"],row["version"])
        if key in seen:raise ValueError("Duplicate Maven coordinate")
        seen.add(key)
    for start in range(0,len(inventory),50):
        chunk=inventory[start:start+50]
        requests=[{"package":{"ecosystem":"Maven","name":row["name"]},"version":row["version"]} for row in chunk]
        for row,request,result in zip(chunk,requests,query(requests)):
            found=set();pages=0
            while True:
                if not isinstance(result,dict) or set(result)-{"vulns","next_page_token"}:raise ValueError("Invalid OSV result")
                for v in result.get("vulns",[]):
                    if not isinstance(v,dict) or not isinstance(v.get("id"),str):raise ValueError("Invalid advisory")
                    found.add(v["id"])
                token=result.get("next_page_token")
                if not token:break
                pages+=1
                if pages>10:raise ValueError("OSV pagination bound exceeded")
                result=query([dict(request,page_token=token)])[0]
            results.append(dict(row,vulnerability_ids=sorted(found)))
    report={"source":"OSV querybatch","resolved_modules":len(results),"vulnerable_modules":sum(bool(x["vulnerability_ids"]) for x in results),"results":results}
    Path(sys.argv[2]).write_text(json.dumps(report,indent=2)+"\n")
    print(json.dumps(report,sort_keys=True))
    if report["vulnerable_modules"]:raise SystemExit(1)

if __name__=="__main__":main()
