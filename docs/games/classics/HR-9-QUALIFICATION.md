# HR-9 — Endurance, capacity and integrated acceptance

Status: CLOSED — restricted repository acceptance. Public production release remains gated.

PR #1723 merged at `13fac6924df1ce7c8bbf6bb9c1b69de9c24ea32b`. Passing final authorization/browser test head: `9d70ae7146a63e8209acbcc5fc41704f0505b9da`. Final PR head `77764d2b6db182152c212ca150674092f866e34d` changes only the workflow log-prefix normalization; no runtime or test code change. No repeated capacity or browser workload for that correction.

## Retained evidence

- Run 50349424487, capacity job 155322486387, head 4ba116338093bbfefd23a4711451582bca107b37: PASS. 960 authoritative actions across four concurrent lanes, 420 bot actions, 540 human latency samples, elapsed 310.059 s, peak heap 4,068,952 bytes, retained heap 493,840 bytes, peak DB occupancy 4, p95 human 110.204014 ms, final goroutines 3. All constrained resource assertions passed. Bot decision p95 easy 5.915617 ms, medium 7.376655 ms, hard 7.417751 ms; 460 decisions per level. Artwork step passed in browser job 155322485788; its initial selector did not execute the browser test.
- Run 50351976889, job 155331351100, head 5f009257a83ae7a3b55987c595b80386d18ff2f2: local browser endurance PASS 158 actions and one-human desktop lifecycle PASS. Tablet rematch failed because harness used public join rather than private invitation acceptance. These are passing scenario results in a failed overall job, not a green workflow.
- Run 50365600020, job 155378763020, head 58dca8e0c87e2bea1bc31d45b9efbe83cb45c446: correct invitation action reached backend but was denied HTTP 403. Root cause: ordinary mutual-friend acceptance condition incorrectly applied to verified former public-room Hearts opponents.
- Run 50369172092, job 155391218700, head 9d70ae7146a63e8209acbcc5fc41704f0505b9da: TestHR9RematchAuthorization PASS (2.95 s), TestHR9AuthenticatedBrowser PASS (32.96 s), tablet and mobile lifecycle PASS. Eight sessions, six rematches, eight observed bot advances under 3500 ms independently checked from archived lifecycle.json. Rematch authorization is bound to server-created source-session provenance, terminal original Hearts room, original human roster, pending unexpired invitation, revision and current block checks. Ordinary invitations retain friendship requirements.
- Final workflow conclusion was failure despite both tests passing: exact-line grep failed to strip Go's first t.Logf source-location prefix. Corrected only the log-prefix normalization in 77764d2b6db182152c212ca150674092f866e34d. Executed corrected count, exact tablet/mobile marker and both explicit Go PASS gates against independently verified original archived logs using bash; all passed. No claim of a green final GitHub Actions run. No repeated successful workload; closure based on retained applicable scenario evidence and independently replayed acceptance gate.

## Permanent evidence

[Library archive](https://chatgpt.com/library/d/6b2570101cd48191ab3392e7bb459328). Five ZIPs 17251001731, 17251300247, 17250979048, 17257087256, 17258942503. Actual independent binary readback comparison, published SHA256 digests, ZIP CRC, original head.txt identities and all 22 internal SHA256SUMS entries passed. Complete job logs and artifact metadata retained alongside this record.

Existing resource and security assertions preserved, except the explicitly scoped rematch authorization correction above. Prior passing workloads were not repeated. Production deployment and live release acceptance are not part of this closure.
