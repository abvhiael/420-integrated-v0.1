// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../shared/CreativeTypes420.sol";
import "../shared/CreativeErrors420.sol";
import "../shared/CreativeEvents420.sol";

interface ILicenseProfiles420 {
    function isAuthorized(CreatorId creatorId, address account) external view returns (bool);
    function isActive(CreatorId creatorId) external view returns (bool);
}

interface ILicenseRecordingController420 {
    function registrantProfileOf(RecordingId recordingId) external view returns (CreatorId);
    function statusOf(RecordingId recordingId) external view returns (AssetStatus);
    function rightsRegistry() external view returns (address);
}

interface ILicenseRoyaltyRouter420 {
    function route(RecordingId recordingId, RevenueType revenueType, bytes32 settlementId) external payable;
}

interface ILicenseRights420 {
    function currentShare(bytes32 assetKey, uint256 profileId) external view returns (uint16);
}

contract LicenseRegistry420 is CreativeEvents420 {
    event LicenseOfferWithdrawn(uint256 indexed offerId);
    event LicensePurchaseRecorded(bytes32 indexed purchaseId, uint256 indexed licenseId, uint256 indexed offerId, address payer, uint256 amount);
    mapping(bytes32 => LicenseId) public purchasedLicense;
    event LicenseTerminated(uint256 indexed licenseId, bytes32 indexed reasonHash);
    struct LicenseOffer {
        RecordingId recordingId;
        CreatorId licensorProfileId;
        uint256 permissionMask;
        uint256 price;
        uint64 effectiveFrom;
        uint64 expiresAt;
        uint32 maxIssuances;
        uint32 issuedCount;
        bytes32 termsHash;
        bool active;
    }

    struct IssuedLicense {
        LicenseId licenseId;
        uint256 offerId;
        RecordingId recordingId;
        CreatorId licensorProfileId;
        CreatorId licenseeProfileId;
        uint256 permissionMask;
        uint64 effectiveFrom;
        uint64 expiresAt;
        bytes32 termsHash;
        LicenseStatus status;
    }

    ILicenseProfiles420 public immutable creatorProfiles;
    ILicenseRecordingController420 public immutable recordings;
    address public immutable governanceTimelock;
    address public royaltyRouter;

    uint256 private _nextOfferId = 1;
    uint256 private _nextLicenseId = 1;
    mapping(uint256 => LicenseOffer) private _offers;
    mapping(uint256 => IssuedLicense) private _licenses;

    constructor(address governanceTimelock_, address creatorProfiles_, address recordingRegistry_) {
        if (governanceTimelock_ == address(0) || creatorProfiles_ == address(0) || recordingRegistry_ == address(0)) {
            revert CreativeErrors420.ZeroAddress();
        }
        governanceTimelock = governanceTimelock_;
        creatorProfiles = ILicenseProfiles420(creatorProfiles_);
        recordings = ILicenseRecordingController420(recordingRegistry_);
    }

    function setRoyaltyRouter(address royaltyRouter_) external {
        if (msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        if (royaltyRouter_ == address(0)) revert CreativeErrors420.ZeroAddress();
        if (royaltyRouter_.code.length == 0) revert CreativeErrors420.InvalidSource();
        if (royaltyRouter != address(0) && royaltyRouter != royaltyRouter_) revert CreativeErrors420.InvalidTransition();
        royaltyRouter = royaltyRouter_;
    }

    function createRecordingOffer(
        RecordingId recordingId,
        uint256 permissionMask,
        uint256 price,
        uint64 effectiveFrom,
        uint64 expiresAt,
        uint32 maxIssuances,
        bytes32 termsHash
    ) external returns (uint256 offerId) {
        CreatorId licensor = recordings.registrantProfileOf(recordingId);
        if (!creatorProfiles.isAuthorized(licensor, msg.sender)) revert CreativeErrors420.Unauthorized();
        if (permissionMask == 0 || (permissionMask & ~CreativePermissions420.KNOWN_PERMISSIONS) != 0) revert CreativeErrors420.InvalidPermissionMask();
        // Decision #10 defines paid remix licensing, not an arbitrary price schedule for other purposes.
        if (price != 0 && (permissionMask & CreativePermissions420.CREATE_REMIX) == 0)
            revert CreativeErrors420.InvalidSchedule();
        uint64 start = effectiveFrom == 0 ? uint64(block.timestamp) : effectiveFrom;
        if (termsHash == bytes32(0) || (expiresAt != 0 && (expiresAt <= start || expiresAt <= block.timestamp))) revert CreativeErrors420.InvalidId();
        if (!_mayIssue(recordingId, licensor)) revert CreativeErrors420.Unauthorized();
        offerId = _nextOfferId++;
        _offers[offerId] = LicenseOffer({
            recordingId: recordingId,
            licensorProfileId: licensor,
            permissionMask: permissionMask,
            price: price,
            effectiveFrom: effectiveFrom == 0 ? uint64(block.timestamp) : effectiveFrom,
            expiresAt: expiresAt,
            maxIssuances: maxIssuances,
            issuedCount: 0,
            termsHash: termsHash,
            active: true
        });
        emit LicenseOfferCreated(offerId, uint8(CreativeAssetType.RECORDING), RecordingId.unwrap(recordingId), CreatorId.unwrap(licensor), price);
    }

    // The legacy entry point remains a distinct explicitly signed purchase per transaction.
    function acceptOffer(uint256 offerId, CreatorId licenseeProfileId) external payable returns (LicenseId licenseId) {
        return _acceptOffer(offerId, licenseeProfileId);
    }

    // Retry-safe application purchase: scope the user-supplied nonce to the canonical licensee.
    // A conflicting offer or a duplicate receipt always reverts, retaining the payer's funds.
    function acceptOfferWithReceipt(uint256 offerId, CreatorId licenseeProfileId, bytes32 nonce)
        external payable returns (LicenseId licenseId)
    {
        if (nonce == bytes32(0)) revert CreativeErrors420.InvalidId();
        bytes32 purchaseId = keccak256(abi.encode("420/LICENSE_PURCHASE", block.chainid, address(this), licenseeProfileId, nonce));
        if (LicenseId.unwrap(purchasedLicense[purchaseId]) != 0)
            revert CreativeErrors420.RevenueAlreadyProcessed(purchaseId);
        licenseId = _acceptOffer(offerId, licenseeProfileId);
        purchasedLicense[purchaseId] = licenseId;
        emit LicensePurchaseRecorded(purchaseId, LicenseId.unwrap(licenseId), offerId, msg.sender, msg.value);
    }

    function _acceptOffer(uint256 offerId, CreatorId licenseeProfileId) internal returns (LicenseId licenseId) {
        LicenseOffer storage offer = _offers[offerId];
        if (!offer.active || RecordingId.unwrap(offer.recordingId) == 0) revert CreativeErrors420.NotFound();
        if (!creatorProfiles.isAuthorized(licenseeProfileId, msg.sender) || !_mayIssue(offer.recordingId, offer.licensorProfileId)) revert CreativeErrors420.Unauthorized();
        if (block.timestamp < offer.effectiveFrom || (offer.expiresAt != 0 && block.timestamp >= offer.expiresAt)) {
            revert CreativeErrors420.LicenseExpired();
        }
        if (offer.maxIssuances != 0 && offer.issuedCount >= offer.maxIssuances) revert CreativeErrors420.LicenseExhausted();
        if (msg.value != offer.price) revert CreativeErrors420.InvalidPayment(offer.price, msg.value);

        uint256 id = _nextLicenseId++;
        licenseId = LicenseId.wrap(id);
        _licenses[id] = IssuedLicense({
            licenseId: licenseId,
            offerId: offerId,
            recordingId: offer.recordingId,
            licensorProfileId: offer.licensorProfileId,
            licenseeProfileId: licenseeProfileId,
            permissionMask: offer.permissionMask,
            effectiveFrom: uint64(block.timestamp),
            expiresAt: offer.expiresAt,
            termsHash: offer.termsHash,
            status: LicenseStatus.ACTIVE
        });
        offer.issuedCount += 1;
        emit LicenseIssued(id, offerId, CreatorId.unwrap(licenseeProfileId));

        if (msg.value != 0) {
            if (royaltyRouter == address(0)) revert CreativeErrors420.AccountingNotConfigured();
            bytes32 settlementId = keccak256(abi.encode("420/LICENSE", block.chainid, address(this), id, offerId));
            ILicenseRoyaltyRouter420(royaltyRouter).route{value: msg.value}(
                offer.recordingId,
                RevenueType.REMIX_LICENSE,
                settlementId
            );
        }
    }

    function hasPermissions(
        LicenseId licenseId,
        CreatorId licenseeProfileId,
        CreativeAssetType assetType,
        uint256 assetId,
        uint256 requiredMask
    ) external view returns (bool) {
        if (assetType != CreativeAssetType.RECORDING || LicenseId.unwrap(licenseId) == 0 || requiredMask == 0 ||
            (requiredMask & ~CreativePermissions420.KNOWN_PERMISSIONS) != 0 || !creatorProfiles.isActive(licenseeProfileId)) return false;
        IssuedLicense storage license_ = _licenses[LicenseId.unwrap(licenseId)];
        if (LicenseId.unwrap(license_.licenseId) == 0 || license_.status != LicenseStatus.ACTIVE) return false;
        if (recordings.statusOf(license_.recordingId) != AssetStatus.ACTIVE || !creatorProfiles.isActive(license_.licensorProfileId)) return false;
        if (CreatorId.unwrap(license_.licenseeProfileId) != CreatorId.unwrap(licenseeProfileId)) return false;
        if (RecordingId.unwrap(license_.recordingId) != assetId) return false;
        if (block.timestamp < license_.effectiveFrom) return false;
        if (license_.expiresAt != 0 && block.timestamp >= license_.expiresAt) return false;
        return (license_.permissionMask & requiredMask) == requiredMask;
    }

    function withdrawOffer(uint256 offerId) external {
        LicenseOffer storage o = _offers[offerId];
        if (!o.active) revert CreativeErrors420.NotFound();
        if (!creatorProfiles.isAuthorized(o.licensorProfileId, msg.sender)) revert CreativeErrors420.Unauthorized();
        o.active = false;
        emit LicenseOfferWithdrawn(offerId);
    }

    // Existing grants survive offer withdrawal; only the licensee or governed rights-dispute authority can terminate an issued grant.
    function terminateLicense(LicenseId licenseId, bytes32 reasonHash) external {
        IssuedLicense storage l = _licenses[LicenseId.unwrap(licenseId)];
        if (LicenseId.unwrap(l.licenseId) == 0 || l.status != LicenseStatus.ACTIVE) revert CreativeErrors420.InvalidState();
        if (msg.sender != governanceTimelock && !creatorProfiles.isAuthorized(l.licenseeProfileId, msg.sender)) revert CreativeErrors420.Unauthorized();
        if (reasonHash == bytes32(0)) revert CreativeErrors420.InvalidId();
        l.status = LicenseStatus.TERMINATED;
        emit LicenseTerminated(LicenseId.unwrap(licenseId), reasonHash);
    }

    function _mayIssue(RecordingId recordingId, CreatorId licensor) internal view returns (bool) {
        address rights = recordings.rightsRegistry();
        return rights != address(0) && creatorProfiles.isActive(licensor) &&
            recordings.statusOf(recordingId) == AssetStatus.ACTIVE &&
            ILicenseRights420(rights).currentShare(CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(recordingId)),
                CreatorId.unwrap(licensor)) != 0;
    }

    function offer(uint256 offerId) external view returns (LicenseOffer memory) {
        return _offers[offerId];
    }

    function license(LicenseId licenseId) external view returns (IssuedLicense memory) {
        IssuedLicense storage license_ = _licenses[LicenseId.unwrap(licenseId)];
        if (LicenseId.unwrap(license_.licenseId) == 0) revert CreativeErrors420.NotFound();
        return license_;
    }
}
