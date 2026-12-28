# TB-01 — Tarabish artwork foundation

Status: QUALIFIED AND CLOSED, effective upon verified integration into main. No gameplay activation.

Source baseline: 34965d3b184cc9141a09523bec82f36c2ea67b1d. The approved Celtic logo and Cape Breton tavern wallpaper are unchanged. The 94 source PNGs total 9,837,229 bytes. The authoritative manifest pins their Git blob identities, dimensions, sizes and SHA-256 values. Eleven one-byte directory markers are not artwork.

Publication uses the existing build and static qualification pipeline. Ninety PNGs are eligible for publication; four sample panels remain reference-only and are never used to render scores, trump, trick count or chat. The runtime manifest records source and published checksums. All 36 card faces and the normalized tartan back use a 158 × 209 transparent PNG canvas. The seven face repairs correct all four missing Nine pips, malformed Spade glyphs and the Ace of Hearts corner index while preserving the original source masters.

The approved catalogue logo is registered, with the existing planned/non-playable state unchanged. The independent Tarabish asset/module budgets do not expand prior game allowances. No gameplay engine or backend changes are in scope.

Final GitHub qualification #52173495514 passed on 2026-12-27 at implementation commit 581819aa19d335d4255f57d4afc48a431c5f2c6a. The pinned Sharp 0.35.6 runner verified 94 source PNGs, 90 runtime PNGs, 36 card faces, artwork registration, the catalogue logo and disabled Tarabish launch controls. Shared static publication passed for 2,221 files (325,574,124 bytes). Original run #52170740898 retained two passing artwork tests and the catalogue-logo test; the unrelated legacy Go detail-page assertion remains outside TB-01. Corrective run #52171892123 passed Tarabish launch-lock and build, and exposed the inherited Potopoly CSS budget discrepancy. The final correction reconciles exactly 651 bytes of existing CSS without altering the stylesheet. All three ZIP digests, 28 archive member hashes and 91 publication-manifest entries were independently verified. Permanent evidence: [TB-01 qualification](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/tb01/run-52173495514/RECEIPT.json). No gameplay or online activation is authorized.

## Remaining Tarabish implementation roadmap

| Milestone | Scope | Status |
| --- | --- | --- |
| TB-02 | [Canonical rules specification and architecture](TB-02-RULES.md) | QUALIFIED AND CLOSED (PR #1868 merged) |
| TB-03 | [Deterministic rules and scoring engine](TB-03-ENGINE.md) | QUALIFIED AND CLOSED (PR #1870 merged) |
| TB-04 | [Easy, Medium and Hard computer opponents](TB-04-AI.md) | QUALIFIED AND CLOSED (PR #1871 merged) |
| TB-05 | [Cape Breton tabletop and interface](TB-05-TABLETOP.md) | QUALIFIED AND CLOSED (PR #1873 merged) |
| TB-06 | Wallet-free single-player integration | Pending |
| TB-07 | Authoritative multiplayer and PostgreSQL persistence | Pending |
| TB-08 | Social and catalogue integration | Pending |
| TB-09 | Browser, mobile and accessibility qualification | Pending |
| TB-10 | Security, JavaScript/Go parity and endurance | Pending |
| TB-11 | Production activation and final acceptance | Pending |
