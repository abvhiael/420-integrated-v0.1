# PT-04 — High Risk and Good Karma card engines
Status: QUALIFIED AND CLOSED (2026-12-25, effective on main merge) — PT-04 card engine and cross-engine recovery scope.

## Canonical source and scope
All 64 effects are transcribed from the original user-supplied card specification tables used to produce the High Risk and Good Karma master artwork (2026-12-25). The canonical cards JSON pins each approved individual PNG by asset path and Git blob identity; JS and Go copies must be byte-identical. The original effect text is the rules authority where generated lettering differs. PT-03 board/economic definitions unchanged except state schema version 1→2. PT-03 snapshots had no release or deck state and are not silently migrated; no live PT-03 match was activated.

Two seeded Fisher–Yates shuffles with a shared unsigned 32-bit xorshift stream provide deterministic cross-engine deck order. The caller supplies the nonzero seed; the default seed is for deterministic core use, not a production random authority. A draw command resolves only the top of the deck, rejects a client-selected card and is sequence checked; ordinary cards cycle to the bottom. The two retained cards are removed until used or returned, and can be exchanged by mutually confirmed trade. Bankruptcy transfers the card to a player creditor or returns it to the bottom for a bank/pot debt.

Forward movement collects Harvest income on crossing/landing once; backward movement never grants it, and explicit Harvest Moon pays exactly once. A movement card uses the existing landing resolver (purchase, auction, rent, taxes, Chill Zone, Lockup or further card landing). No artificial card-to-card destination is introduced: the approved board and the specified movement destinations do not directly land on another card space. The actual movement-to-rent/debt, movement-to-tax/debt and movement-to-purchase/auction chains are qualified. The previous roll supplies utility rent. Direct Lockup never awards Harvest income. Extra turn is distinct from doubles, cancelled by Lockup; skip consumes the next scheduled turn (not a doubles roll within the current turn).

Fixed High Risk charges and asset-based penalties route to the central pot; the explicitly specified pay-each-opponent card is a player-to-player exception. Good Karma awards from bank do not debit the pot. Opponent obligations resolve clockwise from drawer; an insufficient payer becomes the only debt actor while the original turn is retained. Settlement resumes exactly at the next unpaid obligation, never re-draws. If insolvent, PT-03 liquidation/collateral rules apply to the first unpaid creditor; remaining obligations involving the bankrupt seat are dropped. Completed match ends pending obligations. Grow Rooms and Cannabis Complex are counted separately (level 4 is one Complex, not four rooms); only colour-group properties count for property cards; mortgaged properties remain owned. No cash is real money.

Recovery validates full deck/held-card uniqueness and conservation, pending debt continuation, card-queue creditor/debtor/order/amount, and core snapshot shape. Authentication, private deck projection, server RNG and durable storage are future integration boundaries; state passed to the engine is authoritative, not an untrusted client snapshot. PT-02 public preview remains gated.

## Acceptance register

| Requirement | Evidence | Result |
|---|---|---|
| Canonical 32 Good Karma and 32 High Risk effects | 64 individually exercised card fixtures, exact approved artwork blob pins | PASS |
| Construction, shuffle, draw and cycling | Seeded JS/Go parity, conservation, rejection of card selection | PASS |
| Retained release cards | Hold, use, transfer by trade, return or transfer on bankruptcy | PASS |
| Movement chains | Destination purchase/auction, rent/debt, tax/debt and Harvest/Chill Zone | PASS |
| Monetary penalties | Fixed, property-based and development-based penalties, central pot routing and opponent-payment exception | PASS |
| Insufficient funds and continuation | Debt actor, ordered opponent payment queue, liquidation and bankruptcy | PASS |
| Turn control | Additional turns, missed turns, doubles and Lockup interactions | PASS |
| Recovery | Serialized state roundtrip digest parity and corrupt inventory rejection | PASS |
| Core regression and complete matches | 2-, 4- and 6-seat games with actual card effects | PASS |
| Independent Go parity | 1,945 accepted and 159 rejected command outcomes, full-state SHA-256 match | PASS |

## Evidence and integration

- [Qualification run #51878635809](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51878635809), exact qualified source `15b92af9390c9428fc21b4cf5449ee40b688d30c`, archive `82c0aa33edc4c3823e36a0a4e0f1a560ba24d177`. 12/12 JavaScript and 3/3 Go test groups, 123 scenarios, 64 individually exercised cards, 2,104 matching command outcomes and three complete matches. Match lengths: 320, 573 and 848 commands for 2, 4 and 6 seats.
- [Permanent evidence](../../qualification/pt04/run-51878635809/), [parity summary](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt04/run-51878635809/PARITY.json). All 11 archived evidence members and all 10 source SHA-256 checksums independently recomputed and matched.
- Canonical card data SHA-256 `22615610a472a94296eaf7d82450b382adc1625bccf8904c41ef83265a1e5123`; rule data SHA-256 `37a4aa754beffd6b72c8b93533324ad81d9647e564e55eba0a1fd0f00ad829c7`. Card data copies byte-identical; PT-03 board/economic data unchanged apart from schema version 2. No prior artwork, shell or build source modified.
- [Exact integration receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt04/INTEGRATION.json). Only dedicated engine qualification and bounded publication allocation verification executed; no full frontend build, browser rerun, unrelated service or deployment qualification. No public match activation or production randomness/storage/authentication claim.
