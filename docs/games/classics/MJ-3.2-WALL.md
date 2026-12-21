# MJ-3.2 — Physical tile inventory and shared-wall engine

**CLOSED — focused wall-engine qualification, permanent archival and repository integration (2026-12-21).**

Normative rules: `hong-kong-mahjong-bonggoggles-v1` revision 1.0.0, specification Git blob `d93a159a74e08ced2f2595b3838f1f449df022a3`. No ruleset decisions changed. Character faces use the existing art identifier `wan`.

- Physical IDs are face plus copy number (`bamboo-1#1` through `#4`, singleton bonuses `#1`). 34 ordinary faces × 4, plus 12 singleton bonuses = 148. The tile back is not an inventory face.
- An immutable-by-transition authoritative permutation uses cryptographic random words and rejection-sampled Fisher–Yates; dealer choice is unbiased. The fixture-only xorshift32 RNG uses an unsigned 32-bit seed, zero mapped to 0x6d2b79f5. No seeded constructor should be called by an authoritative game creation endpoint.
- Each of four wall segments has 37 positions, with 18 double stacks followed by one singleton. The dealer-relative segment order is East, South, West, North. Shared live head and exclusive replacement tail never cross, wrap, or reserve a dead wall. Projection reports capacity and remaining occupancy by stack.
- Initial deal is three four-tile batches per seat, then one each and dealer extra, followed by seat-ordered exposure and recursive replacement. Normal hands have 14/13/13/13 ordinary tiles. Pending raw deal ownership is retained if a terminal Great Flowers interrupts the initial deal.
- Ordinary live draws consume head; a bonus moves immediately into exposed bonus ownership and initiates a replacement chain from tail. Great Flowers ends the hand on the eighth traditional bonus, even before a replacement. Exhaustion ends a required replacement when no tile remains; after the last ordinary discard, the claims phase must be resolved before exhaustion.
- Validation checks exact permutation, consumed/unconsumed membership, unique tile ownership, correct zones, hand counts, turn/phase and terminal invariants. Rejected commands do not mutate input. A discard is transferred from hand into chronological discard ownership; trusted no-claim resolution advances turn. This is not a client network API. Subsequent rules-engine milestones must adjudicate claims, meld ownership, committed-kong replacement, scoring and settlement before using these transitions for live gameplay.
- JavaScript: `bong-goggles/web/core/mahjong-wall.js`. Go: `services/bong-goggles-account-social/mahjongwall` (standalone standard-library package). Focused tests validate inventory, deal, bonus chains, invalid states, exhaustion and complete no-claim traversals. A dedicated parity script compares complete JSON state traces across five seeds, not only final counts.
- A bounded 12 KiB allowance is added for the new JS wall module in the existing Mahjong publication accounting. Other budgets and prior qualification evidence remain unchanged. No UI route activation or full frontend requalification is required for this isolated rules step; the next applicable integration build must enforce the new allowance.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Physical inventory, 46 art face IDs and 148 unique physical IDs | PASS |
| Secure and deterministic fixture shuffle; dealer selection | PASS |
| Four 37-position wall segments, odd-stack layout, shared cursors | PASS |
| Dealer-relative batch deal and 14/13/13/13 ordinary hands | PASS |
| Immediate bonus exposure, recursive replacements, Great Flowers | PASS |
| Final ordinary discard claim window and final-bonus exhaustion | PASS |
| Duplicate, missing, fabricated and mis-zoned tile rejection; immutable transition inputs | PASS |
| JavaScript focused tests | 12/12 PASS |
| Go focused tests | 7/7 PASS |
| Full seeded no-claim traversals | 96 per language PASS |
| JS/Go deterministic full replay state parity | 1,260 identical states, five seeds PASS |
| Module publication allowance | Source size ≤12 KiB and validator syntax PASS; full integration build remains at applicable later milestone |
| Permanent archive and independent integrity verification | PASS — six SHA-256 entries verified before and after archival |

Candidate `a290020000ee3c79c6229a9c72dba9c3fa73efad`; [qualification run 50918188791](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50918188791); independent archive job 157180837994; archive commit `f9a95c984454b5934ce340c6748df364c53fa818`. [Permanent evidence](../../../qualification/mj3-2/).

Main baseline `683dab98adc0fcff7a42dc43a74ef9556d4bb9af`: 15 intervening commits reconciled with no overlapping changes or unexpected differences in the affected frontend, Go service, Go module or frozen specification. The exact qualified source blobs and original evidence blobs are integrated, not the isolated runner tree. No rules were changed. No additional qualification is needed for this administrative closure. Claims, melds, committed-kong replacements, scoring, live gameplay and production deployment remain outside MJ-3.2 scope.
