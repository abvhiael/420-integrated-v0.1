# TB-02 — Canonical Tarabish rules and architecture

Status: QUALIFIED AND CLOSED — specification and shared fixtures qualified, PR #1868 merged into main. Engine and production release not qualified by this milestone. Parent BC-18. Dependency: [TB-01 artwork foundation](TB-01-ARTWORK.md), closed. Rules profile identifier: `tarabish-cb-v1`. The following requirements are normative for TB-03–TB-11. No changes to existing playable games, artwork or launch permissions.

## 1. Authority and profile decisions

Community foundation: [How To Play TARABISH, goCapeBreton](https://capebreton.lokol.me/tarabish-rules) (search-index excerpts available; full page retrieval unavailable during TB-02 research); corroboration: [Play Some Bish rules](https://playsomebish.com/learn/rules.html), [Tarabish, Wikipedia](https://en.wikipedia.org/wiki/Tarabish), [King of Hearts tournament variants](https://www.kingofhearts.ca/rules-to-break.html). These are descriptions of local practice rather than a single governing federation. The digital adaptations below resolve operational ambiguities explicitly; they are not assertions of universal Cape Breton custom.

| Parameter | Canonical value |
| --- | --- |
| Seats | N=0, E=1, S=2, W=3; clockwise increment modulo 4 |
| Teams | NS=0, EW=1; seat modulo 2 |
| Cards | 36 unique cards, 6 through A in C,D,H,S |
| Deal | Three rounds of packets of three, beginning clockwise after dealer |
| Visible before call | First two packets (six); private final packet (three) |
| Tricks | Nine, four cards each |
| Match target | 500; compare cumulative scores at end of completed hand |
| Deal points | 162 base; maximum 282 including allowed declarations |
| Forced dealer | On by default |
| Forced above 400 | Off by default; explicit optional profile flag |
| Follow suit, trump if void, overtrump when possible | Mandatory, no partner exception |
| Runs and Bella | Manual declarations; no automatic awarding |
| Half-bate | Callers receive zero; defenders keep own raw points |
| Exact terminal-score tie | Play another hand (digital decision; not claimed as traditional) |
| Misplay | Prevented atomically; no speculative challenge transfers |

### Card ranks and identity

Card IDs use suit first, then rank: C6, D10, HJ, SQ, SA. Rank strings are 6,7,8,9,10,J,Q,K,A. Canonical deck order is C,D,H,S, each low-to-high run order. Card order for UI sorting is never scoring strength.

| Trump (strong to weak) | Points | Non-trump (strong to weak) | Points |
| --- | ---: | --- | ---: |
| J | 20 | A | 11 |
| 9 | 14 | 10 | 10 |
| A | 11 | K | 4 |
| 10 | 10 | Q | 3 |
| K | 4 | J | 2 |
| Q | 3 | 9 | 0 |
| 8 | 0 | 8 | 0 |
| 7 | 0 | 7 | 0 |
| 6 | 0 | 6 | 0 |

Run order is independently 6,7,8,9,10,J,Q,K,A; never use trick order. Trump totals 62, each plain suit 30, plus 10 to final trick winner's team.

## 2. Deal, bidding and forced calls

A new match starts at scores [0,0], handNumber=1 and version=0. Trusted host selects the first dealer uniformly and supplies a complete deck permutation from secure unbiased Fisher–Yates (OS/browser CSPRNG, rejection sampling). Tests inject explicit deck/dealer, never use real entropy or platform-dependent PRNG. Physical cutting is represented by a trusted randomized permutation; no player-controlled shuffle or cut in v1. Reject bad length, duplicate, unknown card, invalid dealer and invalid profile before creating a match. No user-supplied score/deck in production. Rotate dealer clockwise after every completed hand or all-pass redeal; never rotate in middle of a hand. Hand number increments for each deal including redeals.

Deal three packet rounds in seat order dealer+1, +2, +3, dealer. Packet 3 is withheld from every seat until trump is named; each player's kitty then joins their own six privately. During bidding only the active seat can name any one suit or pass, with no monetary bid, numeric bid, second auction, no-trump or raising. First valid call immediately fixes caller, callerTeam, trump and first lead (dealer+1), reveals all four kitties privately and begins play. Dealer cannot pass if forcedDealer is true and previous three passed. With forcedDealer false and four passes, enter redeal_pending with zero score change, no tricks or declaration points. Trusted advance starts a fresh shuffled deal with next dealer; a new deck is required.

When forceAbove400 is enabled, calculate forced team once at deal start: a sole team strictly above 400, or the higher scoring team if both above 400. Equal scores above 400 impose no special preference (explicit digital tie decision). If no earlier call has occurred, the last bidding opportunity of a forced team cannot pass (including if their last opportunity is dealer); earlier partners may pass. An opponent may call before that opportunity. Dealer obligation still applies. Scores never change during bidding. UI exposes only legal bid actions; server enforces them.

## 3. State and transitions

| State | Authorized action | Next state |
| --- | --- | --- |
| bidding | Active seat pass | bidding / redeal_pending |
| bidding | Active seat call(suit) | playing; first leader dealer+1 |
| playing | Active seat play(card, declaration fields) | playing / trick_complete |
| trick_complete | Trusted advance_trick | playing / hand_complete / match_complete after ninth trick |
| hand_complete | Trusted advance_hand(new deck) | bidding (terminal result already computed at settlement) |
| redeal_pending | Trusted advance_hand(new deck) | bidding |
| match_complete | No game actions; rematch is new match | terminal |
| abandoned | No game actions | terminal |

After fourth accepted play, compute winner and score raw card points; retain four-card table and winner at trick_complete. On ninth trick add last bonus exactly once; settle runs/Bella and contract when trusted advance_trick executes, transition directly to match_complete if terminal, otherwise hand_complete. Trusted advance_hand is forbidden for terminal matches. For display, ninth trick remains visible before settlement. No hidden extra rounds, mid-hand settlement or advance before full trick. UI timing: 500 ms between bot plays, 1,000 ms minimum trick_complete display including winner; timers are host concerns, not engine wall-clock input. Headless fixtures advance explicitly without sleeping. Local pause/resume/reconnect preserve authoritative state; no autoplay on reload. Rules transition order is independent of network time.

State includes profile/version, matchId (transport metadata), handNumber, phase, dealer, activeSeat (null outside bidding/playing), scores, callerSeat/callerTeam/trump (null before call), full original dealt packets (private), remaining hand cards, bids, current trick, completed tricks in order, leadSeat, trickNumber 1–9, raw trick totals, first/second play declaration receipts per seat, pending/settled run award, Bella eligibility/award/forfeiture, last bonus marker, last hand result and winnerTeam (null until match completion). All accepted commands increment version exactly once, including trusted transitions. Reject stale or malformed commands without mutation, random consumption, public event, timer reset or version increment. Match scores are nonnegative integers; JSON null is explicit where no value exists.

## 4. Legal move matrix

Let H be the active seat's remaining hand, L led suit, T trump, F = cards in H of L, R = cards in H of T. B is strongest trump already played, if any. A higher trump means strictly stronger under trump rank table.

| Situation | Legal set |
| --- | --- |
| Empty trick | H |
| L differs from T and F nonempty | F (no obligation to beat plain lead; cannot trump) |
| L equals T and R nonempty | R restricted to higher than B if any, otherwise all R |
| L differs from T, F empty, R nonempty, no trump on table | R |
| L differs from T, F empty, R nonempty, B present and higher trump available | Only trumps strictly above B |
| L differs from T, F empty, R nonempty, B present but no higher trump | All R |
| F empty and R empty | H; off-suit discards cannot win |
| Partner currently winning | Same rules; no exception |
| Wrong seat, absent card, wrong phase, stale version | Reject atomically |

Winner is strongest trump among played cards if any, otherwise strongest card of lead suit; off-suit nontrumps are never candidates. Compare against strongest trump already on table, not last card. Ties impossible with unique card IDs. Winner leads next trick. A completed trick's points belong to winner's team, not individual contributors. No early sweep/claim shortcut. The UI may show only current trick and last completed trick; full authoritative audit history is retained, but not exposed to opponents during a hand. At hand end reveal completed history and settlement receipts.

## 5. Runs: timing, validation and comparison

A run is a contiguous sequence within a single suit in run order. A maximal uninterrupted segment of length three scores 20; a segment of length four through nine scores 50, not additional overlapping twenties or fifties. Digital convention for a longer segment: compare using its highest four-card window's top rank; disclose the complete maximal segment when shown. Thus extra length itself never wins. Two separated maximal sequences in the same suit may score independently. No wraparound A–6, mixed suits, four-of-a-kind, or separate overlapping subruns. Validate against original nine-card holding, not remaining cards alone.

Before playing, a seat may stage a declaration in the UI; authoritative submission is atomic with the first play. Seat must explicitly set announceRun=true to reserve the declaration; omission/false forfeits all runs for that hand. Public event only says run announced (not cards, size or rank). At their second-turn play submission, seat supplies all claimed maximal runs as arrays of original card IDs, including any already played first card. Empty or omitted array is a voluntary lapse; no later recovery. Malformed, invented, nonmaximal, overlapping or unannounced claims are rejected atomically with the card play, allowing correction before the same turn ends. A valid subset may be declared; omitted valid segments are not scored. Cards within each segment must be in ascending run order; canonical segment order is suit C,D,H,S then ascending lowest rank, and the engine normalizes accepted segment-list order. Duplicate claims are invalid. Claims are privately validated and sealed; after all four second plays resolve the contest from valid timely reveals. This digital adaptation prevents losing run disclosure: only unique winning player's complete claimed runs become public; tied/losing claims stay private until hand end. Optional Bella exposure below is an explicit exception. No run contest is settled on first-trick strength or partnership aggregate.

Comparison key = (class 50 or 20, highest run rank index, isTrump 1 or 0), lexicographic descending. Player's best claimed segment defines their key; other segments affect award only. Equal best keys between two or more different players cancel all run awards, even if tied players are partners or another player has a lower key. A trump match beats any equal plain run. Lower tied keys do not cancel a unique higher winner. Award only the unique winning player's sum of declared run points; all other players score zero runs. Example: winning fifty + twenty = 70; three separate twenties = 60; two fifties = 100. No score before contest resolves.

| Run situation | Result |
| --- | --- |
| 6-7-8 vs A-K-Q | Higher top rank wins among twenties |
| 6-7-8-9 vs J-Q-K | Fifty wins |
| 9-10-J-Q trump vs same ranks plain | Trump wins |
| Equal same-class top rank in different plain suits | No runs awarded, even same partnership |
| Five-card sequence versus four-card sequence ending same rank | Equal class/rank, trump tiebreak only |
| Winner holds two disjoint declared runs | Both score |
| J,9,A in trump | Not a sequence |
| First play unannounced / second reveal omitted | No run award |

Traditional late-show consolation and private table negotiation are not supported in v1. The sealed comparison and strict timing are product decisions, not local folklore.

## 6. Bella

Bella is 20 points for the single seat originally holding both trump K and Q; never split between partners. Manual `bella=true` on legal play of the second of those cards (either order) is valid, even if opponent wins run contest or trick. No automatic award for possession or played pair; missing announcement at second card loses that opportunity. If player announced a run and submits a valid second-turn reveal with both bells in the same claimed segment, they may set `bella=true` with that reveal instead: publicly disclose that whole segment at that instant (including first card if already played), even if sealed contest later lost. This is the explicit digital interpretation of showing Bella in a run. Run and Bella awards are independent; Bella awarded once only.

If second bell is played before an eligible reveal, Bella can only be claimed at that play; after both bells played no late reveal claim. When second play both reveals an eligible run and plays last bell, either basis grants exactly 20 once. Invalid early announcement, nonholder announcement, repeat declaration, wrong phase or unrelated card are rejected atomically; first-bell signaling via chat is governed by moderation rather than artificial score transfer. Optional allowFirstBella house flag permits a valid holder's first-bell play announcement; off by default. It is mutually consistent with once-only award. No inferred claim from run existence or opponent messages.

## 7. Settlement and match completion

For each side raw = captured card points + final trick bonus (10) + awarded runs + awarded Bella. Total = rawNS+rawEW, 162..282; required calling share = floor(total/2)+1. Since only one player's nonoverlapping run segments count, at most two fifties fit in nine cards, yielding 100 plus at most one Bella 20. Example raw 101/81 with caller NS succeeds; raw 81/81 half-bate; raw 80/82 bate. Scores are nonnegative integer points; no deductions, doubled points, caps, or rollover of forfeited points. Award arrays ordered NS,EW.

| Caller raw relative to defenders | Award |
| --- | --- |
| Greater | Each receives own raw |
| Less | Callers 0, defenders entire total |
| Equal | Callers 0, defenders own raw only |

Apply award exactly once to cumulative scores. If neither reaches 500, continue. If either reaches 500, compare both totals after awarding all hand points. Higher cumulative wins, not whichever reaches threshold first or caller. If equal at or above 500, continue with an additional hand until unequal totals at a completed hand. Never terminate mid-hand. All-pass redeal does not settle or change scores. No automatic score when disconnected. A match abandonment (explicit consensual termination or service lifecycle policy) produces abandoned status, no invented hand award and no ranked victory; resignation/forfeit statistics, if supported later, require separate explicit policy. Traditional physical misplay challenge, false accusation penalty, thrown-hand points and table-talk forfeiture are documented variations, not executable scoring commands: server prevention and audited moderation replace them. A failed integrity invariant quarantines match, does not infer penalties or fabricate a winner. No turn clock is enabled by the v1 rules profile. On remote disconnect hold the turn until reconnection or an authorized lifecycle abandonment; do not silently auto-pass, auto-play or change the caller. TB-07 defines transport and lifecycle policy without altering scoring.

## 8. House rules

Frozen profile object fields: id='tarabish-cb-v1', forcedDealer=true, forceAbove400=false, allowFirstBella=false, target=500 (fixed). Boolean flags may be configured before creation only; reject unknown fields, nulls, nonbooleans and attempts to mutate settings in active matches. All users see selected flags before joining; rematches may use same or explicitly selected profile. Changing compulsory suit/trump/overtrump, half-bate, manual declarations, run order or target requires a new versioned ruleset, not a hidden toggle. All-pass option, forced-at-400, first Bella are the only v1 variants. Late-show rescue, unrestricted undertrumping, claim penalties, alternate tie breakers and score caps are recorded but disabled.

## 9. Frontend/backend contracts and deterministic interfaces

TB-03 implement equivalent pure JS and Go rules with explicit inputs: `newMatch(profile, dealer, orderedDeck)`, `legalActions(state, seat)`, `apply(state, command)`, `project(state, viewer)`, `settle(raw, callerTeam)`, `runKey(cards,trump)`. Names describe semantic API, not preexisting exported functions. No Date, global random, float, locale sorting, mutable alias or iteration-order dependence. JSON fixtures in repository path `packages/tarabish/testdata/tb02-vectors.json` are normative shared inputs and expected outputs. IDs, numbers, nulls, arrays and enum strings have identical meaning in both languages; sort legal cards by canonical deck order, legal call suits C,D,H,S. Commands use exact whitelisted fields; stable errors below; no partial event on rejection. The same transition path is used by local bot/human and server engine. Explicit false Bella is equivalent to no claim. announceRun is accepted only on first play; runs is accepted only on second play after announcement (omitted means lapse). An unsupported declaration field on another turn is invalid, not silently ignored.

| Command | Payload | Authority |
| --- | --- | --- |
| pass | {} | active seat, bidding, permitted pass |
| call | {suit} | active seat, bidding, C/D/H/S |
| play | {card,announceRun?,runs?,bella?} | active seat, playing; optional fields only at applicable timing |
| advance_trick | {} | trusted host only, trick_complete |
| advance_hand | {deck} | trusted host only, hand_complete or redeal_pending |
| abandon | {reason} | trusted service lifecycle, nonterminal, audited |

Envelope {rulesVersion,matchId,commandId,expectedVersion,type,payload}; actor derived from authenticated room membership or local trusted seat adapter, never client identity field. Internal host commands cannot be accepted via player endpoint. The server uses a per-match transaction/row lock, compare-and-swap version, command-id uniqueness scoped to match+actor; exact replay returns original receipt with no duplicate effects, conflicting command-id reuse rejected. Response {accepted,version,eventIds,view,error}; errors include INVALID_COMMAND, WRONG_PHASE, WRONG_TURN, INVALID_CARD, ILLEGAL_MOVE, FORCED_CALL, INVALID_DECLARATION, STALE_VERSION, UNAUTHORIZED, COMMAND_ID_CONFLICT, TERMINAL. Validate envelope/schema then auth/seat, command replay, version, terminal, phase/turn, payload and rule legality in that order. No secret-dependent error to nonactive seats. Read-only legalActions returns empty for unauthorized/wrong seat or phase. Trusted system commands are separately typed. Version monotonic per match; event ordinal for each transition; deterministic event order card played, declaration event, trick complete, settlement/match result when applicable.

TB-07 proposed integration: authenticated wallet-free room create/join, four unique seats, teams fixed; commands over existing room transport, persistent PostgreSQL authoritative state and event history, seat-specific snapshot on reconnect, sequence cursor and bounded replay. Same shared Go engine validates every move. Client never computes authoritative award, shuffle, seat, AI hand or timeout override. Seat projection includes own visible cards, own kitty only after call, own legal actions, public bids/trump/scores/active seat/trick/current and last completed trick, counts of other hands, announced-run flags, awarded bonuses and public reveals. Never include other hands, unrevealed kitty, deck order, sealed run claims, future entropy or full audit events in active public/seat projections. Spectators see only public state and no legal actions. At settlement full completed deal/history may be disclosed to participants for replay, not before; abandoned deals stay private. Host bot receives only seat projection and its own legal actions. Serialize private data separately; no private cards in analytics/chat/log/error. Reconnection is read-only and never consumes randomness; atomic persistence restores pending trick and timer scheduling, score/settlement markers and command receipts.

TB-05/06 UI must expose legal card highlights, pass/call disabled when forced, manual announce/show/skip prompts on correct turns, Bella affordance only when legal, run contest feedback, trick winner, raw versus awarded points, bate/half-bate explanation, room chat beneath scorecard, dynamic scores/avatars and rules dialog. AI difficulty changes strategy only, never visibility, legality or rules; no bot gets hidden cards. Human and bots share identical declaration paths. No wallet, tokens, fees, wagers or purchase required.

## 10. Fixtures and qualification boundaries

Shared vectors are specification examples, not evidence of an implemented engine. They include deck and deal packet order, rank and point tables, legal move sets, winner vectors, run segment and comparator results, Bella timing cases, forced calling, settlement, terminal outcomes, command rejection and visibility contract. TB-03 must execute both actual engines against these exact expected values plus complete legal state traces, malformed commands, duplicate cards, atomicity, all four projections, exhaustive rank/trump comparisons, full legal/rejected move cross-product, multiple hands/seat rotations and seeded fixture replay. Compare ordered JSON state/receipt/projections and SHA-256 trace digests. TB-10 performs large-scale endurance/security and independent JS/Go parity. Fixture validation in TB-02 checks internal arithmetic, expected rule examples and structure only; the retained verifier is packages/tarabish/testdata/verify-tb02.mjs (run with Node.js, no dependencies). The complete hand vectors exercise all 36 distinct cards, every trick winner, nine-trick conservation, declaration timing, a four-way run contest, Bella exposure and settlement. Primitive cases with partial hands or synthetic comparator keys are isolated rule inputs, not full legal match states. No browser, backend, database, resource, authentication or other game tests necessary.

## 11. Acceptance register and implementation roadmap

| Gate | TB-02 deliverable | Result |
| --- | --- | --- |
| TB02-01 | Canonical profile, rank, points, deal, bidding | PASS — specification scope |
| TB02-02 | State/transition contract and terminal/redeal behavior | PASS — specification scope |
| TB02-03 | Legal move and trick winner matrix | PASS — specification scope |
| TB02-04 | Manual run declaration and comparison matrix | PASS — specification scope |
| TB02-05 | Bella timing, eligibility and independent scoring | PASS — specification scope |
| TB02-06 | Contract arithmetic, half-bate, match completion | PASS — specification scope |
| TB02-07 | Frozen variant config and exceptional conditions | PASS — specification scope |
| TB02-08 | JS/Go and authenticated transport/projection contract | PASS — specification scope |
| TB02-09 | Shared deterministic JSON vectors and schema/integrity checks | PASS — specification scope |
| TB02-10 | Acceptance record, dependencies and release separation | PASS — specification scope |

| Milestone | Deliverable | Status |
| --- | --- | --- |
| TB-01 | Artwork foundation | Closed |
| TB-02 | Rules and architecture | QUALIFIED AND CLOSED |
| TB-03 | [Deterministic rules and scoring engine, actual JS/Go parity](TB-03-ENGINE.md) | QUALIFIED AND CLOSED (PR #1870 merged) |
| TB-04 | [Three AI difficulty levels and legal declarations](TB-04-AI.md) | QUALIFIED AND CLOSED (PR #1871 merged) |
| TB-05 | [Cape Breton tabletop, rules dialog and declaration controls](TB-05-TABLETOP.md) | QUALIFIED AND CLOSED (PR #1873 merged) |
| TB-06 | [Wallet-free local single-player](TB-06-LOCAL.md) | QUALIFIED AND CLOSED (PR #1876 merged) |
| TB-07 | [Authoritative multiplayer and PostgreSQL](TB-07-MULTIPLAYER.md) | QUALIFIED AND CLOSED (PR #1879 merged) |
| TB-08 | [Social, catalogue and room integration](TB-08-SOCIAL.md) | QUALIFIED AND CLOSED (PR #1883 merged) |
| TB-09 | [Browser, responsive layouts and accessibility](TB-09-BROWSER-ACCESSIBILITY.md) | QUALIFIED AND CLOSED (PR #1887 merged) |
| TB-10 | [Security, actual-engine parity and endurance](TB-10-SECURITY-PARITY-ENDURANCE.md) | QUALIFIED — permanent archive verified; integration pending |
| TB-11 | Production activation, live verification and release | Pending |

TB-02 is closed following successful specification qualification and integration. BC-18 remains planned/non-playable. Do not alter the TB-01 approved artwork or activate a gameplay route in this milestone.

## 12. Specification qualification evidence

The exact fixture and contract readback executed 406 assertions using the checked-in verifier's validation function in an isolated JavaScript runtime. This includes two full 36-card hands and all primitive vector groups. The archived receipt is `packages/tarabish/testdata/tb02-spec-verification.json`; fixture and verifier identities are pinned by Git blob and SHA-256. The runnable Node entry point is supplied for subsequent regression use; it has not been executed as a separate Node process in this session. No claim of actual JavaScript/Go engine parity is made. TB-03 must implement and qualify both engines against these fixtures. Documentation qualification passed on the exact PR head; repository integration is complete. Live documentation publication is not claimed.

## 13. Final qualification and closure

[Documentation qualification #52193659353](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52193659353) passed on exact source `fc2f5c2e4176c93ccd933595df0485ca38f44218`, including strict MkDocs build, repository discoverability, search and publication safety. One qualification job passed; 21 unrelated scope jobs were skipped. The specification's 89 shared cases and 406 assertions remain unchanged. [PR #1868](https://github.com/abvhiael/420-integrated-v0.1/pull/1868) merged into main at [b94973bb](https://github.com/abvhiael/420-integrated-v0.1/commit/b94973bb2cfd1dcdd640a5ade35acb9b4624a73a); all three fixture/contract/verifier Git blobs independently matched the archived pins. [Permanent closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/tb02/final/RECEIPT.json). At TB-02 closure, TB-03–TB-11 remained pending; BC-18 remained open and gameplay is not enabled. No additional runtime engine or application tests were required for this administrative closure.
