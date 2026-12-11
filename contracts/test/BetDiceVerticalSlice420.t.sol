// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/interfaces/genesis/ICapabilityRegistry420.sol";
import "../src/bet/BankrollVault420.sol";
import "../src/bet/BetAccessPolicy420.sol";
import "../src/bet/BetAuthorization420.sol";
import "../src/bet/BetEconomics420.sol";
import "../src/bet/BetEmergencyState420.sol";
import {Wrapped420} from "../src/exchange/Wrapped420.sol";
import "../src/bet/BetGameRegistry420.sol";
import "../src/bet/BetIds420.sol";
import "../src/bet/BetModuleRegistry420.sol";
import "../src/bet/BetOperatorRegistry420.sol";
import "../src/bet/BetProfileRegistry420.sol";
import "../src/bet/BetRegistry420.sol";
import "../src/bet/BetTypes420.sol";
import "../src/bet/DiceV1420.sol";
import {IRandomnessRouter420} from "../src/interfaces/IRandomnessRouter420.sol";
import {RandomnessIds420} from "../src/randomness/RandomnessIds420.sol";
import "../src/bet/RandomnessRouter420.sol";
import {CanonicalBetFixture} from "../test/helpers/CanonicalBetFixture.sol";
import "../src/bet/RiskManager420.sol";
import "../src/bet/SettlementEngine420.sol";
import "../src/bet/VaultAccounting420.sol";
import "../src/bet/WagerRouter420.sol";
import "../src/bet/WithdrawalQueue420.sol";

interface VmBetDiceVerticalSlice420 {
    function prank(address) external;
    function deal(address, uint256) external;
    function expectRevert(bytes4) external;
    function expectRevert(bytes calldata) external;
    function warp(uint256) external;
}

contract MockCapabilityRegistryBetDiceVerticalSlice420 is ICapabilityRegistry420 {
    mapping(bytes32 => CapabilityGrant) private _grants;
    mapping(bytes32 => bool) private _allowed;

    function setAllowed(address principal, bytes32 componentId, bytes32 capabilityId, bytes32 scopeHash, bool value) external {
        _allowed[keccak256(abi.encode(principal, componentId, capabilityId, scopeHash))] = value;
    }

    function grant(bytes32 grantId) external view returns (CapabilityGrant memory) { return _grants[grantId]; }

    function isAuthorized(address principal, bytes32 componentId, bytes32 capabilityId, bytes32 scopeHash, uint256)
        external view returns (bool)
    {
        return _allowed[keccak256(abi.encode(principal, componentId, capabilityId, scopeHash))];
    }
}

contract MockBetDiceVerticalSliceToken420 {
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;

    function mint(address to, uint256 amount) external { balanceOf[to] += amount; }
    function approve(address spender, uint256 amount) external returns (bool) {
        allowance[msg.sender][spender] = amount;
        return true;
    }
    function transfer(address to, uint256 amount) external returns (bool) {
        if (balanceOf[msg.sender] < amount) return false;
        balanceOf[msg.sender] -= amount;
        balanceOf[to] += amount;
        return true;
    }
    function transferFrom(address from, address to, uint256 amount) external returns (bool) {
        if (balanceOf[from] < amount || allowance[from][msg.sender] < amount) return false;
        allowance[from][msg.sender] -= amount;
        balanceOf[from] -= amount;
        balanceOf[to] += amount;
        return true;
    }
}

contract BetDiceVerticalSlice420Test {
    VmBetDiceVerticalSlice420 constant vm = VmBetDiceVerticalSlice420(address(uint160(uint256(keccak256("hevm cheat code")))));

    address constant ADMIN = address(0xA11CE);
    address constant LP = address(0xB0B);
    address constant PLAYER = address(0xC0FFEE);
    address constant OPERATOR_ACCOUNT = address(0x0B0B);
    address constant RANDOMNESS_PROVIDER = address(0x1111);
    address constant REQUESTER = address(0x2222);
    address constant SETTLER = address(0x3333);

    bytes32 constant VAULT = keccak256("420BET.VAULT.CADC.1");
    bytes32 constant MODULE = keccak256("420BET.MODULE.DICE");
    bytes32 constant MODULE_V1 = keccak256("420BET.MODULE.DICE.V1");
    bytes32 constant GAME = keccak256("420BET.GAME.DICE");
    bytes32 constant GAME_V1 = keccak256("420BET.GAME.DICE.V1");
    bytes32 constant OPERATOR = keccak256("420BET.OPERATOR.1");
    bytes32 constant RANDOMNESS = keccak256("profile/randomness/v1");
    bytes32 constant RISK = keccak256("profile/risk/v1");
    bytes32 constant SETTLEMENT = keccak256("profile/settlement/v1");
    bytes32 constant ACCESS = keccak256("profile/access/v1");
    bytes32 constant RULESET = keccak256("ruleset/dice/v1");
    bytes32 constant FEE_SCHEDULE = keccak256("fees/dice/v1");

    struct Suite {
        bytes32 version;
        address asset;
        MockCapabilityRegistryBetDiceVerticalSlice420 caps;
        BetAuthorization420 auth;
        BetModuleRegistry420 modules;
        BetProfileRegistry420 profiles;
        BetAccessPolicy420 access;
        BetOperatorRegistry420 operators;
        BetGameRegistry420 games;
        VaultAccounting420 accounting;
        WithdrawalQueue420 queue;
        MockBetDiceVerticalSliceToken420 token;
        BankrollVault420 vault;
        BetEconomics420 economics;
        RiskManager420 risk;
        BetRegistry420 registry;
        WagerRouter420 wagerRouter;
        RandomnessRouter420 randomness;
        DiceV1420 dice;
        SettlementEngine420 settlement;
    }

    function _allow(Suite memory s, address principal, bytes32 action, bytes32 scope) private {
        s.caps.setAllowed(principal, BetIds420.COMPONENT_BET, action, scope, true);
    }

    function _deploy(bool canonical) private returns (Suite memory s) {
        return _deploy(canonical, false, address(new MockBetDiceVerticalSliceToken420()));
    }

    function _deploy(bool canonical, bool releaseAsset, address asset) private returns (Suite memory s) {
        s.asset = asset;
        s.version = canonical ? BetIds420.DICE_V2 : GAME_V1;
        s.caps = new MockCapabilityRegistryBetDiceVerticalSlice420();
        s.auth = new BetAuthorization420(address(s.caps));
        s.modules = new BetModuleRegistry420(address(s.auth));
        s.profiles = new BetProfileRegistry420(address(s.auth));
        s.access = new BetAccessPolicy420(address(s.auth), address(s.profiles));
        s.operators = new BetOperatorRegistry420(address(s.auth));
        s.games = new BetGameRegistry420(address(s.auth), address(s.modules), address(s.profiles));
        s.accounting = new VaultAccounting420(address(s.auth));
        s.queue = new WithdrawalQueue420(address(s.auth));
        s.token = MockBetDiceVerticalSliceToken420(asset);
        s.vault = new BankrollVault420(VAULT, s.asset, address(s.auth), address(s.accounting), address(s.queue), 1 days);
        s.economics = new BetEconomics420(address(s.auth), address(s.operators), s.asset);
        s.risk = new RiskManager420(address(s.auth), address(s.profiles), address(s.accounting));
        s.registry = new BetRegistry420(address(s.auth));
        s.wagerRouter = new WagerRouter420(
            address(s.auth), address(s.games), address(s.modules), address(s.operators), address(s.profiles),
            address(s.access), address(s.economics), address(s.risk), address(s.registry), address(s.vault)
        );
        s.randomness = new RandomnessRouter420(address(s.auth), address(s.profiles), address(s.registry));
        s.dice = canonical
            ? new DiceV2420(address(s.registry), address(s.randomness), GAME, s.version, RULESET, 500)
            : new DiceV1420(address(s.registry), address(s.randomness), GAME, s.version, RULESET);
        s.settlement = new SettlementEngine420(
            address(s.auth), address(s.registry), address(s.risk), address(s.vault), address(s.economics)
        );

        _allow(s, ADMIN, BetIds420.ACTION_VAULT_REGISTER, s.auth.scopeForVault(VAULT));
        vm.prank(ADMIN);
        s.accounting.registerVault(VAULT, s.asset);
        _allow(s, address(s.vault), BetIds420.ACTION_VAULT_RECORD_DEPOSIT, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.vault), BetIds420.ACTION_VAULT_SETTLE_WAGER, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.risk), BetIds420.ACTION_VAULT_RESERVE_LIABILITY, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.risk), BetIds420.ACTION_VAULT_RELEASE_LIABILITY, s.auth.scopeForVault(VAULT));

        _seedProfiles(s);
        _seedAccess(s);
        _seedModuleGameOperator(s);
        _seedEconomics(s, releaseAsset);
        _seedRisk(s);
        _seedRandomness(s);
        _seedLiquidity(s, 1_000 ether, releaseAsset);

        _allow(s, address(s.wagerRouter), BetIds420.ACTION_ACCESS_RECORD, s.auth.scopeForProfile(ACCESS));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_ECONOMICS_BIND, s.auth.scopeForGameVersion(s.version));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_VAULT_ESCROW_STAKE, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_RISK_RESERVE, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_WAGER_RECORD, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.settlement), BetIds420.ACTION_RISK_RELEASE, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.settlement), BetIds420.ACTION_VAULT_SETTLE_WAGER, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.settlement), BetIds420.ACTION_ECONOMICS_FINALIZE, s.auth.scopeForGameVersion(s.version));
    }

    function _seedProfiles(Suite memory s) private {
        _registerProfile(s, RANDOMNESS, keccak256("RANDOMNESS"));
        _registerProfile(s, RISK, keccak256("RISK"));
        _registerProfile(s, SETTLEMENT, keccak256("SETTLEMENT"));
        _registerProfile(s, ACCESS, keccak256("ACCESS"));
    }

    function _seedAccess(Suite memory s) private {
        _allow(s, ADMIN, BetIds420.ACTION_ACCESS_CONFIGURE, s.auth.scopeForProfile(ACCESS));
        bytes32[] memory requirements = new bytes32[](0);
        vm.prank(ADMIN);
        s.access.configurePolicy(ACCESS, s.asset, address(0), requirements, 0, 0, 0, keccak256("access-policy"));
    }

    function _seedEconomics(Suite memory s, bool releaseAsset) private {
        _allow(s, ADMIN, BetIds420.ACTION_ECONOMICS_CONFIGURE, s.auth.scopeForGameVersion(s.version));
        vm.prank(ADMIN);
        s.economics.configureFeeSchedule(BetEconomics420.FeeSchedule({
            scheduleId: FEE_SCHEDULE,
            gameVersionId: s.version,
            protocolFeeBps: releaseAsset ? 100 : 0,
            operatorFeeBps: 0,
            protocolRecipient: releaseAsset ? ADMIN : address(0),
            manifestHash: keccak256("fees/dice/v1"),
            exists: false
        }));
    }

    function _registerProfile(Suite memory s, bytes32 id, bytes32 profileType) private {
        _allow(s, ADMIN, BetIds420.ACTION_PROFILE_REGISTER, s.auth.scopeForProfile(id));
        vm.prank(ADMIN);
        s.profiles.registerProfile(id, profileType, keccak256(abi.encode("manifest", id)), keccak256(abi.encode("artifact", id)));
    }

    function _seedModuleGameOperator(Suite memory s) private {
        bytes32 moduleScope = s.auth.scopeForModule(MODULE, MODULE_V1);
        _allow(s, ADMIN, BetIds420.ACTION_MODULE_REGISTER, moduleScope);
        _allow(s, ADMIN, BetIds420.ACTION_MODULE_APPROVE, moduleScope);
        vm.prank(ADMIN);
        s.modules.registerModule(MODULE, MODULE_V1, address(s.dice), keccak256("module-manifest"), keccak256("module-code"));
        vm.prank(ADMIN);
        s.modules.approve(MODULE_V1);

        bytes32 operatorScope = s.auth.scopeForOperator(OPERATOR);
        _allow(s, ADMIN, BetIds420.ACTION_OPERATOR_REGISTER, operatorScope);
        _allow(s, ADMIN, BetIds420.ACTION_OPERATOR_ACTIVATE, operatorScope);
        vm.prank(ADMIN);
        s.operators.registerOperator(OPERATOR, OPERATOR_ACCOUNT, keccak256("operator-manifest"));
        vm.prank(ADMIN);
        s.operators.activate(OPERATOR);

        bytes32 gameScope = s.auth.scopeForGame(GAME, s.version);
        _allow(s, ADMIN, BetIds420.ACTION_GAME_REGISTER, gameScope);
        _allow(s, ADMIN, BetIds420.ACTION_GAME_ACTIVATE, gameScope);
        BetGameRegistry420.GameVersion memory game = BetGameRegistry420.GameVersion({
            gameId: GAME,
            gameVersionId: s.version,
            moduleVersionId: MODULE_V1,
            rulesetId: RULESET,
            randomnessProfileId: RANDOMNESS,
            riskProfileId: RISK,
            settlementProfileId: SETTLEMENT,
            accessPolicyId: ACCESS,
            manifestHash: keccak256("game-manifest"),
            productClass: BetTypes420.ProductClass.CASINO,
            gameMode: BetTypes420.GameMode.INSTANT,
            registeredAt: 0,
            status: BetGameRegistry420.GameStatus.NONE,
            exists: false
        });
        vm.prank(ADMIN);
        s.games.registerGame(game);
        vm.prank(ADMIN);
        s.games.activate(s.version);
        if (s.version == BetIds420.DICE_V2) {
            vm.prank(ADMIN);
            s.settlement.bindDiceWagerRouter(s.wagerRouter);
        }
    }

    function _seedRisk(Suite memory s) private {
        _allow(s, ADMIN, BetIds420.ACTION_RISK_CONFIGURE, s.auth.scopeForProfile(RISK));
        RiskManager420.RiskProfile memory p = RiskManager420.RiskProfile({
            profileId: RISK,
            maxStakePerWager: 200 ether,
            maxGrossPayoutPerWager: 600 ether,
            maxReservedLiabilityPerWager: 500 ether,
            maxReservedLiabilityPerGame: 800 ether,
            maxReservedLiabilityPerVault: 800 ether,
            maxReservedLiabilityPerCorrelationKey: 600 ether,
            manifestHash: keccak256("risk-terms"),
            exists: false
        });
        vm.prank(ADMIN);
        s.risk.configureProfile(p);
    }

    function _seedRandomness(Suite memory s) private {
        _allow(s, ADMIN, BetIds420.ACTION_RANDOMNESS_CONFIGURE, s.auth.scopeForProfile(RANDOMNESS));
        RandomnessRouter420.RandomnessProfile memory p = RandomnessRouter420.RandomnessProfile({
            profileId: RANDOMNESS,
            method: RandomnessRouter420.Method.THRESHOLD_VRF,
            primaryProvider: RANDOMNESS_PROVIDER,
            fallbackProvider: address(0),
            fallbackDelay: 100,
            securityLevelHash: keccak256("security"),
            domainSeparator: keccak256("dice-randomness-domain"),
            manifestHash: keccak256("randomness-manifest"),
            exists: false
        });
        vm.prank(ADMIN);
        s.randomness.configureProfile(p);
        _allow(s, ADMIN, BetIds420.ACTION_RANDOMNESS_CONFIGURE, s.auth.scopeGlobal());
        CanonicalBetFixture.bind(s.randomness, ADMIN, RANDOMNESS, RANDOMNESS_PROVIDER);
    }

    function _seedLiquidity(Suite memory s, uint256 amount, bool releaseAsset) private {
        _allow(s, LP, BetIds420.ACTION_LP_DEPOSIT, s.auth.scopeForVault(VAULT));
        if (releaseAsset) {
            _fundAndApprove(s, LP, address(s.vault), amount);
            vm.prank(LP);
            if (s.asset == address(0)) s.vault.depositNative{value: amount}();
            else s.vault.depositToken(amount);
            return;
        }
        s.token.mint(LP, amount);
        vm.prank(LP);
        s.token.approve(address(s.vault), amount);
        vm.prank(LP);
        s.vault.depositToken(amount);
    }

    function _fundAndApprove(Suite memory s, address owner, address spender, uint256 amount) private {
        vm.deal(owner, amount);
        if (s.asset == address(0)) return;
        vm.prank(owner);
        Wrapped420(payable(s.asset)).deposit{value: amount}();
        vm.prank(owner);
        Wrapped420(payable(s.asset)).approve(spender, amount);
    }

    function _balance(Suite memory s, address account) private view returns (uint256) {
        return s.asset == address(0) ? account.balance : Wrapped420(payable(s.asset)).balanceOf(account);
    }

    function _assertVault(Suite memory s, uint256 assets, uint256 escrow, uint256 reserved, uint256 pending)
        private view
    {
        VaultAccounting420.VaultState memory state = s.accounting.getVault(VAULT);
        require(state.totalAssets == assets, "bankroll assets");
        require(_balance(s, address(s.vault)) == assets + escrow, "vault custody");
        require(s.vault.activeWagerStakeEscrow() == escrow, "aggregate escrow");
        require(state.activeReservedLiability == reserved && s.risk.reservedByVault(VAULT) == reserved, "reserves");
        require(state.pendingWithdrawals == pending, "withdrawal queue");
        require(s.accounting.lpEquity(VAULT) == assets - pending, "LP equity");
        require(s.accounting.availableForWithdrawal(VAULT) == assets - pending - reserved, "free withdrawals");
        require(s.accounting.availableForNewRisk(VAULT) == assets - pending - reserved, "free risk");
    }

    function _bindEmergency(Suite memory s) private returns (BetEmergencyState420 emergency) {
        emergency = new BetEmergencyState420(address(s.auth));
        _allow(s, ADMIN, BetIds420.ACTION_EMERGENCY_SET, s.auth.scopeGlobal());
        vm.prank(ADMIN);
        s.wagerRouter.bindEmergencyState(address(emergency));
        vm.prank(ADMIN);
        s.settlement.bindEmergencyState(address(emergency));
        require(
            address(s.wagerRouter.emergencyState()) == address(emergency)
                && address(s.settlement.emergencyState()) == address(emergency),
            "emergency graph"
        );
    }

    function _halt(Suite memory s, BetEmergencyState420 emergency, BetTypes420.EmergencyDomain domain, bytes32 subject,
        bool halted) private
    {
        _allow(s, ADMIN, BetIds420.ACTION_EMERGENCY_SET, s.auth.scopeForEmergency(domain, subject));
        vm.prank(ADMIN);
        emergency.setEmergency(domain, subject, halted);
    }

    function _placeReleaseWager(
        Suite memory s,
        WagerRouter420.AcceptanceRequest memory request,
        DiceV1420.Params memory params
    ) private returns (bytes32 id) {
        vm.prank(PLAYER);
        uint256 value = s.asset == address(0) ? request.stake : 0;
        (id,) = s.wagerRouter.placeDiceWager{value: value}(request, params);
        _allow(s, address(s.settlement), BetIds420.ACTION_WAGER_SETTLE_RECORD, s.auth.scopeForWager(id));
        require(s.registry.getWager(id).asset == s.asset && s.vault.wagerStakeEscrow(id) == request.stake, "accepted asset");
    }

    function testDiceV2ConcurrentCustodyAndRecoveryNative() public {
        _runConcurrentCustody(address(0));
    }

    function testDiceV2ConcurrentCustodyAndRecoveryWrapped420() public {
        Wrapped420 wrapped = new Wrapped420();
        require(wrapped.decimals() == 18, "wrapped precision");
        _runConcurrentCustody(address(wrapped));
        require(address(wrapped).balance == wrapped.totalSupply(), "wrapped backing");
    }

    function _runConcurrentCustody(address asset) private {
        Suite memory s = _deploy(true, true, asset);
        require(s.wagerRouter.asset() == asset && s.settlement.asset() == asset && s.economics.asset() == asset, "asset graph");
        require(address(s.wagerRouter.economics()) == address(s.economics)
            && address(s.settlement.economics()) == address(s.economics), "economics graph");
        require(address(s.wagerRouter.vault()) == address(s.vault)
            && address(s.settlement.vault()) == address(s.vault)
            && address(s.wagerRouter.riskManager()) == address(s.risk)
            && address(s.settlement.riskManager()) == address(s.risk), "custody graph");
        require(address(s.settlement.diceWagerRouter()) == address(s.wagerRouter)
            && address(s.wagerRouter.diceV2Resolver()) == address(s.dice)
            && address(s.dice.wagerRegistry()) == address(s.registry), "resolver graph");

        BetEmergencyState420 emergency = _bindEmergency(s);
        _allow(s, ADMIN, BetIds420.ACTION_ECONOMICS_FUND, s.auth.scopeForAsset(asset));
        _fundAndApprove(s, ADMIN, address(s.economics), 3 ether);
        vm.prank(ADMIN);
        s.economics.fundFees{value: asset == address(0) ? 3 ether : 0}(3 ether);
        _allow(s, PLAYER, BetIds420.ACTION_PLACE, s.auth.scopeForGame(GAME, s.version));
        _fundAndApprove(s, PLAYER, address(s.vault), 300 ether);

        DiceV1420.Params memory params = DiceV1420.Params({rollUnder: true, threshold: 5000, winGrossPayout: 190 ether});
        WagerRouter420.AcceptanceRequest memory request = WagerRouter420.AcceptanceRequest({
            operatorId: OPERATOR,
            gameVersionId: s.version,
            stake: 100 ether,
            maxGrossPayout: 190 ether,
            paramsHash: s.dice.hashParams(params),
            correlationKey: bytes32(0),
            deadline: uint64(block.timestamp + 1 hours)
        });
        bytes32 first = _placeReleaseWager(s, request, params);
        request.deadline += 2 days;
        bytes32 second = _placeReleaseWager(s, request, params);
        require(first != second, "wager identity reused");
        _assertVault(s, 1_000 ether, 200 ether, 180 ether, 0);
        require(s.economics.feeReserved() == 2 ether && s.economics.feeAvailable() == 1 ether, "fee reservations");

        bytes32 vaultScope = s.auth.scopeForVault(VAULT);
        _allow(s, LP, BetIds420.ACTION_LP_REQUEST_WITHDRAWAL, vaultScope);
        _allow(s, LP, BetIds420.ACTION_LP_CLAIM_WITHDRAWAL, vaultScope);
        _allow(s, address(s.vault), BetIds420.ACTION_VAULT_QUEUE_WITHDRAWAL, vaultScope);
        _allow(s, address(s.vault), BetIds420.ACTION_VAULT_CLAIM_WITHDRAWAL, vaultScope);
        vm.prank(LP);
        (bytes32 withdrawal, uint256 amount) = s.vault.requestWithdrawal(800 ether);
        require(amount == 800 ether, "withdrawal valuation");
        _assertVault(s, 1_000 ether, 200 ether, 180 ether, 800 ether);

        _halt(s, emergency, BetTypes420.EmergencyDomain.NEW_WAGERS, bytes32(0), true);
        _halt(s, emergency, BetTypes420.EmergencyDomain.SETTLEMENT_HOLD, SETTLEMENT, true);
        vm.expectRevert(abi.encodeWithSelector(
            WagerRouter420.EmergencyHalted.selector, BetTypes420.EmergencyDomain.NEW_WAGERS, bytes32(0)
        ));
        vm.prank(PLAYER);
        s.wagerRouter.placeDiceWager{value: asset == address(0) ? 100 ether : 0}(request, params);

        _allow(s, REQUESTER, BetIds420.ACTION_RANDOMNESS_REQUEST, s.auth.scopeForWager(second));
        vm.prank(REQUESTER);
        s.randomness.requestRandomness(second, keccak256("custody-qualification"));
        _allow(s, RANDOMNESS_PROVIDER, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(second));
        CanonicalBetFixture.resolve(s.randomness, RANDOMNESS_PROVIDER, second, keccak256("custody-entropy"));
        _allow(s, SETTLER, BetIds420.ACTION_SETTLE, s.auth.scopeForWager(second));
        vm.expectRevert(abi.encodeWithSelector(
            SettlementEngine420.EmergencyHalted.selector, BetTypes420.EmergencyDomain.SETTLEMENT_HOLD, SETTLEMENT
        ));
        vm.prank(SETTLER);
        s.settlement.settleDice(second, params);
        _assertVault(s, 1_000 ether, 200 ether, 180 ether, 800 ether);

        vm.warp(block.timestamp + 1 days);
        BetTypes420.Settlement memory refund = s.settlement.voidExpired(first);
        require(refund.outcome == BetTypes420.TerminalOutcome.VOID && refund.grossPayout == 100 ether, "stake-only VOID");
        require(_balance(s, PLAYER) == 200 ether && s.vault.wagerStakeEscrow(first) == 0, "refund custody");
        require(s.economics.feeReserved() == 1 ether && s.economics.feeAvailable() == 2 ether, "refunded fee reserve");
        require(keccak256(abi.encode(s.settlement.voidExpired(first))) == keccak256(abi.encode(refund)), "refund retry");
        require(_balance(s, PLAYER) == 200 ether && s.economics.feeAvailable() == 2 ether, "retry transferred assets");
        _assertVault(s, 1_000 ether, 100 ether, 90 ether, 800 ether);

        vm.prank(LP);
        require(s.vault.claimWithdrawal(withdrawal) == 800 ether, "withdrawal amount");
        require(_balance(s, LP) == 800 ether, "withdrawal custody");
        _assertVault(s, 200 ether, 100 ether, 90 ether, 0);

        _halt(s, emergency, BetTypes420.EmergencyDomain.SETTLEMENT_HOLD, SETTLEMENT, false);
        vm.prank(SETTLER);
        BetTypes420.Settlement memory terminal = s.settlement.settleDice(second, params);
        require(terminal.outcome == BetTypes420.TerminalOutcome.WIN
            || terminal.outcome == BetTypes420.TerminalOutcome.LOSS, "normal settlement did not resume");
        vm.prank(SETTLER);
        require(keccak256(abi.encode(s.settlement.settleDice(second, params))) == keccak256(abi.encode(terminal)), "terminal retry");
        require(_balance(s, PLAYER) == 200 ether + terminal.grossPayout, "settlement custody");
        require(s.economics.feeReserved() == 0 && s.economics.feeAvailable() == 2 ether
            && s.economics.feeClaimable(ADMIN) == 1 ether, "terminal fee conservation");
        require(_balance(s, address(s.economics)) == 3 ether, "fee custody");
        _assertVault(s, 300 ether - terminal.grossPayout, 0, 0, 0);

        _halt(s, emergency, BetTypes420.EmergencyDomain.NEW_WAGERS, bytes32(0), false);
        bytes32 resumed = _placeReleaseWager(s, request, params);
        require(resumed != first && resumed != second, "resumed wager identity");
        _assertVault(s, 300 ether - terminal.grossPayout, 100 ether, 90 ether, 0);
    }

    function testDiceEndToEndVerticalSlice() public { _runDice(false); }

    function testDiceV2CanonicalPlacementSettlementAndExpiry() public { _runDice(true); }

    function _runDice(bool canonical) private {
        uint256 stake = 100 ether;
        uint256 winGross = 190 ether;
        Suite memory s = _deploy(canonical);
        DiceV1420.Params memory params = DiceV1420.Params({rollUnder: true, threshold: 5000, winGrossPayout: winGross});

        _allow(s, PLAYER, BetIds420.ACTION_PLACE, s.auth.scopeForGame(GAME, s.version));
        s.token.mint(PLAYER, stake);
        vm.prank(PLAYER);
        s.token.approve(address(s.vault), stake);

        WagerRouter420.AcceptanceRequest memory request = WagerRouter420.AcceptanceRequest({
            operatorId: OPERATOR,
            gameVersionId: s.version,
            stake: stake,
            maxGrossPayout: winGross,
            paramsHash: s.dice.hashParams(params),
            correlationKey: keccak256("dice/e2e"),
            deadline: uint64(block.timestamp + 1 hours)
        });

        if (canonical) {
            vm.expectRevert(WagerRouter420.InvalidRequest.selector);
            vm.prank(PLAYER);
            s.wagerRouter.placeWager(request);
            ++request.maxGrossPayout;
            vm.expectRevert(DiceV1420.InvalidPayout.selector);
            vm.prank(PLAYER);
            s.wagerRouter.placeDiceWager(request, params);
            --request.maxGrossPayout;
        }
        vm.prank(PLAYER);
        (bytes32 wagerId, uint256 reservedLiability) = canonical
            ? s.wagerRouter.placeDiceWager(request, params)
            : s.wagerRouter.placeWager(request);
        require(reservedLiability == winGross - stake, "wrong reserved liability");
        require(s.vault.wagerStakeEscrow(wagerId) == stake, "stake not escrowed");
        require(s.accounting.getVault(VAULT).activeReservedLiability == reservedLiability, "liability not reserved");
        require(s.registry.getWager(wagerId).status == BetTypes420.WagerStatus.ACCEPTED, "wager not accepted");
        require(s.access.policyUsage(ACCESS, PLAYER).stakeUsed == 0, "unbounded profile unexpectedly tracked period");
        BetEconomics420.WagerFeeBinding memory fees = s.economics.getWagerFee(wagerId);
        require(fees.scheduleId == FEE_SCHEDULE && fees.protocolFee == 0 && fees.operatorFee == 0, "fee terms not bound");

        _allow(s, REQUESTER, BetIds420.ACTION_RANDOMNESS_REQUEST, s.auth.scopeForWager(wagerId));
        vm.prank(REQUESTER);
        s.randomness.requestRandomness(wagerId, keccak256("draw-context/dice/v1"));

        _allow(s, RANDOMNESS_PROVIDER, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(wagerId));
        
        bytes32 root = CanonicalBetFixture.resolve(s.randomness, RANDOMNESS_PROVIDER, wagerId, keccak256("dice-e2e-entropy"));
        require(root == s.randomness.rootOf(wagerId), "canonical root mismatch");

        DiceV1420.Result memory result = s.dice.resolve(wagerId, params);
        require(result.randomnessRoot == root, "dice used wrong root");
        require(result.paramsHash == request.paramsHash, "dice params mismatch");
        require(result.roll >= 1 && result.roll <= 10_000, "roll out of range");

        _allow(s, SETTLER, BetIds420.ACTION_SETTLE, s.auth.scopeForWager(wagerId));
        _allow(s, address(s.settlement), BetIds420.ACTION_WAGER_SETTLE_RECORD, s.auth.scopeForWager(wagerId));
        if (canonical) {
            vm.expectRevert(SettlementEngine420.InvalidStatus.selector);
            vm.prank(SETTLER);
            s.settlement.settle(wagerId, result.outcome, result.grossPayout);
            ++params.threshold;
            vm.expectRevert(DiceV1420.ParamsMismatch.selector);
            vm.prank(SETTLER);
            s.settlement.settleDice(wagerId, params);
            --params.threshold;
        }
        vm.prank(SETTLER);
        BetTypes420.Settlement memory finalSettlement = canonical
            ? s.settlement.settleDice(wagerId, params)
            : s.settlement.settle(wagerId, result.outcome, result.grossPayout);

        require(finalSettlement.wagerId == wagerId, "wrong settlement wager");
        require(finalSettlement.outcome == result.outcome, "outcome changed at settlement");
        require(finalSettlement.grossPayout == result.grossPayout, "payout changed at settlement");
        require(s.accounting.getVault(VAULT).activeReservedLiability == 0, "liability not released");
        require(s.vault.wagerStakeEscrow(wagerId) == 0, "stake escrow not cleared");
        require(s.vault.activeWagerStakeEscrow() == 0, "aggregate escrow not cleared");
        require(s.registry.settlementExists(wagerId), "settlement transcript missing");
        require(s.registry.getWager(wagerId).status == BetTypes420.WagerStatus.SETTLED, "wager not terminal");
        require(s.economics.getWagerFee(wagerId).finalized, "fee binding not finalized");

        VaultAccounting420.VaultState memory vaultState = s.accounting.getVault(VAULT);
        if (result.outcome == BetTypes420.TerminalOutcome.WIN) {
            require(result.roll <= params.threshold, "win predicate mismatch");
            require(result.grossPayout == winGross, "wrong win payout");
            require(s.token.balanceOf(PLAYER) == winGross, "winner not paid");
            require(s.token.balanceOf(address(s.vault)) == 1_000 ether + stake - winGross, "win custody mismatch");
            require(vaultState.totalAssets == 1_000 ether - (winGross - stake), "win assets mismatch");
            require(vaultState.realizedPnl == -int256(winGross - stake), "win pnl mismatch");
        } else {
            require(result.outcome == BetTypes420.TerminalOutcome.LOSS, "unexpected outcome");
            require(result.roll > params.threshold, "loss predicate mismatch");
            require(result.grossPayout == 0, "loss payout nonzero");
            require(s.token.balanceOf(PLAYER) == 0, "loser retained stake");
            require(s.token.balanceOf(address(s.vault)) == 1_000 ether + stake, "loss custody mismatch");
            require(vaultState.totalAssets == 1_000 ether + stake, "loss assets mismatch");
            require(vaultState.realizedPnl == int256(stake), "loss pnl mismatch");
        }
        if (canonical) {
            s.token.mint(PLAYER, stake);
            uint256 balanceBefore = s.token.balanceOf(PLAYER);
            vm.prank(PLAYER);
            s.token.approve(address(s.vault), stake);
            vm.prank(PLAYER);
            (bytes32 expired,) = s.wagerRouter.placeDiceWager(request, params);
            _allow(s, address(s.settlement), BetIds420.ACTION_WAGER_SETTLE_RECORD, s.auth.scopeForWager(expired));
            vm.warp(request.deadline);
            BetTypes420.Settlement memory refund = s.settlement.voidExpired(expired);
            require(refund.outcome == BetTypes420.TerminalOutcome.VOID && refund.grossPayout == stake, "wrong expiry refund");
            require(s.token.balanceOf(PLAYER) == balanceBefore, "stake not refunded");
        }
    }

    // Deterministic test-only entropy selection. No production provider, retry or reroll path.
    function _replayEntropy(Suite memory s, bytes32 id, bytes32 context, DiceV1420.Params memory p, bool win)
        private view returns (bytes32 raw, uint16 roll)
    {
        bytes32 requestId = s.randomness.canonicalRequest(id);
        IRandomnessRouter420 canonical = s.randomness.canonicalRouter();
        IRandomnessRouter420.Request memory r = canonical.request(requestId);
        for (uint256 i; i < 256; ++i) {
            raw = bytes32(i + 1);
            bytes32 entropy = keccak256(abi.encode(
                RandomnessIds420.ROOT_TYPEHASH, block.chainid, address(canonical), requestId,
                r.profileId, r.profileRevision, r.primaryRoute, r.primaryRouteRevision, r.primaryMethod, raw
            ));
            bytes32 root = keccak256(abi.encode(
                keccak256("420.BET.RANDOMNESS.ROOT.V2"), block.chainid, address(s.randomness), id,
                s.version, s.dice.hashParams(p), context, RANDOMNESS, uint8(1),
                keccak256("security"), keccak256("dice-randomness-domain"), RANDOMNESS_PROVIDER,
                address(0), uint64(100), uint8(1), entropy
            ));
            roll = uint16(uint256(keccak256(abi.encode(
                keccak256("420.BET.DICE.V1.ROLL"), id, s.version, RULESET, root
            ))) % 10000 + 1);
            if ((p.rollUnder ? roll <= p.threshold : roll > p.threshold) == win) return (raw, roll);
        }
        revert("fixture entropy search exhausted");
    }

    function testFundedDiceOutcomeReplayNative() public {
        _replayFundedDice(address(0));
    }
    function testFundedDiceOutcomeReplayWrapped420() public {
        Wrapped420 wrapped = new Wrapped420();
        _replayFundedDice(address(wrapped));
        require(address(wrapped).balance == wrapped.totalSupply(), "wrapped backing");
    }

    function _replayFundedDice(address asset) private {
        Suite memory s = _deploy(true, true, asset);
        _allow(s, ADMIN, BetIds420.ACTION_ECONOMICS_FUND, s.auth.scopeForAsset(asset));
        _fundAndApprove(s, ADMIN, address(s.economics), 5 ether);
        vm.prank(ADMIN);
        s.economics.fundFees{value: asset == address(0) ? 5 ether : 0}(5 ether);
        _allow(s, PLAYER, BetIds420.ACTION_PLACE, s.auth.scopeForGame(GAME, s.version));
        _fundAndApprove(s, PLAYER, address(s.vault), 500 ether);
        uint256 assets = 1000 ether;
        uint256 player = 500 ether;
        uint256 charged;
        for (uint256 i; i < 5; ++i) {
            bool under = i < 2 || i == 4;
            bool win = i == 0 || i == 2;
            uint16 threshold = under ? 6000 : 4000;
            uint256 gross = uint256(100 ether) * 9500 / 6000;
            DiceV1420.Params memory p = DiceV1420.Params(under, threshold, gross);
            WagerRouter420.AcceptanceRequest memory request = WagerRouter420.AcceptanceRequest({
                operatorId: OPERATOR, gameVersionId: s.version, stake: 100 ether,
                maxGrossPayout: gross, paramsHash: s.dice.hashParams(p), correlationKey: bytes32(0),
                deadline: uint64(block.timestamp + 1 hours)
            });
            require(DiceV2420(address(s.dice)).quoteGross(100 ether, under, threshold) == gross, "independent gross");
            bytes32 id = _placeReleaseWager(s, request, p);
            player -= 100 ether;
            _assertVault(s, assets, 100 ether, gross - 100 ether, 0);
            require(s.economics.feeReserved() == 1 ether && s.economics.feeAvailable() == 4 ether - charged, "fee reservation");
            require(_balance(s, PLAYER) == player, "funded stake");
            BetTypes420.Settlement memory terminal;
            if (i == 4) {
                vm.warp(request.deadline);
                terminal = s.settlement.voidExpired(id);
                require(terminal.outcome == BetTypes420.TerminalOutcome.VOID && terminal.grossPayout == 100 ether, "void refund");
                require(keccak256(abi.encode(s.settlement.voidExpired(id))) == keccak256(abi.encode(terminal)), "void replay");
            } else {
                bytes32 context = keccak256(abi.encode("funded-replay", i));
                _allow(s, REQUESTER, BetIds420.ACTION_RANDOMNESS_REQUEST, s.auth.scopeForWager(id));
                vm.prank(REQUESTER);
                s.randomness.requestRandomness(id, context);
                (bytes32 raw, uint16 roll) = _replayEntropy(s, id, context, p, win);
                _allow(s, RANDOMNESS_PROVIDER, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(id));
                CanonicalBetFixture.resolve(s.randomness, RANDOMNESS_PROVIDER, id, raw);
                DiceV1420.Result memory result = s.dice.resolve(id, p);
                require(result.roll == roll && result.grossPayout == (win ? gross : 0), "independent roll and payout");
                _allow(s, SETTLER, BetIds420.ACTION_SETTLE, s.auth.scopeForWager(id));
                vm.prank(SETTLER);
                terminal = s.settlement.settleDice(id, p);
                require(terminal.outcome == (win ? BetTypes420.TerminalOutcome.WIN : BetTypes420.TerminalOutcome.LOSS), "expected outcome");
                require(terminal.grossPayout == (win ? gross : 0), "expected gross");
                vm.prank(SETTLER);
                require(keccak256(abi.encode(s.settlement.settleDice(id, p))) == keccak256(abi.encode(terminal)), "terminal replay");
                charged += 1 ether;
            }
            assets = assets + 100 ether - terminal.grossPayout;
            player += terminal.grossPayout;
            _assertVault(s, assets, 0, 0, 0);
            require(_balance(s, PLAYER) == player && s.vault.wagerStakeEscrow(id) == 0, "terminal custody");
            require(s.accounting.getVault(VAULT).realizedPnl == int256(assets) - int256(1000 ether), "independent pnl");
            BetEconomics420.WagerFeeBinding memory fee = s.economics.getWagerFee(id);
            require(fee.finalized && fee.charged == (i != 4) && fee.protocolFee == 1 ether && fee.operatorFee == 0, "terminal fee binding");
            require(s.economics.feeReserved() == 0 && s.economics.feeAvailable() == 5 ether - charged && s.economics.feeClaimable(ADMIN) == charged, "terminal fee reconciliation");
            require(s.economics.accountedBalance() == 5 ether && _balance(s, address(s.economics)) == 5 ether, "fee custody");
        }
        _allow(s, ADMIN, BetIds420.ACTION_CLAIM_FEE, s.auth.scopeForPlayer(ADMIN));
        vm.prank(ADMIN);
        s.economics.claimFees(charged);
        require(_balance(s, ADMIN) == charged && s.economics.feeClaimableTotal() == 0 && s.economics.feesPaid() == charged, "fee payment");
        require(_balance(s, address(s.economics)) == 1 ether && s.economics.accountedBalance() == 1 ether, "remaining fee custody");
    }
}
