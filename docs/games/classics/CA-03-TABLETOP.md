# CA-03 — Interactive Canasta tabletop and wallet-free local gameplay

Status: QUALIFIED AND CLOSED, effective upon verified integration into main (2026-12-26). Isolated wallet-free local preview only; no production activation.

The standalone local preview is `/core/canasta-table.html`. CA-01 catalogue/online routes remain gated; production publication is CA-09. The existing CA-02 JavaScript engine is the sole rules authority. No API calls, account, wallet, wagers or authenticated storage are used.

Features: two/three/four real seats, per-seat avatar and username, turn/partnership/score/card-count panels, local hot-seat privacy, a continuously visible single-human hand, horizontal scroll and expansion, rank/suit/manual arrangement, multi-selection and wild allocation, legal capture/meld/discard/exit/permission controls, score journal, history, integrated rules, options and fullscreen. Computer turns now consume the qualified CA-04 per-seat strategy; the CA-03 results below describe the original qualified baseline. Presentation effects use committed transitions, adjustable speed, reduced motion, optional local sound, natural/mixed stack inspection, and frozen-pile marking. Local save schema v1 retains an exact canonical replay journal, manual hand order, distinct storage namespace, import/export, corrupt quarantine and confirmed restart/rematch.

## Acceptance register

| Checkpoint | Qualified result |
| --- | --- |
| CA-03.1 — Tabletop construction | PASS — actual published two-, three- and four-seat tabletop |
| CA-03.2 — Dynamic player panels | PASS — local seat configuration, avatar, dynamic turn and score presentation |
| CA-03.3 — Hand management | PASS — 55-card hand after a 31-card frozen-pile capture; sorting, manual movement, expansion and refresh retention |
| CA-03.4 — Interactive controls | PASS — 135 complete-match browser commands; both partner permission outcomes |
| CA-03.5 — Presentation | PASS — committed capture animation, fresh dealing, reduced-motion profiles |
| CA-03.6 — Canasta presentation | PASS — natural/mixed stacks and expansion, including seven-card mixed canasta |
| CA-03.7 — Local persistence | PASS — local save/replay, resume, rematch, computer play and corrupt-save recovery |
| Local controller | PASS — 7/7 |
| Chromium | PASS — 8/8; zero browser errors and unexpected external requests |
| Static publication | PASS — 2,112 files; four tabletop files exact identity; 50,196/81,920 bytes |
| Evidence | PASS — original ZIP digest, eight evidence checksums, 16 CA-03 and 26 retained CA-02 source checksums; committed Git readback |

- Qualified source: `2dd2e0842f9c28bbc7bd8a65bd89854836644b59`; baseline: `915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f`.
- [Successful qualification and archival](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51983070270); artifact 17925744745.
- [Permanent evidence](../../../qualification/ca03/run-51983070270/); archive commit `5d3063cc71476f02785e6708212e1b2082b1b567`.
- Full-match terminal scores: two seats 5370/3800, three seats 8060/6420/6420, four seats 5155/4280/5155/4280.
- Exact source integration verified by unchanged baseline and archive-only descendant; no additional application qualification needed.

CA-04 is qualified in the [AI acceptance register](CA-04-AI.md); CA-05–CA-10 remain planned. CA-05–CA-06 implement authenticated multiplayer/social functionality; CA-07 expands responsive and accessibility qualification; CA-09–CA-10 govern production activation. BC-17 remains open.
