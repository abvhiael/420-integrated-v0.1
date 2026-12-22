"""RM15 exact candidate contract inventory and fail-closed continuity evidence.

No broad Foundry, Genesis, documentation or unrelated application reruns.
"""
import hashlib
import json
import pathlib
import subprocess
import sys

BASE="7088a3fb2a7272916e9de1f5db0c1ef54373e8e6"
def git(*args):return subprocess.check_output(["git",*args])
def main():
    head=sys.argv[1];assert git("rev-parse","HEAD").decode().strip()==head
    root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True)
    # Independent source inventory includes exactly the DOOBr executable
    # boundary, versioned client and API interfaces and actual consumers.
    paths=("doobr","mobile/doobr","web/doobr-private","docs/doobr/openapi-v1.yaml",
           "services/complianceauth/rm06_doobr_decision.go","services/complianceauth/c05_1_api.go",
           "services/420id/sso.go","services/420id/sso_http.go","notifications/runtime/doobr.go",
           "notifications/runtime/service.go","location/doobrpresence","search/discovery/doobr_region.go",
           "genesis/svc3/travelapp/doobr_coverage.go","genesis/svc3/travelapp/compatibility.go",
           "config/genesis-applications.json","config/genesis-consumer-services.json","config/420travel-genesis.json")
    pins=[]
    for entry in git("ls-tree","-r","-z",head,"--",*paths).split(b"\0"):
        if not entry:continue
        meta,path=entry.split(b"\t",1);mode,typ,blob=meta.decode().split()
        assert typ=="blob"
        name=path.decode();raw=git("cat-file","blob",blob)
        assert pathlib.Path(name).read_bytes()==raw
        pins.append({"path":name,"git_blob":blob,"sha256":hashlib.sha256(raw).hexdigest()})
    assert len(pins)>100
    spec=json.loads(pathlib.Path("docs/doobr/openapi-v1.yaml").read_text())
    assert spec["paths"]["/v1/orders"]["post"]["x-operation-disabled"] is True
    from doobr.storage.persistence import migration_plan
    assert len(migration_plan())==21
    manifest={"schema":"doobr-rm15-interface-freeze/v1","candidate":head,"baseline":BASE,
              "state":"CANDIDATE_PENDING_ARCHIVE_AND_ACCEPTANCE","pins":pins,
              "regulated_operations_enabled":False,"genesis_transaction_activation":False}
    (root/"interface-inventory.json").write_text(json.dumps(manifest,indent=2)+"\n")
    (root/"commit.txt").write_text(head+"\n")
    (root/"SHA256SUMS").write_text("".join(hashlib.sha256(p.read_bytes()).hexdigest()+"  "+p.name+"\n" for p in sorted(root.iterdir()) if p.name!="SHA256SUMS"))
    print("RM15_INTERFACE_INVENTORY",len(pins),"pinned blobs")
if __name__=="__main__":main()
