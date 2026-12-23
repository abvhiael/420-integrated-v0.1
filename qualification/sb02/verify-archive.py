import hashlib,json,pathlib,sys,zipfile,re
root=pathlib.Path(__file__).resolve().parent
digest="94f42a39123cd0b721676bb3f139f8724fe226f047db401a7c7a7d5c986e495f"
qualified="668192659fcff86adeeff2b1c350f9c46902f764"
original="2bed1bb21af8c09eb5d26cc79674a8c8fc112b04"
archive=root/"sb02-browser.zip"
assert hashlib.sha256(archive.read_bytes()).hexdigest()==digest
viewports=[(1440,900),(1024,768),(768,1024),(390,844),(320,640)]
routes=["feed","explore","stories","reels","profile","studio"]
modes=["light","dark"]
screens={f"{w}-{h}-{m}-{r}.png" for w,h in viewports for m in modes for r in routes if r=="feed" or (w==1440 and m=="light")}
expected=screens|{"HEAD","ORIGINAL-HEAD","INITIAL-RUN-EXCERPT.log","staged-build.json","PUBLICATION-SHA256SUMS","browser-tests.txt","browser-report.json","SHA256SUMS"}
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None
    assert len(z.namelist())==len(expected)==23 and set(z.namelist())==expected,z.namelist()
    members={n:z.read(n) for n in expected}
checks={}
for line in members["SHA256SUMS"].decode().splitlines():
    match=re.fullmatch(r"([0-9a-f]{64})  ([A-Za-z0-9_.-]+)",line)
    assert match,line
    h,n=match.groups()
    assert n not in checks and n in expected-{"SHA256SUMS"},n
    checks[n]=h
assert set(checks)==expected-{"SHA256SUMS"}
for n,h in checks.items():
    assert hashlib.sha256(members[n]).hexdigest()==h,n
assert members["HEAD"].decode().strip()==qualified
assert members["ORIGINAL-HEAD"].decode().strip()==original
assert members["INITIAL-RUN-EXCERPT.log"]==(root/"INITIAL-RUN-EXCERPT.log").read_bytes()
report=json.loads(members["browser-report.json"])
assert len(report)==60
assert {(x["width"],x["height"],x["mode"],x["route"],x["result"]) for x in report}=={(w,h,m,r,"pass") for w,h in viewports for m in modes for r in routes}
assert b"PASS 60 route/viewport/theme combinations" in members["browser-tests.txt"]
build=json.loads(members["staged-build.json"])
assert (build["assets"],build["assetBytes"],build["publicationBytes"],build["files"])==(7,8065,30975,14)
assert len(members["PUBLICATION-SHA256SUMS"].decode().splitlines())==14
for n in screens:
    assert members[n].startswith(b"\x89PNG\r\n\x1a\n"),n
for n,data in members.items():
    p=root/"corrective"/n
    if sys.argv[1:]==["extract"]:
        p.parent.mkdir(exist_ok=True)
        p.write_bytes(data)
    assert p.read_bytes()==data,n
print(f"PASS original ZIP SHA-256, {len(checks)} member checksums, {len(screens)} screenshots and 60 unique browser combinations")
