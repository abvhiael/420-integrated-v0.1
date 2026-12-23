# SP-3.1 — Canonical partnership Spades ruleset (frozen)

**CLOSED — version 1.0.0, specification frozen 2026-12-23.** Identifier `partnership-spades-bonggoggles-v1`. The assigned launch rules are adopted as a single BongGoggles profile. [Machine-readable rules](spades/partnership-spades-bonggoggles-v1.json) and [normative parity vectors](spades/spades-v1-vectors.json) are the shared contract for JavaScript and Go. No alternative house-rules selector, live engine, or release authorization is introduced by this freeze.

## Setup, seats and deal

Four seats numbered 0–3 clockwise, with fixed opposite partnerships 0+2 and 1+3. Standard 52 unique cards, clubs/diamonds/hearts/spades, two through ace ascending; no jokers. Card identities use plural suit and lowercase rank (e.g. `spades-a`). Both teams start at zero score and zero bags. Target 500, not user-configurable in this profile. Negative scores are legal. Initial dealer chosen uniformly with trusted entropy; rotate clockwise after each completed nonterminal hand. Deal one card clockwise from dealer's left until all players have 13; no passing, redeal, exchange, extra cards, or exposed opponent hands. Deterministic injected deck order is permitted for tests/replay, never a client-authorized online shuffle.

## Bidding

Each seat bids once, clockwise starting left of dealer, integer 0–13 inclusive. Zero is Nil (not a pass). No Blind Nil, pass, re-bid or edit. No aggregate cap: a partnership can bid 26 and may fail that contract; combined bids need not equal 13. All four bids become public as made. Begin play only after four accepted bids.

## Trick play

Dealer's left opens the first trick; no mandatory opening card. Play one held card clockwise. Follow the led suit if any card of that suit is held; otherwise any held card may be played, including trump. A spade may not be led until a spade has been played in the hand, unless the leader holds only spades. Any spade play breaks spades, including the all-spades lead exception. Spades always trump. Highest spade wins if any, otherwise highest rank of led suit; no rank ties within a valid deck. Winner leads next trick. Thirteen tricks complete a hand. No penalties for taking particular cards. Rejected commands must not change state, consume cards, or advance turn. Players see only their own unplayed cards, public bids, played cards, trick counts and scores.

## Scoring: deterministic team settlement

For each partnership independently:
- Let B = sum of positive bids; T = tricks taken by positive bidders only. If T >= B, contract = 10 × B and ordinary overtricks = T − B. Otherwise contract = −10 × B and ordinary overtricks = 0.
- Each Nil bidder earns +100 if they take no tricks or −100 otherwise. All tricks taken by Nil bidders are excluded from T, count as one point and one bag each, even if the positive contract fails. Thus a failed Nil cannot rescue the partner's contract. With double Nil, B=T=0 and the two Nil bonuses/penalties remain independent.
- New bag points = ordinary overtricks + all tricks taken by Nil bidders. Add one point and one bag per such trick. Add to prior carried bags, subtract 100 per full block of ten (including multiple blocks in one hand), carry remainder 0–9. No reset of bags on failed contracts.
- Team hand delta = contract + sum of Nil bonuses/penalties + new bag points − 100 × floor((prior bags + new bags)/10). Apply both team deltas and bag remainders atomically once after trick 13. Never settle on a partial trick, duplicate command, or mid-hand threshold crossing. Maintain a score breakdown with contract, individual Nil outcomes, bag points, bag penalty and new bag balance.

Examples: 3+2 bid and seven positive tricks = +52, two bags. Nil fails with two tricks while partner bids four and takes three = −138, two bags. Nine carried bags plus one overtrick on a made five contract = −49, zero carried bags. See the exact vectors for double Nil, failed contracts, multiple penalties and ties.

## Match completion

After atomic hand settlement only, if the higher cumulative score is at least 500 and strictly exceeds the other team's score, that team wins. Both teams at or above 500: higher wins; tied scores (including 500/500 or higher) continue with a new hand and preserved bags. If both fall below 500 after a tied qualifying hand, continue. No arbitrary tie breaker, immediate midhand victory, score floor, or wagering. Reject further match moves after completion; a rematch is a separate new match, not a mutation of the completed one.

## Decisions not explicitly specified in the supplied table

The following conventional implementation resolutions are frozen project choices, not claims that all Spades variants agree: clockwise deal/bid order; no forced opening; no aggregate bid cap; any spade breaks trump; failed-Nil tricks yield points and bags even on a set contract and never satisfy a partner bid; independent double Nil; repeated bag penalties; match winner determined only after full settlement. No wallet or monetary stake. Network timing, persistence, AI, room permissions, and production deployment are later milestones.

## Acceptance boundary

SP-3.1 freezes specification and shared test oracles only. The SP-2 preview remains unchanged (its preliminary rules wording is historical until engine-facing rules integration). SP-3.2 and subsequent engine qualification must implement and execute these vectors in both JS and Go, add full dealing/turn/rejection/replay/settlement tests, and reconcile player-facing rules before gameplay activation. No parity or live gameplay claim is made here.

Specification qualification: 30/30 reference vectors independently checked; reproducible command `node qualification/sp3.1/verify-spec.mjs`. This is not JS/Go production engine qualification.
