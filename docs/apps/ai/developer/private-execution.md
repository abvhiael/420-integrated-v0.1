# Private execution

The browser enables encrypted delivery when runtime configuration includes
`privateExecution.providerPublicKey`, a lowercase hex P-256 uncompressed public
point. Pin the key through the same deployment configuration as the chain and
AIJobManager address. Keep the provider ECDH private key separate from its
execution receipt signing key. The browser holds request keys in the current
tab and clears them on Wallet invalidation. Reloading the tab loses retrieval
access for that request.

Mount `PrivateExecution420.handle(Request)` on the AI origin at
`POST /v1/private-execution`. Do not collect request or response bodies in
application, proxy, or access logs. This route is independent of the public
Indexer. Use one provider service instance with `FileBlobStore420` backed by
a private persistent volume. Apply the service retention policy to expired
files and keep the endpoint disabled until routing, key custody, and expiry
are configured.

The provider uses `createPrivateApproval420` with trusted chain RPC. It
verifies the Wallet transaction, confirmation depth, canonical block, and
AIJobManager event. The execution service also uses `createPrivateJobResolver420` for the canonical AI-to-ComputeMarket
binding, assignment, outcome, result commitment, and payout evidence at a
finalized block. The RPC must support block-hash-pinned `eth_call`. Pass the same
`PrivateExecution420` instance to `ProviderRuntime420` as `privateDelivery`.
The provider worker calls `process` for its canonical running assignment.
Private executors return `privateResult` bytes. The runtime seals those bytes
before signing and sending the result commitment. Verification and Vault
settlement still use their existing authorities.

Local qualification exercises the actual browser controller, receipt
validation, encrypted endpoint, and signed provider runtime. It uses a
controlled Wallet/RPC fixture and explicitly advances the canonical job
through verification and settlement. Deployment qualification must exercise
the actual RPC, ComputeMarket resolver, verifier, Vault receipts, and deployed
proxy configuration.
