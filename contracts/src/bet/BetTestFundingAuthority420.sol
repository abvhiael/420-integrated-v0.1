// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import {BankrollVault420} from "./BankrollVault420.sol";

interface ITestFundingToken420 {
    function decimals() external view returns (uint8);
    function balanceOf(address account) external view returns (uint256);
    function transferFrom(address from, address to, uint256 amount) external returns (bool);
    function approve(address spender, uint256 amount) external returns (bool);
    function transfer(address to, uint256 amount) external returns (bool);
}

/// @notice Dedicated test-only LP custody adapter. Deployment and capability grants are separate.
contract BetTestFundingAuthority420 {
    struct Mandate {
        uint256 chainId;
        address approver;
        address source;
        address asset;
        uint8 precision;
        uint256 cap;
        address vault;
        address fundingBeneficiary;
        address refundBeneficiary;
        bytes32 approvalReference;
    }

    Mandate public mandate;
    bytes32 public immutable mandateDigest;
    uint256 public funded;
    mapping(bytes32 => bool) public consumed;
    mapping(bytes32 => bool) public pendingRefund;
    uint256 private entered;
    bool public approved;
    bool public revoked;

    error InvalidMandate();
    error Unauthorized();
    error InvalidFunding();
    error CapExceeded();
    error Replay();
    error TransferFailed();
    error Reentrancy();

    event Approved(bytes32 indexed digest, address indexed approver);
    event Revoked(bytes32 indexed digest);
    event Funded(bytes32 indexed id, bytes32 indexed digest, uint256 amount, uint256 shares);
    event RefundRequested(bytes32 indexed requestId, uint256 shares, uint256 assets);
    event Refunded(bytes32 indexed requestId, address indexed beneficiary, uint256 assets);

    constructor(Mandate memory m) {
        if (m.chainId != block.chainid || m.approver == address(0) || m.source == address(0)
            || m.approver == m.source || m.cap == 0 || m.vault.code.length == 0
            || m.fundingBeneficiary == address(0) || m.refundBeneficiary == address(0)
            || m.approvalReference == bytes32(0)) revert InvalidMandate();
        BankrollVault420 vault = BankrollVault420(m.vault);
        if (vault.asset() != m.asset || vault.accounting().assetOf(vault.vaultId()) != m.asset
            || m.fundingBeneficiary != address(this) || m.refundBeneficiary == address(this))
            revert InvalidMandate();
        if (m.asset == address(0)) {
            if (m.precision != 18) revert InvalidMandate();
        } else if (m.asset.code.length == 0 || ITestFundingToken420(m.asset).decimals() != m.precision) {
            revert InvalidMandate();
        }
        mandate = m;
        mandateDigest = keccak256(abi.encode(block.chainid, address(this), m));
    }

    modifier lock() {
        if (entered != 0) revert Reentrancy();
        entered = 1;
        _;
        entered = 0;
    }

    function approve(bytes32 digest) external {
        if (msg.sender != mandate.approver || revoked) revert Unauthorized();
        if (digest != mandateDigest || approved) revert InvalidMandate();
        approved = true;
        emit Approved(digest, msg.sender);
    }

    function revoke() external {
        if (msg.sender != mandate.approver) revert Unauthorized();
        revoked = true;
        emit Revoked(mandateDigest);
    }

    function fund(bytes32 id, address asset, address destination, address beneficiary, uint256 amount)
        external payable lock returns (uint256 shares)
    {
        Mandate memory m = mandate;
        if (!approved || revoked || msg.sender != m.source || block.chainid != m.chainId) revert Unauthorized();
        if (id == bytes32(0) || amount == 0 || asset != m.asset || destination != m.vault
            || beneficiary != m.fundingBeneficiary) revert InvalidFunding();
        if (consumed[id]) revert Replay();
        if (amount > m.cap - funded) revert CapExceeded();
        consumed[id] = true;
        funded += amount;
        BankrollVault420 vault = BankrollVault420(m.vault);
        uint256 beforeShares = vault.shareBalance(address(this));
        if (asset == address(0)) {
            if (msg.value != amount) revert InvalidFunding();
            shares = vault.depositNative{value: amount}();
        } else {
            if (msg.value != 0) revert InvalidFunding();
            ITestFundingToken420 token = ITestFundingToken420(asset);
            uint256 beforeBalance = token.balanceOf(address(this));
            if (!token.transferFrom(msg.sender, address(this), amount)
                || token.balanceOf(address(this)) != beforeBalance + amount
                || !token.approve(destination, amount)) revert TransferFailed();
            shares = vault.depositToken(amount);
            if (!token.approve(destination, 0) || token.balanceOf(address(this)) != beforeBalance)
                revert TransferFailed();
        }
        if (shares == 0 || vault.shareBalance(address(this)) != beforeShares + shares) revert InvalidFunding();
        emit Funded(id, mandateDigest, amount, shares);
    }

    function requestRefund(uint256 shares, address beneficiary) external lock returns (bytes32 id, uint256 assets) {
        if (msg.sender != mandate.approver || beneficiary != mandate.refundBeneficiary) revert Unauthorized();
        (id, assets) = BankrollVault420(mandate.vault).requestWithdrawal(shares);
        pendingRefund[id] = true;
        emit RefundRequested(id, shares, assets);
    }

    function claimRefund(bytes32 id, address beneficiary) external lock returns (uint256 assets) {
        if (msg.sender != mandate.approver || beneficiary != mandate.refundBeneficiary) revert Unauthorized();
        if (!pendingRefund[id]) revert InvalidFunding();
        pendingRefund[id] = false;
        address asset = mandate.asset;
        uint256 beforeBalance = asset == address(0) ? address(this).balance : ITestFundingToken420(asset).balanceOf(address(this));
        assets = BankrollVault420(mandate.vault).claimWithdrawal(id);
        if (asset == address(0)) {
            if (address(this).balance != beforeBalance + assets) revert TransferFailed();
            (bool ok,) = payable(beneficiary).call{value: assets}("");
            if (!ok) revert TransferFailed();
        } else {
            ITestFundingToken420 token = ITestFundingToken420(asset);
            uint256 recipientBefore = token.balanceOf(beneficiary);
            if (token.balanceOf(address(this)) != beforeBalance + assets || !token.transfer(beneficiary, assets)
                || token.balanceOf(beneficiary) != recipientBefore + assets
                || token.balanceOf(address(this)) != beforeBalance) revert TransferFailed();
        }
        emit Refunded(id, beneficiary, assets);
    }

    receive() external payable {
        if (entered != 1 || msg.sender != mandate.vault || mandate.asset != address(0)) revert Unauthorized();
    }
}
