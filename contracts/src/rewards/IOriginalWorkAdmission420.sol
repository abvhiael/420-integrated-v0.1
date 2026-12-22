// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
interface IOriginalWorkAdmission420 {
    function registry() external view returns(address);
    function distributor() external view returns(address);
    function ready() external view returns(bool);
    function admit(bytes32 id, bytes32 app, bytes32 kind, address publisher, address beneficiary, bytes32 evidence, bytes32 source) external;
    function authorizeAccrual(bytes32 id, bytes32 campaign, uint256 amount) external;
    function eligible(bytes32 id, bytes32 campaign, address beneficiary, uint256 amount) external view returns(bool);
}
