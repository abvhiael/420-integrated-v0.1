# RR-R02 — Integrated executable runtime (implementation candidate)

Modes: development (existing non-live development adapters, protected routes fail closed), news-only (independent RSS, optional separately scoped source-admin key), integrated (all-or-nothing configured HTTPS provider bindings, restricted to the local network). Testnet, staging and production remain refused pending canonical network binding and later acceptance. No default external endpoint or secret is supplied.

Set REEFER_REVIEW_DEPLOYMENT_MODE=integrated, REEFER_REVIEW_RUNTIME_CONFIG to a private JSON file, REEFER_REVIEW_LISTEN_ADDR, REEFER_REVIEW_NEWS_DB, REEFER_REVIEW_NEWS_SOURCES, REEFER_REVIEW_FEED_CHECKPOINT to explicit distinct absolute state paths. For embedded polling set REEFER_REVIEW_FEED_MODE=poll and REEFER_REVIEW_EMBEDDED_POLLING=true; do not start another writer against the same news store. Single-instance topology only until RR-R04/R11 qualification. Do not set REEFER_REVIEW_NEWS_ADMIN_KEY in integrated mode; moderation uses the verified session capability.

JSON keys: chain_id (nonzero number), network (local only), publication_db, outbox_db, article_url (HTTPS), mail_sender, identity, rights, storage, search, notifications, mail. Each provider has url (HTTPS root origin), token_env (name of distinct service bearer secret, minimum 32 characters), paths (map of explicit origin-relative operation paths). No browser credentials or secret material in checked-in configuration. Configure paths only to reviewed, approved upstream adapters implementing the contract below; these are consumer-side adapter bindings, not claims of existing native provider routes.

| Provider | Expected service ID | Operations and input/output |
|---|---|---|
| Identity | 420/service/identity/v1 | GET health; POST verify with token and audience -> SessionClaims |
| Rights | 420/service/rights/v1 | GET health; POST assert RightsAssertionRequest -> RightsProvenance |
| Storage | 420/service/resource-protocol/v1 | GET health; POST put {owner,digest,body} -> ObjectRef; POST get {owner,object} -> {body} |
| Search | 420/service/search/v1 | GET health; POST upsert Result; POST delete {id}; GET list -> []Result |
| Notifications | 420/service/notifications/v1 | GET health; POST publish NotificationPublishRequest -> NotificationPublishReceipt |
| Mail | 420/service/mail/v1 | GET health; POST recipients {publication_id,revision} -> []string; POST send SendRequest -> Message |

Health JSON must include service_id, chain_id, network, ready and (Storage only) storage_security using the existing BlobSecurityProfile fields. Successful startup requires all six identity/health checks and qualified Storage profile. TLS verification, no redirects, finite timeouts and bounded JSON response decoding apply. This handshake is not independent provider attestation; later milestones must connect and qualify actual canonical services and Registry-backed resolution. Service credentials must be scoped server-side to ReeferReview. The Identity gateway must verify bearer credentials, not issue new claims merely because the caller is ReeferReview. The fixture transports in tests are local test doubles, not provider implementation or live evidence.

The executable constructs NewEcosystemIntegrationBundle, NewDurablePublishingService and NewIdentityBoundHTTP. Supervisor retries RSS polling, provider checks and outbox reconciliation; signals stop intake, cancel workers and drain HTTP with bounded shutdown. /livez reports process liveness, /readyz and /healthz distinguish critical unavailability (503) from optional degradation (200). Existing development readiness remains fail closed. No user secrets returned in health. Replay checks current publication metadata before queued effects; stronger concurrency/order and withdrawal guarantees remain RR-R10. News-only does not mount editorial or chain routes. Provider-side consent, storage authority, registry and full local end-to-end release acceptance remain explicitly RR-R03–R12, not qualified by startup probes.

Affected tests: go test -race ./cmd/reefer-review/... ./reefer-review/...; go vet ./cmd/reefer-review/... ./reefer-review/...; go build ./cmd/reefer-review; python3 scripts/verify-reefer-review-audit.py. Configuration tests executed locally with the Go 1.23.2 race detector: PASS (both TestRRR02ModeConfiguration and TestRRR02ExplicitProviderConfiguration). The standalone configuration and test source Git blobs are 4266e3c32f5ea4c1561ff80e93aa07dabe2c708b and 5638db2428eb3706f50f637dfe0c2f82fe937ada; full application qualification is outstanding. Runtime fixture verifies actual HTTP composition, authenticated durable draft/reopen, missing provider rejection, independent news-only routing, readiness and supervision. No claim of completed tests until exact-head results are observed. No paid resources or public testnet deployment required or authorized here.

The extracted supervisor and lifecycle tests also passed locally under Go 1.23.2 race detection, including actual loopback HTTP service shutdown, dependency health transitions and worker retry/cancellation. Source Git blobs: f29ce5c0db82101b328e155b563f07dd7749de55 and f231b78c058c7e869dd3918a8846cbfd11cc56ea. Together with the configuration tests, five targeted tests passed. These do not constitute the complete provider-backed composition qualification.

Qualification candidate also exercises public publication, Rights provenance, Storage readback after restart, and Search, Notifications and Mail transports against a local TLS fixture. No fixture receipt constitutes canonical live service evidence. The original audit verifier is retained unchanged; the executable independently enforces supported deployment modes. Qualification and main integration remain pending.

RR-R05 supersedes the Storage binding above: integrated mode requires `storage_key_env` and the canonical encrypted owner gateway protocol. See [RR-R05-STORAGE.md](RR-R05-STORAGE.md) for exact admission, backup and retention configuration. Existing news-only mode is unchanged.

RR-R06 supersedes the Rights binding: integrated mode requires the canonical revision-bound Rights gateway protocol and explicit revalidate path. See [RR-R06-RIGHTS.md](RR-R06-RIGHTS.md) for Registry, finalized evidence and live binding configuration.

RR-R07 supersedes the Search binding: `search_source_token_env` is a separate secret used only for the authenticated source snapshot. Search must advertise the canonical ReeferReview projection protocol. See [RR-R07-SEARCH.md](RR-R07-SEARCH.md) for the exact consumer and Indexer bindings.

RR-R08 supersedes Notifications transport: add `notification_source_token_env`, require canonical ReeferReview Notifications protocol, and bind the authenticated publication and session authority. See [RR-R08-NOTIFICATIONS.md](RR-R08-NOTIFICATIONS.md).

RR-R09 supersedes Mail transport: add `mail_source_token_env`, canonical Mail provider protocol, sender and scoped publication endpoints. See [RR-R09-MAIL.md](RR-R09-MAIL.md).

RR-R10 unifies the supervised outbox and atomic publication intents. Optional Search/Notifications/Mail outages degrade readiness without blocking canonical startup. See [RR-R10-INTEGRATIONS.md](RR-R10-INTEGRATIONS.md).

RR-R11 supersedes the in-memory news-store limitation: standalone and embedded polling share an atomic disk snapshot, coordinated checkpoint and registry locks. Publication runtime remains single-instance; news-only mode serves RSS independently of chain availability.

RR-R12 adds durable scoped publication cases and revision-bound publication. See [RR-R12-EDITORIAL.md](RR-R12-EDITORIAL.md).
