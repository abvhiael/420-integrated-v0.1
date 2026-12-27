// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../shared/CreativeTypes420.sol";
import "../shared/CreativeErrors420.sol";
import "../shared/CreativeEvents420.sol";

interface IAuthorizationProfiles420 {
    function isAuthorized(CreatorId creatorId, address account) external view returns (bool);
    function isActive(CreatorId creatorId) external view returns (bool);
}

interface IAuthorizationWorkController420 {
    function registrantProfileOf(WorkId workId) external view returns (CreatorId);
    function statusOf(WorkId workId) external view returns (AssetStatus);
    function rightsRegistry() external view returns (address);
}

interface IAuthorizationRecordingController420 {
    function registrantProfileOf(RecordingId recordingId) external view returns (CreatorId);
    function recording(RecordingId recordingId) external view returns (Recording420 memory);
    function rightsRegistry() external view returns (address);
}

interface ILicensePermissionResolver420 {
    function hasPermissions(
        LicenseId licenseId,
        CreatorId licenseeProfileId,
        CreativeAssetType assetType,
        uint256 assetId,
        uint256 requiredMask
    ) external view returns (bool);
}

interface IAuthorizationRights420 {
    function currentShare(bytes32 assetKey, uint256 profileId) external view returns (uint16);
    function isFinalized(bytes32 assetKey) external view returns (bool);
}

contract AuthorizationRegistry420 is CreativeEvents420 {
    enum ConsentPurpose { REFERENCE_AUDIO, VOICE_PERSONA, AI_TRANSFORMATION, AI_TRAINING }
    struct ScopedConsent {
        CreatorId subject;
        CreatorId grantee;
        ConsentPurpose purpose;
        bytes32 scopeCommitment;
        bytes32 termsHash;
        uint64 effectiveAt;
        uint64 expiresAt;
        bool revoked;
        bytes32 subjectIdentityCommitment;
    }
    uint256 private _nextConsentId = 1;
    mapping(uint256 => ScopedConsent) private _consents;
    mapping(uint256 => bytes32) public consentSubjectIdentity;
    mapping(bytes32 => uint256) public consentSubjectProfile;
    event ConsentSubjectBound(uint256 indexed subject, bytes32 indexed identityCommitment);
    event ConsentSubjectUnbound(uint256 indexed subject, bytes32 indexed identityCommitment);
    event ScopedConsentGranted(uint256 indexed consentId, uint256 indexed subject, uint256 indexed grantee, ConsentPurpose purpose, bytes32 scopeCommitment);
    event ScopedConsentRevoked(uint256 indexed consentId);
    struct AuthorizationPolicy {
        PolicyPreset preset;
        uint256 permissionMask;
        uint256 trainingPermissionMask;
        uint32 version;
        uint64 effectiveAt;
        uint64 expiresAt;
        bytes32 termsHash;
        bool active;
    }

    IAuthorizationProfiles420 public immutable creatorProfiles;
    IAuthorizationWorkController420 public immutable works;
    IAuthorizationRecordingController420 public immutable recordings;
    address public immutable governanceTimelock;
    address public licenseRegistry;

    event AuthorizationPolicyRevoked(bytes32 indexed assetKey, uint32 indexed version);
    mapping(bytes32 => uint32) private _latestVersion;
    mapping(bytes32 => mapping(uint32 => AuthorizationPolicy)) private _policies;

    constructor(address governanceTimelock_, address creatorProfiles_, address workRegistry_, address recordingRegistry_) {
        if (governanceTimelock_ == address(0) || creatorProfiles_ == address(0) || workRegistry_ == address(0) || recordingRegistry_ == address(0)) {
            revert CreativeErrors420.ZeroAddress();
        }
        governanceTimelock = governanceTimelock_;
        creatorProfiles = IAuthorizationProfiles420(creatorProfiles_);
        works = IAuthorizationWorkController420(workRegistry_);
        recordings = IAuthorizationRecordingController420(recordingRegistry_);
    }

    function setLicenseRegistry(address licenseRegistry_) external {
        if (msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        if (licenseRegistry_ == address(0)) revert CreativeErrors420.ZeroAddress();
        licenseRegistry = licenseRegistry_;
    }

    function setPolicy(
        CreativeAssetType assetType,
        uint256 assetId,
        PolicyPreset preset,
        uint256 permissionMask,
        uint256 trainingPermissionMask,
        uint64 effectiveAt,
        uint64 expiresAt,
        bytes32 termsHash
    ) external returns (uint32 policyVersion) {
        CreatorId controller = _controller(assetType, assetId);
        if (!creatorProfiles.isAuthorized(controller, msg.sender) || !_controllerHasRights(assetType, assetId, controller)) revert CreativeErrors420.Unauthorized();
        uint64 start = effectiveAt == 0 ? uint64(block.timestamp) : effectiveAt;
        if (termsHash == bytes32(0) || (expiresAt != 0 && (expiresAt <= start || expiresAt <= block.timestamp))) {
            revert CreativeErrors420.InvalidId();
        }
        if ((permissionMask & ~CreativePermissions420.KNOWN_PERMISSIONS) != 0) revert CreativeErrors420.InvalidPermissionMask();
        if (preset == PolicyPreset.CLOSED && (permissionMask != 0 || trainingPermissionMask != 0)) revert CreativeErrors420.InvalidPermissionMask();
        policyVersion = ++_latestVersion[CreativeAssetKeys420.key(assetType, assetId)];
        bytes32 assetKey = CreativeAssetKeys420.key(assetType, assetId);
        _policies[assetKey][policyVersion] = AuthorizationPolicy({
            preset: preset,
            permissionMask: permissionMask,
            trainingPermissionMask: trainingPermissionMask,
            version: policyVersion,
            effectiveAt: effectiveAt == 0 ? uint64(block.timestamp) : effectiveAt,
            expiresAt: expiresAt,
            termsHash: termsHash,
            active: true
        });
        emit AuthorizationPolicySet(assetKey, policyVersion, permissionMask, trainingPermissionMask);
    }

    function canCreateDerivative(
        CreatorId actorProfileId,
        WorkId workId,
        RecordingId sourceRecordingId,
        RecordingClass derivativeClass,
        LicenseId licenseId
    ) external view returns (bool) {
        if (!creatorProfiles.isActive(actorProfileId) || works.statusOf(workId) != AssetStatus.ACTIVE) return false;
        (uint256 workMask, uint256 sourceMask) = _requiredPermissions(derivativeClass);
        if (!_policyAllows(CreativeAssetType.WORK, WorkId.unwrap(workId), workMask)) return false;
        if (sourceMask == 0) return RecordingId.unwrap(sourceRecordingId) == 0 && LicenseId.unwrap(licenseId) == 0;

        uint256 sourceId = RecordingId.unwrap(sourceRecordingId);
        if (sourceId == 0) return false;
        Recording420 memory source = recordings.recording(sourceRecordingId);
        if (source.status != AssetStatus.ACTIVE || !creatorProfiles.isActive(source.registrantProfileId)) return false;
        if (WorkId.unwrap(source.workId) != WorkId.unwrap(workId)) {
            if (derivativeClass != RecordingClass.SAMPLE_DERIVATIVE && derivativeClass != RecordingClass.AI_DERIVATIVE) return false;
            if (works.statusOf(source.workId) != AssetStatus.ACTIVE ||
                !_policyAllows(CreativeAssetType.WORK, WorkId.unwrap(source.workId), workMask)) return false;
        }
        if (LicenseId.unwrap(licenseId) == 0) return _policyAllows(CreativeAssetType.RECORDING, sourceId, sourceMask);
        if (licenseRegistry == address(0)) return false;
        return ILicensePermissionResolver420(licenseRegistry).hasPermissions(
            licenseId,
            actorProfileId,
            CreativeAssetType.RECORDING,
            sourceId,
            sourceMask
        );
    }

    function revokePolicy(CreativeAssetType assetType, uint256 assetId) external {
        if (!creatorProfiles.isAuthorized(_controller(assetType, assetId), msg.sender)) revert CreativeErrors420.Unauthorized();
        bytes32 key = CreativeAssetKeys420.key(assetType, assetId);
        AuthorizationPolicy storage p = _policies[key][_latestVersion[key]];
        if (!p.active) revert CreativeErrors420.InvalidState();
        p.active = false;
        emit AuthorizationPolicyRevoked(key, p.version);
    }

    function canDistributeLicensed(CreatorId actor, RecordingId recordingId, LicenseId licenseId) external view returns (bool) {
        if (!creatorProfiles.isActive(actor) || LicenseId.unwrap(licenseId) == 0 || licenseRegistry == address(0)) return false;
        return ILicensePermissionResolver420(licenseRegistry).hasPermissions(licenseId, actor, CreativeAssetType.RECORDING,
            RecordingId.unwrap(recordingId), CreativePermissions420.DISTRIBUTE | CreativePermissions420.COMMERCIALIZE);
    }

    // Training and transformation are independent authority namespaces.
    // Informational Creative declaration only; AIModelRegistry remains the independent
    // authority for training grants, model versions and actual training authorization.
    function hasCreativeTrainingDeclaration(CreativeAssetType assetType, uint256 assetId, uint256 requiredTrainingMask) external view returns (bool) {
        CreatorId controller = _controller(assetType, assetId);
        if (requiredTrainingMask == 0 || !creatorProfiles.isActive(controller) || !_controllerHasRights(assetType, assetId, controller)) return false;
        bytes32 key = CreativeAssetKeys420.key(assetType, assetId);
        AuthorizationPolicy storage p = _policies[key][_latestVersion[key]];
        return p.active && p.version != 0 && p.preset != PolicyPreset.CLOSED && p.preset != PolicyPreset.APPROVAL_REQUIRED &&
            block.timestamp >= p.effectiveAt && (p.expiresAt == 0 || block.timestamp < p.expiresAt) &&
            (p.trainingPermissionMask & requiredTrainingMask) == requiredTrainingMask;
    }

    /// @notice Bind a verified subject to a Creator profile under the existing governed authority.
    /// @dev The commitment refers to independently verified canonical identity/consent evidence;
    /// self-created Creator profile metadata alone cannot establish performer/persona identity.
    function bindConsentSubject(CreatorId subject, bytes32 identityCommitment) external {
        if (msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        uint256 id = CreatorId.unwrap(subject);
        if (!creatorProfiles.isActive(subject) || identityCommitment == bytes32(0)) revert CreativeErrors420.InvalidId();
        if (consentSubjectIdentity[id] != bytes32(0) || consentSubjectProfile[identityCommitment] != 0) revert CreativeErrors420.AlreadyExists();
        consentSubjectIdentity[id] = identityCommitment;
        consentSubjectProfile[identityCommitment] = id;
        emit ConsentSubjectBound(id, identityCommitment);
    }

    function unbindConsentSubject(CreatorId subject) external {
        if (msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        uint256 id = CreatorId.unwrap(subject);
        bytes32 commitment = consentSubjectIdentity[id];
        if (commitment == bytes32(0)) revert CreativeErrors420.NotFound();
        // Keep the historical commitment reserved. A revoked identity binding cannot resurrect prior consent.
        delete consentSubjectIdentity[id];
        emit ConsentSubjectUnbound(id, commitment);
    }

    /// @notice A subject grants a single exact scope, to an exact creator, for one purpose.
    /// @dev Scope commitments must include the canonical request/resource/provider identity;
    /// public data is a commitment only, never audio, private identity data or credentials.
    function grantScopedConsent(CreatorId subject, CreatorId grantee, ConsentPurpose purpose, bytes32 scopeCommitment,
        bytes32 termsHash, uint64 effectiveAt, uint64 expiresAt) external returns (uint256 consentId) {
        if (!creatorProfiles.isAuthorized(subject, msg.sender)) revert CreativeErrors420.Unauthorized();
        if (purpose == ConsentPurpose.AI_TRAINING) revert CreativeErrors420.InvalidPermissionMask();
        bytes32 identity = consentSubjectIdentity[CreatorId.unwrap(subject)];
        if (purpose == ConsentPurpose.VOICE_PERSONA && identity == bytes32(0)) revert CreativeErrors420.MissingAuthorization();
        uint64 start = effectiveAt == 0 ? uint64(block.timestamp) : effectiveAt;
        if (!creatorProfiles.isActive(grantee) || scopeCommitment == bytes32(0) || termsHash == bytes32(0) ||
            expiresAt <= start || expiresAt <= block.timestamp) revert CreativeErrors420.InvalidId();
        consentId = _nextConsentId++;
        _consents[consentId] = ScopedConsent(subject, grantee, purpose, scopeCommitment, termsHash, start, expiresAt, false, identity);
        emit ScopedConsentGranted(consentId, CreatorId.unwrap(subject), CreatorId.unwrap(grantee), purpose, scopeCommitment);
    }

    function revokeScopedConsent(uint256 consentId) external {
        ScopedConsent storage c = _consents[consentId];
        if (CreatorId.unwrap(c.subject) == 0 || c.revoked) revert CreativeErrors420.InvalidState();
        if (!creatorProfiles.isAuthorized(c.subject, msg.sender) && msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        c.revoked = true;
        emit ScopedConsentRevoked(consentId);
    }

    function scopedConsent(uint256 consentId) external view returns (ScopedConsent memory) {
        return _consents[consentId];
    }

    function hasScopedConsent(uint256 consentId, CreatorId subject, CreatorId grantee, ConsentPurpose purpose,
        bytes32 scopeCommitment) external view returns (bool) {
        ScopedConsent storage c = _consents[consentId];
        return purpose != ConsentPurpose.AI_TRAINING && consentId != 0 && CreatorId.unwrap(c.subject) != 0 && !c.revoked &&
            (purpose != ConsentPurpose.VOICE_PERSONA || (c.subjectIdentityCommitment != bytes32(0) && c.subjectIdentityCommitment == consentSubjectIdentity[CreatorId.unwrap(subject)])) &&
            CreatorId.unwrap(c.subject) == CreatorId.unwrap(subject) && CreatorId.unwrap(c.grantee) == CreatorId.unwrap(grantee) &&
            c.purpose == purpose && c.scopeCommitment == scopeCommitment &&
            block.timestamp >= c.effectiveAt && block.timestamp < c.expiresAt &&
            creatorProfiles.isActive(subject) && creatorProfiles.isActive(grantee);
    }

    function _controllerHasRights(CreativeAssetType assetType, uint256 assetId, CreatorId controller) internal view returns (bool) {
        address rights = assetType == CreativeAssetType.WORK ? works.rightsRegistry() : recordings.rightsRegistry();
        if (rights == address(0)) return false;
        bytes32 key = CreativeAssetKeys420.key(assetType, assetId);
        // Initial policy configuration on a provisional asset is allowed; active assets have finalized rights.
        return !IAuthorizationRights420(rights).isFinalized(key) ||
            IAuthorizationRights420(rights).currentShare(key, CreatorId.unwrap(controller)) != 0;
    }

    function currentPolicy(CreativeAssetType assetType, uint256 assetId) external view returns (AuthorizationPolicy memory) {
        bytes32 key = CreativeAssetKeys420.key(assetType, assetId);
        return _policies[key][_latestVersion[key]];
    }

    function policyAt(CreativeAssetType assetType, uint256 assetId, uint32 version)
        external
        view
        returns (AuthorizationPolicy memory)
    {
        return _policies[CreativeAssetKeys420.key(assetType, assetId)][version];
    }

    function _policyAllows(CreativeAssetType assetType, uint256 assetId, uint256 requiredMask) internal view returns (bool) {
        bytes32 key = CreativeAssetKeys420.key(assetType, assetId);
        AuthorizationPolicy storage policy = _policies[key][_latestVersion[key]];
        if (!_controllerHasRights(assetType, assetId, _controller(assetType, assetId))) return false;
        if (!policy.active || policy.version == 0 || policy.preset == PolicyPreset.CLOSED ||
            policy.preset == PolicyPreset.APPROVAL_REQUIRED || !creatorProfiles.isActive(_controller(assetType, assetId))) return false;
        if (block.timestamp < policy.effectiveAt) return false;
        if (policy.expiresAt != 0 && block.timestamp >= policy.expiresAt) return false;
        return (policy.permissionMask & requiredMask) == requiredMask;
    }

    function _requiredPermissions(RecordingClass derivativeClass) internal pure returns (uint256 workMask, uint256 sourceMask) {
        if (derivativeClass == RecordingClass.COVER) {
            return (CreativePermissions420.CREATE_COVER | CreativePermissions420.COMMERCIALIZE, 0);
        }
        if (derivativeClass == RecordingClass.REMIX) {
            return (
                CreativePermissions420.CREATE_REMIX | CreativePermissions420.COMMERCIALIZE,
                CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_MASTER | CreativePermissions420.COMMERCIALIZE
            );
        }
        if (derivativeClass == RecordingClass.STEM_REMIX) {
            return (
                CreativePermissions420.CREATE_REMIX | CreativePermissions420.COMMERCIALIZE,
                CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_STEMS | CreativePermissions420.COMMERCIALIZE
            );
        }
        if (derivativeClass == RecordingClass.SAMPLE_DERIVATIVE) {
            return (
                CreativePermissions420.COMMERCIALIZE,
                CreativePermissions420.USE_SAMPLE | CreativePermissions420.COMMERCIALIZE
            );
        }
        if (derivativeClass == RecordingClass.AI_DERIVATIVE) {
            return (
                CreativePermissions420.COMMERCIALIZE,
                CreativePermissions420.AI_TRANSFORM | CreativePermissions420.USE_MASTER | CreativePermissions420.COMMERCIALIZE
            );
        }
        if (derivativeClass == RecordingClass.REMASTER || derivativeClass == RecordingClass.RADIO_EDIT ||
            derivativeClass == RecordingClass.CLEAN_EDIT || derivativeClass == RecordingClass.SPATIAL ||
            derivativeClass == RecordingClass.RESTORATION) {
            return (CreativePermissions420.CREATE_ARRANGEMENT | CreativePermissions420.COMMERCIALIZE,
                CreativePermissions420.CREATE_ARRANGEMENT | CreativePermissions420.USE_MASTER | CreativePermissions420.COMMERCIALIZE);
        }
        revert CreativeErrors420.InvalidState();
    }

    function _controller(CreativeAssetType assetType, uint256 assetId) internal view returns (CreatorId) {
        if (assetType == CreativeAssetType.WORK) return works.registrantProfileOf(WorkId.wrap(assetId));
        if (assetType == CreativeAssetType.RECORDING) return recordings.registrantProfileOf(RecordingId.wrap(assetId));
        revert CreativeErrors420.InvalidId();
    }
}
