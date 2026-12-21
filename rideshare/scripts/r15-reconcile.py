#!/usr/bin/env python3
"""Reconcile retained LIFTd archives and independently verify release inputs."""
import hashlib,json,pathlib,subprocess,sys,zipfile
root=pathlib.Path("docs/rideshare/qualification")
out=pathlib.Path(sys.argv[1])
def sha(data): return hashlib.sha256(data).hexdigest()
def git(*args): return subprocess.check_output(["git",*args],text=True).strip()
rows=[]
for n in range(2,15):
    folder=root/("r%02d"%n)
    m=json.loads((folder/"MANIFEST.json").read_text())
    archives=m.get("archives",m.get("artifacts",m.get("evidence")))
    assert isinstance(archives,list) and archives,folder
    for a in archives:
        p=folder/pathlib.Path(a.get("path") or a.get("file")).name
        data=p.read_bytes()
        expected=a.get("sha256") or a.get("archiveSha256")
        blob=a.get("git_blob_sha") or a.get("gitBlob") or a.get("git_blob")
        size=a.get("bytes",a.get("size"))
        assert expected and sha(data)==expected,p
        if size is not None: assert len(data)==size,p
        if blob: assert git("hash-object",str(p))==blob,p
        with zipfile.ZipFile(p) as z: assert z.testzip() is None,p
        rows.append(dict(phase=n,path=str(p),bytes=len(data),sha256=sha(data),blob=git("hash-object",str(p))))
    print("R%02d: %d archives verified"%(n,len(archives)))
m=json.loads((root/"r14/MANIFEST.json").read_text())
allowed={"rideshare/web/operator-console.mjs","rideshare/web/preferences-api.mjs","rideshare/web/test/preferences-api.test.mjs"}
changes=[]
for p,b in m["qualified_blob_ids"].items():
    current=git("rev-parse","HEAD:"+p)
    if current!=b:
        assert p in allowed,(p,b,current)
        changes.append(p)
assert git("rev-parse","HEAD:rideshare/mobile")==m["mobile_tree"]
out.mkdir(parents=True,exist_ok=True)
(out/"retained-evidence.json").write_text(json.dumps(dict(archives=rows,r14ChangedInputs=changes,mobileTree=m["mobile_tree"],historicalException="LIFTD-R01-E01 remains unchanged"),indent=2)+"\n")
print("Verified",len(rows),"retained archives; R14 unchanged native tree")
