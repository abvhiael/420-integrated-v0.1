// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/interfaces/genesis/ICapabilityRegistry420.sol";
import "../src/bet/BankrollVault420.sol";
import "../src/bet/BetAccessPolicy420.sol";
import "../src/bet/BetAuthorization420.sol";
import "../src/bet/BetEconomics420.sol";
import "../src/bet/BetGameRegistry420.sol";
import "../src/bet/BetIds420.sol";
import "../src/bet/BetModuleRegistry420.sol";
import "../src/bet/BetOperatorRegistry420.sol";
import "../src/bet/BetProfileRegistry420.sol";
import "../src/bet/BetRegistry420.sol";
import "../src/bet/BetTypes420.sol";
import "../src/bet/PlinkoV1420.sol";
import "../src/bet/PlinkoPaytableAuthority420.sol";
import "../src/bet/RandomnessRouter420.sol";
import {CanonicalBetFixture} from "../test/helpers/CanonicalBetFixture.sol";
import "../src/bet/RiskManager420.sol";
import "../src/bet/SettlementEngine420.sol";
import "../src/bet/VaultAccounting420.sol";
import "../src/bet/WagerRouter420.sol";
import "../src/bet/WithdrawalQueue420.sol";

interface VmBetPlinkoVerticalSlice420 {
    function prank(address) external;
    function expectRevert(bytes4) external;
}

contract MockCapabilityRegistryBetPlinkoVerticalSlice420 is ICapabilityRegistry420 {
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

contract MockBetPlinkoVerticalSliceToken420 {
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

contract BetPlinkoVerticalSlice420Test {
    VmBetPlinkoVerticalSlice420 constant vm = VmBetPlinkoVerticalSlice420(address(uint160(uint256(keccak256("hevm cheat code")))));

    address constant ADMIN = address(0xA11CE);
    address constant LP = address(0xB0B);
    address constant PLAYER = address(0xC0FFEE);
    address constant OPERATOR_ACCOUNT = address(0x0B0B);
    address constant RANDOMNESS_PROVIDER = address(0x1111);
    address constant REQUESTER = address(0x2222);
    address constant SETTLER = address(0x3333);

    bytes32 constant VAULT = keccak256("420BET.VAULT.CADC.PLINKO.1");
    bytes32 constant MODULE = keccak256("420BET.MODULE.PLINKO");
    bytes32 constant MODULE_V1 = keccak256("420BET.MODULE.PLINKO.V1");
    bytes32 constant GAME = keccak256("420BET.GAME.PLINKO");
    bytes32 constant GAME_V1 = keccak256("420BET.GAME.PLINKO.V1");
    bytes32 constant OPERATOR = keccak256("420BET.OPERATOR.PLINKO.1");
    bytes32 constant RANDOMNESS = keccak256("profile/plinko/randomness/v1");
    bytes32 constant RISK = keccak256("profile/plinko/risk/v1");
    bytes32 constant SETTLEMENT = keccak256("profile/plinko/settlement/v1");
    bytes32 constant ACCESS = keccak256("profile/plinko/access/v1");
    bytes32 constant RULESET = keccak256("ruleset/plinko/classic-12/v1");
    bytes32 constant FEE_SCHEDULE = keccak256("fees/plinko/v1");

    struct Suite {
        MockCapabilityRegistryBetPlinkoVerticalSlice420 caps;
        BetAuthorization420 auth;
        BetModuleRegistry420 modules;
        BetProfileRegistry420 profiles;
        BetAccessPolicy420 access;
        BetOperatorRegistry420 operators;
        BetGameRegistry420 games;
        VaultAccounting420 accounting;
        WithdrawalQueue420 queue;
        MockBetPlinkoVerticalSliceToken420 token;
        BankrollVault420 vault;
        BetEconomics420 economics;
        RiskManager420 risk;
        BetRegistry420 registry;
        WagerRouter420 wagerRouter;
        RandomnessRouter420 randomness;
        PlinkoV1420 plinko;
        SettlementEngine420 settlement;
    }

    function _allow(Suite memory s, address principal, bytes32 action, bytes32 scope) private {
        s.caps.setAllowed(principal, BetIds420.COMPONENT_BET, action, scope, true);
    }

    function _params() private pure returns (PlinkoV1420.Params memory p) {
        p.grossPayoutByBucket[0] = 1_000 ether;
        p.grossPayoutByBucket[1] = 500 ether;
        p.grossPayoutByBucket[2] = 200 ether;
        p.grossPayoutByBucket[3] = 100 ether;
        p.grossPayoutByBucket[9] = 100 ether;
        p.grossPayoutByBucket[10] = 200 ether;
        p.grossPayoutByBucket[11] = 500 ether;
        p.grossPayoutByBucket[12] = 1_000 ether;
    }

    function _deploy() private returns (Suite memory s) {
        s.caps = new MockCapabilityRegistryBetPlinkoVerticalSlice420();
        s.auth = new BetAuthorization420(address(s.caps));
        s.modules = new BetModuleRegistry420(address(s.auth));
        s.profiles = new BetProfileRegistry420(address(s.auth));
        s.access = new BetAccessPolicy420(address(s.auth), address(s.profiles));
        s.operators = new BetOperatorRegistry420(address(s.auth));
        s.games = new BetGameRegistry420(address(s.auth), address(s.modules), address(s.profiles));
        s.accounting = new VaultAccounting420(address(s.auth));
        s.queue = new WithdrawalQueue420(address(s.auth));
        s.token = new MockBetPlinkoVerticalSliceToken420();
        s.vault = new BankrollVault420(VAULT, address(s.token), address(s.auth), address(s.accounting), address(s.queue), 1 days);
        s.economics = new BetEconomics420(address(s.auth), address(s.operators), address(s.token));
        s.risk = new RiskManager420(address(s.auth), address(s.profiles), address(s.accounting));
        s.registry = new BetRegistry420(address(s.auth));
        s.wagerRouter = new WagerRouter420(
            address(s.auth), address(s.games), address(s.modules), address(s.operators), address(s.profiles),
            address(s.access), address(s.economics), address(s.risk), address(s.registry), address(s.vault)
        );
        s.randomness = new RandomnessRouter420(address(s.auth), address(s.profiles), address(s.registry));
        s.plinko = new PlinkoV1420(address(s.registry), address(s.randomness), GAME, GAME_V1, RULESET);
        s.settlement = new SettlementEngine420(
            address(s.auth), address(s.registry), address(s.risk), address(s.vault), address(s.economics)
        );

        _allow(s, ADMIN, BetIds420.ACTION_VAULT_REGISTER, s.auth.scopeForVault(VAULT));
        vm.prank(ADMIN);
        s.accounting.registerVault(VAULT, address(s.token));
        _allow(s, address(s.vault), BetIds420.ACTION_VAULT_RECORD_DEPOSIT, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.vault), BetIds420.ACTION_VAULT_SETTLE_WAGER, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.risk), BetIds420.ACTION_VAULT_RESERVE_LIABILITY, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.risk), BetIds420.ACTION_VAULT_RELEASE_LIABILITY, s.auth.scopeForVault(VAULT));

        _seedProfiles(s);
        _seedAccess(s);
        _seedModuleGameOperator(s);
        uint256[13] memory multipliers;
        multipliers[0] = 100_000;
        multipliers[1] = 50_000;
        multipliers[2] = 20_000;
        multipliers[3] = 10_000;
        multipliers[9] = 10_000;
        multipliers[10] = 20_000;
        multipliers[11] = 50_000;
        multipliers[12] = 100_000;
        PlinkoPaytableAuthority420 paytable = new PlinkoPaytableAuthority420(
            address(s.auth), GAME_V1, RULESET, keccak256("plinko/test/v1"),
            keccak256("plinko/test/manifest"), keccak256(abi.encode(multipliers)));
        vm.prank(ADMIN);
        paytable.activate(multipliers);
        vm.prank(ADMIN);
        s.wagerRouter.bindPlinkoPaytable(GAME_V1, address(s.plinko), address(paytable));
        vm.prank(ADMIN);
        s.settlement.bindPlinkoResolver(GAME_V1, address(s.plinko));

        _seedEconomics(s);
        _seedRisk(s);
        _seedRandomness(s);
        _seedLiquidity(s, 10_000 ether);

        _allow(s, address(s.wagerRouter), BetIds420.ACTION_ACCESS_RECORD, s.auth.scopeForProfile(ACCESS));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_ECONOMICS_BIND, s.auth.scopeForGameVersion(GAME_V1));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_VAULT_ESCROW_STAKE, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_RISK_RESERVE, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.wagerRouter), BetIds420.ACTION_WAGER_RECORD, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.settlement), BetIds420.ACTION_RISK_RELEASE, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.settlement), BetIds420.ACTION_VAULT_SETTLE_WAGER, s.auth.scopeForVault(VAULT));
        _allow(s, address(s.settlement), BetIds420.ACTION_ECONOMICS_FINALIZE, s.auth.scopeForGameVersion(GAME_V1));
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
        s.access.configurePolicy(ACCESS, address(s.token), address(0), requirements, 0, 0, 0, keccak256("plinko-access-policy"));
    }

    function _seedEconomics(Suite memory s) private {
        _allow(s, ADMIN, BetIds420.ACTION_ECONOMICS_CONFIGURE, s.auth.scopeForGameVersion(GAME_V1));
        vm.prank(ADMIN);
        s.economics.configureFeeSchedule(BetEconomics420.FeeSchedule({
            scheduleId: FEE_SCHEDULE,
            gameVersionId: GAME_V1,
            protocolFeeBps: 0,
            operatorFeeBps: 0,
            protocolRecipient: address(0),
            manifestHash: keccak256("fees/plinko/v1"),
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
        s.modules.registerModule(MODULE, MODULE_V1, address(s.plinko), keccak256("plinko-module-manifest"), keccak256("plinko-module-code"));
        vm.prank(ADMIN);
        s.modules.approve(MODULE_V1);

        bytes32 operatorScope = s.auth.scopeForOperator(OPERATOR);
        _allow(s, ADMIN, BetIds420.ACTION_OPERATOR_REGISTER, operatorScope);
        _allow(s, ADMIN, BetIds420.ACTION_OPERATOR_ACTIVATE, operatorScope);
        vm.prank(ADMIN);
        s.operators.registerOperator(OPERATOR, OPERATOR_ACCOUNT, keccak256("plinko-operator-manifest"));
        vm.prank(ADMIN);
        s.operators.activate(OPERATOR);

        bytes32 gameScope = s.auth.scopeForGame(GAME, GAME_V1);
        _allow(s, ADMIN, BetIds420.ACTION_GAME_REGISTER, gameScope);
        _allow(s, ADMIN, BetIds420.ACTION_GAME_ACTIVATE, gameScope);
        BetGameRegistry420.GameVersion memory game = BetGameRegistry420.GameVersion({
            gameId: GAME,
            gameVersionId: GAME_V1,
            moduleVersionId: MODULE_V1,
            rulesetId: RULESET,
            randomnessProfileId: RANDOMNESS,
            riskProfileId: RISK,
            settlementProfileId: SETTLEMENT,
            accessPolicyId: ACCESS,
            manifestHash: keccak256("plinko-game-manifest"),
            productClass: BetTypes420.ProductClass.CASINO,
            gameMode: BetTypes420.GameMode.INSTANT,
            registeredAt: 0,
            status: BetGameRegistry420.GameStatus.NONE,
            exists: false
        });
        vm.prank(ADMIN);
        s.games.registerGame(game);
        vm.prank(ADMIN);
        s.games.activate(GAME_V1);
    }

    function _seedRisk(Suite memory s) private {
        _allow(s, ADMIN, BetIds420.ACTION_RISK_CONFIGURE, s.auth.scopeForProfile(RISK));
        RiskManager420.RiskProfile memory p = RiskManager420.RiskProfile({
            profileId: RISK,
            maxStakePerWager: 200 ether,
            maxGrossPayoutPerWager: 1_000 ether,
            maxReservedLiabilityPerWager: 900 ether,
            maxReservedLiabilityPerGame: 5_000 ether,
            maxReservedLiabilityPerVault: 5_000 ether,
            maxReservedLiabilityPerCorrelationKey: 900 ether,
            manifestHash: keccak256("plinko-risk-terms"),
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
            securityLevelHash: keccak256("plinko-security"),
            domainSeparator: keccak256("plinko-randomness-domain"),
            manifestHash: keccak256("plinko-randomness-manifest"),
            exists: false
        });
        vm.prank(ADMIN);
        s.randomness.configureProfile(p);
        _allow(s, ADMIN, BetIds420.ACTION_RANDOMNESS_CONFIGURE, s.auth.scopeGlobal());
        CanonicalBetFixture.bind(s.randomness, ADMIN, RANDOMNESS, RANDOMNESS_PROVIDER);
    }

    function _seedLiquidity(Suite memory s, uint256 amount) private {
        _allow(s, LP, BetIds420.ACTION_LP_DEPOSIT, s.auth.scopeForVault(VAULT));
        s.token.mint(LP, amount);
        vm.prank(LP);
        s.token.approve(address(s.vault), amount);
        vm.prank(LP);
        s.vault.depositToken(amount);
    }

    function testPlinkoEndToEndVerticalSlice() public {
        uint256 stake = 100 ether;
        Suite memory s = _deploy();
        PlinkoV1420.Params memory params = _params();
        uint256 maxGross = s.plinko.requiredMaxGrossPayout(stake, params);
        require(maxGross == 1_000 ether, "unexpected max gross");

        _allow(s, PLAYER, BetIds420.ACTION_PLACE, s.auth.scopeForGame(GAME, GAME_V1));
        s.token.mint(PLAYER, stake);
        vm.prank(PLAYER);
        s.token.approve(address(s.vault), stake);

        WagerRouter420.AcceptanceRequest memory request = WagerRouter420.AcceptanceRequest({
            operatorId: OPERATOR,
            gameVersionId: GAME_V1,
            stake: stake,
            maxGrossPayout: maxGross,
            paramsHash: s.plinko.hashParams(params),
            correlationKey: keccak256("plinko/e2e/classic-12"),
            deadline: uint64(block.timestamp + 1 hours)
        });

        vm.prank(PLAYER);
        (bytes32 wagerId, uint256 reservedLiability) = s.wagerRouter.placePlinkoWager(request, params);
        require(wagerId != bytes32(0), "wager id");
        require(reservedLiability == 900 ether, "full liability not reserved");
        require(s.vault.wagerStakeEscrow(wagerId) == stake, "stake not escrowed");
        require(s.accounting.getVault(VAULT).activeReservedLiability == reservedLiability, "reserve missing");

        _allow(s, REQUESTER, BetIds420.ACTION_RANDOMNESS_REQUEST, s.auth.scopeForWager(wagerId));
        vm.prank(REQUESTER);
        s.randomness.requestRandomness(wagerId, keccak256("plinko/path/0"));

        _allow(s, RANDOMNESS_PROVIDER, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(wagerId));
        
        bytes32 root = CanonicalBetFixture.resolve(s.randomness, RANDOMNESS_PROVIDER, wagerId, keccak256("plinko/e2e/entropy"));
        require(root != bytes32(0), "root missing");

        PlinkoV1420.Result memory result = s.plinko.resolve(wagerId, params);
        require(result.randomnessRoot == root, "root mismatch");
        require(result.paramsHash == request.paramsHash, "params mismatch");
        require(result.bucket == result.rightMoves && result.bucket <= 12, "bucket mismatch");
        require(result.grossPayout == params.grossPayoutByBucket[result.bucket], "schedule mismatch");

        uint8 counted;
        for (uint8 row = 0; row < 12; ++row) {
            if (((result.pathBits >> row) & 1) == 1) counted += 1;
        }
        require(counted == result.rightMoves, "path count mismatch");
        uint16 expectedPath;
        uint8 expectedBucket;
        for (uint8 row=0;row<12;++row) {
            if (uint256(keccak256(abi.encode(keccak256("420.BET.PLINKO.V1.PATH"),
                wagerId,GAME_V1,RULESET,root,row))) % 2 != 0) {
                expectedPath += uint16(2 ** uint256(row));
                ++expectedBucket;
            }
        }
        require(result.pathBits==expectedPath && result.bucket==expectedBucket,"independent path");
        require(result.grossPayout==params.grossPayoutByBucket[expectedBucket],"independent gross");

        if (result.grossPayout == 0) {
            require(result.outcome == BetTypes420.TerminalOutcome.LOSS, "loss mismatch");
        } else if (result.grossPayout == stake) {
            require(result.outcome == BetTypes420.TerminalOutcome.PUSH, "push mismatch");
        } else {
            require(result.outcome == BetTypes420.TerminalOutcome.WIN, "win mismatch");
        }

        _allow(s, SETTLER, BetIds420.ACTION_SETTLE, s.auth.scopeForWager(wagerId));
        _allow(s, address(s.settlement), BetIds420.ACTION_WAGER_SETTLE_RECORD, s.auth.scopeForWager(wagerId));
        vm.prank(SETTLER);
        vm.expectRevert(SettlementEngine420.PlinkoCanonicalSettlementRequired.selector);
        s.settlement.settle(wagerId, BetTypes420.TerminalOutcome.WIN, maxGross);
        require(s.accounting.getVault(VAULT).activeReservedLiability == reservedLiability,
            "forged payout reduced reserve");
        require(s.vault.wagerStakeEscrow(wagerId) == stake, "forged payout consumed escrow");
        vm.prank(SETTLER);
        s.settlement.settlePlinko(wagerId, params);

        BetTypes420.Settlement memory terminal = s.registry.getSettlement(wagerId);
        require(terminal.outcome == result.outcome, "terminal outcome mismatch");
        require(terminal.grossPayout == result.grossPayout, "terminal payout mismatch");
        require(s.vault.wagerStakeEscrow(wagerId) == 0, "stake stranded");
        require(s.vault.activeWagerStakeEscrow() == 0, "aggregate escrow stranded");
        require(s.accounting.getVault(VAULT).activeReservedLiability == 0, "liability stranded");
        require(s.economics.getWagerFee(wagerId).finalized, "fees not finalized");
        require(s.token.balanceOf(PLAYER) == result.grossPayout, "player payout mismatch");

        PlinkoV1420.Result memory replay = s.plinko.resolve(wagerId, params);
        require(replay.pathBits == result.pathBits, "replay path changed");
        require(replay.rightMoves == result.rightMoves, "replay right count changed");
        require(replay.bucket == result.bucket, "replay bucket changed");
        require(replay.outcome == result.outcome, "replay outcome changed");
        require(replay.grossPayout == result.grossPayout, "replay payout changed");
        require(replay.randomnessRoot == result.randomnessRoot, "replay root changed");
    }
    function testPlinkoUnapprovedPayoutsDoNotConsumeEscrowOrLiability() public {
        Suite memory s = _deploy();
        uint256 stake = 100 ether;
        PlinkoV1420.Params memory params = _params();
        _allow(s, PLAYER, BetIds420.ACTION_PLACE, s.auth.scopeForGame(GAME, GAME_V1));
        s.token.mint(PLAYER, stake);
        vm.prank(PLAYER);
        s.token.approve(address(s.vault), stake);
        WagerRouter420.AcceptanceRequest memory req = WagerRouter420.AcceptanceRequest({
            operatorId: OPERATOR, gameVersionId: GAME_V1, stake: stake,
            maxGrossPayout: 1000 ether, paramsHash: s.plinko.hashParams(params),
            correlationKey: keccak256("plinko/adversarial"), deadline: uint64(block.timestamp + 1 hours)
        });
        vm.prank(PLAYER);
        vm.expectRevert(WagerRouter420.PlinkoAuthorityRequired.selector);
        s.wagerRouter.placeWager(req);

        params.grossPayoutByBucket[12] = 2000 ether;
        req.paramsHash = s.plinko.hashParams(params);
        req.maxGrossPayout = 2000 ether;
        vm.prank(PLAYER);
        vm.expectRevert(PlinkoPaytableAuthority420.InvalidSchedule.selector);
        s.wagerRouter.placePlinkoWager(req, params);
        require(s.wagerRouter.nextNonce(PLAYER) == 0, "nonce consumed");
        require(s.token.balanceOf(PLAYER) == stake, "player lost stake");
        require(s.vault.activeWagerStakeEscrow() == 0, "escrow changed");
        require(s.risk.reservedByVault(VAULT) == 0, "risk liability changed");
        require(s.accounting.getVault(VAULT).activeReservedLiability == 0, "accounting reserve changed");
    }


    function testPlinkoAllBucketsImmutableScheduleAndRounding() public {
        Suite memory s = _deploy();
        PlinkoPaytableAuthority420 authority=PlinkoPaytableAuthority420(s.wagerRouter.plinkoAuthority(GAME_V1));
        uint256[13] memory bps=[uint256(100000),50000,20000,10000,0,0,0,0,0,10000,20000,50000,100000];
        require(authority.activated() && authority.scheduleHash()==keccak256(abi.encode(bps)),"schedule binding");
        PlinkoV1420.Params memory p;
        uint256 stake=10003;
        for(uint8 b=0;b<13;++b) {
            require(authority.multiplier(b)==bps[b],"bucket schedule");
            p.grossPayoutByBucket[b]=stake*bps[b]/10000;
        }
        uint256 maximum=stake*10;
        authority.verify(stake,maximum,s.plinko.hashParams(p),p,address(s.plinko));
        for(uint8 b=0;b<13;++b) {
            ++p.grossPayoutByBucket[b];
            bytes32 hash=s.plinko.hashParams(p);
            vm.expectRevert(PlinkoPaytableAuthority420.InvalidSchedule.selector);
            authority.verify(stake,maximum,hash,p,address(s.plinko));
            --p.grossPayoutByBucket[b];
        }
        bytes32 validHash=s.plinko.hashParams(p);
        vm.expectRevert(PlinkoPaytableAuthority420.InvalidSchedule.selector);
        authority.verify(stake,maximum+1,validHash,p,address(s.plinko));
        vm.expectRevert(PlinkoPaytableAuthority420.AlreadyActivated.selector);
        vm.prank(ADMIN); authority.activate(bps);
        PlinkoPaytableAuthority420 pending=new PlinkoPaytableAuthority420(address(s.auth),GAME_V1,RULESET,
            keccak256("plinko/test/fractional"),keccak256("plinko/test/fractional/manifest"),keccak256(abi.encode(bps)));
        vm.expectRevert(PlinkoPaytableAuthority420.NotActivated.selector);
        pending.verify(stake,maximum,validHash,p,address(s.plinko));
        vm.expectRevert(PlinkoPaytableAuthority420.Unauthorized.selector);
        vm.prank(PLAYER); pending.activate(bps);
        vm.prank(ADMIN); pending.activate(bps);
        vm.expectRevert(WagerRouter420.PlinkoAuthorityAlreadyBound.selector);
        vm.prank(ADMIN); s.wagerRouter.bindPlinkoPaytable(GAME_V1,address(s.plinko),address(pending));
    }

    function testPlinkoFractionalRoundingAndLargeRepresentableGross() public {
        Suite memory s=_deploy();
        uint256[13] memory bps;
        bps[0]=15001;
        PlinkoPaytableAuthority420 authority=new PlinkoPaytableAuthority420(address(s.auth),GAME_V1,RULESET,
            keccak256("plinko/fractional"),keccak256("plinko/fractional/manifest"),keccak256(abi.encode(bps)));
        vm.prank(ADMIN); authority.activate(bps);
        PlinkoV1420.Params memory p;
        p.grossPayoutByBucket[0]=15005;
        authority.verify(10003,15005,s.plinko.hashParams(p),p,address(s.plinko));
        uint256 stake=type(uint256).max/2;
        uint256 gross=stake+stake/2+stake/10000;
        // stake is odd; combine remainders before rounding.
        gross=stake+stake/2+stake/10000+((stake%2)*5000+stake%10000)/10000;
        p.grossPayoutByBucket[0]=gross;
        authority.verify(stake,gross,s.plinko.hashParams(p),p,address(s.plinko));
    }

    function testPlinkoFundedReserveCeiling() public {
        Suite memory s=_deploy();
        uint256 stake=100 ether+1;
        PlinkoV1420.Params memory p=_params();
        for(uint8 b=0;b<13;++b) p.grossPayoutByBucket[b]=p.grossPayoutByBucket[b]/100 ether*stake;
        _allow(s,PLAYER,BetIds420.ACTION_PLACE,s.auth.scopeForGame(GAME,GAME_V1));
        s.token.mint(PLAYER,stake);
        vm.prank(PLAYER); s.token.approve(address(s.vault),stake);
        WagerRouter420.AcceptanceRequest memory req=WagerRouter420.AcceptanceRequest(
            OPERATOR,GAME_V1,stake,stake*10,s.plinko.hashParams(p),bytes32(0),uint64(block.timestamp+1 hours));
        vm.expectRevert(RiskManager420.LimitExceeded.selector);
        vm.prank(PLAYER); s.wagerRouter.placePlinkoWager(req,p);
        require(s.token.balanceOf(PLAYER)==stake && s.vault.activeWagerStakeEscrow()==0 &&
            s.risk.reservedByVault(VAULT)==0 && s.wagerRouter.nextNonce(PLAYER)==0,"ceiling changed custody");
        p=_params(); req.stake=100 ether; req.maxGrossPayout=1000 ether; req.paramsHash=s.plinko.hashParams(p);
        vm.prank(PLAYER);
        (bytes32 id,uint256 liability)=s.wagerRouter.placePlinkoWager(req,p);
        require(liability==900 ether && s.vault.wagerStakeEscrow(id)==100 ether &&
            s.risk.reservedByVault(VAULT)==liability &&
            s.accounting.getVault(VAULT).activeReservedLiability==liability,"full reserve");
    }
}
