# RS-1 — Rollin’ Stoned implementation specification v1

BC-10 canonical identity: rollin-stoned. Public title: Rollin’ Stoned. Legacy yahtzee is a historical identifier, not a second playable game. No gameplay activation in RS-1.

## Rules configuration v1
Classic: 1 column, multiplier 1; Double: 2 columns, multipliers 1,2; Triple: 3 columns, multipliers 1,2,3; Deluxe: 6 columns, multipliers 1–6. These weighting and joker policies are proposed pending explicit rule confirmation; do not activate gameplay until resolved. Match configuration is immutable. Five dice, up to three rolls per turn, reroll unheld dice only; assign exactly one unused cell per turn, including zero if necessary. Each column contains 13 categories: ones through sixes (sum matching dice), three/four of a kind (sum all dice if threshold met), full house (exactly 3+2, 25), small straight (four consecutive distinct values, 30), large straight (five consecutive distinct values, 40), chance (sum), Rollin’ Stoned (five identical, 50). Upper bonus 35 at subtotal >=63 per column. Proposed repeated five-of-a-kind bonus 100 when prior qualifying cell contains 50; joker eligibility and cross-column assignment require explicit freeze before RS-3. Finish when all participants fill all cells; equal totals share rank. No extra score action or client-calculated authoritative score.

## Integration ledger
Frontend: classics, shared-game-ui, routes, classic-rooms, app, build and future RS artwork/rules/AI/dice/UI modules. Backend: classic_rooms, store, future classic rule/bot registration and authoritative session adapters. Persistence: additive room identity migration; later immutable variant, revision, dice, held mask, roll count, scorecard and idempotency. Reuse room chat, authentication, My Games, history and rematch boundaries. No wagering or wallet dependency.
Local randomness: Web Crypto with rejection sampling for unbiased d6. Online: server-controlled unbiased randomness, committed before animation, persisted atomically with revision and idempotency; retries recover original outcomes. Never expose future randomness.

## Qualification matrix
RS-1: catalogue uniqueness/order, legacy lookup, route and room identity, PostgreSQL migration, inventory. RS-2: PNG integrity/alpha, dimensions, blob pins, publication and visual layout. RS-3: exhaustive 7776 ordered dice combinations and all four formats. RS-4: paired-seed AI differentiation and bounded computation. RS-5: browser-local gameplay, 1.5s animation, reduced motion and 2D fallback; no navigation. RS-6: authenticated 2/3/4-player and persistence. RS-7: restart/retry/account isolation and history. RS-8: celebrations/audio/pacing. RS-9: security, adversarial and capacity. RS-10: deployed acceptance and rollback.
Targets: local control feedback <=100ms, 60fps desktop/30fps fallback, applicable 512 MiB backend capacity. Artwork allowance must be derived from actual inventory and approved without weakening other budgets. Preserve exact tested revision, workflow references and checksums without redundant CI.

## Artwork reconciliation
Expected root: bong-goggles/web/assets/games/rollin-stoned/. Approved primary logo and wallpaper; logos, dice, ui, effects, decor, textures. Actual repository inventory, dimensions, alpha, duplicate hashes and Git blob pins remain unverified; do not claim asset acceptance until enumerated.
