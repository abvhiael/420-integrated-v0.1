# PT-11 — Authoritative authenticated Potopoly multiplayer

**Status: QUALIFIED AND CLOSED, effective on verified merge into main (2026-12-26).**

## Acceptance register

| Requirement | Evidence and disposition |
|---|---|
| PT-11.1 Room creation/discovery | Authenticated service, public discovery and private access; two to eight seats; PASS |
| PT-11.2 Public/private rooms | Mutual-follow invitations; outsider and guest exclusion; backend and browser PASS |
| PT-11.3 Slots/tokens | Dedicated roster, unique token choices, readiness; backend matrix PASS |
| PT-11.4 Human/computer combinations | All seven seat configurations, Easy/Medium/Hard, private two-human/one-Hard-computer browser room; PASS |
| PT-11.5 Authoritative match creation | Canonical server-side engine and dice; eight distinct browser sessions joined and started at revision 17; PASS |
| PT-11.6 Turn actions/synchronization | Expected revision, actor validation, public-state equality across eight clients, client dice rejected; PASS |
| PT-11.7 Auction protocol | Concurrent backend bids and actual browser auction bid/pass; browser revision 23; PASS |
| PT-11.8 Trade protocol | Concurrent offer rejection, idempotent acceptance, exact cash-only browser payload, opt-in release cards, explicit accessible names and associated labels; PASS |
| PT-11.9 Financial settlement | Browser $50 transfer ($1,450/$1,550), revision 19, identical authoritative state; backend atomic settlement and duplicate rejection; PASS |
| PT-11.10 Timers/disconnections | Durable worker claims and timeout actions; complete Quick Hit through worker; PASS |
| PT-11.11 Reconnection/recovery | Cold service restart and fresh browser page at revision 19; PASS |
| PT-11.12 Completion/rematch | Complete backend Quick Hit and consent-based fresh match ID with preserved journal; PASS |

## Qualified scope and evidence

The existing authenticated account-social service and real PostgreSQL authority are exercised with isolated fixture broker sessions. The dedicated room schema supports 2–8 seats; the local PT-10 interface remains six seats. Fictional money, no wallet or real-money settlement. The backend race-detector suite and compilation passed. Actual Chromium scenarios: eight humans across 1440×900, 768×1024, 390×844, 320×640 and a separate private mixed room. Zero browser errors or unexpected external requests. The browser scenario exercises a trade and auction, not a full match; complete match and rematch evidence comes from the backend suite.

| Run | Qualification | Archived entries | Exact-source entries |
|---|---|---:|---:|
| [51982453614](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51982453614) | Backend PASS | 7 | 22 |
| [51983923166](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51983923166) | Browser failure: response-body/TLS fixture | 6 | 11 |
| [51985134279](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51985134279) | Browser failure: invalid implicit trade card | 6 | 11 |
| [51986520022](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51986520022) | Browser failure: accessible selector timeout | 6 | 11 |
| [51995399506](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51995399506) | Final browser PASS | 7 | 11 |

All five [permanent evidence archives](../../qualification/pt11/) passed repository readback. Independently recomputed 32 archive-member and 66 exact-source checksum comparisons (98 total, zero mismatches). The final artifact is 17930697503 with digest `19fe2444535d6b560999e42d5948465a3dd10752e97d4a0b32ddfda7af36b4b6`. Original qualified backend source `1f44474af8c403e7c1a9ce2a0fa91d5c9eb19007`, final browser source `7d27a9c56ad4500fd173239418dccb3cdb0ae7b9`, archived head `654ecaf5ee8bcba4af6c19e138e4c0a201528d2f`. The backend source remains identical except the separately qualified online UI and browser infrastructure; no backend suite repeated.

## Integration and operational boundaries

Exact integration against main baseline `5d7a7ab8d1e194c88b191693ee7a158d1f823386`. Only two overlapping paths, the general web workflow and publication verifier, are reconciled additively. CA-03 and CA-04 publication allocations and exclusions remain unchanged; PT-11 online shell/module allocations and branch exclusion are added. Other concurrent main changes and all final qualified runtime blobs are preserved. See [integration record](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt11/INTEGRATION.json). Evidence-only closeout is not a new application qualification. No integrated production build, live deployment or production verification is claimed. Production requires the dedicated migration, restricted runtime grants and trusted Node runner configuration described in [deployment documentation](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/deployments/bong-goggles-potopoly/README.md). Production activation remains gated.
