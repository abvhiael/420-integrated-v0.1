# RR-R09 — Formal closure receipt

**Status: CLOSED — repository/local qualification.** No official testnet, Genesis, external SMTP or production deployment acceptance claimed.

## Integration

- [PR #1951](https://github.com/abvhiael/420-integrated-v0.1/pull/1951), merged 2026-12-31 15:18:28 UTC after clean merge eligibility.
- Qualified exact source `f49f5658d5bc35523704451e58487d8476484deb`, tree `503c547d499ce72c3a2119ecbf5fff24b04d26b8`. Eighteen changed files; all implementation and qualification corrections committed.
- Reconciled candidate `c375af93788029ef106d98f2ba8bb768b964a223` preserves one unrelated supporting-character artwork change from main. No overlapping application changes.
- Merge commit `4411c3c26cac5f6d42940c7d75095c235292238b`, parents `5d0fd4c6c30f8dcc7a502d26ad31161299ff996b` and reconciled candidate. Both trees independently verified identical: `730f15619f297702ff80fba09eed78b40c36faeb`.

## Qualification

- [Initial run 52987883611](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52987883611), job 164062819625: production builds passed, 94 passing ReeferReview package test/subtest entries. Runtime test compilation failed on an unused test import.
- [Workflow syntax run 52988155588](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52988155588): invalid command quoting, zero jobs executed. Corrected temporary workflow; no qualification compute consumed by this attempt.
- [Runtime run 52988288466](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52988288466), job 164064165508: 17 passing runtime test/subtest entries, including Search and Notifications regressions. New Mail lifecycle reached moderation and correctly rejected a fixture lacking moderator capability. Corrected only the test fixture to supply explicit authorized moderator claims. Production source unchanged; no relaxation of authorization.
- [Final run 52988539301](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52988539301), job 164065002777: SUCCESS; one actual local Mail lifecycle test and eleven scoped canonical Mail regressions passed, external SMTP and paid external newsletter flags verified false, affected vet passed. Test-only source correction verified. Total 123 passing test/subtest entries across the three executed qualification runs; unaffected passing evidence reused, RR-R06 EVM evidence not repeated.
- Actual canonical Mail HTTP handler, Send implementation, durable metadata store and private inbox/body readback qualified against ReeferReview's actual integrated runtime and authenticated TLS source. Controlled local Identity/Messenger/encrypted owner-bound blob and existing Rights provider fixtures; no live network claim. Verified default opt-out, opt-in, no retrospective fan-out, mute/revocation, isolation, restricted-content exclusion, exact receipt, idempotent replay, lost and forged receipts, durable restart, atomic pending intent even after loss of separate outbox entry, Rights invalidation and publication withdrawal, source and storage outages, and no external dispatch.

## Evidence

- Original artifacts 18339650976, 18339556770, 18339164287; SHA-256 respectively `c7e34bea89f9eb809f5c74ec7287aefebc29cceef50e6a23919eae130f888e9d`, `b0fe3d15842b1dc46be214cb984f597424156b6b6fda4a5ba72c88965ea2c4bf`, `513c6856ede3368eb9e0cb537134721d88cba22dd37f50c8b96fa8d708ccec77`. Syntax-only attempt metadata retained.
- [Permanent archive](https://github.com/abvhiael/420-integrated-v0.1/tree/da8596ff3949e224f03aeeff6d507a229bf35c7f/qualification/f49f5658d5bc35523704451e58487d8476484deb/rr-r09), commit `da8596ff3949e224f03aeeff6d507a229bf35c7f`.
- [Archive-only run 52988852579](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52988852579), job 164066029260: SUCCESS. Original ZIP digests, 33 outer manifest entries and 12 inner file checksums passed. Fresh Git fetch and git archive readback independently passed all manifests; connector readback confirmed provenance and manifest.
- Temporary isolated workflow retired in `58c42d23fa95bbf5eb820cf6582d874c07f66874`. No unrelated CI observed on candidate, PR, merge or retirement. No passing tests repeated for test-only corrections; archive did not restart application qualification.

## Scope and limits

See [RR-R09-MAIL.md](RR-R09-MAIL.md) for deployment composition, fixed sender, separate service/source credentials, consent and source verification. The actual canonical Mail HTTP handler is locally composed with the durable Mail service; official hosting/live runtime binding remains RR-R18–20. No external notification sink or SMTP transport used, no paid newsletter or added paid infrastructure. Delivered private generic messages are not recalled from mailboxes; article links refer to current authoritative state. Local single-writer sidecar capacity is 4096 principals/events and 8 MiB, with existing Mail abuse limits; production retention and capacity must be addressed before exceeding those bounds.

**Next active package: RR-R10 — Integration outbox and ecosystem sharing.** Supervised durable reconciliation, current-state ordering, stale and duplicate prevention, public projection and withdrawal, actual consuming-app compatibility and dependency outage/recovery without altering publication authority.
