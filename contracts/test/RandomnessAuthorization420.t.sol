// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/randomness/RandomnessRouteRegistry420.sol";
import "../src/randomness/Bn254RandomnessVerifier420.sol";

interface VmApproval420 {
    function expectRevert(bytes4) external;
    function warp(uint256) external;
    function addr(uint256) external returns (address);
    function sign(uint256, bytes32) external returns (uint8, bytes32, bytes32);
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
        vm.expectRevert(RandomnessRouteRegistry420.UnapprovedProvider.selector);
        r.setRoute(id,address(this),address(v),method,stake,meta,true);
        r.setIndependentReviewers(vm.addr(11),vm.addr(12));
        bytes32 binding = r.providerBinding(address(this),address(v),method,stake,meta);
        bytes32 evidence = keccak256("fixture evidence");
        uint64 expiry = uint64(block.timestamp + 100);
        bytes32 digest = r.reviewDigest(binding,evidence,expiry);
        uint8[2] memory vv;
        bytes32[2] memory rr;
        bytes32[2] memory ss;
        (vv[0],rr[0],ss[0]) = vm.sign(11,digest);
        (vv[1],rr[1],ss[1]) = vm.sign(12,digest);
        r.submitIndependentApproval(binding,evidence,expiry,vv,rr,ss);
        r.setRoute(id,address(this),address(v),method,stake,meta,true);
        require(r.isApproved(id));
        require(r.isRevisionApproved(id,1));
        vm.warp(expiry);
        require(!r.isRevisionApproved(id,1), "expired binding accepted");
        expiry += 100;
        digest = r.reviewDigest(binding,evidence,expiry);
        (vv[0],rr[0],ss[0]) = vm.sign(11,digest);
        (vv[1],rr[1],ss[1]) = vm.sign(12,digest);
        r.submitIndependentApproval(binding,evidence,expiry,vv,rr,ss);
        require(r.isRevisionApproved(id,1), "same binding not restored");
        r.revokeIndependentApproval(binding);
        vm.expectRevert(RandomnessRouteRegistry420.UnapprovedProvider.selector);
        r.submitIndependentApproval(binding,evidence,expiry,vv,rr,ss);
        require(!r.isRevisionApproved(id,1));
        require(!r.isApproved(id));
        vm.expectRevert(RandomnessRouteRegistry420.UnapprovedProvider.selector);
        r.setRoute(id,address(this),address(v),RandomnessIds420.METHOD_MULTI_PROVIDER,stake,meta,true);
        r.approveProvider(address(this),address(v),method,stake,meta,bytes32(0));
        require(!r.isApproved(id));
    }
}
