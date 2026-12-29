#!/usr/bin/env python3
"""Exact-source HZ-R18 final freeze verification; no live authority or secret access."""
import hashlib, json, pathlib, re, subprocess, sys, zipfile
from collections import Counter

ROOT=pathlib.Path(__file__).resolve().parents[2]
Q=ROOT/"qualification/hz-r18-freeze"
OUT=ROOT/"evidence"
OUT.mkdir(exist_ok=True)
def run(*args):
    return subprocess.check_output(args,cwd=ROOT)
def need(condition,message):
    if not condition: raise RuntimeError(message)
def j(path):
    return json.loads(path.read_text())
def sha(data):
    return hashlib.sha256(data).hexdigest()
def blob(data):
    return hashlib.sha1(b"blob "+str(len(data)).encode()+b"\0"+data).hexdigest()
def write(name,data):
    (OUT/name).write_text(json.dumps(data,indent=2)+"\n")
def bytes_at(path):
    p=ROOT/path
    if p.is_file(): return p.read_bytes()
    return run("git","show","HEAD:"+path)

def verify():
    source=run("git","rev-parse","HEAD").decode().strip()
    need(source==sys.argv[2],"wrong checkout")
    raw=run("git","ls-tree","-rz","HEAD")
    tree={}
    for row in raw.split(b"\0"):
        if row:
            meta,path=row.split(b"\t",1)
            mode,kind,h=meta.decode().split()
            if kind=="blob": tree[path.decode()]=h
    inputs=j(Q/"SOURCE-IDENTITIES.json")
    for f in inputs["sourceFiles"]: need(tree.get(f["path"])==f["sha"],"source pin "+f["path"])
    records=j(Q/"RETAINED-R01-R05.json")["records"]+j(Q/"RETAINED-R06-R17.json")["records"]
    register=j(ROOT/"docs/audit/420hz-r01/acceptance-register.json")
    need(tree["docs/audit/420hz-r01/acceptance-register.json"]==j(Q/"RETAINED-R06-R17.json")["registerBlob"],"acceptance register changed")
    for m in register["milestones"][:17]:
        need(m["status"]=="CLOSED_ON_MAIN_INTEGRATION" and any(x["id"]==m["id"] and x["source"]==m["qualificationSha"] for x in records),"missing milestone "+m["id"])
    pins={}
    for a in records:
        for f in a["files"]:
            need(pins.get(f["path"],f["sha"])==f["sha"],"duplicate mismatched pin")
            pins[f["path"]]=f["sha"]
    digests={}
    for p,h in pins.items():
        need(tree.get(p)==h,"archive tree pin "+p)
        data=bytes_at(p)
        need(blob(data)==h,"archive byte readback "+p)
        digests[p]=sha(data)
    def sums(data):
        entries=[]
        for line in data.decode("utf-8").splitlines():
            if not line.strip(): continue
            m=re.fullmatch(r"([0-9a-fA-F]{64})\s+\*?(.+)",line)
            need(m is not None,"invalid SHA256SUMS line")
            name=m[2].removeprefix("./")
            need(not pathlib.PurePosixPath(name).is_absolute() and ".." not in pathlib.PurePosixPath(name).parts,"unsafe checksum path")
            entries.append((m[1].lower(),name))
        need(entries,"empty checksum manifest")
        return entries
    import io
    def zip_lookup(z,name,prefix=""):
        names=[x for x in z.namelist() if not x.endswith("/")]
        norm={x.removeprefix("./"):x for x in names}
        wanted=prefix+name
        if wanted in norm: return norm[wanted]
        matches=[x for x in names if x.removeprefix("./")==name or x.endswith("/"+name)]
        need(len(matches)==1,"ambiguous/missing ZIP member "+name)
        return matches[0]
    historical_checks=[]
    fetched=set()
    def verify_member(z,member,prefix,h,p):
        names=[x for x in z.namelist() if not x.endswith("/")]
        matches=[x for x in names if x.removeprefix("./")==prefix+member or x.removeprefix("./")==member or x.endswith("/"+member)]
        if matches:
            need(any(sha(z.read(x))==h for x in matches),"ZIP member checksum mismatch "+p+" "+member)
            return
        # Older artifacts also contain source-tree manifests. Verify such entries against an exact retained source, not by assuming they are ZIP payloads.
        refs=[]
        for x in names:
            if x.rsplit("/",1)[-1] in ("source-sha.txt","source.txt","head-sha.txt","qualified-source.txt"):
                refs.extend(re.findall(r"\b[0-9a-f]{40}\b",z.read(x).decode("utf-8",errors="replace")))
        refs.extend(re.findall(r"\b[0-9a-f]{40}\b",p))
        refs.extend(a["source"] for a in records if any(f["path"]==p for f in a["files"]))
        for ref in dict.fromkeys(refs):
            if ref not in fetched:
                subprocess.run(["git","fetch","--no-tags","--depth=1","origin",ref],cwd=ROOT,check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
                fetched.add(ref)
            out=subprocess.run(["git","show",ref+":"+member],cwd=ROOT,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL)
            if out.returncode==0 and sha(out.stdout)==h:
                historical_checks.append({"archive":p,"path":member,"source":ref,"sha256":h})
                return
        raise RuntimeError("unresolved historical source checksum "+p+" "+member)
    checks=0
    outer_verified=set()
    for p in sorted(pins):
        if not p.endswith("/SHA256SUMS"): continue
        d=p.rsplit("/",1)[0]
        sibling_zips=[z for z in pins if z.rsplit("/",1)[0]==d and z.endswith(".zip")]
        for h,name in sums(bytes_at(p)):
            q=d+"/"+name
            if q in digests:
                need(digests[q]==h,"manifest mismatch "+q)
                if q.endswith(".zip"): outer_verified.add(q)
            else:
                need(len(sibling_zips)==1,"unresolved archive manifest member "+q)
                with zipfile.ZipFile(io.BytesIO(bytes_at(sibling_zips[0]))) as z:
                    need(sha(z.read(zip_lookup(z,name)))==h,"ZIP member mismatch "+q)
            checks+=1
    archives=[]
    for p in sorted(pins):
        if not p.endswith(".zip"): continue
        d=p.rsplit("/",1)[0]
        with zipfile.ZipFile(io.BytesIO(bytes_at(p))) as z:
            need(z.testzip() is None,"ZIP CRC "+p)
            internal=0
            for name in z.namelist():
                if name.endswith("SHA256SUMS") and not name.endswith("/"):
                    prefix=name.rsplit("/",1)[0]+"/" if "/" in name else ""
                    for h,member in sums(z.read(name)):
                        verify_member(z,member,prefix,h,p)
                        internal+=1
            checks+=internal
        claimed=[]
        for f in ("summary.json","RECEIPT.json","artifact.json","original-artifact.json"):
            q=d+"/"+f
            if q not in pins: continue
            obj=json.loads(bytes_at(q))
            for key in ("sha256","zipSha256","originalZipSha256","artifactSha256","digest"):
                v=obj.get(key)
                if isinstance(v,str) and re.fullmatch(r"(?:sha256:)?[0-9a-fA-F]{64}",v): claimed.append(v.removeprefix("sha256:").lower())
        if claimed:
            need(digests[p] in claimed,"original ZIP digest mismatch "+p)
            outer_verified.add(p)
        archives.append({"path":p,"sha256":digests[p],"recordedOuterChecksum":p in outer_verified,"internalChecks":internal,"gitBlob":pins[p]})
    dep=j(ROOT/"hz/service/deployment.json")
    svc=dep["service"]
    required=set(svc["environmentRequired"])
    optional=set(svc["environmentOptional"])
    restore=set(svc["restore"]["environmentRequired"])
    observed=set()
    for f in (ROOT/"hz/service/src").glob("*.mjs"):
        observed.update(re.findall(r"(?:\benv|\bprocess\.env)\.([A-Z][A-Z0-9_]+)",f.read_text()))
    need(observed<=required|optional|restore,"unregistered runtime environment "+str(sorted(observed-required-optional-restore)))
    need(len(required)==len(svc["environmentRequired"]) and svc["migration"]=="node src/migrate.mjs" and svc["restore"]["command"]=="node src/backup.mjs restore <file>","shell-free command mismatch")
    need(not dep["web"]["liveEnabled"] and not svc["autoDeploy"] and svc["registryServiceId"] is None and svc["publicOrigin"] is None,"premature activation")
    sql=sorted(x.name for x in (ROOT/"hz/service/sql").glob("*.sql"))
    need(sql==svc["databaseMigrations"],"migration manifest drift")
    runtime=(ROOT/"hz/service/src/postgres-runtime.mjs").read_text()
    need(all(runtime.count("../sql/"+x)>=2 for x in sql),"migration or restore omitted SQL")
    docker=(ROOT/"hz/service/Dockerfile").read_text()
    need("FROM "+svc["runtimeBase"] in docker and "FROM scratch AS runtime" in docker and "USER 1000:1000" in docker,"runtime hardening drift")
    packages={}
    for p in ("hz/service","creative-indexer"):
        pkg=j(ROOT/p/"package.json");lock=j(ROOT/p/"package-lock.json")
        for kind in ("dependencies","devDependencies"):
            need(pkg.get(kind,{})==lock["packages"][""].get(kind,{}),"lockfile root "+p)
        for k,v in lock["packages"].items():
            if k:
                need(v.get("integrity","").startswith("sha512-") and v.get("resolved","").startswith("https://registry.npmjs.org/"),"unlocked dependency "+k)
        packages[p]={"lockSha256":sha((ROOT/p/"package-lock.json").read_bytes()),"packages":len(lock["packages"])-1,"versions":{k:v["version"] for k,v in lock["packages"].items() if k}}
    runtime_config=(ROOT/"hz/web/runtime-config.js").read_text()
    need("liveEnabled: false" in runtime_config and "chainId: null" in runtime_config and "serviceOrigin: null" in runtime_config,"web live config drift")
    write("freeze-integrity.json",{"source":source,"milestones":[{"id":m["id"],"qualifiedSource":m["qualificationSha"],"status":m["status"]} for m in register["milestones"][:17]],"sourceBlobs":len(inputs["sourceFiles"]),"sourceChangesSinceR17":inputs["changed"],"archiveBlobs":len(pins),"archiveSha256":digests,"archives":archives,"checksumChecks":checks,"historicalSourceChecks":historical_checks,"recordedOuterChecks":len(outer_verified),"migrations":sql,"runtimeEnvironment":sorted(observed),"packageLocks":packages,"liveActivation":False})
    print("VERIFIED",17,"milestones",len(inputs["sourceFiles"]),"source blobs",len(pins),"archive blobs",len(archives),"ZIPs",checks,"checksum entries")
def contracts():
    plan=j(ROOT/"contracts/config/creative-deployment-v1.json")
    need(plan["status"]=="PRETESTNET_PLAN_UNBOUND" and plan["manifestHash"] is None and len(plan["modules"])==20,"deployment plan")
    result=[]
    import shutil
    directory=OUT/"contract-artifacts";directory.mkdir(exist_ok=True)
    modules={x["field"]:x for x in plan["modules"]}
    for m in plan["modules"]:
        name=m["contract"];p=ROOT/"contracts/out"/(name+".sol")/(name+".json")
        a=j(p);abi=a["abi"]
        ctor=next((x.get("inputs",[]) for x in abi if x["type"]=="constructor"),[])
        need(len(ctor)==len(m["constructor"]) and all(x["type"]=="address" for x in ctor),"constructor ABI "+name)
        need(m["address"] is None and m["runtimeCodeHash"] is None and m["abiHash"] is None,"unapproved deployed identity "+name)
        bc=a["bytecode"]["object"];rt=a["deployedBytecode"]["object"]
        need(bool(re.fullmatch(r"0x[0-9a-fA-F]+",bc)) and bool(re.fullmatch(r"0x[0-9a-fA-F]+",rt)),"invalid bytecode "+name)
        payload={"contract":name,"source":m["source"],"abi":abi,"bytecode":a["bytecode"],"deployedBytecode":a["deployedBytecode"],"methodIdentifiers":a["methodIdentifiers"]}
        dest=directory/(name+".json");dest.write_text(json.dumps(payload,sort_keys=True,separators=(",",":"))+"\n")
        result.append({"contract":name,"field":m["field"],"constructorRoles":m["constructor"],"abiSha256":sha(json.dumps(abi,sort_keys=True,separators=(",",":")).encode()),"creationTemplateSha256":sha(bytes.fromhex(bc[2:])),"runtimeTemplateSha256":sha(bytes.fromhex(rt[2:])),"artifactSha256":sha(dest.read_bytes())})
    for call in plan["governanceCalls"]:
        name=modules[call["target"]]["contract"]
        a=j(directory/(name+".json"))
        need(any(x["type"]=="function" and x["name"]==call["method"] and len(x["inputs"])==len(call["arguments"]) for x in a["abi"]),"governance ABI mismatch "+name+" "+call["method"])
    # Check the exact literal ABI calls in the Creative reader against the
    # current Creative module/ProtocolRegistry compiled method identifiers.
    selectors=set()
    for p in (ROOT/"contracts/out").glob("*/*.json"):
        a=j(p)
        selectors.update(a.get("methodIdentifiers",{}))
    reader=(ROOT/"hz/service/src/creative-reader.mjs").read_text()
    literal=set(re.findall(r'"([A-Za-z_]\w*\([A-Za-z0-9_,()[\]]*\))"',reader))
    # The reader also constructs non-ABI signatures in domain strings; only
    # direct quoted ABI function call literals match the above syntax.
    missing=literal-selectors
    need(not missing,"missing compiled Creative reader ABI signatures "+str(sorted(missing)))
    write("contract-manifest.json",{"source":sys.argv[2],"modules":result,"governanceCalls":len(plan["governanceCalls"]),"readerLiteralSignatures":sorted(literal),"liveAddressesBound":False,"note":"Runtime bytecode template hashes are not deployed code hashes; constructor immutables and approved identities are testnet-gated."})
    print("VERIFIED",len(result),"compiled deployment modules,",len(literal),"literal ABI signatures")
if __name__=="__main__":
    {"integrity":verify,"contracts":contracts}[sys.argv[1]]()
