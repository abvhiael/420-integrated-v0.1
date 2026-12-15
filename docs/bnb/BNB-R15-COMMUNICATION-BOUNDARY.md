# BNB-R15 communication authority boundary

BnB owns booking context and current participant eligibility, not Messenger endpoint keys, consent, blocks, encrypted envelope sequencing or delivery receipts. The participant-scoped messenger authorization endpoint returns context and peer subject only; it is not a capability grant. Canonical Wallet authorization and Messenger conversation acceptance are separately required. No delegated property manager receives peer context. Current controller and active account checks apply. Production legacy plaintext endpoints fail closed.

420Notifications owns consent and private delivery; the current native API is scoped to 420Bet and must not be impersonated by BnB. 420Mail owns verified recipient routing and delivery. Neither service may receive message plaintext, private addresses, financial details, credentials or identity documents. Indexer and analytics must not receive private communication context.

## Repository acceptance

R15.1 covers Identity and Wallet authority. R15.2 covers Messenger and device lifecycle. R15.3 covers service delivery. R15.4 covers privacy, moderation and recovery. R15.5 covers the client. R15.6 covers integration infrastructure. R15.7 covers release evidence. R15.8 covers responsive and security checks. R15.9 records integrated acceptance.

### R15.9 — Integrated acceptance register

This is a reconstruction from the requested work and earlier acceptance summary. The original numbered list could not be recovered. Pass refers only to the named local exercise. Partial rows retain the missing integration check. The official testnet gates are separate.

| ID | Scenario | Local outcome and evidence |
| --- | --- | --- |
| 01 | Guest sends to host | Pass. Chromium decrypted the message in an independent host context. |
| 02 | Host replies to guest | Pass. The reverse flow uses separate signed sessions and device keys. |
| 03 | Encrypted binary transfer | Pass up to 24 KiB. Chromium compared downloaded bytes after response loss and restoration. Chunked large-file transfer remains open. |
| 04 | Wallet provenance and signing | Partial. Local factory creation, ownership and SmartAccount execution passed. The canonical encrypted-vault Wallet signer and approval modules passed on 3e8d87f5. Packaged extension acceptance remains open. |
| 05 | Delegation and revocation | Pass. Canonical delegated SmartAccount browser execution, missing/wrong capability, expiry and revocation passed in run 49462081365. |
| 06 | Unauthorized access | Pass. Revoked session returned 401. An authenticated nonparticipant was denied both context and operations. |
| 07 | Cross-booking isolation | Pass. Two simultaneous bookings with separate hosts rejected cross-booking access in both directions. |
| 08 | Independent device synchronization | Partial. Two host devices each received one copy after retry. Full sent-history synchronization remains open. |
| 09 | Concurrent device revisions | Partial. A stale write reverted. Two simultaneous independent Wallet writers remain to be exercised. |
| 10 | Interrupted rotation | Pass. Chromium retried after response loss and reload and decrypted pre-rotation history. |
| 11 | Replacement history isolation | Pass. Re-enrollment after revocation excluded earlier messages. |
| 12 | Delivery acknowledgment | Pass in local EVM. Signed delivery preceded read acknowledgment. |
| 13 | Read acknowledgment | Pass in Chromium. Each participant saw the counterparty's read receipt. |
| 14 | Notifications | Partial. TLS directory resolution, provider outage, altered signature and retry passed separately. End-to-end journal dispatch remains open. |
| 15 | Mail | Partial. Both durable test inboxes contained one item after retry and signed acknowledgment. Directory and inbox tests ran separately. |
| 16 | Consent and preferences | Partial. SQL consent, revision mismatch and revocation passed. Live preference changes during a provider retry remain open. |
| 17 | Conversation lifecycle | Partial. Local request, acceptance and closure passed. Both-channel terminal receipts remain open. |
| 18 | Blocking and moderation | Partial. EVM blocking, reports, deletion and signed review passed separately. Combined moderation and retention remain open. |
| 19 | Duplicate and replay rejection | Pass. Conflicting ciphertext was rejected and retry did not duplicate received messages. |
| 20 | Browser interruption | Pass for document reload with retained IndexedDB. Cold browser restart remains open. |
| 21 | Backend restore | Partial. Restored Messenger journal passed integrity and attachment checks. Coordinated multi-service restore remains open. |
| 22 | PostgreSQL persistence | Pass for 32 BnB migrations, TLS service reader checks and account revocation. |
| 23 | Plaintext leakage | Partial. Default plaintext rejection and encrypted payload tests passed. Complete log and projection audit remains open. |
| 24 | Responsive authenticated Chromium | Pass for the Messenger component at 1280, 768 and 375 pixels. Actual BnB HTTP requests used separate signed sessions. Full-page acceptance remains open. |
| 25 | Cross-service security | Partial. Shared security, authority, TLS and recovery tests ran. A single integrated service run and final CI qualification remain open. |

## Runtime bindings

Run uvicorn messenger_service:app from services/420bnb with requirements-messenger.txt and TLS ingress. Run python messenger_delivery_worker.py against the same MESSENGER_DB on a private persistent local filesystem supporting SQLite locks. Use a dedicated read-only BNB_NOTICE_READONLY_DSN. Do not share database credentials with the browser. Keep access logs free of headers and bodies. Back up with SQLite online backup on encrypted storage. Restore in isolation, run integrity_check and reconcile finalized envelopes before serving. A successful restore drill is mandatory.

The BnB client needs a 32-byte /run/secrets/bnb-messenger-ingress. The service requires the independently approved communication binding and /run/secrets/messenger.json with manifest_sha256, chain_id, genesis_hash, checkpoint, rpc, service_version, contracts, code_sha256, transport_hash, factory, base64 ingress and Ed25519 signing_key. Use lowercase addresses and EIP-1898 RPC. Pin protocol, capabilities and all seven Messenger contracts. Only the independently governed account directory may supply account mappings. The private moderation route uses /run/secrets/messenger-moderators.json mapping moderator names to Ed25519 public keys.

Mount distinct bnb-mail-credential and bnb-notifications-credential files under /run/secrets on the worker. Receivers read 420Mail-bnb.json or 420Notifications-bnb.json there with the service-specific Config in internal/bnbnotice. Require verified expiring consent and destinations. The Notifications provider must persist the idempotency key and sign the exact submitted JSON bytes followed by LF and the terminal status. Never translate queue acceptance into delivery.

For local verification compile contracts/src/messenger/*.sol, contracts/src/apps/ProtocolRegistry.sol and contracts/src/system/CapabilityRegistry420.sol and contracts/src/accounts/SmartAccountFactory420.sol using solc 0.8.24 --evm-version cancun --optimize --bin -o /tmp/r15. Install eth-tester[py-evm] and Playwright in a disposable test environment with Chromium. Set BNB_DATABASE_URL to a disposable empty PostgreSQL database, run python services/420bnb/migrate.py and export R15_DISPOSABLE_DATABASE=yes. Run PYTHONPATH=services/420bnb python services/420bnb/tests/r15_evm.py /tmp/r15 --browser and go test ./internal/bnbnotice ./mail ./notifications/runtime. Retain original CI evidence separately.

Build Dockerfile.messenger from the repository root with an immutable PYTHON_IMAGE and BNB_BUILD_SHA. Mount a single persistent local volume at /var/lib/messenger for both roles, with UID 10001 and restrictive permissions. Run python messenger_backup.py with a new destination on encrypted backup storage and retain its SHA-256 separately. The worker uses the same image with the command python messenger_delivery_worker.py.

The signed Messenger entry and RPC configuration must agree on factory fields address, sha256, height and entry_point. Use the deployment height and runtime SHA-256 of SmartAccountFactory420. Messenger verifies the indexed AccountCreated event against factory getAddress using the original creation arguments, then checks current ownership, entry point and capability registry at finalized and latest state. The optional fifth Wallet proof element is the delegated 420BnB subject, covered by both signatures and device proofs. Resolve it alongside both participants through BNB_IDENTITY_READONLY_DSN. A delegate needs an action-specific capability and cannot perform owner-only operations. The browser encodes SmartAccount420.execute with zero value. The browser test mounts the real BnB ASGI application at the root of a local server. Its test page loads the Messenger component. No browser routes are intercepted. Messenger uses an in-process ASGI transport, local EVM, test identity mappings and signing bridge.

Binary attachments up to 24 KiB retain the original representation. The v2 client supports files up to 1 MiB using independently encrypted 24 KiB chunks, encrypted transfer metadata and whole-file SHA-256 verification. Bounded cursor pagination retrieves all chunks without increasing the 64 KiB ingress ceiling. The durable device queue retains unconfirmed chunks across reloads. New integrated acceptance remains pending.

The signed Messenger manifest entry must include device_proof_key, the base64 uncompressed P-256 public point corresponding to a separate 32-byte base64 device_secret scalar mounted only on Messenger. The client binds a domain-separated ECDH proof to each signed request. Rotation requires proof from both the previous and replacement private keys, including on retry. An account owner may revoke a lost device without access to that device.

The read-only background role requires access to booking requests, properties, account status and the current legal authority function and its dependencies. Recheck both participants before reconciliation and before each delivery. Deleted and expired message payloads cannot authorize new notices. Booking notice scope is retained locally and never sent to the provider.

Install services/420bnb/identity_directory.sql on the Identity database. Set DirectoryDSN in each receiving service to its own verified TLS PostgreSQL URL with sslmode=verify-full. Grant schema usage and SELECT only on that service's view. The owning service must enroll verified destinations with current account revision and expiry. No static route is accepted. The Mail view requires a matching 420Mail subject on the same account. Recipient consent and Messenger preferences are independent gates. Finalized conversation requests, acceptance and closure enqueue private notices with deterministic event keys. The worker rechecks active participant scope before dispatch. A queued provider response remains pending.

The browser drill uses a disposable database, a synthetic property, signed test sessions and the actual BnB authorization and operation handlers. It checks rotation, independent host devices, retry after response loss, replacement history isolation, session revocation, journal snapshot restoration and a 24 KiB attachment round trip. It does not qualify the external provider or a deployed Wallet extension.

Messenger clients submit setEndpointAtRevision for registration, rotation and revocation. A stale transaction reverts. Retry against the current package to preserve concurrent device changes. An interrupted rotation retains both key proofs through confirmation. For a pending envelope, committedId identifies which digest won a sequence. Only a distinct finalized ID allows moving the pending ciphertext to the next sequence. The client must authorize the new commitment. Legacy plaintext routes require BNB_ENV=test and fail closed in all other environments.
