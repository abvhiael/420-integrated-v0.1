# HSM-R05 — Refunds and cancellation recovery

**Closure:** Effective on verified authorized merge. Qualified implementation c14b7c3710b60c6f2b28584e9156bb4f6bc08314.

Merchant and governance funded refund transfers, request lifecycle, escrow unwind, tips, partial/full delivery, terminal orders, replay, and concurrent accounting qualified locally. Contract: 18 passing tests and two 100,000-iteration fuzz campaigns retained from unchanged contract source. Service: 51 passing tests retained from unchanged service source. Final dependency-corrected candidate: 23 ABI signatures, 35 Wallet tests and refund Chromium acceptance passed. Supplemental affected consumers: 10 backend, 11 frontend and 21 browser checks passed. Full and runtime web audits, backend dependency audit and redacted secret scan passed. No live-chain deployment or live settlement claimed. HSM-AUD-011 HSM-R10 analytics scope remains open.

Original failed and successful runs, corrected dependency and consumer evidence, orchestration failures, ZIP/member SHA-256 and metadata: qualification/hsm-r05/. Scope checks permit reuse only for the exact candidate and verified repository evidence; other changes follow ordinary qualification. Documentation checks and publication remain enabled.
