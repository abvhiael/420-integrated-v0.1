// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../../src/pay/PaymentRegistry420.sol";
import "../../src/pay/PaymentRouter420.sol";
import "../../src/revenue/DevelopmentCompensationVault420.sol";
import "../../src/revenue/DevelopmentCompensationIds420.sol";
import "../../src/pay/PayIds420.sol";
import "../../src/pay/ReplayDomainIds420.sol";
import "../../src/libraries/AppDependencyIds420.sol";

contract R03CanonicalCompatibilityTest {
    function testR03ActualPaymentIdAndCalldata() public {
        PaymentRegistry420 registry = new PaymentRegistry420(address(this), address(0x434), bytes32(uint256(1)));
        bytes32 invoice = bytes32(uint256(1));
        bytes32 quote = bytes32(uint256(2));
        address payer = address(uint160(500));
        address merchant = address(5);
        address asset = address(6);
        uint256 amount = 100000;
        bytes32 expected = keccak256(abi.encode(keccak256("420/APP/420PAY_PAYMENT_ID"), invoice, payer, merchant, asset, amount, asset, amount, quote, uint256(42)));
        require(registry.derivePaymentId(invoice, payer, merchant, asset, amount, asset, amount, quote, 42) == expected, "id");
        require(uint8(PaymentRegistry420.Status.NONE)==0 && uint8(PaymentRegistry420.Status.SUBMITTED)==1 &&
                uint8(PaymentRegistry420.Status.INCLUDED)==2 && uint8(PaymentRegistry420.Status.CERTIFIED)==3 &&
                uint8(PaymentRegistry420.Status.FINALIZED)==4 && uint8(PaymentRegistry420.Status.SETTLED)==5 &&
                uint8(PaymentRegistry420.Status.REFUNDED)==6 && uint8(PaymentRegistry420.Status.PARTIALLY_REFUNDED)==7 &&
                uint8(PaymentRegistry420.Status.FAILED)==8, "status order");
        address[] memory recipients = new address[](1);
        recipients[0]=merchant;
        uint16[] memory bps=new uint16[](1);
        bps[0]=10000;
        bytes memory callData=abi.encodeCall(PaymentRouter420.executeDirectTokenSplitSettlement,(expected,payer,asset,amount,recipients,bps,uint8(0)));
        require(keccak256(callData)==keccak256(abi.encodePacked(PaymentRouter420.executeDirectTokenSplitSettlement.selector, abi.encode(expected,payer,asset,amount,recipients,bps,uint8(0)))), "abi");
        require(PaymentRouter420.executeDirectTokenSplitSettlement.selector==bytes4(keccak256("executeDirectTokenSplitSettlement(bytes32,address,address,uint256,address[],uint16[],uint8)")), "selector");
        require(PayIds420.PAYMENT_ROUTER==keccak256("420/APP/420PAY/PAYMENT_ROUTER"), "pay component");
        require(AppDependencyIds420.REPLAY_PROTECTION==keccak256("420/APP/REPLAY_PROTECTION"), "replay component");
        require(ReplayDomainIds420.PAY_SETTLEMENT==keccak256("420/PAY/REPLAY/SETTLEMENT/V1"), "replay domain");
    }
    function testR03ActualVaultMathAndDynamicDomains() public {
        DevelopmentCompensationVault420 vault = new DevelopmentCompensationVault420(address(1),address(6));
        require(vault.BPS_DENOMINATOR()==10000 && vault.MAX_COMPENSATION_BPS()==1000, "policy");
        require(vault.expectedCompensation(9,1000)==0 && vault.expectedCompensation(10,1000)==1 &&
          vault.expectedCompensation(512,1000)==51 && vault.expectedCompensation(9999,1000)==999, "rounding");
        bytes32 app=bytes32(uint256(2));bytes32 revenue=bytes32(uint256(3));
        require(vault.contributionId(address(1),app,revenue)==keccak256(abi.encode("420/REVENUE/DEVELOPMENT_COMPENSATION/CONTRIBUTION/V1",address(1),app,revenue)), "id");
        require(DevelopmentCompensationIds420.scopeSource(app)==keccak256(abi.encode("420/REVENUE/DEVELOPMENT_COMPENSATION/SCOPE/SOURCE/V1",app)), "scope");
        require(vault.policyId()==keccak256("420/REVENUE/POLICY/APPLICATION_REVENUE/V1"), "policy id");
        (bool ok,) = address(vault).call(abi.encodeCall(vault.expectedCompensation,(type(uint256).max,uint16(1000))));
        require(!ok,"overflow must revert");
    }
}
