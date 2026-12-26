# PT-03 — Canonical board and rules engine

Status: implementation in progress; qualification and formal closure pending.

## Board authority
The 1254×1254 PT-01 board blob and all 29 deed asset names are pinned in the JSON. Board perimeter is numbered clockwise from bottom-right Chill Zone: Busted at 10, Harvest Day at 20, Lockup at 30. The approved board image has START printed at both Chill Zone and Harvest Day; explicit user start-in-Chill-Zone instruction takes precedence. Coordinates are approximate source-pixel tile centers, not pixel-perfect hitbox polygons. Board purchase values and printed rent schedules transcribed from approved artwork; four network rents 25/50/100/200; utilities 4×/10× dice total. Taxes: excise 200, business income 200, regulatory fees 150.

## Rules
Original roadmap starting cash 1500, Harvest Day crossing 200, bail 50; two through six seats consistent with qualified PT-02 interface. Unprinted rules assumptions: complete unmortgaged colour group doubles unimproved rent; three Grow Rooms then Cannabis Complex; even development and liquidation; per-step development 50/100/150/200 by district; resale half; mortgage half price, rounded-up 10% redemption premium. Network/utility count includes mortgaged assets owned, but a landed mortgaged asset earns no rent. Auctions rotate among active seats; bids must be cash-backed, increments at least one, passes irrevocable, winning bid settles when every other eligible seat passes. Trades are atomic, mutually confirmed and include cash and undeveloped assets; mortgage status follows transferred property. Debt blocks turn until paid or bankruptcy after available liquidation exhausted; creditor receives remaining cash and collateral or bank reclaims property. Last solvent player wins. Lockup: doubles release without extra turn; third consecutive doubles sends directly; third unsuccessful jail roll requires bail then movement. Taxes, licensing and bail feed central pot; Chill Zone pays it in full; later PT-05 visual/currency-denomination work remains separate. No real money/wallet.

PT-04 owns all 64 card effects; PT-03 exposes explicit card landing and core-only acknowledgement for mechanical testing, not a finished card implementation. PT-02 preview remains gated. Dice are supplied by a trusted caller; server RNG, authenticated sessions and animation are outside PT-03. No public match activation.

## Submilestones
PT-03.1 board and coordinates; .2 state/turn; .3 dice; .4 corners; .5 purchase/rent; .6 utilities/networks; .7 auctions; .8 development; .9 mortgages/liquidation; .10 trade; .11 lockup/doubles; .12 debt/bankruptcy; .13 victory; .14 independent JavaScript/Go parity. Qualification pending.
