# PB-R03 — Upstream owner implementation

Status: exact-source actual owner TLS composition, retained wallet/catalogue regression and executable build PASS; repository milestone complete upon verified integration. Live gates are separate.

This corrective step adds actual private owner-side handlers, not another
consumer fixture. The existing PB-R03 Python consumer contract is unchanged.
The owner service is deliberately separate from the public application edge.

## Wallet / 420ID

The pinned 420ID application catalogue now admits PuffBuddies at its existing
canonical origin with account-only, no-signing authority. This is repository
registration, not deployed central SSO credentials. Wallet grant issuance is
separate from account SSO and optional wallet linking. PBWalletOwner reuses the
canonical account package's EIP-191 low-s EOA verifier and finalized EIP-1271
RPC verifier. A one-use, 120-second, app/origin/chain/wallet/purpose-bound
challenge authorizes only a short 15-minute PuffBuddies grant. The token is
opaque; only its digest is indexed. The wallet-derived private subject is an
HMAC scoped to PuffBuddies and the configured chain. The consumer receives no
wallet address. Contract signatures are rechecked on introspection, and
revocation/restart invalidates grants. No spending, public membership, age,
consent or relationship authority is created. PB-R06 owns the browser login,
private profile mapping and local lifecycle/session enforcement.

## Identity

Implement the owner-side signed minimum-disclosure verifier, release
420identity-pb-v1, scheme ed25519-minimum-disclosure-v1. The issuer is an
independently approved identity/attestation authority configured with its
public key and the current policy version; it, not PuffBuddies, evaluates
the adult floor and applicable jurisdictional policy using its authorized
evidence. The verifier does not hold the issuer private key or accept raw
identity evidence. Signed assertions bind issuer, opaque profile, exact policy,
PuffBuddies audience, adult-eligibility predicate, decision, monotonic revision,
issue/expiry and revocation. The issuer signs the exact bytes returned by
account.PBEligibilitySigningBytes: domain-separated UTF-8 prefix and Go
JSON serialization of PBEligibilityAssertion in declaration order. Signature
is unpadded base64url Ed25519. Admission verifies the configured key, scope,
expiry and revision. A revoked assertion is retained as a durable tombstone;
old revisions cannot restore a revoked decision, including after restart.
A current challenge is answered with a verified minimal result, not the raw
assertion/signature. No record, expired record or unavailable issuer evidence
never implies eligibility. Policy/issuer change requires an explicitly
reconciled state transition; unauthorized keys fail closed.

The mechanism is a concrete repository implementation of the previously
scheme-neutral PB-2.4 authority contract, not a claim to perform document
verification or to have accredited/approved a real-world external issuer.
A deployment operator must independently approve/provision the actual issuer
public key and evidence process; no production issuer or private key is invented.

## Notifications

PBSubscriptionOwner resides in the canonical Notifications subscriptions
package and uses its actual Store and Subscription validation. An independent
approved recipient-consent registration authority signs the exact
subscriptions.PBConsentSigningBytes (domain-separated prefix and Go JSON of
PBConsentGrant, unpadded base64url Ed25519 signature). This establishes the
opaque recipient, immutable subscription ownership, consent, channel and
opaque destination selection, expiry, revision and withdrawal. Source is
strictly PuffBuddies; only its relationship/message topics/events are admitted;
promotion is denied. No cross-tenant delivery principal is enabled and no
existing delivery API security is weakened. The read-only consumer cannot
enroll recipients or mutate consent. Revocation persists and cannot be
undone by replay. Delivery remains PB-R11 and requires current domain consent.

## Executable private service

cmd/puffbuddies-owners composes these three real owners on a private literal
loopback/private-network IP with TLS. All operations use POST, no query, no
cookies, no browser origins. Separate independently configured read/control
credentials are required per service (six distinct secrets). HTTP envelopes
are scoped to the configured chain ID, Registry release, app, service,
operation, time and correlation nonce. Existing consumer uses these fixed
paths, each with its independently configured secret:

- /private/420Wallet: session-introspection.
- /private/420Identity: minimum-disclosure-eligibility.
- /private/420Notifications: recipient-subscription.

Owner-only control paths (different secrets, never sent to the app consumer):
/control/420Wallet/begin, /control/420Wallet/complete, /control/420Wallet/revoke,
/control/420Identity/admit, /control/420Notifications/admit. The Go request
and signed-assertion/grant types are authoritative. The trusted control-plane
enrollment process must independently authenticate the subject/recipient and
obtain explicit consent; no client can self-assert its own eligibility or
recipient ownership. Keep control endpoints inaccessible from public ingress.

Required operator environment: PB_OWNER_CHAIN_ID, PB_OWNER_BIND,
PB_OWNER_TLS_CERT, PB_OWNER_TLS_KEY, PB_OWNER_WALLET_SUBJECT_KEY (32-byte
base64url secret), PB_OWNER_IDENTITY_ISSUER, PB_OWNER_IDENTITY_POLICY,
PB_OWNER_IDENTITY_PUBLIC_KEY, PB_OWNER_IDENTITY_STATE_DIR,
PB_OWNER_NOTIFICATIONS_ISSUER, PB_OWNER_NOTIFICATIONS_PUBLIC_KEY,
PB_OWNER_NOTIFICATIONS_STATE_DIR; per WALLET, IDENTITY, NOTIFICATIONS:
PB_OWNER_<SERVICE>_REVISION, PB_OWNER_<SERVICE>_READ_KEY,
PB_OWNER_<SERVICE>_CONTROL_KEY. Public keys are distinct 32-byte base64url.
Optional PB_OWNER_WALLET_RPC is the trusted HTTPS finalized EVM RPC; contract
wallets fail closed without it. Operator-supplied TLS certificate must be
trusted by the PB Python client. State directories are independently owned
0700 persistent directories; 0600 atomic files and exclusive process locks
preserve signed decisions/tombstones, single instance only. No state or
credentials may be committed to the repository. Distributed replication and
operational recovery are later infrastructure gates; never restore stale
positive authority from an unverified backup.

The consumer's private_bindings and private_credentials options use these
three private origins and paths; configure verifier_version
420identity-pb-v1 and proof_scheme ed25519-minimum-disclosure-v1. Registry
network and release pins still must agree with independently approved
canonical deployment evidence. No testnet network ID is assigned here.

## Qualification boundary

The focused Go qualification exercises actual owner handlers over TLS with
real EOA signatures, Ed25519 issuer signatures, real Notifications Store,
signed withdrawal, restart recovery and actual Python consumer composition.
Only the unavailable canonical network is represented by the retained
RPC fixture. The executable service command is compiled. The source
catalogue and canonical wallet cryptographic regressions are also checked.
No actual real-world issuer credentials, production ingress, paid compute,
deployed canonical chain or live provider results are asserted.

## Qualification receipt

Corrected source 30a4e33c0e1dec0bf1b284b0ac858272c12266b4, workflow run 53088774589, job 164395207060: seven Go tests passed, including actual Python composition over TLS against the three real owner implementations, genuine EOA and Ed25519 signatures, recipient ownership, durable revocation/restart, strict requests, retained EOA/EIP-1271 tests and pinned account-only catalogue. The owner service command built successfully. Only the unassigned canonical chain RPC and qualification issuer keys represent local test configuration, not live authority. The original consumer results (33 distinct tests, 34 executions) remain applicable; no Python runtime source changed.

Two failed corrective attempts are retained: job 164393457016 (malformed handler source transformation; no tests executed) and job 164394008671 (Go regexp repetition limit at package initialization; no tests executed). Both defects corrected before passing qualification. The final source changes only handler.go relative to the preceding candidate. The temporary branch-only trigger is retired in the evidence/integration commit; no global workflows modified.

- [Passing actual owner qualification](qualification/PB-R03-UPSTREAM-JOB-164395207060.log)
- [First corrective diagnostic](qualification/PB-R03-UPSTREAM-JOB-164393457016.log)
- [Second corrective diagnostic](qualification/PB-R03-UPSTREAM-JOB-164394008671.log)
- [Upstream qualification receipt](qualification/PB-R03-UPSTREAM-RECEIPT.json)

Repository PB-R03 exit is satisfied by actual executable consumer and owner implementations, verified local composition where available and explicit unavailable live gates. No live deployment is claimed. At deployment, independently approve actual issuer and recipient-consent registration keys, establish private enrollment/ingress and canonical network/Registry pins; PB-R06, PB-R11, PB-R17 and PB-R19 own their respective user journey, delivery, hosting and integrated live qualification. Current shared Pay artifact correspondence remains an explicit D09 dependency. No production identities, credentials, chain IDs or expenditure invented.
