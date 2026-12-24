// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./OrderRegistry420.sol";
import "../pay/PaymentRegistry420.sol";
import "../pay/InvoiceRegistry420.sol";
import "../pay/MerchantRegistry420.sol";
import "../pay/RefundManager420.sol";
import "../pay/PaymentRouter420.sol";

/// @notice Permissionless submission of canonical Pay evidence to governance-approved Market authority.
/// @dev No custody, financial finalization authority, mutable dependencies or privileged web reporter.
contract MarketPaySettlementAdapter420 {
    bytes32 public constant DOMAIN = keccak256("420/MARKET/PAY_ORDER_INVOICE/V1");
    OrderRegistry420 public immutable orders;
    PaymentRegistry420 public immutable payments;
    InvoiceRegistry420 public immutable invoices;
    MerchantRegistry420 public immutable merchants;
    uint256 public immutable deploymentChainId;
    address public immutable paymentRouter;
    address public immutable quoteSource;
    address public immutable settlementRouter;
    bytes32 private immutable payHash;
    bytes32 private immutable invoiceHash;
    bytes32 private immutable merchantHash;
    bytes32 private immutable routerHash;
    bytes32 private immutable quoteHash;
    bytes32 private immutable settlementHash;
    mapping(bytes32 => bytes32) public orderPayment;
    mapping(bytes32 => bytes32) public paymentOrder;
    mapping(bytes32 => bool) public refundReported;
    mapping(bytes32 => bytes32) public invoiceOrder;

    error InvalidDependency();
    error InvalidEvidence();
    error InvalidChain();
    error AlreadyReported();
    event PaymentReported(bytes32 indexed orderId, bytes32 indexed paymentId);
    event RefundReported(bytes32 indexed orderId, bytes32 indexed paymentId);

    constructor(address orders_, address payments_, address invoices_, address merchants_) {
        if (
            orders_.code.length == 0 || payments_.code.length == 0 || invoices_.code.length == 0
                || merchants_.code.length == 0
        ) revert InvalidDependency();
        orders = OrderRegistry420(orders_);
        payments = PaymentRegistry420(payments_);
        invoices = InvoiceRegistry420(invoices_);
        merchants = MerchantRegistry420(merchants_);
        if (payments.registry() != invoices.registry() || payments.registry() != merchants.registry()) {
            revert InvalidDependency();
        }
        deploymentChainId = block.chainid;
        paymentRouter = _activeBinding(PayIds420.PAYMENT_ROUTER);
        quoteSource = _activeBinding(PayIds420.NATIVE_QUOTE_SOURCE);
        settlementRouter = _activeBinding(PayIds420.SETTLEMENT_ROUTER);
        payHash = payments_.codehash;
        invoiceHash = invoices_.codehash;
        merchantHash = merchants_.codehash;
        routerHash = paymentRouter.codehash;
        quoteHash = quoteSource.codehash;
        settlementHash = settlementRouter.codehash;
    }

    function protocolVersion() external pure returns (uint32) {
        return 1;
    }

    /// @notice Seller must issue a single-use Pay invoice at this exact domain-separated ID.
    function invoiceIdForOrder(bytes32 orderId) public view returns (bytes32) {
        OrderRegistry420.Order memory o = orders.getOrder(orderId);
        if (orderId == bytes32(0) || o.buyer == address(0)) revert InvalidEvidence();
        return keccak256(
            abi.encode(
                DOMAIN,
                deploymentChainId,
                address(this),
                address(orders),
                address(payments),
                address(invoices),
                orderId,
                o.listingId,
                o.listingRevision,
                o.buyer,
                o.seller,
                o.quantity,
                o.paymentAsset,
                o.totalAmount,
                o.settlementAdapterId
            )
        );
    }

    function _activeBinding(bytes32 component) private view returns (address) {
        Types420.ContractRef memory ref = IProtocolRegistry420(payments.registry()).component(component);
        if (
            ref.implementation == address(0) || ref.lifecycle != Types420.Lifecycle.ACTIVE
                || ref.runtimeCodeHash == bytes32(0) || ref.implementation.codehash != ref.runtimeCodeHash
        ) revert InvalidDependency();
        return ref.implementation;
    }

    function _requireDependencies() private view {
        if (block.chainid != deploymentChainId) revert InvalidChain();
        if (_activeBinding(PayIds420.PAYMENT_REGISTRY) != address(payments)
            || _activeBinding(PayIds420.INVOICE_REGISTRY) != address(invoices)
            || _activeBinding(PayIds420.MERCHANT_REGISTRY) != address(merchants)
            || _activeBinding(PayIds420.PAYMENT_ROUTER) != paymentRouter
            || _activeBinding(PayIds420.NATIVE_QUOTE_SOURCE) != quoteSource
            || _activeBinding(PayIds420.SETTLEMENT_ROUTER) != settlementRouter
            || address(payments).codehash != payHash || address(invoices).codehash != invoiceHash
            || address(merchants).codehash != merchantHash || paymentRouter.codehash != routerHash
            || quoteSource.codehash != quoteHash || settlementRouter.codehash != settlementHash
            || PaymentRouter420(paymentRouter).registry() != payments.registry()
            || CanonicalPayQuote420(quoteSource).registry() != payments.registry()
            || SettlementRouter420(settlementRouter).registry() != payments.registry()
            || PaymentRouter420(paymentRouter).settlementRouter() != settlementRouter
            || SettlementRouter420(settlementRouter).paymentRouter() != paymentRouter) revert InvalidDependency();
    }

    function _requireOrder(bytes32 orderId) private view returns (OrderRegistry420.Order memory o) {
        _requireDependencies();
        o = orders.getOrder(orderId);
        if (o.buyer == address(0) || orders.orderGuard(orderId) != address(this)
            || orders.orderGuardCodeHash(orderId) != address(this).codehash
            || !orders.policyRegistry().isSettlementReporter(o.settlementAdapterId, address(this))
            || invoices.approvedInvoiceGuards(address(this)) != address(this).codehash) {
            revert InvalidDependency();
        }
    }

    /// @dev Called only from canonical order creation. The Pay Registry reserves the exact
    /// invoice ID before any seller can publish it; all steps roll back on failure.
    function bindOrder(bytes32 orderId) external {
        if (msg.sender != address(orders)) revert InvalidDependency();
        OrderRegistry420.Order memory o = _requireOrder(orderId);
        if (o.status != OrderRegistry420.Status.CREATED) revert InvalidEvidence();
        bytes32 inv = invoiceIdForOrder(orderId);
        if (invoiceOrder[inv] != bytes32(0)) revert AlreadyReported();
        invoiceOrder[inv] = orderId;
        invoices.reserveGuardedInvoice(inv, o.seller, o.buyer, o.paymentAsset, o.totalAmount);
    }

    function validateCheckout(bytes32 invoiceId) external view {
        bytes32 orderId = invoiceOrder[invoiceId];
        OrderRegistry420.Order memory o = _requireOrder(orderId);
        if (o.status != OrderRegistry420.Status.CREATED || invoiceId != invoiceIdForOrder(orderId))
            revert InvalidEvidence();
    }

    /// @notice Atomic cancellation fence, including cancellation before invoice publication.
    function cancelOrderInvoice(bytes32 orderId) external {
        if (msg.sender != address(orders)) revert InvalidDependency();
        OrderRegistry420.Order memory o = _requireOrder(orderId);
        if (o.status != OrderRegistry420.Status.CREATED) revert InvalidEvidence();
        bytes32 inv = invoiceIdForOrder(orderId);
        if (invoiceOrder[inv] != orderId || payments.checkoutPaymentForInvoice(inv) != bytes32(0))
            revert InvalidEvidence();
        invoices.cancelGuardedInvoice(inv); // also rejects an in-progress payout callback
    }

    function _evidence(bytes32 orderId, bytes32 paymentId)
        private view returns (OrderRegistry420.Order memory o, PaymentRegistry420.Payment memory p)
    {
        o = _requireOrder(orderId);
        p = payments.getPayment(paymentId);
        InvoiceRegistry420.Invoice memory i = invoices.getInvoice(p.invoiceId);
        if (paymentId == bytes32(0) || p.invoiceId != invoiceIdForOrder(orderId)
            || invoiceOrder[p.invoiceId] != orderId || payments.checkoutPaymentForInvoice(p.invoiceId) != paymentId
            || p.payer != o.buyer || p.merchant != o.seller || p.settlementAsset != o.paymentAsset
            || p.settlementAmount != o.totalAmount || p.quoteId == bytes32(0) || p.payerNonce == 0
            || p.receiptHash != keccak256(abi.encode(deploymentChainId, address(payments), paymentId))
            || i.merchant != o.seller || i.amount != o.totalAmount || !i.active
            || i.currency != "420" || i.mode != InvoiceRegistry420.Mode.SINGLE_USE || i.partialPayments
            || i.acceptance == InvoiceRegistry420.Acceptance.FAST || i.settlementPlanHash != bytes32(0)
            || invoices.paidAmount(p.invoiceId) != o.totalAmount || !invoices.isClosed(p.invoiceId)) {
            revert InvalidEvidence();
        }
        // The canonical router records checkout only after the committed quote's payout
        // succeeds. Its quote binds the active merchant, payout address/version, payer,
        // exact invoice terms, asset, nonce and amount; governance-only records do not qualify.
    }

    function assertFulfillable(bytes32 orderId) external view {
        bytes32 paymentId = orderPayment[orderId];
        (, PaymentRegistry420.Payment memory p) = _evidence(orderId, paymentId);
        if (p.status != PaymentRegistry420.Status.SETTLED || p.refundedAmount != 0) revert InvalidEvidence();
    }

    function _fullRefundDelivered(bytes32 paymentId, PaymentRegistry420.Payment memory p) private view {
        if (p.status != PaymentRegistry420.Status.REFUNDED || p.refundedAmount != p.settlementAmount + p.tipAmount)
            revert InvalidEvidence();
        RefundManager420 refunds = RefundManager420(_activeBinding(PayIds420.REFUND_MANAGER));
        if (refunds.paymentRegistry() != address(payments) || refunds.deliveredByPayment(paymentId) != p.refundedAmount)
            revert InvalidEvidence();
    }

    function _reportPayment(bytes32 orderId, bytes32 paymentId) private {
        if (orderPayment[orderId] != bytes32(0) || paymentOrder[paymentId] != bytes32(0)) revert AlreadyReported();
        (OrderRegistry420.Order memory o, PaymentRegistry420.Payment memory p) = _evidence(orderId, paymentId);
        if (o.status != OrderRegistry420.Status.CREATED) revert InvalidEvidence();
        bool full = p.status == PaymentRegistry420.Status.REFUNDED;
        if (full) _fullRefundDelivered(paymentId, p);
        else if (p.status != PaymentRegistry420.Status.SETTLED && p.status != PaymentRegistry420.Status.PARTIALLY_REFUNDED)
            revert InvalidEvidence();
        orderPayment[orderId] = paymentId;
        paymentOrder[paymentId] = orderId;
        emit PaymentReported(orderId, paymentId);
        orders.recordPayment(orderId, paymentId);
        // Refund may have arrived before the first permissionless Market report.
        // Never leave a fully refunded order marked PAID.
        if (full) _recordRefund(orderId, paymentId);
    }

    function reportPayment(bytes32 orderId, bytes32 paymentId) external {
        _reportPayment(orderId, paymentId);
    }

    /// @notice Recover from lost reporter responses using the canonical invoice checkout index.
    /// @dev Idempotent once reconciled; cannot replace a bound payment or resurrect cancelled stock.
    function reconcilePayment(bytes32 orderId) external returns (bytes32 paymentId) {
        _requireOrder(orderId);
        paymentId = payments.checkoutPaymentForInvoice(invoiceIdForOrder(orderId));
        if (paymentId == bytes32(0)) revert InvalidEvidence();
        if (orderPayment[orderId] == bytes32(0)) _reportPayment(orderId, paymentId);
        else {
            if (orderPayment[orderId] != paymentId) revert InvalidEvidence();
            (, PaymentRegistry420.Payment memory p) = _evidence(orderId, paymentId);
            if (p.status == PaymentRegistry420.Status.REFUNDED && !refundReported[orderId]
                && orders.orderStatus(orderId) != OrderRegistry420.Status.COMPLETED) {
                _fullRefundDelivered(paymentId, p);
                _recordRefund(orderId, paymentId);
            }
        }
    }

    function _recordRefund(bytes32 orderId, bytes32 paymentId) private {
        if (refundReported[orderId]) revert AlreadyReported();
        refundReported[orderId] = true;
        emit RefundReported(orderId, paymentId);
        orders.recordRefund(orderId, paymentId);
    }

    function reportRefund(bytes32 orderId) external {
        bytes32 paymentId = orderPayment[orderId];
        if (paymentId == bytes32(0) || refundReported[orderId]) revert InvalidEvidence();
        (, PaymentRegistry420.Payment memory p) = _evidence(orderId, paymentId);
        _fullRefundDelivered(paymentId, p);
        _recordRefund(orderId, paymentId);
    }
}
