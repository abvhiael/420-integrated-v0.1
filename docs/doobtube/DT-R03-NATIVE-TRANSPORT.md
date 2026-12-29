# DT-R03 Native dependencies and transport

Repository implementation: external signed Registry release observations, pinned trusted endpoints, and native HTTP clients. The consumer envelope is explicitly not a blockchain publication proof or a replacement Registry; issuer provisioning and actual Registry publication must be established by the owning release authority.

## Operator configuration

The loopback launcher accepts `nativeDiscovery` in its nonproduction JSON configuration. Omit it to remain fail-closed. Fields: manifest (path to JSON envelope), publicKey (PEM public key path), publicKeySha256 (lowercase SHA256 of exact PEM bytes), pins (mapping dependency name to {origin,address}; exact HTTPS origin and independently trusted literal public IP), revisionFloors (optional mapping of known minimum publication revisions), allowLoopback (false by default; only explicit loopback HTTP/HTTPS for isolated testing). Do not store private keys or bearer tokens in runtime config. OpenSSL is required.

The envelope is JSON {payload,signature}, both standard base64. External issuer signs exact decoded payload bytes prefixed with ASCII `420/DOOBTUBE/REGISTRY-DISCOVERY/V1` followed by NUL, using RSA/SHA-256 (OpenSSL dgst verify). Payload fields are schema=doobtube-registry-discovery-v1, chain_id, network, issued_at, expires_at (integer UTC seconds, maximum 300-second validity), services (name, exact service_id, uint32 revision, active, deprecated, api_version, endpoint). The issuer must observe the canonical Registry; this app does not publish or mint identities. Key fingerprint, exact origin and IP are independent operator trust inputs. Reject duplicate keys, signatures, wrong chain/network, inactive/deprecated services, version/endpoint substitutions, stale observations and in-process revision/issue rollback. Revision floors allow deployment-pinned minimum revisions across restarts.

## Owner contracts and readiness

- Media: actual media/api v1 envelope, compatibility/capabilities, assets, search, upload prepare, livestream create/actions, notification subscribe/delete, signing intents, moderation report/appeal. Writes require a caller-provided bearer verified by the owner, with idempotency on POST. No ambient service bearer; no write retry. Public relay serves only read routes and filters non-public/non-READY assets, verifies Media state for search results, never proxies arbitrary paths. Session gateway remains explicitly unavailable until DT-R04.
- Search: search/httpapi v1 capabilities/readiness/search using native result/snapshot shape, signed endpoint admission. It is not a Rights authority; Media search remains the video UI route.
- Wallet/Smart Accounts/Identity: signed discovery only, not a substitute for wallet execution, session verification or profile API. Identity unavailability does not block public media. DT-R04 owns user-auth/session transport.
- Rights, Storage and Notifications: owner-native Media routes and canonical Media evidence are the adopted consumer path. No invented standalone HTTP routes; no claim of direct live owner health. Rights/Storage/notifications workflow-specific authorization, resource readiness and durable state remain owner-backed requirements.
- Pay and Compute: strictly Media-transitive; direct calls denied.
- Backend readiness is no longer default-true. Actual signed discovery and Media compatibility/capabilities determine public-read readiness, independent Search failure yields degraded status, mutations remain false until authenticated gateway and their owning dependencies are qualified. Nonproduction config cannot use booleans to claim dependency availability. Feed in native mode reads canonical Media public pages, preserving the owner's opaque cursor.

Transport: TLS verified hostname/SNI, explicit IP pin, no redirects, DNS/proxy or URL credentials, bounded request/response, total attempt budget, bounded retry only for transient GET, semaphore, circuit-breaker cooldown/half-open, stable redacted error codes. No network or production deployment is claimed. Tests use isolated owner handler and loopback fixtures, not a substitute for deployed canonical services.

### Native schema reconciliation
Media /v1/search accepts only cursor and limit. The consumer filters text locally per owner projection page, exposes the exact continuation and verifies each returned asset against current PUBLIC/READY state. An empty page with a continuation is not an assertion of zero global matches. Native ecosystem Search is separate and validates the checkpoint chain, block hash and finality ordering. Media subscription deletion requires user_ref, a scoped bearer and Idempotency-Key; the returned deletion identity is checked.

### Shared Media authority correction
Secure Media replay receipts are now namespaced by verified stable actor, wallet, chain, network and client key; cross-actor replay cannot bypass the actor check, while refreshed sessions of the same principal retain idempotency. The internal unsecured compatibility constructor retains its prior behavior. Durable distributed replay storage and atomic concurrent effect claims remain owning-service deployment obligations, not proven by in-memory receipts. Pinned TLS uses the configured IP with the original hostname/SNI, and the handshake shares the operation deadline.

### Integrated regression fixture location

The original cross-language test source has been preserved byte-for-byte as `scripts/doobtube/native_media_transport_test.go.txt`. For an explicitly scoped future run, copy it to `media/api/doobtube_native_transport_test.go` in the temporary qualification checkout. This prevents an unrelated mixed-package Go discovery error; original qualified-source receipts remain unchanged.
