// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../system/GenesisResidentAccess420.sol";
import "../interfaces/genesis/Types420.sol";
import "../interfaces/genesis/ISystemSafety420.sol";
import "./PayIds420.sol";

contract MerchantRegistry420 is GenesisResidentAccess420 {
    enum Status { UNVERIFIED, REGISTERED, CREDENTIALED, REGULATED }

    struct Merchant {
        address controller;
        bytes32 profileId;
        bytes32 metadataHash;
        Status status;
        bool active;
        uint32 payoutVersion;
    }

    struct PayoutProfile {
        address primary;
        uint64 activatesAt;
        bytes32 planHash;
        bool active;
    }

    mapping(bytes32 => Merchant) public merchants;
    mapping(bytes32 => mapping(uint32 => PayoutProfile)) public payoutProfiles;

    enum Role { NONE, REPORTER, LOCATION_MANAGER, CASHIER }

    struct Grant {
        Role role;
        uint64 locationGeneration;
        uint64 merchantGeneration;
    }

    mapping(bytes32 => mapping(bytes32 => bool)) public activeLocations;
    mapping(bytes32 => mapping(bytes32 => uint64)) private locationGenerations;
    mapping(bytes32 => uint64) private merchantGenerations;
    mapping(bytes32 => mapping(bytes32 => mapping(address => Grant))) private grants;
    // A controller transfer requires both the current and incoming controller.
    // The existing generation invalidates every previously issued role grant.
    mapping(bytes32 => address) public pendingController;

    event ControllerTransferProposed(bytes32 indexed merchantId, address indexed controller, address indexed successor, uint64 generation);
    event ControllerTransferred(bytes32 indexed merchantId, address indexed previous, address indexed current, uint64 generation);
    event MerchantLocationSet(bytes32 indexed merchantId, bytes32 indexed locationId, bool active);
    event MerchantRoleSet(bytes32 indexed merchantId, bytes32 indexed locationId, address indexed account, Role role);
    event MerchantSet(bytes32 indexed merchantId, address indexed controller, Status status, bool active);
    event PayoutProfileScheduled(
        bytes32 indexed merchantId,
        uint32 indexed version,
        address primary,
        uint64 activatesAt,
        bytes32 planHash
    );

    constructor(address timelock_, address registry_, bytes32 genesisConfigHash_)
        GenesisResidentAccess420(timelock_, registry_, genesisConfigHash_)
    {}

    function componentId() public pure override returns (bytes32) { return PayIds420.MERCHANT_REGISTRY; }

    function register(bytes32 merchantId, bytes32 profileId, bytes32 metadataHash, address payout) external {
        _register(merchantId, profileId, metadataHash, payout);
    }

    function registerForController(bytes32 merchantId, address controller, address payout) external {
        require(msg.sender == controller, "registration controller");
        _register(merchantId, bytes32(0), bytes32(0), payout);
    }

    function _register(bytes32 merchantId, bytes32 profileId, bytes32 metadataHash, address payout) private {
        _requireOperational(
            PayIds420.ACTION_CREATE_INVOICE,
            ISystemSafety420.ActionClass.NORMAL_ONLY,
            Types420.Direction.INBOUND
        );
        require(merchantId != bytes32(0) && merchants[merchantId].controller == address(0), "invalid/exists");
        require(payout != address(0), "payout");
        merchants[merchantId] = Merchant(msg.sender, profileId, metadataHash, Status.REGISTERED, true, 1);
        payoutProfiles[merchantId][1] = PayoutProfile(payout, uint64(block.timestamp), bytes32(0), true);
        emit MerchantSet(merchantId, msg.sender, Status.REGISTERED, true);
        emit PayoutProfileScheduled(merchantId, 1, payout, uint64(block.timestamp), bytes32(0));
    }

    function setStatus(bytes32 merchantId, Status status, bool active) external {
        _requireGenesisGovernance(PayIds420.ACTION_CONFIGURE);
        require(merchants[merchantId].controller != address(0), "unknown");
        if (merchants[merchantId].active && !active) {
            ++merchantGenerations[merchantId];
            delete pendingController[merchantId];
        }
        merchants[merchantId].status = status;
        merchants[merchantId].active = active;
        emit MerchantSet(merchantId, merchants[merchantId].controller, status, active);
    }

    function controllerGeneration(bytes32 merchantId) external view returns (uint64) {
        return merchantGenerations[merchantId];
    }

    function proposeController(bytes32 merchantId, address successor, uint64 expectedGeneration) external {
        _requireController(merchantId);
        require(merchantGenerations[merchantId] == expectedGeneration, "controller generation");
        require(successor != msg.sender, "same controller");
        pendingController[merchantId] = successor; // zero explicitly cancels
        emit ControllerTransferProposed(merchantId, msg.sender, successor, expectedGeneration);
    }

    function acceptController(bytes32 merchantId, address previous, uint64 expectedGeneration) external {
        _requireOperational(PayIds420.ACTION_CONFIGURE, ISystemSafety420.ActionClass.NORMAL_ONLY, Types420.Direction.INBOUND);
        Merchant storage m = merchants[merchantId];
        require(m.active && m.controller == previous && previous != msg.sender, "active controller");
        require(pendingController[merchantId] == msg.sender && merchantGenerations[merchantId] == expectedGeneration, "pending controller");
        delete pendingController[merchantId];
        m.controller = msg.sender;
        uint64 generation = ++merchantGenerations[merchantId];
        // Preserve governance status, profile reference and the payout schedule.
        // Identity verification must independently match the new controller.
        emit MerchantSet(merchantId, msg.sender, m.status, m.active);
        emit ControllerTransferred(merchantId, previous, msg.sender, generation);
    }

    function schedulePayout(bytes32 merchantId, address primary, bytes32 planHash, uint64 activatesAt) external {
        _schedulePayout(merchantId, primary, planHash, activatesAt);
    }

    function schedulePayoutChecked(bytes32 merchantId, address primary, bytes32 planHash, uint64 activatesAt, uint32 expectedVersion, uint64 expectedGeneration) external {
        require(merchants[merchantId].payoutVersion == expectedVersion && merchantGenerations[merchantId] == expectedGeneration, "stale payout authority");
        _schedulePayout(merchantId, primary, planHash, activatesAt);
    }

    function _schedulePayout(bytes32 merchantId, address primary, bytes32 planHash, uint64 activatesAt) private {
        _requireOperational(
            PayIds420.ACTION_CONFIGURE,
            ISystemSafety420.ActionClass.NORMAL_ONLY,
            Types420.Direction.OUTBOUND
        );
        Merchant storage m = merchants[merchantId];
        require(m.active && m.controller == msg.sender, "controller");
        require(primary != address(0), "payout");
        uint64 minActivation = uint64(block.timestamp);
        if (m.status == Status.CREDENTIALED || m.status == Status.REGULATED) {
            minActivation = uint64(block.timestamp + 1 days);
        }
        require(activatesAt >= minActivation, "activation delay");
        uint32 next = m.payoutVersion + 1;
        payoutProfiles[merchantId][next] = PayoutProfile(primary, activatesAt, planHash, true);
        m.payoutVersion = next;
        emit PayoutProfileScheduled(merchantId, next, primary, activatesAt, planHash);
    }

    function setLocation(bytes32 merchantId, bytes32 locationId, bool active) external {
        _requireController(merchantId);
        require(locationId != bytes32(0), "location");
        if (activeLocations[merchantId][locationId] != active) ++locationGenerations[merchantId][locationId];
        activeLocations[merchantId][locationId] = active;
        emit MerchantLocationSet(merchantId, locationId, active);
    }

    function setRole(bytes32 merchantId, bytes32 locationId, address account, Role role) external {
        _requireController(merchantId);
        require(account != address(0), "account");
        if (role == Role.REPORTER) require(locationId == bytes32(0), "reporter scope");
        if (role == Role.LOCATION_MANAGER || role == Role.CASHIER) {
            require(activeLocations[merchantId][locationId], "location inactive");
        }
        grants[merchantId][locationId][account] = Grant(
            role, locationGenerations[merchantId][locationId], merchantGenerations[merchantId]
        );
        emit MerchantRoleSet(merchantId, locationId, account, role);
    }

    function effectiveRole(bytes32 merchantId, bytes32 locationId, address account) external view returns (Role) {
        if (!merchants[merchantId].active ||
            (locationId != bytes32(0) && !activeLocations[merchantId][locationId])) return Role.NONE;
        Grant memory grant = grants[merchantId][locationId][account];
        if (grant.locationGeneration != locationGenerations[merchantId][locationId] ||
            grant.merchantGeneration != merchantGenerations[merchantId]) return Role.NONE;
        return grant.role;
    }

    function _requireController(bytes32 merchantId) private view {
        _requireOperational(
            PayIds420.ACTION_CONFIGURE, ISystemSafety420.ActionClass.NORMAL_ONLY, Types420.Direction.INBOUND
        );
        Merchant storage merchant = merchants[merchantId];
        require(merchant.active && merchant.controller == msg.sender, "active controller");
    }

    function currentPayout(bytes32 merchantId) external view returns (address primary, uint32 version, bytes32 planHash) {
        Merchant memory m = merchants[merchantId];
        require(m.controller != address(0), "unknown");
        for (uint32 v = m.payoutVersion; v >= 1; v--) {
            PayoutProfile memory p = payoutProfiles[merchantId][v];
            if (p.active && p.activatesAt <= block.timestamp) return (p.primary, v, p.planHash);
            if (v == 1) break;
        }
        revert("no active payout");
    }
}
