#!/usr/bin/env python3
import hashlib, pathlib, re, subprocess, zipfile
source="117c6112f42080896cee31247a8fc5d5b28ce3ef"
archive=pathlib.Path("qualification/sb10/canonical/original.zip")
assert hashlib.sha256(archive.read_bytes()).hexdigest()=="1351f500dd3f43d0d9680f4d41e0713247e875c7e558eed08add008e31dcacf2"
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None
    assert z.read("source.txt").decode().strip()==source
    for line in z.read("SHA256SUMS").decode().splitlines():
        h,p=line.split("  ",1);assert hashlib.sha256(z.read(p)).hexdigest()==h
    assert "PASS" in z.read("contracts.txt").decode() and "testSB10GlobalFingerprintAcrossActualApplications" in z.read("contracts.txt").decode()
    line=next(x for x in z.read("contracts.txt").decode().splitlines() if "testSB10GlobalFingerprintAcrossActualApplications" in x)
    assert "[PASS]" in line,line
root=pathlib.Path("contracts").resolve()
queue=[root/"test/ShutterBudCreatorRewards420.t.sol"]
seen=set()
while queue:
    p=queue.pop().resolve()
    if p in seen:continue
    seen.add(p)
    rel=p.relative_to(pathlib.Path.cwd())
    b=p.read_bytes();old=subprocess.check_output(["git","show",source+":"+rel.as_posix()])
    assert old==b,"affected inherited dependency changed: "+str(rel)
    for imp in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',b.decode()):
        queue.append(p.parent/imp)
print("SB14 inherited canonical cross-application duplicate prevention PASS; exact SB10 qualified source, archive SHA-256, manifest, named test and",len(seen),"unchanged dependency files")
