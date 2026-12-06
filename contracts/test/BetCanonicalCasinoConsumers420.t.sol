// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import {MockCapabilityRegistryBetRandomness420} from "./BetRandomness420.t.sol";
import {RandomnessProofFixture420} from "./helpers/RandomnessProofFixture420.sol";
import {RandomnessRouter420 as CanonicalRouter} from "../src/randomness/RandomnessRouter420.sol";
import {RandomnessRegistry} from "../src/randomness/RandomnessRegistry.sol";
import {RandomnessRouteRegistry420} from "../src/randomness/RandomnessRouteRegistry420.sol";
import {RandomnessProfileRegistry420} from "../src/randomness/RandomnessProfileRegistry420.sol";
import {RandomnessIds420} from "../src/randomness/RandomnessIds420.sol";
import {Bn254RandomnessVerifier420} from "../src/randomness/Bn254RandomnessVerifier420.sol";
import "../src/bet/BetAuthorization420.sol";
import "../src/bet/BetIds420.sol";
import "../src/bet/BetProfileRegistry420.sol";
import "../src/bet/BetRegistry420.sol";
import "../src/bet/RandomnessRouter420.sol";
import "../src/bet/MinesV1420.sol";
import "../src/bet/CrashV1420.sol";
import "../src/bet/VideoPokerDrawV1420.sol";

interface VmConsumer420 { function prank(address) external; function expectRevert(bytes4) external; }
contract BetCanonicalCasinoConsumers420Test {
    VmConsumer420 constant vm=VmConsumer420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant PROVIDER=address(0x1111);
    address constant PLAYER=address(0x2222);
    address constant REPLACEMENT=address(0x3333);
    bytes32 constant PROFILE=keccak256("consumer-profile");
    bytes32 constant VAULT=keccak256("consumer-vault");
    bytes32 constant GAME=keccak256("consumer-game");
    bytes32 constant VERSION=keccak256("consumer-version");
    bytes32 constant RULES=keccak256("consumer-rules");
    bytes32 constant WAGER=keccak256("consumer-wager");
    bytes32 constant SECRET=keccak256("hidden-secret");
    MockCapabilityRegistryBetRandomness420 caps;
    BetAuthorization420 auth;
    BetProfileRegistry420 profiles;
    BetRegistry420 wagers;
    RandomnessRouter420 router;
    CanonicalRouter canonical;
    Bn254RandomnessVerifier420 verifier;
    function setUp() public {
        caps=new MockCapabilityRegistryBetRandomness420();
        auth=new BetAuthorization420(address(caps));
        profiles=new BetProfileRegistry420(address(auth));
        wagers=new BetRegistry420(address(auth));
        router=new RandomnessRouter420(address(auth),address(profiles),address(wagers));
        allow(address(this),BetIds420.ACTION_PROFILE_REGISTER,auth.scopeForProfile(PROFILE));
        profiles.registerProfile(PROFILE,keccak256("RANDOMNESS"),keccak256("manifest"),keccak256("artifact"));
        allow(address(this),BetIds420.ACTION_RANDOMNESS_CONFIGURE,auth.scopeForProfile(PROFILE));
        router.configureProfile(RandomnessRouter420.RandomnessProfile(PROFILE,RandomnessRouter420.Method.THRESHOLD_VRF,PROVIDER,address(0),100,keccak256("security"),keccak256("domain"),keccak256("manifest"),false));
        allow(address(this),BetIds420.ACTION_RANDOMNESS_CONFIGURE,auth.scopeGlobal());
        RandomnessRegistry registry = new RandomnessRegistry(address(this));
        RandomnessRouteRegistry420 routes = new RandomnessRouteRegistry420(address(this));
        RandomnessProfileRegistry420 canonicalProfiles = new RandomnessProfileRegistry420(address(this));
        verifier = new Bn254RandomnessVerifier420(1, 2);
        routes.setRoute(PROFILE, PROVIDER, address(verifier), RandomnessIds420.METHOD_EXTERNAL_VRF, PROFILE, PROFILE, true);
        canonicalProfiles.setProfile(PROFILE, PROFILE, 0, 100, 7 days, 2, 0, PROFILE, true);
        canonical = new CanonicalRouter(address(canonicalProfiles), address(routes), address(registry));
        registry.bindRouter(address(canonical));
        router.bindCanonicalAuthority(address(registry), address(canonical));
        router.bindCanonicalProfile(PROFILE, PROFILE);
    }
    function allow(address actor,bytes32 action,bytes32 scope) internal {caps.setAllowed(actor,BetIds420.COMPONENT_BET,action,scope,true);}
    function accept(bytes32 params,uint256 stake,uint256 maximum) internal {
        allow(address(this),BetIds420.ACTION_WAGER_RECORD,auth.scopeForVault(VAULT));
        wagers.recordAccepted(BetTypes420.Wager(WAGER,PLAYER,keccak256("operator"),GAME,VERSION,address(0x4444),stake,maximum,params,VAULT,PROFILE,keccak256("risk"),keccak256("settlement"),keccak256("access"),RULES,0,uint64(block.timestamp+3600),BetTypes420.WagerStatus.NONE));
        allow(address(this),BetIds420.ACTION_RANDOMNESS_REQUEST,auth.scopeForWager(WAGER));
        router.requestRandomness(WAGER,keccak256("consumer-context"));
        allow(PROVIDER,BetIds420.ACTION_RANDOMNESS_FULFILL,auth.scopeForWager(WAGER));
    }
    function rejectRaw() internal {
        vm.expectRevert(RandomnessRouter420.CanonicalAuthorityRequired.selector);
        vm.prank(PROVIDER);router.fulfillPrimary(WAGER,keccak256("forged"),keccak256("fake-proof"));
    }
    function resolve() internal returns (bytes32) {
        bytes32 id = router.canonicalRequest(WAGER);
        (bytes32 output, bytes memory proof) = RandomnessProofFixture420.prove(verifier, id, canonical.request(id));
        vm.expectRevert(CanonicalRouter.InvalidProof.selector);
        vm.prank(PROVIDER);
        canonical.fulfillRandomness(id, output, hex"01");
        vm.prank(PROVIDER);
        canonical.fulfillRandomness(id, output, proof);
        (bytes32 root, bytes32 proofHash) = canonical.result(id);
        vm.prank(PROVIDER);
        return router.fulfillPrimary(WAGER, root, proofHash);
    }
    function testCrashCanonicalProofAndFallbackRejection() public {
        CrashV1420 game=new CrashV1420(address(wagers),address(router),GAME,VERSION,RULES);
        CrashV1420.Params memory params=CrashV1420.Params(20000);
        accept(game.hashParams(params),100 ether,500 ether);
        rejectRaw();
        vm.expectRevert(CrashV1420.RandomnessNotReady.selector);
        vm.prank(PLAYER);game.startSession(WAGER,params);
        bytes32 root=resolve();
        vm.expectRevert(RandomnessRouter420.CanonicalAuthorityRequired.selector);
        vm.prank(PROVIDER);router.fulfillFallback(WAGER,root,keccak256("fake"));
        vm.prank(PLAYER);game.startSession(WAGER,params);
        CrashV1420.SessionState memory session=game.getSession(WAGER);
        require(session.randomnessRoot==root&&session.randomnessSource==RandomnessRouter420.Source.PRIMARY,"wrong crash root");
    }
    function testMinesCanonicalHiddenBoardBinding() public {
        MinesV1420 game=new MinesV1420(address(wagers),address(router),GAME,VERSION,RULES);
        MinesV1420.Params memory params=MinesV1420.Params(5);
        accept(game.hashParams(params),1 ether,game.requiredMaxGrossPayout(1 ether,5));
        rejectRaw();
        vm.expectRevert(MinesV1420.InvalidSource.selector);
        game.seedCommitmentFor(WAGER,RandomnessRouter420.Source.FALLBACK,SECRET);
        bytes32 seed=game.seedCommitmentFor(WAGER,RandomnessRouter420.Source.PRIMARY,SECRET);
        vm.prank(PROVIDER);game.commitSeed(WAGER,RandomnessRouter420.Source.PRIMARY,seed);
        vm.expectRevert(MinesV1420.RandomnessNotReady.selector);
        vm.prank(PROVIDER);game.bindBoard(WAGER,keccak256("premature"));
        bytes32 root=resolve();
        bytes32 board=game.canonicalBoardRoot(WAGER,root,5,SECRET);
        vm.prank(PROVIDER);game.bindBoard(WAGER,board);
        vm.prank(PLAYER);game.startSession(WAGER,params);
        MinesV1420.BoardCommitment memory bound=game.getBoard(WAGER,RandomnessRouter420.Source.PRIMARY);
        require(bound.randomnessRoot==root&&bound.boardRoot==board,"wrong board root");
        vm.expectRevert(MinesV1420.InvalidPhase.selector);
        game.verifyTerminalBoard(WAGER,SECRET);
    }
    function testVideoPokerCanonicalDealAndProtectedDraw() public {
        VideoPokerV1420 game=new VideoPokerV1420(address(wagers),GAME,VERSION,RULES);
        VideoPokerDealV1420 dealer=new VideoPokerDealV1420(address(game),address(router));
        VideoPokerDrawV1420 draw=new VideoPokerDrawV1420(address(dealer),REPLACEMENT);
        VideoPokerV1420.Params memory params=VideoPokerV1420.Params(keccak256("420BET.PAYTABLE.VIDEO_POKER.JACKS_OR_BETTER.V1"),5);
        accept(game.hashParams(params),1000,800000);
        rejectRaw();
        bytes32 commitment=draw.seedCommitmentFor(WAGER,SECRET);
        vm.prank(REPLACEMENT);draw.commitReplacement(WAGER,commitment,params);
        vm.expectRevert(VideoPokerDealV1420.RandomnessNotReady.selector);
        vm.prank(PLAYER);dealer.startInitialDeal(WAGER,params);
        bytes32 root=resolve();
        vm.prank(PLAYER);dealer.startInitialDeal(WAGER,params);
        require(dealer.initialDeal(WAGER).randomnessRoot==root,"wrong deal root");
        vm.expectRevert(VideoPokerDrawV1420.NotHeld.selector);
        vm.prank(REPLACEMENT);draw.revealAndDraw(WAGER,SECRET);
        vm.prank(PLAYER);draw.commitHold(WAGER,0);
        vm.prank(REPLACEMENT);uint8[5] memory cards=draw.revealAndDraw(WAGER,SECRET);
        VideoPokerDealV1420.InitialDeal memory initial=dealer.initialDeal(WAGER);
        uint256 mask;
        for(uint256 i;i<5;++i){require(cards[i]<52&&mask&(uint256(1)<<cards[i])==0,"duplicate card");mask|=uint256(1)<<cards[i];for(uint256 j;j<5;++j)require(cards[i]!=initial.cards[j],"reused initial");}
        vm.expectRevert(VideoPokerDrawV1420.AlreadyResolved.selector);
        vm.prank(REPLACEMENT);draw.revealAndDraw(WAGER,SECRET);
    }
}
