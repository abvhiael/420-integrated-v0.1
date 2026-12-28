"""Prepare only TB-10's exact-source PR CI isolation on a separate integration branch."""
import json,pathlib,re,subprocess,yaml
P=pathlib.Path
base=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
target="implementation/tb-10-security-parity-endurance"
subprocess.check_call(["git","fetch","origin",target])
qualified=subprocess.check_output(["git","rev-parse","FETCH_HEAD"],text=True).strip()
mb=subprocess.check_output(["git","merge-base",base,qualified],text=True).strip()
changed=set(subprocess.check_output(["git","diff","--name-only",mb,qualified],text=True).splitlines())
changed.discard(".github/workflows/tb10-qualification.yml")
changed.update({"qualification/tb10/retained/RECEIPT.json","qualification/tb10/retained/tb10-preflight.zip","qualification/tb10/retained/tb10-dependencies.zip","qualification/tb10/final/RECEIPT.json","qualification/tb10/final/tb10-security.zip","qualification/tb10/final/tb10-aggregate.zip","qualification/tb10/final/INTEGRATION.json","qualification/tb10/final/PR-SCOPE-INVENTORY.json","qualification/tb10/verify-closeout.py",".github/workflows/tb10-closeout-scope.yml",".github/workflows/hz-r02-resource-scope.yml","docs/BONG-GOGGLES-ROADMAP.md","docs/BONG-GOGGLES-CLASSICS-ROADMAP.md","docs/games/classics/TB-02-RULES.md"})
changed.update(f"qualification/tb10/final/tb10-endurance-{i}.zip" for i in range(10))
docs=".github/workflows/docs-qualify.yml"
resources={".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml"}
dispatcher=".github/workflows/hz-r02-resource-scope.yml"
gate=".github/workflows/tb10-closeout-scope.yml"
guard=f"github.head_ref != '{target}' && github.ref != 'refs/heads/{target}'"
def matches(p,s):
    parts=[];i=0
    while i<len(p):
        ch=p[i]
        if p[i:i+3]=="**/":parts.append("(?:.*/)?");i+=3;continue
        if p[i:i+2]=="**":parts.append(".*");i+=2;continue
        if ch=="*":parts.append("[^/]*")
        elif ch=="?":parts.append("[^/]")
        elif ch=="[" and "]" in p[i+1:]:
            j=p.index("]",i+1);parts.append(p[i:j+1]);i=j
        else:parts.append(re.escape(ch))
        i+=1
    return re.fullmatch("".join(parts),s) is not None
def included(patterns,s):
    ok=False
    for p in patterns:
        if matches(p.lstrip("!"),s):ok=not p.startswith("!")
    return ok
def event_config(data,event):
    on=data.get("on",{})
    if isinstance(on,str):on={on:{}}
    if isinstance(on,list):on={x:{} for x in on}
    if not isinstance(on,dict) or event not in on:return None
    c=on[event] or {}
    if not isinstance(c,dict):c={}
    if "branches" in c and not included(c["branches"],"main"):return None
    if "branches-ignore" in c and included(c["branches-ignore"],"main"):return None
    if "types" in c and not set(c["types"])&{"opened","reopened","synchronize"}:return None
    return c
def load(s):return yaml.load(s,Loader=yaml.BaseLoader)
def expression(value):
    value=value.strip()
    return value[3:-2].strip() if value.startswith("${{") and value.endswith("}}") else value
def job_guard(s,path):
    # Edit only the job-level condition; preserve trigger, steps, needs and permissions.
    before=load(s);tree=yaml.compose(s,Loader=yaml.BaseLoader)
    node=next(v for k,v in tree.value if k.value=="jobs")
    edits=[]
    for k,v in node.value:
        assert isinstance(v,yaml.MappingNode),(path,k.value)
        cond=next(((a,b) for a,b in v.value if a.value=="if"),None)
        if cond:
            a,b=cond
            value=expression(b.value)
            first=a.start_mark.index
            last=b.end_mark.index
            line=s.rfind("\n",0,first)+1
            indent=s[line:first]
            assert not indent.strip(),(path,k.value)
            edits.append((first,last,"if: ${{ ("+guard+") && ("+value+") }}"))
        else:
            a=v.value[0][0]
            first=a.start_mark.index
            line=s.rfind("\n",0,first)+1;indent=s[line:first]
            assert not indent.strip(),(path,k.value)
            edits.append((first,first,"if: ${{ ("+guard+") && success() }}\n"+indent))
    result=s
    for first,last,repl in sorted(edits,reverse=True):result=result[:first]+repl+result[last:]
    after=load(result)
    assert set(after["jobs"])==set(before["jobs"]),path
    for name,job in after["jobs"].items():
        old=before["jobs"][name]
        expected="("+guard+") && ("+expression(old["if"])+")" if "if" in old else "("+guard+") && success()"
        assert " ".join(expression(job["if"]).split())==" ".join(expected.split()),(path,name)
        if "if" in old:job["if"]=old["if"]
        else:job.pop("if")
    assert before==after,path
    return result,len(before["jobs"])

workflows={}
for p in sorted(P(".github/workflows").glob("*.y*ml")):
    if str(p)==".github/workflows/tb10-scope-prep.yml":continue
    data=load(p.read_text())
    if not isinstance(data,dict):continue
    for event in ("pull_request","pull_request_target"):
        c=event_config(data,event)
        if c is not None:workflows[(str(p),event)]=(c,data.get("jobs",{}))
active={}
while True:
    old=len(active)
    for (path,event),(c,jobs) in workflows.items():
        hits=[p for p in sorted(changed) if ("paths" not in c or included(c["paths"],p)) and ("paths-ignore" not in c or not included(c["paths-ignore"],p))]
        if hits:
            assert event=="pull_request",(path,event,"base-side trigger requires separate resolution")
            active[path]={"event":event,"hits":hits,"jobs":list(jobs)}
            if path!=docs:changed.add(path)
    if len(active)==old:break
assert docs in active and resources<=set(active),sorted(active)
counts=0
for path in sorted(set(active)-{docs}-resources):
    p=P(path);s=p.read_text()
    if path==".github/workflows/ccc-account-multiplayer.yml":
        assert target not in s
        s,n=re.subn(r"(    branches-ignore: \[[^\n]*)(\])",lambda m:m[1]+", '"+target+"'"+m[2],s,count=1)
        assert n==1
    out,n=job_guard(s,path)
    p.write_text(out);counts+=n
for path in resources:
    p=P(path);s=p.read_text();needle="github.head_ref == 'implementation/tb-09-browser-accessibility'"
    assert s.count(needle)==1,path
    p.write_text(s.replace(needle,needle+" || github.head_ref == '"+target+"'"))
p=P(dispatcher);s=p.read_text()
a="            /qualification/tb09/"
b="            implementation/tb-09-browser-accessibility) python3 qualification/tb09/verify-closeout.py ;;"
assert s.count(a)==s.count(b)==1
p.write_text(s.replace(a,a+"\n            /qualification/tb10/").replace(b,b+"\n            "+target+") python3 qualification/tb10/verify-closeout.py ;;"))
root=P("qualification/tb10/final");root.mkdir(parents=True,exist_ok=True)
inventory={"base":mb,"prepHead":base,"qualificationHeadAtInventory":qualified,"totalScannedPRWorkflowEvents":len(workflows),"matched":active,"projectedPaths":sorted(changed),"guardedJobs":counts,"status":"PREPARED_REQUIRES_FINAL_SOURCE_PIN"}
(root/"PR-SCOPE-INVENTORY.json").write_text(json.dumps(inventory,indent=2)+"\n")
print("TB10 PR SCOPE PREPARED",len(workflows),"workflow events",len(active),"matched workflows",counts,"unrelated jobs guarded")
