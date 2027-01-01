# SmokeSignals testnet work
SS-19: provision approved Neon PostgreSQL, verified TLS and release identity; deploy backend/frontend; resolve canonical registry and service origins; authenticate real users; qualify actual service, reward and payment interactions, recovery and reorgs. SS-20: post-Genesis production release, funded campaigns, legal/privacy/ad approval, operator credentials, distribution and final live verification. Only genuinely external dependencies defer; all available implementation belongs to SS-01–18. No runtime endpoint or contract is assumed.


Owner-authorized transfer (2026-12-23): SS-19 and SS-20 are tracked exclusively in this operational roadmap. SS-01–18 are closed. Cloudflare is the selected frontend host for `smokesignals.420integrated.org`; verify website publication, same-origin API/auth routing, TLS and canonical service configuration before claiming operational application acceptance. The frozen release is not changed by this transfer.

## SS-19 — Testnet deployment and operational qualification

Actual deployed testnet DB/backend/frontend, registry/contract/service identity, authenticated flows, funded testnet rewards, Pay, reorg and evidence.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. Status: **OPEN — operational qualification only.**

## SS-20 — Post-Genesis production launch

Post-Genesis approved production deployment, registration, legal/privacy/advertising gates, funded activation, native releases, monitoring/rollback and evidence.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. Status: **OPEN — operational qualification only.**


<a id="ss-19--deferred-ss-07-operational-media-acceptance"></a>

## SS-19 — Deferred SS-07 operational media acceptance

Owner-authorized transfer, 2026-12-22. SS-07 pre-testnet repository acceptance is closed upon merge. All three gates below remain OPEN, mandatory before enabling canonical SmokeSignals media in a deployed environment. No production or financial authority is conferred by repository qualification.

| Gate | Required testnet acceptance evidence |
| --- | --- |
| SS-19-MEDIA-01 — Operational Media session issuer | Independently approved running Wallet/Identity Media session issuer, exact trusted issuer origin and confidential verifier configuration, approved chain/network/registry, deploy canonical resolver and runtime wiring with least privilege. Verify actual 420ID subject, Wallet control, Media scope, expiry, revocation, replay and fail-closed behavior. |
| SS-19-MEDIA-02 — Canonical Wallet/Storage provisioning | Authorized Wallet and Storage provider transactions on approved network for agreement, reservation, commitment, manifest/placement, and required Rights bindings; retain transaction receipts, finality/reorg checks and independent canonical readback. With the live issuer and provider, qualify the complete positive authenticated prepare/ingest/confirm/read/withdraw/retire journey, restart recovery, idempotency, access revocation, no premature physical deletion and capacity reclamation. No local minting or bypass of canonical authority. |
| SS-19-MEDIA-03 — Operational scanner and sandbox approval | Independent operator approval and evidence of deployed scanner identity, current signature database, hostile-input quarantine and fail-closed scanning, isolated processing with no-new-privileges, dropped capabilities, seccomp/equivalent, bounded CPU/memory/PIDs, private temporary storage, egress restrictions and bounded concurrency; repeat affected operational media checks with the approved host. |

All three gates must be satisfied before live canonical activation. Preserve existing local qualification; execute only operational acceptance and genuinely affected regressions. Keep restricted-acceptance mode until the operational gates are approved. Source `fcc6ac5029673abf76e9c151e6110a79f59bb638`; [permanent local acceptance evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/da3bdb5591780f5398caf2c124f9c28423e63bee/qualification/fcc6ac5029673abf76e9c151e6110a79f59bb638/canonical-http-evidence). This transfer does not defer unfinished repository implementation generally, waive approval, or authorize spending. Canonical scope qualified locally is explicitly selected public video placements; no private/follower canonical media capability is claimed.


## SS-19 — Mandatory SS-10 operational creator reward acceptance

SS-10 pre-testnet repository closure is owner-authorized on 2026-12-22. The following real-network dependencies remain OPEN and mandatory before enabling creator rewards; they do not waive any requirement or authorize spending.

| Gate | Required operational evidence |
| --- | --- |
| SS-19-REWARD-01 — Approved canonical deployment and historical reconciliation | Independently approve immutable release, network, actual economic parameters, canonical registry migration, publisher/reviewer grants, and real common fingerprint configuration. Reconcile all participating-app historical rewarded works, stable source IDs and component fingerprints, import and independently verify the inventory before sealing and binding. Verify legacy accrued claims survive migration. |
| SS-19-REWARD-02 — Actual identity, Wallet and funded campaign | Provision approved TLS PostgreSQL/RPC connections and source/reviewer credentials, verify real 420ID beneficiary and current Wallet ownership, opt-in/revocation and provenance review, sponsor-authorized full funding, approval, activation, accrual, claim and canonical finality/readback. Verify real cross-app duplicate prevention and recovery/reorg behavior. No assumed funding or registry binding. |
| SS-19-REWARD-03 — Operational delivery and recovery | Configure approved 420Notifications owner and external provider credentials; verify actual consent-controlled delivery and signed receipts, durable idempotency, restart/recovery and private finalized history with real beneficiaries. |

Preserve local qualification; only execute operational acceptance and genuinely affected regressions. Final local evidence: [SS-10 runbook](SS-10-CREATOR-REWARDS.md). No live reward activation until approved.

## SS-19/SS-20 — Mandatory SS-11 operational sponsored-attention acceptance

SS-11 repository qualification is closed upon authorized merge on 2026-12-22. The existing operational prerequisites remain open; no live spending or advertising is authorized.

| Gate | Required evidence |
| --- | --- |
| SS-19-ATTENTION-01 — Approved network and service bindings | Independently approved immutable deployment, actual chain and registry identities, canonical verifier/operator credentials, verified TLS read-only 420ID database and RPC, current Wallet association, stable subject and engagement key continuity. |
| SS-19-ATTENTION-02 — Actual sponsored lifecycle | Approved real funded sponsor campaign and creative commitment, verified consent and independently reviewed eligible audience and human attention, real canonical proof/reservation/claim/refund, finality/reorg and recovery; retain actual transaction evidence. |
| SS-20-ATTENTION-03 — Legal and live activation approval | Independently approved lawful advertiser, adult audience verification, privacy/disclosure policy, permitted creative, operator review procedure, actual rates and sponsor funds, production verification before enabling advertising. |

Preserve local qualification; execute only operational acceptance and genuinely affected regressions. [Permanent final local evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/9d066e5d254a88bdf2759a169b20215039b64648/qualification/2815dc0a7fb204c665277f503d579aa03d05a5a6/ss11-final-evidence). No automatic campaign activation.

## SS-19/SS-20 — Mandatory SS-12 operational commercial acceptance

SS-12 repository qualification is complete on disposable infrastructure; retain the existing mandatory operational gates, without repeating qualified repository tests.

| Operational dependency | Required acceptance |
| --- | --- |
| SS-19 — Real commercial service bindings | Independently approved deployed chain, registry and Pay contract identities, verified TLS service/identity connections, current real Wallet ownership and approved merchant identity. Qualify actual authorized sponsor invitation and creator acceptance, tips, subscriptions, canonical receipts/refunds, expiry, recovery and reorg reconciliation using approved testnet funding. Fixture Wallet links and disposable chain transactions do not constitute operational acceptance. |
| SS-20 — Commercial activation approval | Independent production, legal/privacy/advertiser and commercial-policy approval, authorized funding and live verification before enabling payment or sponsored commercial activity. No local analytics or balances authorize settlement. |

## SS-19 — SS-13 operational community source verification

SS-13 local repository qualification is closed; the existing SS-15 integration and SS-19/SS-20 deployment/activation gates still require approved real service origins and TLS, actual source/runtime identity and canonical bindings, the restricted runtime migration grants, a mounted 420Events source route and verified public event destination, production-approved Reefer Review publishing and Media services, BongGoggles opted-in achievement sharing, and an independently approved announcement signing key and publishing procedure. Verify real visibility withdrawal, session revocation, source outages, links, and absence of duplicate rewards before enabling each external source. Do not treat disposable identity, Media fixture asset backing data, local Events store, or test signing key as live proof. Preserve local qualification; run only operational and materially affected tests. [SS-13 final repository evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/dd522aa2e67b3cc0b2de4a9b453affcaa3d19a5d/qualification/2458c7517eff6b2d147f5b7d11bab089b463b4c5/ss13-direct-achievement).

## SS-19/SS-20 — SS-15 operational ecosystem activation

SS-15 repository qualification closed; preserve existing local qualification. Actual network activation requires independently approved immutable manifest and descriptor, canonical network/genesis and Registry runtime, authorized governance execution of the unsigned registration proposal and finality, verified service release pins, actual approved TLS origins and scope-specific credentials, live AppStore registration/curation and Wallet launch policy. Verify actual Indexer/Explorer canonical transaction readback, Pay/Arbitration domain, Search/Analytics scope isolation, withdrawal and recovery, and existing SS-13/SS-14 authority prerequisites. No live signing, funding or publication implied. [Repository evidence](https://github.com/abvhiael/420-integrated-v0.1/commit/f35dfd6392fad19c4849e6bdebfba727010c7453).

## SS-19/SS-20 — Final SS-18 release and operational acceptance sequence

SS-18 is the final repository readiness phase. SS-01–18 are repository-qualified and closed on authorized integration. SS-17 merged in PR #1758; SS-18 package/rollback, recovery and evidence passed. The [frozen release record](SS-18-RELEASE-FREEZE.json) is fixed to the exact qualified package; live SS-19 readiness still requires operational approval. The release record, rather than a mutable branch or fixture deployment, is authoritative.

| Gate | Mandatory operational acceptance |
| --- | --- |
| SS-19-01 — Release and approvals | Qualified SS-17/18 integration complete; independently approve the immutable release source, package SHA-256, manifest, native artifact pins, actual chain/genesis, service identities, domain and operator authority. Reconcile any subsequent source differences before deployment. |
| SS-19-02 — PostgreSQL and disaster recovery | Provision approved Neon PostgreSQL with verify-full TLS, pg_trgm, dedicated non-owner runtime role, separated migration credentials and storage/backup policy. Apply verified additive migration and runtime grants; verify real data integrity, interrupted recovery, backup and restore into isolated approved target, measured RPO/RTO and rollback compatibility. Never run destructive fixture scripts on live data. |
| SS-19-03 — Backend and frontend deployment | Install the exact approved package and verify content-addressed ID, source-bound executable and allowlisted frontend. Configure approved reverse proxy/TLS, trusted host and separate private secrets; start restricted acceptance runtime. Validate external host identity, readiness, CSP, guest/private isolation, session authorization and actual 420ID revocation. Rehearse actual supervised restart and rollback with approved prior package. |
| SS-19-04 — Operational capacity | Verify the SS-18 configured bounds and latency targets on approved testnet resources; measure actual PostgreSQL, HTTP, media, polling, backlog, saturation and error behavior. Establish operational capacity ceilings, monitoring, alerts, resource limits and recovery SLOs from real testnet measurements rather than extrapolating the disposable fixture. |
| SS-19-05 — Canonical service activation | Approve actual Registry manifest, app descriptor, registration/Wallet intent, Search, Analytics, Media, Trust/Reputation, safety, Messenger, Notifications, Events, AppStore and other required scoped service origins/credentials. Verify live authenticated flows, provider receipts, withdrawal and fail-closed outage/restart behavior. Honor all detailed gates above; keep optional capabilities disabled when prerequisites are unapproved. |
| SS-19-06 — Canonical economics | Honor SS-10/11/12 operational gates above, including historical work reconciliation, verified beneficiaries, actual sponsor-approved testnet funding, creator/sponsored claims, 420Pay tips/subscriptions/refunds, anti-farming and duplicate exclusion, canonical receipts, finality and reorg reconciliation. No live funding or settlement authorization inferred from local tests. |
| SS-19-07 — Native operational acceptance | Approved signing and entitlements, physical Android/iOS devices, domain association and deep links, secure 420ID/Wallet handoffs, actual FCM/APNs credentials and receipts, notification consent/revocation, interrupted publication recovery. Preserve SS-16 native build/simulator evidence; qualify only genuine operational dependencies and affected inputs. |
| SS-19-08 — Testnet release acceptance | Independently archive exact release identity, deployed environment and verified endpoints, authenticated browser/device journeys, actual service receipts, recovery and measured capacity evidence. Reconcile SS-19 acceptance and obtain explicit promotion authorization. |
| SS-20 — Post-Genesis production | Independently approve production network/Registry, lawful privacy/age/advertising rules, verified provider/operator identities, operational funding, store signing/distribution, monitoring/incident procedures, security and recovery posture. No production activation until all mandatory operational gates pass and owner approval is recorded. |

Operator sequence and local bounds: [SS-18 pre-testnet runbook](SS-18-PRETESTNET.md). Existing SS-19/SS-20 dependencies remain mandatory; this sequence neither waives any prior gate nor permits deferring achievable repository implementation. Live service/provider credentials, actual network approval and funding are external dependencies, not simulated qualification.
