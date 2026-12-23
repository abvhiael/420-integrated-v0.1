# ShutterBud — SB-01 canonical architecture (revision 1)

## Scope and authority
Standalone photography-first social application in the 420Integrated post-Genesis extension ecosystem. Ordinary social activity requires no Wallet; anonymous access is limited to eligible public content, and account writes require a valid app-scoped 420ID session. Core scope: original photos, galleries/carousels, captions, hashtags, profiles, follows/requests, comments, reactions, saves, discovery, Stories and Reels, creator tools, moderation and privacy, with optional sponsored attention and creator monetization. Native Android/iOS and live video are later milestones. No duplicate BongGoggles general social network, no microblogging clone, marketplace, wagering, custody, automatic payout, Genesis changes or inferred registry grant.

The audited sources and exact Git blobs are recorded in [audit.json](audit.json). Audit baseline: `be9f7e808159d8c3706e8ddc8b11f17e3d5509a5`. Reuse approved patterns and versioned APIs, never another application's credentials, database, session, consent, IDs, contracts, verifier grant or private records.

## Identifiers and deployment topology
- Display name ShutterBud; repository/application slug and proposed 420ID scope `shutterbud`; native package proposal `org.integrated420.shutterbud`; canonical intended HTTPS origin `https://shutterbud.420integrated.org`. These are local architecture identifiers, not confirmed DNS, service registration or deployment.
- Registry ID, chain ID, contract addresses, deployment credentials and service origins remain unresolved. Candidate discovery preimage `420/service/shutterbud/v1` and candidate reward domain `420/APP/SHUTTERBUD/V1` are distinct, not actual IDs. Derive EVM keccak256 only in the registration/economic qualification scope; no reservation, registration, chain write or Genesis edit now.
- Cloudflare Pages serves the static frontend from `shutterbud/web/`; a dedicated same-origin edge Worker forwards only approved `/api/v1/*` and future exact auth routes to a dedicated Render backend. Origin, HTTPS, request size, method/path and independent edge authentication enforced at backend, browser-supplied edge credentials removed; no wildcard CORS or cookie domains. Exact Render hostname/Worker binding and secrets operator-provisioned later. Pages build-watch paths must be ShutterBud-only; no production deployment hook in SB-01.
- `services/shutterbud/` owns backend; `cmd/shutterbud/` future process entry; `shutterbud/worker/` owns asynchronous jobs; `shutterbud/web/` owns UI; `shutterbud/cloudflare/` owns edge configuration; `shutterbud/mobile/` reserved for native; `shutterbud/integrations/` holds explicit versioned clients; `shutterbud/qualification/` tests and evidence. Contract-specific sources reserved for `contracts/src/shutterbud/` after SB-09, not created in SB-01.

## Components and data
Frontend renders server state and drafts, never fabricates authorization, economic balances, claims, receipt finality, media ownership or moderation outcomes. No keys, secrets or external bearer credentials in browser storage. Backend validates app-scoped session, object ownership, consent, visibility, blocks, quotas and idempotency server-side. API v1 uses JSON, bounded pagination/cursors, stable errors and explicit versioned schemas; breaking changes require /api/v2. Reject unknown methods, unqualified capabilities and client-supplied principal/financial authority. Session cookie Secure, HttpOnly, host-only, SameSite with CSRF protection; no wallet requirement for ordinary social activity. Auth exact origin/client scope and revocation verified before enabling. Private records default deny.

Worker processes outbox, authorized media lifecycle, expiry, notifications and projection jobs only with least privilege, bounded retries, deduplication, leases and dead-letter/reconciliation. Never signs for users, invents a payout, or directly mutates external service databases. Separate PostgreSQL ownership (proposed Neon database shutterbud; migrator, runtime and worker roles), no shared app DB or credentials. App-owned tables: scoped profiles, relationships, posts/revisions, galleries, visibility, comments, reactions, saves, media references, moderation/consent records, outbox/idempotency and bounded non-authoritative projections. Verified TLS, SCRAM, migration ownership, restricted grants, backup/restore and deletion/retention qualification precede live operation. Media binaries belong to qualified media/storage, private delivery requires current authorization; strip location/EXIF by default and no private/expired assets in public indexes. Stories expiry revokes delivery and removes discovery; retention/deletion policy must be qualified. No raw media, DM content, private profile fields, precise location, secrets or raw attention telemetry on chain.

## Canonical integration boundaries
| Authority | Owns |
| --- | --- |
| 420ID | authentication, consent, identity lifecycle |
| 420Wallet | user-authorized binding, transaction review/signing and claims |
| 420Pay | invoices, payments, refunds and canonical receipts |
| 420Media | media sessions, processing and authorized delivery |
| 420Storage | durable object storage and lifecycle |
| 420Messenger | private messaging and encryption |
| 420Notifications | delivery and preferences |
| 420Search | authorized discovery projections |
| 420Analytics | privacy-preserving aggregate projections |
| 420Reputation | canonical reputation |
| 420Trust | trust decisions and restrictions |
| 420Arbitration | dispute outcomes |
| 420Registry | registered service identity and version |
| 420Indexer | canonical event projections |
| 420Explorer | chain receipt inspection |
| 420AppStore | approved discovery |
| Rewards | contribution publication, campaign reservation and claims |
| Cannaseur | sponsor campaigns, consent, verification and attention claims |

ShutterBud owns only its own social objects and moderation workflow; it consumes verified service results rather than cloning external authority. All calls use versioned, authenticated, scoped adapters, exact approved origins, deadlines, bounded payloads and replay protection; private API responses no-store. Cross-app shares use explicitly authorized public references, no private data replication. Disabled integrations are unavailable, not simulated success. No external origins configured at SB-01.

## Economic architecture
Three independent lanes: (1) optional original creator contribution rewards via canonical ContributionRegistry, RewardCampaignRegistry, RewardDistributor and RewardPool; (2) opt-in sponsor-funded Cannaseur attention via canonical campaign, Consent/Proof/Reward Registries, AttentionRouter and AttentionTreasury; (3) voluntary commercial checkout/refunds via 420Pay. All native 420 amounts use integer kief (18 decimals); rates, caps, budgets, campaign types and fees remain unset until SB-09 policy/governance. No new token, app custody, revenue split override or monetary promise.

One qualifying original root (photo/gallery/video/other approved exclusive type) maps to one type/campaign; verify rights, canonical author, current public eligibility and immutable revision evidence; cross-app duplicate work admission, replay protection and bounded subject/account/campaign caps mandatory. Edits, reposts, likes, follows, passive views, bot traffic, private/draft/deleted/rights-disputed content do not create automatic rewards. No client-provided score or popularity multiplier. Sponsored creative is excluded from creator rewards. Separate app and campaign consent, eligibility and age/jurisdiction checks, approved creative and explicit foreground engagement; exclude self/farm/collusive activity and cross-placement duplicate evidence. Withdrawn consent blocks new accrual; canonical already-earned claims remain intact. No advertising requirement for ordinary use. Private messages, health data, precise location and sensitive personal data are excluded from attention eligibility/proofs.

Funding must be canonical, independently verified and segregated; creator pools require approved prefunding and no invented refund; sponsor treasury reserves obligations and refunds only where canonical rules permit. Wallet authorizes user/sponsor binding, funding, claims and payments; app may prepare explicit reviewed intents but never sign, redirect beneficiary, custody or declare settlement based on client or mock. State distinguishes eligible, submitted, reserved, claimable, pending, finalized, reverted; reconcile finality/reorgs using chain readback. Registration is not economic authorization; scope grants separately and revoke on rotation. SB-09 through SB-12 define/implement/qualify specific contracts and adapters; SB-21 actual testnet and SB-22 production approval gate activation.

## SB-01 enforcement and qualification
`shutterbud/manifest.json` freezes disabled defaults; `shutterbud/web/core/policy.mjs` is the executable admission boundary for this phase. All capabilities false, all external origins null, no chain IDs/addresses/financial settings; malformed, unknown or changed settings reject at startup. No deployed app, backend, identity session, provider call or contract is claimed. Later milestones must explicitly revise policy and qualification, not enable via env toggles. CI is exact branch and source path scoped, no PR auto-trigger, no shared source changes, no deployment, secrets or network service fixtures. Evidence-only paths excluded. The existing ResourceProtocol and 8A8 PR workflow wildcard covers all workflow files; do not open SB-01 PR until a safe authorized path exists; use dedicated push qualification instead. No weakening unrelated security gates.
