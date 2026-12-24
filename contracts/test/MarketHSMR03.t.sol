// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/market/MarketPolicyRegistry420.sol";
import "../src/market/ListingRegistry420.sol";
import "../src/market/InventoryReservation420.sol";
import "../src/market/OrderRegistry420.sol";

interface VmHSM03 {
    function prank(address) external;
    function expectRevert(bytes4) external;
    function warp(uint256) external;
}
contract MarketHSMR03Test {
    VmHSM03 constant vm = VmHSM03(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant seller = address(0x1234);
    address constant buyer = address(0x5678);
    address constant other = address(0x9876);
    address constant reporter = address(0x420);
    address constant asset = address(0x421);
    bytes32 constant policyId = keccak256("policy");
    bytes32 constant adapterId = keccak256("adapter");
    bytes32 constant itemClass = keccak256("420/MARKET/ITEM/PHYSICAL_GOOD/V1");
    bytes32 constant fixedPrice = keccak256("420/MARKET/SALE/FIXED_PRICE/V1");
    bytes32 constant stock = keccak256("stock");
    bytes32 constant newStock = keccak256("new stock");
    bytes32 constant assetRef = keccak256("asset");
    bytes32 constant profile = keccak256("profile");
    bytes32 constant order1 = keccak256("order1");
    bytes32 constant order2 = keccak256("order2");
    bytes32 constant order3 = keccak256("order3");
    bytes32 constant proof = keccak256("proof");
    MarketPolicyRegistry420 policy;
    ListingRegistry420 listings;
    InventoryReservation420 inventory;
    OrderRegistry420 orders;

    function setUp() public {
        policy = new MarketPolicyRegistry420(address(this));
        policy.setPolicy(policyId, proof, bytes32(0), 0, true);
        policy.setSettlementAdapter(adapterId, reporter, proof, proof, true);
        listings = new ListingRegistry420(address(policy));
        inventory = new InventoryReservation420(address(this), address(listings));
        orders = new OrderRegistry420(address(listings), address(policy), address(inventory));
        inventory.bindOrderRegistry(address(orders));
    }
    function publish(bytes32 id, uint256 qty, uint64 expiry) internal {
        vm.prank(seller);
        listings.createListing(id, profile, itemClass, assetRef, proof, policyId, fixedPrice, adapterId, asset, 100, qty, expiry);
    }
    function revise(uint256 qty, uint256 price, uint64 expiry) internal {
        vm.prank(seller);
        listings.reviseListing(stock, keccak256("v2"), policyId, fixedPrice, adapterId, asset, price, qty, expiry);
    }
    function buy(bytes32 id, bytes32 listing, uint32 rev, uint256 qty, address who, uint256 price) internal {
        vm.prank(who);
        orders.createOrder(id, listing, rev, qty, asset, price * qty);
    }
    function cancel(bytes32 id, address who) internal {
        vm.prank(who);
        orders.cancelOrder(id);
    }
    function pay(bytes32 id) internal {
        vm.prank(reporter);
        orders.recordPayment(id, proof);
    }
    function check(bytes32 id, uint256 initial, uint256 reserved, uint256 sold, uint256 released) internal view {
        (uint256 a, uint256 b, uint256 c, uint256 d, bool init) = inventory.inventory(id);
        require(init && a == initial && b == reserved && c == sold && d == released, "accounting");
        require(inventory.available(id) == initial-reserved-sold && inventory.conserved(id), "conservation");
    }
    function testLifecycleOwnershipExpiryAndDuplicate() public {
        publish(stock, 5, uint64(block.timestamp+10));
        vm.expectRevert(ListingRegistry420.ListingExists.selector);
        publish(stock, 5, 0);
        vm.prank(other);
        vm.expectRevert(ListingRegistry420.NotSeller.selector);
        listings.reviseListing(stock, proof, policyId, fixedPrice, adapterId, asset, 100, 5, 0);
        vm.prank(other);
        vm.expectRevert(ListingRegistry420.NotSeller.selector);
        listings.cancelListing(stock);
        buy(order1,stock,1,1,buyer,100);
        revise(5,120,uint64(block.timestamp+10));
        ListingRegistry420.Listing memory first = listings.getListingRevision(stock,1);
        ListingRegistry420.Listing memory second = listings.getListing(stock);
        require(first.seller == seller && first.sellerProfileId == profile && first.itemClass == itemClass && first.assetRef == assetRef, "identity");
        require(first.seller == second.seller && first.sellerProfileId == second.sellerProfileId && first.itemClass == second.itemClass && first.assetRef == second.assetRef, "immutable");
        require(first.unitPrice == 100 && second.unitPrice == 120 && first.revision == 1 && second.revision == 2, "history");
        require(orders.getOrder(order1).totalAmount == 100 && orders.getOrder(order1).listingRevision == 1, "pinned order");
        vm.warp(second.expiresAt-1);
        require(listings.listingAvailable(stock), "before expiry");
        vm.warp(second.expiresAt);
        require(!listings.listingAvailable(stock), "at expiry");
        vm.expectRevert(OrderRegistry420.ListingInactive.selector);
        buy(order2,stock,2,1,other,120);
        vm.expectRevert(ListingRegistry420.InvalidExpiry.selector);
        revise(5,120,uint64(block.timestamp));
        revise(5,120,0);
        vm.prank(seller); listings.cancelListing(stock);
        require(!listings.listingAvailable(stock) && !listings.getListingRevision(stock,3).active, "cancelled");
        vm.expectRevert(OrderRegistry420.ListingInactive.selector);
        buy(order2,stock,3,1,other,120);
        pay(order1);
        vm.prank(seller); orders.recordFulfillment(order1,proof);
        vm.prank(buyer); orders.completeOrder(order1);
        check(stock,5,0,1,0);
    }
    function testOrderTimeRevocationAndExistingOrder() public {
        publish(stock,5,0);
        buy(order1,stock,1,1,buyer,100);
        policy.setPolicy(policyId,proof,bytes32(0),0,false);
        require(!listings.listingAvailable(stock),"revoked policy");
        vm.expectRevert(OrderRegistry420.InactivePolicy.selector);
        buy(order2,stock,1,1,other,100);
        require(orders.getOrder(order2).buyer == address(0),"rollback");
        check(stock,5,1,0,0);
        pay(order1);
        policy.setPolicy(policyId,proof,bytes32(0),0,true);
        policy.setSettlementAdapter(adapterId,reporter,proof,proof,false);
        require(!listings.listingAvailable(stock),"revoked adapter");
        vm.expectRevert(OrderRegistry420.InactiveSettlementAdapter.selector);
        buy(order2,stock,1,1,other,100);
        vm.prank(reporter);
        vm.expectRevert(OrderRegistry420.UnauthorizedSettlementReporter.selector);
        orders.recordRefund(order1,proof);
        check(stock,5,1,0,0);
        policy.setSettlementAdapter(adapterId,reporter,proof,proof,true);
        vm.prank(reporter); orders.recordRefund(order1,proof);
        check(stock,5,0,0,1);
        buy(order2,stock,1,5,other,100);
        check(stock,5,5,0,1);
    }
    function testInactiveAdapterAndZeroFixedPriceCannotPublishOrRevise() public {
        policy.setSettlementAdapter(adapterId,reporter,proof,proof,false);
        vm.expectRevert(ListingRegistry420.InactiveSettlementAdapter.selector);
        publish(stock,5,0);
        policy.setSettlementAdapter(adapterId,reporter,proof,proof,true);
        publish(stock,5,0);
        vm.expectRevert(ListingRegistry420.InvalidPrice.selector);
        revise(5,0,0);
        vm.expectRevert(ListingRegistry420.QuantityImmutable.selector);
        revise(6,100,0);
        policy.setSettlementAdapter(adapterId,reporter,proof,proof,false);
        vm.expectRevert(ListingRegistry420.InactiveSettlementAdapter.selector);
        revise(5,100,0);
        require(listings.getListing(stock).revision == 1,"failed revisions");
    }
    function testCompetingOrdersRevisionAndAtomicFailures() public {
        publish(stock,5,0);
        buy(order1,stock,1,4,buyer,100);
        revise(5,120,0);
        vm.expectRevert(OrderRegistry420.InvalidRevision.selector);
        buy(order2,stock,1,1,other,100);
        vm.expectRevert(OrderRegistry420.InvalidAmount.selector);
        buy(order2,stock,2,1,other,100);
        vm.prank(other);
        vm.expectRevert(OrderRegistry420.InvalidPaymentAsset.selector);
        orders.createOrder(order2,stock,2,1,address(0x999),120);
        vm.expectRevert(OrderRegistry420.InvalidQuantity.selector);
        buy(order2,stock,2,0,other,120);
        vm.expectRevert(InventoryReservation420.InsufficientAvailableInventory.selector);
        buy(order2,stock,2,2,other,120);
        require(orders.getOrder(order2).buyer == address(0),"failed order exists");
        (,,,InventoryReservation420.ReservationStatus state)=inventory.reservations(order2);
        require(state == InventoryReservation420.ReservationStatus.NONE,"failed reserve exists");
        check(stock,5,4,0,0);
        buy(order2,stock,2,1,other,120);
        vm.expectRevert(OrderRegistry420.OrderExists.selector);
        buy(order2,stock,2,1,other,120);
        check(stock,5,5,0,0);
        cancel(order1,buyer);
        check(stock,5,1,0,4);
        buy(order3,stock,2,4,buyer,120);
        check(stock,5,5,0,4);
    }
    function testInventoryAuthorityAndSingleUse() public {
        publish(stock,5,0);
        vm.expectRevert(InventoryReservation420.UnauthorizedOrderRegistry.selector);
        inventory.reserve(order1,stock,1,1);
        buy(order1,stock,1,1,buyer,100);
        vm.expectRevert(InventoryReservation420.UnauthorizedOrderRegistry.selector);
        inventory.release(order1);
        vm.expectRevert(InventoryReservation420.UnauthorizedOrderRegistry.selector);
        inventory.consume(order1);
        vm.prank(address(orders));
        vm.expectRevert(InventoryReservation420.ReservationExists.selector);
        inventory.reserve(order1,stock,1,1);
        cancel(order1,buyer);
        vm.prank(address(orders));
        vm.expectRevert(InventoryReservation420.InvalidReservationState.selector);
        inventory.release(order1);
        vm.prank(address(orders));
        vm.expectRevert(InventoryReservation420.InvalidReservationState.selector);
        inventory.consume(order1);
        buy(order2,stock,1,2,other,100);
        pay(order2);
        vm.prank(seller); orders.recordFulfillment(order2,proof);
        vm.prank(other); orders.completeOrder(order2);
        vm.prank(address(orders));
        vm.expectRevert(InventoryReservation420.InvalidReservationState.selector);
        inventory.consume(order2);
        vm.prank(address(orders));
        vm.expectRevert(InventoryReservation420.InvalidReservationState.selector);
        inventory.release(order2);
        check(stock,5,0,2,1);
    }
    function testPausedSellerRecoveryCannotReleasePaidDisputedOrCrossListing() public {
        publish(stock,5,0);
        publish(newStock,2,0);
        buy(order1,stock,1,2,buyer,100);
        buy(order2,stock,1,3,buyer,100);
        buy(order3,newStock,1,1,other,100);
        bytes32[] memory ids = new bytes32[](2);
        ids[0]=order1; ids[1]=order2;
        vm.prank(seller);
        vm.expectRevert(OrderRegistry420.ListingInactive.selector);
        orders.cancelUnpaidOrders(stock,ids);
        vm.prank(seller); listings.cancelListing(stock);
        vm.prank(other);
        vm.expectRevert(OrderRegistry420.NotSeller.selector);
        orders.cancelUnpaidOrders(stock,ids);
        pay(order2);
        vm.prank(seller);
        vm.expectRevert(OrderRegistry420.InvalidState.selector);
        orders.cancelUnpaidOrders(stock,ids);
        check(stock,5,5,0,0);
        vm.prank(buyer); orders.disputeOrder(order2,proof);
        vm.prank(seller);
        vm.expectRevert(OrderRegistry420.InvalidState.selector);
        orders.cancelUnpaidOrders(stock,ids);
        ids[1]=order3;
        vm.prank(seller);
        vm.expectRevert(OrderRegistry420.InvalidCancellationBatch.selector);
        orders.cancelUnpaidOrders(stock,ids);
        check(stock,5,5,0,0);
        ids[1]=order1;
        vm.prank(seller);
        vm.expectRevert(OrderRegistry420.InvalidState.selector);
        orders.cancelUnpaidOrders(stock,ids);
        check(stock,5,5,0,0);
        bytes32[] memory one = new bytes32[](1); one[0]=order1;
        vm.prank(seller); orders.cancelUnpaidOrders(stock,one);
        check(stock,5,3,0,2);
        vm.expectRevert(OrderRegistry420.InvalidState.selector);
        pay(order1);
        vm.expectRevert(OrderRegistry420.InvalidState.selector);
        cancel(order2,seller);
        vm.prank(reporter); orders.recordRefund(order2,proof);
        check(stock,5,0,0,5);
        check(newStock,2,1,0,0);
    }
    function testRecoveryBatchBoundAndSuccessfulMultipleRecovery() public {
        publish(stock,5,0);
        buy(order1,stock,1,2,buyer,100);
        buy(order2,stock,1,3,buyer,100);
        vm.prank(seller); listings.cancelListing(stock);
        bytes32[] memory empty = new bytes32[](0);
        vm.prank(seller);
        vm.expectRevert(OrderRegistry420.InvalidCancellationBatch.selector);
        orders.cancelUnpaidOrders(stock,empty);
        bytes32[] memory large = new bytes32[](33);
        vm.prank(seller);
        vm.expectRevert(OrderRegistry420.InvalidCancellationBatch.selector);
        orders.cancelUnpaidOrders(stock,large);
        bytes32[] memory ids = new bytes32[](2); ids[0]=order1; ids[1]=order2;
        vm.prank(seller); orders.cancelUnpaidOrders(stock,ids);
        check(stock,5,0,0,5);
        revise(5,100,0);
        buy(order3,stock,2,5,other,100);
        check(stock,5,5,0,5);
    }
    function testReplenishmentNewListingPreservesExistingReservationAndSold() public {
        publish(stock,5,0);
        buy(order1,stock,1,2,buyer,100);
        buy(order2,stock,1,3,other,100);
        pay(order1);
        vm.prank(seller); orders.recordFulfillment(order1,proof);
        vm.prank(buyer); orders.completeOrder(order1);
        vm.prank(seller); listings.cancelListing(stock);
        publish(newStock,4,0);
        check(stock,5,3,2,0);
        buy(order3,newStock,1,4,buyer,100);
        check(newStock,4,4,0,0);
        cancel(order2,other);
        revise(5,120,0);
        check(stock,5,0,2,3);
        vm.expectRevert(InventoryReservation420.InsufficientAvailableInventory.selector);
        buy(keccak256("too many"),stock,2,4,buyer,120);
        buy(keccak256("remaining old"),stock,2,3,buyer,120);
        check(stock,5,3,2,3);
        check(newStock,4,4,0,0);
    }
    function testFuzzConservationAcrossRepeatedCycles(uint256 seed) public {
        publish(stock,5,0);
        uint256 sold; uint256 released;
        for(uint256 i; i<8 && sold<5; ++i) {
            uint256 v=uint256(keccak256(abi.encode(seed,i)));
            uint256 qty=1+v%(5-sold);
            bytes32 id=keccak256(abi.encode("fuzz",i));
            buy(id,stock,1,qty,buyer,100);
            check(stock,5,qty,sold,released);
            if(v%3==0){cancel(id,buyer); released+=qty;}
            else {
                pay(id);
                if(v%3==1){
                    vm.prank(reporter); orders.recordRefund(id,proof); released+=qty;
                }else{
                    vm.prank(seller); orders.recordFulfillment(id,proof);
                    vm.prank(buyer); orders.completeOrder(id); sold+=qty;
                }
            }
            check(stock,5,0,sold,released);
        }
    }
}
