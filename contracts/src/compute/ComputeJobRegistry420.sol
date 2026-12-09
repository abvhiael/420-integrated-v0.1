// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./ComputePolicyRegistry420.sol";

/// @notice Authoritative request check required before job creation.
interface IComputeJobRequestEvidence420 {
    function validRequest(bytes32 requestId, address owner, bytes32 requestCommitment, bytes32 manifestHash,
        bytes32 workloadType, bytes32 inputCommitment, bytes32 outputSchemaCommitment, uint64 deadline)
        external view returns (bool);
}
interface IComputeJobFundingEvidence420 {
    function funded(bytes32 jobId, address owner, bytes32 fundingRef) external view returns (bool);
}
interface IComputeJobMatchEvidence420 {
    function matched(bytes32 jobId, bytes32 requestId, bytes32 matchId, bytes32 manifestHash) external view returns (bool);
    function accepted(bytes32 jobId, bytes32 matchId, bytes32 acceptanceRef) external view returns (bool);
}
interface IComputeJobWorkerEvidence420 {
    function authorizedAssignment(bytes32 jobId, bytes32 matchId, address worker, bytes32 assignmentRef) external view returns (bool);
    function committedResult(bytes32 jobId, bytes32 assignmentRef, bytes32 resultCommitment) external view returns (bool);
}
interface IComputeJobVerificationEvidence420 {
    function verified(bytes32 jobId, bytes32 resultCommitment, address verifier, bytes32 decisionRef, bool approved)
        external view returns (bool);
}
interface IComputeJobSettlementEvidence420 {
    function settled(bytes32 jobId, bytes32 verificationRef, bytes32 settlementRef) external view returns (bool);
}
interface IComputeJobRefundEvidence420 {
    function refunded(bytes32 jobId, bytes32 refundRef) external view returns (bool);
}

/// @notice CMP-1.1 job record and bounded lifecycle. Does not custody funds,
/// attest execution, choose matches/verifiers or pay workers.
contract ComputeJobRegistry420 {
    enum Status { NONE, CREATED, FUNDED, MATCHED, ACCEPTED, RUNNING, RESULT_COMMITTED, VERIFIED, SETTLED,
        CANCELLED, EXPIRED, FAILED, DISPUTED, REFUNDED }
    struct Job {
        address owner;
        bytes32 requestId;
        bytes32 requestCommitment;
        bytes32 manifestHash;
        bytes32 workloadType;
        bytes32 inputCommitment;
        bytes32 outputSchemaCommitment;
        bytes32 matchId;
        bytes32 fundingRef;
        bytes32 acceptanceRef;
        bytes32 assignmentRef;
        address worker;
        bytes32 resultCommitment;
        address verifier;
        bytes32 verificationRef;
        bytes32 settlementRef;
        bytes32 verificationPolicyId;
        bytes32 verificationPolicyCommitment;
        uint32 verificationPolicyRevision;
        uint64 deadline;
        uint64 revision;
        Status status;
    }
    bytes32 private constant JOB_DOMAIN = keccak256("420/COMPUTE/JOB/V1");
    bytes32 private constant CANCEL_DOMAIN = keccak256("420/COMPUTE/JOB/CANCEL/V1");
    bytes32 private constant EXPIRY_DOMAIN = keccak256("420/COMPUTE/JOB/EXPIRY/V1");
    IComputeJobRequestEvidence420 public immutable requestEvidence;
    IComputeJobFundingEvidence420 public immutable fundingEvidence;
    IComputeJobMatchEvidence420 public immutable matchEvidence;
    IComputeJobWorkerEvidence420 public immutable workerEvidence;
    IComputeJobVerificationEvidence420 public immutable verificationEvidence;
    IComputeJobSettlementEvidence420 public immutable settlementEvidence;
    address public immutable policyBindingAdmin;
    ComputePolicyRegistry420 public verificationPolicies;
    uint64 public nextJobNonce;
    mapping(bytes32 => Job) private jobs;
    mapping(bytes32 => bool) public requestUsed;
    error BadInput();
    error UnknownJob();
    error WrongState();
    error StaleRevision();
    error Unauthorized();
    error UnprovenEvidence();
    event JobCreated(bytes32 indexed jobId, bytes32 indexed requestId, address indexed owner, bytes32 manifestHash,
        bytes32 workloadType, bytes32 inputCommitment, bytes32 outputSchemaCommitment);
    event JobTransition(bytes32 indexed jobId, Status indexed previous, Status indexed current,
        uint64 previousRevision, uint64 currentRevision, address actor, bytes32 evidenceRef);
    event WorkerAssigned(bytes32 indexed jobId, address indexed worker, bytes32 assignmentRef);
    event ResultRecorded(bytes32 indexed jobId, bytes32 resultCommitment);
    event VerifierDecision(bytes32 indexed jobId, address indexed verifier, bytes32 decisionRef, bool approved);
    event VerificationPolicyRegistryBound(address indexed registry);
    event VerificationPolicyBound(
        bytes32 indexed jobId,
        bytes32 indexed policyId,
        uint32 indexed policyRevision,
        bytes32 policyCommitment,
        uint64 previousJobRevision,
        uint64 currentJobRevision
    );

    constructor(address request_, address funding_, address match_, address worker_, address verification_, address settlement_) {
        if (request_.code.length == 0 || funding_.code.length == 0 || match_.code.length == 0
            || worker_.code.length == 0 || verification_.code.length == 0 || settlement_.code.length == 0)
            revert BadInput();
        requestEvidence = IComputeJobRequestEvidence420(request_);
        fundingEvidence = IComputeJobFundingEvidence420(funding_);
        matchEvidence = IComputeJobMatchEvidence420(match_);
        workerEvidence = IComputeJobWorkerEvidence420(worker_);
        verificationEvidence = IComputeJobVerificationEvidence420(verification_);
        settlementEvidence = IComputeJobSettlementEvidence420(settlement_);
        policyBindingAdmin = msg.sender;
    }

    /// @notice One-time deployment binding to the canonical Compute policy registry.
    /// @dev Binding grants no policy publication or lifecycle authority.
    function bindVerificationPolicyRegistry(address policyRegistry) external {
        if (
            msg.sender != policyBindingAdmin || address(verificationPolicies) != address(0)
                || policyRegistry == address(0) || policyRegistry.code.length == 0
        ) revert Unauthorized();
        ComputePolicyRegistry420 candidate = ComputePolicyRegistry420(policyRegistry);
        if (candidate.KIND_VERIFICATION() == bytes32(0)) revert BadInput();
        verificationPolicies = candidate;
        emit VerificationPolicyRegistryBound(policyRegistry);
    }

    function job(bytes32 jobId) external view returns (Job memory) {
        Job memory record = jobs[jobId];
        if (record.status == Status.NONE) revert UnknownJob();
        return record;
    }

    /// @notice Request is checked against immutable on-chain authority before a job ID is allocated.
    /// The separate signed off-chain manifest/payer authorization remains a production gate.
    function createJob(bytes32 requestId, bytes32 requestCommitment, bytes32 manifestHash, bytes32 workloadType,
        bytes32 inputCommitment, bytes32 outputSchemaCommitment, uint64 deadline) external returns (bytes32 jobId) {
        if (requestId == 0 || requestCommitment == 0 || manifestHash == 0 || workloadType == 0
            || inputCommitment == 0 || outputSchemaCommitment == 0 || deadline <= block.timestamp
            || requestUsed[requestId]) revert BadInput();
        if (!requestEvidence.validRequest(requestId, msg.sender, requestCommitment, manifestHash, workloadType,
                inputCommitment, outputSchemaCommitment, deadline)) revert UnprovenEvidence();
        uint64 nonce = ++nextJobNonce;
        jobId = keccak256(abi.encode(JOB_DOMAIN, block.chainid, address(this), nonce, requestId));
        Job storage j = jobs[jobId];
        j.owner = msg.sender;
        j.requestId = requestId;
        j.requestCommitment = requestCommitment;
        j.manifestHash = manifestHash;
        j.workloadType = workloadType;
        j.inputCommitment = inputCommitment;
        j.outputSchemaCommitment = outputSchemaCommitment;
        j.deadline = deadline;
        j.revision = 1;
        j.status = Status.CREATED;
        requestUsed[requestId] = true;
        emit JobCreated(jobId, requestId, msg.sender, manifestHash, workloadType, inputCommitment, outputSchemaCommitment);
    }

    function recordFunding(bytes32 jobId, uint64 expectedRevision, bytes32 fundingRef) external {
        Job storage j = _guard(jobId, expectedRevision, Status.CREATED);
        if (msg.sender != j.owner) revert Unauthorized();
        if (fundingRef == 0 || !fundingEvidence.funded(jobId, j.owner, fundingRef)) revert UnprovenEvidence();
        j.fundingRef = fundingRef;
        _transition(jobId, j, Status.FUNDED, fundingRef);
    }
    function recordMatch(bytes32 jobId, uint64 expectedRevision, bytes32 matchId) external {
        Job storage j = _guard(jobId, expectedRevision, Status.FUNDED);
        if (msg.sender != j.owner) revert Unauthorized();
        if (matchId == 0 || !matchEvidence.matched(jobId, j.requestId, matchId, j.manifestHash)) revert UnprovenEvidence();
        j.matchId = matchId;
        _transition(jobId, j, Status.MATCHED, matchId);
    }
    function recordAcceptance(bytes32 jobId, uint64 expectedRevision, bytes32 acceptanceRef) external {
        Job storage j = _guard(jobId, expectedRevision, Status.MATCHED);
        if (msg.sender != address(matchEvidence) || acceptanceRef == 0
            || !matchEvidence.accepted(jobId, j.matchId, acceptanceRef)) revert UnprovenEvidence();
        j.acceptanceRef = acceptanceRef;
        _transition(jobId, j, Status.ACCEPTED, acceptanceRef);
    }
    /// @notice Freeze the exact current verification policy before execution begins.
    /// @dev Later policy publication/suspension cannot rewrite these stored historical semantics.
    function bindVerificationPolicy(
        bytes32 jobId,
        uint64 expectedRevision,
        bytes32 policyId,
        uint32 policyRevision,
        bytes32 policyCommitment
    ) external {
        Job storage j = _guard(jobId, expectedRevision, Status.ACCEPTED);
        if (msg.sender != j.owner) revert Unauthorized();
        if (
            address(verificationPolicies) == address(0) || policyId == bytes32(0)
                || policyRevision == 0 || policyCommitment == bytes32(0)
                || j.verificationPolicyId != bytes32(0)
        ) revert BadInput();
        if (
            !verificationPolicies.isCurrentAcceptable(
                policyId,
                policyRevision,
                verificationPolicies.KIND_VERIFICATION(),
                policyCommitment
            )
        ) revert UnprovenEvidence();

        uint64 prior = j.revision;
        j.verificationPolicyId = policyId;
        j.verificationPolicyRevision = policyRevision;
        j.verificationPolicyCommitment = policyCommitment;
        j.revision = prior + 1;
        emit VerificationPolicyBound(
            jobId,
            policyId,
            policyRevision,
            policyCommitment,
            prior,
            j.revision
        );
    }

    function assignWorker(bytes32 jobId, uint64 expectedRevision, address worker, bytes32 assignmentRef) external {
        Job storage j = _guard(jobId, expectedRevision, Status.ACCEPTED);
        if (
            address(verificationPolicies) != address(0)
                && (
                    j.verificationPolicyId == bytes32(0)
                        || j.verificationPolicyRevision == 0
                        || j.verificationPolicyCommitment == bytes32(0)
                )
        ) revert UnprovenEvidence();
        if (msg.sender != address(workerEvidence) || worker == address(0) || assignmentRef == 0
            || !workerEvidence.authorizedAssignment(jobId, j.matchId, worker, assignmentRef)) revert UnprovenEvidence();
        j.worker = worker;
        j.assignmentRef = assignmentRef;
        _transition(jobId, j, Status.RUNNING, assignmentRef);
        emit WorkerAssigned(jobId, worker, assignmentRef);
    }
    /// @notice Records a worker-evidence result that was committed under the accepted attempt deadline.
    /// @dev The evidence adapter is responsible for proving the result commitment was made on time. This
    ///      permits a timely committed result to be relayed into canonical state after the wall-clock deadline
    ///      without allowing new late execution.
    function recordResult(bytes32 jobId, uint64 expectedRevision, bytes32 resultCommitment) external {
        Job storage j = jobs[jobId];
        if (j.status == Status.NONE) revert UnknownJob();
        if (j.status != Status.RUNNING) revert WrongState();
        if (j.revision != expectedRevision) revert StaleRevision();
        if (msg.sender != j.worker || resultCommitment == 0
            || !workerEvidence.committedResult(jobId, j.assignmentRef, resultCommitment)) revert UnprovenEvidence();
        j.resultCommitment = resultCommitment;
        _transition(jobId, j, Status.RESULT_COMMITTED, resultCommitment);
        emit ResultRecorded(jobId, resultCommitment);
    }
    function recordVerification(bytes32 jobId, uint64 expectedRevision, address verifier, bytes32 decisionRef,
        bool approved) external {
        Job storage j = _guard(jobId, expectedRevision, Status.RESULT_COMMITTED);
        if (msg.sender != address(verificationEvidence) || verifier == address(0) || verifier == j.worker
            || decisionRef == 0 || !verificationEvidence.verified(jobId, j.resultCommitment, verifier, decisionRef, approved))
            revert UnprovenEvidence();
        j.verifier = verifier;
        j.verificationRef = decisionRef;
        _transition(jobId, j, approved ? Status.VERIFIED : Status.FAILED, decisionRef);
        emit VerifierDecision(jobId, verifier, decisionRef, approved);
    }
    function recordSettlement(bytes32 jobId, uint64 expectedRevision, bytes32 settlementRef) external {
        Job storage j = _guard(jobId, expectedRevision, Status.VERIFIED);
        if (msg.sender != address(settlementEvidence) || settlementRef == 0
            || !settlementEvidence.settled(jobId, j.verificationRef, settlementRef)) revert UnprovenEvidence();
        j.settlementRef = settlementRef;
        _transition(jobId, j, Status.SETTLED, settlementRef);
    }

    /// @notice Requester-controlled cancellation before irrevocable execution.
    /// @dev RUNNING and later states are intentionally excluded from this V1 repository path.
    function recordCancellation(bytes32 jobId, uint64 expectedRevision) external returns (bytes32 cancellationRef) {
        Job storage j = jobs[jobId];
        if (j.status == Status.NONE) revert UnknownJob();
        if (j.revision != expectedRevision) revert StaleRevision();
        if (msg.sender != j.owner) revert Unauthorized();
        if (j.status != Status.CREATED && j.status != Status.FUNDED && j.status != Status.MATCHED && j.status != Status.ACCEPTED)
            revert WrongState();
        cancellationRef = keccak256(abi.encode(
            CANCEL_DOMAIN, block.chainid, address(this), jobId, j.requestId, expectedRevision, msg.sender
        ));
        _transition(jobId, j, Status.CANCELLED, cancellationRef);
    }

    /// @notice Permissionless canonical deadline expiry before execution begins.
    function recordExpiry(bytes32 jobId, uint64 expectedRevision) external returns (bytes32 expiryRef) {
        Job storage j = jobs[jobId];
        if (j.status == Status.NONE) revert UnknownJob();
        if (j.revision != expectedRevision) revert StaleRevision();
        if (block.timestamp <= j.deadline) revert BadInput();
        if (j.status != Status.CREATED && j.status != Status.FUNDED && j.status != Status.MATCHED && j.status != Status.ACCEPTED)
            revert WrongState();
        expiryRef = keccak256(abi.encode(
            EXPIRY_DOMAIN, block.chainid, address(this), jobId, j.requestId, expectedRevision, j.deadline
        ));
        _transition(jobId, j, Status.EXPIRED, expiryRef);
    }

    /// @notice Canonical expiry for a RUNNING job whose active accepted attempt expired.
    /// @dev Only the bound worker-evidence adapter may prove this transition. The adapter is responsible
    ///      for proving there is no timely committed result for the active attempt and for releasing capacity
    ///      atomically with this transition.
    function recordRunningExpiry(bytes32 jobId, uint64 expectedRevision, bytes32 expiryRef) external {
        Job storage j = jobs[jobId];
        if (j.status == Status.NONE) revert UnknownJob();
        if (j.status != Status.RUNNING) revert WrongState();
        if (j.revision != expectedRevision) revert StaleRevision();
        if (msg.sender != address(workerEvidence) || expiryRef == bytes32(0)) revert Unauthorized();
        if (block.timestamp <= j.deadline) revert BadInput();
        _transition(jobId, j, Status.EXPIRED, expiryRef);
    }

    /// @notice Unsuccessful terminal dispositions become REFUNDED only after the bound settlement
    /// adapter proves an actual payer transfer. SETTLED jobs keep SETTLED while unused residual
    /// refunds are recorded separately by the settlement adapter.
    function recordDispute(bytes32 jobId, uint64 expectedRevision, bytes32 disputeRef) external {
        Job storage j = _guard(jobId, expectedRevision, Status.VERIFIED);
        if (msg.sender != address(settlementEvidence) || disputeRef == bytes32(0))
            revert Unauthorized();
        _transition(jobId, j, Status.DISPUTED, disputeRef);
    }

    function recordDisputeResolution(bytes32 jobId, uint64 expectedRevision,
        bytes32 resolutionRef, bool providerWins) external
    {
        Job storage j = _guard(jobId, expectedRevision, Status.DISPUTED);
        if (msg.sender != address(settlementEvidence) || resolutionRef == bytes32(0))
            revert Unauthorized();
        _transition(jobId, j, providerWins ? Status.VERIFIED : Status.FAILED, resolutionRef);
    }

    function recordRefund(bytes32 jobId, uint64 expectedRevision, bytes32 refundRef) external {
        Job storage j = jobs[jobId];
        if (j.status == Status.NONE) revert UnknownJob();
        if (j.revision != expectedRevision) revert StaleRevision();
        if (msg.sender != address(settlementEvidence) || refundRef == bytes32(0)) revert Unauthorized();
        if (j.status != Status.CANCELLED && j.status != Status.EXPIRED && j.status != Status.FAILED)
            revert WrongState();
        if (!IComputeJobRefundEvidence420(address(settlementEvidence)).refunded(jobId, refundRef))
            revert UnprovenEvidence();
        j.settlementRef = refundRef;
        _transition(jobId, j, Status.REFUNDED, refundRef);
    }

    /// @dev Post-execution cancellation/expiry remain blocked; disputes use the named guarded path above.
    function _guard(bytes32 jobId, uint64 expectedRevision, Status expected) private view returns (Job storage j) {
        j = jobs[jobId];
        if (j.status == Status.NONE) revert UnknownJob();
        if (j.status != expected) revert WrongState();
        if (j.revision != expectedRevision) revert StaleRevision();
        if (block.timestamp > j.deadline && expected != Status.RESULT_COMMITTED
            && expected != Status.VERIFIED && expected != Status.DISPUTED)
            revert BadInput();
    }
    function _transition(bytes32 jobId, Job storage j, Status next, bytes32 evidenceRef) private {
        Status prior = j.status;
        uint64 revision = j.revision;
        j.status = next;
        j.revision = revision + 1;
        emit JobTransition(jobId, prior, next, revision, j.revision, msg.sender, evidenceRef);
    }
}
