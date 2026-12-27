# CA-09 — Canasta wallet-free local production publication

**Disposition: QUALIFIED AND CLOSED — effective upon verified integration into main (2026-12-27).**

## Exact source and custody

- Qualified source: `2a9c154e25a6048a432cff2c8aa3e174b0262292`.
- [Qualification #52141887650](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52141887650): candidate, publication and independent archive/readback jobs all passed.
- Candidate artifact: `17988801965`; SHA-256 `bb04b6347fedeb4f13ba456c2bb742e43a49159e6052e06cd39efed99145a56a`.
- Permanent archive: [run-52141887650](../../../qualification/ca09/run-52141887650/); archive commit `2aa06dc5a805f1ced89b2680090076b03228d100`. Separate archive job 161234890462 independently rehashed all 50 archived members after fetching the committed repository readback.
- Canonical deployment: `8c839c99-bd23-47db-8405-1ca354312b09`; previous deployment `fd4da00b-525e-4ef1-9492-d00fbea277b8`. [Canonical play route](https://bonggoggles.420integrated.org/games/canasta/play/).
- Exact integration baseline: `7f1733b30f968098cba011a0940b5c688fe1f464`. All 130 previously archived/qualified changed paths retained with identical Git blobs; 39 concurrent paths preserved, zero overlap. [Integration manifest](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/ca09/INTEGRATION.json).

## Acceptance register

| Requirement | Result | Evidence |
|---|---|---|
| Retained exact source, configuration, dependency identities and isolated extraction | PASS | candidate/SCOPE.json; candidate/retained-source.log; candidate/CANONICAL-RECONCILIATION.json |
| Canasta-only overlay and all unrelated file identities | PASS | candidate/PACKAGE-DELTA.json; candidate/downloaded-package.sha256; candidate/package.sha256 |
| Artwork, runtime identity, budgets and direct routes | PASS | candidate/PACKAGE.json; candidate/PACKAGE-DELTA.json; candidate/candidate-browser.log |
| Publication of retained candidate without rebuilding | PASS | publication/PACKAGE-RECEIPT.json; publication/recovered-package.sha256; publication/deploy.log |
| Canonical HTTP/MIME/cache and resource byte identity | PASS | publication/LIVE-HTTP.json; 197 resources |
| Live catalogue and wallet-free route | PASS | publication/LIVE-CATALOGUE.json |
| Complete two-, three-, four-seat matches and scoring | PASS | publication/LIVE-BROWSER.json; 20/65/50 commands |
| Desktop/tablet/mobile; large frozen pile and manual order refresh recovery | PASS | publication/LIVE-BROWSER.json; 1440×900, 768×1024, 390×844; 31-card pile, 55-card hand |
| Computer local setup, wallet-free behaviour and corrupt-save recovery | PASS | publication/LIVE-BROWSER.json; prior CA-03/CA-04/CA-07 evidence retained |
| Authenticated online production remains locked and unauthenticated API denied | PASS | publication/LIVE-HTTP.json; HTTP 401; locked pages |
| Final deployment identity | PASS | publication/pages-after.json; publication/FINAL-STATUS.txt |
| Permanent archive and independent repository readback | PASS | SHA256SUMS; 50/50; archive job 161234890462 |

## Scope and CI accountability

Published candidate contains 2,129 files: 2,116 byte-identical retained files, four additions, nine changed files and zero removals. All changed paths are Canasta runtime or its three shared catalogue modules; no unrelated differences. The live release is based on the verified canonical package rather than an unrelated newer staged source package. No unrelated gameplay was repeated. Historical failed orchestration attempts remain archived and are not represented as passing. Previous catalogue and build evidence was retained; only the outstanding package and live publication checks were executed.

Integration uses the exact qualified scope and documentation/receipt changes only; the final commit and merge use skip-CI and Cloudflare-skip markers to avoid rebuilding or replacing the already qualified live deployment. Existing branch protections and qualification requirements are not modified. Production online multiplayer is not activated; CA-10 remains the next milestone.
