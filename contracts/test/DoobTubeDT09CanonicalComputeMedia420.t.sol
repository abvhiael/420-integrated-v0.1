// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/compute/ComputeAcceptedPriceMatch420.sol";
import "../src/compute/CMPVaultAuthorization420.sol";
import "../src/system/CapabilityRegistry420.sol";
import "../src/vault/VaultPolicyRegistry420.sol";
import "../src/vault/VaultIds420.sol";
import "../src/compute/ComputeRouter420.sol";
import "../src/media/MediaIds420.sol";
import "../src/media/MediaCapabilityRegistry420.sol";
import "../src/media/MediaOperatorRegistry420.sol";
import "../src/media/MediaSLA420.sol";
import "../src/media/MediaSettlement420.sol";
import "../src/media/MediaJobMarket420.sol";
import "../src/media/MediaPayComputeAdapter420.sol";

interface VmDT09Price420 {
    function addr(uint256 key) external returns (address);
    function sign(uint256 key, bytes32 digest) external returns (uint8, bytes32, bytes32);
    function deal(address account, uint256 amount) external;
    function prank(address caller) external;
    function warp(uint256 timestamp) external;
}

contract DT09PriceDeny420 is IComputeJobWorkerEvidence420,
    IComputeJobVerificationEvidence420, IComputeJobSettlementEvidence420
{
    function authorizedAssignment(bytes32, bytes32, address, bytes32) external pure returns (bool) { return false; }
    function committedResult(bytes32, bytes32, bytes32) external pure returns (bool) { return false; }
    function verified(bytes32, bytes32, address, bytes32, bool) external pure returns (bool) { return false; }
    function settled(bytes32, bytes32, bytes32) external pure returns (bool) { return false; }
}

contract DoobTubeDT09CanonicalComputeMedia420Test {
    VmDT09Price420 private constant vm =
        VmDT09Price420(address(uint160(uint256(keccak256("hevm cheat code")))));

    uint256 private constant OWNER_KEY = 0xA11CE;
    uint256 private constant PAYER_KEY = OWNER_KEY;
    address private constant OPERATOR = address(0xC0FFEE);
    address private constant BENEFICIARY = address(0xFEE1);
    address private constant NEW_BENEFICIARY = address(0xFEE2);
    address private constant GOV = address(0x420);
    bytes32 private constant VAULT_ID = keccak256("cmp/accepted-price/vault/v1");
    bytes32 private constant MANIFEST = keccak256("cmp-priced-manifest");
    bytes32 private constant WORKLOAD = keccak256("gpu");
    bytes32 private constant INPUT = keccak256("input");
    bytes32 private constant OUTPUT = keccak256("output");
    bytes32 private constant PRICING_POLICY = keccak256("cmp/fixed/native-420/v1");

    CapabilityRegistry420 private caps;
    CMPVaultAuthorization420 private vaultPolicy;
    VaultRegistry420 private vaultRegistry;
    VaultAccounting420 private accounting;
    AssetVault420 private vault;

    ComputeJobSignedRequestAuthority420 private requests;
    ComputeEscrowFunding420 private funding;
    ComputeAuthorization420 private computeAuth;
    ComputeProviderRegistry420 private providers;
    ComputeNodeRegistry420 private nodes;
    ComputeResourceRegistry420 private resources;
    ComputeOfferRegistry420 private offers;
    ComputeAcceptedPriceMatch420 private matches;
    ComputeJobRegistry420 private jobs;

    address private owner;
    address private payer;
    bytes32 private providerId;
    bytes32 private nodeId;
    bytes32 private resourceId;
    uint256 private grantNonce;

    function setUp() public {
        owner = vm.addr(OWNER_KEY);
        payer = vm.addr(PAYER_KEY);
        vm.deal(payer, 50 ether);
        vm.deal(address(this), 50 ether);

        caps = new CapabilityRegistry420();
        caps.registerProtocolComponent(VaultIds420.COMPONENT_VAULT, address(this));

        computeAuth = new ComputeAuthorization420(address(caps));
        caps.registerProtocolComponent(computeAuth.COMPONENT_COMPUTE(), address(this));

        vaultPolicy = new CMPVaultAuthorization420(address(caps), VAULT_ID);
        VaultPolicyRegistry420 policies = new VaultPolicyRegistry420(address(this));
        vaultRegistry = new VaultRegistry420(address(vaultPolicy), address(policies));
        accounting = new VaultAccounting420(address(vaultRegistry));
        policies.setPolicy(keccak256("auth"), VaultIds420.POLICY_AUTHORIZATION,
            keccak256("cmp-auth"), bytes32(0), true);
        policies.setPolicy(keccak256("asset"), VaultIds420.POLICY_ASSET,
            keccak256("native"), bytes32(0), true);
        policies.setPolicy(keccak256("release"), VaultIds420.POLICY_RELEASE,
            keccak256("payer-exit"), bytes32(0), true);
        policies.setPolicy(keccak256("account"), VaultIds420.POLICY_ACCOUNTING,
            keccak256("account"), bytes32(0), true);
        vault = new AssetVault420(VAULT_ID, address(vaultRegistry), address(vaultPolicy),
            address(accounting), address(this));
        vaultRegistry.registerVault(VAULT_ID, address(vault), VaultIds420.VAULT_ESCROW,
            keccak256("auth"), keccak256("asset"), keccak256("release"), keccak256("account"),
            bytes32(0), bytes32(0), bytes32(0));

        requests = new ComputeJobSignedRequestAuthority420();
        funding = new ComputeEscrowFunding420(address(requests), address(vault));

        providers = new ComputeProviderRegistry420(GOV);
        nodes = new ComputeNodeRegistry420(address(providers), GOV);
        resources = new ComputeResourceRegistry420(address(nodes), GOV);
        offers = new ComputeOfferRegistry420(address(resources), address(computeAuth));
        matches = new ComputeAcceptedPriceMatch420(address(resources), address(computeAuth),
            address(funding), address(offers));
        DT09PriceDeny420 denied = new DT09PriceDeny420();
        jobs = new ComputeJobRegistry420(address(requests), address(funding), address(matches),
            address(denied), address(denied), address(denied));

        funding.bindJobs(address(jobs));
        matches.bindJobs(address(jobs));

        vaultPolicy.bindVault(address(vault));
        vaultPolicy.bindFunding(address(funding));
        _grantVault(address(funding), VaultIds420.ACTION_CREATE_OBLIGATION);
        _grantVault(address(funding), VaultIds420.ACTION_RELEASE_OBLIGATION);
        vaultPolicy.seal();

        vm.prank(OPERATOR);
        providerId = providers.register(MANIFEST, keccak256("security"), BENEFICIARY);
        vm.prank(GOV);
        providers.activate(providerId);
        vm.prank(OPERATOR);
        nodeId = nodes.register(providerId, MANIFEST, keccak256("endpoint"),
            uint64(block.timestamp + 3 days));
        vm.prank(OPERATOR);
        nodes.activate(nodeId);
        bytes32 cls = resources.GPU_INFERENCE();
        vm.prank(OPERATOR);
        resourceId = resources.register(nodeId, cls, MANIFEST, keccak256("runtime"),
            keccak256("capability"), 16);
        vm.prank(OPERATOR);
        resources.activate(resourceId);
    }

    function _grantVault(address principal, bytes32 action) private {
        caps.createGrant(keccak256(abi.encode("vault-grant", principal, action, grantNonce++)),
            principal, VaultIds420.COMPONENT_VAULT, action, vaultPolicy.scopeForVault(VAULT_ID),
            0, 0, 0, 0, 0);
    }

    function _grantAccept(bytes32 jobId, uint256 perCallLimit) private {
        caps.createGrant(keccak256(abi.encode("accept-grant", jobId, grantNonce++)),
            OPERATOR, computeAuth.COMPONENT_COMPUTE(), computeAuth.ACTION_ACCEPT_MATCH(),
            computeAuth.scopeJob(jobId), perCallLimit, 0, 0, 0, 0);
    }

    function _signature(uint256 key, bytes32 digest) private returns (bytes memory) {
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(key, digest);
        return abi.encodePacked(r, s, v);
    }

    function _job(uint256 nonce, uint256 maximumSpend) private returns (bytes32 id) {
        ComputeJobSignedRequestAuthority420.Authorization memory a =
            ComputeJobSignedRequestAuthority420.Authorization({
                owner: owner, payer: payer, manifestHash: MANIFEST, workloadType: WORKLOAD,
                inputCommitment: INPUT, outputSchemaCommitment: OUTPUT,
                deadline: uint64(block.timestamp + 1 days),
                authorizationExpiry: uint64(block.timestamp + 2 days),
                maxSpend: maximumSpend, nonce: nonce
            });
        bytes32 digest = requests.authorizationDigest(a);
        bytes memory ownerSig = _signature(OWNER_KEY, digest);
        bytes memory payerSig = _signature(PAYER_KEY, digest);
        vm.prank(owner);
        bytes32 requestId = requests.registerSignedRequest(a, ownerSig, payerSig);
        vm.prank(owner);
        id = jobs.createJob(requestId, requestId, MANIFEST, WORKLOAD, INPUT, OUTPUT, a.deadline);
    }

    function _fund(bytes32 jobId, uint256 amount) private {
        vm.prank(payer);
        funding.fund{value: amount}(jobId);
        vm.prank(owner);
        jobs.recordFunding(jobId, 1, jobId);
    }

    function _offer(uint256 price) private returns (bytes32 offerId) {
        vm.prank(OPERATOR);
        offerId = offers.publish(resourceId, PRICING_POLICY, 1, price,
            uint64(block.timestamp + 12 hours));
    }

    function _propose(bytes32 jobId, bytes32 offerId) private returns (bytes32 matchId) {
        vm.prank(owner);
        matchId = matches.propose(jobId, resourceId, offerId);
        vm.prank(owner);
        jobs.recordMatch(jobId, 2, matchId);
    }

    function _accept(bytes32 jobId, uint256 limit) private returns (bytes32 acceptanceRef) {
        _grantAccept(jobId, limit);
        vm.prank(OPERATOR);
        acceptanceRef = matches.acceptMatch(jobId, 3);
    }

    // Real canonical funding, Vault, signed request, job, priced matching,
    // provider and router components. Terminal verification/settlement is
    // intentionally denied because this test stops at result commitment.
    function testDT09RealCanonicalComputeFundsMediaAndRejectsDuplicateEffects() public {
        bytes32 computeId = _job(1, 100);
        _fund(computeId, 60);
        bytes32 offerId = _offer(50);
        bytes32 matchId = _propose(computeId, offerId);
        _accept(computeId, 50);
        require(jobs.job(computeId).status == ComputeJobRegistry420.Status.ACCEPTED, "Compute not accepted");
        require(matches.priceReservationForJob(computeId) != bytes32(0), "no price reservation");
        DT09PriceDeny420 unused = new DT09PriceDeny420();
        ComputeRouter420 router = new ComputeRouter420(address(jobs), address(funding), address(matches),
            address(unused), address(unused), address(unused), address(unused),
            address(providers), address(nodes), address(resources), address(offers));
        MediaCapabilityRegistry420 mediaCaps = new MediaCapabilityRegistry420(address(this));
        MediaOperatorRegistry420 mediaOps = new MediaOperatorRegistry420(address(this));
        MediaSLA420 mediaSLA = new MediaSLA420(address(this));
        MediaSettlement420 mediaSettlement = new MediaSettlement420(address(this));
        MediaJobMarket420 mediaJobs = new MediaJobMarket420(address(this));
        mediaCaps.registerCapability(MediaIds420.CAP_TRANSCODE_H264, keccak256("h264"));
        mediaOps.bindCapabilityRegistry(address(mediaCaps));
        mediaJobs.bindDependencies(address(mediaOps), address(mediaSLA), address(mediaSettlement));
        mediaSettlement.bindJobMarket(address(mediaJobs));
        bytes32 operatorId = keccak256("dt09-media-operator");
        vm.prank(OPERATOR);
        mediaOps.registerOperator(operatorId, OPERATOR, BENEFICIARY, keccak256("metadata"), providerId, keccak256("stake"));
        vm.prank(OPERATOR);
        mediaOps.setCapability(operatorId, MediaIds420.CAP_TRANSCODE_H264, true);
        vm.prank(OPERATOR);
        mediaOps.activate(operatorId);
        MediaPayComputeAdapter420 adapter = new MediaPayComputeAdapter420(address(mediaSettlement),
            address(mediaJobs), address(mediaOps), address(unused), address(router));
        mediaSettlement.bindVaultAdapter(address(adapter));
        mediaSettlement.bindPayoutAdapter(address(adapter));
        bytes32 id = keccak256("dt09-media-job");
        vm.prank(owner);
        mediaJobs.createJob(id, bytes32(0), MediaIds420.KIND_TRANSCODE, MediaIds420.CAP_TRANSCODE_H264,
            bytes32(0), INPUT, 100, uint64(block.timestamp + 1 days));
        vm.prank(OPERATOR);
        mediaJobs.acceptJob(id, operatorId);
        bytes32 graph = router.componentGraphHash();
        (bool wrongGraph,) = address(adapter).call(abi.encodeCall(adapter.bindComputeFunding, (id, computeId, keccak256("wrong"))));
        require(!wrongGraph, "wrong graph admitted");
        adapter.bindComputeFunding(id, computeId, graph);
        MediaPayComputeAdapter420.Binding memory binding = adapter.binding(id);
        require(binding.externalRef == computeId && binding.graphHash == graph && binding.providerId == providerId
            && binding.resourceId == resourceId && binding.payer == owner && binding.beneficiary == BENEFICIARY
            && binding.fundedCeiling == 50 && !binding.closed, "canonical binding mismatch");
        (address payerObserved, bytes32 op, address ben, uint256 ceiling, MediaJobMarket420.Status status) = mediaJobs.settlementTerms(id);
        require(payerObserved == owner && op == operatorId && ben == BENEFICIARY && ceiling == 100
            && status == MediaJobMarket420.Status.FUNDED, "Media funding not canonical");
        (bool duplicate,) = address(adapter).call(abi.encodeCall(adapter.bindComputeFunding, (id, computeId, graph)));
        require(!duplicate, "duplicate funding bind");
        vm.prank(OPERATOR);
        mediaJobs.markRunning(id);
        bytes32 output = keccak256("dt09-private-result");
        vm.prank(OPERATOR);
        mediaJobs.commitResult(id, output);
        vm.prank(OPERATOR);
        (bool duplicateResult,) = address(mediaJobs).call(abi.encodeCall(mediaJobs.commitResult, (id, output)));
        require(!duplicateResult, "duplicate result");
        (,,,,,,bytes32 observed,,,,,,MediaJobMarket420.Status finalStatus) = mediaJobs.jobs(id);
        require(observed == output && finalStatus == MediaJobMarket420.Status.RESULT_COMMITTED, "exact result absent");
        require(jobs.job(computeId).matchId == matchId && funding.funded(computeId, owner, computeId)
            && funding.totalFunded() == 60 && address(vault).balance == 60,
            "Media result mutated canonical Compute custody");
    }
}
