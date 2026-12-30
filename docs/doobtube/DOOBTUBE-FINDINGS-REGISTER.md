# DoobTube findings register

Baseline: `aba59602b870803858769718884b5fa8c9713a80`. Findings are static observations, not new executable vulnerability certifications. All open unless expressly qualified.

| ID | Priority | Finding | Owner | Disposition |
|---|---|---|---|---|
| DT-F01 | critical | Loopback-only launcher and incomplete HTTP surface | DT-R05 | CLOSED — repository qualified and merged — private deployable service, complete supported v1 routes, verified authenticated edge and owner handler |
| DT-F02 | critical | Unresolved runtime endpoints and release source identity | DT-R19 | OPEN |
| DT-F03 | critical | Browser account connection does not establish authenticated API mutations | DT-R04 | CLOSED — repository qualified and merged — confidential account binding, separate Wallet proof, actual protected API path |
| DT-F04 | high | Readiness depends on static Media/Registry booleans; schema version mismatch | DT-R03 | CLOSED — native workflow readiness corrected, qualified and merged. Schema version 1 remains the public API schema, not SQLite migration version. |
| DT-F05 | high | Same-block projection events can be silently dropped | DT-R07 | CLOSED — repository qualified and merged — ordered canonical event journal and transactional reconstruction |
| DT-F06 | high | Rollback does not restore prior projection state; rebuild not atomic | DT-R07 | CLOSED — repository qualified and merged — ordered canonical event journal and transactional reconstruction |
| DT-F07 | high | Shared SQLite connection and unleased job processing concurrency risk | DT-R06 | CLOSED — repository qualified and merged — bounded SQLite transactions, dedicated PostgreSQL connection ownership, durable leased claims, recovery and dead letters |
| DT-F08 | high | File-derived asset identity collision and volatile upload retries | DT-R08 | CLOSED — repository qualified and merged — owner-scoped canonical placement IDs, bounded integrity and durable resumable journal |
| DT-F09 | high | Generic assets endpoint lacks demonstrated owner-scoped library | DT-R12 | CLOSED at repository scope — scoped authenticated Media library, wallet-bound cursor, private staging/publication view and browser qualified. |
| DT-F10 | high | Required deletion and export disabled; upstream API gap | DT-R14 | CLOSED at repository scope — owner-authenticated deletion/withdrawal, durable retention and retirement recovery, metadata/provenance export, actual provider and browser qualification. Live configuration and external copies remain separate. |
| DT-F11 | high | Manual livestream provisioning and volatile selected session | DT-R11 | CLOSED at repository scope — durable owner session list, canonical controller, creator camera studio, scoped grants, recovery and public playback qualified. Canonical wallet registration/LIVE state and trusted deployment remain prerequisites. |
| DT-F12 | high | Creator page filters loaded feed; truncated subscription identity and incomplete controls | DT-R12 | CLOSED at repository scope — direct canonical creator query, Search revalidation and Notifications-owned full canonical ID, consent and cancellation/recovery qualified. |
| DT-F13 | high | Broad HTTPS CSP and post-read response bounds | DT-R17 | CLOSED — repository qualified, archived and merged — bounded streaming JSON, same-origin CSP and service admission, three-engine literal metadata and image non-adoption checks, exact browser authority and CSRF gateway qualification; PR #1927. |
| DT-F14 | high | Default-off 420ID browser integration without native gateway qualification | DT-R04 | CLOSED — repository qualified and merged — explicit opt-in composition and browser invalidation; live provisioning remains default-off |
| DT-F15 | high | Documentation triggers runtime baseline; integration misses source changes | DT-R01 | CLOSED — scoped filters integrated and static qualification passed; future shared-workflow PRs require preflight |
| DT-F16 | high | Historical Cloudflare build failures and unverified live deployment | DT-R19 | OPEN |
| DT-F17 | high | Historical Genesis exclusion not reconciled with authorized Decision 2 | DT-R01 | CLOSED — baseline and architecture reconciliation integrated; release remains disabled |
| DT-F18 | critical | Registry dependency-key substitution and malformed snapshot types | DT-R02 | CLOSED — corrected, 24 adapter/integration tests passed, merged |
| DT-F19 | high | Wallet unsafe chain comparison and Media browser compatibility not bound to expected chain/network | DT-R02 | CLOSED — corrected, Wallet and browser handshake regressions passed, merged |
| DT-F20 | high | Live Media extension publication and owner graph/runtime code identities unresolved | DT-R03 / DT-R19 / DOOBTUBE-12 | Repository ABI graph reconciled; live deployment verification remains a release gate |
| DT-F21 | critical | Secure Media idempotency replay lookup not scoped to verified actor | DT-R03 | CLOSED — corrected, cross-actor denial and same-principal refresh qualified and merged |
| DT-F22 | high | Media search query and subscription deletion did not match native owner routes; Search checkpoint chain not enforced | DT-R03 | CLOSED — corrected, actual Go handler and native checkpoint tests passed, merged |
| DT-F23 | critical | Canonical Media secure server deployment, external Registry issuer and owner transport endpoints not materialized | DT-R04 / DT-R05 / DT-R19 / DOOBTUBE-12 | Native client and consumer verification implemented; live owner materialization remains blocked by documented release prerequisites |
| DT-F24 | high | Media livestream read lacked authenticated controller scope | DT-R04 | CLOSED — repository qualified and merged — actual handler rejects anonymous and mismatched controller |
| DT-F25 | high | Unbounded HTTP thread admission, missing request-wide cancellation, and schema readiness ambiguity | DT-R05 | CLOSED — repository qualified and merged — bounded connection admission, deadlines/cancellation, actual DB schema readiness, serialized local DB operations |
| DT-F26 | critical | Process-local edge assertion nonce tracking permits replay across backend replicas or restart | DT-R06 | CLOSED — repository qualified and merged — shared hashed nonce ledger, expiry, capacity and cross-replica actual HTTP denial |
| DT-F27 | high | External effect completion without durable owner reconciliation | DT-R06 | CLOSED — repository qualified and merged — fenced intent, stable owner key, bounded retry, ambiguous terminal reconciliation and verified fixture owner receipts |

| DT-F28 | high | Canonical Media historical transition producer and live complete owner records not provisioned | DT-R07 / live release gate | OPEN — trusted owner importer, private listener and journal repository-qualified; authentic producer/data, ingress and credential provisioning required before live activation |
| DT-F29 | high | Unstable public enumeration and withdrawn media retained across pages | DT-R07 | CLOSED — repository qualified and merged — persistent bounded membership snapshots, current Media revalidation and stale feed reset |

| DT-F30 | high | Live Media scoped-upload owner composition, canonical wallet placement and provider credentials not provisioned | DT-R08 / live release gate | OPEN — actual adapter, owner-only retrieval/retirement and scheduler repository-qualified; live owner configuration, canonical records, ingress and scheduler activation required |

| DT-F31 | high | Media processing owner executable dispatch and canonical Compute/result confirmation | DT-R09 / live release gate | CLOSED at repository scope — executable build, owner input controls, actual provider recovery, local Anvil finalized result and real Compute/Media funding composition qualified and merged. Live owner provisioning, actual end-to-end deployment and scheduler activation remain OPEN. |

| DT-F32 | high | Live Media publication owner composition and optional delivery capabilities | DT-R10 / live release gate | CLOSED at repository scope — exact finalized result, Rights/Storage and visibility/expiry, bounded relay, revocation/retire denial, feed and three-browser qualification merged. Live owner activation, actual records and ingress remain OPEN; no owner adaptive or caption/transcript interface exposed. Physical deletion/export remains DT-R14. |

| DT-F33 | high | Live broadcast owner composition and optional transport/recording capability | DT-R11 / live release gate | OPEN — local repository runtime and delayed segmented protocol qualified; live owner configuration, canonical records, production scanner and ingress required. External encoders and permanent recording not adopted or advertised. |

| DT-F34 | high | Live creator channel, Search and Notifications composition | DT-R12 / live release gate | OPEN — repository owner and relay paths qualified; admitted live services, actual canonical records, issuer credentials and ingress required. In-app availability only; external delivery not claimed. |

| DT-F35 | critical | Live Rights, moderator, Media and Search authority composition and trusted age assurance | DT-R13 / live release gate | OPEN — repository canonical Rights, durable case and restricted-delivery paths qualified; live service/issuer credentials, independent moderator allowlists, authentic Rights records, owner composition and ingress required. No age-restricted delivery until trusted assurance is adopted; protected local hash-linked journal is not external immutable notarization. |

| DT-F36 | high | Live deletion scheduler, provider retirement composition and retained copies | DT-R14 / live release gate | OPEN — owner endpoint, durable recovery and actual local provider retirement of known placements qualified; trusted scheduler activation, actual canonical release and exact provider bindings required. Historical or unjournaled crash remnants, backups and external copies require separate attribution/retention; no forensic erasure or immutable chain record removal claimed. |

DT-R16 reconciliation: DT-F09/F10/F11/F12/F14/F19/F32 retain their prior repository dispositions; final website owner controls, real browser workflow and responsive qualification archived and merged at `96d02232c5ee3be4a94a657e06773955b9db9b88`. DT-F32 continues to record absent canonical publisher caption/transcript interfaces (local WebVTT only); all live release gates remain unchanged. DT-F13 remains OPEN for DT-R17. No new security vulnerability certification or live readiness is asserted by browser qualification.

DT-R17 final reconciliation: initial shared limits, CSP, transport and response bounds integrated in PR #1926. Final metadata/thumbnail and browser authority acceptance passed; webhook receiver not adopted and no distributed webhook-replay claim is made. See `DT-R17-THREAT-MODEL.md` and `qualification/doobtube-dt-r17/RECEIPT.json`. All live release findings remain unchanged.

DT-R17 closure: DT-F13 formally CLOSED at repository scope at `949b3a97fffd607fd9e88e64eeb53822828f8c52`. No live deployment gates are closed by this disposition.
