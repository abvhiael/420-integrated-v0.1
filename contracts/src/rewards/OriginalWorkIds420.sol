// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
library OriginalWorkIds420 {
    bytes32 internal constant SS = keccak256("420/APP/SMOKE_SIGNALS/V1");
    bytes32 internal constant SB = keccak256("420/APP/SHUTTERBUD/V1");
    bytes32 internal constant SB_PHOTO = keccak256("420/SHUTTERBUD/REWARD/PHOTO/V1");
    bytes32 internal constant SB_CAROUSEL = keccak256("420/SHUTTERBUD/REWARD/CAROUSEL/V1");
    bytes32 internal constant SB_REEL = keccak256("420/SHUTTERBUD/REWARD/REEL/V1");
    bytes32 internal constant BG = keccak256("420/APP/BONG_GOGGLES/V1");
    bytes32 internal constant TOWN = keccak256("420Town");
    bytes32 internal constant TOWN_POST = keccak256("POST");
    bytes32 internal constant POST = keccak256("420/SMOKE_SIGNALS/REWARD/POST/V1");
    bytes32 internal constant THREAD = keccak256("420/SMOKE_SIGNALS/REWARD/THREAD/V1");
    bytes32 internal constant ARTICLE = keccak256("420/SMOKE_SIGNALS/REWARD/ARTICLE/V1");
    bytes32 internal constant MEDIA = keccak256("420/SMOKE_SIGNALS/REWARD/MEDIA/V1");
    function supported(bytes32 app, bytes32 kind) internal pure returns (bool) {
        if (app == SB) return kind == SB_PHOTO || kind == SB_CAROUSEL || kind == SB_REEL;
        if (app == SS) return kind == POST || kind == THREAD || kind == ARTICLE || kind == MEDIA;
        if (app == TOWN) return kind == TOWN_POST;
        return app == BG && (kind == keccak256("420/BONG_GOGGLES/REWARD/POST/V1") ||
            kind == keccak256("420/BONG_GOGGLES/REWARD/PHOTO/V1") ||
            kind == keccak256("420/BONG_GOGGLES/REWARD/STORY/V1"));
    }
}
