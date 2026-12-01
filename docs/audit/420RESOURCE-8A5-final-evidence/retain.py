import hashlib,json,pathlib,subprocess,os,zipfile
root=pathlib.Path(__file__).parent
repo=os.environ["GITHUB_REPOSITORY"]
qualified="7a359bf7af8ca4886a6a5de94428d19ebeef1712"
selected=set([15447018008,15447781014,15447692563,15447538030,15447333055,15447033292,15446929244,15446823973,15446857252,15446623850,15447037987,15447616301,15446723671])
seen=set()
records=[]
def api(path):
    return subprocess.check_output(["gh","api",f"repos/{repo}/"+path])
def save(name,data):
    path=root/name
    path.write_bytes(data)
    return hashlib.sha256(data).hexdigest()
for run in json.loads((root/"successful-runs.json").read_text()):
    rid=run["id"]
    metadata=json.loads(api(f"actions/runs/{rid}"))
    assert metadata["head_sha"]==qualified and metadata["conclusion"]=="success"
    save(f"run-{rid}.json",json.dumps(metadata,sort_keys=True).encode())
    logs=api(f"actions/runs/{rid}/logs")
    logname=f"run-{rid}-logs.zip"
    digest=save(logname,logs)
    with zipfile.ZipFile(root/logname) as z:
        assert z.testzip() is None
    records.append({"run":rid,"file":logname,"sha256":digest,"kind":"original_run_logs"})
    artifacts=json.loads(api(f"actions/runs/{rid}/artifacts?per_page=100"))["artifacts"]
    for a in artifacts:
        if a["id"] not in selected: continue
        assert not a["expired"] and a["workflow_run"]["head_sha"]==qualified
        aid=a["id"]
        data=api(f"actions/artifacts/{aid}/zip")
        digest=hashlib.sha256(data).hexdigest()
        assert a["digest"]=="sha256:"+digest
        # GitHub rejects individual blobs above 100 MiB. Chunk the original
        # bytes at 32 MiB, with exact concatenation and original digest.
        parts=[]
        for i,start in enumerate(range(0,len(data),32*1024*1024)):
            name=f"artifact-{aid}.zip.part-{i:03d}"
            save(name,data[start:start+32*1024*1024])
            parts.append(name)
        assert hashlib.sha256(b"".join((root/p).read_bytes() for p in parts)).hexdigest()==digest
        import io
        with zipfile.ZipFile(io.BytesIO(data)) as z:
            assert z.testzip() is None
        records.append({"run":rid,"artifact":aid,"name":a["name"],"parts":parts,"sha256":digest,"size":len(data),"kind":"original_artifact"})
        seen.add(aid)
assert seen==selected,(seen,selected)
(root/"manifest.json").write_text(json.dumps({"qualified_head":qualified,"status":"REPOSITORY_QUALIFIED_LIVE_DEFERRED","live_deployment_allowed":False,"records":records},indent=2)+"\n")
