#!/usr/bin/env python3
from __future__ import annotations
import json
import re
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]
ROADMAP=ROOT/"docs/audit/420AI-AUDIT-REMEDIATION-ROADMAP.md"
EVIDENCE=ROOT/"docs/audit/420AI-AUDIT-QUALIFICATION-EVIDENCE.json"
DOC=ROOT/"docs/apps/ai/pretestnet-qualification.md"
WORKFLOW=ROOT/".github/workflows/420ai-audit.yml"
PKG=ROOT/"services/420ai-provider/package.json"
DEPLOY=ROOT/"contracts/config/ai/ai-audit-9-deployment-package.json"
errors=[]
SCOPE=ROOT/"contracts/config/ai/testnet-launch-scope.json"

for p in [ROADMAP,EVIDENCE,DOC,WORKFLOW,PKG,DEPLOY,SCOPE]:
    if not p.is_file(): errors.append(f"missing required file: {p.relative_to(ROOT)}")

if not errors:
    roadmap=ROADMAP.read_text()
    evidence=json.loads(EVIDENCE.read_text())
    doc=DOC.read_text()
    workflow=WORKFLOW.read_text()
    pkg=json.loads(PKG.read_text())
    deploy=json.loads(DEPLOY.read_text())

    for token in [
        "AI-AUDIT-9 — deployment and Genesis materialization",
        "Repository-side status: COMPLETE",
        "AI-AUDIT-10 — exact-head pre-testnet qualification",
        "AI-AUDIT-11 — production-equivalent testnet qualification",
        "BLOCKED until the production-equivalent 420Integrated testnet"
    ]:
        if token not in roadmap: errors.append(f"roadmap missing: {token}")

    if evidence.get("step_qualifications",{}).get("AI-AUDIT-9",{}).get("status")!="COMPLETE":
        errors.append("AI-AUDIT-9 durable evidence is not COMPLETE")

    required_doc_tokens=[
        "forge clean","AI*420.t.sol","RegistryApiReconciliation420.t.sol",
        "RegistryIdentityNames420.t.sol","Identity420Compatibility.t.sol",
        "Slither","npm run build","no tracked or untracked repository drift"
    ]
    for token in required_doc_tokens:
        if token not in doc: errors.append(f"pretestnet doc missing: {token}")

    for token in [
        "pretestnet-qualification:","pretestnet-security:",
        "Verify exact AI qualification head","forge clean",
        "RegistryApiReconciliation420.t.sol","RegistryIdentityNames420.t.sol",
        "Identity420Compatibility.t.sol","Targeted AI Slither high-severity gate",
        "Verify no repository drift"
    ]:
        if token not in workflow: errors.append(f"workflow missing: {token}")

    if pkg.get("scripts",{}).get("build")!="npm test":
        errors.append("provider package must expose deterministic build qualification")

    scope=json.loads(SCOPE.read_text())
    browser=json.loads((ROOT/"ai/web/runtime-config.json").read_text())
    scope_id="420ai-testnet-single-inference-v1"
    if scope.get("schema")!=scope_id or browser.get("launchScope")!=scope_id or deploy.get("launchScope")!=scope_id:
        errors.append("AI launch scope identity drift")
    lane=scope.get("lane",{})
    fields={"modelVersion","deployment","provider","resource","paymentAsset","pricingPolicy","verificationProfile"}
    if scope.get("status")!="RELEASE_PENDING" or lane.get("workload")!="text_inference" or set(lane)!=fields|{"workload"} or any(lane.get(k) is not None for k in fields):
        errors.append("pending single-inference lane contains unapproved deployment identity")
    expected_features=dict(walletConnection=True,requestCreation=False,requestCancellation=False,disputeOpening=False,fundingDisplay=True)
    if scope.get("browserFeatures")!=expected_features or browser.get("features")!=expected_features:
        errors.append("pending AI browser scope must keep mutations disabled")
    api=(ROOT/"420-indexer/src/api-contract.ts").read_text()
    routes=re.findall(r"method: '([^']+)', path: '(/v1/ai/[^']+)'",api)
    public=scope.get("publicReadApi",{})
    if (not routes or any(method!="GET" for method,_ in routes) or sorted(path for _,path in routes)!=sorted(public.get("routes",[]))
        or public.get("method")!="GET" or public.get("schema")!=browser["readApi"]["schema"] or public.get("authoritative") is not False):
        errors.append("AI Indexer read-only launch surface drift")
    expected_transitions={"activation","request","funding","match","execution","verification","dispute","settlement","publication"}
    transitions=scope.get("transitions",{})
    if set(transitions)!=expected_transitions or any(not v.get("authority") or not v.get("evidence") for v in transitions.values()):
        errors.append("AI launch transition authority incomplete")
    for path,tokens in {
        "AIJobManager.sol":["bindComputeAdapter(address adapter) external onlyGovernance","_requester(jobId)","onlyComputeAdapter"],
        "AIJobEscrow.sol":["revert DirectCustodyDisabled()","onlySettlementAdapter"],
        "AIReputationRegistry.sol":["bindTrustAdapter(address adapter) external onlyGovernance","onlyTrustAdapter"],
        "AIComputeAdapter420.sol":["function syncVerifiedEntitlement","function observeSettlement","function observeRefund"],
    }.items():
        source=(ROOT/"contracts/src/ai"/path).read_text()
        if any(token not in source for token in tokens):
            errors.append(f"AI launch authority anchor drift: {path}")
    addresses={row["contract"]:row["address"] for row in deploy["frozenPredeploys"]}
    if browser["contracts"]["jobManager"]!=addresses["AIJobManager.sol"] or browser["contracts"]["jobEscrow"]!=addresses["AIJobEscrow.sol"]:
        errors.append("AI browser frozen address mismatch")

    live=deploy.get("liveFields",{})
    for key,value in live.items():
        if value not in (None,{},[]):
            errors.append(f"AI-AUDIT-9 live field must remain unset before testnet: {key}")

if errors:
    print("420AI AI-AUDIT-10 pre-testnet verifier FAILED")
    for e in errors: print(f"- {e}")
    raise SystemExit(1)
print("420AI AI-AUDIT-10 pre-testnet verifier PASSED")
