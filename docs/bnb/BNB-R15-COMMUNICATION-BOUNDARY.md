# BNB-R15 communication authority boundary

BnB owns booking context and current participant eligibility, not Messenger endpoint keys, consent, blocks, encrypted envelope sequencing or delivery receipts. The participant-scoped messenger authorization endpoint returns context and peer subject only; it is not a capability grant. Canonical Wallet authorization and Messenger conversation acceptance are separately required. No delegated property manager receives peer context. Current controller and active account checks apply. Production legacy plaintext endpoints fail closed.

420Notifications owns consent and private delivery; the current native API is scoped to 420Bet and must not be impersonated by BnB. 420Mail owns verified recipient routing and delivery. Neither service may receive message plaintext, private addresses, financial details, credentials or identity documents. Indexer and analytics must not receive private communication context.

## R15 release acceptance register

All rows remain open for integrated release acceptance.

| Scope | Implemented path and checks | Release evidence still required |
| --- | --- | --- |
| R15.1 | BnB session fence, private HMAC ingress, signed Wallet request, Messenger authorization, protocol resolution, bytecode pins, registry graph, consent, commitments and read receipts in messenger_chain.py and messenger_service.py | Official deployment, independent account mappings, Wallet principal and capability lifecycle, live finality |
| R15.2 | Endpoint key package commits account, revision and device key histories. IndexedDB retains non-exportable keys, pending rotation and outgoing ciphertext. Local EVM covers rotation and lost device revocation. | Concurrent package changes, historical access on replacement hardware and synchronized independent devices |
| R15.3 | messenger_delivery_worker.py reads reservation events, recovers leases and polls signed terminal outcomes. internal/bnbnotice, mail/bnb.go and notifications/runtime/bnb.go implement private routes. | Provider receipts, outage, opt-out and restart across deployed services. Mail delivery denotes a 420Mail mailbox, not external SMTP. |
| R15.4 | Block registry, metadata-only signed case review, recipient deletion, journal integrity, expiry and reconciliation | Data-flow review across projections, production retention enforcement, durable volume restore and finality disruption |
| R15.5 | web/bnb/index.html requests Wallet signatures and transactions through an injected EIP-1193 provider. Each peer endpoint receives independently encrypted ciphertext. | Production Wallet compatibility, authenticated guest and host UI, accessibility and interrupted multi-device use |
| R15.6 | tests/r15_evm.py uses actual local registry bytecode with an in-process EVM. Its browser mode uses isolated Chromium contexts with a test signing bridge and intercepted BnB requests. | Five-service acceptance, security gates and authenticated Chromium against actual services |
| R15.7 | Release remains deferred | Exact-source checks, verified evidence branch, protected merge, testnet monitoring, rollback and closure |

## Runtime bindings

Run uvicorn messenger_service:app from services/420bnb with requirements-messenger.txt and TLS ingress. Run python messenger_delivery_worker.py against the same MESSENGER_DB on a private persistent local filesystem supporting SQLite locks. Use a dedicated read-only BNB_NOTICE_READONLY_DSN. Do not share database credentials with the browser. Keep access logs free of headers and bodies. Back up with SQLite online backup on encrypted storage. Restore in isolation, run integrity_check and reconcile finalized envelopes before serving. A successful restore drill is mandatory.

The BnB client needs a 32-byte /run/secrets/bnb-messenger-ingress. The service requires the independently approved communication binding and /run/secrets/messenger.json with manifest_sha256, chain_id, genesis_hash, checkpoint, rpc, service_version, contracts, code_sha256, transport_hash, factory, base64 ingress and Ed25519 signing_key. Use lowercase addresses and EIP-1898 RPC. Pin protocol, capabilities and all seven Messenger contracts. Only the independently governed account directory may supply account mappings. The private moderation route uses /run/secrets/messenger-moderators.json mapping moderator names to Ed25519 public keys.

Mount distinct bnb-mail-credential and bnb-notifications-credential files under /run/secrets on the worker. Receivers read 420Mail-bnb.json or 420Notifications-bnb.json there with the service-specific Config in internal/bnbnotice. Require verified expiring consent and destinations. The Notifications provider must persist the idempotency key and sign the exact submitted JSON bytes followed by LF and the terminal status. Never translate queue acceptance into delivery.

For local verification compile contracts/src/messenger/*.sol, contracts/src/apps/ProtocolRegistry.sol and contracts/src/system/CapabilityRegistry420.sol and contracts/src/accounts/SmartAccountFactory420.sol using solc 0.8.24 --evm-version cancun --optimize --bin -o /tmp/r15. Install eth-tester[py-evm] and Playwright in a disposable test environment with Chromium. Run PYTHONPATH=services/420bnb python services/420bnb/tests/r15_evm.py /tmp/r15 --browser and go test ./internal/bnbnotice ./mail ./notifications/runtime. Retain original CI evidence separately.

Build Dockerfile.messenger from the repository root with an immutable PYTHON_IMAGE and BNB_BUILD_SHA. Mount a single persistent local volume at /var/lib/messenger for both roles, with UID 10001 and restrictive permissions. Run python messenger_backup.py with a new destination on encrypted backup storage and retain its SHA-256 separately. The worker uses the same image with the command python messenger_delivery_worker.py.

The signed Messenger entry and RPC configuration must agree on factory fields address, sha256, height and entry_point. Use the deployment height and runtime SHA-256 of SmartAccountFactory420. Messenger verifies the indexed AccountCreated event against factory getAddress using the original creation arguments, then checks current ownership, entry point and capability registry at finalized and latest state. The optional fifth Wallet proof element is the delegated 420BnB subject, covered by both signatures and device proofs. Resolve it alongside both participants through BNB_IDENTITY_READONLY_DSN. A delegate needs an action-specific capability and cannot perform owner-only operations. The browser encodes SmartAccount420.execute with zero value. The local EVM test uses a signing bridge and intercepted application requests.

Binary attachments up to 24 KiB use one authenticated envelope with a 36 KiB ciphertext ceiling. Larger payloads require a separate chunk transport. The existing 64 KiB ingress ceiling remains in force.

The signed Messenger manifest entry must include device_proof_key, the base64 uncompressed P-256 public point corresponding to a separate 32-byte base64 device_secret scalar mounted only on Messenger. The client binds a domain-separated ECDH proof to each signed request. Rotation requires proof from both the previous and replacement private keys, including on retry. An account owner may revoke a lost device without access to that device.
