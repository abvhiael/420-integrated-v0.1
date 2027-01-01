# RR-R17 — Deployment, rollback and recovery runbook

**Checkpoint A closed.** [Formal integration receipt](RR-R17-CLOSURE.md). Pinned pre-testnet release: `b3591f87703674e25aae94eb075b856d0663ff00`. Use the [release register](RR-R17-RELEASE.json), [live handoff](RR-R17-LIVE-HANDOFF.md), [RR-R13 hosting](RR-R13-HOSTING.md), [RR-R04 persistence](RR-R04-PERSISTENCE.md) and [RR-R15 security](RR-R15-SECURITY.md). The formal integration receipt identifies the immutable release revision. Do not deploy a moving branch instead of a reviewed SHA.

## Release and deployment preflight

1. Record exact application SHA/tree, release receipt, Go toolchain/module versions, configuration digests and previous known-good deployment identifiers. Run the RR-R17 verifier against the pinned qualified candidate or reconciled release commit (not the subsequent administrative closure commit), with approved read-only repository API access; preserve the archived PASS and verified merge receipt; qualification-relevant changes require affected tests, not historical PASS reuse.
2. Build from a pinned clean checkout: `mkdir -p bin && go build -trimpath -buildvcs=true -o bin/reefer-review-api ./cmd/reefer-review && go build -trimpath -o bin/reefer-backup ./cmd/reefer-backup`. Record build metadata and checksums. Use RR-R16 local integration workflow if executable change requires it.
3. Preserve current news-preview routing. The approved free Render preview is not a durable integrated host. Do not provision/upgrade a service or attach billed disk without owner approval. The integrated runtime currently admits local network only; RR-R18 must reconcile actual official network identity/configuration before attempting official deployment. Do not change the network label simply to pass validation.
4. Review canonical service bindings, approved HTTPS origins and separately scoped credentials, using private runtime config and RR-R03–10 documents. Confirm one integrated instance and dedicated owner-only persistent mount (0700), five distinct state files and locks, embedded RSS and outbox supervision. Record config digests without secrets.
5. Set REEFER_REVIEW_HOSTING_PROFILE=render-integrated, REEFER_REVIEW_STATE_ROOT, REEFER_REVIEW_RUNTIME_CONFIG and REEFER_REVIEW_EDGE_TOKEN through approved operator mechanisms. Use `sh deployments/reefer-review/render-start.sh`. Preserve Wallet gateway/provider credential boundaries. News-preview uses the existing service without editorial/admin routes.
6. Verify exact Worker configuration, approved origins/hostname, TLS and same-origin mutation policy. Dry-run exact package, deploy only when authorized. Never put provider or edge secrets in browser assets.

## Live smoke and acceptance (RR-R18–20; not executed at Checkpoint A)

Check /livez, /readyz and /healthz; 200 degraded does not establish full acceptance. Record actual deployment identities, approved provider versions and canonical chain evidence. Preserve RSS availability. Execute approved live journey register including publishing, visibility, Rights, Storage, Search, delivery, browser, recovery and independent review. Stop release on missing authority, private disclosure, corruption, incorrect deployment identity or failed required dependency.

## Recovery and rollback

Quiesce editorial/RSS writers, outbox supervision and other state consumers; prevent concurrent writers. Record deployment, schema, state root, backup identifier and provider recovery points. With separate externally managed 256-bit backup key, create authenticated encrypted metadata archive: `bin/reefer-backup backup-publications OUTPUT STATE_FILE`. Full consistent backup: `bin/reefer-backup backup OUTPUT publications=PATH outbox=PATH news=PATH sources=PATH checkpoint=PATH` with real regular files and no writers. Never print keys. Preserve old keys for retained objects; remote Storage and Rights require separate provider recovery.

Restore into new owner-only directory using `bin/reefer-backup restore-publications ARCHIVE NEW_DIRECTORY` (metadata file publications) or `bin/reefer-backup restore ARCHIVE NEW_DIRECTORY` for labelled backup. Confirm schema, integrity, ownership, expected metadata/revisions/moderation/idempotency and configured paths. Never overwrite live state, delete active locks or run a v1 writer on v2 state. Recover remote content and rights consistently. Activate only after independent validation; start one runtime, verify health, authorized reads, privacy, outbox convergence and restart, then restore traffic. Record measured RPO/RTO and operator approval.

For release failure restore prior known-good Worker version/route (news-preview if integrated unavailable) and exact compatible backend revision using recorded deployment IDs. Rollback across incompatible schema requires validated pre-migration backup. Retain independent backup copies, operational alert review, escalation contacts by role, incident/recovery/rollback evidence without sensitive content.

No live deployment, transaction, distributed abuse control, hosted alert delivery, credential rotation or mounted-disk recovery is claimed here. Additional compute/subscriptions require owner authorization.
