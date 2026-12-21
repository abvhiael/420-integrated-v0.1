# GO-9 — Security, concurrency and final qualification

Status: CLOSED — merged to main; GO-9 repository-level qualification complete.

Candidate 07194495dcae76e6b4edccbc5f3be457d9af29e8; backend qualified at 1c930aeeacde32dedbf52029e6289cedc1147e07, initial JavaScript/Chromium/AI checks at 0bf8e02b97032dcd6ec6d038db49d7ab1ed0c895. The later changes are confined to the nil-cookie fixture, service build toolchain, and patched image-publishing dependency/lockfile; prior application behavior and successful evidence retained. The exact audited lockfile is committed without regenerating it.

## Final acceptance matrix

| Qualification area | Result / evidence |
|---|---|
| Artwork and asset publishing | PASS — GO-2 supersedes GO-1's older missing-logo report; final sharp 0.35.6 build PASS |
| Board geometry and responsiveness | PASS — GO-2 six viewports, 361 intersections; GO-9 desktop/mobile retained |
| JavaScript rules engine | PASS — GO-3 canonical evidence; GO-9 three security/resource tests |
| Backend rules engine | PASS — GO-3; GO-9 strict command ingress |
| Cross-engine parity | PASS — GO-3 27 states and 13,250 comparisons; authorized Article 7 exception retained |
| Easy AI | PASS — GO-4/GO-9 361/361 computation budget |
| Medium AI | PASS — GO-4/GO-9 409/457 computation budget |
| Hard AI | PASS — GO-4/GO-9 481/633 computation budget |
| Wallet-free local gameplay | PASS — GO-5 |
| Authenticated multiplayer | PASS — GO-6 and GO-9 security API |
| PostgreSQL persistence | PASS — GO-6/GO-8/GO-9 |
| Independent restart recovery | PASS — GO-6/GO-8 |
| Concurrent move handling | PASS — GO-6; GO-9 four matches, 96 actions |
| Scoring agreement | PASS — GO-8; fresh duplicate consent rejected in GO-9 |
| Disputed scoring | PASS — GO-3/GO-8 and GO-9 scoring dispute |
| Chat and moderation | PASS for existing authorization, sanitization and blocking controls — GO-7 and GO-9; no new message-reporting feature claimed |
| History and rematch | PASS — GO-7/GO-8 and GO-9 journal immutability/tampering |
| Desktop Chromium | PASS — 1366px keyboard/review, 361 intersections |
| Mobile Chromium | PASS — 390px scoring/review, 361 intersections |
| Accessibility | PASS — dedicated keyboard, score-label and dialog scenarios; no comprehensive WCAG certification claimed |
| Resource and capacity limits | PASS — three AI budgets, bounded journal/review, rate limits, 96 concurrent actions, peak heap 4,585,864 bytes (4.37 MiB), 1,146ms |
| Security and authorization | PASS — guest/forged/outsider, private-room consent, strict payloads, invalid/stale/conflicting/replayed commands, dispute, block, write/review limits, journal integrity, nonfinancial flags |
| Dependency integrity and applicable security | PASS — go mod verify, service dependency isolation; patched Go 1.26.12 service build and reachable scan clean; sharp 0.35.6 lock/install/native version, npm audit zero findings, actual frontend publishing build |

## Scope and qualification disposition

The historical nil-cookie fixture panic, Go 1.23.12 standard-library findings, missing npm lockfile and vulnerable sharp 0.34.3 are preserved in the original evidence. Corrective backend retry passed both previously unfinished tests. The Go 1.26.12 service-specific build and reachable scan passed. The locked sharp 0.35.6 dependency audit and publishing build passed. No security suppression or waivers added. Previously successful JavaScript, Chromium, command-boundary and AI tests were not rerun. The GO-3 authorized 52 unknown Article 7 verdicts remain expressly unresolved, nonblocking as previously approved; no exhaustive proof claimed.

[Qualification manifest](GO-9-QUALIFICATION.json) records seven byte-identical original archives, 36 independent internal SHA-256 checks and immutable candidate IDs. The original GO-2 screenshot ZIP is separately retained as previously recorded. All existing GO-1 through GO-8 evidence remains intact.

Repository-level qualification is complete. Production activation is separately gated: the existing Render build command must use the [pinned service build script](GO-9-SERVICE-TOOLCHAIN.md) and the deployed binary version must be verified at release. The live Render service was not changed or deployed.

## CI accountability

Dedicated isolated workflows only; four invocations cover initial qualification, unfinished backend/dependency gates, missing-lock audit, and the patched sharp publishing build. No unrelated game, ResourceProtocol, Resource 8A8, AUTH-8–11 or broad Runtime Slice suites dispatched. Evidence/closure changes are administrative and use [skip ci].

## Formal closure

2026-12-21: [PR #1738](https://github.com/abvhiael/420-integrated-v0.1/pull/1738) merged to main as `78604fe391ca3afa27b23a37c802f25066f31fe3`. The exact audited dependency lockfile and all seven original qualification archives are retained. All required GO-9 repository-level qualification gates are satisfied. GO-3's authorized 52 unresolved Article 7 verdicts remain unchanged. Production activation and verification of the pinned toolchain in the live Render service remain separately gated. GO-9 is formally closed.
