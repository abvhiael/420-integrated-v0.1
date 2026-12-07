# 420 Attention projection service

ATTENTION-AUDIT-7 implements the non-canonical service consumed by `attention/web`.

## Source and authority

420Indexer remains the owner of canonical block-history ingestion, log ordering, rollback and replay. This service does **not** maintain an independent chain history.

The service:

1. reads canonical/rebuildable log pages from 420Indexer for the configured Attention contracts;
2. decodes only the public Attention/Cannaseur events required by the application;
3. performs block-scoped canonical `eth_call` reads only where emitted events do not contain enough immutable public state to reconstruct a safe view (campaign economics and proof details);
4. deterministically rebuilds the complete in-memory Attention projection;
5. atomically swaps the rebuilt projection;
6. exposes the versioned `/v1/attention/*` API used by the browser;
7. prepares bounded calldata for explicit Wallet review without signing or holding keys.

A later canonical Indexer reorg causes its log history to change; the next service rebuild discards the prior projection and reconstructs from the replacement canonical branch. Duplicate event identities are idempotent. Conflicting identity reuse fails closed.

## Privacy

The public projection excludes raw behavioral telemetry, browsing history, private audience/targeting data, delivery endpoints, credentials, keys, bearer tokens and unrelated personal data. The privacy guard recursively rejects forbidden fields.

Evidence hashes and audience-policy commitments are hashes/commitments, not permission to expose the underlying private material.

## Runtime boundary

The committed `runtime-config.json` remains unresolved before production-equivalent testnet:

- chain ID is null;
- Indexer and RPC endpoints are null;
- Registry-resolved Attention component addresses are null.

Fixed Genesis addresses remain pinned:

- AttentionTreasury: `0x0000000000000000000000000000000000000421`
- CannaseurCampaignRegistry: `0x000000000000000000000000000000000000043b`

ATTENTION-AUDIT-8 owns live address/endpoint materialization and deployment qualification.

## Qualification

```sh
cd attention/service
npm install
npm run qualify
```

## Cannaseur verifier eligibility and retries

The sponsor verifies that a participant controls the designated payout account and deduplicates the participant against its private admission records before calling `setEligibility` on the proof registry. Use one opaque, high-entropy subject commitment per vetted subject per campaign. Keep the subject evidence and any cross-campaign identifier off-chain. Admission exposes the campaign and account on-chain, so only enroll participants who have agreed to that public association. The contract permanently binds a campaign subject to one account and that account to one subject, including after revocation. The sponsor must still vet subjects and reuse the same commitment for the same subject. The contract cannot establish that separately admitted subjects represent distinct people.

The campaign-bound verifier reads eligibility and `effectiveConsent` before capturing an observation. A campaign consent revision overrides global consent. Submit the original observation time, current observation-bound consent key, stable engagement ID, evidence commitment, and nullifier. Use the same engagement ID and evidence commitment for all attempts to record the same original engagement. Never derive the engagement ID from the submit attempt or nullifier. Keep raw activity, private audience attributes, and source records out of calldata, public APIs and logs. Only submit observations strictly after both enabling timestamps, within the campaign window and within 15 minutes of chain time. Observations in the same timestamp as an admission or effective consent change are rejected because the contract cannot independently order the off-chain observation within that second.

After an uncertain submission, check `engagementProof(campaignId, engagementId)` at a verified canonical checkpoint. A nonzero result refers to the funded proof. If no proof exists, retry the original observation unchanged only while the campaign is accepting proofs, eligibility and consent still match, and the observation remains within the age limit. Discard observations that expired during verifier downtime or predate a newer grant. A successful proof and its reward reservation are atomic. A failed transaction consumes neither the engagement nor the nullifier.
