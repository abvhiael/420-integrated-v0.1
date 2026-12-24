# SP-4 — Wallet-free local gameplay and persistence

Status: QUALIFIED and CLOSED — integrated into main, 2026-12-23 (Saskatchewan local date).

The existing canonical JavaScript match controller is reused without changing its rules or online authority. Its additive local replay constructor validates dealt cards and dealer rotation. The local controller generates fresh secure deals and persists a versioned journal of accepted bid, play and next-hand commands in browser localStorage. Restoration replays every command through the canonical engine, recomputing ledger, completed-hand review, winner, current cards and legal commands; derived scores and external state are not accepted. A rejected command or failed save rolls back to the last saved journal. A stale tab cannot deliberately overwrite a changed saved journal; localStorage does not provide a distributed compare-and-swap guarantee. No account, Wallet, blockchain, backend, room or authentication APIs are invoked. Browser storage is local to the origin/profile; a corrupt or unavailable save is reported without silent replacement. Explicit new-match confirmation replaces the local save. Journal bounds (200 hands, 11,400 commands, 1.5 million characters) prevent unbounded replay/storage; an exceptional match exceeding them pauses without erasing prior progress.

The local route /games/spades/play/ serves a dedicated static shell with the existing Spades tabletop and a separate route-scoped, versioned service worker. The worker caches the shell, Spades modules, CSS, approved card and UI artwork; after offline readiness it supports offline refresh and reopening. The catalogue links directly to the local route. Preview remains separate. One human seat plays with three basic deterministic legal practice opponents using only their own seat projections, not hidden opponent cards. Advanced difficulty levels, online multiplayer, backend persistence, and production deployment remain separate milestones.

All accepted game commands save immediately, including computer turns and the final card/settlement. A completed hand remains reviewable across refresh and the next hand; match completion displays the winning partnership and allows an explicit new match. Sort by suit or rank, select a card and move left/right, avatar and reduced-motion preferences persist separately from the command journal. Manual order is scoped to the saved match and current hand; removed cards are filtered and a new hand defaults to suit order until manually rearranged. These controls never change the engine hand, deal, scores or command history.

Qualification: focused local persistence, rejection, storage rollback, ordering, and actual practice-opponent tests; affected existing JS match and tabletop tests only; static publication and exact source/dist identity; real published local route in Chromium, complete fresh match with no network after asset caching, offline bidding/mid-trick/settlement/match-completion reloads, responsive desktop and mobile, settings/manual order and no backend calls. Seeded entropy is restricted to the browser test fixture. Prior Go and cross-engine parity evidence remains applicable to unchanged rules. No production release or live deployment is claimed.

## Final acceptance register

| Criterion | Result |
|---|---|
| Secure browser-local creation and complete canonical match lifecycle | PASS |
| Replay-validated persistence, corrupted-save rejection, storage rollback and stale-tab checks | PASS |
| Automatic suit/rank sorting, manual arrangement and persistent settings without engine mutation | PASS |
| Basic practice opponents and legal play; no account, wallet or blockchain dependency | PASS |
| Affected JavaScript local, match and tabletop qualification | PASS — 15/15 |
| Static publication and unchanged prior Go/JavaScript rules identity | PASS |
| Chromium offline bidding, mid-trick, settlement and match-completion refreshes | PASS |
| Complete offline match through actual published UI | PASS — 16 hands, 832 card plays, 911 accepted commands, 5–557, partnership 2 wins |
| Desktop and mobile widths 1440, 390 and 320; settings/manual order recovery | PASS |
| Browser qualification | PASS — 7/7, no unexpected backend requests |
| Exact original artifact retention and independent repository readback | PASS |

Exact qualified source `4afc08987a79216b44582ada6dc6b5ea10cda0a4`; [qualification run #51504116854](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51504116854), job 159169548564, SUCCESS. JavaScript 15/15, Chromium 141.0.7390.37, seven scenarios passed. Bidding recovery on desktop at version 0, mid-trick at version 10, first hand settlement at version 56, final match recovery at version 911; mobile bidding recovery at version 3 for each viewport. Complete actual offline match finished at 5–557 after 16 hands. The network was disabled after initial asset readiness. Zero unexpected backend requests; no production deployment or authenticated multiplayer claim.

Artifact 17734742080, 2,270,595 bytes, SHA-256 `49e40376a35c108012d538d9c12dd1872b0a1a249dbe9cceccf75a15961c6672`. [Archival run #51506617359](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51506617359), job 159177755351, SUCCESS. Permanent evidence commit `75b66f4f63bc511a728735feb11d8f65db3cb2d2` retains exact ZIP, all nine extracted members (four screenshots, report, source SHA, test log and manifests), original run/job/artifact metadata, job log, archive SHA-256 manifest and verifier. Independent Git readback verified all 14 retained objects, nine ZIP members, eight member checksums and 30 source/publication hashes, including reconstructed published service worker. Evidence: [qualification/sp4](../../../qualification/sp4/).

Integration: main first parent `9061b16858c4cce97e024c28337e7d9d21942dbe`, verified archive second parent `75b66f4f63bc511a728735feb11d8f65db3cb2d2`. Fifteen intervening main commits with 37 changed paths (Compliance and ShutterBud) do not overlap SP-4 changes, affected web sources, Go engine or canonical rules vectors. Non-force merge, administrative CI skip, no mandatory status checks reported. Prior qualification reused without rerunning implementation. SP-4 is closed; advanced AI, authenticated multiplayer, backend persistence and production activation remain separately gated.
