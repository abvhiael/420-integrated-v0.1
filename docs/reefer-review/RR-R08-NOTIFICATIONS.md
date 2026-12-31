# RR-R08 — Canonical 420Notifications integration

Implementation candidate. Uses the existing canonical Notifications executable and subscription consent model. The channel is explicitly opt-in in-app delivery, not email, SMS, push, advertising, or confirmation of device viewing. ReeferReview remains publication authority; canonical Rights provenance is revalidated through its RR-R06 provider.

## Binding

Integrated ReeferReview configuration: add `notification_source_token_env`, a distinct credential name independent of all existing provider and Search source credentials. Set Notifications provider URL to its approved HTTPS ingress and paths to `/v1/internal/reefer-review/notifications/health` and `/v1/internal/reefer-review/notifications/publish`. Required provider health protocol `reefer-notifications-canonical-v1`.

Canonical Notifications executable requires normal Indexer startup configuration and these all-or-none variables:

- NOTIFICATIONS_REEFER_ROOT: absolute existing owner-only (0700) directory; exclusive writer lock.
- NOTIFICATIONS_REEFER_NETWORK: local for the qualification.
- NOTIFICATIONS_REEFER_SOURCE_ORIGIN: approved HTTPS ReeferReview origin without trailing slash.
- NOTIFICATIONS_REEFER_ARTICLE_BASE: exact HTTPS canonical article base.
- NOTIFICATIONS_REEFER_SOURCE_TOKEN: same distinct source secret configured in ReeferReview.
- NOTIFICATIONS_REEFER_PROVIDER_TOKEN: same separate service credential configured for the Notifications provider.

TLS certificates must be verified; no redirects. The source uses existing canonical RR-R03 session verification, checks exact chain/network/audience/active identity, and returns only opaque owner and session bindings. Source publication approval checks current public status, exact original publication revision, canonical event digest, matching finalized Rights evidence and current validity. Source errors are retryable, not consent or delivery success.

## Contract

The existing publication event is narrowed to public identifier, revision, canonical article URL, Rights claim and block, chain/network/genesis, original publication time and deterministic event/idempotency keys. Title is intentionally empty; body, storage refs, author, wallet, session, moderation reasons, recipient and private/unlisted content never enter the publication event. Only the initial public publication is eligible; subsequent edits invalidate the old revision rather than produce a new publication alert.

The authenticated user endpoints are GET/PUT `/v1/reefer-review/notifications/preferences` and GET `/v1/reefer-review/notifications/feed`, using the user's verified ReeferReview Wallet/Identity bearer session, never the service token. Preference PUT JSON has Enabled, Muted, ExpectedRevision; default off; revision compare-and-set. Consent is scoped to the in-app ReeferReview publication topic, no promotional or external-channel consent. Consent must precede publication and still be active/unmuted when delivery is recorded. Mute/disable/re-enable changes consent revision, preventing historical delivery from being resurrected. The feed revalidates the current publication and Rights, then checks session and preference revision again. It exposes only a generic notification, article link, stable receipt identity, revision, availability time and explicit available_in_app status. No authoritative claims or delivery-to-device claims.

Publication acceptance and the pending notification intent are persisted atomically in the existing durable publication store. A successful, bound acknowledgement clears that intent; otherwise existing outbox reconciliation plus the atomic-intent recovery path can retry. Obsolete or Rights-invalidated intents are suppressed. The Notifications single-writer store persists preferences, event identity, audience consent revision and receipt in one atomic fsync/rename. Replay returns the exact recorded receipt; a mismatched event cannot create a delivery. Receipt binds exact event digest, event ID and idempotency key; accepted receipt identifies durable in-app availability, suppressed receipt has no delivery ID/time. No independent external email/push service is activated.

Local operational limits: 4096 stored event records, 4096 consent principals and 8 MiB store, failing closed at capacity. Feed returns up to 20 currently eligible notices, newest first. Owner-only state and single-writer topology; no distributed delivery or live testnet claim. Retention/capacity policy and multi-instance operational qualification must be addressed before exceeding these limits. Cross-service outbox ordering beyond the notification intent remains RR-R10. Official live binding remains RR-R18–20.

Qualification uses the real canonical Notifications executable, actual ReeferReview runtime and authenticated TLS source transport, with the existing local RR-R02/03/06 provider fixtures and local Indexer readiness fixture. No unrelated contract deployment or paid compute is required. Exact-source local result and integration evidence must pass before closure.
