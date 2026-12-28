# PT-10 — Local gameplay and complete interface

**Status: QUALIFIED AND CLOSED, effective on merge into main (2026-12-26).**

## Scope

Local browser gameplay for two to six human or computer-controlled seats without account, wallet, real-money wagering or external network service. The canonical engine, cards, ledger, dice, currency, board and AI authorities remain unchanged. The local session owns mode, persistence, card acknowledgement, statistics and the presentation lifecycle. The local catalogue and legacy Classics catalogue identify Potopoly as local play; online room routes remain unavailable.

Classic ends when one solvent player remains. Quick Hit ends at a safe turn boundary after 20 completed table circuits, or earlier through canonical last-solvent victory. Net worth is cash plus property face value minus mortgage redemption cost plus development resale value; the uncollected jackpot is excluded and tied leaders share victory.

| Acceptance | Evidence | Result |
|---|---|---|
| PT-10.1 Match setup and controllers | Two to six seats; 16 token choices; human and three AI difficulties; local catalogue and route tests | PASS |
| PT-10.2 Canonical gameplay and presentation | Actual dice, board, jackpot, property purchases, mortgages, redemptions, development, trading and debt/bankruptcy tests; retained engine identities | PASS |
| PT-10.3 Auctions and card dialogs | Browser auction bid/pass and committed card reveal/acknowledgement; no replay on resume | PASS |
| PT-10.4 Persistence | Saved match, pending auction and trade, pending card reveal, corruption rejection, storage failure notice, settings and completed result restoration | PASS |
| PT-10.5 Classic | Complete controller match 460 commands; complete browser match 306 commands and last-solvent victory | PASS |
| PT-10.6 Quick Hit | Complete controller match 327 commands; complete browser match 361 commands, 20 circuits, net-worth victory; scoring/tie fixtures | PASS |
| PT-10.7 Responsive interface | Four Chromium configurations 1440x900, 768x1024, 390x844, 320x640 reduced motion; zero browser errors and external requests; human purchase, trade and resume | PASS |
| PT-10.8 Statistics and victory | Completed counts, command totals, human/computer wins and victory restoration; no duplicate completed-match posting on resume | PASS |
| PT-10.9 Qualification and evidence | Nine original passing automated groups retained; one affected legacy catalogue group passed; both archives and 63 independent checksums verified | PASS |
| PT-10.10 Integration | Acceptance, both canonical roadmaps and exact-source integration record | Effective on main merge |

## Qualification history

- [Original run 51979900463](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51979900463) passed seven local/table groups and two catalogue groups; Chromium failed on an incorrect expected mortgage-redemption balance of $1,220. Actual canonical balance $1,206 incorporates $14 interest. Original qualification failure and successful permanent archive are both retained.
- [Corrective run 51980325316](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51980325316) verified original evidence and unchanged runtime source, corrected the browser assertion and tested the legacy Classics local status. All four Chromium configurations passed. Both qualification and permanent archive readback jobs completed successfully.
- Original source `24dc4164ce0b360f980fffdf4433dbc745dbaf5f`; corrective qualified source `ac3d9854ef046c52c74582af8ae284128deda9d3`; archive head `7936eef580e5c82db3f8186191d21d5e7283372f`; main baseline `df33444f6755b32fc1f38735eba42f1a20a0f787`.
- [Original evidence](../../qualification/pt10/run-51979900463/): artifact 17924656795, digest `1524952ec9625a132c75f6e5d276a5b76e62d749d082d5caced1cc253c498382`; eight archived member and 23 exact-source checksums independently verified.
- [Corrective evidence](../../qualification/pt10/run-51980325316/): artifact 17923873741, digest `9141c8f8dae07ad710540fb73484ec8bf673a6a84dc35a8c301542659a87cb8e`; eight archived member and 24 exact-source checksums independently verified.
- Total 63 independent checksum comparisons; 16 archive members and 47 source entries across the two manifests. No rerun of the nine successful original automated groups. No unrelated workflows observed on the implementation branch.

## Boundaries

This closure qualifies local play through the actual browser interface under the publication CSP and route-copy contract using the local test server. Complete browser matches were exercised in fast/reduced-motion presentation settings; prior dedicated PT-06/PT-07/PT-08 animation qualifications are retained. It does not claim a live production deployment, a complete integrated production build or authenticated multiplayer. Local saved data is browser-specific, not an authenticated account history. Quick Hit circuit and valuation conventions are recorded here as local-mode rules. See [integration record](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt10/INTEGRATION.json).
