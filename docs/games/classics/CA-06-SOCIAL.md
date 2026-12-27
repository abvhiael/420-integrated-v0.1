# CA-06 — Canasta social features, history and statistics

**QUALIFIED AND CLOSED — restricted acceptance, effective upon verified integration into main.** 2026-12-26. Production activation, public catalogue and live migration remain prohibited by the existing CA-05 restricted acceptance boundary.

## Scope and acceptance register

| Checkpoint | Disposition on original source |
| --- | --- |
| CA-06.1 — Room chat | PASS — authenticated room access, durable delivery, request idempotency, blocked and outsider access rejection; collapsible desktop/mobile chat and literal DOM rendering in Chromium |
| CA-06.2 — Invitations and rematch | PASS — private mutual-friend invitation, expiry and block rejection, rematch source linkage, roster substitution rejection, request replay, fresh acceptance and readiness, prior match history retained |
| CA-06.3 — History and statistics | PASS on exercised two-seat completed match — server-authoritative replay, final scores and hand count, natural/mixed canastas, outsider isolation and restart consistency; red threes, discard captures, largest capture, concealed finishes and duration projected from verified match authority |
| CA-06.4 — Nonmonetary achievements | Implemented ten provisional achievement rules, derived from authoritative completed results; career completion count and 100-match Master threshold. Original qualification exercises completed-match statistics and checks the one-match Master-negative case; it does not independently exercise every individual award threshold, multi-profile statistics or 100 completed matches. These broader verification cases remain required before production qualification. |
| Database grants | PASS — existing CA-05 restricted grant test exercised against migration 030 and changed Canasta grants |
| Browser | PASS — authenticated desktop/mobile room chat, reload persistence, literal rendering, collapse, empty history and outsider isolation |
| Static publication | PASS on original source — 2,121 published files, 23,354/40,960 bytes for three exact online assets |
| Permanent original evidence | PASS — original ZIP and all seven member digests independently recalculated; committed blob identity independently matched |
| Final integration | PASS — combined PT-14 static publication, 2,125 files, unchanged 15 original source digests and eight original archive digests |
| PR/merge/closure | PASS on qualification and exact-source/evidence reconciliation; closure effective on verified PR #1837 merge |

The retained Canasta journal is the authority. History returns at most 20 recent authorized match records and a lifetime completed count. Comeback uses a provisional 1,000-point deficit. Achievements are not financial rewards and no attention, XP or wallet integration is introduced. Existing CA-05 2/3/4-player gameplay evidence is retained; the CA-06 completed-history fixture is two-player. No claim of exhaustive achievement qualification or production readiness is made.

## Evidence custody and integration baseline

- [Original qualification run 52013104572](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52013104572), artifact 17938255046, qualified source `369199317c419dbf629d75b8ab9af4fd29cffeb6`.
- [Original permanent archive](../../../qualification/ca06/run-52013104572/) at archive commit `eb44a9c64f33ee94ca2b17c1ac0459cee30ccf46`.
- ZIP SHA-256 `8ac063e6ec8df70ca42ddd88b6fd8f4b37b701d5381575ca1f4aebfb34ff488a`; Git blob `41b7c3ad558fc432fa52c5b381dfa947f82792b0`. All eight independent original digest comparisons matched; original source manifest records 15 files.
- Exact combined baseline `9e704eff4d97faeb2ac275df2480d68d8d8403b2` preserves GROW-R04/R05 and PT-14. 101 changed baseline paths, no overlap with 15 originally qualified paths. Migration 030 retains 028/029; no engine or Potopoly qualification evidence modified.
- [Combined publication-only qualification #52018109889](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52018109889), source `b60c20d57364c0740c25675d9ebe65ecd21543e9`, exact archive and source readback plus static publication only. Original PostgreSQL and Chromium tests are not repeated.

## Final integration restrictions

The original source and archive pins, final integration baseline and allowable administrative closeout paths are recorded in [CLOSEOUT-SCOPE.json](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/ca06/CLOSEOUT-SCOPE.json). Only the qualified source and verified evidence may enter the closeout PR; any additional application or dependency changes require scope reconciliation. No branch-protection or ruleset changes; evidence-only final commit convention is used only after combined qualification has passed. Formal closure is effective only on verified integration into main. CA-07 is next after closure.

## Final combined integration evidence

[Run 52018109889](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52018109889) passed at exact source `b60c20d57364c0740c25675d9ebe65ecd21543e9`; all 15 original source digests and eight original archive checks reconfirmed. Final publication 2,125 files. [Integration archive](../../../qualification/ca06/run-52018109889/) artifact 17939648885. Six member digests and ZIP SHA-256 `100b3e0f700836ba6a6e6e47e846cd80645d2c59dbc378d3f4d472aa945027eb` independently matched. Latest main `c04b7e17737366debafa4b6d61ea9193c98761a5` contains GROW-R06/PT-15; no source overlaps, both roadmaps reconciled against latest, Potopoly package additions retained. PR #1837 closure effective on verified merge. No production activation.
