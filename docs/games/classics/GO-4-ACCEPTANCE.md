# GO-4 — Computer opponents

Status: **Backend integration PASS; browser qualification pending.** Production inactive.

The canonical GO-3 rules remain authoritative. Easy/Medium/Hard use 1/2/3-ply bounded beam search, with bounded ladder reading for Medium/Hard. Browser practice supports either human color through a dedicated Worker, with 1500 ms minimum visible pacing and cancellation/retry. Restricted backend registration uses a separate Go worker with advisory locking, round-robin sweeps and stale-sequence protection. No GPU or external API. The GO-3 Article 7 exception remains frozen; scoring memoization reuses exact board verdicts rather than changing adjudication.

Evidence: [GO-4 qualification](GO-4-QUALIFICATION.json). Six seeded matches per language, twelve scored finishes, zero illegal moves, identical scores and outcomes. All 27 canonical states retained. Native tactical and cache-race qualification passed; JavaScript isolated worker protocol passed all six color/difficulty combinations. Explicit work caps and bounded retained boards are implemented; peak RSS/heap is not measured.

Backend integration: actual serving service build and test package compile passed; real PostgreSQL 16 concurrency and dedicated scheduling passed for all three levels. Non-race peak RSS: 19,104 KiB for PostgreSQL worker test and 67,248 KiB for a full 304-action Hard/Medium match. [Verified backend evidence ZIP](GO-4-evidence/run-50699119498/backend.zip), SHA-256 `3191068445ed77b373890b3131e0060f5e0aa7aaa6989cb4dac7768afa3bb257`. All seven internal checksums independently verified. Immutable source `7e01da8d6fa210c326c8ef7792d9f841013edb2d`.

Pending only: actual Chromium responsiveness, visible pacing, and browser peak memory. Browser-only retry #50699297539 after the initial npm lockfile failure. Keep GO-4 open and production inactive pending these results.
