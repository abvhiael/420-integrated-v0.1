// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import {Bn254RandomnessVerifier420} from "../../src/randomness/Bn254RandomnessVerifier420.sol";
import {IRandomnessRouter420} from "../../src/interfaces/IRandomnessRouter420.sol";

/// @dev Disposable test key and nonce, both scalar one. The EVM verifier is the production implementation.
library RandomnessProofFixture420 {
    function prove(Bn254RandomnessVerifier420 verifier, bytes32 id, IRandomnessRouter420.Request memory request)
        internal view returns (bytes32 output, bytes memory proof)
    {
        Bn254RandomnessVerifier420.Point memory h = verifier.hashPoint(id, request.domain, request.purpose);
        uint256 c = verifier.challenge(
            id, request.domain, request.purpose, h, h, Bn254RandomnessVerifier420.Point(1, 2), h
        );
        output = verifier.entropy(id, request.domain, request.purpose, h);
        proof = abi.encode(h.x, h.y, c, addmod(1, c, verifier.Q()));
    }
}
