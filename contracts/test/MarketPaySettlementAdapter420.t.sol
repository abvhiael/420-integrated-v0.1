// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/market/MarketPaySettlementAdapter420.sol";
import "../src/market/MarketPolicyRegistry420.sol";
import "../src/market/ListingRegistry420.sol";
import "../src/market/InventoryReservation420.sol";
import "./helpers/GenesisMocks420.sol";

interface VmCommerce420 {
    function prank(address) external;
    function expectRevert() external;
    function deal(address account, uint256 amount) external;
    function chainId(uint256) external;
    function warp(uint256) external;
}

contract MarketPaySettlementAdapter420Test {
    VmCommerce420 constant vm = VmCommerce420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant BUYER = address(0xB0B);
    address constant SELLER = address(0x5E11);
    address constant ASSET = address(0);
    bytes32 constant ORDER = keccak256("order");
    bytes32 constant LISTING = keccak256("listing");
    bytes32 constant ADAPTER = keccak256("adapter");
    bytes32 constant MERCHANT = keccak256("merchant");
    GenesisMockEnvironment420 env;
    MarketPolicyRegistry420 policy;
    ListingRegistry420 listings;
    InventoryReservation420 inventory;
    OrderRegistry420 orders;
    PaymentRegistry420 payments;
    InvoiceRegistry420 invoices;
    MerchantRegistry420 merchants;
    RefundManager420 refunds;
    MarketPaySettlementAdapter420 reporter;
    PaymentRouter420 router;
    SettlementRouter420 settlement;
    CanonicalPayQuote420 quotes;
    address constant PAYOUT = address(0xCAFE);
    bytes32 constant PAY_SERVICE = keccak256("420/service/pay/v1");
    bytes32 invoiceId;

    function setUp() public {
        env = new GenesisMockEnvironment420();
        payments = new PaymentRegistry420(address(this), address(env.registry()), keccak256("genesis"));
        invoices = new InvoiceRegistry420(address(this), address(env.registry()), keccak256("genesis"));
        merchants = new MerchantRegistry420(address(this), address(env.registry()), keccak256("genesis"));
        env.registerResident(address(payments), payments.componentId());
        env.registerResident(address(invoices), invoices.componentId());
        env.registerResident(address(merchants), merchants.componentId());
        router = new PaymentRouter420(address(this), address(env.registry()), keccak256("genesis"));
        settlement = new SettlementRouter420(address(this), address(env.registry()), keccak256("genesis"));
        quotes = new CanonicalPayQuote420(address(this), address(env.registry()), keccak256("genesis"), keccak256("420"));
        env.registerResident(address(router), router.componentId());
        env.registerResident(address(settlement), settlement.componentId());
        env.registerResident(address(quotes), quotes.componentId());
        router.setSettlementRouter(address(settlement));
        settlement.setPaymentRouter(address(router));
        refunds = new RefundManager420(address(this), address(env.registry()), keccak256("genesis"));
        env.registerResident(address(refunds), refunds.componentId());
        refunds.setPaymentRegistry(address(payments));
        env.setSettlementAsset(ASSET, keccak256("420"), true);
        vm.prank(SELLER);
        merchants.register(MERCHANT, bytes32(0), bytes32(0), PAYOUT);
        policy = new MarketPolicyRegistry420(address(this));
        listings = new ListingRegistry420(address(policy));
        inventory = new InventoryReservation420(address(this), address(listings));
        orders = new OrderRegistry420(address(listings), address(policy), address(inventory));
        inventory.bindOrderRegistry(address(orders));
        reporter = new MarketPaySettlementAdapter420(
            address(orders), address(payments), address(invoices), address(merchants)
        );
        policy.setPolicy(keccak256("policy"), bytes32(0), bytes32(0), 0, true);
        invoices.setInvoiceGuard(address(reporter), true);
        policy.setSettlementAdapter(ADAPTER, address(reporter), PAY_SERVICE, bytes32(0), true);
        vm.prank(SELLER);
        listings.createListing(
            LISTING,
            bytes32(0),
            keccak256("420/MARKET/ITEM/PHYSICAL_GOOD/V1"),
            keccak256("item"),
            bytes32(0),
            keccak256("policy"),
            keccak256("420/MARKET/SALE/FIXED_PRICE/V1"),
            ADAPTER,
            ASSET,
            100,
            5,
            0
        );
        vm.prank(BUYER);
        orders.createOrder(ORDER, LISTING, 1, 1, ASSET, 100);
        invoiceId = reporter.invoiceIdForOrder(ORDER);
        vm.deal(BUYER, 1000);
        _publish(invoiceId, _terms(100));

    }

    function _terms(uint256 amount) internal view returns (InvoiceRegistry420.Invoice memory i) {
        i.merchantId = MERCHANT;
        i.merchant = SELLER;
        i.currency = bytes3("420");
        i.amount = amount;
        i.expiresAt = uint64(block.timestamp + 1000);
        i.refundUntil = uint64(block.timestamp + 2000);
        i.mode = InvoiceRegistry420.Mode.SINGLE_USE;
        i.acceptance = InvoiceRegistry420.Acceptance.FINALIZED;
        i.acceptedAssetsHash = keccak256("420");
    }
    function _publish(bytes32 inv, InvoiceRegistry420.Invoice memory i) internal {
        vm.prank(SELLER);
        invoices.createInvoice(inv, i);
    }
    function _newOrder(bytes32 id) internal returns (bytes32 inv) {
        vm.prank(BUYER);
        orders.createOrder(id, LISTING, 1, 1, ASSET, 100);
        inv = reporter.invoiceIdForOrder(id);
    }
    function _checkout(bytes32 inv, uint256 nonce) internal returns (bytes32 id) {
        uint64 at = uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q = quotes.quoteNative(inv, BUYER, nonce, at);
        uint256 beforeBuyer = BUYER.balance;
        uint256 beforePayout = PAYOUT.balance;
        vm.prank(BUYER);
        id = router.payNativeInvoice{value: q.amount}(inv, nonce, at, q.quoteId);
        require(beforeBuyer - BUYER.balance == q.amount && PAYOUT.balance - beforePayout == q.amount, "actual balances");
        require(address(router).balance == 0 && address(settlement).balance == 0, "no residual custody");
        require(payments.checkoutPaymentForInvoice(inv) == id && invoices.closed(inv) && invoices.paidAmount(inv) == q.amount, "atomic checkout");
    }

    function _payment(bytes32 inv, address buyer, address seller, uint256 amount, uint256 nonce)
        internal
        returns (bytes32)
    {
        return payments.createPayment(inv, buyer, seller, ASSET, 100, ASSET, amount, bytes32(0), nonce);
    }

    function _settle(bytes32 id, bytes32 inv, uint256 amount) internal {
        payments.recordFinalized(id, inv, keccak256("receipt"), ASSET, amount, 0);
        payments.recordSettled(id);
    }

    function _ready() internal returns (bytes32 id) {
        id = _checkout(invoiceId, 1);
    }

    function _deliverRefund(bytes32 id, uint256 amount) private {
        vm.deal(address(this), amount);
        refunds.fundAuthorizedRefund{value: amount}(id, ASSET, amount);
        refunds.executeFundedRefund(keccak256("refund"), id, ASSET, BUYER, amount, amount, bytes32(0));
    }

    function testCanonicalPaymentAndFullRefundReleaseStock() public {
        bytes32 id = _ready();
        vm.prank(address(0x123));
        reporter.reportPayment(ORDER, id);
        require(orders.orderStatus(ORDER) == OrderRegistry420.Status.PAID, "paid");
        payments.applyRefund(id, 100, true);
        vm.expectRevert();
        reporter.reportRefund(ORDER);
        require(orders.orderStatus(ORDER) == OrderRegistry420.Status.PAID, "authorization did not return assets");
        _deliverRefund(id, 100);
        reporter.reportRefund(ORDER);
        require(orders.orderStatus(ORDER) == OrderRegistry420.Status.REFUNDED, "refund");
        require(inventory.available(LISTING) == 5 && inventory.conserved(LISTING), "stock");
    }

    function testPartialRefundNeverReleasesStock() public {
        bytes32 id = _ready();
        reporter.reportPayment(ORDER, id);
        payments.applyRefund(id, 40, false);
        vm.expectRevert();
        reporter.reportRefund(ORDER);
        require(inventory.available(LISTING) == 4 && inventory.conserved(LISTING), "stock");
        payments.applyRefund(id, 60, true);
        _deliverRefund(id, 100);
        reporter.reportRefund(ORDER);
    }

    function testRejectUnfinalizedPayment() public {
        bytes32 id = _payment(keccak256("unrelated"), BUYER, SELLER, 100, 1);
        vm.expectRevert(); reporter.reportPayment(ORDER, id);
    }

    function testRejectFinalizedButUnsettledPayment() public {
        bytes32 inv = keccak256("unrelated");
        bytes32 id = _payment(inv, BUYER, SELLER, 100, 1);
        payments.recordFinalized(id, inv, keccak256("receipt"), ASSET, 100, 0);
        vm.expectRevert(); reporter.reportPayment(ORDER, id);
    }

    function testRejectUnpaidInvoice() public {
        vm.expectRevert(); invoices.markPaid(invoiceId, 100);
        vm.expectRevert(); reporter.reconcilePayment(ORDER);
        require(invoices.paidAmount(invoiceId)==0 && inventory.available(LISTING)==4);
    }

    function testRejectWrongBuyer() public {
        vm.expectRevert(); quotes.quoteNative(invoiceId, address(0xBAD), 1, uint64(block.timestamp));
    }

    function testRejectWrongMerchant() public {
        bytes32 inv = _newOrder(keccak256("wrong merchant"));
        InvoiceRegistry420.Invoice memory i = _terms(100);
        i.merchant = address(0xBAD);
        vm.prank(i.merchant); vm.expectRevert(); invoices.createInvoice(inv, i);
    }

    function testRejectWrongAmount() public {
        bytes32 inv = _newOrder(keccak256("wrong amount"));
        vm.expectRevert(); _publish(inv, _terms(99));
        uint64 at = uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q = quotes.quoteNative(invoiceId, BUYER, 1, at);
        vm.prank(BUYER); vm.expectRevert(); router.payNativeInvoice{value:99}(invoiceId,1,at,q.quoteId);
        require(PAYOUT.balance==0 && BUYER.balance==1000);
    }

    function testRejectWrongInvoice() public {
        bytes32 inv = keccak256("wrong");
        _publish(inv,_terms(100));
        bytes32 id = _checkout(inv,1);
        vm.expectRevert(); reporter.reportPayment(ORDER,id);
    }

    function testRevokedReporterRollsBackReplayState() public {
        bytes32 id = _ready();
        policy.setSettlementAdapter(ADAPTER, address(reporter), PAY_SERVICE, bytes32(0), false);
        vm.expectRevert();
        reporter.reportPayment(ORDER, id);
        require(reporter.orderPayment(ORDER) == bytes32(0) && reporter.paymentOrder(id) == bytes32(0), "rollback");
        policy.setSettlementAdapter(ADAPTER, address(reporter), PAY_SERVICE, bytes32(0), true);
        reporter.reportPayment(ORDER, id);
    }

    function testDuplicatePaymentAndRefundRejected() public {
        bytes32 id = _ready();
        reporter.reportPayment(ORDER, id);
        vm.expectRevert();
        reporter.reportPayment(ORDER, id);
        payments.applyRefund(id, 100, true);
        _deliverRefund(id, 100);
        reporter.reportRefund(ORDER);
        vm.expectRevert();
        reporter.reportRefund(ORDER);
    }

    function testCancelledOrderRejectsPayment() public {
        uint64 at=uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q=quotes.quoteNative(invoiceId,BUYER,1,at);
        vm.prank(BUYER); orders.cancelOrder(ORDER);
        vm.prank(BUYER); vm.expectRevert(); router.payNativeInvoice{value:100}(invoiceId,1,at,q.quoteId);
        require(invoices.closed(invoiceId)&&invoices.paidAmount(invoiceId)==0&&inventory.available(LISTING)==5&&PAYOUT.balance==0);
        vm.expectRevert(); reporter.reconcilePayment(ORDER);
    }

    function testInactiveMerchantRejectsPaymentButAllowsRefund() public {
        merchants.setStatus(MERCHANT, MerchantRegistry420.Status.REGISTERED, false);
        vm.expectRevert(); quotes.quoteNative(invoiceId,BUYER,1,uint64(block.timestamp));
        merchants.setStatus(MERCHANT, MerchantRegistry420.Status.REGISTERED, true);
        bytes32 id = _ready();
        merchants.setStatus(MERCHANT, MerchantRegistry420.Status.REGISTERED, false);
        // A completed real payment must remain recoverable after merchant suspension.
        reporter.reconcilePayment(ORDER);
        payments.applyRefund(id,100,true); _deliverRefund(id,100); reporter.reportRefund(ORDER);
    }

    function testChainMismatchRejected() public {
        bytes32 id = _ready();
        vm.chainId(block.chainid + 1);
        vm.expectRevert();
        reporter.reportPayment(ORDER, id);
    }

    function testRefundBeforePaymentRejected() public {
        vm.expectRevert();
        reporter.reportRefund(ORDER);
    }

    function testCompletedOrderCannotReleaseStock() public {
        bytes32 id = _ready();
        reporter.reportPayment(ORDER, id);
        vm.prank(SELLER);
        orders.recordFulfillment(ORDER, keccak256("fulfilment"));
        vm.prank(BUYER);
        orders.completeOrder(ORDER);
        payments.applyRefund(id, 100, true);
        _deliverRefund(id, 100);
        vm.expectRevert();
        reporter.reportRefund(ORDER);
        require(inventory.available(LISTING) == 4 && inventory.conserved(LISTING), "sold stock");
    }

    function _alternateInvoice(InvoiceRegistry420.Invoice memory i) internal {
        bytes32 inv = _newOrder(keccak256("invalid invoice"));
        vm.expectRevert(); _publish(inv,i);
    }

    function testRejectFastAcceptance() public {
        InvoiceRegistry420.Invoice memory i = _terms(100);
        i.acceptance = InvoiceRegistry420.Acceptance.FAST;
        _alternateInvoice(i);
    }

    function testRejectMultiUseInvoice() public {
        InvoiceRegistry420.Invoice memory i = _terms(100);
        i.mode = InvoiceRegistry420.Mode.MULTI_USE;
        _alternateInvoice(i);
    }

    function testRejectPartialInvoiceMode() public {
        InvoiceRegistry420.Invoice memory i = _terms(100);
        i.mode = InvoiceRegistry420.Mode.PARTIAL_PAYMENT; i.partialPayments = true;
        _alternateInvoice(i);
    }

    function testRejectForeignCurrencyInvoice() public {
        InvoiceRegistry420.Invoice memory i = _terms(100);
        i.currency = bytes3("CAD");
        _alternateInvoice(i);
    }

    function testRejectMissingReceipt() public {
        bytes32 inv=keccak256("wrong receipt");
        bytes32 id=_payment(inv,BUYER,SELLER,100,1);
        payments.recordFinalized(id,inv,bytes32(0),ASSET,100,0); payments.recordSettled(id);
        vm.expectRevert(); reporter.reportPayment(ORDER,id);
    }

    function testTipsMustAlsoBeFullyRefunded() public {
        bytes32 other=keccak256("tip order");
        bytes32 inv=_newOrder(other);
        InvoiceRegistry420.Invoice memory i=_terms(100);
        i.tipPolicyHash=quotes.tipCommitment(PAYOUT,10); _publish(inv,i);
        CanonicalPayQuote420.NativePolicy memory terms;
        terms.recipients=new address[](1); terms.recipients[0]=PAYOUT;
        terms.bps=new uint16[](1); terms.bps[0]=10000;
        terms.tipRecipient=PAYOUT; terms.tipMaximum=10; terms.tip=10;
        uint64 at=uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q=quotes.quoteNativePolicy(inv,BUYER,1,at,terms);
        vm.prank(BUYER); bytes32 id=router.payNativeInvoiceWithPolicy{value:110}(inv,1,at,q.quoteId,terms);
        require(PAYOUT.balance==110 && BUYER.balance==890);
        reporter.reportPayment(other,id); payments.applyRefund(id,100,false);
        vm.expectRevert(); reporter.reportRefund(other);
        payments.applyRefund(id,10,true); _deliverRefund(id,110);
        reporter.reportRefund(other); require(BUYER.balance==1000);
    }

    function testUnknownOrderAndEOADependencyRejected() public {
        vm.expectRevert();
        reporter.invoiceIdForOrder(keccak256("unknown"));
        vm.expectRevert();
        new MarketPaySettlementAdapter420(BUYER, address(payments), address(invoices), address(merchants));
    }

    function testSecondPaymentCannotReplaceBinding() public {
        bytes32 id=_ready(); reporter.reportPayment(ORDER,id);
        vm.expectRevert(); quotes.quoteNative(invoiceId,BUYER,2,uint64(block.timestamp));
        require(reporter.reconcilePayment(ORDER)==id && PAYOUT.balance==100);
    }

    function testWrongSettlementAssetRejected() public {
        vm.expectRevert(); invoices.validateGuardedCheckout(invoiceId,BUYER,address(0x421),100);
    }

    function testSwapInputCanDifferFromPinnedSettlementOutput() public {
        // Unbacked legacy conversion records cannot substitute for atomic Pay checkout.
        vm.expectRevert(); payments.createPayment(invoiceId,BUYER,SELLER,address(0xCA420),250,ASSET,100,keccak256("quote"),1);
        require(inventory.available(LISTING)==4);
    }

    function testOtherOrderCannotReusePayment() public {
        bytes32 id = _ready();
        bytes32 other = keccak256("other-order");
        vm.prank(BUYER);
        orders.createOrder(other, LISTING, 1, 1, ASSET, 100);
        vm.expectRevert();
        reporter.reportPayment(other, id);
        reporter.reportPayment(ORDER, id);
        vm.expectRevert();
        reporter.reportPayment(other, id);
    }

    function testDisputedOrderRefundsAndRevocationRollsBackRefundFlag() public {
        bytes32 id = _ready();
        reporter.reportPayment(ORDER, id);
        vm.prank(BUYER);
        orders.disputeOrder(ORDER, keccak256("dispute"));
        payments.applyRefund(id, 100, true);
        _deliverRefund(id, 100);
        policy.setSettlementAdapter(ADAPTER, address(reporter), PAY_SERVICE, bytes32(0), false);
        vm.expectRevert();
        reporter.reportRefund(ORDER);
        require(!reporter.refundReported(ORDER), "rollback");
        policy.setSettlementAdapter(ADAPTER, address(reporter), PAY_SERVICE, bytes32(0), true);
        reporter.reportRefund(ORDER);
        require(inventory.conserved(LISTING), "stock");
    }

    function testFuzzPartialRefundConservesReservation(uint8 value) public {
        uint256 amount = 1 + uint256(value) % 99;
        bytes32 id = _ready();
        reporter.reportPayment(ORDER, id);
        payments.applyRefund(id, amount, false);
        vm.expectRevert();
        reporter.reportRefund(ORDER);
        require(inventory.available(LISTING) == 4 && inventory.conserved(LISTING), "partial stock");
        payments.applyRefund(id, 100 - amount, true);
        _deliverRefund(id, 100);
        reporter.reportRefund(ORDER);
        require(inventory.available(LISTING) == 5 && inventory.conserved(LISTING), "full stock");
    }

    function testSettledBeforeReportCannotCancelAndPermissionlessRecovery() public {
        bytes32 id=_ready();
        vm.prank(BUYER); vm.expectRevert(); orders.cancelOrder(ORDER);
        vm.prank(SELLER); vm.expectRevert(); orders.cancelOrder(ORDER);
        vm.prank(SELLER); listings.cancelListing(LISTING);
        bytes32[] memory batch=new bytes32[](1); batch[0]=ORDER;
        vm.prank(SELLER); vm.expectRevert(); orders.cancelUnpaidOrders(LISTING,batch);
        require(inventory.available(LISTING)==4 && orders.orderStatus(ORDER)==OrderRegistry420.Status.CREATED);
        vm.prank(address(0xABC)); require(reporter.reconcilePayment(ORDER)==id);
        require(reporter.reconcilePayment(ORDER)==id && orders.orderStatus(ORDER)==OrderRegistry420.Status.PAID);
        require(PAYOUT.balance==100 && BUYER.balance==900);
    }
    function testCancellationBeforeInvoicePublicationTombstonesIdentity() public {
        bytes32 other=keccak256("before invoice");
        bytes32 inv=_newOrder(other);
        vm.prank(SELLER); orders.cancelOrder(other);
        vm.expectRevert(); _publish(inv,_terms(100));
        require(invoices.closed(inv) && inventory.available(LISTING)==4);
    }
    function testRefundBeforeFirstReportAndBeforeFulfillment() public {
        bytes32 id=_ready();
        payments.applyRefund(id,100,true);
        vm.expectRevert(); reporter.reconcilePayment(ORDER);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.CREATED && inventory.available(LISTING)==4);
        _deliverRefund(id,100);
        reporter.reconcilePayment(ORDER);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.REFUNDED && inventory.available(LISTING)==5 && BUYER.balance==1000);
    }
    function testRefundBeforeCompletionBlocksStockConsumption() public {
        bytes32 id=_ready(); reporter.reconcilePayment(ORDER);
        vm.prank(SELLER); orders.recordFulfillment(ORDER,keccak256("fulfill"));
        payments.applyRefund(id,100,true);
        vm.prank(BUYER); vm.expectRevert(); orders.completeOrder(ORDER);
        _deliverRefund(id,100); reporter.reconcilePayment(ORDER);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.REFUNDED && inventory.available(LISTING)==5);
    }
    function testReplacedReporterCannotSettlePinnedOrder() public {
        bytes32 id=_ready();
        policy.setSettlementAdapter(ADAPTER,address(0xBAD),PAY_SERVICE,bytes32(0),true);
        vm.prank(address(0xBAD)); vm.expectRevert(); orders.recordPayment(ORDER,id);
        vm.expectRevert(); reporter.reconcilePayment(ORDER);
        policy.setSettlementAdapter(ADAPTER,address(reporter),PAY_SERVICE,bytes32(0),true);
        reporter.reconcilePayment(ORDER);
    }
    function testRevokedPayGuardBlocksCheckoutAndRecoveryUntilRestored() public {
        uint64 at=uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q=quotes.quoteNative(invoiceId,BUYER,1,at);
        invoices.setInvoiceGuard(address(reporter),false);
        vm.prank(BUYER); vm.expectRevert(); router.payNativeInvoice{value:100}(invoiceId,1,at,q.quoteId);
        require(PAYOUT.balance==0 && BUYER.balance==1000 && !invoices.closed(invoiceId));
        invoices.setInvoiceGuard(address(reporter),true);
        bytes32 id=_ready();
        env.registry().setCodeHash(PayIds420.PAYMENT_ROUTER,bytes32(uint256(1)));
        vm.expectRevert(); reporter.reconcilePayment(ORDER);
        env.registry().setCodeHash(PayIds420.PAYMENT_ROUTER,address(router).codehash);
        require(reporter.reconcilePayment(ORDER)==id);
    }
    function testLegacyRegistrationCannotPayGuardedInvoice() public {
        vm.prank(BUYER); vm.expectRevert(); payments.createPayment(invoiceId,BUYER,SELLER,ASSET,100,ASSET,100,bytes32(0),1);
        vm.expectRevert(); invoices.markPaid(invoiceId,100);
        require(invoices.paidAmount(invoiceId)==0 && PAYOUT.balance==0);
    }
    function testPayoutChangesInvalidateQuoteAndNoFundsMove() public {
        uint64 at=uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q=quotes.quoteNative(invoiceId,BUYER,1,at);
        vm.prank(SELLER); merchants.schedulePayout(MERCHANT,address(0xABCD),bytes32(0),at);
        vm.prank(BUYER); vm.expectRevert(); router.payNativeInvoice{value:100}(invoiceId,1,at,q.quoteId);
        require(BUYER.balance==1000 && PAYOUT.balance==0 && address(0xABCD).balance==0 && !invoices.closed(invoiceId));
    }
}
