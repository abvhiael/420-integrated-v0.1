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
import "../src/bet/MinesV1420.sol";
import "../src/bet/RandomnessRouter420.sol";
import {CanonicalBetFixture} from "../test/helpers/CanonicalBetFixture.sol";
import "../src/bet/RiskManager420.sol";
import "../src/bet/SettlementEngine420.sol";
import "../src/bet/VaultAccounting420.sol";
import "../src/bet/WagerRouter420.sol";
import "../src/bet/WithdrawalQueue420.sol";

interface VmBetMinesVerticalSlice420 {
    function prank(address) external;
    function warp(uint256) external;
    function expectRevert(bytes4) external;
}

contract MockCapabilityRegistryBetMinesVerticalSlice420 is ICapabilityRegistry420 {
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

contract MockBetMinesVerticalSliceToken420 {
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

contract BetMinesVerticalSlice420Test {
    VmBetMinesVerticalSlice420 constant vm = VmBetMinesVerticalSlice420(address(uint160(uint256(keccak256("hevm cheat code")))));

    address constant ADMIN = address(0xA11CE);
    address constant LP = address(0xB0B);
    address constant PLAYER = address(0xC0FFEE);
    address constant OPERATOR_ACCOUNT = address(0x0B0B);
    address constant RANDOMNESS_PROVIDER = address(0x1111);
    address constant REQUESTER = address(0x2222);
    address constant SETTLER = address(0x3333);

    bytes32 constant VAULT = keccak256("420BET.VAULT.CADC.MINES.1");
    bytes32 constant MODULE = keccak256("420BET.MODULE.MINES");
    bytes32 constant MODULE_V1 = keccak256("420BET.MODULE.MINES.V1");
    bytes32 constant GAME = keccak256("420BET.GAME.MINES");
    bytes32 constant GAME_V1 = keccak256("420BET.GAME.MINES.V1");
    bytes32 constant OPERATOR = keccak256("420BET.OPERATOR.MINES.1");
    bytes32 constant RANDOMNESS = keccak256("profile/mines/randomness/v1");
    bytes32 constant RISK = keccak256("profile/mines/risk/v1");
    bytes32 constant SETTLEMENT = keccak256("profile/mines/settlement/v1");
    bytes32 constant ACCESS = keccak256("profile/mines/access/v1");
    bytes32 constant RULESET = keccak256("ruleset/mines/v1");
    bytes32 constant FEE_SCHEDULE = keccak256("fees/mines/v1");

    struct Suite {
        MockCapabilityRegistryBetMinesVerticalSlice420 caps;
        BetAuthorization420 auth;
        BetModuleRegistry420 modules;
        BetProfileRegistry420 profiles;
        BetAccessPolicy420 access;
        BetOperatorRegistry420 operators;
        BetGameRegistry420 games;
        VaultAccounting420 accounting;
        WithdrawalQueue420 queue;
        MockBetMinesVerticalSliceToken420 token;
        BankrollVault420 vault;
        BetEconomics420 economics;
        RiskManager420 risk;
        BetRegistry420 registry;
        WagerRouter420 wagerRouter;
        RandomnessRouter420 randomness;
        MinesV1420 mines;
        SettlementEngine420 settlement;
    }

    function _allow(Suite memory s, address principal, bytes32 action, bytes32 scope) private {
        s.caps.setAllowed(principal, BetIds420.COMPONENT_BET, action, scope, true);
    }

    function _deploy() private returns (Suite memory s) {
        s.caps = new MockCapabilityRegistryBetMinesVerticalSlice420();
        s.auth = new BetAuthorization420(address(s.caps));
        s.modules = new BetModuleRegistry420(address(s.auth));
        s.profiles = new BetProfileRegistry420(address(s.auth));
        s.access = new BetAccessPolicy420(address(s.auth), address(s.profiles));
        s.operators = new BetOperatorRegistry420(address(s.auth));
        s.games = new BetGameRegistry420(address(s.auth), address(s.modules), address(s.profiles));
        s.accounting = new VaultAccounting420(address(s.auth));
        s.queue = new WithdrawalQueue420(address(s.auth));
        s.token = new MockBetMinesVerticalSliceToken420();
        s.vault = new BankrollVault420(VAULT, address(s.token), address(s.auth), address(s.accounting), address(s.queue), 1 days);
        s.economics = new BetEconomics420(address(s.auth), address(s.operators), address(s.token));
        s.risk = new RiskManager420(address(s.auth), address(s.profiles), address(s.accounting));
        s.registry = new BetRegistry420(address(s.auth));
        s.wagerRouter = new WagerRouter420(
            address(s.auth), address(s.games), address(s.modules), address(s.operators), address(s.profiles),
            address(s.access), address(s.economics), address(s.risk), address(s.registry), address(s.vault)
        );
        s.randomness = new RandomnessRouter420(address(s.auth), address(s.profiles), address(s.registry));
        s.mines = new MinesV1420(address(s.registry), address(s.randomness), GAME, GAME_V1, RULESET);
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
        vm.prank(ADMIN); s.wagerRouter.bindMinesResolver(GAME_V1, address(s.mines));
        vm.prank(ADMIN); s.settlement.bindMinesResolver(GAME_V1, address(s.mines));
        _seedEconomics(s);
        _seedRisk(s);
        _seedRandomness(s);
        _seedLiquidity(s, 1_000 ether);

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
        s.access.configurePolicy(ACCESS, address(s.token), address(0), requirements, 0, 0, 0, keccak256("mines-access-policy"));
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
            manifestHash: keccak256("fees/mines/v1"),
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
        s.modules.registerModule(MODULE, MODULE_V1, address(s.mines), keccak256("mines-module-manifest"), keccak256("mines-module-code"));
        vm.prank(ADMIN);
        s.modules.approve(MODULE_V1);

        bytes32 operatorScope = s.auth.scopeForOperator(OPERATOR);
        _allow(s, ADMIN, BetIds420.ACTION_OPERATOR_REGISTER, operatorScope);
        _allow(s, ADMIN, BetIds420.ACTION_OPERATOR_ACTIVATE, operatorScope);
        vm.prank(ADMIN);
        s.operators.registerOperator(OPERATOR, OPERATOR_ACCOUNT, keccak256("mines-operator-manifest"));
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
            manifestHash: keccak256("mines-game-manifest"),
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
            maxGrossPayoutPerWager: 500 ether,
            maxReservedLiabilityPerWager: 400 ether,
            maxReservedLiabilityPerGame: 800 ether,
            maxReservedLiabilityPerVault: 800 ether,
            maxReservedLiabilityPerCorrelationKey: 500 ether,
            manifestHash: keccak256("mines-risk-terms"),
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
            securityLevelHash: keccak256("mines-security"),
            domainSeparator: keccak256("mines-randomness-domain"),
            manifestHash: keccak256("mines-randomness-manifest"),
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

    function _withheld(bool discloseBoard) private {
        Suite memory s = _deploy();
        uint256 stake = 100 ether;
        MinesV1420.Params memory params = MinesV1420.Params(1);
        uint256 maximum = s.mines.requiredMaxGrossPayout(stake, 1);
        _allow(s, PLAYER, BetIds420.ACTION_PLACE, s.auth.scopeForGame(GAME, GAME_V1));
        s.token.mint(PLAYER, stake);
        vm.prank(PLAYER);
        s.token.approve(address(s.vault), stake);
        WagerRouter420.AcceptanceRequest memory req = WagerRouter420.AcceptanceRequest(
            OPERATOR, GAME_V1, stake, maximum, s.mines.hashParams(params),
            keccak256("mines/withheld"), uint64(block.timestamp + 1 hours));
        vm.prank(PLAYER);
        (bytes32 id, uint256 reserved) = s.wagerRouter.placeMinesWager(req, params);
        require(reserved == maximum-stake && reserved > 0, "reserve");
        require(s.token.balanceOf(PLAYER)==0 && s.vault.wagerStakeEscrow(id)==stake, "funded escrow");
        require(s.accounting.getVault(VAULT).activeReservedLiability==reserved, "accounting reserve");
        _allow(s, REQUESTER, BetIds420.ACTION_RANDOMNESS_REQUEST, s.auth.scopeForWager(id));
        vm.prank(REQUESTER);
        s.randomness.requestRandomness(id, keccak256("mines/withheld/context"));
        bytes32 seed=keccak256("mines/withheld/seed");
        bytes32 commitment=s.mines.seedCommitmentFor(id,RandomnessRouter420.Source.PRIMARY,seed);
        vm.prank(RANDOMNESS_PROVIDER);
        s.mines.commitSeed(id,RandomnessRouter420.Source.PRIMARY,commitment);
        if (discloseBoard) {
            _allow(s,RANDOMNESS_PROVIDER,BetIds420.ACTION_RANDOMNESS_FULFILL,s.auth.scopeForWager(id));
            bytes32 root=CanonicalBetFixture.resolve(s.randomness,RANDOMNESS_PROVIDER,id,keccak256("mines/withheld/entropy"));
            bytes32 board=s.mines.canonicalBoardRoot(id,root,1,seed);
            vm.prank(RANDOMNESS_PROVIDER);
            s.mines.bindBoard(id,board);
            vm.prank(PLAYER);
            s.mines.startSession(id,params);
            // A valid proof of the mine reaches terminal state without revealing the seed.
            uint32 mask=s.mines.canonicalMineMask(id,root,1,seed);
            bytes32[32] memory nodes;
            uint8 cell;
            for(uint8 i=0;i<25;++i) {
                bool mine=(mask & (uint32(1)<<i))!=0;
                if(mine) cell=i;
                nodes[i]=s.mines.cellLeaf(id,root,i,mine,s.mines.canonicalCellSalt(id,root,i,seed));
            }
            for(uint8 i=25;i<32;++i) nodes[i]=keccak256(abi.encode(s.mines.LEAF_DOMAIN(),"PAD",id,GAME_V1,RULESET,root,i));
            bytes32[] memory proof=new bytes32[](5);
            uint256 idx=cell;
            uint256 width=32;
            for(uint256 level=0;level<5;++level) {
                proof[level]=nodes[idx^1];
                for(uint256 i=0;i<width;i+=2) {
                    bytes32 a=nodes[i]; bytes32 b=nodes[i+1];
                    nodes[i/2]=a<=b?keccak256(abi.encodePacked(a,b)):keccak256(abi.encodePacked(b,a));
                }
                idx/=2; width/=2;
            }
            require(nodes[0]==board,"board proof");
            bytes32 salt=s.mines.canonicalCellSalt(id,root,cell,seed);
            vm.prank(PLAYER);
            s.mines.revealCell(id,cell,true,salt,proof);
            require(!s.mines.boardVerified(id),"unexpected disclosure");
            _allow(s,SETTLER,BetIds420.ACTION_SETTLE,s.auth.scopeForWager(id));
            vm.prank(SETTLER);
            vm.expectRevert(SettlementEngine420.MinesCanonicalSettlementRequired.selector);
            s.settlement.settleMines(id);
        }
        _allow(s,address(s.settlement),BetIds420.ACTION_WAGER_SETTLE_RECORD,s.auth.scopeForWager(id));
        vm.expectRevert(SettlementEngine420.WagerNotExpired.selector);
        s.settlement.voidExpired(id);
        require(s.vault.wagerStakeEscrow(id)==stake,"early refund");
        vm.warp(req.deadline);
        BetTypes420.Settlement memory result=s.settlement.voidExpired(id);
        require(result.outcome==BetTypes420.TerminalOutcome.VOID && result.grossPayout==stake,"void refund");
        require(s.token.balanceOf(PLAYER)==stake,"stake restoration");
        require(s.vault.wagerStakeEscrow(id)==0 && s.vault.activeWagerStakeEscrow()==0,"escrow reconciliation");
        require(s.accounting.getVault(VAULT).activeReservedLiability==0 && s.risk.reservedByVault(VAULT)==0 && s.risk.reservedByGame(VAULT,GAME_V1)==0,"liability release");
        require(s.accounting.getVault(VAULT).totalAssets==1000 ether && s.token.balanceOf(address(s.vault))==1000 ether,"vault conservation");
        require(s.economics.getWagerFee(id).finalized,"fees finalized");
        s.settlement.voidExpired(id);
        require(s.token.balanceOf(PLAYER)==stake,"duplicate refund");
    }
    function testWithheldRandomnessRefund() public { _withheld(false); }
    function testWithheldTerminalSeedRefund() public { _withheld(true); }
}
