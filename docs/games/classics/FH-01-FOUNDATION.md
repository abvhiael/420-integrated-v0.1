# FH-01 — Canadian 500 / Cinq Cent foundation

Status: IMPLEMENTED — qualification pending; not released. Parent BC-16. Eight milestones: FH-01 foundation; FH-02 complete deterministic JS/Go rules engine and parity; FH-03 complete interface, English/Canadian French and permanent Rules button with dismissible printable rules; FH-04 three AI difficulties and complete local play; FH-05 authoritative multiplayer and persistence; FH-06 social/history/statistics/rematches; FH-07 final endurance and security; FH-08 production publication and closure. No sub-milestones or other regional rules.

## Canonical digital rules (canadian-500 v1.0.0)

Four seats clockwise, teams 0+2 and 1+3. Securely shuffle the 46 unique cards: all suits from 4 through ace plus black and red jokers. Choose first dealer randomly; rotate clockwise after completed or all-pass deals. Deal clockwise from dealer's left in rounds of 3, 4, 3 cards each; add three to the veuve after each outer round. No player sees another hand or the veuve before winning an ordinary contract.

Auction starts left of dealer, exactly one bid or pass per seat; dealer last. Ordinary bids 6–10 tricks, strains in ascending order spades, clubs, diamonds, hearts, no trump. Every bid must strictly outrank the previous bid; higher trick count wins, then strain. Nullo occupies the 10 hearts rank (500 points); an equal-rank bid is illegal and only 10 no trump can overcall Nullo. All pass: no points, advance dealer and redeal. No Australian Misère/Open Misère, slam bonus, Chicago bonus or take-the-match contracts. Ordinary bidder collects all six veuve cards and privately discards exactly six distinct cards from the resulting 16; no discard restrictions; lead the first trick.

Suit contracts: black joker (representing the traditional monochrome/white joker), then red joker, right bower (trump jack), left bower (same-colour jack), ace, king, queen, ten down to four. Both jokers and the left bower belong to trump for following suit. Other suits rank ace, king, queen, jack, ten down to four with transferred jack removed. The leader may lead any legal card. Follow effective lead suit if held; otherwise any card. Highest trump wins, else highest effective lead suit. Clockwise play, winner leads next, ten complete four-card tricks.

No trump: no bowers; black joker > red joker > all ordinary cards. Jokers are suitless. A follower may only play a joker when void in the required suit. A joker lead must nominate a suit the winning bidder has previously led with an ordinary card. A joker cannot be the initial lead; if no eligible suit exists, lead an ordinary card. Joker leads do not add new suits to the nomination set. Highest joker wins when played; otherwise highest required suit wins. A void follower is not obliged to play a joker.

Nullo: the bidder's partner privately gives exactly one card to the bidder and sits out (nine cards retained unseen). Bidder discards one of their eleven cards privately, does not collect the six-card veuve and leads first. Three active seats play clockwise, skipping partner. Apply no-trump ordinary ranks, joker priority, following and lead nomination rules. If bidder wins any trick, settle failure immediately; if zero after ten tricks, settle success. Undealt/unused cards never enter play. Nullo success/failure 500 points, awarded as ordinary contracts.

Ordinary value = 40 + 100 × (tricks bid − 6) + 20 × strain index (0 spades, 4 no trump). Rows 6–10: 40/60/80/100/120; 140/160/180/200/220; 240/260/280/300/320; 340/360/380/400/420; 440/460/480/500/520. If bidding team captures at least contract tricks, credit it exactly contract value; otherwise credit other team exactly contract value. No deductions, separate defensive scores, overtrick or slam bonuses. Start 0–0; stop after settlement at >=1000; only one team can cross per settlement. No additional commands in terminal match; a rematch creates new match. Invalid commands rejected atomically, no physical-table penalty rules imported into digital play. No wagering, wallet or blockchain transaction.

Example: 7 hearts worth 200, 8 tricks yields 200 to bidders; 6 tricks yields 200 to defenders. With hearts trump, diamond jack is a heart and must follow a heart lead when held and no alternative legal card is chosen. Black joker beats red joker. Nullo after 10 hearts is not a legal raise; 10 NT is. At 840–900, a successful 7 hearts contract by team A ends 1040–900.

References: [Pagat Canadian Five Hundred](https://www.pagat.com/euchre/500.html#canadian); [Le Cinq-Cents québécois and Nullo](https://www.zpag.net/Jeux/Cartes/le_cinqcents.html). Digital choices where published rules are incomplete: monochrome/black art maps to traditional white joker; equal-value Nullo/10 hearts cannot overcall each other; explicit no-trump nomination history and early Nullo failure; atomic rejection rather than physical-table penalties. Prior preliminary red-high proposal is superseded by the Quebec source.

## Artwork and acceptance

Source checkout 87904f99bd1f79e180db3692a6aa9c2e03bcc263. All 148 uploaded PNGs pinned by Git blob and byte count in [art inventory](../../../bong-goggles/web/core/five-hundred-art.json). The 56 cards include the full 52 faces, two jokers and two backs; lower ranks 2/3 remain artwork only. All cards must decode as RGBA 240 × 336 with meaningful alpha. Reference artwork and Australian-style special bid controls are not published. Avatar 06 differs from the earlier local ZIP; the latest owner-uploaded main version is authoritative and will be decoded/verified rather than overwritten. Source-only art retained. Portrait likeness/licensing and applicable production publication review remain FH-08 release requirements; art is not evidence of endorsement.

Build publishes an exact allowlist and independently checks output checksums, PNG geometry, transparency, names, and rejects source drift. Catalogue remains planned with no Play link or gameplay authority. Existing generic room infrastructure is not activated for 500 here; its legacy room projection is not the Canadian gameplay ruleset. FH-05 will enforce the exact four-seat match boundary.

| Acceptance | State |
|---|---|
| Uploaded inventory and Git identity | Pinned; qualification pending |
| Card dimensions, alpha, full PNG decode, source/publication checksums | Qualification pending |
| Canadian rules and examples | Defined; rules engine/parity in FH-02 |
| Catalogue and approved logo integration, no gameplay activation | Implemented; qualification pending |
| Exact source build and scoped regression | Qualification pending |
| Permanent evidence, independent readback and integration | Pending |
