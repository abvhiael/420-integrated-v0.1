# A7.1 — Canonical session creation

The existing production implementation derives the session identity as keccak256(abi.encode("420/RESOURCE/SESSION/V1", block.chainid, address(registry), consumer, offerId, nonce)), with consumer fixed to msg.sender. The legacy selector always rejects. Nonces are unique per consumer/offer/chain/registry for the lifetime of that identity, including cancellation.

Qualification in ResourceGenesis420.t.sol exercises actual creation, not merely hash comparisons: correct consumer and nonce; same consumer/offer duplicate (including changed unit request and cancellation); independent consumers, offers and nonces; chain ID change and restoration; a second deployed registry with genuine reservation authority; arbitrary and victim legacy identifiers; attacker front-running via their own canonical ID; exact unit maximum and over-limit/zero rejection; offer expiration at its boundary. Successful creation checks identity, stored economic terms and real collateral reservation; rejected operations check unchanged state and no exposure.

No production ABI or storage change is necessary for this stage. Existing A6 and historical regression assertions remain intact. Qualification status is established by the actual CI results, not this document.

Chain-switch qualification explicitly verifies that the original chain's collateral becomes ineligible, then establishes a fresh funded provider/registry graph on the alternate chain. The same registry's derivation must differ when only chain ID changes; actual creation on the alternate chain requires its own collateral. No production eligibility check is bypassed.
