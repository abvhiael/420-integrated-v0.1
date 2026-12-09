// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./DiceV1420.sol";
import "./BetIds420.sol";

/// @notice The registered V2 module fixes the payout schedule for the lifetime of the game version.
contract DiceV2420 is DiceV1420 {
    uint16 public immutable houseEdgeBps;

    constructor(address registry, address randomness, bytes32 game, bytes32 version, bytes32 ruleset, uint16 edgeBps)
        DiceV1420(registry, randomness, game, version, ruleset)
    {
        if (edgeBps >= ROLL_SCALE) revert InvalidParams();
        houseEdgeBps = edgeBps;
    }

    function systemName() external pure override returns (string memory) { return "DiceV2420"; }

    function matchesVersion(bytes32 registeredGame, bytes32 registeredRuleset, address registry)
        external view returns (bool)
    {
        return gameId == BetIds420.DICE_GAME_ID && registeredGame == gameId && gameVersionId == BetIds420.DICE_V2
            && rulesetId == registeredRuleset && address(wagerRegistry) == registry;
    }

    /// @dev Gross return includes the stake. Payout rounds down in smallest asset units.
    function quoteGross(uint256 stake, bool rollUnder, uint16 threshold) public view returns (uint256 gross) {
        if (threshold == 0 || threshold >= ROLL_SCALE) revert InvalidParams();
        uint256 wins = rollUnder ? threshold : ROLL_SCALE - threshold;
        uint256 numerator = ROLL_SCALE - houseEdgeBps;
        gross = (stake / wins) * numerator + (stake % wins) * numerator / wins;
        if (gross <= stake) revert InvalidPayout();
    }

    function verifyPlacement(uint256 stake, uint256 maxGross, bytes32 commitment, Params calldata params) external view {
        if (hashParams(params) != commitment) revert ParamsMismatch();
        _validatePayout(stake, maxGross, params);
    }

    function _validatePayout(uint256 stake, uint256 maxGross, Params calldata params) internal view override {
        if (params.winGrossPayout != maxGross || maxGross != quoteGross(stake, params.rollUnder, params.threshold)) {
            revert InvalidPayout();
        }
    }
}
