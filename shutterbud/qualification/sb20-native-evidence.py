"""Verify the retained exact native package evidence without rebuilding unchanged native clients."""
import hashlib,io,json,pathlib,subprocess,sys,zipfile
root=pathlib.Path(".")
out=pathlib.Path(sys.argv[1])
def digest(b):return hashlib.sha256(b).hexdigest()
cases=[("ios","qualification/sb18/native-inventory.json","sb18-ios","shutterbud/mobile/ios"),("android","qualification/sb19/android-retry-inventory.json","sb19-android-remediation","shutterbud/mobile/android")]
summary=[]
for platform,index,name,source_dir in cases:
    path=root/index
    rows=json.loads(path.read_text())
    row=next(x for x in rows if x["name"]==name)
    assert row["conclusion"]=="success",row
    folder=path.parent/row["kind"]/row["name"]
    for member,expected in row["files"].items():
        assert digest((folder/member).read_bytes())==expected,member
    raw=(folder/"artifact.zip").read_bytes()
    assert digest(raw)==row["zip_sha256"]
    checks=0
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        assert z.testzip() is None
        files={x.filename:z.read(x) for x in z.infolist() if not x.is_dir()}
        assert len(files)==len([x for x in z.infolist() if not x.is_dir()])
        for name,raw in files.items():
            p=pathlib.PurePosixPath(name)
            assert not p.is_absolute() and ".." not in p.parts
            if p.name=="SHA256SUMS":
                for line in raw.decode().splitlines():
                    if line.strip():
                        h,rel=line.split(maxsplit=1)
                        assert digest(files[str(p.parent/rel.lstrip("*"))])==h,(platform,rel)
                        checks+=1
            if p.name in ("source.txt","source-sha.txt","commit.txt"):
                assert raw.decode().strip()==row["source"]
        assert checks==row["internal_checksums"] and checks>0
        assert any(pathlib.PurePosixPath(x).name in ("source.txt","source-sha.txt","commit.txt") for x in files)
        if platform=="android":
            assert any(x.endswith(".apk") for x in files) and any(x.endswith(".aab") for x in files)
            assert any(b"OK (3 tests)" in v for k,v in files.items() if k.endswith("instrumentation.txt"))
        else:
            assert any(x.endswith(".zip") for x in files)
    subprocess.run(["git","diff","--exit-code",row["source"],"HEAD","--",source_dir],check=True)
    summary.append({"platform":platform,"source":row["source"],"run":row["run"],"archive_sha256":row["zip_sha256"],"verified_checksums":checks,"unchanged_native_source":True})
out.write_text(json.dumps(summary,indent=2)+"\n")
print("SB20 native package evidence verified without rebuilding unchanged clients")
