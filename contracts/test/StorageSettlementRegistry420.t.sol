// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./helpers/ResourceCollateralFixture420.sol";
import {RandomnessProofFixture420} from "./helpers/RandomnessProofFixture420.sol";
import {Bn254RandomnessVerifier420} from "../src/randomness/Bn254RandomnessVerifier420.sol";

import "../src/interfaces/genesis/ICapabilityRegistry420.sol";
import "../src/resource/IStorageProofVerifier420.sol";
import "../src/resource/ResourceAuthorization420.sol";
import "../src/resource/ResourceIds420.sol";
import "../src/resource/ResourceNodeRegistry420.sol";
import "../src/resource/ResourceOfferRegistry420.sol";
import "../src/resource/ResourcePolicyRegistry420.sol";
import "../src/resource/ResourceProviderRegistry420.sol";
import "../src/resource/StorageAgreementRegistry420.sol";
import "../src/resource/StorageCapacityRegistry420.sol";
import "../src/resource/StorageCommitmentRegistry420.sol";
import "../src/resource/StorageProofIds420.sol";
import "../src/resource/StorageProofRegistry420.sol";
import "../src/resource/StorageProofSchemeRegistry420.sol";
import "../src/resource/StorageSettlementRegistry420.sol";
import "../src/resource/StorageProofChallengeRegistry420.sol";

interface VmStorageSettlement420 { function prank(address) external; function warp(uint256) external; function deal(address,uint256) external; function etch(address,bytes calldata) external; }

contract MockStorageSettlementCaps420 is ICapabilityRegistry420 {
    mapping(bytes32 => bool) internal ok;
    function key(address p, bytes32 c, bytes32 a, bytes32 s) public pure returns (bytes32) { return keccak256(abi.encode(p,c,a,s)); }
    function set(address p, bytes32 c, bytes32 a, bytes32 s, bool v) external { ok[key(p,c,a,s)] = v; }
    function grant(bytes32) external pure returns (CapabilityGrant memory g) { return g; }
    function isAuthorized(address p, bytes32 c, bytes32 a, bytes32 s, uint256) external view returns (bool) { return ok[key(p,c,a,s)]; }
}

contract MockStorageSettlementVerifier420 is IStorageProofVerifier420 {
    function verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint64,bytes calldata) external pure returns (bool) { return true; }
}

contract MockStorageSettlementVault420 is IStorageSettlementVault420 {
    bytes32 public immutable vaultId = keccak256("storage-settlement-vault");
    struct Obligation { address asset; address beneficiary; uint256 amount; uint8 state; bool exists; }
    mapping(bytes32 => Obligation) public obligations;
    mapping(bytes32 => bool) public operations;
    uint256 public reserved;
    uint256 public released;
    uint256 public cancelled;

    function createObligation(bytes32 operationId, bytes32 obligationId, address asset, address beneficiary, uint256 amount, bytes32, bytes32) external {
        require(!operations[operationId] && !obligations[obligationId].exists && amount != 0, "create");
        operations[operationId] = true;
        obligations[obligationId] = Obligation(asset, beneficiary, amount, 1, true);
        reserved += amount;
    }
    function releaseObligation(bytes32 operationId, bytes32 obligationId) external {
        Obligation storage o = obligations[obligationId];
        require(!operations[operationId] && o.state == 1, "release");
        operations[operationId] = true; o.state = 2; reserved -= o.amount; released += o.amount;
    }
    function cancelObligation(bytes32 operationId, bytes32 obligationId) external {
        Obligation storage o = obligations[obligationId];
        require(!operations[operationId] && o.state == 1, "cancel");
        operations[operationId] = true; o.state = 3; reserved -= o.amount; cancelled += o.amount;
    }
}

contract StorageCallback420 {
    StorageSettlementRegistry420 public target;
    bytes32 public settlement;
    bool public reject;
    bool public attempted;
    bool public reentered;
    function configure(StorageSettlementRegistry420 t, bytes32 id, bool fail) external {
        target=t; settlement=id; reject=fail;
    }
    receive() external payable {
        require(!reject,"recipient rejects");
        attempted=true;
        (reentered,)=address(target).call(abi.encodeCall(target.refundMissedWindow,(settlement,uint32(1))));
    }
}

// TEST ONLY: isolates the previously qualified custody mechanics from the
// intentionally closed production proof admission policy in 8A.7.1.
contract CustodySchemeFixture420 is StorageProofSchemeRegistry420 {
    constructor(address auth) StorageProofSchemeRegistry420(auth) {}
    function isProductionScheme(bytes32 id) public view override returns(bool) {
        Scheme memory s = this.getScheme(id);
        if (s.specHash == PRIVATE_WITNESS_SPEC) return s.proofClass == StorageProofIds420.PROOF_AVAILABILITY_WINDOW && this.isActive(id) && this.schemeProvenance(id)!=0;
        return s.specHash == FULL_CIPHERTEXT_SPEC && s.proofClass == StorageProofIds420.PROOF_AVAILABILITY_WINDOW && this.isActive(id)
            && s.verifier.codehash == keccak256(type(StorageFullCiphertextVerifier420).runtimeCode);
    }
}
contract CustodyProofFixture420 is StorageProofRegistry420 {
    constructor(address c,address s,address n) StorageProofRegistry420(c,s,n) {}
    function matchesProductionReceipt(bytes32 id,bytes32 agreementId,bytes32 challenge,uint64 epoch) external view override returns(bool) {
        ProofReceipt memory receipt = this.getProof(id);
        StorageAgreementRegistry420.Agreement memory a = productionAgreements.getAgreement(agreementId);
        return productionProofSpec[id] == FULL_CIPHERTEXT_SPEC && productionProofAgreement[id] == agreementId
            && receipt.commitmentId == a.commitmentId && receipt.challengeId == challenge && receipt.challengeEpoch == epoch
            && productionProofVerifierHash[id] == schemes.verifierCodeHash(a.proofSchemeId);
    }
}
// Test-only deterministic verifier exercises the actual canonical router lifecycle.

contract StorageRandomnessTestVerifier420 {
    function verifyRandomness(bytes32,bytes32,bytes32,bytes32 value,bytes calldata proof) external pure returns(bool) {
        return value == keccak256(proof);
    }
}

contract StorageSettlementRegistry420Test {
    VmStorageSettlement420 constant vm = VmStorageSettlement420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant PROVIDER = address(0xA11CE);
    address constant CONSUMER = address(0xB0B);
    address constant GOVERNOR = address(0x420420);

    struct Env {
        CapabilityRegistry420 caps;
        ResourceAuthorization420 auth;
        ResourceProviderRegistry420 providers;
        ResourceNodeRegistry420 nodes;
        ResourcePolicyRegistry420 policy;
        ResourceOfferRegistry420 offers;
        StorageFullCiphertextVerifier420 verifier;
        StorageProofSchemeRegistry420 schemes;
        StorageCommitmentRegistry420 commitments;
        StorageProofRegistry420 proofs;
        StorageCapacityRegistry420 capacity;
        StorageAgreementRegistry420 agreements;
        StorageSettlementRegistry420 settlements;
        AssetVault420 vault;
        bytes32 providerId;
        bytes32 nodeId;
        bytes32 offerId;
        bytes32 schemeId;
    }

    // Foundry invokes setUp once for each test; keeping setup outside the test
    // methods avoids inlining the 18-field fixture deployment into each body.
    Env internal env;

    function setUp() public virtual {
        Env storage e = env;
        _deployRegistries(e);
        _configureRegistries(e);
    }

    function _deployRegistries(Env storage e) private {
        e.caps = new CapabilityRegistry420();
        e.caps.registerProtocolComponent(ResourceIds420.COMPONENT_RESOURCE,address(this));
        e.caps.registerProtocolComponent(VaultIds420.COMPONENT_VAULT,address(this));
        e.auth = new ResourceAuthorization420(address(e.caps));
        e.providers = new ResourceProviderRegistry420(address(e.auth),address(this));ResourceCollateralFixture420.deployWithRegistry(e.providers,e.caps);
        e.nodes = new ResourceNodeRegistry420(address(e.auth), address(e.providers));
        e.policy = new ResourcePolicyRegistry420(address(this));
        e.offers = new ResourceOfferRegistry420(address(e.nodes), address(e.providers), address(e.policy), address(e.auth));
        e.verifier = new StorageFullCiphertextVerifier420();
        e.schemes = new CustodySchemeFixture420(address(e.auth));
        e.commitments = new StorageCommitmentRegistry420(address(e.auth), address(e.providers), address(e.nodes), address(e.schemes));ResourceCollateralFixture420.enable(e.providers,address(e.commitments));
        e.proofs = new CustodyProofFixture420(address(e.commitments), address(e.schemes), address(e.nodes));
        e.capacity = new StorageCapacityRegistry420(address(e.auth), address(e.nodes), address(e.providers));ResourceCollateralFixture420.enable(e.providers,address(e.capacity));
        e.agreements = new StorageAgreementRegistry420(address(e.auth), address(e.offers), address(e.nodes), address(e.providers), address(e.schemes), address(e.commitments), address(e.capacity));ResourceCollateralFixture420.enable(e.providers,address(e.agreements));
        e.capacity.bindAgreementRegistry(address(e.agreements));
        e.settlements = new StorageSettlementRegistry420(address(e.agreements), address(e.proofs));e.agreements.bindSettlementController(address(e.settlements));e.proofs.bindProductionAgreements(address(e.agreements));
        AssetVault420 anchor=ResourceProviderCollateral420(address(e.providers.collateral())).vault();
        VaultRegistry420 registry=anchor.registry();
        VaultRegistry420.Vault memory config=registry.getVault(anchor.vaultId());
        bytes32 vid=keccak256("storage escrow");
        e.vault=new AssetVault420(vid,address(registry),address(anchor.authorization()),address(anchor.accounting()),address(this));
        registry.registerVault(vid,address(e.vault),VaultIds420.VAULT_ESCROW,config.authorizationPolicyId,config.assetPolicyId,config.releasePolicyId,config.accountingPolicyId,0,config.metadataHash,config.manifestHash);
        e.settlements.approveEscrow(address(e.vault),address(e.vault).codehash,config.assetPolicyId,config.releasePolicyId);
        bytes32[4] memory actions=[VaultIds420.ACTION_CREATE_OBLIGATION,VaultIds420.ACTION_CANCEL_OBLIGATION,VaultIds420.ACTION_RELEASE_OBLIGATION,VaultIds420.ACTION_CLAIM];
        for(uint256 i;i<actions.length;++i) e.caps.createGrant(keccak256(abi.encode(vid,actions[i])),address(e.settlements),VaultIds420.COMPONENT_VAULT,actions[i],anchor.authorization().scopeForVault(vid),0,0,0,0,0);
        vm.deal(CONSUMER,1 ether);
    }

    function _configureRegistries(Env storage e) private {
        e.providerId = e.providers.canonicalProviderId(PROVIDER, 1);
        e.nodeId = e.nodes.canonicalNodeId(e.providerId, ResourceIds420.SERVICE_STORE, PROVIDER, keccak256("endpoint"), keccak256("capacity"));
        e.schemeId = keccak256("settlement-scheme");

        vm.prank(PROVIDER); e.providers.registerProvider(e.providerId, PROVIDER, keccak256("provider-meta"), keccak256("stake"));ResourceCollateralFixture420.fund(e.providers,e.providerId,PROVIDER);
        vm.prank(PROVIDER); e.providers.setState(e.providerId, ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(PROVIDER); e.nodes.registerNode(e.nodeId, e.providerId, ResourceIds420.SERVICE_STORE, PROVIDER, keccak256("endpoint"), keccak256("capacity"));
        vm.prank(PROVIDER); e.nodes.setState(e.nodeId, ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(PROVIDER); e.capacity.configureCapacity(e.nodeId, 1_000_000, keccak256("capacity-meta"));
        e.policy.setPolicy(ResourceIds420.SERVICE_STORE, keccak256("terms"), 30 days, type(uint128).max, true);
        e.offerId = e.offers.canonicalOfferId(e.nodeId, 10, 1_000_000, keccak256("offer-terms"), uint64(block.timestamp + 30 days));
        vm.prank(PROVIDER); e.offers.publishOffer(e.offerId, e.nodeId, 10, 1_000_000, keccak256("offer-terms"), uint64(block.timestamp + 30 days));
        e.caps.createGrant(keccak256("scheme grant"),GOVERNOR, ResourceIds420.COMPONENT_RESOURCE, StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME, e.auth.scopeProofScheme(e.schemeId),0,0,0,0,0);
        bytes32 spec=e.verifier.SPEC();
        vm.prank(GOVERNOR); e.schemes.registerScheme(e.schemeId, address(e.verifier), StorageProofIds420.PROOF_AVAILABILITY_WINDOW, spec, 300);
    }

    function activateAgreement(Env storage e) internal returns (bytes32 agreementId, bytes32 commitmentId, uint64 startTime, uint64 endTime) {
        startTime = uint64(block.timestamp + 1 hours);
        endTime = uint64(startTime + 24 hours);
        agreementId = _proposeSettlementAgreement(e, startTime, endTime);
        commitmentId = _registerSettlementCommitment(e, startTime, endTime);
        _reserveAndActivate(e, agreementId, commitmentId, endTime);
    }

    function fixtureRoot() internal view virtual returns(bytes32) { return keccak256(new bytes(4000)); }
    function fixtureSize() internal pure virtual returns(uint128) { return 4000; }
    function _proposeSettlementAgreement(Env storage e, uint64 startTime, uint64 endTime) internal returns (bytes32 agreementId) {
        vm.prank(CONSUMER);
        agreementId = e.agreements.proposeAgreement(
            e.offerId, keccak256("object"), fixtureRoot(), keccak256("manifest"),
            keccak256("standard"), keccak256("repair"), e.schemeId, fixtureSize(),
            startTime, endTime, 6 hours, 1, 1, 1
        );
    }

    function _registerSettlementCommitment(Env storage e, uint64 startTime, uint64 endTime) internal returns (bytes32 commitmentId) {
        commitmentId = keccak256("settlement-commitment");
        vm.prank(PROVIDER);
        e.commitments.registerCommitment(commitmentId, e.nodeId, e.schemeId, fixtureRoot(), keccak256("replica-root"), fixtureSize(), startTime, endTime, keccak256("meta"));
    }

    function _reserveAndActivate(Env storage e, bytes32 agreementId, bytes32 commitmentId, uint64 endTime) internal {
        vm.prank(PROVIDER);
        bytes32 reservationId = e.capacity.reserveCapacity(e.nodeId, agreementId, fixtureSize(), endTime);
        vm.prank(PROVIDER);
        e.agreements.activateAgreement(agreementId, commitmentId, reservationId);
    }

    function openAndFund(Env storage e, bytes32 agreementId) internal returns (bytes32 settlementId) {
        vm.prank(CONSUMER); settlementId = e.settlements.openSettlement(agreementId, address(e.vault), address(0));
        vm.prank(CONSUMER); e.settlements.reserveWindows{value:20_000}(settlementId, 0, 2);
        vm.prank(CONSUMER); e.settlements.reserveWindows{value:20_000}(settlementId, 2, 2);
    }

    function testA86RejectCounterfeitAndForeignAsset() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        MockStorageSettlementVault420 fake=new MockStorageSettlementVault420();
        vm.prank(CONSUMER);
        (bool ok,)=address(e.settlements).call(abi.encodeCall(e.settlements.openSettlement,(agreementId,address(fake),address(0))));
        require(!ok,"counterfeit");
        vm.prank(CONSUMER);
        (ok,)=address(e.settlements).call(abi.encodeCall(e.settlements.openSettlement,(agreementId,address(e.vault),address(fake))));
        require(!ok,"counterfeit asset");
    }
    function testA86FundingAuthorizationAndAtomicFailure() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        vm.prank(CONSUMER); bytes32 id=e.settlements.openSettlement(agreementId,address(e.vault),address(0));
        vm.deal(PROVIDER,1 ether);
        vm.prank(PROVIDER);
        (bool ok,)=address(e.settlements).call{value:10_000}(abi.encodeCall(e.settlements.reserveWindows,(id,uint32(0),uint32(1))));
        require(!ok,"foreign payer");
        vm.prank(CONSUMER);
        (ok,)=address(e.settlements).call{value:9_999}(abi.encodeCall(e.settlements.reserveWindows,(id,uint32(0),uint32(1))));
        require(!ok,"underfunding");
        vm.prank(CONSUMER);
        (ok,)=address(e.settlements).call{value:10_001}(abi.encodeCall(e.settlements.reserveWindows,(id,uint32(0),uint32(1))));
        require(!ok,"overfunding");
        require(address(e.vault).balance==0 && e.settlements.funded420(id)==0,"failed funding changed custody");
        vm.prank(CONSUMER); e.settlements.reserveWindows{value:10_000}(id,0,1);
        vm.prank(CONSUMER);
        (ok,)=address(e.settlements).call{value:10_000}(abi.encodeCall(e.settlements.reserveWindows,(id,uint32(0),uint32(1))));
        require(!ok,"duplicate window");
        vm.prank(CONSUMER);
        (ok,)=address(e.settlements).call(abi.encodeCall(e.settlements.openSettlement,(agreementId,address(e.vault),address(0))));
        require(!ok,"duplicate agreement");
        vm.prank(CONSUMER); e.settlements.abortUnfundedSettlement(id);
        uint256 before=CONSUMER.balance;
        e.settlements.refundAbortedWindows(id,0,1);
        require(CONSUMER.balance==before+10_000 && e.settlements.dischargeEvidence(agreementId,id),"actual refund");
    }
    function testA86RegisteredAlternateVaultAndCodeMutationRejected() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        VaultRegistry420 registry=e.vault.registry();
        VaultRegistry420.Vault memory cfg=registry.getVault(e.vault.vaultId());
        bytes32 vid=keccak256("alternate escrow");
        AssetVault420 other=new AssetVault420(vid,address(registry),address(e.vault.authorization()),address(e.vault.accounting()),address(this));
        registry.registerVault(vid,address(other),VaultIds420.VAULT_ESCROW,cfg.authorizationPolicyId,cfg.assetPolicyId,cfg.releasePolicyId,cfg.accountingPolicyId,0,cfg.metadataHash,cfg.manifestHash);
        vm.prank(CONSUMER);
        (bool ok,)=address(e.settlements).call(abi.encodeCall(e.settlements.openSettlement,(agreementId,address(other),address(0))));
        require(!ok,"alternate registered escrow");
        vm.prank(CONSUMER); bytes32 id=e.settlements.openSettlement(agreementId,address(e.vault),address(0));
        MockStorageSettlementVault420 fake=new MockStorageSettlementVault420();
        vm.etch(address(e.vault),address(fake).code);
        vm.prank(CONSUMER);
        (ok,)=address(e.settlements).call{value:10_000}(abi.encodeCall(e.settlements.reserveWindows,(id,uint32(0),uint32(1))));
        require(!ok && e.settlements.funded420(id)==0,"mutated runtime");
    }
    function testA86InterruptedFundingAndGenericCancellation() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        vm.prank(CONSUMER); bytes32 id=e.settlements.openSettlement(agreementId,address(e.vault),address(0));
        bytes32 vid=e.vault.vaultId();
        bytes32 action=VaultIds420.ACTION_CREATE_OBLIGATION;
        bytes32 grant=keccak256(abi.encode(vid,action));
        e.caps.revokeGrant(grant);
        vm.prank(CONSUMER);
        (bool ok,)=address(e.settlements).call{value:20_000}(abi.encodeCall(e.settlements.reserveWindows,(id,uint32(0),uint32(2))));
        require(!ok && address(e.vault).balance==0 && e.settlements.funded420(id)==0,"deposit not rolled back");
        e.caps.createGrant(keccak256("restored storage grant"),address(e.settlements),VaultIds420.COMPONENT_VAULT,action,e.vault.authorization().scopeForVault(vid),0,0,0,0,0);
        vm.prank(CONSUMER); e.settlements.reserveWindows{value:20_000}(id,0,2);
        e.caps.createGrant(keccak256("generic cancel"),address(this),VaultIds420.COMPONENT_VAULT,VaultIds420.ACTION_CANCEL_OBLIGATION,e.vault.authorization().scopeForVault(vid),0,0,0,0,0);
        (ok,)=address(e.vault).call(abi.encodeCall(e.vault.cancelObligation,(keccak256("attack"),e.settlements.canonicalObligationId(id,0))));
        require(!ok && e.settlements.custodyInvariant(id),"generic grant bypass");
    }
    function testA86RecipientFailureAndCallback() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        bytes32 id=openAndFund(e,agreementId);
        StorageCallback420 callback=new StorageCallback420();
        vm.etch(CONSUMER,address(callback).code);
        StorageCallback420(payable(CONSUMER)).configure(e.settlements,id,true);
        (,uint64 deadline)=e.settlements.windowTiming(id,1);
        vm.warp(uint256(deadline)+1);
        (bool ok,)=address(e.settlements).call(abi.encodeCall(e.settlements.refundMissedWindow,(id,uint32(0))));
        require(!ok && e.settlements.reserved420(id)==40_000 && e.settlements.custodyInvariant(id),"failed refund mutated state");
        StorageCallback420(payable(CONSUMER)).configure(e.settlements,id,false);
        e.settlements.refundMissedWindow(id,0);
        require(StorageCallback420(payable(CONSUMER)).attempted() && !StorageCallback420(payable(CONSUMER)).reentered(),"callback bypass");
        require(e.settlements.reserved420(id)==30_000 && e.settlements.custodyInvariant(id),"refund accounting");
        (ok,)=address(e.settlements).call(abi.encodeCall(e.settlements.refundMissedWindow,(id,uint32(0))));
        require(!ok,"duplicate refund");
    }
    function testFuzzA86Conservation(uint8 split,uint8 paidMask) public {
        Env storage e=env;
        (bytes32 agreementId,bytes32 commitmentId,,)=activateAgreement(e);
        vm.prank(CONSUMER); bytes32 id=e.settlements.openSettlement(agreementId,address(e.vault),address(0));
        uint32 count=uint32(split%4)+1;
        vm.prank(CONSUMER); e.settlements.reserveWindows{value:uint256(count)*10_000}(id,0,count);
        require(e.settlements.custodyInvariant(id),"partial invariant");
        if(count<4){vm.prank(CONSUMER); e.settlements.reserveWindows{value:uint256(4-count)*10_000}(id,count,4-count);}
        for(uint32 i;i<4;++i){
            (uint64 epoch,uint64 deadline)=e.settlements.windowTiming(id,i);
            if((paidMask & (uint8(1)<<i))!=0){
                vm.warp(epoch);
                bytes32 challenge=e.settlements.canonicalChallengeId(agreementId,i,epoch);
                vm.prank(PROVIDER); bytes32 proof=e.proofs.submitProof(commitmentId,challenge,epoch,abi.encodePacked(challenge,new bytes(4000)));
                e.settlements.settleWindow(id,i,proof);
            }else{vm.warp(uint256(deadline)+1);e.settlements.refundMissedWindow(id,i);}
            require(e.settlements.custodyInvariant(id),"window invariant");
        }
        require(e.settlements.dischargeEvidence(agreementId,id) && address(e.vault).balance==0,"terminal invariant");
    }
    function testBatchedReservationFullyFundsExactQuotedAmount() public {
        Env storage e = env;
        (bytes32 agreementId,,,) = activateAgreement(e);
        bytes32 settlementId = openAndFund(e, agreementId);
        StorageSettlementRegistry420.Settlement memory s = e.settlements.getSettlement(settlementId);
        require(s.windowCount == 4 && s.reservedWindows == 4, "windows");
        require(s.totalAmount420 == 40_000 && e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).reserved == 40_000, "quote");
        require(s.state == StorageSettlementRegistry420.State.FUNDED, "not funded");
        require(e.settlements.windowAmount(settlementId, 0) == 10_000, "window amount");
    }

    function testVerifiedCanonicalProofReleasesOnlyItsWindow() public {
        Env storage e = env;
        (bytes32 agreementId, bytes32 commitmentId,,) = activateAgreement(e);
        bytes32 settlementId = openAndFund(e, agreementId);
        (uint64 epoch,) = e.settlements.windowTiming(settlementId, 0);
        vm.warp(epoch);
        bytes32 challengeId = e.settlements.canonicalChallengeId(agreementId, 0, epoch);
        bytes memory proof = abi.encodePacked(challengeId,new bytes(4000));
        vm.prank(PROVIDER); bytes32 proofId = e.proofs.submitProof(commitmentId, challengeId, epoch, proof);
        e.settlements.settleWindow(settlementId, 0, proofId);
        require(e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).released == 10_000 && e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).reserved == 30_000, "release accounting");
        require(e.settlements.windowState(settlementId, 0) == StorageSettlementRegistry420.WindowState.PAID, "window state");
    }

    function testA8VerifiedWindowCannotBeRefundedAfterDeadline() public {
        Env storage e = env;
        (bytes32 agreementId, bytes32 commitmentId,,) = activateAgreement(e);
        bytes32 settlementId = openAndFund(e, agreementId);
        (uint64 epoch,uint64 deadline) = e.settlements.windowTiming(settlementId,0);
        vm.warp(epoch);
        bytes32 challenge=e.settlements.canonicalChallengeId(agreementId,0,epoch);
        vm.prank(PROVIDER); bytes32 proofId = e.proofs.submitProof(commitmentId,challenge,epoch,abi.encodePacked(challenge,new bytes(4000)));
        vm.warp(uint256(deadline)+1);
        (bool ok,) = address(e.settlements).call(abi.encodeCall(e.settlements.refundMissedWindow,(settlementId,uint32(0))));
        require(!ok && e.settlements.getSettlement(settlementId).refunded420==0,"verified window refunded");
        e.settlements.settleWindow(settlementId,0,proofId);
        require(e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).released==10_000,"valid proof not paid");
    }

    function testWrongChallengeCannotReleaseEscrow() public {
        Env storage e = env;
        (bytes32 agreementId, bytes32 commitmentId,,) = activateAgreement(e);
        bytes32 settlementId = openAndFund(e, agreementId);
        (uint64 epoch,) = e.settlements.windowTiming(settlementId, 0);
        vm.warp(epoch);
        bytes32 wrong=keccak256("wrong-challenge");
        vm.prank(PROVIDER); (bool ok,) = address(e.proofs).call(abi.encodeCall(e.proofs.submitProof,(commitmentId,wrong,epoch,abi.encodePacked(wrong,new bytes(4000)))));
        require(!ok && e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).released == 0 && e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).reserved == 40_000, "wrong proof released");
        agreementId;
    }

    function testMissedProofWindowRefundsAfterDeadlineOnly() public {
        Env storage e = env;
        (bytes32 agreementId,,,) = activateAgreement(e);
        bytes32 settlementId = openAndFund(e, agreementId);
        (, uint64 deadline) = e.settlements.windowTiming(settlementId, 0);
        vm.warp(deadline);
        (bool early,) = address(e.settlements).call(abi.encodeWithSelector(e.settlements.refundMissedWindow.selector, settlementId, uint32(0)));
        require(!early, "refund before deadline passed");
        vm.warp(uint256(deadline) + 1);
        e.settlements.refundMissedWindow(settlementId, 0);
        require(e.settlements.getSettlement(settlementId).refunded420 == 10_000 && e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).reserved == 30_000, "refund accounting");
        require(e.settlements.windowState(settlementId, 0) == StorageSettlementRegistry420.WindowState.REFUNDED, "refund state");
        agreementId;
    }

    function testPartialFundingCannotEarnAndCanAbortAfterStart() public {
        Env storage e = env;
        (bytes32 agreementId,, uint64 startTime,) = activateAgreement(e);
        vm.prank(CONSUMER);
        bytes32 settlementId = e.settlements.openSettlement(agreementId, address(e.vault), address(0));
        vm.prank(CONSUMER); e.settlements.reserveWindows{value:20_000}(settlementId, 0, 2);
        require(e.settlements.getSettlement(settlementId).state == StorageSettlementRegistry420.State.OPEN, "partially funded active");
        vm.warp(startTime);
        e.settlements.abortUnfundedSettlement(settlementId);
        e.settlements.refundAbortedWindows(settlementId, 0, 2);
        StorageSettlementRegistry420.Settlement memory s = e.settlements.getSettlement(settlementId);
        require(s.state == StorageSettlementRegistry420.State.CANCELLED, "not cancelled");
        require(e.settlements.getSettlement(settlementId).refunded420 == 20_000 && e.vault.accounting().getAccounting(e.vault.vaultId(),address(0)).reserved == 0, "abort refund");
    }

    function testAgreementAndPendingSettlementBlockCollateralWithdrawalUntilDischarge() public {
        Env storage e=env;
        (bytes32 agreementId,bytes32 commitmentId,,uint64 endTime)=activateAgreement(e);
        bytes32 settlementId=openAndFund(e,agreementId);
        ResourceProviderCollateral420 c=ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 id=c.positionId(e.providerId);
        vm.prank(PROVIDER);
        c.requestExit(id);
        vm.warp(c.withdrawableAt(id));
        vm.prank(PROVIDER);
        (bool ok,)=address(c).call(abi.encodeCall(c.withdraw,(id)));
        require(!ok && c.outstandingReservations(id)==3,"active agreement withdrawal");
        uint256 maturity=e.commitments.collateralReleaseAfter(commitmentId);
        if (maturity < endTime) maturity=endTime;
        vm.warp(maturity+1);
        // Clear independent capacity and commitment obligations first, to isolate the settlement hold.
        StorageAgreementRegistry420.Agreement memory a=e.agreements.getAgreement(agreementId);
        e.capacity.releaseCapacity(a.capacityReservationId);
        e.commitments.releaseExpiredCommitment(commitmentId);
        e.agreements.completeAgreement(agreementId);
        require(c.outstandingReservations(id)==1 && !e.agreements.collateralReleased(agreementId),"pending settlement released agreement");
        vm.prank(PROVIDER);
        (ok,)=address(c).call(abi.encodeCall(c.withdraw,(id)));
        require(!ok,"pending settlement withdrawal");
        for (uint32 i; i<4; ++i) {
            (,uint64 deadline)=e.settlements.windowTiming(settlementId,i);
            if (block.timestamp<=deadline) vm.warp(uint256(deadline)+1);
            e.settlements.refundMissedWindow(settlementId,i);
        }
        require(e.agreements.collateralReleased(agreementId) && c.outstandingReservations(id)==0,"final settlement did not discharge");
        vm.prank(PROVIDER);
        c.withdraw(id);
        require(c.getPosition(id).slashable==0 && c.custodyInvariant(),"discharged storage exit");
    }

    // Switch to exact production runtimes with identical constructor dependencies.
    // State is retained to exercise the case where a window was funded before disablement.
    function _disableProduction(Env storage e) private {
        StorageProofSchemeRegistry420 realSchemes = new StorageProofSchemeRegistry420(address(e.auth));
        StorageProofRegistry420 realProofs = new StorageProofRegistry420(address(e.commitments),address(e.schemes),address(e.nodes));
        vm.etch(address(e.schemes),address(realSchemes).code);
        vm.etch(address(e.proofs),address(realProofs).code);
    }
    function testA871FullCiphertextCannotOpenPaidAgreement() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        _disableProduction(e);
        require(!e.schemes.isProductionScheme(e.schemeId),"vulnerable scheme enabled");
        address vault=address(e.vault);
        vm.prank(CONSUMER);
        (bool ok,bytes memory reason)=address(e.settlements).call(abi.encodeCall(e.settlements.openSettlement,(agreementId,vault,address(0))));
        require(!ok && keccak256(reason)==keccak256(abi.encodeWithSelector(StorageSettlementRegistry420.InvalidProof.selector)),"economic admission not blocked");
        require(vault.balance==0 && e.agreements.settlementForAgreement(agreementId)==bytes32(0),"unexpected custody");
    }
    function testA871HistoricalProofCannotPayOrBlockRefund() public {
        Env storage e=env;
        (bytes32 agreementId,bytes32 commitmentId,,)=activateAgreement(e);
        bytes32 id=openAndFund(e,agreementId);
        (uint64 epoch,uint64 deadline)=e.settlements.windowTiming(id,0);
        vm.warp(epoch);
        bytes32 challenge=e.settlements.canonicalChallengeId(agreementId,0,epoch);
        vm.prank(PROVIDER); bytes32 receipt=e.proofs.submitProof(commitmentId,challenge,epoch,abi.encodePacked(challenge,new bytes(4000)));
        _disableProduction(e);
        require(e.proofs.getProof(receipt).exists,"history deleted");
        require(!e.proofs.matchesProductionReceipt(receipt,agreementId,challenge,epoch),"historical receipt eligible");
        (bool ok,)=address(e.settlements).call(abi.encodeCall(e.settlements.settleWindow,(id,uint32(0),receipt)));
        require(!ok && e.settlements.getSettlement(id).paid420==0,"historical proof paid");
        vm.warp(uint256(deadline)+1);
        uint256 before=CONSUMER.balance;
        e.settlements.refundMissedWindow(id,0);
        require(CONSUMER.balance==before+10_000 && e.settlements.custodyInvariant(id),"refund blocked");
    }
    function testA871DisabledSchemeCannotReceiveFurtherFunding() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        vm.prank(CONSUMER); bytes32 id=e.settlements.openSettlement(agreementId,address(e.vault),address(0));
        vm.prank(CONSUMER); e.settlements.reserveWindows{value:10_000}(id,0,1);
        _disableProduction(e);
        vm.prank(CONSUMER);
        (bool ok,)=address(e.settlements).call{value:10_000}(abi.encodeCall(e.settlements.reserveWindows,(id,uint32(1),uint32(1))));
        require(!ok && e.settlements.funded420(id)==10_000,"disabled scheme funded");
        vm.prank(CONSUMER); e.settlements.abortUnfundedSettlement(id);
        e.settlements.refundAbortedWindows(id,0,1);
        require(e.settlements.dischargeEvidence(agreementId,id),"abort blocked");
    }

    function _scheduler(Env storage e) internal returns(StorageProofChallengeRegistry420 scheduler,RandomnessRouter420 router) {
        return _schedulerWithVerifier(e, address(new StorageRandomnessTestVerifier420()), RandomnessIds420.METHOD_NATIVE_THRESHOLD_VRF);
    }

    function _schedulerWithVerifier(Env storage e, address verifier, bytes32 method)
        private returns (StorageProofChallengeRegistry420 scheduler, RandomnessRouter420 router)
    {
        RandomnessRegistry registry = new RandomnessRegistry(address(this));
        RandomnessProfileRegistry420 profiles = new RandomnessProfileRegistry420(address(this));
        RandomnessRouteRegistry420 routes = new RandomnessRouteRegistry420(address(this));
        router = new RandomnessRouter420(address(profiles),address(routes),address(registry));
        registry.bindRouter(address(router));
        bytes32 route=keccak256("storage route");
        bytes32 profile=keccak256("storage profile");
        routes.setRoute(route,address(this),verifier,method,bytes32(0),bytes32(0),true);
        profiles.setProfile(profile,route,bytes32(0),150,300,RandomnessIds420.SECURITY_HIGH,RandomnessIds420.FALLBACK_VOID,bytes32(0),true);
        scheduler=new StorageProofChallengeRegistry420(address(e.agreements),address(router),profile);
    }
    function testA872CanonicalRandomnessWindowAndReplay() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        bytes32 id=openAndFund(e,agreementId);
        Bn254RandomnessVerifier420 verifier = new Bn254RandomnessVerifier420(1, 2);
        (StorageProofChallengeRegistry420 scheduler, RandomnessRouter420 router) =
            _schedulerWithVerifier(e, address(verifier), RandomnessIds420.METHOD_EXTERNAL_VRF);
        (uint64 epoch,)=e.settlements.windowTiming(id,0);
        (bool ok,)=address(scheduler).call(abi.encodeCall(scheduler.schedule,(agreementId,uint32(0))));
        require(!ok,"early challenge");
        vm.warp(epoch);
        bytes32 req=scheduler.schedule(agreementId,0);
        (ok,)=address(scheduler).call(abi.encodeCall(scheduler.schedule,(agreementId,uint32(0))));
        require(!ok,"reroll");
        (ok,)=address(scheduler).call(abi.encodeCall(scheduler.resolvedChallenge,(agreementId,uint32(0))));
        require(!ok,"unfulfilled challenge");
        (bytes32 output, bytes memory proof) = RandomnessProofFixture420.prove(verifier, req, router.request(req));
        (ok,) = address(router).call(abi.encodeCall(router.fulfillRandomness, (req, output, hex"01")));
        require(!ok, "malformed proof supplied entropy");
        router.fulfillRandomness(req, output, proof);
        (bytes32 challenge,bytes32 seed,bytes32 requestId)=scheduler.resolvedChallenge(agreementId,0);
        require(challenge!=bytes32(0) && requestId==req && seed!=bytes32(0),"bad resolution");
        (ok,)=address(scheduler).call(abi.encodeCall(scheduler.resolvedChallenge,(agreementId,uint32(1))));
        require(!ok,"cross window");
        (uint64 next,)=e.settlements.windowTiming(id,1);
        vm.warp(next);
        bytes32 req2=scheduler.schedule(agreementId,1);
        (output, proof) = RandomnessProofFixture420.prove(verifier, req2, router.request(req2));
        router.fulfillRandomness(req2, output, proof);
        (bytes32 challenge2,,)=scheduler.resolvedChallenge(agreementId,1);
        require(req2!=req && challenge2!=challenge,"cross window collision");
    }
    function testA872EntropyTimeoutCannotReroll() public {
        Env storage e=env;
        (bytes32 agreementId,,,)=activateAgreement(e);
        bytes32 id=openAndFund(e,agreementId);
        (StorageProofChallengeRegistry420 scheduler,RandomnessRouter420 router)=_scheduler(e);
        (uint64 epoch,uint64 deadline)=e.settlements.windowTiming(id,0);
        vm.warp(epoch);
        bytes32 req=scheduler.schedule(agreementId,0);
        vm.warp(deadline+1);
        router.voidExpired(req);
        (bool ok,)=address(scheduler).call(abi.encodeCall(scheduler.schedule,(agreementId,uint32(0))));
        require(!ok,"timeout reroll");
        (ok,)=address(scheduler).call(abi.encodeCall(scheduler.resolvedChallenge,(agreementId,uint32(0))));
        require(!ok,"void entropy");
        e.settlements.refundMissedWindow(id,0);
        require(e.settlements.getSettlement(id).refunded420==10_000,"refund unavailable");
    }
}
