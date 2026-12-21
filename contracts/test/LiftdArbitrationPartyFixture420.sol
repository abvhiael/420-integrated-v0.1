// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
/// Local qualification wallet stand-in; production uses independent Wallet420.
contract LiftdArbitrationPartyFixture420 {
 address public immutable controller;
 constructor(address c){controller=c;}
 function forward(address target,bytes calldata data) external {require(msg.sender==controller);(bool ok,bytes memory result)=target.call(data);if(!ok){assembly{revert(add(result,32),mload(result))}}}
}
