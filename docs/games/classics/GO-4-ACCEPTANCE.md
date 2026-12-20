# GO-4 — Computer opponents

Status: **IMPLEMENTED — local engine qualification PASS; integration pending.** Production inactive.

The canonical GO-3 rules remain authoritative. Easy/Medium/Hard use 1/2/3-ply bounded beam search, with bounded ladder reading for Medium/Hard. Browser practice supports either human color through a dedicated Worker, with 1500 ms minimum visible pacing and cancellation/retry. Restricted backend registration uses a separate Go worker with advisory locking, round-robin sweeps and stale-sequence protection. No GPU or external API. The GO-3 Article 7 exception remains frozen; scoring memoization reuses exact board verdicts rather than changing adjudication.

Evidence: [GO-4 qualification](GO-4-QUALIFICATION.json). Six seeded matches per language, twelve scored finishes, zero illegal moves, identical scores and outcomes. All 27 canonical states retained. Native tactical and cache-race qualification passed; JavaScript isolated worker protocol passed all six color/difficulty combinations. Explicit work caps and bounded retained boards are implemented; peak RSS/heap is not measured.

Pending only: full service compile, PostgreSQL worker concurrency/timing, actual Chromium worker responsiveness/pacing, measured peak memory. The new tests are committed but integration tests are not reported as run. The environment cannot clone GitHub or reach a PostgreSQL fixture. Keep production disabled and GO-4 open until these gates pass.
