# FH-07 — Final functional, endurance and security qualification

Status: QUALIFIED AND CLOSED (2026-12-25, effective on main merge); restricted acceptance only; production remains disabled.

Retain FH-01–FH-06 exact-source evidence for unchanged canonical rules, AI, persistence, cold backend restart and responsive browser interfaces. New qualification: 10,000 disjoint seeded complete Go matches, independent scoring/trick oracle, 2,288 synthetic scoring boundary cases, randomized JS/Go full-state parity for 128 complete matches, sampled restore and rejection atomicity, authenticated adversarial/concurrent multiplayer, scoped dependency build and reachable vulnerability scan. No production activation. Synthetic scoring cases are not observed full-match outcomes; randomized contract policy is not an AI skill benchmark.

## Final acceptance register

| Gate | Result |
|---|---|
| Exact source and retained FH-01–FH-06 evidence | PASS — no production implementation changes; retained browser and cold backend restart qualification |
| Independent scoring and trick oracle, complete randomized endurance | PASS — 10,000 distinct seeded complete matches in four disjoint shards |
| Contract outcome coverage | PASS — observed success and failure for every one of 26 contracts |
| Scoring boundaries | PASS — 2,288 synthetic settlement cases, all 26 contracts, all four bidder seats and 0–10 tricks; scores 0 and 999 |
| Randomized JavaScript/Go parity | PASS — 128 complete matches, 39,590 accepted transitions, all per-match full-state trace digests equal |
| Card conservation, invalid-command atomicity and trusted restore | PASS — 209,056 rejected commands, 68,415 sampled restorations |
| Authenticated security and hidden-card confidentiality | PASS — guest/outsider, wrong actor, seat spoof, oversized payload, result-field injection, cross-origin and private card probes |
| Race-detected concurrency and journal consistency | PASS — two concurrent completed PostgreSQL matches, 842 additional accepted commands, eight competing requests and eight identical retries; no reported data races |
| Dependency integrity and economic isolation | PASS — affected service build, Go module verification, engine dependency and game-specific imports |
| Reachable vulnerability scan | PASS — no vulnerabilities found in scoped govulncheck analysis |
| Permanent evidence archival and independent verification | PASS — nine ZIPs, 40 internal checksums, ZIP CRCs, SHA-256, run/source identity and repository Git blobs; cancellation-only artifact has no source SHA because checkout did not complete |

### Complete endurance metrics

| Seed range | Matches | Accepted commands | Hands | Rejected commands | Restorations | Nominations | Redeals | Retained heap growth (bytes) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 1–2,500 | 2,500 | 771,123 | 17,116 | 52,222 | 17,090 | 2,485 | 147 | 63,480 |
| 2,501–5,000 | 2,500 | 770,497 | 17,102 | 52,146 | 17,076 | 2,576 | 147 | 61,776 |
| 5,001–7,500 | 2,500 | 773,114 | 17,154 | 52,342 | 17,134 | 2,530 | 147 | 49,000 |
| 7,501–10,000 | 2,500 | 772,643 | 17,136 | 52,346 | 17,115 | 2,567 | 147 | 45,952 |
| Total | 10,000 | 3,087,377 | 68,508 | 209,056 | 68,415 | 10,158 | 588 | maximum 63,480 |

Aggregate observed success/failure counts (not synthetic scoring cases):

| Contract | Made | Failed |
|---|---:|---:|
| 6-spades | 407 | 721 |
| 6-clubs | 637 | 876 |
| 6-diamonds | 780 | 1,118 |
| 6-hearts | 865 | 1,418 |
| 6-no-trump | 1,027 | 1,641 |
| 7-spades | 578 | 2,474 |
| 7-clubs | 695 | 2,687 |
| 7-diamonds | 754 | 2,905 |
| 7-hearts | 696 | 3,014 |
| 7-no-trump | 944 | 3,052 |
| 8-spades | 381 | 3,831 |
| 8-clubs | 334 | 3,913 |
| 8-diamonds | 333 | 3,636 |
| 8-hearts | 323 | 2,921 |
| 8-no-trump | 235 | 2,726 |
| 9-spades | 66 | 2,431 |
| 9-clubs | 71 | 2,439 |
| 9-diamonds | 71 | 2,429 |
| 9-hearts | 51 | 1,838 |
| 9-no-trump | 63 | 1,811 |
| 10-spades | 8 | 1,854 |
| 10-clubs | 3 | 1,876 |
| 10-diamonds | 3 | 1,898 |
| 10-hearts | 11 | 1,894 |
| 10-no-trump | 6 | 1,849 |
| Nullo | 82 | 1,832 |

### Qualification provenance and corrective history

- [Original #51853175267](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51853175267), candidate `21fac0d660bf3a280dc356962f21ea54c382bec9`: scope, three endurance shards and dependency gates passed; security fixture panicked before the unauthenticated assertion when given a nil cookie; seeds 1–2,500 cancelled while in checkout, before test execution. Seven permanent original artifacts, 30 checksums, including the cancellation record.
- [Security correction #51857695662](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51857695662), candidate `87df72766526a3de42b0ae41344d4ec415b74ba4`: omitted the cookie entirely for the guest test, no production change. Both security and archival jobs passed. One artifact, three checksums.
- [Endurance recovery #51858715796](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51858715796), candidate `a6fe77b9d502abd16b49f8f1fe20b87cbe21e657`: sparse checkout with bounded checkout timeout, unchanged endurance/parity source checks passed. Only the unexecuted seed range, settlement boundaries and parity executed; both jobs passed. One artifact, seven checksums. All three successful prior shards, dependency and corrective security tests retained without rerunning.

[Permanent evidence](../../../qualification/fh07/) contains immutable original and corrective ZIPs and provenance. Independent download verification matched all nine archives to their Git tree blob hashes and sizes, all 40 internal checksums, ZIP CRCs and run identities, all eight available source SHA records, non-overlapping seed ranges, 26-contract outcome coverage, and matching 128 parity digests. Runtime source unchanged from FH-06. No production or live identity/Neon claims; concurrent commands use authenticated fixture subjects and accelerated eligible timestamps, separately testing HTTP authorization and replay. Parity is over 128 of the seeded matches, not 10,000 JS matches. Prior responsive browser and actual cold-process recovery qualification retained; no redundant browser execution. FH-08 remains open. Closure takes effect on main merge.
