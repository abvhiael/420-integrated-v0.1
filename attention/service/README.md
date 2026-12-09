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

## Cannaseur static creative publication

1. Prepare an 8-bit RGB or RGBA PNG with no ancillary chunks, up to 1024 × 1024 and 512 KiB. Package it with `node wallet/web/scripts/package-cannaseur-creative.mjs <source.png> <publish-root>`.
2. Use the emitted `metadataHash` as the immutable campaign creative commitment. It is SHA-256 over the exact PNG bytes. Publish the generated digest-named file under the Wallet site's `cannaseur-media/` path as `image/png`. Use reviewed static assets, never redirects, sponsor-controlled origins, user-specific resources, cookies, tracking parameters or executable content. Configure the delivery host without per-view access logging for this route, and do not feed asset access into analytics.
3. Keep `cannaseurCreative.enabled` false until release qualification. Authorized Wallet release configuration must pin the approved network chain ID, genesis hash, Cannaseur Campaign Registry runtime Keccak hash, and verified Consent Registry address and runtime Keccak hash. Then expose the Wallet Apps creative viewer only on that release. It uses the active injected Wallet account, a user-entered campaign ID, and read-only canonical RPC. Verify the ingress MIME and CSP headers and the host's privacy configuration before enabling it.

No application-side view telemetry, tracking callback, or media-derived projection is emitted. Creative display requires both effective on-chain consent and an explicit viewing request. Account or network transitions hide media immediately. The viewer revalidates consent every two seconds while open and removes the image if consent or canonical verification fails.

## Campaign funding and lifecycle

`declaredBudget` is the immutable native 420 funding target and total reward-spend ceiling. A new campaign must be fully funded to activate. Deposits that would exceed the target revert in full. Paid and reserved rewards both count toward the ceiling. The independent per-account cap and segregated escrow still apply, and sponsors can reclaim unspent funds after closure or cancellation once reservations clear.

Sponsors alone fund, activate, or resume a campaign. Sponsors can close it starting at its end timestamp. Governance retains its existing authority to pause, cancel, or close early through the registry's allowed transitions. An activated campaign is scheduled before the start time. It accepts proofs only when both the chain submission time and the observation time are inside the start-inclusive, end-exclusive window. At the end timestamp it stops accepting even earlier observations. Closing or cancelling preserves funded reservations until settlement.

The browser shows the effective lifecycle at the verified RPC checkpoint timestamp supplied by the projection service. Campaign labels distinguish scheduled, accepting proofs, paused, ended, and settling. The source campaign state remains available to API consumers.

## Sponsor transaction reconciliation

The browser tracks one unresolved campaign creation or funding submission per chain and Wallet account. It records the intended call and nonce before Wallet submission and stores the transaction hash when available. The browser's origin lock prevents concurrent submissions from another tab. Disconnects, timeouts, uncertain broadcasts, and reorgs keep the record pending. Rechecking reads the chain and Indexer without sending another transaction. If Wallet replaced or cancelled a transaction, provide its replacement hash to verify the same nonce on the original chain. A confirmed revert or zero-value self-send cancellation releases the pending record.

A confirmed Campaign Registry creation event supplies the canonical campaign ID. A confirmed Treasury funding event must match the submitted campaign and amount. Until Indexer reaches a canonical checkpoint at or after the receipt, the browser reports confirmation and waits for Indexer accounting. It checks the projected sponsor, balances and closure against Treasury at the same checkpoint before opening the campaign. A receipt that has been orphaned remains unresolved.
