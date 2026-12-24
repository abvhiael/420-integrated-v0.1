#!/usr/bin/env python3
"""Verify exact SB-13 original artifact and every archived byte after repository readback."""
import hashlib, io, json, re, subprocess, sys, zipfile
from pathlib import Path
ROOT=Path("qualification/sb13/original")
SOURCE="2dfdd484e7e5f07d3220f30fd13d9adc3338c682"
RUN=51624740996
JOB=159569111485
ARTIFACT=17783714120
SIZE=214552
DIGEST="33644d774d88fcef707bccf64bc53ca9b173dc7d0bf93fbba87adc47e987dc5c"
BLOB="d0720b2a335c6d41621e5a15a4e302957bd847db"
COMMON={"run.json","job.json","artifact.json","job.log","original.zip"}
def sha(b):return hashlib.sha256(b).hexdigest()
def manifest(b):
    result={}
    for line in b.decode().splitlines():
        h,p=line.split("  ",1)
        assert re.fullmatch(r"[0-9a-f]{64}",h) and p not in result
        result[p]=h
    return result
def verify(read):
    run,job,art=[json.loads(read(p)) for p in ("run.json","job.json","artifact.json")]
    assert run["id"]==RUN and run["head_sha"]==SOURCE and run["status"]=="completed" and run["conclusion"]=="success"
    assert job["id"]==JOB and job["run_id"]==RUN and job["conclusion"]=="success"
    assert art["id"]==ARTIFACT and art["name"]=="sb13-darkroom-evidence" and art["size_in_bytes"]==SIZE and art["digest"]=="sha256:"+DIGEST
    raw=read("original.zip")
    assert len(raw)==SIZE and sha(raw)==DIGEST
    assert hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()==BLOB
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        names=z.namelist()
        assert len(names)==len(set(names))==8 and set(names)=={"SHA256SUMS","browser.json","decoder.txt","http.txt","photo-mobile.png","source.txt","unit.txt","video-mobile.png"}
        assert z.testzip() is None and z.read("source.txt").decode().strip()==SOURCE
        m=manifest(z.read("SHA256SUMS"));assert set(m)==set(names)-{"SHA256SUMS"}
        for p,h in m.items():assert sha(z.read(p))==h,p
        for p in ("photo-mobile.png","video-mobile.png"):assert z.read(p).startswith(b"\x89PNG\r\n\x1a\n")
        unit=z.read("unit.txt").decode();http=z.read("http.txt").decode()
        for name in ("TestSB13ImageFidelity","TestSB13BoundsAndCaptionIsolation"):assert "--- PASS: "+name in unit
        assert "SB13 authenticated Darkroom mobile editing passed" in http and "--- PASS: TestSB13ActualDarkroom" in http
        assert "--- FAIL:" not in unit+http
        b=json.loads(z.read("browser.json"));assert len(b)==2
        owner,foreign=b
        assert owner["role"]=="owner" and owner["widths"]==[320,390,768,1440] and owner["errors"]==[]
        assert all(owner[k] is True for k in ("photo_edit","keyboard","draft_recovered","original_download","video_trim_cover","caption_track"))
        assert foreign=={"role":"foreign","private_draft_access":"denied"}
        assert b"SB13 authenticated Darkroom mobile editing passed" in read("job.log")
        return {n:z.read(n) for n in names}
def main():
    mode=sys.argv[1]
    if mode=="extract":
        read=lambda p:(ROOT/p).read_bytes()
        files=verify(read);(ROOT/"members").mkdir(exist_ok=True)
        for p,b in files.items():(ROOT/"members"/p).write_bytes(b)
        paths=COMMON|{"members/"+p for p in files}
        (ROOT/"ARCHIVE-SHA256SUMS").write_text("".join(sha(read(p))+"  "+p+"\n" for p in sorted(paths)))
    elif mode=="readback":
        ref=sys.argv[2];read=lambda p:subprocess.check_output(["git","show",ref+":"+str(ROOT/p)])
        m=manifest(read("ARCHIVE-SHA256SUMS"))
        for p,h in m.items():assert sha(read(p))==h,p
        files=verify(read);paths=COMMON|{"members/"+p for p in files};assert set(m)==paths
        for p,b in files.items():assert read("members/"+p)==b,p
    else:raise SystemExit("invalid mode")
    print("SB-13 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS: 7 ZIP member checksums, "+str(len(paths))+" archived objects, original SHA-256 and Git blob verified")
if __name__=="__main__":main()
