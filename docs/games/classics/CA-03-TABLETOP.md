# CA-03 — Interactive Canasta tabletop and wallet-free local gameplay

Status: implementation candidate; focused qualification pending.

The standalone local preview is `/core/canasta-table.html`. CA-01 catalogue/online routes remain gated; production publication is CA-09. The existing CA-02 JavaScript engine is the sole rules authority. No API calls, account, wallet, wagers or authenticated storage are used.

Features: two/three/four real seats, per-seat avatar and username, turn/partnership/score/card-count panels, local hot-seat privacy, a continuously visible single-human hand, horizontal scroll and expansion, rank/suit/manual arrangement, multi-selection and wild allocation, legal capture/meld/discard/exit/permission controls, score journal, history, integrated rules, options and fullscreen. Basic computer turns consume legal witnesses; differentiated AI is CA-04. Presentation effects use committed transitions, adjustable speed, reduced motion, optional local sound, natural/mixed stack inspection, and frozen-pile marking. Local save schema v1 retains an exact canonical replay journal, manual hand order, distinct storage namespace, import/export, corrupt quarantine and confirmed restart/rematch.

Qualification: focused controller tests, actual browser play in every seat profile, large-hand capture, privacy, persistence, permission, mixed and natural meld rendering, presentation sequencing, publication identity and no external requests. No engine, unrelated application, authentication, or infrastructure suites are repeated.
