# PT-03 — Canonical board and rules engine

Status: QUALIFIED AND CLOSED (2026-12-25, effective on main merge) — PT-03 core rules and parity only. Card effects, animated presentation, public game activation and multiplayer remain subsequent milestones.

## Board authority
The 1254×1254 PT-01 board blob and all 29 deed asset names are pinned in the JSON. Board perimeter is numbered clockwise from bottom-right Chill Zone: Busted at 10, Harvest Day at 20, Lockup at 30. The approved board image has START printed at both Chill Zone and Harvest Day; explicit user start-in-Chill-Zone instruction takes precedence. Coordinates are approximate source-pixel tile centers, not pixel-perfect hitbox polygons. Board purchase values and printed rent schedules transcribed from approved artwork; four network rents 25/50/100/200; utilities 4×/10× dice total. Taxes: excise 200, business income 200, regulatory fees 150.

## Rules
Original roadmap starting cash 1500, Harvest Day crossing 200, bail 50; two through six seats consistent with qualified PT-02 interface. Unprinted rules assumptions: complete unmortgaged colour group doubles unimproved rent; three Grow Rooms then Cannabis Complex; even development and liquidation; per-step development 50/100/150/200 by district; resale half; mortgage half price, rounded-up 10% redemption premium. Network/utility count includes mortgaged assets owned, but a landed mortgaged asset earns no rent. Auctions rotate among active seats; bids must be cash-backed, increments at least one, passes irrevocable, winning bid settles when every other eligible seat passes. Trades are atomic, mutually confirmed and include cash and undeveloped assets; mortgage status follows transferred property. Debt blocks turn until paid or bankruptcy after available liquidation exhausted; creditor receives remaining cash and collateral or bank reclaims property. Last solvent player wins. Lockup: doubles release without extra turn; third consecutive doubles sends directly; third unsuccessful jail roll requires bail then movement. Taxes, licensing and bail feed central pot; Chill Zone pays it in full; later PT-05 visual/currency-denomination work remains separate. No real money/wallet.

PT-04 owns all 64 card effects; PT-03 exposes explicit card landing and core-only acknowledgement for mechanical testing, not a finished card implementation. PT-02 preview remains gated. Dice are supplied by a trusted caller; server RNG, authenticated sessions and animation are outside PT-03. No public match activation.

## Submilestone acceptance register

| Submilestone | Acceptance | Result |
|---|---|---|
| PT-03.1 | 40 spaces, 29 approved deed assets, source board pinned; clockwise coordinates | PASS |
| PT-03.2 | 2–6 seat state, turn sequencing, stale and wrong actor rejection | PASS |
| PT-03.3 | Deterministic supplied dice, valid 1–6 outcomes, movement and wrap | PASS |
| PT-03.4 | Harvest crossing and landing, Chill Zone pot, Busted, Lockup visit and taxes | PASS |
| PT-03.5 | Acquisition, base, group and developed rent, mortgage suppression | PASS |
| PT-03.6 | All four distribution network rent tiers and both utility multipliers | PASS |
| PT-03.7 | Cash-backed auction, increasing bids, irreversible passes and no bidder outcome | PASS |
| PT-03.8 | Three Grow Rooms then Cannabis Complex, balanced development and resale | PASS |
| PT-03.9 | Mortgage principal, premium, liquidation and prohibited encumbrance of developed groups | PASS |
| PT-03.10 | Atomic cash/property exchange, explicit counterparty approval and cancellation | PASS |
| PT-03.11 | Third doubles, ordinary and mandatory bail, jail attempts and doubles release | PASS |
| PT-03.12 | Debt suspension, mortgage settlement, insolvency and creditor/bank liquidation | PASS |
| PT-03.13 | Last solvent seat wins; final state rejects further commands | PASS |
| PT-03.14 | Independent JavaScript/Go engine full-state parity and completed core matches | PASS |

## Evidence and integration

- [Qualification and archival #51876360643](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51876360643), exact qualified source `700e8fa3922252337627fb60429c374cd15a3a5c`, archive `919796472de563ee303f75cbfa21f1414e770e9c`.
- [Permanent evidence](../../qualification/pt03/run-51876360643/), [parity summary](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt03/run-51876360643/PARITY.json): 8/8 JavaScript test groups, 2/2 Go test groups, 41 scenarios, 1,647 accepted transitions and 22 rejections; all initial and resulting full-state SHA-256 digests matched, rejected transitions preserved input, no divergence. Completed core matches: 2 seats (443 commands), 4 seats (617 commands), 6 seats (493 commands). These matches use PT-03 core-only card acknowledgements; full PT-04 card effects have not been qualified.
- All 11 archived evidence members independently fetched and SHA-256 recomputed; all matched. Canonical JS/Go data byte-identical, SHA-256 `753e83334e3e86602f85c17428dbb86e48091d700084108701a262964c1acf26`. All 29 deed blobs and board blob verified, PT-01/PT-02 sources unchanged.
- Only isolated engine qualification and scoped static module allocation were executed; no full frontend build, previous artwork or browser requalification, backend service, deployment, or unrelated suites. No production release claimed. [Exact integration receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt03/INTEGRATION.json).
- Canonical implementation defaults are documented above; artwork has conflicting START lettering, resolved using user direction. Coordinates are approximate tile centres. Unprinted economic values are explicit design assumptions, not asserted to be printed on deeds or separately user-approved. 
