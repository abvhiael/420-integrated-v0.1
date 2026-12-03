#!/usr/bin/env python3
"""Qualify intentional 8A3 ABI/bytecode changes without rewriting historical evidence."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
BASE = "5308e7fcfe14db640619ede99a5c3b545c7a5508"
spec = importlib.util.spec_from_file_location("historical", ROOT / "scripts/resource-8a2-artifacts.py")
historical = importlib.util.module_from_spec(spec)
spec.loader.exec_module(historical)
ALLOWED_SOURCE_CHANGES = {
    "contracts/src/resource/ResourceAuthorization420.sol",
    "contracts/src/resource/ResourceProviderRegistry420.sol",
    "contracts/src/resource/ResourceIds420.sol",
    "contracts/src/resource/ResourceNodeRegistry420.sol",
    "contracts/src/resource/ResourceOfferRegistry420.sol",
    "contracts/src/resource/ResourceSessionRegistry420.sol",
    # A8: explicit source changes, not a wildcard or an inferred allowlist.
    "contracts/src/resource/StorageAgreementRegistry420.sol",
    "contracts/src/resource/StorageCapacityRegistry420.sol",
    "contracts/src/resource/StorageObjectManifestRegistry420.sol",
    "contracts/src/resource/StorageProofRegistry420.sol",
    "contracts/src/resource/StorageProofSchemeRegistry420.sol",
    "contracts/src/resource/StorageSettlementRegistry420.sol",
}

# A9.2: explicit additions to the previously reviewed cumulative source set.
ALLOWED_SOURCE_CHANGES.update({
    "contracts/src/resource/ResourcePolicyRegistry420.sol",
    "contracts/src/resource/ResourceProviderCollateral420.sol",
    "contracts/src/resource/ResourceReceiptRegistry420.sol",
    "contracts/src/resource/ResourceSessionBoundary420.sol",
    "contracts/src/resource/StorageCommitmentRegistry420.sol",
})

# 8A.5: reviewed economic settlement implementation and Vault obligation protection.
ALLOWED_SOURCE_CHANGES.update({
    "contracts/src/resource/ResourcePaymentSettlement420.sol",
    "contracts/src/resource/StorageFullCiphertextVerifier420.sol",
    "contracts/src/resource/StorageProofChallengeRegistry420.sol",
    "contracts/src/resource/StoragePrivateWitnessVerifier420.sol",
    "contracts/src/vault/AssetVault420.sol",
})

def abi_parameter(name, typ):
    return {"name": name, "type": typ, "internalType": typ}

def abi_function(name, mutability, inputs, outputs):
    return {"type": "function", "name": name, "stateMutability": mutability,
            "inputs": [abi_parameter(*p) for p in inputs],
            "outputs": [abi_parameter(*p) for p in outputs]}

A8_ABI_ADDITIONS = {
    "StorageCapacityRegistry420": [
        abi_function("bindAgreementRegistry", "nonpayable", [("registry", "address")], []),
    ],
    "StorageAgreementRegistry420": [
        # 8A.8: cancelled reservations may be released before their expiry.
        abi_function("reservationCancelled", "view", [("agreementId", "bytes32")], [("", "bool")]),
        abi_function("reservationTerms", "view", [("agreementId", "bytes32")],
                     [("nodeId", "bytes32"), ("sizeBytes", "uint128"),
                      ("endTime", "uint64"), ("proposed", "bool")]),
    ],
}

def abi_error(name):
    return {"type": "error", "name": name, "inputs": []}

A92_ABI_ADDITIONS = {
    "ResourceAuthorization420": [
        abi_error("OwnerAuthorizationRequired"), abi_error("SessionScopeRequired"),
        abi_function("sessionSigner", "view", [("principal", "address")], [("signer", "address")]),
        abi_function("requireOwnerExecution", "view", [("principal", "address")], []),
        abi_function("requireNodeSessionScope", "view", [("principal", "address"), ("providerId", "bytes32"), ("nodeId", "bytes32"), ("action", "bytes32")], []),
        abi_function("requireSettlementSessionScope", "view", [("principal", "address"), ("sessionId", "bytes32"), ("amount", "uint256")], []),
    ],
}
for _name in ("ResourcePolicyRegistry420", "ResourceProviderCollateral420",
              "StorageCapacityRegistry420", "StorageCommitmentRegistry420",
              "StorageProofSchemeRegistry420", "StorageProofRegistry420",
              "StorageObjectManifestRegistry420", "StorageSettlementRegistry420",
              "StorageAgreementRegistry420"):
    A92_ABI_ADDITIONS[_name] = [abi_error("OwnerAuthorizationRequired")]

def inplace_type(label, size):
    return {"encoding": "inplace", "label": label, "numberOfBytes": str(size)}

BYTES32 = inplace_type("bytes32", 32)
A8_STORAGE_APPEND = {
    # 8A.8: permanently prevent reuse of a backing agreement across placements.
    "StorageObjectManifestRegistry420": [
        {"label": "_usedAgreement", "slot": "3", "offset": 0,
         "type": {"encoding": "mapping", "label": "mapping(bytes32 => bool)",
                  "numberOfBytes": "32", "key": BYTES32, "value": inplace_type("bool", 1)}},
    ],
    "StorageProofSchemeRegistry420": [
        {"label": "_verifierCodeHash", "slot": "1", "offset": 0,
         "type": {"encoding": "mapping", "label": "mapping(bytes32 => bytes32)",
                  "numberOfBytes": "32", "key": BYTES32, "value": BYTES32}},
    ],
    "StorageCapacityRegistry420": [
        {"label": "_agreementRegistry", "slot": "3", "offset": 0,
         "type": inplace_type("address", 20)},
        {"label": "_agreementRegistryCodeHash", "slot": "4", "offset": 0,
         "type": BYTES32},
    ],
}

def check_a8_abi(name, removed, added):
    assert not removed, (name, "unapproved ABI removal", removed)
    expected = A8_ABI_ADDITIONS.get(name, [])
    assert sorted(map(historical.canonical, added)) == sorted(map(historical.canonical, expected)), (
        name, "unapproved ABI delta", added, expected)

def check_a8_layout(name, oldlayout, newlayout):
    expected = oldlayout + A8_STORAGE_APPEND.get(name, [])
    assert newlayout == expected, (name, "unapproved storage delta", newlayout, expected)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--out", required=True, type=Path)
    args = parser.parse_args()
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=False)
    head = historical.run(["git", "rev-parse", "HEAD"]).strip()
    changes = set(historical.run(["git","diff","--name-only",BASE,head,"--",
                                  "contracts/src","contracts/foundry.toml"]).splitlines())
    # Unrelated changes on main must not be mistaken for Resource changes.
    relevant = {p for p in changes if p.startswith(("contracts/src/resource/","contracts/src/vault/"))
                or p == "contracts/foundry.toml"}
    assert relevant == ALLOWED_SOURCE_CHANGES, ("unexpected Resource source delta", sorted(relevant))
    package = json.loads((ROOT/"contracts/config/resource/resource-audit-8-deployment-package.json").read_text())
    names = [x["contract"] for x in package["deployment_order"] if x["contract"] != "ProtocolRegistry"]
    assert len(names) == 16 and len(set(names)) == 16
    with tempfile.TemporaryDirectory() as tmp:
        tmp = Path(tmp)
        work = tmp/"baseline"
        historical.run(["git","worktree","add","--detach",str(work),BASE])
        try:
            before = historical.compile_revision(work,tmp/"before-stage",names,out/"before")
            after = historical.compile_revision(ROOT,tmp/"after-stage",names,out/"after")
        finally:
            historical.run(["git","worktree","remove","--force",str(work)])
    report = []
    metering = "bindReceiptRegistry" in (ROOT/"contracts/src/resource/ResourceSessionRegistry420.sol").read_text()
    for name in names:
        old,new = before[name],after[name]
        oldabi = {historical.canonical(a):a for a in old["abi"]}
        newabi = {historical.canonical(a):a for a in new["abi"]}
        removed = [oldabi[k] for k in sorted(oldabi.keys()-newabi.keys())]
        added = [newabi[k] for k in sorted(newabi.keys()-oldabi.keys())]
        all_added = added[:]
        for expected in A92_ABI_ADDITIONS.get(name, []):
            assert expected in added, (name, "missing approved A9.2 ABI", expected, added)
            added.remove(expected)
        if metering and name in {"ResourceSessionRegistry420", "ResourceReceiptRegistry420"}:
            names8a4 = {"UsageAcknowledged", "UsageDisputed", "UsageFinalized", "SessionExpired", "ReceiptRegistryBound", "acknowledgeUsage", "disputeUsage", "finalizeExpiredSession", "getMetering", "bindReceiptRegistry", "receiptRegistry", "receiptRegistryCodeHash", "acknowledgedReceipt"} if name == "ResourceSessionRegistry420" else {"matchesReceipt"}
            extra = [x for x in added if x.get("name") in names8a4]
            assert {x["name"] for x in extra} == names8a4, (name, extra)
            added = [x for x in added if x not in extra]
        if name == "ResourceSessionRegistry420":
            # Legacy selector remains but deliberately rejects arbitrary IDs.
            assert len(removed)==1 and removed[0]["name"]=="openSession", removed
            assert len(added)==2 and {a["name"] for a in added}=={"openSession","openCanonicalSession"}, added
            legacy = next(a for a in added if a["name"]=="openSession")
            assert legacy["stateMutability"]=="pure" and [x["type"] for x in legacy["inputs"]]==[x["type"] for x in removed[0]["inputs"]]
            canonical = next(a for a in added if a["name"]=="openCanonicalSession")
            assert [x["type"] for x in canonical["inputs"]]==["bytes32","uint128","uint64","uint256"]
            assert [x["type"] for x in canonical["outputs"]]==["bytes32"]
            assert canonical["stateMutability"]=="payable"
        elif name == "ResourceProviderRegistry420":
            assert not removed and len(added)==3 and {a["name"] for a in added}=={"canonicalProviderId","setRegistrationConsent","RegistrationConsentChanged"}, added
            expected = {"canonicalProviderId": ["address","uint96"], "setRegistrationConsent": ["bytes32","address","bytes32","bytes32"], "RegistrationConsentChanged": ["bytes32","bytes32"]}
            assert all([x["type"] for x in a["inputs"]]==expected[a["name"]] for a in added)
        elif name == "ResourceNodeRegistry420":
            expected = {"canonicalNodeId": ["bytes32","bytes32","address","bytes32","bytes32"],
                        "setNodeRegistrationConsent": ["bytes32","bytes32","address"],
                        "NodeRegistrationConsentChanged": ["bytes32","bytes32"]}
            assert not removed and len(added)==3 and {a["name"] for a in added}==set(expected), added
            assert all([x["type"] for x in a["inputs"]]==expected[a["name"]] for a in added)
        elif name == "ResourceOfferRegistry420":
            assert not removed and len(added)==1 and added[0]["name"]=="canonicalOfferId", added
            canonical = added[0]
            assert canonical["type"]=="function" and canonical["stateMutability"]=="view"
            assert [x["type"] for x in canonical["inputs"]]==["bytes32","uint128","uint128","bytes32","uint64"]
            assert [x["type"] for x in canonical["outputs"]]==["bytes32"]
        elif name == "StorageSettlementRegistry420":
            before_reserve = abi_function("reserveWindows", "nonpayable", [("settlementId","bytes32"),("fromWindow","uint32"),("count","uint32")], [])
            after_reserve = dict(before_reserve, stateMutability="payable")
            assert removed == [before_reserve], (name, "unexpected removed ABI", removed)
            event = {"type":"event","name":"StorageEscrowApproved","anonymous":False,"inputs":[
                dict(abi_parameter("vault","address"),indexed=True),
                dict(abi_parameter("runtimeHash","bytes32"),indexed=False),
                dict(abi_parameter("assetPolicy","bytes32"),indexed=False),
                dict(abi_parameter("releasePolicy","bytes32"),indexed=False)]}
            expected = [after_reserve,event,
                abi_function("approveEscrow","nonpayable",[("candidate","address"),("expectedRuntimeHash","bytes32"),("assetPolicy","bytes32"),("releasePolicy","bytes32")],[]),
                abi_function("custodyInvariant","view",[("id","bytes32")],[("","bool")]),
                abi_function("dischargeEvidence","view",[("agreementId","bytes32"),("id","bytes32")],[("","bool")])]
            for getter, key, value in [("funded420","bytes32","uint256"),("reserved420","bytes32","uint256"),("outstanding420","address","uint256"),("vaultCodeHash","bytes32","bytes32")]:
                expected.append(abi_function(getter,"view",[("",key)],[("",value)]))
            for getter,value in [("approvedEscrow","address"),("approvedEscrowCodeHash","bytes32"),("approvedAssetPolicy","bytes32"),("approvedReleasePolicy","bytes32")]:
                expected.append(abi_function(getter,"view",[],[("",value)]))
            expected.append(abi_function("productionVerifier","view",[],[("","address")]))
            expected[-1]["outputs"][0]["internalType"]="contract StorageFullCiphertextVerifier420"
            assert sorted(map(historical.canonical,added)) == sorted(map(historical.canonical,expected)), (name,"unexpected 8A.6/8A.7 ABI",added,expected)
        elif name in {"StorageProofRegistry420","StorageProofSchemeRegistry420"}:
            assert not removed, (name,removed)
            expected = [abi_function("FULL_CIPHERTEXT_SPEC","view",[],[("","bytes32")])]
            if name == "StorageProofRegistry420":
                expected += [abi_function(n,"view",[("","bytes32")],[("","bytes32")]) for n in ("productionProofSpec","productionProofVerifierHash","productionProofAgreement")]
                expected += [abi_function("bindProductionAgreements","nonpayable",[("registry","address")],[]),abi_function("productionAgreements","view",[],[("","address")])]
                expected[-1]["outputs"][0]["internalType"]="contract StorageAgreementRegistry420"
                expected += [abi_function("isProductionAgreement","view",[("registry","address"),("agreementId","bytes32")],[("","bool")]),abi_function("matchesProductionReceipt","view",[("proofId","bytes32"),("agreementId","bytes32"),("challengeId","bytes32"),("epoch","uint64")],[("","bool")])]
                expected += [
                    abi_function("challengeScheduler","view",[],[("","address")]),
                    abi_function("challengeSchedulerCodeHash","view",[],[("","bytes32")]),
                    abi_function("bindChallengeScheduler","nonpayable",[("scheduler","address"),("expectedCodeHash","bytes32")],[]),
                    abi_function("privateWindowReceipt","view",[("","bytes32"),("","uint32")],[("","bytes32")]),
                    abi_function("submitPrivateWindowProof","nonpayable",[("agreementId","bytes32"),("index","uint32"),("proof","bytes")],[("proofId","bytes32")]),
                    abi_function("payableWindowReceipt","view",[("proofId","bytes32"),("agreementId","bytes32"),("index","uint32"),("epoch","uint64")],[("","bool")]),
                    abi_function("hasPayableWindowReceipt","view",[("agreementId","bytes32"),("index","uint32"),("epoch","uint64")],[("","bool")]),
                    abi_function("matchesPrivateWindowReceipt","view",[("proofId","bytes32"),("agreementId","bytes32"),("index","uint32"),("epoch","uint64")],[("","bool")]),
                    {"type":"event","name":"ChallengeSchedulerBound","anonymous":False,"inputs":[dict(abi_parameter("scheduler","address"),indexed=True),dict(abi_parameter("codeHash","bytes32"),indexed=False)]}]
                next(x for x in expected if x["name"]=="challengeScheduler")["outputs"][0]["internalType"]="contract IStorageChallengeScheduler420"
            else:
                expected += [abi_function("isProductionScheme","view",[("id","bytes32")],[("","bool")]),abi_function("verifierCodeHash","view",[("id","bytes32")],[("","bytes32")])]
            if name == "StorageProofRegistry420":
                expected += [abi_function("receiptProvenance","view",[("","bytes32")],[("","bytes32")]), {"type":"event","name":"StorageProofProvenanceRecorded","anonymous":False,"inputs":[dict(abi_parameter("proofId","bytes32"),indexed=True),dict(abi_parameter("provenance","bytes32"),indexed=True)]}]
            else:
                expected += [abi_function("PRIVATE_WITNESS_SPEC","view",[],[("","bytes32")]),abi_function("schemeProvenance","view",[("","bytes32")],[("","bytes32")]),abi_function("registerPrivateWitnessScheme","nonpayable",[("id","bytes32"),("verifier","address"),("adapterHash","bytes32"),("provenance","bytes32"),("delay","uint64")],[]),{"type":"event","name":"StorageVerifierProvenanceBound","anonymous":False,"inputs":[dict(abi_parameter("schemeId","bytes32"),indexed=True),dict(abi_parameter("provenanceId","bytes32"),indexed=True)]}]
            assert sorted(map(historical.canonical,added)) == sorted(map(historical.canonical,expected)), (name,added,expected)
        else:
            check_a8_abi(name, removed, added)
        oldlayout = historical.normalized_layout(old["storageLayout"])
        newlayout = historical.normalized_layout(new["storageLayout"])
        if name in {"ResourceProviderRegistry420", "ResourceNodeRegistry420"}:
            assert newlayout[:-1]==oldlayout and newlayout[-1]["label"]=="_registrationConsent" and newlayout[-1]["type"]["label"]=="mapping(bytes32 => bytes32)", (name,"unapproved layout delta")
        elif metering and name == "ResourceSessionRegistry420":
            assert newlayout[:len(oldlayout)] == oldlayout
            assert [x["label"] for x in newlayout[len(oldlayout):]] == ["_metering", "receiptRegistry", "receiptRegistryCodeHash", "acknowledgedReceipt"], newlayout
        elif name == "StorageSettlementRegistry420":
            assert newlayout[:len(oldlayout)] == oldlayout, (name,"existing layout changed")
            expected = [("funded420","mapping(bytes32 => uint256)"),("outstanding420","mapping(address => uint256)"),("vaultCodeHash","mapping(bytes32 => bytes32)"),("reserved420","mapping(bytes32 => uint256)"),("approvedEscrow","address"),("approvedEscrowCodeHash","bytes32"),("approvedAssetPolicy","bytes32"),("approvedReleasePolicy","bytes32"),("entered","uint256")]
            assert [(x["label"],x["type"]["label"]) for x in newlayout[len(oldlayout):]] == expected, (name,"unapproved appended layout",newlayout)
        elif name == "StorageProofRegistry420":
            assert newlayout[:len(oldlayout)] == oldlayout
            assert [(x["label"],x["type"]["label"]) for x in newlayout[len(oldlayout):]] == [("productionProofSpec","mapping(bytes32 => bytes32)"),("productionProofVerifierHash","mapping(bytes32 => bytes32)"),("productionProofAgreement","mapping(bytes32 => bytes32)"),("productionAgreements","contract StorageAgreementRegistry420"),("receiptProvenance","mapping(bytes32 => bytes32)"),("challengeScheduler","contract IStorageChallengeScheduler420"),("challengeSchedulerCodeHash","bytes32"),("privateWindowReceipt","mapping(bytes32 => mapping(uint32 => bytes32))")], newlayout
        elif name == "StorageProofSchemeRegistry420":
            check_a8_layout(name, oldlayout, newlayout[:-1])
            assert newlayout[-1] == {"label":"schemeProvenance","slot":"2","offset":0,"type":{"encoding":"mapping","label":"mapping(bytes32 => bytes32)","numberOfBytes":"32","key":BYTES32,"value":BYTES32}}, newlayout
        else:
            check_a8_layout(name, oldlayout, newlayout)
        report.append({"contract":name,"removedABI":removed,"addedABI":all_added,"storagePreserved":True, "appendedStorage":newlayout[len(oldlayout):],
                       "oldSourceBlob":old["sourceBlob"],"newSourceBlob":new["sourceBlob"],
                       "oldRuntime":old["runtimeBytecodeTemplate"],"newRuntime":new["runtimeBytecodeTemplate"]})
    historical.write(out/"comparison.json",{"baseline":BASE,"qualified":head,"contracts":report,
                      "authorizedSourceChanges":sorted(ALLOWED_SOURCE_CHANGES),
                      "actualSourceChanges":sorted(relevant),
                      "scopeMigration":"Provider/node/session grants must be regenerated; legacy session selector deliberately rejects. Offers require canonical immutable payload identifiers."})
    historical.write(out/"sha256.json",{str(f.relative_to(out)):hashlib.sha256(f.read_bytes()).hexdigest()
                     for f in sorted(out.rglob("*.json"))})
    print("Verified 8A3 compiler comparison for",len(report),"contracts at",head)
if __name__=="__main__":
    main()
