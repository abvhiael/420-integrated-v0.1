# RANDOM-AUDIT-5.3 operational commissioning (release blocked)

The reference Python BN254 implementation is not constant-time and must never receive production scalars. The custody interface is a contract for an external implementation, not a custody implementation.

## Required commissioning evidence

1. Provision separate operator environments, TLS identities and Ed25519/X25519 roster keys. Bind operator identity, chain, verifier address and runtime hash to the approved manifest. Never commit private keys.
2. Select a constant-time BN254 implementation capable of the exact existing DLEQ transcript, hash-to-curve, Feldman contribution verification and threshold reconstruction. Independently review its implementation, build provenance, side-channel behavior and nonce generation. A generic ECDSA HSM is not sufficient.
3. Implement the custody interface inside the reviewed boundary. Persist encrypted contributions and opaque handles, bind them to member, transcript and epoch, and use an external non-rollbackable counter or equivalent witnessed state. An ordinary SQLite database or encrypted disk alone does not prevent snapshot rollback.
4. Provision independent reviewer public keys through release governance, independently verify reviewer identities and conflicts of interest, and retain signed review documents and their digests. The approval verifier requires two distinct trusted keys; test keys are not trust roots.
5. Establish on-chain enforcement of approved verifier runtime identities and independent approval, including revocation, expiry and rejection of mock/fixture deployments. The existing registry governance evidence field alone is insufficient.
6. Execute isolated real-network tests covering TLS identity substitution, outages, retries, duplicate messages, equivocation, restart, encrypted share recovery, rollback, key retirement, unauthorized proof requests, and interoperability with the EVM verifier. Retain exact-head logs and artifact digests.
7. Keep releaseAuthorized false until all acceptance conditions are independently verified. No production activation or formal audit closure based solely on reference tests.

## Current setup

network420.py synchronizes public signed committee journals; it does not transport private envelopes or implement complete DKG orchestration. custody420.py specifies the external boundary. approval420.py verifies scoped detached signatures but is not wired into the release gate or registry. The existing unconditional operational denial remains in effect. No operational identity, production key, reviewed backend or independent approval is asserted.
