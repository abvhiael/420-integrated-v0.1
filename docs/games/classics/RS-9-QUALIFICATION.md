# RS-9 — Rollin’ Stoned qualification and closure

Status: QUALIFIED / CLOSED for restricted repository acceptance. Not production authorization.

- PR [#1687](https://github.com/abvhiael/420-integrated-v0.1/pull/1687), tested head `28c0cacc51a1768f28fd87330d643b96992f23cf`, merge `0ce14586cf82ebde93a2e18957e77db4a8532a53`.
- 37/38 workflows passed. The sole failure is BG-9 CPU headroom, retained below. All 56 previously successful workflow results remain in GitHub; no reruns requested.
- [Dedicated RS-9](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49462052442): both jobs passed; 12 adversarial rules, 12 PostgreSQL concurrency, 12 authenticated Chromium scenarios, 120,000 server randomness samples, frontend adversarial tests, four constrained matches with 192 actions.
- [Shared backend](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49462052197), [AUTH](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49462052428), [web](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49462052194) passed. The former 40-minute timeouts were caused by duplicate dedicated tests in generic race suites. Explicit rs9_acceptance build tags preserve dedicated coverage and remove that duplication.

## Capacity

512 MiB, 0.5 vCPU, 12,500,992 byte cgroup peak (limit 429,496,729); 153.210662 ms human p95 (limit 250); peak DB connections 4 (limit 9); peak heap 4,005,152 bytes; 192 actions in four concurrent matches, all journals verified. These are test results, not a production benchmark.

## BG-9 reconciliation

[Passing prior run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49453426476) at `168c1597030a623e946c0fdd603ce91e564ec8cb`: 192 actions, 15.761403 CPU seconds, 65.67% projected utilization at 4 actions/s, 4.264 sustainable actions/s at 70%. [Later failing run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49462052313): functional persistence test passed, 192 actions, 17.078834 CPU seconds, 71.16% projected utilization against 70% threshold, 3.935 sustainable actions/s. The exact intervening commit changes only three RS-9 test build constraints and dedicated workflow commands, no production code or BG-9 workload. Reuse prior passing evidence for this restricted milestone; do not represent the failing check as passed or infer stable CPU headroom. Production gate retains this variability risk and must confirm capacity.

## Permanent evidence

Persistent Library /BongGoggles/RS-9/; latest four archives independently retrieved, SHA-256 matched GitHub metadata and ZIP CRC checked. RS-9 internal manifests cover all 32 non-manifest members and embedded heads match tested revision. BG-9 archives contain two logs each, no embedded head or internal manifest; provenance is from GitHub artifact metadata and matching digest.

| Archive | Artifact ID | SHA-256 |
|---|---|---|
| RS9-28c0cacc-adversarial.zip | 16843577293 | c823f173930a9f0219431a47ce632f47f14988d02d03422a0fb43ba9c5a7f6f1 |
| RS9-28c0cacc-capacity.zip | 16842797701 | c71998d400c4a95ccc43ba4eccbfb49ca2d40a254c3b83b1157ec1f6f806da61 |
| BG90-28c0cacc-failure.zip | 16842844588 | 7826c562144dd56a27940ef328b531846c9c0a2fc63ec0027964d53b0aeea54b |
| BG90-168c159-pass.zip | 16840131150 | 1857d3051a1a5b5e59e9dd7af2413e98da7b2ba6bcfbcdfa3096392640a00c1a |

Four earlier archives (16839772852, 16839623583, 16836923599, 16836598334) also retained. Repository-wide redundant workflow triggering remains a separate CI deficiency. No assertion of exhaustive independent security audit or production release is made.
