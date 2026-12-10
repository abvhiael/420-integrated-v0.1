// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import {BetTestFundingAuthority420} from "../src/bet/BetTestFundingAuthority420.sol";
import {BankrollVault420} from "../src/bet/BankrollVault420.sol";
import {BetAuthorization420} from "../src/bet/BetAuthorization420.sol";
import {BetIds420} from "../src/bet/BetIds420.sol";
import {VaultAccounting420} from "../src/bet/VaultAccounting420.sol";
import {WithdrawalQueue420} from "../src/bet/WithdrawalQueue420.sol";
import {CapabilityRegistry420} from "../src/system/CapabilityRegistry420.sol";

interface VmTestFunding420 {
    function deal(address, uint256) external;
    function prank(address) external;
    function warp(uint256) external;
    function expectRevert(bytes4) external;
}

contract BetTestFundingAuthority420Test {
    VmTestFunding420 constant vm = VmTestFunding420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant SOURCE = address(0x1001);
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
        (bytes32 id, uint256 assets) = adapter.requestRefund(INITIAL, SOURCE);
        require(assets == INITIAL && adapter.pendingRefund(id), "refund queue");
        vm.warp(block.timestamp + 1 days);
        require(adapter.claimRefund(id, SOURCE) == INITIAL, "refund amount");
        require(SOURCE.balance == beforeSource && address(vault).balance == 0, "refund conservation");
        require(vault.totalShares() == 0 && accounting.getVault(VAULT).totalAssets == 0, "terminal accounting");
        require(adapter.funded() == INITIAL && !adapter.pendingRefund(id), "cap must not replenish");
        vm.expectRevert(BetTestFundingAuthority420.InvalidFunding.selector);
        adapter.claimRefund(id, SOURCE);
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
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.requestRefund(INITIAL, WRONG);
        vm.prank(SOURCE);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.requestRefund(INITIAL, SOURCE);
        (bytes32 id,) = adapter.requestRefund(INITIAL, SOURCE);
        vm.warp(block.timestamp + 1 days);
        vm.expectRevert(BetTestFundingAuthority420.Unauthorized.selector);
        adapter.claimRefund(id, WRONG);
        require(adapter.pendingRefund(id), "refund lost");
        adapter.claimRefund(id, SOURCE);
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
}
