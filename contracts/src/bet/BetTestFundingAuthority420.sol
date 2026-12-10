// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import {BankrollVault420} from "./BankrollVault420.sol";

/// @notice Dedicated test-only LP custody adapter. Deployment and capability grants are separate.
contract BetTestFundingAuthority420 {
    uint256 public constant CAP = 1_000_000 ether;
    uint256 public constant INITIAL_TRANCHE = 100_000 ether;
    bytes32 public constant RESOLUTION = keccak256("420/BET/TESTNET/FUNDING/RESOLUTION/001/2026-12-09/NATIVE/18/1000000/100000");

    bytes32 public constant APPROVE_ACTION = keccak256("BET_TEST_FUNDING_APPROVE");
    bytes32 public constant FUND_ACTION = keccak256("BET_TEST_FUNDING_EXECUTE");
    bytes32 public constant REFUND_ACTION = keccak256("BET_TEST_FUNDING_REFUND");

    struct Mandate {
        uint256 chainId;
        address approver;
        address source;
        address custodyAuthority;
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
    uint256 public refunded;
    uint256 public queuedRefundAssets;
    uint256 public fundingReceiptCount;
    uint256 public refundReceiptCount;
    struct Receipt { bytes32 authorizationDigest; address actor; address beneficiary; uint256 amount; uint256 shares; }
    mapping(bytes32 => Receipt) public fundingReceipts;
    mapping(bytes32 => Receipt) public refundReceipts;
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
            || m.approver == m.source || m.custodyAuthority == address(0)
            || m.custodyAuthority == m.source || m.custodyAuthority == m.approver || m.cap != CAP || m.asset != address(0) || m.precision != 18 || m.vault.code.length == 0
            || m.refundBeneficiary == address(0)
            || m.approvalReference != RESOLUTION || m.refundBeneficiary != m.source) revert InvalidMandate();
        BankrollVault420 vault = BankrollVault420(m.vault);
        if (vault.asset() != m.asset || vault.accounting().assetOf(vault.vaultId()) != m.asset
            || m.fundingBeneficiary != address(0) || m.refundBeneficiary == address(this))
            revert InvalidMandate();
        // The funding beneficiary is this adapter; callers cannot substitute a share recipient.
        m.fundingBeneficiary = address(this);
        mandate = m;
        mandateDigest = keccak256(abi.encode(block.chainid, address(this), m));
    }

    modifier lock() {
        if (entered != 0) revert Reentrancy();
        entered = 1;
        _;
        entered = 0;
    }

    function _requireRole(address principal, bytes32 action, uint256 amount) private view {
        BankrollVault420 v = BankrollVault420(mandate.vault);
        if (msg.sender != principal || !v.authorization().isAuthorized(
            principal, action, v.authorization().scopeForVault(v.vaultId()), amount
        )) revert Unauthorized();
    }

    function approve(bytes32 digest) external {
        _requireRole(mandate.approver, APPROVE_ACTION, 0);
        if (revoked) revert Unauthorized();
        if (digest != mandateDigest || approved) revert InvalidMandate();
        approved = true;
        emit Approved(digest, msg.sender);
    }

    function revoke() external {
        _requireRole(mandate.approver, APPROVE_ACTION, 0);
        revoked = true;
        emit Revoked(mandateDigest);
    }

    function fund(bytes32 id, address asset, address destination, address beneficiary, uint256 amount)
        external payable lock returns (uint256 shares)
    {
        Mandate memory m = mandate;
        _requireRole(m.source, FUND_ACTION, amount);
        if (!approved || revoked || block.chainid != m.chainId) revert Unauthorized();
        if (id == bytes32(0) || amount == 0 || asset != m.asset || destination != m.vault
            || beneficiary != m.fundingBeneficiary) revert InvalidFunding();
        if (consumed[id]) revert Replay();
        if (amount > m.cap - funded) revert CapExceeded();
        if (funded == 0 && amount != INITIAL_TRANCHE) revert InvalidFunding();
        if (msg.value != amount) revert InvalidFunding();
        consumed[id] = true;
        funded += amount;
        BankrollVault420 vault = BankrollVault420(m.vault);
        uint256 beforeShares = vault.shareBalance(address(this));
        shares = vault.depositNative{value: amount}();
        if (shares == 0 || vault.shareBalance(address(this)) != beforeShares + shares) revert InvalidFunding();
        fundingReceipts[id] = Receipt(mandateDigest, msg.sender, address(this), amount, shares);
        ++fundingReceiptCount;
        emit Funded(id, mandateDigest, amount, shares);
    }

    function requestRefund(uint256 shares, address beneficiary) external lock returns (bytes32 id, uint256 assets) {
        if (beneficiary != mandate.refundBeneficiary) revert Unauthorized();
        _requireRole(mandate.custodyAuthority, REFUND_ACTION, BankrollVault420(mandate.vault).previewRedeem(shares));
        (id, assets) = BankrollVault420(mandate.vault).requestWithdrawal(shares);
        pendingRefund[id] = true;
        queuedRefundAssets += assets;
        refundReceipts[id] = Receipt(mandateDigest, msg.sender, beneficiary, assets, shares);
        emit RefundRequested(id, shares, assets);
    }

    function claimRefund(bytes32 id, address beneficiary) external lock returns (uint256 assets) {
        if (beneficiary != mandate.refundBeneficiary) revert Unauthorized();
        _requireRole(mandate.custodyAuthority, REFUND_ACTION, 0);
        if (!pendingRefund[id]) revert InvalidFunding();
        BankrollVault420 vault = BankrollVault420(mandate.vault);
        _requireRole(mandate.custodyAuthority, REFUND_ACTION, vault.withdrawalQueue().getRequest(id).amount);
        pendingRefund[id] = false;
        uint256 beforeBalance = address(this).balance;
        assets = BankrollVault420(mandate.vault).claimWithdrawal(id);
        if (address(this).balance != beforeBalance + assets) revert TransferFailed();
        (bool ok,) = payable(beneficiary).call{value: assets}("");
        if (!ok) revert TransferFailed();
        if (assets != refundReceipts[id].amount) revert TransferFailed();
        queuedRefundAssets -= assets;
        refunded += assets;
        ++refundReceiptCount;
        emit Refunded(id, beneficiary, assets);
    }

    /// @notice Test-only capital and its recoverable equity never constitute distributable receipts.
    function capitalReport() external view returns (uint256 deposits, uint256 refunds, uint256 queued, uint256 equity, int256 result, bool reconciled) {
        BankrollVault420 vault = BankrollVault420(mandate.vault);
        deposits = funded;
        refunds = refunded;
        queued = queuedRefundAssets;
        equity = vault.previewRedeem(vault.shareBalance(address(this)));
        uint256 recovered = refunds + queued + equity;
        if (recovered > uint256(type(int256).max) || deposits > uint256(type(int256).max)) revert InvalidFunding();
        result = int256(recovered) - int256(deposits);
        reconciled = address(this).balance == 0 && deposits <= CAP
            && deposits <= vault.totalDeposited() && refunds <= vault.totalWithdrawn()
            && queued <= vault.accounting().getVault(vault.vaultId()).pendingWithdrawals;
    }

    receive() external payable {
        if (entered != 1 || msg.sender != mandate.vault || mandate.asset != address(0)) revert Unauthorized();
    }
}
