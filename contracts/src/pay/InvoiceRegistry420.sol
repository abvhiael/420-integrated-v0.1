// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../libraries/AppDependencyIds420.sol";

import "../system/GenesisResidentAccess420.sol";
import "../interfaces/genesis/Types420.sol";
import "../interfaces/genesis/ISystemSafety420.sol";
import "../interfaces/genesis/IMetadataCommitment420.sol";
import "../libraries/GenesisInterfaceIds420.sol";
import "./PayIds420.sol";
import "./MerchantRegistry420.sol";

interface IPosNativePolicy420 {
    function nativeAcceptedAssetsHash() external view returns (bytes32);
}

interface IInvoiceCheckoutGuard420 {
    function validateCheckout(bytes32 invoiceId) external view;
}

contract InvoiceRegistry420 is GenesisResidentAccess420 {
    enum Mode { SINGLE_USE, MULTI_USE, PARTIAL_PAYMENT }
    enum Acceptance { FAST, FINALIZED, HIGH_VALUE }

    bytes32 public constant INVOICE_DOMAIN = keccak256("420/APP/420PAY_INVOICE");
    uint32 public constant PROTOCOL_VERSION = 1;
    bytes3 public constant CURRENCY_CAD = bytes3("CAD");
    bytes3 public constant CURRENCY_USD = bytes3("USD");
    bytes3 public constant CURRENCY_420 = bytes3("420");

    struct Invoice {
        bytes32 merchantId;
        address merchant;
        bytes32 metadataHash;
        bytes3 currency;
        uint256 amount;
        uint64 expiresAt;
        uint64 refundUntil;
        Mode mode;
        Acceptance acceptance;
        bool partialPayments;
        uint16 quoteMaxSlippageBps;
        bytes32 acceptedAssetsHash;
        bytes32 settlementPlanHash;
        bytes32 tipPolicyHash;
        bool active;
    }

    mapping(bytes32 => Invoice) private _invoices;
    mapping(bytes32 => uint256) public paidAmount;
    mapping(bytes32 => bool) public closed;

    // Optional, governance-approved application guard. Ordinary Pay invoices remain unchanged.
    struct GuardedInvoice {
        address guard;
        bytes32 codeHash;
        address merchant;
        address payer;
        address asset;
        uint256 amount;
    }
    event InvoiceGuardApproved(address indexed guard, bytes32 codeHash);
    event GuardedInvoiceReserved(bytes32 indexed invoiceId, address indexed guard, address indexed payer);
    event GuardedInvoiceCancelled(bytes32 indexed invoiceId);

    function setInvoiceGuard(address guard, bool approved) external {
        _requireGenesisGovernance(PayIds420.ACTION_CONFIGURE);
        require(guard != address(0) && (!approved || guard.code.length != 0), "invoice guard");
        approvedInvoiceGuards[guard] = approved ? guard.codehash : bytes32(0);
        emit InvoiceGuardApproved(guard, approvedInvoiceGuards[guard]);
    }

    function reserveGuardedInvoice(bytes32 invoiceId, address merchant, address payer, address asset, uint256 amount)
        external
    {
        _requireOperational(PayIds420.ACTION_CREATE_INVOICE, ISystemSafety420.ActionClass.NORMAL_ONLY, Types420.Direction.INBOUND);
        bytes32 hash = approvedInvoiceGuards[msg.sender];
        require(hash != bytes32(0) && msg.sender.codehash == hash, "unapproved invoice guard");
        require(invoiceId != bytes32(0) && merchant != address(0) && payer != address(0) && amount != 0, "guard terms");
        require(guardedInvoices[invoiceId].guard == address(0) && _invoices[invoiceId].merchant == address(0)
            && !closed[invoiceId], "guard invoice exists");
        guardedInvoices[invoiceId] = GuardedInvoice(msg.sender, hash, merchant, payer, asset, amount);
        emit GuardedInvoiceReserved(invoiceId, msg.sender, payer);
    }

    function isGuardedInvoice(bytes32 invoiceId) external view returns (bool) {
        return guardedInvoices[invoiceId].guard != address(0);
    }

    function cancelGuardedInvoice(bytes32 invoiceId) external {
        _requireOperational(PayIds420.ACTION_CREATE_INVOICE, ISystemSafety420.ActionClass.SAFE_WHEN_PAUSED, Types420.Direction.NONE);
        GuardedInvoice memory g = guardedInvoices[invoiceId];
        require(g.guard == msg.sender && msg.sender.codehash == g.codeHash
            && approvedInvoiceGuards[msg.sender] == g.codeHash, "invoice guard");
        require(paidAmount[invoiceId] == 0, "invoice already paid");
        closed[invoiceId] = true;
        emit GuardedInvoiceCancelled(invoiceId);
        emit InvoiceClosed(invoiceId);
    }

    function validateGuardedCheckout(bytes32 invoiceId, address payer, address asset, uint256 amount) public view {
        GuardedInvoice memory g = guardedInvoices[invoiceId];
        if (g.guard == address(0)) return;
        require(g.codeHash != bytes32(0) && g.guard.codehash == g.codeHash
            && approvedInvoiceGuards[g.guard] == g.codeHash, "invoice guard revoked");
        require(payer == g.payer && asset == g.asset && amount == g.amount, "guard checkout terms");
        IInvoiceCheckoutGuard420(g.guard).validateCheckout(invoiceId);
    }

    event InvoiceCreated(
        bytes32 indexed invoiceId,
        bytes32 indexed merchantId,
        address indexed merchant,
        uint256 amount,
        Mode mode
    );
    event InvoiceClosed(bytes32 indexed invoiceId);

    constructor(address timelock_, address registry_, bytes32 genesisConfigHash_)
        GenesisResidentAccess420(timelock_, registry_, genesisConfigHash_)
    {}

    function componentId() public pure override returns (bytes32) {
        return PayIds420.INVOICE_REGISTRY;
    }

    function supportedCurrency(bytes3 currency) public pure returns (bool) {
        return currency == CURRENCY_CAD || currency == CURRENCY_USD || currency == CURRENCY_420;
    }

    function _invoiceSigningPrefix(bytes32 invoiceId, Invoice memory i) internal pure returns (bytes memory) {
        return abi.encode(
            INVOICE_DOMAIN,
            PROTOCOL_VERSION,
            invoiceId,
            i.merchantId,
            i.merchant,
            i.amount,
            i.currency
        );
    }

    function _invoiceSigningSuffix(Invoice memory i) internal pure returns (bytes memory) {
        return abi.encode(
            i.acceptedAssetsHash,
            i.settlementPlanHash,
            i.expiresAt,
            i.refundUntil,
            i.tipPolicyHash,
            i.quoteMaxSlippageBps,
            i.mode,
            i.acceptance
        );
    }

    function invoiceSigningRoot(bytes32 invoiceId, Invoice memory i) public pure returns (bytes32) {
        return keccak256(bytes.concat(_invoiceSigningPrefix(invoiceId, i), _invoiceSigningSuffix(i)));
    }

    function createInvoice(bytes32 invoiceId, Invoice calldata i) external {
        require(i.merchant == msg.sender, "merchant");
        _createInvoice(invoiceId, i);
    }

    function createMerchantInvoice(bytes32 invoiceId, Invoice calldata i) external {
        MerchantRegistry420 merchants = MerchantRegistry420(_resolveRequired(PayIds420.MERCHANT_REGISTRY));
        (address controller,,,, bool active,) = merchants.merchants(i.merchantId);
        require(active && controller == msg.sender && i.merchant == controller, "active merchant controller");
        _createInvoice(invoiceId, i);
    }

    struct PosTerms {
        bytes32 locationId;
        uint256 tax;
        uint256 tip;
        address payout;
        uint32 payoutVersion;
    }

    mapping(bytes32 => PosTerms) public posTerms;
    mapping(address => bytes32) public approvedInvoiceGuards;
    mapping(bytes32 => GuardedInvoice) public guardedInvoices;

    function createPosInvoice(
        bytes32 invoiceId, bytes32 merchantId, bytes32 locationId, uint256 subtotal,
        uint256 tax, uint256 tip, uint64 expiresAt, uint64 refundUntil
    ) external {
        MerchantRegistry420 merchants = MerchantRegistry420(_resolveRequired(PayIds420.MERCHANT_REGISTRY));
        (address controller,,,, bool active,) = merchants.merchants(merchantId);
        MerchantRegistry420.Role role = merchants.effectiveRole(merchantId, locationId, msg.sender);
        require(active && merchants.activeLocations(merchantId, locationId)
            && (msg.sender == controller || role == MerchantRegistry420.Role.CASHIER
                || role == MerchantRegistry420.Role.LOCATION_MANAGER), "active POS location/role");
        (address payout, uint32 version, bytes32 plan) = merchants.currentPayout(merchantId);
        require(payout != address(0) && plan == bytes32(0), "POS payout");
        require(subtotal != 0 && tip <= type(uint256).max - subtotal - tax, "POS amount");
        bytes32 tipPolicy = tip == 0 ? bytes32(0)
            : keccak256(abi.encode(keccak256("420/PAY/TIP/V1"), payout, tip));
        bytes32 assets = IPosNativePolicy420(_resolveRequired(PayIds420.NATIVE_QUOTE_SOURCE)).nativeAcceptedAssetsHash();
        _createInvoice(invoiceId, Invoice(merchantId, controller, bytes32(0), bytes3("420"), subtotal + tax,
            expiresAt, refundUntil, Mode.SINGLE_USE, Acceptance.FINALIZED, false, 0, assets, bytes32(0), tipPolicy, true));
        posTerms[invoiceId] = PosTerms(locationId, tax, tip, payout, version);
    }

    function _createInvoice(bytes32 invoiceId, Invoice memory i) private {
        _requireOperational(
            PayIds420.ACTION_CREATE_INVOICE,
            ISystemSafety420.ActionClass.NORMAL_ONLY,
            Types420.Direction.INBOUND
        );
        require(invoiceId != bytes32(0) && _invoices[invoiceId].merchant == address(0) && !closed[invoiceId], "invalid/exists");
        GuardedInvoice memory g = guardedInvoices[invoiceId];
        if (g.guard != address(0)) {
            require(i.merchant == g.merchant && i.amount == g.amount && i.currency == CURRENCY_420
                && i.mode == Mode.SINGLE_USE && i.acceptance != Acceptance.FAST && !i.partialPayments
                && i.settlementPlanHash == bytes32(0), "guard invoice terms");
            MerchantRegistry420 merchants = MerchantRegistry420(_resolveRequired(PayIds420.MERCHANT_REGISTRY));
            (address controller,,,, bool active,) = merchants.merchants(i.merchantId);
            require(active && controller == g.merchant, "guard merchant");
            validateGuardedCheckout(invoiceId, g.payer, g.asset, g.amount);
        }
        require(i.amount > 0 && i.expiresAt > block.timestamp, "amount/expiry");
        require(i.refundUntil >= i.expiresAt, "refund window");
        require(i.quoteMaxSlippageBps <= 42, "slippage cap");
        require(supportedCurrency(i.currency), "currency");
        require(i.acceptedAssetsHash != bytes32(0), "accepted assets");
        if (i.mode == Mode.SINGLE_USE) require(!i.partialPayments, "single use");
        if (i.mode == Mode.PARTIAL_PAYMENT) require(i.partialPayments, "partial mode");

        if (i.metadataHash != bytes32(0)) {
            IMetadataCommitment420.MetadataCommitment memory metadata = IMetadataCommitment420(
                _resolveRequired(AppDependencyIds420.METADATA_COMMITMENT)
            ).metadataCommitment(invoiceId);
            require(metadata.contentHash == i.metadataHash, "metadata commitment");
        }

        _invoices[invoiceId] = i;
        _invoices[invoiceId].active = true;
        emit InvoiceCreated(invoiceId, i.merchantId, i.merchant, i.amount, i.mode);
    }

    function getInvoice(bytes32 invoiceId) external view returns (Invoice memory) { return _invoices[invoiceId]; }

    function merchantOf(bytes32 invoiceId) external view returns (address) { return _invoices[invoiceId].merchant; }
    function amountOf(bytes32 invoiceId) external view returns (uint256) { return _invoices[invoiceId].amount; }
    function expiresAtOf(bytes32 invoiceId) external view returns (uint64) { return _invoices[invoiceId].expiresAt; }
    function isClosed(bytes32 invoiceId) external view returns (bool) { return closed[invoiceId]; }

    function markPaid(bytes32 invoiceId, uint256 amount) external {
        require(guardedInvoices[invoiceId].guard == address(0), "guarded invoice requires atomic checkout");
        _requireGenesisGovernance(PayIds420.ACTION_MARK_PAID);
        _requireOperational(
            PayIds420.ACTION_MARK_PAID,
            ISystemSafety420.ActionClass.SAFE_WHEN_PAUSED,
            Types420.Direction.NONE
        );
        _applyPayment(invoiceId, amount);
    }

    function applyCheckoutPayment(bytes32 invoiceId, uint256 amount) external {
        require(guardedInvoices[invoiceId].guard == address(0), "guard checkout terms required");
        _applyCheckout(invoiceId, amount);
    }

    function applyCheckoutPaymentFor(bytes32 invoiceId, address payer, address asset, uint256 amount) external {
        validateGuardedCheckout(invoiceId, payer, asset, amount);
        _applyCheckout(invoiceId, amount);
    }

    function _applyCheckout(bytes32 invoiceId, uint256 amount) private {
        require(msg.sender == _resolveRequired(PayIds420.PAYMENT_ROUTER), "checkout router");
        _requireOperational(
            PayIds420.ACTION_MARK_PAID, ISystemSafety420.ActionClass.NORMAL_ONLY, Types420.Direction.INBOUND
        );
        PosTerms storage pos = posTerms[invoiceId];
        if (pos.locationId != bytes32(0)) {
            MerchantRegistry420 merchants = MerchantRegistry420(_resolveRequired(PayIds420.MERCHANT_REGISTRY));
            (address payout, uint32 version, bytes32 plan) = merchants.currentPayout(_invoices[invoiceId].merchantId);
            require(payout == pos.payout && version == pos.payoutVersion && plan == bytes32(0), "POS payout changed");
        }
        _applyPayment(invoiceId, amount);
    }

    function _applyPayment(bytes32 invoiceId, uint256 amount) private {
        Invoice storage i = _invoices[invoiceId];
        require(i.active && !closed[invoiceId], "inactive");
        require(block.timestamp <= i.expiresAt, "expired");
        require(amount > 0, "amount");
        if (i.mode == Mode.SINGLE_USE) {
            require(paidAmount[invoiceId] == 0 && amount == i.amount, "single-use duplicate/amount");
            paidAmount[invoiceId] = amount;
            closed[invoiceId] = true;
        } else if (i.mode == Mode.PARTIAL_PAYMENT || i.partialPayments) {
            require(paidAmount[invoiceId] + amount <= i.amount, "overpay");
            paidAmount[invoiceId] += amount;
            if (paidAmount[invoiceId] == i.amount) closed[invoiceId] = true;
        } else {
            // MULTI_USE without explicit partial-payment permission means each use
            // must settle the full invoice amount; arbitrary fragments are denied.
            require(amount == i.amount, "partial disabled");
            paidAmount[invoiceId] += amount;
        }
    }

    function close(bytes32 invoiceId) external {
        _requireOperational(
            PayIds420.ACTION_CREATE_INVOICE,
            ISystemSafety420.ActionClass.SAFE_WHEN_PAUSED,
            Types420.Direction.NONE
        );
        require(_invoices[invoiceId].merchant == msg.sender, "merchant");
        closed[invoiceId] = true;
        emit InvoiceClosed(invoiceId);
    }
}
