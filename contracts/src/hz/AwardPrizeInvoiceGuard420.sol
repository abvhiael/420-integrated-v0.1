// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../pay/InvoiceRegistry420.sol";
import "../pay/MerchantRegistry420.sol";

/// @notice Optional, non-custodial 420Hz prize invoice guard.
/// Governance approves the exact result/schedule/beneficiary terms; the actual
/// funding payer separately accepts them. Native Pay owns invoice creation,
/// checkout, nonce consumption and settlement. This guard does not lock funds,
/// hold assets, authorize a debit, or declare an AwardResult valid.
contract AwardPrizeInvoiceGuard420 is IInvoiceCheckoutGuard420 {
    InvoiceRegistry420 public immutable invoices;
    MerchantRegistry420 public immutable merchants;
    address public immutable governance;
    struct Prize {
        bytes32 resultCommitment;
        bytes32 scheduleCommitment;
        bytes32 merchantId;
        address merchant;
        address payer;
        address beneficiary;
        uint128 amount;
        bool reserved;
        bool cancelled;
    }
    mapping(bytes32 => Prize) public prizes;
    event PrizeApproved(bytes32 indexed invoiceId, bytes32 resultCommitment, bytes32 scheduleCommitment);
    event PrizeReserved(bytes32 indexed invoiceId, address indexed payer);
    event PrizeCancelled(bytes32 indexed invoiceId);
    error InvalidPrize();
    error Unauthorized();
    constructor(address governance_, address invoices_, address merchants_) {
        if (governance_ == address(0) || invoices_.code.length == 0 || merchants_.code.length == 0) revert InvalidPrize();
        governance = governance_;
        invoices = InvoiceRegistry420(invoices_);
        merchants = MerchantRegistry420(merchants_);
    }
    function approvePrize(
        bytes32 invoiceId, bytes32 resultCommitment, bytes32 scheduleCommitment, bytes32 merchantId,
        address merchant, address payer, address beneficiary, uint128 amount
    ) external {
        if (msg.sender != governance) revert Unauthorized();
        if (invoiceId == bytes32(0) || resultCommitment == bytes32(0) || scheduleCommitment == bytes32(0)
            || merchantId == bytes32(0) || merchant == address(0) || payer == address(0)
            || beneficiary == address(0) || amount == 0 || prizes[invoiceId].payer != address(0)) revert InvalidPrize();
        prizes[invoiceId] = Prize(resultCommitment, scheduleCommitment, merchantId, merchant, payer, beneficiary, amount, false, false);
        emit PrizeApproved(invoiceId, resultCommitment, scheduleCommitment);
    }
    function reservePrize(bytes32 invoiceId) external {
        Prize storage p = prizes[invoiceId];
        if (msg.sender != p.payer) revert Unauthorized();
        if (p.reserved || p.cancelled || msg.sender.balance < p.amount) revert InvalidPrize();
        _validateMerchant(p);
        p.reserved = true;
        invoices.reserveGuardedInvoice(invoiceId, p.merchant, p.payer, address(0), p.amount);
        emit PrizeReserved(invoiceId, p.payer);
    }
    function cancelPrize(bytes32 invoiceId) external {
        Prize storage p = prizes[invoiceId];
        if (msg.sender != p.payer && msg.sender != governance) revert Unauthorized();
        if (p.payer == address(0) || p.cancelled) revert InvalidPrize();
        p.cancelled = true;
        if (p.reserved) invoices.cancelGuardedInvoice(invoiceId);
        emit PrizeCancelled(invoiceId);
    }
    function validateCheckout(bytes32 invoiceId) external view override {
        Prize storage p = prizes[invoiceId];
        if (!p.reserved || p.cancelled) revert InvalidPrize();
        _validateMerchant(p);
        // Creation invokes the guard before the invoice is stored. Once it
        // exists, check the actual invoice, not only the approved merchant ID.
        InvoiceRegistry420.Invoice memory i = invoices.getInvoice(invoiceId);
        if (i.merchant != address(0) && (i.merchantId != p.merchantId || i.merchant != p.merchant
            || i.amount != p.amount || i.currency != bytes3("420")
            || i.mode != InvoiceRegistry420.Mode.SINGLE_USE || i.acceptance == InvoiceRegistry420.Acceptance.FAST
            || i.partialPayments || i.settlementPlanHash != bytes32(0) || i.tipPolicyHash != bytes32(0))) revert InvalidPrize();
    }
    function _validateMerchant(Prize storage p) private view {
        (address controller,,,, bool active,) = merchants.merchants(p.merchantId);
        (address primary,, bytes32 planHash) = merchants.currentPayout(p.merchantId);
        if (!active || controller != p.merchant || primary != p.beneficiary || planHash != bytes32(0)) revert InvalidPrize();
    }
}
