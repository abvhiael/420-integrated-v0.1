// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceSessionBoundary420.sol";

import "../interfaces/I420System.sol";
import "./ResourceIds420.sol";
import "./ResourceNodeRegistry420.sol";
import "./StorageCommitmentRegistry420.sol";
import "./StorageProofSchemeRegistry420.sol";
import "./IStorageProofVerifier420.sol";
import "./StorageFullCiphertextVerifier420.sol";
import "./StorageAgreementRegistry420.sol";

interface IStorageChallengeScheduler420 {
    function agreements() external view returns(address);
    function resolvedChallenge(bytes32 agreementId,uint32 index) external view returns(bytes32,bytes32,bytes32);
}

interface IProductionStorageSettlement420 {
    function proofs() external view returns (address);
    function canonicalChallengeId(bytes32 agreementId,uint32 windowIndex,uint64 epoch) external view returns(bytes32);
    function windowTiming(bytes32 settlementId,uint32 windowIndex) external view returns(uint64,uint64);
}

contract StorageProofRegistry420 is I420System {
    uint256 public constant MAX_PROOF_BYTES = 65_536;
    struct ProofReceipt { bytes32 commitmentId; bytes32 challengeId; bytes32 proofDigest; uint64 challengeEpoch; uint64 submittedAt; bool exists; }
    StorageCommitmentRegistry420 public immutable commitments;
    StorageProofSchemeRegistry420 public immutable schemes;
    ResourceNodeRegistry420 public immutable nodes;
    mapping(bytes32 => ProofReceipt) private _proofs;
    mapping(bytes32 => mapping(bytes32 => bool)) public challengeConsumed;
    uint256 private _entered;
    mapping(bytes32 => bytes32) public productionProofSpec;
    mapping(bytes32 => bytes32) public productionProofVerifierHash;
    mapping(bytes32 => bytes32) public productionProofAgreement;
    StorageAgreementRegistry420 public productionAgreements;
    mapping(bytes32 => bytes32) public receiptProvenance;
    IStorageChallengeScheduler420 public challengeScheduler;
    bytes32 public challengeSchedulerCodeHash;
    mapping(bytes32 => mapping(uint32 => bytes32)) public privateWindowReceipt;
    bytes32 private constant PRIVATE_SPEC = keccak256("420/STORAGE/ZK_FULL_SHARD_MIMC_BN254/V1");
    event ChallengeSchedulerBound(address indexed scheduler,bytes32 codeHash);
    event StorageProofProvenanceRecorded(bytes32 indexed proofId,bytes32 indexed provenance);
    bytes32 public constant FULL_CIPHERTEXT_SPEC = keccak256("420/STORAGE/FULL_CIPHERTEXT_KECCAK256/V1");
    error ZeroAddress(); error InvalidProof(); error ProofExists(); error ChallengeReplayed(); error ChallengeOutsideCommitment(); error ProofTooEarly(); error ProofTooLate(); error InactiveStoreNode(); error InactiveProofScheme(); error VerificationFailed(); error Reentrancy();
    event StorageProofAccepted(bytes32 indexed proofId, bytes32 indexed commitmentId, bytes32 indexed challengeId, bytes32 proofDigest, uint64 challengeEpoch, uint64 submittedAt);
    modifier nonReentrant() { if (_entered != 0) revert Reentrancy(); _entered = 1; _; _entered = 0; }
    constructor(address commitments_, address schemes_, address nodes_) {
        if (commitments_ == address(0) || schemes_ == address(0) || nodes_ == address(0)) revert ZeroAddress();
        commitments = StorageCommitmentRegistry420(commitments_); schemes = StorageProofSchemeRegistry420(schemes_); nodes = ResourceNodeRegistry420(nodes_);
    }
    function systemName() external pure returns (string memory) { return "StorageProofRegistry420"; }
    function protocolVersion() external pure returns (uint32) { return 1; }
    /// @notice One-time governance binding to the canonical agreement registry.
    function bindProductionAgreements(address registry) external {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if (msg.sender != commitments.providers().governanceTimelock() || address(productionAgreements) != address(0) || registry.code.length == 0) revert InvalidProof();
        StorageAgreementRegistry420 a = StorageAgreementRegistry420(registry);
        if (address(a.commitments()) != address(commitments) || address(a.nodes()) != address(nodes) || address(a.schemes()) != address(schemes)
            || a.settlementController().codehash != a.settlementControllerCodeHash()
            || IProductionStorageSettlement420(a.settlementController()).proofs() != address(this)) revert InvalidProof();
        productionAgreements = a;
    }
    function bindChallengeScheduler(address scheduler,bytes32 expectedCodeHash) external {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if(msg.sender != commitments.providers().governanceTimelock() || address(productionAgreements)==address(0)
            || address(challengeScheduler)!=address(0) || scheduler.code.length==0 || scheduler.codehash!=expectedCodeHash
            || IStorageChallengeScheduler420(scheduler).agreements()!=address(productionAgreements)) revert InvalidProof();
        challengeScheduler=IStorageChallengeScheduler420(scheduler);
        challengeSchedulerCodeHash=expectedCodeHash;
        emit ChallengeSchedulerBound(scheduler,expectedCodeHash);
    }
    function submitPrivateWindowProof(bytes32 agreementId,uint32 index,bytes calldata proof) external nonReentrant returns(bytes32 proofId) {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        StorageAgreementRegistry420 a=productionAgreements;
        if(address(a)==address(0)||address(challengeScheduler)==address(0)||address(challengeScheduler).codehash!=challengeSchedulerCodeHash
            || a.settlementController().codehash!=a.settlementControllerCodeHash() || proof.length!=288 || index>=4096
            || privateWindowReceipt[agreementId][index]!=0 || a.settlementFinalized(agreementId)) revert InvalidProof();
        StorageAgreementRegistry420.Agreement memory agreement=a.getAgreement(agreementId);
        if(agreement.state!=StorageAgreementRegistry420.State.ACTIVE || !schemes.isProductionScheme(agreement.proofSchemeId)
            || !schemes.isActive(agreement.proofSchemeId)) revert InvalidProof();
        bytes32 commitmentId=agreement.commitmentId;
        StorageCommitmentRegistry420.Commitment memory commitment=commitments.getCommitment(commitmentId);
        if(a.agreementForCommitment(commitmentId)!=agreementId || commitment.proofSchemeId!=agreement.proofSchemeId
            || commitment.contentRoot!=agreement.contentRoot || commitment.sizeBytes!=3968 || agreement.sizeBytes!=3968 || commitments.collateralReleased(commitmentId)
            || commitments.collateralReservation(commitmentId)==0 || !nodes.isActiveFor(commitment.nodeId,ResourceIds420.SERVICE_STORE)) revert InvalidProof();
        if(msg.sender!=nodes.getNode(commitment.nodeId).operatorAccount && msg.sender!=commitments.providers().getProvider(commitment.providerId).operatorAccount) revert InvalidProof();
        bytes32 settlementId=a.settlementForAgreement(agreementId);
        if(settlementId==0) revert InvalidProof();
        (uint64 epoch,uint64 deadline)=IProductionStorageSettlement420(a.settlementController()).windowTiming(settlementId,index);
        if(block.timestamp<epoch||block.timestamp>deadline) revert InvalidProof();
        (bytes32 challenge,,)=challengeScheduler.resolvedChallenge(agreementId,index);
        if(challenge==0||challengeConsumed[commitmentId][challenge]) revert InvalidProof();
        StorageProofSchemeRegistry420.Scheme memory scheme=schemes.getScheme(agreement.proofSchemeId);
        if(scheme.specHash!=PRIVATE_SPEC) revert InvalidProof();
        bytes32 scope=keccak256(abi.encode("420/STORAGE/PRIVATE_WITNESS_SCOPE/V1",block.chainid,address(challengeScheduler),agreementId,commitment.providerId,commitmentId,agreement.proofSchemeId,index));
        if(!StoragePrivateWitnessVerifier420(scheme.verifier).verifyScoped(commitment.contentRoot,scope,challenge,proof)) revert VerificationFailed();
        bytes32 digest=keccak256(proof);
        proofId=canonicalProofId(commitmentId,challenge,digest);
        if(_proofs[proofId].exists) revert ProofExists();
        challengeConsumed[commitmentId][challenge]=true;
        privateWindowReceipt[agreementId][index]=proofId;
        productionProofSpec[proofId]=PRIVATE_SPEC;
        productionProofVerifierHash[proofId]=scheme.verifier.codehash;
        productionProofAgreement[proofId]=agreementId;
        bytes32 provenance=keccak256(abi.encode("420/STORAGE/PRIVATE_RECEIPT/V1",block.chainid,address(this),agreementId,index,scope,challenge,schemes.schemeProvenance(agreement.proofSchemeId),digest));
        receiptProvenance[proofId]=provenance;
        _proofs[proofId]=ProofReceipt(commitmentId,challenge,digest,epoch,uint64(block.timestamp),true);
        emit StorageProofProvenanceRecorded(proofId,provenance);
        emit StorageProofAccepted(proofId,commitmentId,challenge,digest,epoch,uint64(block.timestamp));
    }
    function matchesPrivateWindowReceipt(bytes32 proofId,bytes32 agreementId,uint32 index,uint64 epoch) public view returns(bool) {
        if(proofId==0||privateWindowReceipt[agreementId][index]!=proofId||productionProofSpec[proofId]!=PRIVATE_SPEC) return false;
        StorageAgreementRegistry420.Agreement memory a=productionAgreements.getAgreement(agreementId);
        return _proofs[proofId].exists && _proofs[proofId].challengeEpoch==epoch && _proofs[proofId].commitmentId==a.commitmentId
            && productionProofAgreement[proofId]==agreementId && productionProofVerifierHash[proofId]==schemes.verifierCodeHash(a.proofSchemeId);
    }
    function payableWindowReceipt(bytes32 proofId,bytes32 agreementId,uint32 index,uint64 epoch) external view returns(bool) {
        if (_privateAgreement(agreementId)) return matchesPrivateWindowReceipt(proofId,agreementId,index,epoch);
        return this.matchesProductionReceipt(proofId,agreementId,_legacyWindowChallenge(agreementId,index,epoch),epoch);
    }
    function hasPayableWindowReceipt(bytes32 agreementId,uint32 index,uint64 epoch) external view returns(bool) {
        if (_privateAgreement(agreementId)) return matchesPrivateWindowReceipt(privateWindowReceipt[agreementId][index],agreementId,index,epoch);
        return this.isProductionAgreement(address(productionAgreements),agreementId)
            && challengeConsumed[productionAgreements.getAgreement(agreementId).commitmentId][_legacyWindowChallenge(agreementId,index,epoch)];
    }
    function _privateAgreement(bytes32 agreementId) private view returns(bool) {
        return schemes.getScheme(productionAgreements.getAgreement(agreementId).proofSchemeId).specHash==PRIVATE_SPEC;
    }
    function _legacyWindowChallenge(bytes32 agreementId,uint32 index,uint64 epoch) private view returns(bytes32) {
        return IProductionStorageSettlement420(productionAgreements.settlementController()).canonicalChallengeId(agreementId,index,epoch);
    }
    function _productionChallenge(bytes32 commitmentId, bytes32 challengeId, uint64 epoch) private view returns(bytes32 agreementId) {
        StorageAgreementRegistry420 a = productionAgreements;
        if (address(a) == address(0) || a.settlementController().codehash != a.settlementControllerCodeHash()) revert InvalidProof();
        agreementId = a.agreementForCommitment(commitmentId);
        StorageAgreementRegistry420.Agreement memory agreement = a.getAgreement(agreementId);
        if (agreement.commitmentId != commitmentId || epoch <= agreement.startTime || epoch > agreement.endTime
            || a.settlementForAgreement(agreementId) == bytes32(0) || a.settlementFinalized(agreementId)) revert InvalidProof();
        uint256 elapsed = uint256(epoch) - agreement.startTime;
        if (epoch != agreement.endTime && elapsed % agreement.proofInterval != 0) revert InvalidProof();
        uint256 index = (elapsed + agreement.proofInterval - 1) / agreement.proofInterval - 1;
        if (index >= 4096) revert InvalidProof();
        IProductionStorageSettlement420 controller = IProductionStorageSettlement420(a.settlementController());
        (uint64 expected,) = controller.windowTiming(a.settlementForAgreement(agreementId),uint32(index));
        if (expected != epoch || challengeId != controller.canonicalChallengeId(agreementId,uint32(index),epoch)) revert InvalidProof();
    }
    function isProductionAgreement(address registry, bytes32 agreementId) external view virtual returns (bool) {
        if (address(productionAgreements) != registry || registry == address(0)) return false;
        StorageAgreementRegistry420.Agreement memory a = productionAgreements.getAgreement(agreementId);
        return schemes.isProductionScheme(a.proofSchemeId) && schemes.isActive(a.proofSchemeId)
            && (schemes.getScheme(a.proofSchemeId).specHash==PRIVATE_SPEC ? a.sizeBytes==3968 : a.sizeBytes<=65504);
    }
    function matchesProductionReceipt(bytes32 proofId, bytes32 agreementId, bytes32 challengeId, uint64 epoch) external view virtual returns(bool) {
        ProofReceipt memory receipt = _proofs[proofId];
        if (!receipt.exists || productionProofSpec[proofId] == FULL_CIPHERTEXT_SPEC || productionProofSpec[proofId] == bytes32(0) || productionProofAgreement[proofId] != agreementId
            || receipt.challengeId != challengeId || receipt.challengeEpoch != epoch) return false;
        StorageAgreementRegistry420.Agreement memory a = productionAgreements.getAgreement(agreementId);
        return receipt.commitmentId == a.commitmentId && productionProofVerifierHash[proofId] == schemes.verifierCodeHash(a.proofSchemeId);
    }
    function canonicalProofId(bytes32 commitmentId, bytes32 challengeId, bytes32 proofDigest) public pure returns (bytes32) { return keccak256(abi.encode("420/STORAGE/PROOF_RECEIPT/V1", commitmentId, challengeId, proofDigest)); }
    function submitProof(bytes32 commitmentId, bytes32 challengeId, uint64 challengeEpoch, bytes calldata proof) external nonReentrant returns (bytes32 proofId) {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if (commitmentId == bytes32(0) || challengeId == bytes32(0) || challengeEpoch == 0 || proof.length == 0 || proof.length > MAX_PROOF_BYTES) revert InvalidProof();
        if (challengeConsumed[commitmentId][challengeId]) revert ChallengeReplayed();
        StorageCommitmentRegistry420.Commitment memory commitment = commitments.getCommitment(commitmentId);
        if (challengeEpoch < commitment.startTime || challengeEpoch > commitment.endTime) revert ChallengeOutsideCommitment();
        if (block.timestamp < challengeEpoch) revert ProofTooEarly();
        if (commitments.collateralReservation(commitmentId) == bytes32(0) || commitments.collateralReleased(commitmentId)) revert InactiveStoreNode();
        if (!nodes.isActiveFor(commitment.nodeId, ResourceIds420.SERVICE_STORE)) revert InactiveStoreNode();
        StorageProofSchemeRegistry420.Scheme memory scheme = schemes.getScheme(commitment.proofSchemeId);
        if (!schemes.isActive(commitment.proofSchemeId)) revert InactiveProofScheme();
        if (block.timestamp > uint256(challengeEpoch) + uint256(scheme.maxProofDelay)) revert ProofTooLate();
        bytes32 agreementId;
        bool production = scheme.specHash == FULL_CIPHERTEXT_SPEC;
        if (production) {
            if (!schemes.isProductionScheme(commitment.proofSchemeId)) revert InvalidProof();
            agreementId = _productionChallenge(commitmentId, challengeId, challengeEpoch);
            ResourceNodeRegistry420.Node memory node = nodes.getNode(commitment.nodeId);
            if (msg.sender != node.operatorAccount && msg.sender != commitments.providers().getProvider(commitment.providerId).operatorAccount) revert InvalidProof();
            if (proof.length != uint256(commitment.sizeBytes) + 32 || bytes32(proof[:32]) != challengeId
                || keccak256(proof[32:]) != commitment.contentRoot) revert VerificationFailed();
        }
        bytes32 proofDigest = keccak256(proof);
        proofId = canonicalProofId(commitmentId, challengeId, proofDigest);
        if (_proofs[proofId].exists) revert ProofExists();
        challengeConsumed[commitmentId][challengeId] = true;
        bool verified;
        try IStorageProofVerifier420(scheme.verifier).verifyStorageProof(commitment.proofSchemeId, commitmentId, commitment.providerId, commitment.nodeId, commitment.contentRoot, commitment.replicaRoot, challengeId, challengeEpoch, proof) returns (bool ok) { verified = ok; } catch { revert VerificationFailed(); }
        if (!verified) revert VerificationFailed();
        if (production) {
            productionProofSpec[proofId] = FULL_CIPHERTEXT_SPEC;
            productionProofVerifierHash[proofId] = scheme.verifier.codehash;
            productionProofAgreement[proofId] = agreementId;
        }
        bytes32 provenance = keccak256(abi.encode("420/STORAGE/RECEIPT_PROVENANCE/V1",block.chainid,address(this),commitment.proofSchemeId,scheme.specHash,scheme.verifier,scheme.verifier.codehash,schemes.schemeProvenance(commitment.proofSchemeId),commitmentId,challengeId,challengeEpoch,proofDigest));
        receiptProvenance[proofId] = provenance;
        emit StorageProofProvenanceRecorded(proofId,provenance);
        _proofs[proofId] = ProofReceipt(commitmentId, challengeId, proofDigest, challengeEpoch, uint64(block.timestamp), true);
        emit StorageProofAccepted(proofId, commitmentId, challengeId, proofDigest, challengeEpoch, uint64(block.timestamp));
    }
    function getProof(bytes32 proofId) external view returns (ProofReceipt memory receipt) { receipt = _proofs[proofId]; if (!receipt.exists) revert InvalidProof(); }
    function hasVerifiedChallenge(bytes32 commitmentId, bytes32 challengeId) external view returns (bool) { return challengeConsumed[commitmentId][challengeId]; }
}
