# MJ-3.3 — Turn and claim engine

**CLOSED — focused turn/claim qualification, permanent archival and repository integration (2026-12-21).**

Normative source: frozen hong-kong-mahjong-bonggoggles-v1 revision 1.0.0, Git blob d93a159a74e08ced2f2595b3838f1f449df022a3. The MJ-3.2 wall engine is unchanged and supplies the initial secure/fixture deal. No frozen rules changed.

## Hand lifecycle

The pure hand reducer is implemented in `bong-goggles/web/core/mahjong-hand.js` and `services/bong-goggles-account-social/mahjongwall/hand.go`. Explicit phases: draw, discard, called-discard, claims, rob-claims, terminal. A normal turn requires the correct seat and exact revision. Claims require the current window token and one response per other seat; options are frozen, deterministic and verified against the state. An authoritative scheduler may call the explicit expiry transition to pass unanswered choices; no untrusted client clock is consumed. No network API or real-time scheduler is activated in this milestone.

Discard transfer is physically unique; chronological claimed-discard references are non-owning. Chow is restricted to the next seat and a suited run; pung/exposed kong require matching tiles. Mahjong outranks pung/kong, which outrank chow; equal priority goes to the nearest seat in turn order, not arrival order. A chow/pung claimant must discard before another draw or kong. Exposed and concealed kongs consume exactly four physical tiles, then draw from the rear. Added kong stays a pung until the robbery window closes; on robbery, the offered fourth tile passes to the winning hand and no replacement is consumed. Passing an eligible win prevents a claim on that face until the player's next own wall draw.

Recursive bonus exposure and replacements conserve every physical ID. A bonus replacement interrupts consecutive-kong scoring. Last ordinary draw remains winnable; the final discard window permits only Mahjong/pass before exhaustion. Great Flowers wins immediately. Terminal states prohibit all further commands.

## Win adjudication and settlement

The JavaScript and Go scoring modules enumerate standard decompositions and special shapes, use the frozen minimum/cap, award catalogue, exclusion rules and event context, and calculate integer zero-sum discard, self-draw, rob and Great Flowers settlement. A winning declaration is never accepted on a caller-supplied score. Points are virtual; initial and final totals are 100,000. Match progression, persistent authoritative journal/authentication, production route integration, deployment and expanded scoring catalogue qualification remain outside this hand-transition milestone.

Validation checks full inventory, live/replacement cursors, zone ownership, meld provenance, hand counts, claim window consistency and terminal settlement invariants. Commands are pure, with no input mutation. The state passed to the reducer is trusted engine state, not an arbitrary client-supplied snapshot. Later persistence and service qualification must enforce that boundary.

## Focused qualification

Only new hand/score tests and exact JS/Go transcript replay, including rejection parity, plus directly dependent wall tests as applicable. New score and hand module publication caps are 10 KiB and 18 KiB respectively; existing caps are unchanged. Source size and validator syntax are qualified here; the full frontend build is part of the next applicable integration gate. No unrelated CI.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Normal draw/discard, pass, next-seat Chow, eligible Pung | PASS |
| Exposed, concealed and added Kong; provisional added-Kong robbery window | PASS |
| Kong robbery, replacement-tile wins, consecutive Kongs and intervening bonus exposure | PASS |
| Self-drawn and discard-claimed Mahjong; minimum faan and zero-sum settlement | PASS |
| Mahjong/Pung/Kong/Chow precedence; deterministic equal-priority resolution and claimant turn advancement | PASS |
| Expired, duplicate, out-of-turn and terminal command rejection | PASS |
| Tile ownership, conservation and exhaustion | PASS |
| JavaScript focused tests | 13/13 PASS — retained from run 50922683671 |
| Go compilation and focused hand tests | 3 top-level tests, including 16 parity subtests (19 total PASS entries) |
| Exact cross-language replay parity | 16 scenarios; 842 identical states; 11 matching invalid-command rejections |
| Source publication caps and validator syntax | PASS — retained; full integration build remains at applicable later milestone |
| Permanent archive and independent integrity verification | PASS — ten final checksums before and after archival; original JavaScript trace, TAP and toolchain checksums independently verified |

Initial candidate `65dbb55381e87e4e62143520572f91d092968afc` passed all 13 JavaScript tests in [run 50922683671](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50922683671). Go compilation failed because the adjacent less-than and negative-sign characters were parsed as a channel receive operator. Corrected candidate `e2a9eecd13a09d4cfeb52ebe96c0d98f70306ac3` changes only whitespace in the affected Go comparison; JavaScript and dependencies are unchanged. The [Go-only correction run 50923460698](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50923460698) reused original JavaScript traces without restarting tests and passed all focused Go tests and exact replay parity. Archive job 157198315213 independently verified original and final evidence, including post-archival readback at `52fc9facf3cb212318fb6ae92989b9d7cb2278a1`. [Permanent evidence](../../../qualification/mj3-3/).

Main baseline `b42e0f3ab0b66bf32a426547ce3db6c7b676b317` includes nine intervening commits from independently authorized DOOBR RM07; no overlapping files or unexpected differences in the relevant frontend, Go package, Go module or frozen specification were found. Exact qualified source blobs and archived evidence blobs are integrated; the isolated runner tree is not merged. The frozen ruleset and MJ-3.2 wall-engine source remain unchanged. Closure is scoped to the hand state machine and exercised scoring/settlement scenarios; expanded scoring catalogue qualification, match progression, service authentication/persistence, full frontend integration build, live gameplay and deployment remain subsequent milestones. No implementation tests are restarted by this administrative closure.
