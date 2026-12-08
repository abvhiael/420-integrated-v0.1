# 420Notifications

420Notifications is the opt-in alert and event-delivery service for 420 Integrated. It is a contract-free, non-canonical Genesis user application: it derives alerts from canonical or registered sources, preserves provenance/finality context, and never becomes authority for the event it describes or for Wallet execution.

## Architecture

The implementation is under `notifications/`:

- `architecture/` — Genesis authority/privacy boundary and NOTIFY invariants.
- `subscriptions/` — private opt-in subscription policy, mute/unmute and consent controls.
- `ingest/` — replayable 420Indexer event ingestion, chain binding and consumer checkpoints.
- `delivery/` — deterministic enqueue/dedup, retry/backoff, rate limits and dead-letter state.
- `providers/` — provider-neutral in-app/web/push delivery adapters.
- `security/` — provenance, origin/deep-link validation and Wallet-authority rejection.
- `feed/` and `api/` — private notification history/feed and service operations.
- `hardening/` — private-source exclusions, hostile metadata rejection and abuse controls.
- `runtime/` — configuration, dependency qualification, health/readiness and HTTP service.
- `web/` — embedded dependency-free Genesis notification centre.
- `cmd/notifications420/` — service entrypoint.
- `closeout/` — cross-phase Genesis qualification model.

The service requires no Notifications-specific smart contract or frozen contract address. The canonical service identifier is `420/service/notifications/v1`; service discovery does not grant protocol authority.

## Supported runtime

The supported source is the Go `indexer/cmd/indexer420` finalized Registry snapshot endpoint. Enable it with `INDEXER_EXPECTED_GENESIS_HASH` and `INDEXER_REGISTRY_RUNTIME_HASH` and use an independently qualified execution RPC. The initial in-app allowlist contains the finalized `APPLICATION` registration publication for `420/service/notifications/v1`. Notifications checks its canonical successful receipt and registration profile before recording it.

- `NOTIFICATIONS_CHAIN_ID` is the positive decimal chain ID.
- `NOTIFICATIONS_INDEXER_URL` names the Go Indexer origin.
- `NOTIFICATIONS_RPC_URL` names the independent execution RPC.
- `NOTIFICATIONS_RELEASE_BINDING` names a JSON file with `chainId`, `genesisHash`, `registryAddress`, `registryRuntimeHash`, `finalityMode` set to `rpc-finalized`, `finalizedBlock` and `finalizedHash`. The approved checkpoint is the first replay boundary.
- `NOTIFICATIONS_INBOX_STORE` is an absolute JSON state path in a private directory on a persistent Linux volume. Run one writer. The initial release retains the latest 128 alerts per owner. The OS lock is released when the process exits.
- `NOTIFICATIONS_OWNER_CREDENTIALS` names a private JSON object mapping each opaque owner ID to the SHA-256 hex digest of a random, separately provisioned bearer token. Give each owner a different token through a secure channel. The browser keeps it in memory for the page session. Rotating a token retains the same owner ID and inbox.
- `NOTIFICATIONS_LISTEN_ADDR`, `NOTIFICATIONS_REQUEST_TIMEOUT` and `NOTIFICATIONS_POLL_INTERVAL` default to `:8421`, `5s` and `5s`.
- Optional `NOTIFICATIONS_WALLET_LAUNCH_POLICY` and `NOTIFICATIONS_WALLET_RECEIVER_URL` use the same approved release pins and HTTPS Wallet review page as AppStore. Wallet resolves the active service and destination independently; an alert grants no execution permission.
- Private 420Bet delivery is disabled unless the complete credential and provider configuration in [the delivery API guide](runtime/DELIVERY-API.md) is supplied.

Expose the browser and APIs through a trusted HTTPS edge. The private 420Bet receipt API additionally belongs behind private service ingress. Loopback HTTP to Indexer and RPC is supported for local qualification. `/healthz` reports process liveness. `/readyz` reports qualified ingest and recovers after a successful poll. Owner-authenticated retained inbox data remains readable during an outage, with handoffs suppressed. Preferences default to off. Saving an off preference opts out; saving it on starts delivery of subsequent finalized publications.

## Build and qualify

Install the pinned toolchain from `.github/workflows/notifications-audit.yml` and the locked AppStore Playwright Chromium package. Run:

```sh
bash scripts/qualify-notifications.sh "$(git rev-parse HEAD)" /path/to/new-evidence-directory
```

The local-stack test uses the production Go Indexer and Notifications executables with Anvil and an explicit Engine-edge fixture for non-Registry native accounting and consensus attribution. It qualifies the actual Registry receipt, restart, pre-finality reorg, outage, owner sessions and Wallet resolver. The private 420Bet worker uses TLS provider fixtures for its local qualification. The workflow publishes a checksum-verified archive on the exact checkout.

## Authority and privacy

Notifications are presentation only. The service cannot sign transactions, transfer assets, approve spending, grant capabilities, mutate protocol state or bypass 420Wallet confirmation. Actionable notifications may only hand off to Wallet or the originating application, where normal authorization still applies.

Subscriptions, watchlists, notification history, replay checkpoints and provider endpoints are non-canonical and private by default. Private Messenger/Commons payloads, encrypted Resource payloads, private Identity fields and raw Attention telemetry are excluded from notification indexing.

## Replay, reorg and failure behavior

Notifications consumes the qualified, non-authoritative Go Indexer projection. The first verified poll creates a baseline at the approved checkpoint. Inbox deliveries, opt-in state, and checkpoint advancement use the same atomic write. Only finalized publications are delivered, so a pre-finality reorg cannot produce an inbox item. A conflicting durable finalized block stops ingest. Newer registered versions mark prior inbox items as superseded and remove their Wallet handoff.

A notification provider or the entire Notifications service may fail without blocking the underlying protocol operation. Users and operators must fall back to canonical Wallet, Explorer, RPC or originating-app state.

## Deployment order

A production-equivalent testnet sequence is:

1. freeze the target chain/genesis identity;
2. deploy and qualify the public 420Indexer;
3. deploy `notifications420` with the matching chain ID and Indexer URL;
4. configure private owner access and a durable inbox, then provision providers for approved optional channels;
5. exercise subscriptions, replay, deduplication, retry, rate limiting and provider failure isolation;
6. exercise reorg/retraction/supersession and restart recovery;
7. verify frontend/backend public URLs, TLS/security headers and service discovery;
8. retain exact-release deployment, configuration and live evidence.

The repository readiness record is `DEPLOYMENT_ABSENT`. See the canonical testnet roadmap for publication and live evidence.

## Release states

Repository implementation can be code/build/test/documentation complete without being live-testnet, Genesis-operational or production ready. Live readiness requires real public endpoints, qualified 420Indexer binding, real provider operation, production-equivalent replay/reorg/restart/failure evidence and exact-release retained evidence.

Canonical roadmap: `docs/420NOTIFICATIONS-ROADMAP.md`.

Infrastructure authority model: `docs/architecture/infrastructure/observability-status-operator-services.md`.

Audit record: `docs/420NOTIFICATIONS-AUDIT.md`.
