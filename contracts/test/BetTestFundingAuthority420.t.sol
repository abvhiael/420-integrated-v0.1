// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import {BetTestFundingAuthority420} from "../src/bet/BetTestFundingAuthority420.sol";
import {BankrollVault420} from "../src/bet/BankrollVault420.sol";
import {BetAuthorization420} from "../src/bet/BetAuthorization420.sol";
import {BetIds420} from "../src/bet/BetIds420.sol";
import {VaultAccounting420} from "../src/bet/VaultAccounting420.sol";
import {WithdrawalQueue420} from "../src/bet/WithdrawalQueue420.sol";
import {CapabilityRegistry420} from "../src/system/CapabilityRegistry420.sol";

import {RiskManager420} from "../src/bet/RiskManager420.sol";
import {BetProfileRegistry420} from "../src/bet/BetProfileRegistry420.sol";

import {BetProfitAccounting420} from "../src/bet/BetProfitAccounting420.sol";

interface VmTestFunding420 {
    function deal(address, uint256) external;
    function prank(address) external;
    function warp(uint256) external;
    function expectRevert(bytes4) external;
}

contract BetTestFundingAuthority420Test {
    VmTestFunding420 constant vm = VmTestFunding420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant SOURCE = address(0x1001);
    address constant CUSTODY = address(0x1003);
    address constant ROUTER = address(0x1004);
    address constant PLAYER = address(0x1005);
    bytes32 constant PROFILE = keccak256("funding-risk");
    bytes32 constant GAME = keccak256("funding-game");
    address constant WRONG = address(0x1002);
    bytes32 constant VAULT = keccak256("test-funding-vault");
    bytes32 constant FIRST = keccak256("first-tranche");
    bytes32 constant SECOND = keccak256("second-tranche");
    uint128 constant CAP = 1_000_000 ether;
    uint256 constant INITIAL = 100_000 ether;
    CapabilityRegistry420 caps;
    BetAuthorization420 auth;
    VaultAccounting420 accounting;
    BankrollVault420 vault;
    BetTestFundingAuthority420 adapter;
    uint256 nonce;

    function setUp() public {
        vm.warp(1000);
        caps = new CapabilityRegistry420();
        caps.registerProtocolComponent(BetIds420.COMPONENT_BET, address(this));
        auth = new BetAuthorization420(address(caps));
        accounting = new VaultAccounting420(address(auth));
        WithdrawalQueue420 queue = new WithdrawalQueue420(address(auth));
        vault = new BankrollVault420(VAULT, address(0), address(auth), address(accounting), address(queue), 1 days);
        _grant(address(this), BetIds420.ACTION_VAULT_REGISTER);
        accounting.registerVault(VAULT, address(0));
        adapter = new BetTestFundingAuthority420(_mandate());
        _grant(address(this), adapter.APPROVE_ACTION());
        _grant(SOURCE, adapter.FUND_ACTION());
        _grant(CUSTODY, adapter.REFUND_ACTION());
        _grant(address(adapter), BetIds420.ACTION_LP_DEPOSIT);
        _grant(address(adapter), BetIds420.ACTION_LP_REQUEST_WITHDRAWAL);
        _grant(address(adapter), BetIds420.ACTION_LP_CLAIM_WITHDRAWAL);
        _grant(address(vault), BetIds420.ACTION_VAULT_RECORD_DEPOSIT);
        _grant(address(vault), BetIds420.ACTION_VAULT_QUEUE_WITHDRAWAL);
        _grant(address(vault), BetIds420.ACTION_VAULT_CLAIM_WITHDRAWAL);
        vm.deal(SOURCE, uint256(CAP) + INITIAL);
        vm.deal(WRONG, INITIAL);
    }

    function _mandate() private view returns (BetTestFundingAuthority420.Mandate memory) {
        return BetTestFundingAuthority420.Mandate({
            chainId: block.chainid,
            approver: address(this),
            source: SOURCE,
            custodyAuthority: CUSTODY,
            asset: address(0),
            precision: 18,
            cap: CAP,
            vault: address(vault),
            fundingBeneficiary: address(0),
            refundBeneficiary: SOURCE,
            approvalReference: keccak256("420/BET/TESTNET/FUNDING/RESOLUTION/001/2026-12-09/NATIVE/18/1000000/100000")
        });
    }

    function _grant(address who, bytes32 action) private {
        caps.createGrant(keccak256(abi.encode(++nonce)), who, BetIds420.COMPONENT_BET, action,
            auth.scopeForVault(VAULT), CAP, 0, 0, 0, 0);
    }

    function _approve() private { adapter.approve(adapter.mandateDigest()); }

    function _fund(bytes32 id, uint256 amount) private {
        vm.prank(SOURCE);
        adapter.fund{value: amount}(id, address(0), address(vault), address(adapter), amount);
    }

    function _request(uint256 shares) private returns (bytes32, uint256) {
        vm.prank(CUSTODY);
        return adapter.requestRefund(shares, SOURCE);
    }

    function _claim(bytes32 id) private returns (uint256) {
        vm.prank(CUSTODY);
        return adapter.claimRefund(id, SOURCE);
    }

    function _assertEmpty() private view {
        require(adapter.funded() == 0 && !adapter.consumed(FIRST), "mandate state changed");
        require(vault.totalShares() == 0 && address(vault).balance == 0, "custody changed");
        require(accounting.getVault(VAULT).totalAssets == 0, "accounting changed");
    }

    function testNativeFundingAndRefund() public {
        _approve();
        uint256 beforeSource = SOURCE.balance;
        _fund(FIRST, INITIAL);
        require(adapter.funded() == INITIAL && adapter.consumed(FIRST), "funding not recorded");
        require(vault.shareBalance(address(adapter)) == INITIAL && address(vault).balance == INITIAL, "custody");
        require(accounting.getVault(VAULT).totalAssets == INITIAL, "accounting");
        (bytes32 id, uint256 assets) = _request(INITIAL);
        require(assets == INITIAL && adapter.pendingRefund(id), "refund queue");
        vm.warp(block.timestamp + 1 days);
        require(_claim(id) == INITIAL, "refund amount");
        require(SOURCE.balance == beforeSource && address(vault).balance == 0, "refund conservation");
        require(vault.totalShares() == 0 && accounting.getVault(VAULT).totalAssets == 0, "terminal accounting");
        require(adapter.funded() == INITIAL && !adapter.pendingRefund(id), "cap must not replenish");
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        _claim(id);
    }

    function testCapAndReplay() public {
        _approve();
        _fund(FIRST, INITIAL);
        vm.expectRevert(BetTestFundingAuthority420.Replay.selector);
        _fund(FIRST, INITIAL);
        vm.expectRevert(BetTestFundingAuthority420.CapExceeded.selector);
        _fund(SECOND, CAP - INITIAL + 1);
        require(!adapter.consumed(SECOND) && adapter.funded() == INITIAL, "failed funding changed state");
        _fund(SECOND, CAP - INITIAL);
        require(adapter.funded() == CAP && address(vault).balance == CAP, "cap boundary");
        vm.expectRevert(BetTestFundingAuthority420.CapExceeded.selector);
        _fund(keccak256("third"), 1);
    }

    function testRejectUnapprovedAndWrongSource() public {
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        _fund(FIRST, INITIAL);
        _approve();
        vm.prank(WRONG);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.fund{value: INITIAL}(FIRST, address(0), address(vault), address(adapter), INITIAL);
        _assertEmpty();
    }

    function testRejectWrongAssetDestinationBeneficiary() public {
        _approve();
        vm.prank(SOURCE);
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        adapter.fund{value: INITIAL}(FIRST, WRONG, address(vault), address(adapter), INITIAL);
        vm.prank(SOURCE);
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        adapter.fund{value: INITIAL}(FIRST, address(0), WRONG, address(adapter), INITIAL);
        vm.prank(SOURCE);
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        adapter.fund{value: INITIAL}(FIRST, address(0), address(vault), WRONG, INITIAL);
        _assertEmpty();
    }

    function testRejectWrongInitialTrancheAndValue() public {
        _approve();
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        _fund(FIRST, INITIAL - 1);
        vm.prank(SOURCE);
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        adapter.fund{value: INITIAL - 1}(FIRST, address(0), address(vault), address(adapter), INITIAL);
        _assertEmpty();
    }

    function testRejectWrongRefundBeneficiaryAndCaller() public {
        _approve();
        _fund(FIRST, INITIAL);
        vm.prank(CUSTODY);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.requestRefund(INITIAL, WRONG);
        vm.prank(SOURCE);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.requestRefund(INITIAL, SOURCE);
        (bytes32 id,) = _request(INITIAL);
        vm.warp(block.timestamp + 1 days);
        vm.prank(CUSTODY);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.claimRefund(id, WRONG);
        require(adapter.pendingRefund(id), "refund lost");
        _claim(id);
    }

    function testRejectWrongResolutionPrecisionAndCap() public {
        BetTestFundingAuthority420.Mandate memory m = _mandate();
        m.precision = 6;
        vm.expectRevert(BetTestFundingAuthority420.InvalidMandate.selector);
        new BetTestFundingAuthority420(m);
        m = _mandate();
        m.cap = CAP + 1;
        vm.expectRevert(BetTestFundingAuthority420.InvalidMandate.selector);
        new BetTestFundingAuthority420(m);
        m = _mandate();
        m.approvalReference = keccak256("420/BET/GENESIS/CAPITALIZATION/V1");
        vm.expectRevert(BetTestFundingAuthority420.InvalidMandate.selector);
        new BetTestFundingAuthority420(m);
        m = _mandate();
        m.asset = WRONG;
        vm.expectRevert(BetTestFundingAuthority420.InvalidMandate.selector);
        new BetTestFundingAuthority420(m);
    }

    function testRejectWrongApprovalAndRevocation() public {
        bytes32 digest = adapter.mandateDigest();
        vm.prank(SOURCE);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.approve(digest);
        vm.expectRevert(BetTestFundingAuthority420.InvalidMandate.selector);
        adapter.approve(bytes32(uint256(1)));
        _approve();
        adapter.revoke();
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        _fund(FIRST, INITIAL);
        _assertEmpty();
    }

    function testDistinctRolesAndCrossRoleDenial() public {
        BetTestFundingAuthority420.Mandate memory m = _mandate();
        m.custodyAuthority = SOURCE;
        vm.expectRevert(BetTestFundingAuthority420.InvalidMandate.selector);
        new BetTestFundingAuthority420(m);
        m.custodyAuthority = address(this);
        vm.expectRevert(BetTestFundingAuthority420.InvalidMandate.selector);
        new BetTestFundingAuthority420(m);
        bytes32 digest = adapter.mandateDigest();
        vm.prank(CUSTODY);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.approve(digest);
        _approve();
        _fund(FIRST, INITIAL);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.requestRefund(INITIAL, SOURCE);
        vm.prank(CUSTODY);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.revoke();
        vm.deal(CUSTODY, INITIAL);
        vm.prank(CUSTODY);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.fund{value: INITIAL}(SECOND, address(0), address(vault), address(adapter), INITIAL);
        (bytes32 id,) = _request(INITIAL);
        adapter.revoke();
        vm.warp(block.timestamp + 1 days);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.claimRefund(id, SOURCE);
        require(_claim(id) == INITIAL, "revocation stranded refund");
    }

    function testRoleRequiresExactVaultGrant() public {
        BetTestFundingAuthority420.Mandate memory m = _mandate();
        m.custodyAuthority = WRONG;
        BetTestFundingAuthority420 other = new BetTestFundingAuthority420(m);
        bytes32 digest = other.mandateDigest();
        other.approve(digest);
        caps.createGrant(keccak256(abi.encode(++nonce)), WRONG, BetIds420.COMPONENT_BET,
            other.REFUND_ACTION(), auth.scopeForVault(keccak256("other-vault")), CAP, 0, 0, 0, 0);
        vm.prank(WRONG);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        other.requestRefund(1, SOURCE);
    }

    function testOverlappingExposureWithdrawalsAndRefunds() public {
        _approve();
        _fund(FIRST, INITIAL);
        BetProfileRegistry420 profiles = new BetProfileRegistry420(address(auth));
        RiskManager420 risk = new RiskManager420(address(auth), address(profiles), address(accounting));
        caps.createGrant(keccak256(abi.encode(++nonce)), address(this), BetIds420.COMPONENT_BET,
            BetIds420.ACTION_PROFILE_REGISTER, auth.scopeForProfile(PROFILE), CAP, 0, 0, 0, 0);
        caps.createGrant(keccak256(abi.encode(++nonce)), address(this), BetIds420.COMPONENT_BET,
            BetIds420.ACTION_RISK_CONFIGURE, auth.scopeForProfile(PROFILE), CAP, 0, 0, 0, 0);
        profiles.registerProfile(PROFILE, keccak256("RISK"), keccak256("manifest"), keccak256("artifact"));
        risk.configureProfile(RiskManager420.RiskProfile(PROFILE, 100 ether, 30_100 ether,
            30_000 ether, 60_000 ether, 60_000 ether, 60_000 ether, keccak256("terms"), false));
        _grant(ROUTER, BetIds420.ACTION_RISK_RESERVE);
        _grant(ROUTER, BetIds420.ACTION_RISK_RELEASE);
        _grant(address(risk), BetIds420.ACTION_VAULT_RESERVE_LIABILITY);
        _grant(address(risk), BetIds420.ACTION_VAULT_RELEASE_LIABILITY);
        _grant(address(this), BetIds420.ACTION_VAULT_SET_SAFETY_RESERVE);
        _grant(ROUTER, BetIds420.ACTION_VAULT_ESCROW_STAKE);
        _grant(ROUTER, BetIds420.ACTION_VAULT_SETTLE_WAGER);
        _grant(address(vault), BetIds420.ACTION_VAULT_SETTLE_WAGER);
        accounting.setSafetyReserve(VAULT, 10_000 ether);
        bytes32 a = keccak256("wager-a");
        bytes32 b = keccak256("wager-b");
        vm.deal(ROUTER, 200 ether);
        vm.prank(ROUTER);
        risk.reserveExposure(a, VAULT, GAME, PROFILE, 100 ether, 30_100 ether, bytes32(0));
        vm.prank(ROUTER);
        vault.escrowWagerStakeNative{value:100 ether}(a, PLAYER);
        vm.prank(ROUTER);
        risk.reserveExposure(b, VAULT, GAME, PROFILE, 100 ether, 30_100 ether, bytes32(0));
        vm.prank(ROUTER);
        vault.escrowWagerStakeNative{value:100 ether}(b, PLAYER);
        vm.prank(ROUTER);
        vm.expectRevert(RiskManager420.LimitExceeded.selector);
        risk.reserveExposure(keccak256("over-cap"), VAULT, GAME, PROFILE, 1 ether, 2 ether, bytes32(0));
        vm.expectRevert(BankrollVault420.InsufficientFreeLiquidity.selector);
        _request(30_000 ether + 1);
        (bytes32 id, uint256 assets) = _request(30_000 ether);
        require(assets == 30_000 ether && accounting.availableForNewRisk(VAULT) == 0, "protected balance");
        vm.warp(block.timestamp + 1 days);
        require(_claim(id) == assets, "queued refund failed");
        vm.prank(ROUTER);
        risk.releaseExposure(a);
        vm.prank(ROUTER);
        vault.resolveWager(a, 100 ether);
        vm.prank(ROUTER);
        vault.classifyEqualReturn(a, true);
        vm.prank(ROUTER);
        risk.releaseExposure(b);
        vm.prank(ROUTER);
        vault.resolveWager(b, 30_100 ether);
        require(PLAYER.balance == 30_200 ether && vault.activeWagerStakeEscrow() == 0, "player payout");
        require(address(vault).balance == 40_000 ether, "custody conservation");
        require(accounting.getVault(VAULT).totalAssets == 40_000 ether, "accounting conservation");
        require(accounting.availableForWithdrawal(VAULT) == 30_000 ether, "reserve preserved");
    }

    function testCapitalReceiptsAndOpeningClosingReconciliation() public {
        _approve();
        _fund(FIRST, INITIAL);
        (bytes32 digest, address actor, address beneficiary, uint256 amount, uint256 shares) = adapter.fundingReceipts(FIRST);
        require(digest == adapter.mandateDigest() && actor == SOURCE && beneficiary == address(adapter), "fund provenance");
        require(amount == INITIAL && shares == INITIAL && adapter.fundingReceiptCount() == 1, "fund receipt");
        BetProfitAccounting420 report = new BetProfitAccounting420(address(vault), address(0));
        require(report.report().reconciled && report.report().eligibleRevenue == 0, "opening");
        (bytes32 id,) = _request(40_000 ether);
        _assertCapital(0, 40_000 ether, 60_000 ether);
        vm.warp(block.timestamp + 1 days);
        _claim(id);
        _assertCapital(40_000 ether, 0, 60_000 ether);
        (digest, actor, beneficiary, amount, shares) = adapter.refundReceipts(id);
        require(digest == adapter.mandateDigest() && actor == CUSTODY && beneficiary == SOURCE, "refund provenance");
        require(amount == 40_000 ether && shares == amount && adapter.refundReceiptCount() == 1, "refund receipt");
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        _claim(id);
        require(adapter.refundReceiptCount() == 1 && adapter.refunded() == amount, "duplicate receipt");
        BetProfitAccounting420.Report memory closing = report.report();
        require(closing.reconciled && closing.deposits == INITIAL && closing.withdrawals == amount, "closing");
        require(closing.assets == 60_000 ether && closing.eligibleRevenue == 0, "capital not revenue");
    }

    function _assertCapital(uint256 expectedRefunds, uint256 expectedQueued, uint256 expectedEquity) private view {
        (uint256 deposits, uint256 refunds, uint256 queued, uint256 equity, int256 result, bool reconciled) = adapter.capitalReport();
        require(reconciled && deposits == INITIAL && refunds == expectedRefunds, "capital totals");
        require(queued == expectedQueued && equity == expectedEquity && result == 0, "capital conservation");
    }
}
