# RUM-10 — Security, concurrency and endurance qualification

**Status: ACTIVE — qualification scope opened; implementation and execution not yet started.**

Entry gate: [RUM-09](RUM-09-BROWSER-ACCESSIBILITY.md) closed and integrated at `394591a02e85f7da2dd021fd3b2a2463521b3525`. Reuse existing RUM-03/05/06/07/08/09 evidence only where source and dependencies remain qualified. This stage is internal qualification, not a production release.

## Open acceptance scope

- [ ] Verify authenticated session handling, authorization, room/seat/match isolation, outsider denial and concealed-card confidentiality across HTTP, browser and persisted state.
- [ ] Qualify replay, stale-command rejection, request identity/idempotency, concurrent turns/actions and transactional settlement/statistics; prohibit double settlement or invalid state transitions.
- [ ] Exercise malformed and oversized payloads, input validation, XSS/chat and moderation boundaries, error handling and fail-closed behavior.
- [ ] Verify PostgreSQL transactional integrity, concurrency, restricted grants, restart/interruption/recovery, idempotent persistence, resource bounds and lifecycle cleanup against isolated services.
- [ ] Run affected dependency/security scans and reconcile findings; retain source, dependency and scope identities.
- [ ] Execute the original **10,000-match endurance qualification**, with card conservation, legal state transitions, scoring/settlement, termination and resource-bound assertions; preserve deterministic reproduction evidence and investigate failures.
- [ ] Archive and independently verify exact-source qualification receipts; establish merge eligibility, integrate, verify merged identities and formally close RUM-10.

## Constraints

Only affected Rummy and genuinely dependent security/transaction suites may execute. Preserve valid prior evidence; do not run unrelated ResourceProtocol, Resource 8A8, authentication suites unrelated to the affected boundaries, Runtime Slice or other game suites. No production migrations, activation or rights disposition changes. RUM-01-F01 and artwork rights hold remain open; inherited documentation warnings remain separate. RUM-11 is local production gameplay activation; RUM-12 is authenticated multiplayer release, subject to release gates.
