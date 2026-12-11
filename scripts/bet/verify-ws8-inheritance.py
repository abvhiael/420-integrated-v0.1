#!/usr/bin/env python3
"""Preserve historical green owner evidence without rerunning unrelated suites."""
import hashlib
import io
import json
import re
import zipfile
import os
import subprocess
import urllib.request
import urllib.error
import urllib.parse

SOURCE = "0bf8aede5ed1675493017d5e054f972abcede24c"
subprocess.run(["git", "fetch", "--no-tags", "origin", SOURCE], check=True)
paths = subprocess.check_output([
    "git", "ls-tree", "-r", "--name-only", SOURCE, "--",
    "contracts/src/bet", "clients/420bet-poker/crypto", "clients/420bet-poker/zkshuffle",
], text=True).splitlines()
# Only the module declaration is normalized to its already-resolved historical
# dependencies. It receives fresh qualification in the WS8 compiled-relation /
# all-proof verification job; it is not asserted byte-identical to old go.mod.
paths = [p for p in paths if not p.endswith(("/go.mod", "/go.sum"))]
# 5A.5 changes these native/replay owners. Their old green result is explicitly
# NOT inherited: the Level 2 workflow requires fresh execution and an exact-SHA
# report from all affected native owners plus both independent replay models.
fresh = {
    'contracts/src/bet/PokerConfidentialDeal420.sol',
    'contracts/src/bet/PokerSeatLedger420.sol',
    'contracts/src/bet/PokerHandRank420.sol',
    'contracts/src/bet/PokerCanonicalRake420.sol',
    'clients/420bet-poker/crypto/nlhe-economics.mjs',
    'clients/420bet-poker/crypto/nlhe-pot-reference.mjs',
    'contracts/src/bet/PokerNLHEBetting420.sol',
    'contracts/src/bet/PokerActionDisputeClock420.sol',
    'contracts/src/bet/PokerNativeOutcome420.sol',
    'clients/420bet-poker/zkshuffle/triage_slither_poker.py',
    'clients/420bet-poker/crypto/nlhe-betting.mjs',
    'clients/420bet-poker/crypto/nlhe-betting.test.mjs',
    'clients/420bet-poker/crypto/nlhe-independent-verifier.mjs',
    'clients/420bet-poker/crypto/nlhe-independent-verifier.test.mjs',
}
# Shared financial owners have new accounting semantics. Their historical
# native result is not inherited; the mandatory WS8 financial execution
# step and existing funded-hand/native/replay jobs qualify the current SHA.
financial = {
    "contracts/src/bet/BankrollVault420.sol",
    "contracts/src/bet/BetEconomics420.sol",
    "contracts/src/bet/SettlementEngine420.sol",
    "contracts/src/bet/RiskManager420.sol",
}
# RANDOM-AUDIT-5.2 changes the shared betting randomness authority.
# Its historical approval is not inherited. The WS8 authority regression
# must execute the actual canonical router and terminal wager lifecycle.
randomness_authority = {
    "contracts/src/bet/RandomnessRouter420.sol",
}
randomness_tests = {
    "contracts/test/BetRandomness420.t.sol",
    "contracts/test/BetRandomnessTerminal420.t.sol",
    "contracts/test/helpers/CanonicalBetFixture.sol",
    "contracts/test/BetDiceVerticalSlice420.t.sol",
    "contracts/test/BetKenoVerticalSlice420.t.sol",
    "contracts/test/BetPlinkoVerticalSlice420.t.sol",
    "contracts/test/BetRouletteVerticalSlice420.t.sol",
    "contracts/test/BetBlackjackVerticalSlice420.t.sol",
    "contracts/test/BetReferenceSlotVerticalSlice420.t.sol",
}
# Fantasy draft request binding is independently qualified, never inherited from Poker.
fantasy_binding = {
    "contracts/src/bet/fantasy/FantasySeasonActions420.sol",
    "contracts/src/bet/fantasy/FantasySeasonEscrow420.sol",
}
# Casino and local deployment owners are not inherited from Poker; current consumer qualification is mandatory.
consumer_owners = {"contracts/src/bet/CrashV1420.sol","contracts/src/bet/MinesV1420.sol","contracts/src/bet/VideoPokerDealV1420.sol","contracts/src/bet/VideoPokerDrawV1420.sol","contracts/src/bet/local/DiceLocalCanonicalVerifier420.sol"}
consumer_tests = {"contracts/test/BetCrashV1420.t.sol","contracts/test/BetCanonicalCasinoConsumers420.t.sol"}
# Dice payout and shared wager entry points receive fresh candidate tests in
# the WS8 financial job. Historical Poker proof inputs remain byte-pinned.
dice_owners = {
    "contracts/src/bet/BetIds420.sol",
    "contracts/src/bet/DiceV1420.sol",
    "contracts/src/bet/DiceV2420.sol",
    "contracts/src/bet/WagerRouter420.sol",
}
# Sportsbook owners require independent exact-candidate qualification, not Poker inheritance.
sports_owners = {
    "contracts/src/bet/sports/SportsFundedTickets420.sol",
    "contracts/src/bet/sports/SportsOddsIngestion420.sol",
    "contracts/test/sports-5d4/SportsFundedTickets420.t.sol",
    "contracts/test/sports-5d6/SportsOracleOutcomeGate420.t.sol",
    "contracts/test/sports-5d6/SportsRealOracleRouterIntegration420.t.sol",
}
paths = [p for p in paths if p not in sports_owners | dice_owners | fresh | financial | randomness_authority | fantasy_binding | consumer_owners]
subprocess.run(["git", "diff", "--exit-code", SOURCE, "HEAD", "--", *paths], check=True)
repo = os.environ["GITHUB_REPOSITORY"]
def get(path):
    req = urllib.request.Request("https://api.github.com/repos/" + repo + "/" + path,
        headers={"Authorization": "Bearer " + os.environ["GH_TOKEN"], "Accept": "application/vnd.github+json"})
    with urllib.request.urlopen(req, timeout=30) as response:
        return json.load(response)
# Retain the original run and job provenance even though its artifacts aged out.
def verify_run(run, source, expected_jobs):
    record = get(f"actions/runs/{run}")
    assert record["head_sha"] == source and record["conclusion"] == "success"
    assert record["path"] == ".github/workflows/420bet-poker-ws7-consolidated-adversarial.yml"
    jobs = {j["id"]: j for j in get(f"actions/runs/{run}/jobs?per_page=100")["jobs"]}
    for ident, name in expected_jobs.items():
        assert jobs[ident]["name"] == name and jobs[ident]["conclusion"] == "success"

verify_run(40054572031, SOURCE, {
    120754573959: "cryptographic-attacks", 120754573705: "replay-and-economics",
    120757802960: "consolidated-gate",
})
REPLACEMENT = "df0b31c6dcc2fbd30ae0d1919d46207d0cbbaa44"
RUN = 47379268190
verify_run(RUN, REPLACEMENT, {
    145203406761: "cryptographic-attacks", 145203406697: "replay-and-economics",
    145214672552: "consolidated-gate",
})
subprocess.run(["git", "fetch", "--no-tags", "origin", REPLACEMENT], check=True)
# Preserve the historical proof input trees, compiler configuration, exact
# WS7 workflow and every other historical source/test path by default.
# Enumerate the financial changes explicitly, never a wildcard exclusion.
# Other application changes are outside the inherited Poker result; their
# own qualification workflows remain required independently.
financial_related = {
    "contracts/test/BetBankrollRisk420.t.sol",
    "contracts/test/BetWagerAcceptance420.t.sol",
    "contracts/src/bet/BetCasinoProfitAccounting420.sol",
    "contracts/src/bet/BetFantasyProfitEpochSource420.sol",
    "contracts/src/bet/BetGenesisCapitalization420.sol",
    "contracts/src/bet/BetGovernedProfitEpoch420.sol",
    "contracts/src/bet/BetProfitAccounting420.sol",
    "contracts/src/bet/BetTreasuryExpenseEpochSource420.sol",
    "contracts/test/BetCasinoEmergencyConvergence420.t.sol",
    "contracts/test/BetCasinoSettlementInvariant420.t.sol",
    "contracts/test/BetGenesisCapitalization420.t.sol",
    "contracts/test/BetGovernedProfitEpoch420.t.sol",
    "contracts/test/BetProfitAccounting420.t.sol",
    "contracts/test/BetTerminalPathInvariant420.t.sol",
}
other_application = {
    # Standalone native test funding adapter and its dedicated integration suite.
    # No Poker proof approval is inherited for these files; the separate
    # 420Bet Test Funding Authority workflow must qualify them.
    "contracts/src/bet/BetTestFundingAuthority420.sol",
    "contracts/test/BetTestFundingAuthority420.t.sol",
    "contracts/src/bet/fantasy/FantasyContestEngine420.sol",
    "contracts/src/bet/fantasy/FantasyDisputeController420.sol",
    "contracts/src/bet/fantasy/FantasyFormatEscrow420.sol",
    "contracts/src/bet/fantasy/FantasySeasonEscrow420.sol",
    "contracts/src/bet/fantasy/FantasySlateBook420.sol",
    "contracts/src/exchange/ExchangeFeeRouter420.sol",
    "contracts/src/revenue/DevelopmentCompensationVault420.sol",
    "contracts/src/treasury/TreasuryReleaseExecutor420.sol",
    "contracts/test/DevelopmentCompensationAdversarial420.t.sol",
    "contracts/test/ExchangeFeeSettlement420.t.sol",
    "contracts/test/FounderWalletClaimsAndCompensation420.t.sol",
    "contracts/test/TreasuryNativeVaultIntegration420.t.sol",
    "contracts/test/fantasy/FantasyContestEngine420.t.sol",
}
# The NHL dispute regression has its own successful Daily NHL qualification.
# Pin the precise independently qualified test revision; subsequent changes
# must receive new evidence rather than inheriting this classification.
fantasy_dispute_tests = {
    "contracts/test/fantasy/FantasyDisputeController420.t.sol",
}
changed = set(subprocess.check_output([
    "git", "diff", "--name-only", "--no-renames", REPLACEMENT, "HEAD", "--",
    "contracts/src", "contracts/test", "contracts/foundry.toml",
    "contracts/remappings.txt", "contracts/lib", "clients/420bet-poker",
    ".github/workflows/420bet-poker-ws7-consolidated-adversarial.yml",
], text=True).splitlines())
# These already-merged application and core-randomness changes are outside
# historical Poker proof approval. Pin their exact state at the BET-R2
# comparison base; subsequent drift still requires independent classification.
preexisting_owners = {
    "contracts/src/ai/AIComputeAdapter420.sol",
    "contracts/src/ai/AIJobManager.sol",
    "contracts/src/attention/AttentionConsentRegistry420.sol",
    "contracts/src/attention/AttentionProofRegistry420.sol",
    "contracts/src/attention/AttentionRewardRegistry420.sol",
    "contracts/src/attention/AttentionRouter420.sol",
    "contracts/src/compute/ComputeEscrowFunding420.sol",
    "contracts/src/compute/ComputeJobRegistry420.sol",
    "contracts/src/interop/InteropCheckpointRegistry420.sol",
    "contracts/src/interop/InteropNamespaceRegistry420.sol",
    "contracts/src/interop/InteropProviderRegistry420.sol",
    "contracts/src/interop/InteropRouter420.sol",
    "contracts/src/randomness/Bn254MultiProvider420.sol",
    "contracts/src/randomness/Bn254RandomnessVerifier420.sol",
    "contracts/src/randomness/Bn254Threshold420.sol",
    "contracts/src/randomness/RandomnessRouteRegistry420.sol",
    "contracts/src/randomness/RandomnessRouter420.sol",
    "contracts/src/system/AttentionTreasury.sol",
    "contracts/src/system/CannaseurCampaignRegistry.sol",
    "contracts/test/AIComputeIntegration420.t.sol",
    "contracts/test/AttentionAudit420.t.sol",
    "contracts/test/AttentionGenesis420.t.sol",
    "contracts/test/ComputeVerifiedEntitlement420.t.sol",
    "contracts/test/InteropAudit420.t.sol",
    "contracts/test/InteropDeploymentBinding420.t.sol",
    "contracts/test/InteropGenesis420.t.sol",
    "contracts/test/Randomness420.t.sol",
    "contracts/test/RandomnessAggregate420.t.sol",
    "contracts/test/RandomnessAuthorization420.t.sol",
    "contracts/test/RandomnessCrypto420.t.sol",
    "contracts/test/RandomnessInvariant420.t.sol",
    "contracts/test/StorageSettlementRegistry420.t.sol",
    "contracts/test/helpers/RandomnessProofFixture420.sol",
}
preexisting_base = "9720819b3fcbbddc322f5a626210d339a55e3aaa"
subprocess.run(["git", "diff", "--exit-code", preexisting_base, "HEAD", "--", *sorted(preexisting_owners)], check=True)
unexpected = changed - fantasy_dispute_tests - sports_owners - preexisting_owners - dice_owners - financial - financial_related - other_application - randomness_authority - randomness_tests - fantasy_binding - consumer_owners - consumer_tests
if unexpected:
    raise RuntimeError("Unclassified historical source drift: " + repr(sorted(unexpected)))
if changed & fantasy_dispute_tests:
    qualified_fantasy_sha = "5b2a54965a9dcfccee44f016664770ec553fffc7"
    fantasy_run_id = 48669101631
    record = get(f"actions/runs/{fantasy_run_id}")
    assert record["head_sha"] == qualified_fantasy_sha and record["conclusion"] == "success"
    assert record["path"] == ".github/workflows/420bet-fantasy-contest-level2.yml"
    jobs = {j["id"]: j for j in get(f"actions/runs/{fantasy_run_id}/jobs?per_page=100")["jobs"]}
    assert jobs[149590031595]["name"] == "scoped-integration"
    assert jobs[149590031595]["conclusion"] == "success"
    artifacts = {a["id"]: a for a in get(f"actions/runs/{fantasy_run_id}/artifacts?per_page=100")["artifacts"]}
    artifact = artifacts[16464734989]
    assert artifact["workflow_run"]["id"] == fantasy_run_id
    assert artifact["workflow_run"]["head_sha"] == qualified_fantasy_sha
    assert artifact["digest"] == "sha256:220461501d028e54d838b126e2b7e35b3a888545a895a5f19c3507c72fa00e9a"
    subprocess.run(["git", "fetch", "--no-tags", "origin", qualified_fantasy_sha], check=True)
    subprocess.run(["git", "diff", "--exit-code", qualified_fantasy_sha, "HEAD", "--",
                    *sorted(fantasy_dispute_tests)], check=True)
# Verify the successful funded Fantasy owner, not just an exclusion.
if changed & fantasy_binding:
    fantasy_run = get("actions/runs/47412478205")
    assert fantasy_run["conclusion"] == "success"
    assert fantasy_run["path"] == ".github/workflows/420bet-fantasy-approved-level2.yml"
    fantasy_jobs = {j["id"]: j for j in get("actions/runs/47412478205/jobs?per_page=100")["jobs"]}
    assert fantasy_jobs[145319385458]["name"] == "funded-local"
    assert fantasy_jobs[145319385458]["conclusion"] == "success"
    fantasy_artifacts = {a["id"]: a for a in get("actions/runs/47412478205/artifacts?per_page=100")["artifacts"]}
    artifact = fantasy_artifacts[15883023776]
    assert artifact["digest"] == "sha256:ac0974f52a56fbd281710b08efbff6ec63117bf6fd25be1a96e5837676753e7a"
    assert artifact["workflow_run"]["id"] == 47412478205
    # Pin the source hashes independently verified from qualification.json.
    fantasy_hashes = {
        "contracts/src/bet/fantasy/FantasySeasonActions420.sol": "e6ee0531071dacc194b3d6784489181ad9a81be5eeb8e60cea4d83e40a14d8fd",
        "contracts/src/bet/fantasy/FantasySeasonEscrow420.sol": "1055fa7d0c8bd227d717399f59071c270932b79ffd9ef84e45fe31a1c89f5f8a",
    }
    for path, digest in fantasy_hashes.items():
        assert hashlib.sha256(subprocess.check_output(["git", "show", "HEAD:" + path])).hexdigest() == digest
print(json.dumps({
    "historicalProofInputsUnchanged": True,
    "independentlyQualifiedFantasyDisputeTests": sorted(changed & fantasy_dispute_tests),
    "fantasyDisputeHistoricalApprovalInherited": False,
    "freshDiceOwners": sorted(changed & dice_owners),
    "preexistingChangesNotInherited": sorted(changed & preexisting_owners),
    "freshConsumerOwners": sorted(changed & consumer_owners),
    "freshConsumerTests": sorted(changed & consumer_tests),
    "consumerHistoricalApprovalInherited": False,
    "freshFantasyBindingOwners": sorted(changed & fantasy_binding),
    "fantasyBindingHistoricalApprovalInherited": False,
    "freshFinancialOwners": sorted(changed & financial),
    "freshRandomnessAuthorityOwners": sorted(changed & randomness_authority),
    "freshRandomnessAuthorityTests": sorted(changed & randomness_tests),
    "randomnessAuthorityHistoricalApprovalInherited": False,
    "freshFinancialRelated": sorted(changed & financial_related),
    "sportsbookChangesNotInherited": sorted(changed & sports_owners),
    "otherApplicationChangesNotInherited": sorted(changed & other_application),
    "qualifiedSHA": subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip(),
}, sort_keys=True))
# The original replacement archives have aged out. Preserve their run/job
# provenance above and use freshly executed evidence on the exact previously
# qualified candidate, not a reconstructed ZIP or an unverified metadata waiver.
EVIDENCE_SHA = "47d1eb21d64155c5a845a6137688fdcc05ffe7fd"
EVIDENCE_RUN = 48832364858
verify_run(EVIDENCE_RUN, EVIDENCE_SHA, {
    150152511987: "cryptographic-attacks",
    150152511990: "replay-and-economics",
    150166552022: "consolidated-gate",
})
subprocess.run(["git", "fetch", "--no-tags", "origin", EVIDENCE_SHA], check=True)
artifacts = {a["id"]: a for a in get(f"actions/runs/{EVIDENCE_RUN}/artifacts?per_page=100")["artifacts"]}
expected = {
    16550422389: ("ws7-crypto-exact-sha",
        "a000f723b2812aaf219f0f26c4fec53771d5d2b2a8d90c02dc8a660ea69f5f22",
        ["clients/420bet-poker/zkshuffle/" + p for p in (
            "partial_decryption_circuit.go", "card_unmask_circuit.go", "ws4_joint_revelation_test.go")]),
    16551192955: ("ws7-native-exact-sha",
        "f18f982e655034d638f5eb4e8a5b7f65366b5c0d23e7a96f1b0a199ad0acecf7",
        ["contracts/src/bet/" + p + ".sol" for p in (
            "PokerNLHEBetting420", "PokerNativeOutcome420", "PokerLiveCardReveals420",
            "PokerSeatLedger420", "PokerCanonicalSettlement420")]),
}
for ident, (name, digest, files) in expected.items():
    a = artifacts[ident]
    assert a["name"] == name and not a["expired"]
    assert a["workflow_run"]["id"] == EVIDENCE_RUN and a["workflow_run"]["head_sha"] == EVIDENCE_SHA
    assert a["digest"] == "sha256:" + digest
    req = urllib.request.Request(
        f"https://api.github.com/repos/{repo}/actions/artifacts/{ident}/zip",
        headers={"Authorization": "Bearer " + os.environ["GH_TOKEN"],
                 "Accept": "application/vnd.github+json"})
    # GitHub returns a short-lived signed storage URL. Authenticate only the
    # GitHub API request; forwarding its Bearer header to storage causes 401.
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, req, fp, code, msg, headers, newurl):
            return None

    opener = urllib.request.build_opener(NoRedirect())
    try:
        with opener.open(req, timeout=60) as response:
            raw = response.read()
    except urllib.error.HTTPError as error:
        if error.code not in (301, 302, 303, 307, 308):
            raise
        location = error.headers.get("Location")
        error.close()
        if not location:
            raise RuntimeError("artifact redirect missing signed URL") from None
        target = urllib.parse.urlsplit(location)
        if target.scheme != "https" or not target.hostname or target.username or target.password:
            raise RuntimeError("invalid artifact storage redirect") from None
        # New request, with no GitHub credentials or inherited headers.
        signed_request = urllib.request.Request(location)
        try:
            with opener.open(signed_request, timeout=60) as response:
                raw = response.read()
        except urllib.error.HTTPError as storage_error:
            status = storage_error.code
            storage_error.close()
            # Never print the signed URL or its credential-bearing query.
            raise RuntimeError(f"artifact storage download failed: HTTP {status}") from None
    assert hashlib.sha256(raw).hexdigest() == digest
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        assert sorted(archive.namelist()) == ["qualified-sha.txt", "source-sha256.txt"]
        assert archive.read("qualified-sha.txt").decode().strip() == EVIDENCE_SHA
        checksums = {}
        for line in archive.read("source-sha256.txt").decode().splitlines():
            checksum, path = line.split("  ", 1)
            assert re.fullmatch(r"[0-9a-f]{64}", checksum) and path not in checksums
            checksums[path] = checksum
        assert set(checksums) == set(files)
        for path, checksum in checksums.items():
            original = subprocess.check_output(["git", "show", EVIDENCE_SHA + ":" + path])
            current = subprocess.check_output(["git", "show", "HEAD:" + path])
            assert hashlib.sha256(original).hexdigest() == checksum
            assert hashlib.sha256(current).hexdigest() == checksum
    print(f"Verified replacement artifact {ident}: {name}, archive and all source checksums")
print("Historical run/job/source identities retained; replacement WS7 exact-SHA crypto and native evidence verified; changed 5A.5 and financial owners REQUIRE fresh execution; no historical integrated financial approval is claimed")
