// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./ComputeJobPolicyEnforcedVerification420.sol";
import "./ComputeJobMatchedWorkerEvidence420.sol";

/// @notice Audio artifact integrity profile, NOT proof of model inference or artistic quality.
/// @dev Independent appointed verifier privately checks the manifest, receipt and actual bytes,
/// then signs both the canonical verdict and its exact review report commitment.
/// No private audio, prompt or report contents are put on chain. Signature-only verdicts are denied.
contract ComputeJobAudioManifestVerification420 is ComputeJobPolicyEnforcedVerification420 {
    bytes32 public constant AUDIO_PROFILE_ID = keccak256("420/CMP/PROFILE/AUDIO_MANIFEST_INTEGRITY/V1");
    bytes32 public constant AUDIO_WORKLOAD = keccak256("420/AI/WORKLOAD/AUDIO/V1");
    bytes32 public constant AUDIO_OUTPUT_SCHEMA = keccak256("420/CMP/SCHEMA/AUDIO_MANIFEST_SHA256/V1");
    bytes32 private constant RESULT_DOMAIN = keccak256("420/COMPUTE/STRICT_RESULT/V1");
    bytes32 private constant REVIEW_DOMAIN = keccak256("420/CMP/AUDIO_MANIFEST_INTEGRITY/REVIEW/V1");
    struct AudioEvaluation {
        bytes32 jobId;
        bytes32 resultCommitment;
        bytes32 outputManifestHash;
        bytes32 receiptHash;
        bytes32 reviewReportHash;
        bytes32 evidenceRef;
        bool approved;
        bool exists;
    }
    mapping(bytes32 => AudioEvaluation) private evaluations;
    event AudioEvaluationRecorded(bytes32 indexed jobId, bytes32 indexed decisionRef, bytes32 indexed evidenceRef, bool approved);

    constructor(address matches_, address authorization_, address policy_)
        ComputeJobPolicyEnforcedVerification420(matches_, authorization_, policy_) {}

    function submitVerdict(Verdict calldata, bytes calldata)
        public pure override returns (bytes32) { revert InvalidEvidence(); }

    function reviewDigest(Verdict calldata v, bytes32 receiptHash, bytes32 outputManifestHash, bytes32 reviewReportHash)
        public view returns (bytes32)
    {
        ComputeVerifierIndependencePolicy420.Appointment memory appointment = independencePolicy.appointment(v.jobId);
        if (!appointment.active || appointment.verifier != v.verifier || appointment.profileId != AUDIO_PROFILE_ID
            || receiptHash == bytes32(0) || outputManifestHash == bytes32(0) || reviewReportHash == bytes32(0))
            revert InvalidEvidence();
        return keccak256(abi.encode(REVIEW_DOMAIN, block.chainid, address(this), verdictDigest(v),
            receiptHash, outputManifestHash, reviewReportHash, appointment));
    }

    function submitAudioVerdict(Verdict calldata v, bytes calldata signature, bytes32 receiptHash,
        bytes32 outputManifestHash, bytes32 reviewReportHash, bytes calldata reviewSignature)
        external returns (bytes32 decisionRef)
    {
        if (address(jobs) == address(0) || v.profileId != AUDIO_PROFILE_ID) revert InvalidEvidence();
        ComputeJobRegistry420.Job memory j = jobs.job(v.jobId);
        if (j.workloadType != AUDIO_WORKLOAD || j.outputSchemaCommitment != AUDIO_OUTPUT_SCHEMA
            || j.assignmentRef != v.assignmentRef || j.resultCommitment != v.resultCommitment)
            revert InvalidEvidence();
        ComputeJobMatchedWorkerEvidence420 workerEvidence = ComputeJobMatchedWorkerEvidence420(address(jobs.workerEvidence()));
        ComputeJobMatchedWorkerEvidence420.Assignment memory a = workerEvidence.getAssignment(j.assignmentRef);
        bytes32 committed = keccak256(abi.encode(RESULT_DOMAIN, block.chainid, address(workerEvidence),
            v.jobId, j.requestId, j.manifestHash, a.matchId, a.acceptanceRef, j.assignmentRef,
            a.resourceId, a.attempt, a.worker, receiptHash, outputManifestHash));
        if (!a.exists || a.jobId != v.jobId || a.receiptHash != receiptHash
            || a.outputHash != outputManifestHash || a.resultCommitment != committed
            || committed != j.resultCommitment) revert InvalidEvidence();
        bytes32 evidenceRef = reviewDigest(v, receiptHash, outputManifestHash, reviewReportHash);
        if (!_validSignature(v.verifier, evidenceRef, reviewSignature)) revert InvalidSignature();
        decisionRef = super.submitVerdict(v, signature);
        if (evaluations[decisionRef].exists) revert InvalidEvidence();
        evaluations[decisionRef] = AudioEvaluation(v.jobId, committed, outputManifestHash,
            receiptHash, reviewReportHash, evidenceRef, v.approved, true);
        emit AudioEvaluationRecorded(v.jobId, decisionRef, evidenceRef, v.approved);
    }

    function audioEvaluation(bytes32 decisionRef) external view returns (AudioEvaluation memory e) {
        e = evaluations[decisionRef];
        if (!e.exists) revert InvalidEvidence();
    }
}
