// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./RightsGenesis420.t.sol";
// Synthetic local Anvil qualification fixture only; never deployed to a shared network.
contract DT13RightsFixture {
    RightsAssetRegistry420 public assets;
    RightsClaimRegistry420 public claims;
    RightsLicenseRegistry420 public licenses;
    RightsRouter420 public router;
    bytes32 public licenseId;
    bytes32 public otherLicenseId;
    address immutable operator;
    address constant LICENSEE=address(0xB0B);
    constructor(){
        operator=msg.sender;
        MockCapabilityRights420 caps=new MockCapabilityRights420();
        RightsAuthorization420 auth=new RightsAuthorization420(address(caps));
        RightsPolicyRegistry420 policy=new RightsPolicyRegistry420(address(this));
        assets=new RightsAssetRegistry420(address(auth));
        claims=new RightsClaimRegistry420(address(auth),address(assets),address(policy));
        licenses=new RightsLicenseRegistry420(address(auth),address(claims));
        router=new RightsRouter420(address(claims),address(licenses));
        policy.setRightClass(RightsIds420.RIGHT_COPYRIGHT,keccak256("policy"),true);
        uint64 nowTs=uint64(block.timestamp);
        assets.registerSubject(bytes32(uint256(1)),keccak256("recording"),address(this),keccak256("metadata"),bytes32(uint256(2)));
        assets.registerSubject(bytes32(uint256(11)),keccak256("recording"),address(this),keccak256("metadata"),bytes32(uint256(12)));
        claims.declareClaim(bytes32(uint256(3)),bytes32(uint256(1)),RightsIds420.RIGHT_COPYRIGHT,address(this),keccak256("CA"),keccak256("evidence"),nowTs,0);
        claims.declareClaim(bytes32(uint256(13)),bytes32(uint256(11)),RightsIds420.RIGHT_COPYRIGHT,address(this),keccak256("CA"),keccak256("evidence"),nowTs,0);
        licenseId=licenses.deriveLicenseId(bytes32(uint256(3)),LICENSEE,bytes32(uint256(5)),keccak256("terms"),nowTs,0,true);
        otherLicenseId=licenses.deriveLicenseId(bytes32(uint256(13)),LICENSEE,bytes32(uint256(5)),keccak256("terms"),nowTs,0,true);
        licenses.grantLicense(licenseId,bytes32(uint256(3)),LICENSEE,bytes32(uint256(5)),keccak256("terms"),nowTs,0,true);
        licenses.grantLicense(otherLicenseId,bytes32(uint256(13)),LICENSEE,bytes32(uint256(5)),keccak256("terms"),nowTs,0,true);
    }
    function revokeFixture() external {require(msg.sender==operator);licenses.revokeLicense(licenseId);}
    function transferFixture() external {require(msg.sender==operator);claims.transferHolder(bytes32(uint256(3)),LICENSEE,keccak256("succession"));}
}
