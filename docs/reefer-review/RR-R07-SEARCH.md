# RR-R07 — 420Search and Indexer integration

Implementation candidate. ReeferReview remains the application publication authority. The canonical Search executable exposes a scoped application-discovery consumer, not a new Genesis on-chain result domain, and never reads private Storage content. No new Solidity contract, direct chain RPC connection, or paid resource is required.

## Local binding

In integrated ReeferReview configuration add `search_source_token_env` (the name of a distinct, externally supplied bearer credential). The existing Search provider secret is separate. Set the Search URL to the approved HTTPS Search ingress and use these explicit paths: `/v1/internal/reefer-review/health`, `/upsert`, `/delete`, `/list` under the same prefix. The provider health protocol must be `reefer-search-canonical-v1`.

Configure the canonical Search executable with its normal `SEARCH_INDEXER_URL` and `SEARCH_CHAIN_ID`, and:

- `SEARCH_REEFER_SOURCE_ORIGIN`: approved HTTPS ReeferReview source origin, no trailing slash.
- `SEARCH_REEFER_ARTICLE_BASE`: exact HTTPS ReeferReview article base, no trailing slash.
- `SEARCH_REEFER_SOURCE_TOKEN`: matches the distinct source token configured on ReeferReview.
- `SEARCH_REEFER_PROVIDER_TOKEN`: matches the Search provider token configured on ReeferReview, never the source token.
- `SEARCH_REEFER_NETWORK`: local for this qualification; live network binding remains RR-R18–20.

All-or-none configuration. Health verifies Indexer readiness; source availability is verified per operation to avoid circular service startup. Private source route `GET /v1/internal/search-projections` accepts only its scoped credential. Public discovery `GET /v1/discovery/reefer-review?q=...` returns the existing Search result schema with an explicit non-authoritative application envelope, at most 20 ranked matches. All scoped responses use no-store. No public browser receives credentials. Ingress must apply normal rate/traffic controls and keep private provider/source routes restricted to service clients.

## Projection and convergence

Read-through projection: no independent durable Search publication database or stale cache. Each request reconstructs current public publication metadata (stable ID, bounded title/summary/author, article URL, qualified Rights block provenance; private body, storage refs, moderation reasons, wallet/session and private records excluded). The source snapshot carries revision, chain/network and genesis and is checked for concurrent state change. Rights revalidation is mandatory; invalidation omits the publication, provider outage fails closed. The current source snapshot is checked again after Indexer work. The consumer requires qualified Indexer health/readiness, current safe or finalized checkpoint, correct genesis and matching canonical block hash, and verifies checkpoint stability before returning results. Head-only, stale, unavailable or incompatible Indexer state fails closed; evidence beyond the safe indexed boundary or replaced block hash is omitted. Finality is never promoted beyond the Indexer policy.

Existing Search writer operations are now source-verified convergence acknowledgements, not authorization or arbitrary mutations: upsert must equal the current source result; obsolete upserts and deletions of still-public IDs are rejected. List reconstructs only ReeferReview-owned projections. A lost or interrupted writer acknowledgement cannot leak stale content: the next read reconstructs current state. Cold restart or a rebuild uses the same authoritative store; no historical body or private draft is read. Existing durable outbox retains retryable failures. Notification/Mail and ecosystem-wide outbox ordering remain RR-R08–10.

Operational bounds: the full source snapshot admits at most 512 current eligible publications and 8 MiB, failing closed rather than silently omitting eligible data. This is an explicit local candidate resource bound; production-scale pagination/corpus capacity must be reconciled before exceeding it. Search and source use bounded concurrency and timeouts.

## Qualification

Affected Go application and Search packages only, canonical Search executable, and actual canonical Indexer HTTP adapter with local controlled SQL row fixture. The latter is not a live blockchain or production Indexer deployment. RR-R06 actual EVM evidence remains valid; unchanged Registry/Rights contracts are not redeployed for this Search-only change. Check lifecycle discovery/revision, stale writer rejection, moderation, private visibility, tombstone, interruption/recovery, Indexer lag/staleness/hash replacement/genesis mismatch, Rights outage/invalidation, and cold rebuild. Official deployment and live interactions remain RR-R18–20. No closure is asserted until exact-source evidence passes and integration is verified.
