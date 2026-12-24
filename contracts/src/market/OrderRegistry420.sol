// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../interfaces/I420System.sol";

interface IListingRegistry420 {
    struct Listing {
        address seller;
        bytes32 sellerProfileId;
        bytes32 itemClass;
        bytes32 assetRef;
        bytes32 metadataHash;
        bytes32 policyId;
        bytes32 saleMechanism;
        bytes32 settlementAdapterId;
        address quoteAsset;
        uint256 unitPrice;
        uint256 quantity;
        uint64 expiresAt;
        uint32 revision;
        bool active;
    }

    function getListing(bytes32 listingId) external view returns (Listing memory);
    function getListingRevision(bytes32 listingId, uint32 revision) external view returns (Listing memory);
}

interface IMarketSettlementPolicy420 {
    function settlementAdapters(bytes32 adapterId) external view returns (address, bytes32, bytes32, bool);
    function policyActive(bytes32 policyId) external view returns (bool);
    function settlementAdapterActive(bytes32 adapterId) external view returns (bool);
    function isSettlementReporter(bytes32 adapterId, address reporter) external view returns (bool);
}

interface IInventoryReservation420 {
    function reserve(bytes32 orderId, bytes32 listingId, uint32 listingRevision, uint256 quantity) external;
    function release(bytes32 orderId) external;
    function consume(bytes32 orderId) external;
}

interface IMarketPayOrderGuard420 {
    function bindOrder(bytes32 orderId) external;
    function cancelOrderInvoice(bytes32 orderId) external;
    function assertFulfillable(bytes32 orderId) external view;
}

contract OrderRegistry420 is I420System {
    enum Status { NONE, CREATED, PAID, FULFILLED, COMPLETED, CANCELLED, DISPUTED, REFUNDED }

    struct Order {
        bytes32 listingId;
        uint32 listingRevision;
        address buyer;
        address seller;
        uint256 quantity;
        address paymentAsset;
        uint256 totalAmount;
        bytes32 settlementAdapterId;
        bytes32 paymentRef;
        bytes32 fulfillmentHash;
        bytes32 disputeHash;
        Status status;
        uint64 createdAt;
        uint64 updatedAt;
    }

    IListingRegistry420 public immutable listingRegistry;
    IMarketSettlementPolicy420 public immutable policyRegistry;
    IInventoryReservation420 public immutable inventoryReservation;

    mapping(bytes32 => Order) public orders;
    // Existing Order tuple and enum stay stable. Canonical Pay orders pin their guard at creation.
    bytes32 private constant PAY_SERVICE = keccak256("420/service/pay/v1");
    mapping(bytes32 => address) public orderGuard;
    mapping(bytes32 => bytes32) public orderGuardCodeHash;

    error InvalidRegistry(); error InvalidOrderId(); error OrderExists(); error UnknownListing();
    error ListingInactive(); error InvalidRevision(); error InvalidQuantity(); error InvalidAmount();
    error InvalidPaymentAsset(); error UnknownOrder(); error NotBuyer(); error NotSeller();
    error UnauthorizedSettlementReporter(); error InvalidState(); error InvalidReference();
    error InactivePolicy(); error InactiveSettlementAdapter(); error InvalidCancellationBatch();
    error InvalidOrderGuard();

    event OrderCreated(bytes32 indexed orderId, bytes32 indexed listingId, uint32 indexed listingRevision, address buyer, address seller, uint256 quantity, address paymentAsset, uint256 totalAmount, bytes32 settlementAdapterId);
    event PaymentRecorded(bytes32 indexed orderId, bytes32 indexed paymentRef);
    event FulfillmentRecorded(bytes32 indexed orderId, bytes32 indexed fulfillmentHash);
    event OrderCompleted(bytes32 indexed orderId);
    event OrderCancelled(bytes32 indexed orderId);
    event OrderDisputed(bytes32 indexed orderId, bytes32 indexed disputeHash);
    event RefundRecorded(bytes32 indexed orderId, bytes32 indexed paymentRef);

    constructor(address listingRegistry_, address policyRegistry_, address inventoryReservation_) {
        if (listingRegistry_ == address(0) || policyRegistry_ == address(0) || inventoryReservation_ == address(0)) revert InvalidRegistry();
        listingRegistry = IListingRegistry420(listingRegistry_);
        policyRegistry = IMarketSettlementPolicy420(policyRegistry_);
        inventoryReservation = IInventoryReservation420(inventoryReservation_);
    }

    function systemName() external pure returns (string memory) { return "OrderRegistry420"; }
    function protocolVersion() external pure returns (uint32) { return 2; }

    function getOrder(bytes32 orderId) external view returns (Order memory) { return orders[orderId]; }

    function orderStatus(bytes32 orderId) external view returns (Status) {
        Order storage order = _order(orderId);
        return order.status;
    }

    function createOrder(bytes32 orderId, bytes32 listingId, uint32 listingRevision, uint256 quantity, address paymentAsset, uint256 totalAmount) external {
        if (orderId == bytes32(0)) revert InvalidOrderId();
        if (orders[orderId].buyer != address(0)) revert OrderExists();
        if (quantity == 0) revert InvalidQuantity();

        IListingRegistry420.Listing memory current = listingRegistry.getListing(listingId);
        if (current.seller == address(0)) revert UnknownListing();
        if (!current.active || (current.expiresAt != 0 && block.timestamp >= current.expiresAt)) revert ListingInactive();
        if (current.revision != listingRevision) revert InvalidRevision();

        IListingRegistry420.Listing memory listing = listingRegistry.getListingRevision(listingId, listingRevision);
        if (listing.seller == address(0)) revert UnknownListing();
        if (!policyRegistry.policyActive(listing.policyId)) revert InactivePolicy();
        if (!policyRegistry.settlementAdapterActive(listing.settlementAdapterId)) revert InactiveSettlementAdapter();
        if (paymentAsset != listing.quoteAsset) revert InvalidPaymentAsset();
        if (totalAmount == 0) revert InvalidAmount();
        if (listing.unitPrice != 0 && totalAmount != listing.unitPrice * quantity) revert InvalidAmount();

        inventoryReservation.reserve(orderId, listingId, listingRevision, quantity);

        uint64 nowTs = uint64(block.timestamp);
        orders[orderId] = Order({listingId: listingId, listingRevision: listingRevision, buyer: msg.sender, seller: listing.seller, quantity: quantity, paymentAsset: paymentAsset, totalAmount: totalAmount, settlementAdapterId: listing.settlementAdapterId, paymentRef: bytes32(0), fulfillmentHash: bytes32(0), disputeHash: bytes32(0), status: Status.CREATED, createdAt: nowTs, updatedAt: nowTs});
        (address adapter, bytes32 serviceId,,) = policyRegistry.settlementAdapters(listing.settlementAdapterId);
        if (serviceId == PAY_SERVICE) {
            if (adapter.code.length == 0) revert InvalidOrderGuard();
            orderGuard[orderId] = adapter;
            orderGuardCodeHash[orderId] = adapter.codehash;
            IMarketPayOrderGuard420(adapter).bindOrder(orderId);
        }
        emit OrderCreated(orderId, listingId, listingRevision, msg.sender, listing.seller, quantity, paymentAsset, totalAmount, listing.settlementAdapterId);
    }

    function recordPayment(bytes32 orderId, bytes32 paymentRef) external {
        Order storage order = _order(orderId);
        if (order.status != Status.CREATED) revert InvalidState();
        if (paymentRef == bytes32(0)) revert InvalidReference();
        if (!policyRegistry.isSettlementReporter(order.settlementAdapterId, msg.sender)) revert UnauthorizedSettlementReporter();
        if (orderGuard[orderId] != address(0) && (msg.sender != orderGuard[orderId]
            || msg.sender.codehash != orderGuardCodeHash[orderId])) revert InvalidOrderGuard();
        order.paymentRef = paymentRef; order.status = Status.PAID; order.updatedAt = uint64(block.timestamp);
        emit PaymentRecorded(orderId, paymentRef);
    }

    function recordFulfillment(bytes32 orderId, bytes32 fulfillmentHash) external {
        Order storage order = _order(orderId);
        if (order.seller != msg.sender) revert NotSeller();
        if (order.status != Status.PAID) revert InvalidState();
        if (fulfillmentHash == bytes32(0)) revert InvalidReference();
        _assertFulfillable(orderId);
        order.fulfillmentHash = fulfillmentHash; order.status = Status.FULFILLED; order.updatedAt = uint64(block.timestamp);
        emit FulfillmentRecorded(orderId, fulfillmentHash);
    }

    function completeOrder(bytes32 orderId) external {
        Order storage order = _order(orderId);
        if (order.buyer != msg.sender) revert NotBuyer();
        if (order.status != Status.FULFILLED) revert InvalidState();
        _assertFulfillable(orderId);
        inventoryReservation.consume(orderId);
        order.status = Status.COMPLETED; order.updatedAt = uint64(block.timestamp);
        emit OrderCompleted(orderId);
    }

    function cancelOrder(bytes32 orderId) external {
        Order storage order = _order(orderId);
        if (order.buyer != msg.sender && order.seller != msg.sender) revert InvalidState();
        _cancel(orderId, order);
    }

    /// @notice Recover abandoned CREATED reservations after the seller stops new orders.
    /// @dev Same authority and state transition as cancelOrder; never a permissionless
    /// timeout or proof of absence of an external payment. Seller must reconcile Pay first.
    function cancelUnpaidOrders(bytes32 listingId, bytes32[] calldata orderIds) external {
        IListingRegistry420.Listing memory listing = listingRegistry.getListing(listingId);
        if (listing.seller == address(0)) revert UnknownListing();
        if (listing.seller != msg.sender) revert NotSeller();
        if (listing.active) revert ListingInactive();
        if (orderIds.length == 0 || orderIds.length > 32) revert InvalidCancellationBatch();
        for (uint256 i; i < orderIds.length; ++i) {
            Order storage order = _order(orderIds[i]);
            if (order.listingId != listingId || order.seller != msg.sender) revert InvalidCancellationBatch();
            _cancel(orderIds[i], order);
        }
    }

    function _assertFulfillable(bytes32 orderId) private view {
        address guard = orderGuard[orderId];
        if (guard != address(0)) {
            if (guard.codehash != orderGuardCodeHash[orderId]) revert InvalidOrderGuard();
            IMarketPayOrderGuard420(guard).assertFulfillable(orderId);
        }
    }

    function _cancel(bytes32 orderId, Order storage order) private {
        if (order.status != Status.CREATED) revert InvalidState();
        address guard = orderGuard[orderId];
        if (guard != address(0)) {
            if (guard.codehash != orderGuardCodeHash[orderId]) revert InvalidOrderGuard();
            IMarketPayOrderGuard420(guard).cancelOrderInvoice(orderId);
        }
        inventoryReservation.release(orderId);
        order.status = Status.CANCELLED; order.updatedAt = uint64(block.timestamp);
        emit OrderCancelled(orderId);
    }

    function disputeOrder(bytes32 orderId, bytes32 disputeHash) external {
        Order storage order = _order(orderId);
        if (order.buyer != msg.sender && order.seller != msg.sender) revert InvalidState();
        if (order.status != Status.PAID && order.status != Status.FULFILLED) revert InvalidState();
        if (disputeHash == bytes32(0)) revert InvalidReference();
        order.disputeHash = disputeHash; order.status = Status.DISPUTED; order.updatedAt = uint64(block.timestamp);
        emit OrderDisputed(orderId, disputeHash);
    }

    function recordRefund(bytes32 orderId, bytes32 refundRef) external {
        Order storage order = _order(orderId);
        if (order.status != Status.DISPUTED && order.status != Status.PAID && order.status != Status.FULFILLED) revert InvalidState();
        if (refundRef == bytes32(0)) revert InvalidReference();
        if (!policyRegistry.isSettlementReporter(order.settlementAdapterId, msg.sender)) revert UnauthorizedSettlementReporter();
        if (orderGuard[orderId] != address(0) && (msg.sender != orderGuard[orderId]
            || msg.sender.codehash != orderGuardCodeHash[orderId])) revert InvalidOrderGuard();
        inventoryReservation.release(orderId);
        order.paymentRef = refundRef; order.status = Status.REFUNDED; order.updatedAt = uint64(block.timestamp);
        emit RefundRecorded(orderId, refundRef);
    }

    function _order(bytes32 orderId) private view returns (Order storage order) {
        order = orders[orderId];
        if (order.buyer == address(0)) revert UnknownOrder();
    }
}
