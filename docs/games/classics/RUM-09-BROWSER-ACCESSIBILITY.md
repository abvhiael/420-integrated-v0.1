# RUM-09 — Browser, mobile and accessibility qualification

**Status: CLOSED — internal scoped qualification.**

Entry: [RUM-08](RUM-08-MULTIPLAYER-FRONTEND.md) closed. Wallet-free local play and authenticated multiplayer remain separated. Public deployment is not authorized.

## Acceptance register

| Acceptance item | Disposition |
| --- | --- |
| Local and authenticated complete gameplay in Chromium, Firefox and WebKit | PASS — local evidence retained, final authenticated matches completed |
| Desktop, tablet, mobile, portrait and landscape layouts | PASS — six viewport orientations per engine |
| Fullscreen entry/exit and restoration | PASS — all three engines |
| Keyboard focus and touch; reduced motion | PASS — browser automated checks |
| Browser accessibility and accessible names/controls | PASS — automated browser-level scope; no claim of manual screen-reader, physical-device or WCAG certification |
| Avatar, card-back and table-colour options | PASS — 25 avatars, six backs, four colours retained |
| Model regression and portable AI worker | PASS — 14 model tests and three engine worker regressions |
| Publication isolation and artwork preservation | PASS — 203 runtime artwork assets retained; public production locked |
| Authenticated recovery, privacy and server authority | PASS — isolated PostgreSQL/browser qualification; RUM-08 retained evidence |
| Final source, merge and evidence integrity | PASS — 10/10 implementation blobs, zero mismatches; original and integration evidence independently read back |

## Final qualification and integration

- [Run #52657350043](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52657350043), job 162956903975, exact source `a02ba124ccff5f59c0bafdb35109c873b59fd3d9`, artifact 18202850570, digest `sha256:b9283e194da81ff044f5a5b2f5fb6bb192b875096de2cd3ef2b102d50a7529b5`.
- Authenticated completed moves: Chromium 51, Firefox 28, WebKit 55 (134 total). The successful browser reports and six-viewport matrix are retained in [the final qualification archive](https://github.com/abvhiael/420-integrated-v0.1/tree/b41ad3d7b331588e6fe3237786a95f04926d403e/qualification/a02ba124ccff5f59c0bafdb35109c873b59fd3d9/rum09); all 19 final archive entries passed independent checksum readback.
- Earlier unsuccessful runs and corrective receipts remain preserved. WebKit worker import failures, browser focus/action loss during polling, host configuration draft loss and stale membership revision were corrected. They are not open RUM-09 findings.
- Integration preflight examined 1,144 workflow definitions, predicted zero automatic triggers, and pinned the ten implementation blobs against base `bf5cdebba522413aed38ed40867a9d517132eac9`.
- Cleanup `8d88ce2d444ed4b8022c5c35e9c6d7943d759333` removed only three temporary qualification workflow/execution files. [PR #1913](https://github.com/abvhiael/420-integrated-v0.1/pull/1913) was clean and mergeable; merged to main at [394591a](https://github.com/abvhiael/420-integrated-v0.1/commit/394591a02e85f7da2dd021fd3b2a2463521b3525) with tree `2d6d9d7d26bdd1f9c12f5670351d5f3259ce4909`. All ten merged blobs matched the pinned manifest. Zero GitHub Actions runs on cleanup, PR or merge; five Cloudflare checks skipped.
- [Permanent integration and merge receipts](https://github.com/abvhiael/420-integrated-v0.1/tree/37eff301b07a69c7bca44b3ee507bcd498e54b2c/qualification/a02ba124ccff5f59c0bafdb35109c873b59fd3d9/rum09/integration) include three independently verified SHA-256 entries and the final PR, run and artifact metadata. Archive branches have not been represented as administratively immutable.

## Outstanding findings and release boundaries

- RUM-01-F01: inherited Backgammon static budget finding remains OPEN, separate from the Rummy qualification.
- Artwork likeness rights disposition remains OPEN; no public release authorization.
- RUM-05-F01 remains RESOLVED in RUM-07.
- The inherited global documentation warnings remain separately recorded; global documentation qualification was not rerun for this scoped closeout. Automated browser accessibility is not a manual assistive-technology or physical-device certification.
- Production deployment, production database migrations and authenticated multiplayer activation remain disabled.

**Formal closure:** RUM-09 is closed for its verified internal scope. Advance to [RUM-10 — Security, concurrency and endurance qualification](RUM-10-SECURITY-ENDURANCE.md).
