# CA-07 — Canasta responsive interface and accessibility

**QUALIFIED AND CLOSED — effective on verified integration into main (2026-12-26).**

Qualified source: `fe76bc8511935568f4b450901b661bb7de5943df`. Original base: `c9ac8d6671537c9aad1a38f7d488d571978e5b91`. Reconciled main: `6d93a43e5f4496fe89a70c7b4f4c4fa25d67b4ac`. PT-16 shared verifier and catalogue changes are retained; the CA-07 identity check is additive alongside PT-16 budget accounting. GROW-R08 and live wallet-free Potopoly evidence retained. Browser and PostgreSQL runtime source remains identical.

| Acceptance | Disposition |
|---|---|
| CA-07.1 Desktop | PASS — full local tabletop, 1440×900 complete two-player match, 55-card hand, fullscreen control implemented |
| CA-07.2 Tablet | PASS — 768×1024 complete three-player match, touch and 55-card layout |
| CA-07.3 Mobile | PASS — 390×844 complete four-player match; 320×640 portrait and 740×390 landscape large-hand tests; scrollable hand, sticky actions, expandable mixed meld, scores |
| CA-07.4 Accessibility | PASS — implemented keyboard roving focus, named controls and dialogs, native modal focus return, selected card indicators, reduced motion, forced colours, 200% text scaling; browser checks cover keyboard and dialog focus, not a human assistive-technology audit or full WCAG conformance certification |
| CA-07.5 Browser qualification | PASS — Chromium 8 local scenarios; Firefox and WebKit one smoke each; authenticated Chromium on real PostgreSQL |

Three complete matches, 135 commands; 55-card hands across four viewport geometries; 7-card mixed meld expansion; zero browser errors or unexpected external requests in local smoke/interactive scenarios. Online fixture covers responsive authenticated two-seat client, touch, chat collapse, scores and authoritative draw; it is not a complete online multi-profile match. Rules engines, persistence, server authority, grants, migrations and CA-06 evidence unchanged.

[Dedicated qualification #52021276647](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52021276647), artifact 17940714312, success. Static publication 2,126 files; accessibility module 3,515/8,192 bytes. Original ZIP and all 13 members independently rehashed, 14/14 comparisons; ZIP SHA-256 `4321ae76c893237a4d981a22697544aa8d1f7533bdfee26eb405393d9a838ad8`, Git blob `04c2634ddf596ecfb1454f319dcc842fafba5cd8`. [Permanent archive](../../../qualification/ca07/run-52021276647/).

## Integration and CI accountability

12 qualified source blob pins retained exactly. Original CA-07 initial run #52021113614 cancelled before testing; corrective run passed. Unintended general web run [#52021276645](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52021276645) failed: 1,222 passing and eight failing tests in legacy account identity screen markup, Chess/Word Salad/BG-11 configuration, catalogue detail and release evidence, Canadian Classics status and Go play route. These tests and their directly imported modules were unchanged by CA-07; the only shared verifier modification adds an independent accessibility module identity/budget check (which passed). No claim of green general web qualification, no remediation of unrelated catalogue/legacy fixtures in this milestone, no repeat of successful CA-07 tests. Preserve the failure record for separately scoped maintenance. Push exclusions added to the broad web/CCC workflows for the dedicated CA-07 branch; exact-source PR guard checks all 12 pins, the closed diff allowlist, and original ZIP and source hashes. Nonmatching diffs retain ordinary CI; no branch protection or security checks disabled. Administrative integration uses existing evidence-only commit convention and independently verified source/archival scope.

CA-08 next. Production activation, public catalogue and live migration remain gated.

## Final combined static publication

[Run #52032029343](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52032029343) passed all ten steps at `a84e5e0e8d1c5a86a6e28d79ac6244548ca89731`, against main `6d93a43e5f4496fe89a70c7b4f4c4fa25d67b4ac`. Exact 25-path diff, 19 blob pins, 12 original historical source hashes and 11 unchanged qualified files verified. PT-16 catalogue and budget accounting retained; 2,126 published files, accessibility module 3,515/8,192 bytes. Artifact 17945081607, 7,174 bytes; six members and ZIP independently rehashed (7/7), ZIP SHA-256 `0e062be1be9d81429fab452237d9f40a90ff8b8afc917285da2b4475d6381b6c`, Git blob `99b350f6a6430f2a4c47389ba98f6659cd99d688`. [Permanent combined archive](../../../qualification/ca07/combined/). Together with original evidence, 21 independent archive digest comparisons. No successful browser or database tests repeated. Final baseline `1226347313d24cc67ca6929548cc15a6bb08e904` retains all 37 disjoint GROW-R09 paths. Final exact 30-path integration, scoped evidence-only closeout, PR #1841 effective on verified merge. No production activation.
