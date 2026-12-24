#!/usr/bin/env python3
"""COMP-R16 exact-source and evidence verifier. Read-only against retained inputs."""
import argparse
import hashlib
import json
import pathlib
import re
import subprocess
import tempfile
import zipfile

BASE = "3c04f71ab09ad77e11839e855824518041d36f10"
ARCHIVE = "93622f2dab97005d90d7420c43ea24e159c3afb8"
C08 = "3f12c3b95db160b36f4bafb1491adea8dbd23ef1"
RUNTIME = "3150a390d5e4a6d237335d702d971f239cffedda"
MAINTENANCE = "60af41e8c5728ca6114a90c44dfcce16adcfe76b"
R15 = "e862e45e680b1f710a5c96ee7807242f450898bc"
R01 = pathlib.PurePosixPath("qualification/97dfe03002c40ac3faf180e5be8b48819d9ec51f/comp-r01")
R01_FINAL = pathlib.PurePosixPath("qualification/4858fa5dd97f05c15fed1e608c99d83480051c25/comp-r01-reconciliation")
R01_ORIGINAL = pathlib.PurePosixPath("qualification/dda5b9e1d5aa631e3a202b1757c4d7fb6e4aabfa/comp-r01-exact-inventory")
PR = {1:1750,2:1752,3:1755,4:1757,5:1759,6:1761,7:1762,8:1763,9:1764,10:1765,11:1766,12:1767,13:1768,14:1769,15:1770}
Q = pathlib.PurePosixPath("docs/compliance/qualification")
HISTORICAL = ["C06.5","C06.6","C06.7","C06.8","C07.6"]

def require(value, msg):
    if not value:
        raise ValueError(msg)

def git(repo, *args):
    return subprocess.check_output(["git", "-C", str(repo), *args])

def sha(data):
    return hashlib.sha256(data).hexdigest()

def blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\x00" + data).hexdigest()

def filehash(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        while b := f.read(1 << 20):
            h.update(b)
    return h.hexdigest()

def tree(repo, commit):
    result = {}
    for item in git(repo,"ls-tree","-rz",commit).split(b"\x00"):
        if not item:
            continue
        meta, name = item.split(b"\t",1)
        mode, kind, oid = meta.decode().split()
        result[name.decode()] = (mode, kind, oid)
    return result

def api(repo, suffix):
    return json.loads(subprocess.check_output(["gh","api","repos/"+repo+"/"+suffix]))

def read_json(repo, path):
    return json.loads((repo / path).read_bytes())

def write(out, name, value):
    (out/name).write_text(json.dumps(value,indent=2,sort_keys=True)+"\n")

def pins(repo, commit, names):
    t = tree(repo,commit)
    result = []
    for name in sorted(set(names)):
        mode, kind, oid = t[name]
        require(kind == "blob", name)
        data = git(repo,"show",commit+":"+name)
        require(blob(data) == oid, "Git object mismatch: "+name)
        result.append({"path":name,"mode":mode,"git_blob":oid,"sha256":sha(data),"bytes":len(data)})
    return result

def checksum_rows(text):
    result = []
    seen = set()
    for line in text.splitlines():
        h, n = line.split(maxsplit=1)
        n = n.lstrip("*").removeprefix("./")
        p = pathlib.PurePosixPath(n)
        require(re.fullmatch(r"[a-f0-9]{64}",h) and not p.is_absolute() and ".." not in p.parts and n not in seen,"unsafe checksum manifest")
        seen.add(n)
        result.append((h,n))
    return result

def zip_check(path, expected=None):
    outer = filehash(path)
    if expected:
        require(outer == expected, "ZIP digest: "+str(path))
    with zipfile.ZipFile(path) as z:
        names = [n for n in z.namelist() if not n.endswith("/")]
        require(len(names)==len(set(names)), "duplicate ZIP members")
        require(all(not pathlib.PurePosixPath(n).is_absolute() and ".." not in pathlib.PurePosixPath(n).parts for n in names),"unsafe ZIP member")
        # Check every original member, including unlisted legacy payloads.
        members = {}
        for n in names:
            h = hashlib.sha256()
            with z.open(n) as f:
                while b := f.read(1<<20):
                    h.update(b)
            members[n]=h.hexdigest()
        checks = 0
        for n in names:
            if pathlib.PurePosixPath(n).name != "SHA256SUMS":
                continue
            for h, rel in checksum_rows(z.read(n).decode()):
                dest = str(pathlib.PurePosixPath(n).parent / rel)
                require(members.get(dest)==h, "ZIP internal digest: "+dest)
                checks+=1
    return {"sha256":outer,"bytes":path.stat().st_size,"internal_checksums":checks,"members":members}

def verify_archives(archive, out):
    t = tree(archive,ARCHIVE)
    files = sorted(n for n,v in t.items() if v[1]=="blob" and re.match(r"^qualification/(?:[0-9a-f]{40}/)?comp-r(?:0[1-9]|1[0-5])(?:[-/])",n))
    require(files,"missing retained archives")
    pinned = []
    checked = {}
    outer_expected = {}
    for n in files:
        p = archive/n
        require(p.is_file() and not p.is_symlink(),"missing archive object: "+n)
        data = p.read_bytes()
        require(blob(data)==t[n][2],"archive Git blob mismatch: "+n)
        h=sha(data)
        checked[n]=h
        pinned.append({"path":n,"git_blob":t[n][2],"sha256":h,"bytes":len(data)})
    for n in files:
        p = pathlib.PurePosixPath(n)
        if p.name != "SHA256SUMS":
            continue
        for h,rel in checksum_rows((archive/n).read_text()):
            target = p.parent/rel
            if p.parent==R01_FINAL and rel.startswith("original-"):
                target=R01_ORIGINAL/rel
            require(checked.get(str(target))==h,"retained checksum mismatch: "+str(target))
            if target.suffix==".zip":
                outer_expected[str(target)]=h
    # Legacy manifests carry Git blob identities even where no checksum list exists.
    for n in files:
        p=pathlib.PurePosixPath(n)
        if p.name not in {"manifest.json","supplemental-manifest.json","provenance-manifest.json"}:
            continue
        d=read_json(archive,p)
        for v in d.get("records",[]):
            if not isinstance(v,dict) or not isinstance(v.get("path"),str):
                continue
            target=str(p.parent/v["path"])
            if "git_blob" in v and target in checked:
                require(t[target][2]==v["git_blob"],"legacy blob mismatch: "+target)
            if "sha256" in v and target in checked:
                require(checked[target]==v["sha256"],"legacy digest mismatch: "+target)
        if p.name=="provenance-manifest.json":
            for v in d.get("files",[]):
                target=str(p.parent/v["name"])
                require(t[target][2]==v["sha"],"historical source blob mismatch: "+target)
        if "zip_sha256" in d and str(p.parent/"original.zip") in checked:
            outer_expected[str(p.parent/"original.zip")]=d["zip_sha256"]
        for v in d.get("artifacts",[]):
            if not isinstance(v,dict) or "sha256" not in v:
                continue
            if "parts" in v:
                # New large-image custody uses ordered original ZIP chunks.
                with tempfile.TemporaryDirectory() as tmp:
                    assembled=pathlib.Path(tmp)/"original.zip"
                    with assembled.open("wb") as f:
                        for part in v["parts"]:
                            target=str(p.parent/part["file"])
                            require(checked[target]==part["sha256"] and t[target][2]==part["git_blob"],"split evidence part mismatch")
                            data=(archive/target).read_bytes()
                            require(len(data)==part["bytes"],"split evidence length")
                            f.write(data)
                    info=zip_check(assembled,v["sha256"])
                    require(info["bytes"]==v["bytes"] and info["internal_checksums"]==v["internal_checksums"],"split ZIP manifest mismatch")
                    outer_expected[str(p.parent/(str(v["run"])+".zip"))]=v["sha256"]
                    write(out,"release-"+str(v["run"])+".json",info)
            elif "file" in v or "path" in v:
                target=str(p.parent/(v.get("file") or v["path"]))
                if target in checked:
                    require(checked[target]==v["sha256"],"archive manifest ZIP mismatch")
                    if "git_blob" in v:
                        require(t[target][2]==v["git_blob"],"manifest blob mismatch")
                    outer_expected[target]=v["sha256"]
    r01close=read_json(archive,R01_FINAL/"closeout.json")
    outer_expected[str(R01_ORIGINAL/"original-inventory.zip")]=r01close["evidence"]["original_zip_sha256"]
    results=[]
    for n in files:
        if n.endswith(".zip"):
            require(n in outer_expected,"missing prior original ZIP digest: "+n)
            info=zip_check(archive/n,outer_expected[n])
            info["path"]=n
            info["previous_outer_digest_verified"]=n in outer_expected
            results.append(info)
    require(all(any(re.search(r"comp-r%02d(?:[-/])"%i,n) for n in files) for i in range(1,16)),"missing milestone archive")
    write(out,"archive-readback.json",{"archive_commit":ARCHIVE,"git_pins":pinned,"zip_results":results,"outer_checksum_references":outer_expected,"historical_records_retained":True})
    return r01close, len(pinned), len(results)

def verify_milestones(src,archive,out,repo):
    r01=read_json(archive,R01/"acceptance-register.json")
    final=read_json(archive,R01_FINAL/"final-acceptance.json")
    close=read_json(archive,R01_FINAL/"closeout.json")
    require(close["status"]=="CLOSED_REPOSITORY_BASELINE_RECONCILIATION" and close["merged"] and close["main_readback"]=={"files":9,"identical":9},"R01 closure")
    require(final["coverage"]["dependency_candidates_reconciled"]==79 and final["coverage"]["original_sql_fragments_reconciled"]==20,"R01 reconciliation")
    records=[]
    touched=set()
    for i,pr in PR.items():
        d=api(repo,"pulls/"+str(pr))
        require(d["merged"] and d["base"]["ref"]=="main" and d["merge_commit_sha"],"unmerged milestone: "+str(i))
        ancestry=api(repo,"compare/"+d["merge_commit_sha"]+"..."+BASE+"?per_page=1")
        require(ancestry["behind_by"]==0,"milestone merge not ancestral to candidate baseline")
        changed=api(repo,"pulls/"+str(pr)+"/files?per_page=100")
        require(len(changed)==d["changed_files"],"incomplete PR file list")
        touched.update(x["filename"] for x in changed if x["status"]!="removed")
        if i==1:
            proofs=["R01 closeout exact baseline and merge readback","R01 final acceptance 561 historical pins","R01 inventory 20588 tracked blobs and owned source","R01 final 500 functions, 67 interfaces, 297 structs and 20 SQL fragments","R01 final AST and subsequent R03-R15 source deltas","R08 controlled canonical integration; no new contract/address","R01 final 79 reconciled dependency candidates and R08-R10 consumer closure; live dependencies remain open","R01 closeout, R02 historical replacement and C08.6 merge","R01 final acceptance and closeout archived; R16 machine-readable reconciliation","R01 no-new-contract authority decision retained"]
            require(len(r01["requirements"])==len(proofs),"R01 criteria count")
            criteria=[{"id":x["id"],"historical":x["status"],"disposition":"RECONCILED_REPOSITORY_SCOPE","evidence":proofs[j]} for j,x in enumerate(r01["requirements"])]
            record={"historical":str(R01/"acceptance-register.json"),"final":str(R01_FINAL/"final-acceptance.json"),"closeout":str(R01_FINAL/"closeout.json"),"criteria":criteria}
        else:
            path=Q/("COMP-R%02d-%sacceptance.json"%(i,"replacement-" if i==2 else ""))
            value=read_json(src,path)
            criteria=value["rows"] if i==2 else value["criteria"]
            if i==2:
                require([v["step"] for v in criteria]==HISTORICAL and all(v["original_standalone_certificate"]=="NOT_VERIFIED" and v["replacement"]["result"]=="PASS" and v["full_canonical_exit"]=="NOT_CERTIFIED" and v["release_permission"] is False for v in criteria),"historical exceptions changed")
            else:
                # R03 uses its original status field; later registers use
                # result. Do not rewrite historical criteria or accept a
                # generic PASS prefix, missing field, or conflicting status.
                counts={3:20,4:12,5:13,6:11,7:11,8:8,9:10,10:10,11:12,12:11,13:15,14:10,15:14}
                field,accepted=("status","PASS_REPOSITORY_SCOPE") if i==3 else ("result","PASS_CONTROLLED_REPOSITORY_SCOPE")
                other="result" if field=="status" else "status"
                require(len(criteria)==counts[i],"criterion count: "+str(i))
                require([v.get("id") for v in criteria]==["R%02d-Q%02d"%(i,j) for j in range(1,counts[i]+1)],"criterion IDs: "+str(i))
                require(all(v.get(field)==accepted and other not in v and v.get("evidence") for v in criteria),"unqualified or ambiguous criterion: "+str(i))
            record={"path":str(path),"status":value.get("status",value.get("disposition")),"criteria":criteria}
        records.append({"milestone":"COMP-R%02d"%i,"pr":pr,"merge":d["merge_commit_sha"],"reviewed_head":d["head"]["sha"],"record":record})
    # Original findings remain individually traceable; operational components are not waived.
    finding_map={
        "COMP-01":([3,14,15],[]),
        "COMP-02":([],["C09.3","C09.9","C10.1","C10.7"]),
        "COMP-03":([7],["C09.4","C09.5"]),
        "COMP-04":([11,15],["C09.1","C09.7","C09.8"]),
        "COMP-05":([6,11,15],[]),
        "COMP-06":([6,9,10],[]),
        "COMP-07":([9,15],["C09.6","C09.7"]),
        "COMP-08":([6,9],[]),
        "COMP-09":([8],["C09.5"]),
        "COMP-10":([],["C09.9"]),
        "COMP-11":([10],["C09.6"]),
        "COMP-12":([11],[]),
        "COMP-13":([2,7,11,12,15],["C09.6","C09.8","C09.9"]),
        "COMP-14":([1,16],[]),
        "COMP-15":([13,14],[]),
        "COMP-16":([12,14],["C09.1","C09.6","C09.8"]),
        "COMP-R01-CLOSURE":([1,8,16],["C09.5","C09.6"]),
    }
    findings=[]
    for f in r01["findings"]:
        covered,external=finding_map[f["id"]]
        findings.append({"original":f,"repository_evidence":["COMP-R%02d"%i for i in covered],"external_gates":external,"disposition":"REPOSITORY_EVIDENCE_RECONCILED_EXTERNAL_OPEN" if external else "REPOSITORY_EVIDENCE_RECONCILED"})
    require(len(findings)==len(finding_map),"incomplete original finding inventory")
    write(out,"milestone-reconciliation.json",{"milestones":records,"original_findings":findings,"historical_exceptions":HISTORICAL,"full_canonical_exits_certified":False,"physical_wal_pitr_local_gap":"NOT_CERTIFIED_BY_R11_LOGICAL_RECOVERY","production_enabled":False})
    return touched, sum(len(v["record"]["criteria"]) for v in records), records

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--source",type=pathlib.Path,required=True)
    p.add_argument("--archive",type=pathlib.Path,required=True)
    p.add_argument("--out",type=pathlib.Path,required=True)
    p.add_argument("--repo",required=True)
    args=p.parse_args()
    src,archive,out=args.source.resolve(),args.archive.resolve(),args.out.resolve()
    out.mkdir(parents=True,exist_ok=True)
    candidate=git(src,"rev-parse","HEAD").decode().strip()
    require(git(archive,"rev-parse","HEAD").decode().strip()==ARCHIVE,"archive checkout not pinned")
    t=tree(src,candidate)
    base=tree(src,BASE)
    delta=sorted(n for n in set(t)|set(base) if t.get(n)!=base.get(n))
    require(all(n.startswith("tools/compliance-final-freeze/") or n==".github/workflows/420compliance-comp-r16.yml" or n.startswith("docs/compliance/") or n=="services/complianceauth/r16_physical_recovery_test.go" for n in delta),"unexpected executable changes after qualified baseline")
    _,archive_pins,zips=verify_archives(archive,out)
    touched,criteria,records=verify_milestones(src,archive,out,args.repo)
    cert=read_json(src,Q/"C08.6-level3-closeout.json")
    require(cert["implementation_sha"]==C08 and cert["qualification"]=="PASS","original C08.6 certificate changed")
    prior=api(args.repo,"pulls/660")
    require(prior["merged"] and prior["merge_commit_sha"]=="612ada971b57084b8e7df8fb39f49384aa24d95c","original C08.6 merge")
    old=read_json(src,Q/"C08.5-candidate-inputs.json")["source_sha256"]
    require(len(old)==561,"historical source manifest count")
    # Full tree identity freezes the repository; the explicit SHA-256 list
    # covers historical inputs, the owned executable closure and all remediation PR changes.
    owned={n for n,v in t.items() if v[1]=="blob" and (n.startswith(("services/complianceauth/","compliance/","cmd/420compliance/","cmd/420compliance-maintain/","cmd/420compliance-recover/","tools/compliance-","docs/compliance/","doobr/","sdk/")) or n.startswith(".github/workflows/420compliance") or n in {"go.mod","go.sum"})}
    selected={n for n in set(old)|owned|touched if n in t and t[n][1]=="blob" and not n.endswith((".zip",".png",".jpg",".jpeg",".gif",".mp4",".webp"))}
    current=pins(src,candidate,selected)
    by={v["path"]:v for v in current}
    historical=[{"path":n,"old_sha256":h,"current_sha256":by.get(n,{}).get("sha256"),"disposition":"UNCHANGED" if by.get(n,{}).get("sha256")==h else "CURRENT_PIN_CHANGED" if n in by else "REMOVED_OR_OUTSIDE_EXPLICIT_SOURCE_LIST"} for n,h in sorted(old.items())]
    # Independently establish that the exact accepted R14 image build source
    # is unchanged in the final candidate. Exclude test code and deployment
    # files unrelated to each image; preserve exact release artifacts instead of rebuilding.
    runtime=tree(src,RUNTIME)
    maintenance=tree(src,MAINTENANCE)
    r15=tree(src,R15)
    def production_go(n):
        return n.endswith(".go") and not n.endswith("_test.go") and n.startswith(("services/complianceauth/","cmd/420compliance/","cmd/420compliance-maintain/","cmd/420compliance-recover/"))
    shared={n for n in set(t)|set(runtime) if production_go(n) or n.startswith(("services/complianceauth/migrations/","compliance/web/")) or n in {"go.mod","go.sum","services/complianceauth/deploy/strict-postgres.mod","services/complianceauth/deploy/strict-postgres.sum","services/complianceauth/deploy/Dockerfile","services/complianceauth/deploy/package.sh","services/complianceauth/deploy/public-only.json"}}
    require(all(t.get(n)==runtime.get(n) for n in shared),"qualified R14 runtime/binary inputs changed")
    maintenance_paths={n for n in set(t)|set(maintenance) if n.startswith("services/complianceauth/deploy/r14-")}
    require(all(t.get(n)==maintenance.get(n) for n in maintenance_paths),"qualified R14 maintenance/deployment inputs changed")
    r15paths={n for n in set(t)|set(r15) if n.startswith(("services/complianceauth/","compliance/web/","cmd/420compliance/")) and n!="services/complianceauth/r16_physical_recovery_test.go" or n in {"doobr/storage/tests/comp_r15_receipt.py","doobr/compliance_policy.py","doobr/compliance_transport.py","doobr/signed_authority.py","doobr/auth.py","doobr/wallet_consent.py","doobr/ops/requirements.lock","go.mod","go.sum"}}
    require(all(t.get(n)==r15.get(n) for n in r15paths),"qualified R15 source inputs changed")
    release=read_json(src,Q/"COMP-R14-acceptance.json")["qualification"]["release"]
    runtime_evidence=read_json(out,"release-51500927570.json")
    maintenance_evidence=read_json(out,"release-51503483993.json")
    require("runtime-image.tar.gz" in runtime_evidence["members"] and maintenance_evidence["members"]["maintenance-image.tar.gz"]==release["maintenance"]["archive_sha256"],"accepted release image custody")
    require(maintenance_evidence["members"]["client-apk-lock.tar.gz"]==release["maintenance"]["client_apk_lock_sha256"],"accepted client APK lock custody")
    ledger=read_json(src,Q/"C08.3-testnet-work-ledger.json")
    c09=["C09.%d"%i for i in range(1,11)]
    c10=["C10.%d"%i for i in range(1,9)]
    require(ledger["canonical_testnet_steps"]==c09 and ledger["canonical_operational_steps"]==c10 and not ledger["production_enabled"],"canonical gate inventory changed")
    write(out,"final-freeze.json",{"candidate":candidate,"tree":git(src,"rev-parse","HEAD^{tree}").decode().strip(),"prior_qualified_baseline":BASE,"source_pins":current,"historical_c08_source_reconciliation":historical,"original_c08_certificate":cert,"original_c08_merge_verified":prior["merge_commit_sha"],"runtime_source":RUNTIME,"maintenance_source":MAINTENANCE,"unified_qualified_source":R15,"runtime_unchanged_inputs":len(shared),"maintenance_unchanged_inputs":len(maintenance_paths),"unified_unchanged_inputs":len(r15paths),"accepted_release":release,"runtime_image_archive_sha256":runtime_evidence["members"]["runtime-image.tar.gz"],"repository_scope":"EXACT_SOURCE_AND_RETAINED_CONTROLLED_QUALIFICATION_NOT_NEW_GLOBAL_TEST","testnet_gates":[{"step":x,"status":"OPEN","release_permission":False} for x in c09+c10],"production_enabled":False})
    write(out,"summary.json",{"candidate":candidate,"archive":ARCHIVE,"milestones":len(records),"criteria":criteria,"source_pins":len(current),"archive_git_pins":archive_pins,"original_zip_files":zips,"historical_c08_pins":len(old),"historical_missing_certificates":len(HISTORICAL),"canonical_gates_open":len(c09+c10),"physical_wal_pitr_local_gap":"SEPARATE_PASS_RETAINED_VERIFY_IN_ARCHIVE_JOB","production_enabled":False})
    print((out/"summary.json").read_text())
    print("COMP_R16_FREEZE_AND_RETAINED_EVIDENCE_PASS")

if __name__=="__main__":
    main()
