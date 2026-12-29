// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./EntryPoint420.t.sol";
interface VmDoobTubeChain420 { function chainId(uint256) external; }
contract DoobTubeCrossChainAuthorityTest is EntryPoint420Test {
    VmDoobTubeChain420 private constant chainVm = VmDoobTubeChain420(address(uint160(uint256(keccak256("hevm cheat code")))));
    function testDoobTubeCrossChainSignedOperationDenied() public {
        // The compiler may treat CHAINID as invariant within one invocation.
        // Use explicit fixture chain IDs, not a cached Solidity block.chainid value.
        chainVm.chainId(420);
        PackedUserOperation420 memory op = _sign(
            _unsignedOp(0, abi.encodeWithSelector(SmartAccount420.execute.selector, address(target), 0, abi.encodeWithSelector(EntryPointTarget420.set.selector, 420))),
            OWNER_PK
        );
        bytes32 hash = entryPoint.getUserOpHash(op);
        chainVm.chainId(421);
        require(entryPoint.getUserOpHash(op) != hash, "chain not domain bound");
        (bool accepted,) = address(entryPoint).call(abi.encodeWithSelector(EntryPoint420.handleOp.selector, op));
        require(!accepted, "foreign chain replay accepted");
        require(entryPoint.getNonce(address(account),0)==0, "wrong-chain nonce consumed");
        chainVm.chainId(420);
        require(entryPoint.getUserOpHash(op)==hash,"original chain hash not restored");
        (bool success,) = entryPoint.handleOp(op);
        require(success && target.stored()==420, "original domain operation failed");
        require(entryPoint.getNonce(address(account),0)==1,"valid nonce not consumed");
    }
}
