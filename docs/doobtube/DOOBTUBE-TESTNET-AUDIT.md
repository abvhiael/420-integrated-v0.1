# DT-R01 canonical baseline

Pinned `main`: `aba59602b870803858769718884b5fa8c9713a80`. Historical qualified SHA: `c71bc027d284fc9bbb7a68f2ac0e068aecd10cd7`. PR [#553](https://github.com/abvhiael/420-integrated-v0.1/pull/553) merged at `8d8e89058b6badb08156e16562b39d5ae8e526b4`. GitHub compare reports qualified SHA ancestor of merge, eight subsequent commits changing only historical documentation; merge is ancestor of pinned baseline. Exact blob-level application differences are in the baseline inventory.

Historical run/job endpoints for 19 original final runs returned 404; the Level 3 artifact list also returned 404. Retained qualification documents are readable and pinned by blob. Do not claim raw artifact recovery or rerun old qualification for timestamps.

Current catalogue preserves canonical Media service and does not add DoobTube to Genesis app/consumer-service lists. AUTH-13 adds optional DoobTube account origin; it does not establish Wallet authority. Direct dependencies: Registry, Wallet, Smart Accounts, Media, Rights, Storage/Resource, Search, Notifications; optional Identity and 420ID presentation; Pay/Compute remain Media-transitive. Indexer source qualification is outstanding. No direct Solidity ownership.

Candidate orphan/redundancy review: ops/server.py is a deliberate loopback launcher, not a production gateway; integration/milestone.py is a retained qualification harness, not a deployed service; web/core/service.js unsubscribe and preferences retrieval are defined but not wired to complete UI journeys; web/core/state.js volatile retries are incomplete, not dead code. Do not remove any without call/entrypoint qualification.

Cloudflare: docs/compliance/qualification/COMP-R09-acceptance.json records failed Workers Builds: doobtube checks. Treat separately from unrelated application failures. Current Cloudflare project configuration, build log and live endpoint remain unverified.

CI: ResourceProtocol Audit and Resource 8A8 have broad scripts/workflow filters; explicit DoobTube-only exclusions are proposed in this candidate; no Resource runtime files changed. No PR opened pending trigger verification; no manual dispatch. Existing global branch protection is not modified. Historical Level 3 owner records remain preserved.

See baseline inventory, findings, acceptance and roadmap in this directory. AST generator must be run on a full exact checkout with Python 3.12, Node 22 and Acorn 8.15.0 (audit-only parser). Output is not claimed until generated and independently checked.

Automatic Level 2 now runs only its unique integration suite and verifier; paired baseline owns shared app checks. Manual Level 2 retains the full prior suite. This is a scheduling change, not a removal of tests.
