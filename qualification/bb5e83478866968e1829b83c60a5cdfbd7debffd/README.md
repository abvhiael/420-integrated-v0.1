# BNB-R17 retained qualification evidence

Implementation PR: https://github.com/abvhiael/420-integrated-v0.1/pull/1729
Implementation HEAD: bb5e83478866968e1829b83c60a5cdfbd7debffd
Inherited implementation: 45b0a174b09a6aba4ab56b0cc9bb203cf4306e93

## Verified provenance

- Run 50533763229, job 155925910556: 75 focused tests passed at 45b0a174. The overall run failed because rehearsal collection could not import release_r17. Its original artifact and failing receipts are retained without relabeling the run successful.
- Run 50533762531, job 155925904600: full Runtime Slice succeeded at 45b0a174; logs show 19 classifier tests, 8 migration/deployment tests, and 1199 runtime tests passed with one skipped.
- Run 50536484653, job 155934444370: one actual isolated Compose rehearsal passed at bb5e834. The run's workflow HEAD is 184bc228f810aae4f73e2bfc3cc5414592db6024; its checkout and exact-source check use bb5e834. Original receipts must distinguish workflow HEAD from implementation checkout.
- Comparison 45b0a174...bb5e834 changes only services/420bnb/tests/test_bnb_r17_rehearsal.py, adding the service directory to sys.path before imports (4 additions, 1 deletion). Runtime and focused receipts are inherited, not rewritten as execution at the later SHA.
- The 76-test claim is 75 focused tests at the inherited source plus one rehearsal at current HEAD. It is not a single exact-head 76-test run or a complete official release certificate.

## Integrity

Four original artifact ZIPs are retained byte-for-byte. Each ZIP SHA-256 matches the GitHub artifact digest. ZIP CRCs and all nine entries in the two embedded SHA256SUMS manifests were independently verified. integrity-verification.json records the results. SHA256SUMS covers every top-level retained file except itself. Original decoded job logs and original workflow-run API receipts are retained.

Archive readback must be checked against these hashes before claiming retained-evidence integrity. A commit-addressed archive is content-addressed; administrative immutability additionally requires branch protections. qualification-evidence reported protected=false at inspection.

## Explicit remaining release gates

The successful rehearsal is isolated CI only. Its rehearsal.json explicitly records official_testnet_accepted=false and cross_release_rollback_accepted=false. API/web image digests refer to localhost:5000, fixture origins use .invalid, issuer keys are fixture keys, and network/checkpoint hashes are synthetic. These are not approved operational release inputs.

Official release assembly and deployment require independent approval references, official network/protocol and issuer-keyset bindings, approved registry publication and image digests, HTTPS origins, issuer/audience inventories, approved key fingerprints and secret-manager references, and an identified operational target and PostgreSQL database. No such operator inputs are supplied by this archive.

Operational database reconciliation, live HTTPS/readiness/replica acceptance, operational recovery, rollback between two independently approved immutable releases, operational evidence and authorized closeout remain open. Current-head qualification and target-branch interactions must be reconciled under docs/qualification-policy.md before merge. No branch protection or review requirement is waived.
