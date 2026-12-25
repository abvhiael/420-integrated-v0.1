# MJ-3.1 — Canonical ruleset (frozen)

**CLOSED — version 1.0.0 frozen on 2026-12-21 under explicit owner-authorized reference exception.**

Version identifier: `hong-kong-mahjong-bonggoggles-v1`. Effective as the normative rules specification. The [machine-readable frozen ruleset](mahjong/hong-kong-mahjong-bonggoggles-v1.json) defines all requested decisions as one profile, not optional variants. It does not activate a production engine or UI.

## Reference exception and comparison sources

The selected Hong Kong Mahjong Table special-hands page remained inaccessible on 2026-12-21 through the base URL, www hostname and homepage; exact-URL/domain searches did not recover its contents. The owner explicitly authorized adoption of the documented comparison-based Bonggoggles profile despite the unavailable selected reference. No claim is made that the selected reference was reconciled.

- [selected](https://hkmahjongtable.com/special-hands/) — UNAVAILABLE; requested catalogue authority
- [S1](https://hkmahjongrules.com/hands) — Comparison: predicates, values, stacking
- [S2](https://mahjonglogbook.com/en/guides/hong-kong-mahjong-scoring-table/) — Comparison: named hands and differing scores
- [S3](https://southerlymahjong.com.au/pages/mahjong-styles/hong-kong-mahjong) — Comparison: HKMA 2025 versus other Hong Kong traditions
- [S4](https://mahjonglogbook.com/en/guides/hong-kong-mahjong-rules/) — Comparison: claims, rotation, payouts
- [S5](https://en.wikipedia.org/wiki/Hong_Kong_mahjong_scoring_rules) — Comparison: half-spicy table and high-hand exclusion
- [S6](https://mahjong-planet.com/rules/hong-kong/) — Comparison: wall, 3/13 cap, rotation
- [S7](https://mahjonglogbook.com/en/guides/hong-kong-mahjong-payout-table/) — Comparison: half-doubling
- [S8](https://mahjong4friends.com/guides/hong-kong-old-style-mahjong-guide) — Comparison: equal-claim priority
- [S9](https://mahjonglogbook.com/guides/hong-kong-mahjong-penalties/) — Comparison: kong-rob settlement

| Disagreement | Frozen resolution (project choice, not a claim about the selected page) |
| --- | --- |
| HKMA cap 10 vs informal 8–13 | 3 minimum, 13 cap |
| Full/half doubling, different payout scales | Half-doubling, ×10 virtual points, sole discard liability, opponents half each on self-draw |
| Dealer multiplier/retention varies | No multiplier; retain own win or draw |
| Multiple winners vs nearest-seat claims | Single winner; nearest seat; Mahjong > pung/kong > chow |
| Reserved dead wall vs shared wall | Shared 148 tile wall, replacement from tail |
| Concealment with flowers/kongs differs | 1 ordinary closed faan, concealed kong allowed; stricter special predicates |
| Seven Pairs absent in HKMA vs optional elsewhere | Seven distinct pairs, 4, enabled in frozen profile |
| Little Four Winds 6/8/10 | 6 inclusive of wind awards |
| Hidden Treasure 8/10 and discard eligibility | 10 exclusive-high; discard can complete pair only |
| Nine Gates varying wait constraints | 10 exclusive-high; strict nine-sided wait |
| All Honours/Terminals 10 or full limit | 10 exclusive-high plus winning-event awards |
| Three Great Scholars 8 or limit | 8 inclusive of dragon awards |
| Seven/eight-flower wins and varied scoring | Eight traditional tiles, 13 fixed immediate win; no seven-flower win |
| Jewel dragon criteria and values vary | Matching dragon set, three matching-suit triplet sets and matching-suit pair; 13 |
| Last discard, double kong, rob liability vary | Last ordinary draw only; double-kong 8 replaces single; added-kong rob is discard |
| Cannabis has no traditional equivalent | 4 distinct exposed bonuses, +1 each; all bamboo + all four = Green Goddess 13 |
| Limit overlaps vary | One best capped interpretation; no cumulative limits |

All numeric values and project decisions from the approved candidate are now frozen without modification. Starting points 25,000 and the ×10 scale are Bonggoggles choices, not traditional constants.

## Settlement and match

| Faan | Discard winner | Each self-draw payer | Self-draw winner |
| ---: | ---: | ---: | ---: |
| 3 | 80 | 40 | 120 |
| 5 | 240 | 120 | 360 |
| 7 | 480 | 240 | 720 |
| 10 | 1280 | 640 | 1920 |
| 13 | 3840 | 1920 | 5760 |

Four seats begin with 100,000 total virtual points. All settlements conserve this total. Draws transfer nothing. Finish after sixteen dealer rotations across East/South/West/North rounds; retentions add hands. No negative-balance cutoff or dealer multiplier.

## Frozen catalogue

| Hand | Base faan | Treatment |
| --- | ---: | --- |
| Seven Pairs | 4 | shape |
| Little Three Dragons | 5 | additive |
| Three Great Scholars | 8 | additive |
| Little Four Winds | 6 | additive |
| Great Four Winds | 13 | limit |
| All Honours | 10 | exclusive-high |
| All Terminals | 10 | exclusive-high |
| Jade Dragon | 13 | limit |
| Ruby Dragon | 13 | limit |
| Pearl Dragon | 13 | limit |
| Hidden Treasure | 10 | exclusive-high |
| Nine Gates | 10 | exclusive-high |
| Four Kongs | 13 | limit |
| Thirteen Orphans | 13 | limit |
| Heavenly Hand | 13 | limit |
| Earthly Hand | 13 | limit |
| Great Flowers | 13 | limit |
| Green Goddess | 13 | limit |

Green Goddess: a valid all-Bamboo structural winning hand plus all four distinct exposed cannabis bonuses. Open or closed, self-draw or discard; ordinary flowers/seasons irrelevant. No honours. Exactly one 13-faan limit.

## Formal closure

Owner authorization, 2026-12-21: “i give explicit authorization.” This approves the exact candidate at `f688ada35eec03682f00881e00bc82ba51f36b3b` despite the unavailable selected reference. Revision `1.0.0` is effective and normative for subsequent implementation. The source exception is explicit and accepted, not a claim of source equivalence. No scoring, catalogue, settlement or gameplay decision was changed during freeze. Static checks verified the complete tile inventory, 18 hand IDs and all 308 eligible seat/settlement formula combinations. [Freeze evidence](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-1/FINAL-FREEZE.json). MJ-3.2 onward must implement and qualify this exact specification; no engine, deployment or gameplay acceptance is claimed here. Any future normative change requires a new authorized version.
