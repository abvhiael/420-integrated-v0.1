# GF-9 Performance and capacity
Baseline: GF-8 merged 3d2ac7388f0db6ea8babc8bad40145053fee22c1. Existing security evidence remains valid.
## Acceptance
Use the established 6,000,000-byte PNG publication and 16 MiB decoded RGBA ceilings; browser initial resource transfer allows bounded response overhead (6,100,000 bytes). Measure cold/warm readiness and synchronous selection (<100 ms), Easy/Medium/Hard decision p95 (<250 ms) for each seat count, authoritative human action p95 (<500 ms), and bot pacing separately. Four independent persistent rooms execute at least 192 accepted transitions, including computer turns, on PostgreSQL with a 12-connection pool. The Linux capacity test runs with a 50% CPU quota, 512 MiB memory limit and no swap. Measure peak heap, retained heap, connections, goroutines and journal cardinality; report actual measured capacity rather than extrapolating to unlimited rooms.
The dedicated browser test measures real local and authenticated tabletop interaction on desktop, tablet and mobile Chromium with CPU throttling. Preserve original screenshots, logs, metrics, tested commit and checksums. Production activation remains separately gated.
## Status
Implementation and qualification in progress; no measured performance result is claimed before CI acceptance. 
