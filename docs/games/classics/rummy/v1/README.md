# Rummy v1.0.0 — normative rules and state contract

The immutable [rules profile](profile.json), [command/state contract](contract.json) and [deterministic fixtures](fixtures.json) are the single shared authority for the future JavaScript and Go implementations. The fixture oracle is a specification validator, not the game engine; run `node validate.mjs` in this directory. Both engines must consume the same fixtures in RUM-03. No public play activation in RUM-02.

## How to play

Choose Classic (52 cards) or Joker Rummy (54), two to four players, and quick one-hand, 3/5/10-hand or 100/250/500-point matches. Default is five hands. Deal ten cards each for two players, seven each for three or four. Dealer rotates clockwise; first turn is left of dealer. Draw exactly one card from stock or top discard. You may form sets of 3–4 same-rank distinct suits or runs of 3–13 consecutive same-suit cards, ace low only. You can extend any meld, not rearrange existing melds. Discard one card to finish the turn unless you have emptied your hand by melding or laying off. You cannot immediately discard the same card drawn from the discard pile. Joker mode permits one joker per meld, with at least two natural cards and an explicit permanent represented identity. No joker replacement or reassignment. Classic excludes both jokers.

Winner scores opponents’ remaining cards: ace 1, number face value, J/Q/K 10, joker 25. Going rummy doubles the award when the winner had not previously melded or laid off before this turn. A hand with exhausted stock after its one permitted recycle, no available draw, or 200 completed nonwinning turns is blocked; no points awarded. Keep top discard when recycling and shuffle the rest. If only one discard remains and stock is empty before recycling, draw that discard; drawing stock is illegal. If stock runs out after recycling, settle at the next draw-phase boundary even if discard exists. Match ends at configured number of hands, first point target reached, or 100 hands in points mode. Highest total wins; ties share the win. No stakes or wallet.

## Customization

At setup choose one of 25 avatars, six registered card backs, and green/red/brown/orange table felt; previews, persistence and Options access are required in RUM-04. Default card back and green felt; avatar choice explicitly confirmed. Card backs and table colours are per viewer, not part of the scoring or authority state. AI avatars assigned deterministically. Local play untimed, wallet-free; authenticated online turns 90 seconds, disconnect grace 120 seconds. No automatic takeover; timeout or abandonment ends match without extra awards. Reconnect same seat before deadline without resetting timers. These are selected v1 design decisions, not universal Rummy rules.

## Model invariants

Canonical card IDs use lower-case suit-rank; jokers joker-red and joker-black. Physical conservation, immutable assignments, atomic validation, monotonic revision, exact idempotency, private stock and private opponent hands are mandatory. Public/seat projections are allowlisted. No production shuffle seed or permutation accepted from a client. Explicit fixture permutations avoid cross-language RNG assumptions. Unknown versions fail closed. Keep v1 immutable after freeze; future incompatible behavior requires a new version.

Fixture records contain id, op, input, expected. Operations are isolated contract vectors, not full engine traces; deal fixture hands are normalized to canonical card order; deck and discard order remain exact. Projection fixtures exercise the sensitive subset of the full allowlist. Complete command replay, conservation, and Go/JavaScript parity are RUM-03 acceptance, not represented as executed here.

## Authority edge cases

The earliest due deadline wins even if multiple deadlines are already overdue; equality gives priority to turn timeout, then lowest seat. A rejected gameplay command is atomic. Leaving an unfinished hand ends the match as abandoned without a new settlement or winner statistics. Reconnection never restores an expired or abandoned seat. START/NEXT_HAND and injected permutations are authority-only; cosmetics use a separate metadata revision and never affect game authority.
