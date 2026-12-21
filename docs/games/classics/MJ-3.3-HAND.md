# MJ-3.3 — Turn and claim engine

**OPEN — implementation committed; focused qualification pending.**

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
