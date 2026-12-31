// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

// LOCAL QUALIFICATION FIXTURE ONLY. The deployed authorities below are
// the unmodified canonical production-source contracts.
import "./apps/ProtocolRegistry.sol";
import "./interfaces/genesis/Types420.sol";
import "./system/CapabilityRegistry420.sol";
import "./rights/RightsIds420.sol";
import "./rights/RightsAuthorization420.sol";
import "./rights/RightsPolicyRegistry420.sol";
import "./rights/RightsAssetRegistry420.sol";
import "./rights/RightsClaimRegistry420.sol";
import "./rights/RightsLicenseRegistry420.sol";
import "./rights/RightsRouter420.sol";

contract RR06RightsFixture {
    bytes32 public constant SERVICE = keccak256("420/service/rights/v1");
    bytes32 public constant MANIFEST = keccak256("RR-R06/LOCAL/MANIFEST");
    bytes32 public constant INTERFACE = keccak256("RR-R06/LOCAL/INTERFACE");
    address public immutable operator;
    ProtocolRegistry public registry;
    CapabilityRegistry420 public caps;
    RightsAuthorization420 public authorization;
    RightsPolicyRegistry420 public policy;
    RightsAssetRegistry420 public assets;
    RightsClaimRegistry420 public claims;
    RightsLicenseRegistry420 public licenses;
    RightsRouter420 public router;
    bytes32 public dependencyRoot;
    uint32 public version = 1;

    constructor() {
        operator = msg.sender;
        caps = new CapabilityRegistry420();
        registry = new ProtocolRegistry(address(this));
        authorization = new RightsAuthorization420(address(caps));
        policy = new RightsPolicyRegistry420(address(this));
        assets = new RightsAssetRegistry420(address(authorization));
        claims = new RightsClaimRegistry420(address(authorization), address(assets), address(policy));
        licenses = new RightsLicenseRegistry420(address(authorization), address(claims));
        router = new RightsRouter420(address(claims), address(licenses));
        dependencyRoot = keccak256(abi.encode(
            address(caps), address(authorization), address(policy), address(assets),
            address(claims), address(licenses), address(router),
            address(authorization).codehash, address(policy).codehash,
            address(assets).codehash, address(claims).codehash,
            address(licenses).codehash, address(router).codehash
        ));
        registry.registerComponent(RightsIds420.COMPONENT_RIGHTS, address(router),
            Types420.Version({major: 1, minor: 0, patch: 0}), Types420.Lifecycle.ACTIVE);
        policy.setRightClass(RightsIds420.RIGHT_COPYRIGHT, keccak256("RR-R06/LOCAL/COPYRIGHT"), true);
        publish();
    }

    function publish() internal {
        registry.publishRegisteredService(SERVICE, address(router), keccak256("RR-R06/LOCAL/METADATA"),
            version, true, ProtocolRegistry.ComponentType.SERVICE, MANIFEST, dependencyRoot, INTERFACE);
    }

    function deprecate() external {
        require(msg.sender == operator);
        registry.deprecateService(SERVICE);
    }

    function recover() external {
        require(msg.sender == operator);
        ++version;
        publish();
    }

    function copyrightActive(bool active) external {
        require(msg.sender == operator);
        policy.setRightClass(RightsIds420.RIGHT_COPYRIGHT, keccak256("RR-R06/LOCAL/COPYRIGHT"), active);
    }
}
