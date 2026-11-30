#!/usr/bin/env python3
"""One-time permanent evidence retention; does not execute production tests."""
import hashlib, json, os, pathlib, subprocess, zipfile, shutil
P=pathlib.Path
ROOT=P("docs/audit/420RESOURCE-8A3-final-evidence")
REPO=os.environ["GITHUB_REPOSITORY"]
FINAL="a4f304527491785f2ed136930236ac3bc0a287c3"
A12="97ab6d02633b719ffa716b7c465112e645887180"
A13="eec84353ab5ecb8bb25ed6a7d0915d3d708b671f"
BASE="a3047ff20d04d9969815b8510260d4860bf97355"
def cmd(*args): return subprocess.check_output(args)
def git(*args): return cmd("git",*args).decode().strip()
def api(path): return cmd("gh","api",f"repos/{REPO}/{path}")
def write(path,obj): path.write_text(json.dumps(obj,indent=2,sort_keys=True)+"\n")
def digest(path): return hashlib.sha256(path.read_bytes()).hexdigest()
def verifyzip(path):
    with zipfile.ZipFile(path) as z:
        assert z.testzip() is None,path
        assert z.namelist(),path
assert not git("diff","--name-only",A12,FINAL),"A12 content mismatch"
assert set(git("diff","--name-only",FINAL,A13).splitlines())=={".github/workflows/resource-a13-integrated.yml","docs/audit/RESOURCE-A13-integrated-qualification.md"}
allowed={".github/workflows/resource-a13-integrated.yml","docs/audit/RESOURCE-A13-integrated-qualification.md",".github/workflows/bonggoggles-memory-qualification.yml","services/bong-goggles-account-social/ck74_memory_integration_test.go"}
assert set(git("diff","--name-only",FINAL,BASE).splitlines())<=allowed
assert set(git("diff","--name-only",BASE,"HEAD").splitlines())<={".github/workflows/resource-a14-closeout.yml","scripts/resource-a14-closeout.py"}
ROOT.mkdir(parents=True,exist_ok=False)
runs={46364121074:(A12,2),46364121084:(A12,5),46462505520:(A13,12)}
records=[]
for rid,(head,count) in runs.items():
    run=json.loads(api(f"actions/runs/{rid}"))
    assert run["head_sha"]==head and run["conclusion"]=="success" and run["status"]=="completed",rid
    write(ROOT/f"run-{rid}.json",run)
    jobs=json.loads(api(f"actions/runs/{rid}/jobs?per_page=100"))
    assert jobs["total_count"]==count and len(jobs["jobs"])==count,rid
    assert all(j["conclusion"]=="success" for j in jobs["jobs"]),rid
    write(ROOT/f"jobs-{rid}.json",jobs)
    logs=ROOT/f"logs-{rid}.zip"; logs.write_bytes(api(f"actions/runs/{rid}/logs")); verifyzip(logs)
    artifacts=json.loads(api(f"actions/runs/{rid}/artifacts?per_page=100"))
    assert len(artifacts["artifacts"])==artifacts["total_count"],rid
    write(ROOT/f"artifacts-{rid}.json",artifacts)
    for a in artifacts["artifacts"]:
        assert not a["expired"] and a["digest"].startswith("sha256:"),a["id"]
        path=ROOT/f"artifact-{a['id']}-{a['name']}.zip"
        path.write_bytes(api(f"actions/artifacts/{a['id']}/zip"))
        assert digest(path)==a["digest"].split(":")[1],path
        verifyzip(path)
    records.append({"run":rid,"workflowHead":head,"testedImplementation":FINAL if rid==46462505520 else A12,"jobs":count,"conclusion":"success"})
# Extract and verify the original compiler manifest, without rebuilding.
compiler=next(ROOT.glob("artifact-*-a13-compiler-evidence.zip"))
with zipfile.ZipFile(compiler) as z:
    comparison=json.loads(z.read("a13-compiler/comparison.json"))
    assert comparison["qualified"]==FINAL and len(comparison["contracts"])==27
    for rel,h in json.loads(z.read("a13-compiler/sha256.json")).items():
        assert hashlib.sha256(z.read("a13-compiler/"+rel)).hexdigest()==h,rel
# Copy exact canonical inputs and test vectors, preserving original historical records.
sources=[
"contracts/config/resource/resource-8a3-authorization-matrix.json",
"sdk/storage420/testdata/resource_identifier_vectors.json",
"sdk/storage420/testdata/a112-generated.json",
"contracts/config/resource/resource-8a2-genesis-authority-reconciliation.json",
"contracts/config/resource/resource-8a2-collateral-policy.json",
"contracts/config/resource/resource-audit-8-deployment-package.json",
"docs/audit/420RESOURCE-8A3-A3-identifiers.md",
"docs/audit/420RESOURCE-8A3-A4.1-provider-registration.md",
"docs/audit/420RESOURCE-8A3-A5.1-node-identity.md",
"docs/audit/420RESOURCE-8A3-A7.1-canonical-session.md",
"docs/audit/420RESOURCE-8A3-A7.2-session-migration.md",
"docs/audit/420RESOURCE-8A3-A7.3-session-lifecycle.md",
"docs/audit/420RESOURCE-8A3-A7.4-receipt-authority.md",
"docs/audit/420RESOURCE-8A3-A7.5-economic-boundaries.md",
"docs/audit/420RESOURCE-8A3-A11.4-deployment.md",
"docs/audit/420RESOURCE-8A3-A12-authorization.md",
"docs/audit/RESOURCE-A13-integrated-qualification.md",
"contracts/src/system/CapabilityRegistry420.sol",
"contracts/src/resource/ResourceAuthorization420.sol",
"contracts/src/resource/ResourceProviderRegistry420.sol",
"contracts/src/resource/ResourceNodeRegistry420.sol",
"contracts/src/resource/ResourceOfferRegistry420.sol",
"contracts/src/resource/ResourceSessionRegistry420.sol",
"contracts/test/ResourceGovernanceAdministration420.t.sol",
"contracts/test/ResourceGovernanceNegative420.t.sol",
"contracts/test/ResourceEmergencyBehaviour420.t.sol",
"contracts/test/ResourceSmartAccountOwnership420.t.sol",
"contracts/test/ResourceSessionPermissions420.t.sol",
"contracts/test/ResourceAccountLifecycle420.t.sol",
"contracts/foundry.toml",
]
commitments={}
for source in sources:
    revision=A13 if source=="docs/audit/RESOURCE-A13-integrated-qualification.md" else FINAL
    data=cmd("git","show",revision+":"+source)
    target=ROOT/"inputs"/source
    target.parent.mkdir(parents=True,exist_ok=True); target.write_bytes(data)
    commitments[source]={"revision":revision,"gitBlob":git("rev-parse",revision+":"+source),"sha256":digest(target)}
matrix=json.loads((ROOT/"inputs"/sources[0]).read_text())
gov=[{"contract":c,"operation":o["operation"],"principal":o["principal"],"governanceEmergency":o["governanceEmergency"],"scope":o["scope"]} for c,ops in matrix["contracts"].items() for o in ops]
write(ROOT/"governance-emergency-matrix.json",gov)
# Preserve stale findings explicitly rather than silently treating tests as proof of absent requirements.
findings=[{"contract":c,"operation":o["operation"],"historicalFinding":o["openFinding"]} for c,ops in matrix["contracts"].items() for o in ops if o["openFinding"]!="none"]
write(ROOT/"historical-matrix-observations.json",findings)
gates=["Resource contract compilation","New authorization suite","Provider collateral custody","Collateral policy","Accounting invariants","Authorization invariants","Resource lifecycle regression","Storage protocol regression","Deployment binding","CapabilityRegistry regression","Smart Account regression","SDK regression","General Indexer regression","PostgreSQL integration","Compiler artifact reconciliation","Solidity formatting","Forbidden primitive scan","Slither"]
manifest={"schema":"resource-8a3-final-evidence-v1","implementation":FINAL,"a12Candidate":A12,"a13WorkflowHead":A13,"closeoutBase":BASE,"qualificationRuns":records,"gates":{g:"passed" for g in gates},"thresholds":{"standardFuzz":50000,"hardeningFuzz":100000,"standardSequences":2048,"standardDepth":256,"hardeningSequences":4096,"hardeningDepth":384,"combinedCallsPerInvariant":2097152,"securityTimeoutMinutes":60},"inputCommitments":commitments,"externalDependencies":{"TokenV3":"INHERITED_GENESIS_V4_DEPENDENCY_NOT_RESOURCE_DEFECT","collateralPolicy":"GOV-PRE-RESOURCE-COLLATERAL; admission disabled","sessionDischarge":"RESOURCE-AUDIT-8A5","liveDeployment":"RESOURCE-AUDIT-9; no live qualification"}}
write(ROOT/"manifest.json",manifest)
(ROOT/"README.md").write_text("""# Final 8A.3 repository evidence

Original timestamped CI logs and artifact ZIPs are retained unmodified. API metadata records actual run heads and job outcomes. The A12 merge is content-identical to its tested candidate; A13 jobs explicitly check out the final implementation. The unrelated subsequent BongGoggles change does not affect these inputs.

The frozen operation matrix is a historical source inventory, not an assertion that each original finding is still open or that all future economic and deployment work is closed. Review historical observations against the qualified source and the recorded A4–A13 evidence. The separate governance matrix is derived from the original matrix. Canonical identifier catalogue and scope vectors are retained in inputs/sdk/storage420/testdata.

Provider identity packs operator address and nonzero uint96 serial. Node identity hashes typed provider, service, operator, endpoint and capacity under the node identity domain. Offer identity binds stored provider/node/service and immutable pricing, maximum units, terms and validity. Session identity binds chain, registry, consumer, offer and nonce; legacy opening always reverts. Registration consent is independent of delegation.

Grant identity is unique; the active key binds principal/component/action/scope. Component authority issues, replaces (revoking predecessor), and revokes grants. Validity and per-call/period limits are checked. Only component authority consumes; period accounting is atomic; a zero period configuration is unmetered. Resource settlement denies period-metered grants and is a single CLOSED-to-SETTLED marker, not payment or economic discharge. Smart Account scope binds account, target, selector and epoch; owner-only operations cannot be performed using session keys. Retain live migration, production policy, actual Vault identity and discharge work separately.

Token V3 discrepancy is an inherited Genesis V4 dependency, not a Resource implementation defect. No production activation or live deployment is claimed.
""")
files=sorted(p for p in ROOT.rglob("*") if p.is_file())
(ROOT/"SHA256SUMS").write_text("".join(f"{digest(p)}  {p.relative_to(ROOT)}\n" for p in files))
for line in (ROOT/"SHA256SUMS").read_text().splitlines():
    h,p=line.split("  ",1); assert digest(ROOT/p)==h,p
section="""

## RESOURCE-AUDIT-8A.3 — A14 final repository disposition

A1–A13 authorization remediation and integrated regression/security qualification are retained against final implementation `a4f304527491785f2ed136930236ac3bc0a287c3`. All 18 A13 qualification gates passed; A12 standard and hardening each passed 58/58 tests and 2,097,152 total invariant actions with zero unexpected reverts. Original successful runs 46364121074, 46364121084 and 46462505520, exact candidate provenance, original ZIPs, checksums, canonical input commitments and scope vectors are retained in [final evidence](420RESOURCE-8A3-final-evidence/manifest.json). A14 closes the repository evidence/integration scope upon merge; historical matrix observations remain explicitly retained. No live readiness is asserted. Token V3 authority mismatch remains an external Genesis V4 dependency, not a Resource implementation defect. GOV-PRE-RESOURCE-COLLATERAL approval/admission, Audit 8A5 economic discharge and Audit 9 live deployment and SDK/Indexer integration remain separate.
"""
for name in ["420RESOURCE-AUDIT-REPORT.md","420RESOURCE-AUDIT-REMEDIATION-ROADMAP.md"]:
    path=P("docs/audit")/name
    path.write_text(path.read_text()+section)
package=P(sources[5]); old=json.loads(package.read_text()); new=json.loads(package.read_text())
new["authorization_release"]["repository_closeout"]={"stage":"A14","qualified_implementation":FINAL,"status":"REPOSITORY_AUTHORIZATION_QUALIFIED_LIVE_DEFERRED","manifest":str(ROOT/"manifest.json"),"checksum_manifest":str(ROOT/"SHA256SUMS"),"external_token_v3_dependency":"GENESIS_V4_NOT_RESOURCE_DEFECT"}
assert new["repository_ready"] is False and new["live_qualified"] is False
assert new["authorization_release"]["production_admission"]==old["authorization_release"]["production_admission"]
assert new["authorization_release"]["dependency_commitment"]==old["authorization_release"]["dependency_commitment"]
package.write_text(json.dumps(new,indent=2)+"\n")
print("Original evidence verified:",len(files),"files; 19 successful jobs; final implementation",FINAL)
