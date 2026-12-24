#!/usr/bin/env python3
"""Verify exact SB-15 original artifact and every archived byte after repository readback."""
import hashlib, io, json, re, subprocess, sys, zipfile
from pathlib import Path
ROOT=Path("qualification/sb15/original")
SOURCE="5f6ee3be693bb96015f6afdd14865e8c9d1a13c9"
RUN=51631895280
JOB=159592982947
ARTIFACT=17787106405
SIZE=86672
DIGEST="2c11545f4c9fa873bb111829b8d7e1dcba8fe6a7daf5bf95aab870fc5a8c1019"
BLOB="7c1da02a08c9f7b82a1af011859ebc6c56339875"
COMMON={"run.json","job.json","artifact.json","job.log","original.zip","initial-workflow-run.json","initial-workflow-jobs.json"}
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
    assert art["id"]==ARTIFACT and art["name"]=="sb15-live-evidence" and art["size_in_bytes"]==SIZE and art["digest"]=="sha256:"+DIGEST
    raw=read("original.zip")
    assert len(raw)==SIZE and sha(raw)==DIGEST
    assert hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()==BLOB
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        names=z.namelist()
        assert len(names)==len(set(names))==10 and set(names)=={"SHA256SUMS","browser.json","host-mobile.png","viewer-mobile.png","http.txt","pay-deployment.json","registry-deployment.json","source.txt","spool.txt","tools.txt"}
        assert z.testzip() is None and z.read("source.txt").decode().strip()==SOURCE
        m=manifest(z.read("SHA256SUMS"));assert set(m)==set(names)-{"SHA256SUMS"}
        for p,h in m.items():assert sha(z.read(p))==h,p
        for p in ("host-mobile.png","viewer-mobile.png"):assert z.read(p).startswith(b"\x89PNG\r\n\x1a\n")
        spool=z.read("spool.txt").decode();http=z.read("http.txt").decode()
        assert "--- PASS: TestSB15SegmentSpool" in spool and "--- PASS: TestSB15ActualLive" in http
        assert "--- FAIL:" not in spool+http
        for marker in ("SB15 actual canonical live tip settlement PASS","SB15 actual authenticated Chromium capture, playback and chat PASS","SB15 actual stream authority, WebM recording/replay, reconnect, moderation, independent score, capacity 3/5, and lifecycle PASS"):
            assert marker in http and marker.encode() in read("job.log")
        assert json.loads(z.read("browser.json"))==[{"role":"host","widths":[320,390,768,1440],"errors":[],"camera_segment":True,"playback_chat":False},{"role":"viewer","widths":[320,390,768,1440],"errors":[],"camera_segment":False,"playback_chat":True}]
        failed=json.loads(read("initial-workflow-run.json"))
        jobs=json.loads(read("initial-workflow-jobs.json"))
        assert failed["id"]==51631843966 and failed["head_sha"]=="a72eefc67564ddedadeb034bb1a8575a8d1559d3" and failed["conclusion"]=="failure" and jobs["total_count"]==0 and jobs["jobs"]==[]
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
    print("SB-15 "+("independent repository readback" if mode=="readback" else "extraction")+" PASS: 9 ZIP member checksums, "+str(len(paths))+" archived objects, original SHA-256 and Git blob verified")
if __name__=="__main__":main()
