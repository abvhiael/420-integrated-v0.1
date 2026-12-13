# BNB-R1: release capability authorization

The legacy environment flags and deployment booleans remain false. They are not
authorization inputs. An optional deployment field
`"activation":{"schema":"420.bnb.activation.v1"}` selects signed authorization.
The default template uses null.

Provision five files in the existing read-only runtime binding directory:
activation.json (manifest), activation.sig (raw 64-byte Ed25519 signature),
activation-trust.pub (raw 32-byte trusted public key), activation-network.json
(independently approved testnet kind, integer chain_id, lowercase 64-digit
genesis_hash), and activation-revoked.json (array of revoked authorization IDs).
The operator must independently provision and protect the trust key, network and
revocation state; the manifest cannot nominate its own key. Use atomic file
replacement and consistent mounts across API replicas. Never distribute a
signing private key to BnB. The migration mount remains separate.

The manifest includes schema, release_sha, images, network, capabilities,
authorization_id, approval_reference, issued_at, expires_at, test_assets.
Sign sorted-key compact ASCII JSON with no NaN; timestamps are integer Unix
seconds, maximum lifetime 24 hours. Discovery precedes reservation requests,
which precede confirmation and then payments. Unknown, missing or invalid
authorization denies new restricted operations. Revocation and expiry are
rechecked on restricted requests; existing cancellation, refund reconciliation
and signed finality evidence remain available. Disabled confirmation routes late
finality into recovery rather than confirming a stay.

The checkout endpoint accepts an authenticated reservation ID and returns a
canonical Pay hosted invoice link only for an existing independently attested
invoice, held inventory and allowed chain/asset. It never mints invoices, sends
funds or accepts browser-provided finality. Canonical merchant invoice issuance,
Wallet execution and live network acceptance require separate integration
qualification; no official network authorization is asserted here.

The production worker remains a local validation sink, not an external delivery
authority. Run the existing 420BnB Runtime Slice workflow, including the
dedicated activation tests, and retain exact-head evidence before promotion.
