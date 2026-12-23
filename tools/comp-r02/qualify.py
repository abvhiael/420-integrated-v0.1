#!/usr/bin/env python3
"""Exact-candidate standalone replacement evidence; never relabel a historical pass."""
import hashlib
import json
import os
import pathlib
import re
import subprocess
import sys

BASE=pathlib.Path(__file__).resolve().parents[2]
OUT=pathlib.Path(os.environ["COMP_R02_OUT"])
SHA=os.environ["EXPECTED_SHA"]
STEPS={"C06.5":"065","C06.6":"066","C06.7":"067","C06.8":"068","C07.6":"076"}
def run(args):
    return subprocess.check_output(args,cwd=BASE,text=True)
def main():
    OUT.mkdir(parents=True,exist_ok=True)
    assert re.fullmatch("[0-9a-f]{40}",SHA)
    assert run(["git","rev-parse","HEAD"]).strip()==SHA
    listing=run(["go","test","-race","./services/complianceauth","-list",r"^TestC0(65|66|67|68|76)"])
    (OUT/"test-list.txt").write_text(listing)
    all_expected={x for x in listing.splitlines() if re.fullmatch(r"TestC0(?:65|66|67|68|76)\w+",x)}
    mandatory={
      "C06.5":{"TestC065PostgreSQLConcurrentReviewAndStaleAuthorFencing","TestC065Ed25519AndImpactProviderDeny","TestC065ReviewConsoleFailsClosed"},
      "C06.6":set(),
      "C06.7":{"TestC067AuditorBoundedRedactedAccess","TestC067PostgreSQLDurableAuditAccess"},
      "C06.8":{"TestC068MobileDeviceSessionRevocationAndBoundary"},
      "C07.6":{"TestC076DecisionGatewayRecoveryGate","TestC076ExternalPostgreSQLMonotonicJournal","TestC076ExternalAuthoritySchemaAndFailClosed","TestC076AuthenticatedAuthoritySignatureAndAtomicRelease","TestC076OrchestratorFailClosed","TestC076RestoreRejectsStaleRevokedPolicyAndPrivacyReplay"}}
    result=[]
    for step,prefix in STEPS.items():
        expected={x for x in all_expected if x.startswith("TestC"+prefix)}
        assert expected and mandatory[step]<=expected,(step,mandatory[step]-expected)
        name=step.replace(".","-")
        logfile=OUT/(name+".jsonl")
        with logfile.open("wb") as f:
            rc=subprocess.call(["go","test","-race","-json","-count=1","./services/complianceauth","-run","^TestC"+prefix],cwd=BASE,stdout=f,stderr=subprocess.STDOUT)
        events=[]
        for line in logfile.read_text().splitlines():
            try:events.append(json.loads(line))
            except ValueError:continue
        passed={x["Test"] for x in events if x.get("Action")=="pass" and x.get("Test")}
        skipped=[x.get("Test","PACKAGE") for x in events if x.get("Action")=="skip"]
        package_pass=any(x.get("Action")=="pass" and not x.get("Test") for x in events)
        ok=rc==0 and package_pass and expected<=(passed) and not skipped
        record={"step":step,"qualification_level":1,"evidence_type":"CURRENT_CANDIDATE_REPLACEMENT_COMPONENT_QUALIFICATION","implementation_sha":SHA,"run_id":os.environ["GITHUB_RUN_ID"],"run_attempt":os.environ["GITHUB_RUN_ATTEMPT"],"expected_top_level":sorted(expected),"passed_top_level":sorted(x for x in passed if "/" not in x),"passed_subtests":sorted(x for x in passed if "/" in x),"skipped":skipped,"return_code":rc,"repository_go_scope":"PASS" if ok else "FAIL","original_standalone_certificate":"NOT_VERIFIED","full_canonical_exit":"NOT_CERTIFIED_BY_THIS_GO_JOB","production_operational_acceptance":"NOT_CLAIMED"}
        result.append(record)
        (OUT/(name+"-go-result.json")).write_text(json.dumps(record,indent=2,sort_keys=True)+"\n")
        print(step,"PASS" if ok else "FAIL","top-level",len(record["passed_top_level"]),"subtests",len(record["passed_subtests"]),flush=True)
    (OUT/"go-results.json").write_text(json.dumps(result,indent=2,sort_keys=True)+"\n")
    if any(x["repository_go_scope"]!="PASS" for x in result):raise SystemExit("one or more focused suites failed")
if __name__=="__main__":main()
