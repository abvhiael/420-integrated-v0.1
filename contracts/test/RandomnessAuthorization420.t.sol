// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/randomness/RandomnessRouteRegistry420.sol";
import "../src/randomness/Bn254RandomnessVerifier420.sol";

interface VmApproval420 {
    function expectRevert(bytes4) external;
}

contract RandomnessAuthorization420Test {
    VmApproval420 constant vm = VmApproval420(address(uint160(uint256(keccak256("hevm cheat code")))));
    function testProductionRequiresExactGovernanceApproval() public {
        RandomnessRouteRegistry420 r = new RandomnessRouteRegistry420(address(this));
        Bn254RandomnessVerifier420 v = new Bn254RandomnessVerifier420(1,2);
        bytes32 id = keccak256("route");
        bytes32 stake = keccak256("fixture stake");
        bytes32 meta = keccak256("fixture config");
        bytes32 method = RandomnessIds420.METHOD_EXTERNAL_VRF;
        r.enforceProduction();
        vm.expectRevert(RandomnessRouteRegistry420.UnapprovedProvider.selector);
        r.setRoute(id,address(this),address(v),method,stake,meta,true);
        r.approveProvider(address(this),address(v),method,stake,meta,keccak256("fixture evidence"));
        r.setRoute(id,address(this),address(v),method,stake,meta,true);
        require(r.isApproved(id));
        vm.expectRevert(RandomnessRouteRegistry420.UnapprovedProvider.selector);
        r.setRoute(id,address(this),address(v),RandomnessIds420.METHOD_MULTI_PROVIDER,stake,meta,true);
        r.approveProvider(address(this),address(v),method,stake,meta,bytes32(0));
        require(!r.isApproved(id));
    }
}
