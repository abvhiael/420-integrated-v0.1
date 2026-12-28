"""TB-09 exact-source, retained evidence and bounded CI verification."""
import hashlib,io,json,os,subprocess,zipfile
import yaml

def git(*a): return subprocess.check_output(["git",*a])
def read(ref,p): return git("show",ref+":"+p)
def blob(ref,p): return git("rev-parse",ref+":"+p).decode().strip()
def paths(a,b): return set(git("diff","--no-renames","--name-only",a,b).decode().splitlines())
def sha(b): return hashlib.sha256(b).hexdigest()
def expr(value):
    value=value.strip()
    if value.startswith("${{") and value.endswith("}}"): value=value[3:-2].strip()
    return " ".join(value.split())

base,head=os.environ["BASE"],os.environ["HEAD"]
assert os.environ["EVENT"]=="pull_request" and os.environ["HEAD_REF"]=="implementation/tb-09-browser-accessibility"
assert git("rev-parse","HEAD").decode().strip()==head
q="3059d5a839eb2f85bc6e882b372058682b5b500b"
archive="2ca1f18c7288355e2b7ea146c9147a81771aa64b"
baseline="72c068713e73884ca7de4bcd939ed3f20f29772b"
root="qualification/tb09/"; pin=root+"final/INTEGRATION.json"
m=json.loads(read(head,pin)); anchor=m["anchor"]
assert m["base"]==baseline
expected=set(m["paths"])
for ref in (q,archive,anchor): git("merge-base","--is-ancestor",ref,head)
git("merge-base","--is-ancestor",baseline,base)
assert paths(anchor,head)=={pin}
assert paths(baseline,anchor)==expected
mb=git("merge-base",base,head).decode().strip()
assert paths(mb,head)==expected|{pin}
assert not paths(baseline,base)&(expected|{pin})
protected=("packages/tarabish","services/bong-goggles-account-social","cmd/bong-goggles-social","go.mod","go.sum","bong-goggles/web/core","bong-goggles/web/scripts","bong-goggles/web/test","bong-goggles/web/package.json","bong-goggles/web/package-lock.json")
git("diff","--exit-code",baseline,base,"--",*protected)
git("diff","--exit-code",q,head,"--",*protected)
for p in expected: assert blob(head,p)==blob(anchor,p),p

inventory=json.loads(read(head,root+"final/PR-SCOPE-INVENTORY.json"))
docs=".github/workflows/docs-qualify.yml"
scope=".github/workflows/tb09-closeout-scope.yml"
dispatcher=".github/workflows/hz-r02-resource-scope.yml"
resources={".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml"}
workflow_paths=set(inventory["matched"])-{docs}
assert workflow_paths|{scope,dispatcher}=={p for p in expected if p.startswith(".github/workflows/")}
guard="github.head_ref != 'implementation/tb-09-browser-accessibility' && github.ref != 'refs/heads/implementation/tb-09-browser-accessibility'"
jobs=0
for p in workflow_paths-resources:
    old=yaml.load(read(baseline,p),Loader=yaml.BaseLoader)
    new=yaml.load(read(head,p),Loader=yaml.BaseLoader)
    assert set(old["jobs"])==set(new["jobs"])==set(inventory["matched"][p]["jobs"]),p
    for name,job in new["jobs"].items():
        prior=old["jobs"][name]
        want=f"({guard}) && ({expr(prior['if'])})" if "if" in prior else f"({guard}) && success()"
        assert expr(job["if"])==want,(p,name)
        if "if" in prior:job["if"]=prior["if"]
        else:job.pop("if")
        jobs+=1
    assert old==new,p
needle="github.head_ref == 'implementation/tb-08-social'"
for p in resources:
    old=read(baseline,p).decode()
    assert old.count(needle)==1
    assert read(head,p).decode()==old.replace(needle,needle+" || github.head_ref == 'implementation/tb-09-browser-accessibility'")
old=read(baseline,dispatcher).decode()
a="            /qualification/tb08/"
b="            implementation/tb-08-social) python3 qualification/tb08/verify-closeout.py ;;"
assert read(head,dispatcher).decode()==old.replace(a,a+"\n            /qualification/tb09/").replace(b,b+"\n            implementation/tb-09-browser-accessibility) python3 qualification/tb09/verify-closeout.py ;;")
receipt=json.loads(read(head,root+"final/RECEIPT.json"))
assert receipt["qualifiedSource"]==q and receipt["layoutPasses"]==24 and receipt["productionActivated"] is False
specs={"chromium":"7ab6347d3cc29d75ec2b4f9a898071585bb833f554665669a217728d040c943b","webkit":"e860ad70cc2e0e6029c61993021dc437c5cfabf888f47c070609b2ad8ca3457e","firefox":"aab71fafb0abac412ea7c80c572d716113c852f607fbd5f210f73b2fd04c0b6a"}
n=0
for record in receipt["artifacts"]:
    p=record["path"];b=record["browser"];raw=read(head,p)
    assert sha(raw)==record["sha256"]==specs.pop(b) and len(raw)==record["bytes"]
    assert blob(head,p)==blob(archive,p)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        assert z.testzip() is None and z.read("SOURCE").decode().strip()==q
        names={i.filename for i in z.infolist() if not i.is_dir()}
        assert set(record["members"])==names-{"SHA256SUMS"}
        for k,h in record["members"].items(): assert sha(z.read(k))==h,k
        n+=len(record["members"])
        original=z.read("original-browser.log")
        assert original==read(head,root+"original/"+b+".log") and original.count(b"TB09 LAYOUT PASS")==8
        log=z.read("browser.log").decode()
        assert "--- PASS: TestTB09FullscreenAssistive" in log and "TB09 ASSISTIVE PASS "+b in log
        if b=="chromium": assert "TB09 AT-SPI PASS local" in log and "TB09 AT-SPI PASS online" in log
assert not specs and n==47
for p in ("tb09-archive.yml","tb09-inventory.yml","tb09-qualification.yml"):
    assert subprocess.run(["git","cat-file","-e",head+":.github/workflows/"+p],capture_output=True).returncode!=0
print("TB09 PASS:",len(expected)+1,"exact paths;",jobs,"unrelated jobs excluded; 3 ZIPs and 47 member checksums verified.")
if os.environ.get("GITHUB_OUTPUT"):
    with open(os.environ["GITHUB_OUTPUT"],"a") as f:f.write("isolated=true\n")
