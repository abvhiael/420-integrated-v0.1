# Baccarat acceptance register

Scope: BAC-01 specification, BAC-02 isolated artwork publication, BAC-03 deterministic engine and BAC-04 authority-owned shoe; no live deployment. Evidence: [rules](BAC-01-RULES.md), [profile](baccarat/v1/profile.json), [fixtures](baccarat/v1/fixtures.json), [roadmap](BAC-ROADMAP.md).

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-01.01 | Canonical identity and planned catalogue key | Accepted — specification integrated |
| BAC-01.02 | Traditional Punto Banco and no optional variants | Accepted — specification integrated |
| BAC-01.03 | Eight decks, physical identities, burn/cut lifecycle | Accepted — specification integrated |
| BAC-01.04 | Card points and modulo scoring | Accepted — specification integrated |
| BAC-01.05 | Natural hands stop both hands | Accepted — specification integrated |
| BAC-01.06 | Player third-card decision | Accepted — specification integrated |
| BAC-01.07 | Banker matrix, including Player stand | Accepted — specification integrated |
| BAC-01.08 | Outcomes, ratios, push and void | Accepted — specification integrated |
| BAC-01.09 | Isolated fixed-point virtual counters | Accepted — specification integrated |
| BAC-01.10 | Local/online authority, persistence and social reuse | Accepted — specification integrated |
| BAC-01.11 | Approved visual style, customization and accessibility | Accepted — specification integrated |
| BAC-01.12 | Versioned fixtures, acceptance register and roadmap | Accepted — specification integrated |

The owner-supplied settlement rules are binding. Seven seats, 5,000 starting chips, one selection, cut convention, five felt colours and shared tournament ranks are selected v1 digital defaults; they are not claims of universal casino practice. Later implementation gates remain pending. Existing planned catalogue entry is not a release. No artwork binary qualification in BAC-01.

BAC-01 closed after exact-head qualification and independently verified PR #1967 merge. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/1ab964068d479e569d0c0f9abf93e112afed3c71/qualification/692117a515b20664ad0b1fc59e0fe38cf46fdfc3/bac01-closure/receipt.json). BAC-02 isolated artwork qualification passed: [run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53160406950) and [original retained artifact](https://github.com/abvhiael/420-integrated-v0.1/tree/10009e39cf83d7433ae7f326d96bdc372ad1d83f/qualification/de5873f5cc7e17071473c9a4d41bfee6987e2356/bac02-original-artifact). Closure is effective on independently verified integration. No production gameplay activation.

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-02.01 | Corrected canonical source assets | Passed (172 PNGs) |
| BAC-02.02 | 60 uniform cards and 25 uniform avatars | Passed |
| BAC-02.03 | Runtime registry, five felt colours and publication | Passed (177 PNGs) |
| BAC-02.04 | Chromium, Firefox and WebKit at three viewports | Passed (9/9) |
| BAC-02.05 | Original artifact integrity and publication readback | Passed |

## BAC-03 — Deterministic engine

The dependency-free JavaScript engine and shared language-neutral vectors are in `packages/baccarat/`. The existing BAC-01 profile and ten original round fixtures are unchanged. Independent exact-source V8 execution passed 63,121 assertions across 10,000 round scenarios, 100 initial-total pairs, 80 Banker matrix cases and 190 parity cases. [Retained evidence](https://github.com/abvhiael/420-integrated-v0.1/blob/d73c823956cc16f18679c2740a5673f2a43678fc/qualification/4dcfb060277939a1ac65493b6e58d85eb1d1ca38/bac03-local/receipt.json). The exact-source Node 22.16.0 suite subsequently passed all 63,121 assertions. Runtime backend parity belongs to BAC-08; shoe lifecycle and chip accounting belong to BAC-04 and BAC-05. BAC-03 was merged and independently verified. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/18cb1029c5e2e9bb89e35e23755247d13abaf123/qualification/6ac9bce73fec8c6ca60c7bbff202bd66373f1d67/bac03-closure/receipt.json).

| Criterion | Evidence | Status |
| --- | --- | --- |
| BAC-03.01–04 | 416 physical identities, ranks, suits, modulo scoring, alternating initial deal | Passed |
| BAC-03.05–08 | Naturals, all drawing decisions, every outcome and card count | Passed |
| BAC-03.09–11 | Strict phases, command/card validation, immutable replay and recovery validation | Passed |
| BAC-03.12 | 190 versioned shared language-neutral parity vectors and original fixtures | Passed |

## BAC-04 — Card shoe and dealing mechanics

The private authority shoe module uses the unchanged BAC-03 engine. The normal shuffle uses Web Crypto and rejection-sampled Fisher–Yates; deterministic seeds and ordered fixtures are explicit test-only interfaces. Full state restoration verifies the 416 identities, burn count, dealing order, round replay, cursor, and cut transitions. Public projection excludes hidden burns, undealt stock, seeds, physical copy identities and private snapshots. Settlement acknowledgment is not chip accounting. Server transport authorization and database integration remain BAC-08 responsibilities.

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-04.01–02 | 52-card and 416-card construction; unique physical identities | Passed |
| BAC-04.03–04 | Rejection sampling, secure entropy, seeded fixtures, all 13 burn ranks | Passed |
| BAC-04.05–07 | Cut and final-round lifecycle; alternating and conditional dealing | Passed |
| BAC-04.08–10 | Full conservation, remaining-card information, automatic replacement | Passed |
| BAC-04.11 | Versioned snapshot recovery, replay validation, corruption rejection and repeated pre-deal void recovery | Passed |
| BAC-04.12 | Allowlisted public projection and future-order noninterference | Passed at module boundary |

Node 22.16.0: 60,235 assertions, 24 complete seeded shoes, 1,943 resolved rounds, 145 snapshot restorations, 24 cut crossings, 24 final rounds, 12 seeded replacements and secure generation/replacement. Recovery after 417 consecutive pre-deal voids passed. [Original qualification log and receipt](https://github.com/abvhiael/420-integrated-v0.1/tree/d2a437bd03f2e232146fcb8d0b59aae74b1132fe/qualification/53c6009a7a1a29b22043521b8644a16dbbe75c1d/bac04-local). Formal integration closure is recorded separately after merge verification.
