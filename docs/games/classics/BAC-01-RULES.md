# BAC-01 — Canonical rules and architecture

Rules authority: `baccarat-punto-banco-v1`, version 1.0.0. See [machine-readable profile](baccarat/v1/profile.json), [shared fixtures](baccarat/v1/fixtures.json), [acceptance register](BAC-ACCEPTANCE.md), and [roadmap](BAC-ROADMAP.md). This is a specification freeze, not a playable release.

## BAC-01.01 — Identity
Catastrophe Jack's Back Alley Baccarat; game key `baccarat`; Main Classics (`main`). The existing planned catalogue entry in `bong-goggles/web/core/classics.js` is retained and must not activate prematurely. Its legacy display title Baccarat and 2–8 descriptor are superseded by this profile for implementation; update the actual display metadata at BAC-06, qualify shared catalogue consumers and activate only at BAC-12. Logo and wallpaper are at the Baccarat asset root. No relationship to 420Bet or financial gaming.

## BAC-01.02–07 — Rules and shoe
Traditional eight-deck Punto Banco. Player (Punto) and Banker (Banco) are dealt hands, not participants. A standard 52-card deck has A, 2–10, J, Q, K in C,D,H,S; eight copies give 416 unique physical identities (shoe ID, copy index 0–7, suit, rank). No Jokers. An ace scores 1, 2–9 face value, 10/J/Q/K zero. Sum modulo 10; no bust. Shuffle without bias using appropriate system randomness in normal play; deterministic injected shoes for fixtures only. No future shoe contents in public online projections.

On a fresh shoe reveal and discard the first card, then discard the additional number specified by its rank (A=1; 2–9 face; 10/J/Q/K=10). These burn and cut procedures are the selected digital house convention. Virtual cut marker at 14 remaining; when crossed, complete the current round and one final round if at least six cards remain. Never start a round with fewer than six cards; replace shoe between rounds, never mid-round. Track stock, burns, discards and current hands with conservation of all physical IDs.

Deal alternately P,B,P,B. If either initial total is 8 or 9, both stand (natural). Otherwise Player draws on 0–5 and stands on 6–7. When Player stands, Banker draws on 0–5 and stands on 6–7. When Player draws, use the Player's **third card value**, not final total:

| Banker initial total | Draw if Player third-card value is |
| --- | --- |
| 0–2 | 0–9 |
| 3 | 0–7 or 9 |
| 4 | 2–7 |
| 5 | 4–7 |
| 6 | 6–7 |
| 7 | Never |

Higher final score wins; equal scores tie. No player decisions to hit or stand. Four to six cards per completed round.

## BAC-01.08–09 — Settlement and isolation
Free, non-transferable, non-purchasable, non-redeemable, session-scoped counters only. No wallet, tokens, currency, cash equivalents, 420Bet integration, prizes of value, paid top-ups or ads tied to play. Practice can opt out of counters. Default 5,000 chips, denominations 1/5/10/25/50/100/500; one outcome selection per participant per round, optional abstention. Whole-chip stakes only, minimum one, never exceeding available balance. User can reset a local session for free; no automatic replenishment, loss-chasing prompts or misleading predictive claims. Tournament reset cannot change standings mid-event.

Use exact integer hundredths of a chip, range-checked. Reserve stake on confirmed selection, reject insufficient funds, release unconfirmed selections at lock; debit once. Credit stake plus profit on winning selections: Player 1:1, Banker 19:20 (5% commission), Tie 8:1. A tie pushes ordinary Player/Banker stakes; other losing stakes credit zero. Example: stake 100 minor units on Banker, win credit 195 minor units, net profit 95. Settlement is atomic per participant and round; repeated settlement must not alter balance. A voided round refunds reserved stakes exactly once, records reason and does not become a result-history entry.

## BAC-01.10 — Authority and integration
Local practice and single-player require no login, wallet or network. Local authority owns shoe, rules and settlement, with optional atmospheric computer participants following identical rules. Persist versioned settings, balances, shoe, cursor, round phase and history in local storage using existing game conventions; validate on restore, recover or safely reset invalid state with notice. Online uses existing authenticated BongGoggles account/social service, public/private tables, invitations and room chat; 1–7 occupied seats, shared dealt hands, separate balances. 420ID/passkey authentication as already supported for online. No new paid infrastructure assumed.

Canonical phase order: OPEN -> LOCKED -> INITIAL_DEAL -> NATURAL_CHECK -> PLAYER_DRAW_OR_STAND -> BANKER_DRAW_OR_STAND -> RESOLVED -> SETTLED -> COMPLETE (natural bypasses both draw phases). VOID is a terminal exceptional transition before successful settlement. Commands include join/leave, select, clear, confirm, open/lock/deal and recovery; validate phase, authority, participant identity, round ID, expected revision and unique command ID. Server owns timers, RNG, shoe, decisions and settlement; clients cannot set results or balances. Persist transactionally with revision, round ID and idempotency key; on retry return previous committed outcome, on reconnect reload authoritative projection. Private rooms require membership/invitation; spectators read public results only, no future cards. Chat uses existing moderation and safe text rendering. Local and server engines use identical versioned JSON fixtures; no parallel financial or messaging infrastructure.

## BAC-01.11 — Presentation
Approved Catastrophe Jack wallpaper and logo; full-screen table with unobstructed characters above lower table overlays, dedicated right sidebar on desktop with rules, info, result history and chat. Responsive accessible mobile/tablet layout, keyboard support and reduced motion. Dynamic cards, totals, balances, outcomes, chips, round number and chat; support third-card placement. Select avatar (25), card back (8), and felt colour (green/red/purple/blue/black), at start and in settings; persist preferences. Use CSS for interaction states if artwork absent; exact binary and semantic asset QA belongs to BAC-02. Return to Games always available. Historical roadmaps are descriptive, not predictive; scripted computer dialogue must not promote chasing losses. Free fixed-round tournaments use equal starting counters, no prizes of value; ties share final rank unless explicitly approved otherwise. No Chemin de Fer, Banque, Super 6, side bets or real stakes in v1.

## BAC-01.12 — Qualification
The specification profile and fixtures define the implementation contract. BAC-03 through BAC-05 must independently exercise the full rules matrix, shoe conservation, round transitions and accounting; BAC-08 must establish cross-language parity. See linked register and roadmap. No runtime tests or production deployment are asserted by this document.
