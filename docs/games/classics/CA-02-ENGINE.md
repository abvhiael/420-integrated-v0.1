# CA-02 — Deterministic Canasta rules engine (BC-17)

Status: QUALIFIED AND CLOSED, effective upon verified integration into main. Engine and bounded publication scope only; no gameplay activation.

Independent ES-module and Go implementations use the frozen CA-01 v1.0.0 profile. Unique physical card identities, secure Fisher–Yates shuffle, deterministic fixture constructor, atomic transitions, frozen and blocked pile handling, multi-meld opening, special cards, temporary partnerships, score journal, hand rotation, match results and private projections are exposed. The engine accepts typed, versioned commands; the account-social service must bind the acting seat to the authenticated room participant in CA-05. Permission expiry is a trusted version-bound transition; durable deadlines and disconnect scheduling belong to CA-05. Raw authority state and replay journals contain the deck and must never be sent to clients; only the seat projection is public.

## Acceptance register

| Gate | Verified result |
| --- | --- |
| Physical deck and conservation | PASS — 108 unique physical cards in the shared qualification |
| JavaScript | PASS — 52/52 |
| Go | PASS — rules and shared vectors |
| Independent vectors | PASS — 49/49 across eleven fixture files |
| Command authority and atomicity | PASS — 199 transitions, 168 accepted, 31 rejected |
| Privacy and state parity | PASS — 802 private projections; identical canonical full-state hashes and output |
| Complete matches | PASS — two-, three-, four-seat profiles |
| Engine evidence | PASS — all nine archive members and 26 source SHA-256 checksums independently verified |
| Publication integration | See successful exact-source integration receipt in the permanent integration evidence; engine budget 32 KiB with exact source identity |

Canonical output SHA-256 (both engines): `77586e6b3d08f17cfd63c633224934f2fbd07a9f05e4437674230b52aa22f8cb`.

- Exact qualified engine: `82a743995679f11e6e715f191f7bea681f9d4a88`.
- [Engine qualification](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51910582810); artifact 17897566214; [permanent archive](../../../qualification/ca02/run-51910582810/).
- [Archive-only verification](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51978823347); committed archive `f07c5f9c06b547530fdde3cb321f8bd1378e948b`.
- Integrated source `f5b98f0654a50f0d0f878377efa0aed05bac43af` on PT-09 baseline `df33444f6755b32fc1f38735eba42f1a20a0f787`; [integration-only qualification](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51979142432), [permanent integration evidence](../../../qualification/ca02/integration/).
- No repeated engine tests, no unrelated application qualification, and no production deployment.

CA-03 is tracked in the [tabletop acceptance register](CA-03-TABLETOP.md); CA-04 is qualified in the [AI acceptance register](CA-04-AI.md); CA-05–CA-10 remain gated. CA-05 remains responsible for authenticated seat binding, persistence and scheduling trusted permission deadlines; the CA-02 engine is not a deployed multiplayer service. BC-17 remains open.

## Final concurrent-main reconciliation

PT-10 merged during the first merge attempt. Reconciled against `8612b4020cf3a86062d20aab44b3b40da2274776`: retained the exact CA-02 publication allocation and PT-10 independent module and catalogue allocations, both workflow exclusions, both roadmap histories, and all qualified engine sources and archives. The static publication qualification above is for the prior integrated candidate, not a fresh combined PT-10 build. No redundant engine tests or production deployment.

## CA-04 authority correction

The CA-04 simulation uncovered a capture boundary that could strand the acting seat with one card and no legal exit. Corrected in both JS and Go with two shared fixtures; corrective parity (51 vectors, 204 transitions, 830 projections) and 2,999 retained terminal hashes plus one recovered seed passed on `6b19cdcaef7aee507c0d63e0e6d06f06cdca93c3`. [Corrective evidence](../../../qualification/ca04/corrective-51988135566/). Original CA-02 source and evidence remain historical records.
