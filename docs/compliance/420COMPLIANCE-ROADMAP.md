# 420Compliance — Comprehensive development and release roadmap

Planning date: October 9, 2026 (America/Regina). Status: ADOPTED DEVELOPMENT BASELINE; implementation status is tracked separately. Initial jurisdiction: Canada / British Columbia / City of Vancouver. First consumers: DOOBr, 420Travel and Maps (through 420Location public projections).

## 1. Product decision and repository baseline

420Compliance will be a shared regulatory-information and policy-evaluation service for 420Integrated. It will monitor approved official sources, preserve evidence, prepare proposed rule changes, support independent review, publish versioned policy packs, and return reproducible decisions to consuming applications. A public website will explain reviewed rules and their sources; a private console will support review, activation, monitoring and incident response.

Repository evidence inspected for this plan:

- Repository: `abvhiael/420-integrated-v0.1`; observed main baseline `c5a4f220d1fbda01f707d359aa9bb32921a138b1`. Implementation must re-read current main.
- No default-branch indexed result for `420Compliance`; this is not a full tree/content audit or proof that no related implementation exists.
- DOOBr PR #598 qualified compatibility-only boundaries. It did not qualify a running courier product.
- Draft PR #601, head `ace73f76cacdb5338ebd7d08448c8ba1893f5f9f`, contains `docs/doobr/DOOBR-R01-R06-ROADMAP.md`. Its jurisdiction engine is proposed, not merged operational infrastructure.
- `genesis/svc3/travelapp/ATTRIBUTES.md` and `COMPATIBILITY.md` prohibit inferring legality from tags, categories or structural validation. The frozen Travel transaction gateway remains disabled.
- `docs/apps/oracle/index.md` establishes the existing 420Oracle reporting, freshness and canonical-read authority, including the distinction between runtime and frozen Genesis interfaces.

The first development step must establish complete reuse and gaps before creating another service, contract or authority. This roadmap neither adds a frozen Genesis application/address nor authorizes a live cannabis service.

## 2. Scope and authority

### Initial release

Support non-medical cannabis delivery eligibility for DOOBr and reviewed travel guidance for 420Travel in BC/Vancouver. Build reusable jurisdiction, evidence and domain schemas so additional applications and regions can be onboarded later. Cultivation, accommodation, events, marketplace sales and medical cannabis are separate future policy domains; initial coverage must never imply they are qualified.

### Responsibility map

| Component | Authority and responsibility |
| --- | --- |
| 420Compliance | Reviewed policy content, applicability, evaluation, versioning, decision evidence and regulatory-change impact |
| DOOBr | Order, assignment, custody, dispatch, handover, refusal and return workflow enforcement |
| 420Travel | Sourced informational guidance and coarse regional DOOBr presence; handoff to DOOBr |
| 420Location / Maps | Geographic resolution and approved public geographic projections |
| 420Identity / Verify / Registry | Canonical identity, credentials, verification and provenance within their established scope |
| 420Oracle | Authorized external observations and canonical reads where its actual interfaces fit; an observation cannot approve a legal interpretation |
| 420Governance | Protocol configuration and any approved on-chain policy publication authority; legal reviewers remain responsible for interpretation |
| 420Pay / Swap / Wallet | Existing payment, asset conversion and signing authority; policy approval cannot authorize a prohibited payment route |
| 420Notifications | Canonical notification transport; recipients and channels must be explicitly configured |
| 420Arbitration | Existing dispute resolution authority; disputes cannot override mandatory operational restrictions |

No independent custody, token, settlement engine, universal compliance certificate, or automatic legal permission. On-chain commitments, if needed, reference reviewed policies and evidence without exposing personal information.

### Mandatory design properties

1. Automatically detect changes; activate operational policy only through approved review and publication controls.
2. Resolve applicability from country, province/territory, municipality, applicable Indigenous authority, licence conditions and service zones. Geographic nesting alone does not settle legal authority.
3. Distinguish legislation, regulations, licence conditions, bylaws, regulator directives, guidance, partner restrictions and venue permissions. Use reviewed precedence, applicability and conflict rules; do not assume every local rule overrides provincial law or simply select the strictest text.
4. Model publication, commencement, effective intervals, review dates, expiry, repeal, amendment and supersession independently.
5. Reproduce historical decisions using the original policy, evaluator, geography, credential and relevant input versions.
6. Missing, stale, conflicted, revoked or unavailable mandatory evidence must block the regulated action. Informational pages may show dated guidance with a visible status.
7. A positive evaluation means the assessed requirements were satisfied using supplied evidence. It does not prove all applicable law was covered.
8. Preserve private records off-chain; never publish addresses, ID documents, birth dates, signatures, tracking, order details or reversible hashes of low-entropy personal data.

## 3. Architecture and core records

Proposed modules: official-source collectors; immutable evidence store; normalized legal provisions; jurisdiction resolver; reviewed policy repository/compiler; deterministic evaluator; credential adapters; publication/revocation service; event/outbox workers; public read API; authenticated app API; public website; private review and operations console. Choose the implementation stack during architecture qualification, based on repository reuse.

Use durable relational storage for structured policies, reviews and decisions, approved geographic storage for boundaries, and protected object storage for source snapshots. Separate production, staging and test credentials and approval authority. Keep source collection and model-assisted analysis isolated from policy activation.

| Record | Required contents |
| --- | --- |
| Source | Official publisher, URL, authority type, retrieval method, domain allowlist, refresh SLA, terms, owner and fallback procedure |
| Source snapshot | Retrieval time, content hash, document/version identifiers, original bytes where permitted, parsed text, section/page references and parser version |
| Legal provision | Stable ID, scope, cited section, commencement/effective interval, legal status, supersession and unresolved interpretation |
| Jurisdiction | Versioned boundaries, authority relationships, IANA time zone, approved boundary evidence and uncertainty status |
| Policy pack | Domain, applicable jurisdiction/actor classes, structured rules, obligations, source mapping, validity, schema/evaluator compatibility and signed manifest |
| Review | Author, independent reviewer, credentials/role, findings, decisions, approval time, rejected alternatives and unresolved questions |
| Publication | Approved policy digest, activation time, environment, rollout scope, dependencies, revocation and supersession |
| Decision | Action/context commitment, minimal required inputs, policy/evaluator/geography versions, evaluated time, outcome, obligations, reason codes, expiry and evidence references |
| Incident | Affected regions/domains/versions, reason, scoped halt, response owner, recovery proof and incident timeline |

Proposed outcomes: `ALLOW`, `DENY`, `REVIEW_REQUIRED`, `UNKNOWN`. Transaction consumers proceed only on a fresh `ALLOW` after fulfilling its obligations; all other outcomes block the action. Separate informational coverage status from transaction eligibility. No unrestricted administrator override.

A decision must bind to the caller, tenant, action, order or operation, origin/destination, relevant facts, policy version and expiration. A policy decision is not a bearer payment authorization or reusable credential. Re-evaluate at material workflow transitions; historical evidence remains immutable.

## 4. Phase C01 — Discovery, scope and architecture

| Step | Work and exit evidence |
| --- | --- |
| C01.1 | Audit current main, active branches, roadmaps, service catalogue, contracts, configuration, CI and existing jurisdiction/credential components; produce inventory, reuse matrix and gaps. |
| C01.2 | Lock product scope, actors and journeys: traveller, consumer app, courier app, retailer, policy author, independent reviewer, publisher, operator and auditor. Record excluded domains. |
| C01.3 | Establish source/authority taxonomy, legal review ownership and BC/Vancouver questions requiring qualified interpretation. Separate legal approval from governance and software qualification. |
| C01.4 | Agree shared authority with DOOBr and Travel; replace duplicated proposed policy ownership through an explicit roadmap amendment with preserved requirement IDs. See [C01.4 amendment](C01.4-SHARED-AUTHORITY-AMENDMENT.md): retain the canonical IDs and separate legal-policy decision, DOOBr enforcement, and Travel public-presentation authority. |
| C01.5 | Threat/privacy model: fraudulent sources, manipulated documents, AI prompt injection, approval bypass, tenant leakage, stale decisions, coercion, chain leakage and denial of service. |
| C01.6 | Define APIs, schemas, events, outcome meanings, trust boundaries, freshness and time semantics; choose stack and deployment topology. |
| C01.7 | Approve service discovery strategy, signed publication and optional chain commitments; no new Genesis ID/address without canonical approval. |
| C01.8 | Architecture Level 2 milestone: source-to-requirement-to-test matrix, authority review, implementation sequence and baseline lock. |

Exit: approved bounded product and architecture, mapped upstream dependencies and unresolved external blockers. No operational eligibility claims.

## 5. Phase C02 — Regulatory evidence and change monitoring

| Step | Work and exit evidence |
| --- | --- |
| C02.1 | Official source registry for federal cannabis rules, BC law/licence materials and Vancouver bylaws/licensing; assign an owner and freshness policy to each source. |
| C02.2 | HTML/PDF ingestion with safe redirects, size limits, network allowlists, conditional requests, throttling and permitted archival; reject SSRF and malicious content. |
| C02.3 | Durable snapshots, hashes, parser versions, citation anchors and document history; quarantine corrupt or unparseable documents. |
| C02.4 | Normalize provisions and amendments while preserving original text and legal status; distinguish bills/proposals from operative requirements. |
| C02.5 | Semantic and structural change detection; suppress navigation-only noise without hiding meaningful changes; identify removal, relocation and silent amendments. |
| C02.6 | Optional 420AI-assisted extraction and comparison with cited spans; label every output as a proposal, validate it and prevent tool access or policy activation from document instructions. |
| C02.7 | Change intake queue with severity, affected apps/regions/rules, effective dates and named review ownership. |
| C02.8 | Monitor failed collection, source disappearance, expired reviews and unreadable updates; define escalation and expiry behaviour. Successful fetch alone never renews legal review. |
| C02.9 | Evidence export and source retention controls; support permitted archival limits, publisher terms and reviewer-only access where needed. |
| C02.10 | Evidence pipeline Level 2 milestone: replay fixture changes, amendments, poisoned documents, outages and duplicate intake; demonstrate no automatic approval. |

Exit: trustworthy evidence collection and review intake with traceable source changes.

## 6. Phase C03 — Jurisdiction and deterministic policy engine

| Step | Work and exit evidence |
| --- | --- |
| C03.1 | Versioned authority graph and boundaries; distinguish operating zone from legal jurisdiction and resolve uncertain/border addresses conservatively. |
| C03.2 | Policy schema for actors, products, action stages, credentials, hours, quantity equivalency, payment prerequisites, recipient checks, return duties and records. |
| C03.3 | Effective-time and local-time engine, time zones, daylight saving, overnight intervals, scheduled commencement and repeal; retain historical knowledge-time records. |
| C03.4 | Reviewed composition and conflict resolution; omissions and unresolved authority conflicts cannot silently produce `ALLOW`. |
| C03.5 | Safe policy compiler and deterministic evaluator with bounded execution, fixed-precision quantities, explicit units, reason codes and obligations. |
| C03.6 | Canonical credential references with validity, verification freshness, revocation and explicit unavailable states; no fabricated live licensing adapter. |
| C03.7 | Bound decision receipts and replay prevention; define expiry, decision input commitments and action-stage re-evaluation. |
| C03.8 | Cache invalidation, revocation epochs, dependency hashes and monotonic publication sequencing across multiple instances. |
| C03.9 | Simulation and policy-diff impact reports; classify newly blocked/allowed flows and in-flight operations. |
| C03.10 | Property/adversarial tests: unknown boundaries, contradictory rules, numeric overflow, expiry, clock skew, stale credentials, policy downgrade and incompatible schema. |
| C03.11 | Engine Level 2 milestone: independently reproducible historical and current decisions; cross-layer and carrier-class integration evidence. |

Exit: a reusable engine that can express the approved domain without embedding BC/Vancouver constants in app workflows.

## 7. Phase C04 — Review, publication and BC/Vancouver policy pack

| Step | Work and exit evidence |
| --- | --- |
| C04.1 | Draft/review/approve/schedule/activate/supersede/revoke lifecycle; enforce distinct author and independent reviewer identities. |
| C04.2 | Reviewer qualifications and delegation; MFA, least privilege, short-lived sessions and approval invalidation when reviewed content changes. |
| C04.3 | Federally applicable product, packaging, quantity-equivalency and promotion requirements; explicitly separate non-medical scope and payment-route legal review. |
| C04.4 | BC delivery matrix with separate licensee/employee, delivery-person and common-carrier branches; map every implemented rule to current authoritative provisions and tests. |
| C04.5 | Vancouver retailer/business permissions and applicable municipal operating restrictions; confirm DOOBr's own business category rather than treating retailer licensing as courier authorization. |
| C04.6 | Encode retailer-origin, prepayment, transport, eligible recipient, refusal, failed-delivery return and record duties; resolve classification-dependent differences through review. |
| C04.7 | Travel policy pack for possession/transport/consumption and venue guidance within validated coverage; border crossings and unreviewed places remain explicit gaps. |
| C04.8 | Secure signing and scheduled activation, key rotation, compromised-key response, environment isolation and region/domain kill switches. Emergency operators may halt; they may not invent permission. |
| C04.9 | Activation impact procedure for pending orders and cached guidance; stop/reassess/return handling belongs to DOOBr, with immutable previous decision evidence. |
| C04.10 | Approved policy corrections and supersession; rollback may restore only a currently lawful, valid approved version. Preserve the historical error record. |
| C04.11 | BC/Vancouver Level 2 milestone: legal-rule traceability, reviewer separation, policy pack simulations and explicit unresolved legal/partner acceptance list. |

Initial source-informed subjects include courier eligibility/training, origin-store preparation, pre-departure payment, regional limits, recipient checks and carrier-dependent return timing. The BC delivery summary points users to licence handbooks for the most complete current rules. Every encoded rule needs provision-level review; a summary page is insufficient to approve a production policy pack.

Exit: reviewed release-candidate policy packs. Development credentials and simulation packs remain unmistakably non-operational.

## 8. Phase C05 — APIs, app adapters and canonical integrations

| Step | Work and exit evidence |
| --- | --- |
| C05.1 | Versioned authenticated evaluation API, public guidance API, policy-status API and SDK; bounded pagination, schema validation and compatibility rules. |
| C05.2 | Identity/Verify/Registry adapters with real configured provider boundaries, revocation, private evidence references and fail-closed errors. |
| C05.3 | Location/Maps applicability adapter; private exact addresses only where required, coarse public region output and no GPS-only proof of legal eligibility. |
| C05.4 | DOOBr order acceptance, pickup/dispatch and handover checks; prevent bypass through retries, alternate endpoints, mobile offline queues or operator actions. |
| C05.5 | DOOBr refusal/return and in-flight policy-change recovery; return/safety actions use separately reviewed workflows rather than being stranded by a sale halt. |
| C05.6 | Travel sourced guidance, coverage status, last review date, policy version and deep link; no embedded DOOBr checkout or private courier data. |
| C05.7 | Distinguish policy coverage, legal eligibility and actual courier supply. Travel presence must combine qualified provider availability with applicable policy visibility, privacy thresholds and expiry. |
| C05.8 | Oracle integration suitability review and narrowly scoped adapter where required; preserve canonical runtime ABI and reporting-only authority. Off-chain source monitoring need not become an oracle feed. |
| C05.9 | Notifications outbox, subscribed app impact events, signatures, ordering, deduplication, retry and dead-letter recovery. Events invalidate permission; consumers re-read canonical policy. |
| C05.10 | Pay/Wallet integration boundary: decision references bind to permitted workflows; Compliance does not sign payments, grant custody or independently refund. |
| C05.11 | Optional on-chain publication/attestation adapter only after demonstrated need; reuse Registry/Verify/governance capabilities before considering new contracts. |
| C05.12 | Integration Level 2 milestone: authenticated app flows, protocol outages, policy revocation mid-order, stale Travel presence and cross-tenant adversarial tests. |

Exit: enforced app integration with authoritative dependencies. Fixtures qualify behaviour only; actual external acceptance remains separately gated.

## 9. Phase C06 — Public website and private reviewer application

| Step | Work and exit evidence |
| --- | --- |
| C06.1 | Accessible design system and responsive website; proposed domain `compliance.420integrated.org`, subject to existing hosting/domain decisions. |
| C06.2 | Public jurisdiction/topic browser, source-linked rule pages, coverage boundaries, effective dates and reviewed change history. |
| C06.3 | Plain-language guidance and interactive informational scenarios; do not claim eligibility without authenticated evidence or obscure unresolved requirements. |
| C06.4 | Private author workspace with cited text, structured rule editing and version comparisons. |
| C06.5 | Independent review console, findings, impact analysis, approval signatures and conflict queue. |
| C06.6 | Publisher/operator controls for scheduled release, halt, key status, source health and affected-app status. |
| C06.7 | Auditor export and evidence inspection with redaction, access logging and authorization. |
| C06.8 | App SDK/mobile consumption tests, browser accessibility, keyboard/screen reader, responsive layouts and session/device revocation. A separate native Compliance app is not required initially. |
| C06.9 | Website/client Level 2 milestone: complete public and private browser journeys, accessible failure states and denial-path coverage. |

Exit: useful public guidance and protected operational tools, with no public exposure of private review or decision records.

## 10. Phase C07 — Operational and security hardening

| Step | Work and exit evidence |
| --- | --- |
| C07.1 | Production database schema, migrations, encryption, tenant isolation, indexing and storage limits. |
| C07.2 | Multi-instance concurrency, durable jobs, leader/lease fencing, transactional outbox and idempotent activation. |
| C07.3 | Secret/signing-key management, TLS, service identity, rotation, supply-chain controls and dependency review. |
| C07.4 | Capacity and abuse controls; load, soak, backpressure, rate limits and overload fail-closed behaviour. |
| C07.5 | Privacy retention/deletion schedules, legal holds and role-limited evidence access; required delivery records remain under the accountable retailer/app boundary. |
| C07.6 | Backup/restore and disaster recovery with policy/publication consistency; stale backup must not reactivate a revoked policy. |
| C07.7 | Monitoring: source freshness, review backlog, decision latency, evaluator errors, coverage gaps, activation lag, revocation propagation and consumer acknowledgments. |
| C07.8 | Incident drills for false approval, malicious sources, compromised reviewer/key, bad geography, expired credentials and regulator restriction. |
| C07.9 | Independent security review intake, threat/evidence matrix and remediation; distinguish intake readiness from a completed independent review. |
| C07.10 | Operational Level 2 milestone: distributed-system recovery, incident exercises and retained cross-app security evidence. |

Set numerical freshness, review turnaround, decision latency, revocation propagation, availability, RPO/RTO and retention targets during C01/C07 based on risk and deployment capacity. Targets must be approved and measured before release; no unmeasured reliability claims.

## 11. Phase C08 — Repository qualification and testnet handoff

| Step | Work and exit evidence |
| --- | --- |
| C08.1 | Reconcile requirements, policy coverage, open findings and all retained Level 1/2 evidence against current main. |
| C08.2 | Complete API/SDK schemas, consumer guides, reviewer handbook, operator runbooks, legal-source matrix and deployment manifest templates. |
| C08.3 | Create explicit testnet dependency register for live credentials, chain deployments, source collectors, signing, geography, app endpoints and partner approvals. |
| C08.4 | Prepare exact release candidate and main reconciliation; freeze code, policy pack, evaluator and configuration digests. |
| C08.5 | Single full Level 3 phase qualification at the exact final candidate: canonical Solidity inventory if applicable, Genesis authority/config checks, global integration, Docs and deployment/config validation without duplicate Foundry ownership. |
| C08.6 | Record exact-SHA evidence, formal repository phase closeout, merge through established repository policy and publish testnet handoff. |

Exit: repository-qualified infrastructure ready for deployment. Testnet and legal acceptance remain open until their real evidence exists.

## 12. Phase C09 — Deployed testnet qualification

| Step | Work and exit evidence |
| --- | --- |
| C09.1 | Provision approved services, storage, databases, workers, secrets, network policy and observability. Choose hosting from current infrastructure records; do not invent a workspace. |
| C09.2 | Deploy approved publication adapters/contracts if applicable; retain addresses, code hashes, ABI, registry resolution and configuration transactions. |
| C09.3 | Run real official-source collection with permitted network access, snapshots, detected changes and reviewer queue. |
| C09.4 | Exercise actual signing, scheduled publication, revocation and key rotation; verify every instance and consumer uses the correct environment. |
| C09.5 | Connect live qualified Identity/Verify/Registry/Location/Notifications and optional Oracle boundaries; record unavailable providers as blockers. |
| C09.6 | Deploy DOOBr/Travel adapters and test end-to-end simulated orders and real deployed browsers/mobile clients; no unauthorized regulated deliveries. |
| C09.7 | Prove multi-instance revocation, stale-policy denial, clock/boundary conditions, partner evidence expiry and recovery during outages. |
| C09.8 | Measure load/soak, backup/restore, incident response, privacy and accessibility acceptance. |
| C09.9 | Obtain independent security-review outcome and jurisdiction/carrier policy review outcome; remediate unresolved release findings. |
| C09.10 | Testnet closeout: exact deployed artifact/config/policy evidence and separate list of remaining mainnet/operational gates. |

Exit: demonstrably deployed policy service and consumers. Live commerce permission is not implied by a testnet pass.

## 13. Phase C10 — Mainnet and operational launch

| Step | Work and exit evidence |
| --- | --- |
| C10.1 | Revalidate official sources, policy pack, reviewer authority, licence evidence and applicability immediately before launch. |
| C10.2 | Confirm DOOBr operating model, retailer/courier agreements, relevant licences, insurance, lawful payment routes, privacy obligations and record ownership. |
| C10.3 | Approve exact release artifacts, environment configuration, chain references, signing keys, incident owners and support procedures. |
| C10.4 | Launch reviewed public guidance separately where qualified; transactional regions remain disabled until their own gates pass. |
| C10.5 | Region-scoped shadow evaluation followed by explicitly approved canary; monitor decisions without using shadow results to authorize real actions. |
| C10.6 | Verify deployed DOOBr stage enforcement, Travel information/presence limits, policy freshness and revocation under production configuration. |
| C10.7 | Formal go/no-go and operational acceptance; only enable the approved domain, actor classes and region. Preserve DOOBr's own outstanding audit gates. |
| C10.8 | Post-launch review, incident drills, change-review SLAs, coverage audits and controlled expansion backlog. |

Exit: bounded, reviewed, monitored live service. Mainnet infrastructure, public guidance and live DOOBr operations may have different launch dates and require separate acceptance records.

## 14. Phase C11 — Jurisdiction and application expansion

Each new region or policy domain uses the following repeatable onboarding track; unsupported regions remain disabled.

| Step | Work and exit evidence |
| --- | --- |
| C11.1 | Research competent authorities and current law; assign qualified reviewers and mark known gaps. |
| C11.2 | Add boundary/time-zone evidence, authority relationships and region-specific source monitoring. |
| C11.3 | Define actor/licence/carrier classifications and required operational partnerships. |
| C11.4 | Implement reviewed policy pack, credentials and any truly new evaluator capability. New semantics require engine qualification, not just configuration. |
| C11.5 | Validate payment, privacy, retention, promotion, recipient, return and operational requirements. |
| C11.6 | Run policy simulations, source traceability, boundary/carrier adversarial tests and impacted-consumer Level 2 integration. |
| C11.7 | Deploy disabled region, complete external acceptance and incident/rollback exercises. |
| C11.8 | Approve bounded canary, enable qualified scope and retain evidence; material engine/protocol changes use the applicable full phase qualification boundary. |

Later candidates: additional BC municipalities, other Canadian provinces, 420Grow cultivation guidance, 420BnB venue/accommodation policies, 420Events and marketplace domains. These are candidates, not commitments or coverage claims. International law or medical cannabis can require new concepts and adapters; expansion is not guaranteed to be configuration-only.

## 15. Qualification rules and evidence format

Use the user's established three-level model:

- **Level 1:** each ordinary step gets affected builds, unit/integration, adversarial/boundary/recovery, API/ABI, static/security and directly relevant workflow checks only. Do not run global Docs/Solidity/Genesis after every step.
- **Level 2:** milestone integration at C01.8, C02.10, C03.11, C04.11, C05.12, C06.9 and C07.10. Retain earlier evidence when unchanged; a set of isolated Level 1 passes is not a milestone pass.
- **Level 3:** one repository closeout at C08.5 after main reconciliation. Canonical Solidity owns full Foundry inventory; Genesis authority checks do not duplicate it. Deployment qualification at C09/C10 is separate and records actual deployed artifacts.
- Evidence-only commits inherit the qualified executable SHA when appropriate. No skipped, missing, simulated or queued check is a PASS. Changed executable/configuration/policy inputs require applicable requalification.

Proposed repository paths, to be reconciled at C01.1: `docs/compliance/`, `docs/compliance/qualification/`, app implementation under the repository's established service layout, versioned policy packs in a reviewed policy directory, and app-scoped CI workflows.

Every qualification record includes step/milestone ID, exact code SHA, policy/source snapshot/config digests, evaluator and schema versions, geography version, test commands/workflow links and results, retained evidence references, reviewer findings, excluded deployment dependencies and explicit acceptance status. Legal review and runtime tests remain distinct evidence types.

## 16. Minimum adversarial acceptance matrix

| Risk | Required proof |
| --- | --- |
| Source poisoning / AI injection | Untrusted source content cannot execute tools, approve rules or change authority. |
| Future law / silent amendment | Proposed and not-yet-effective provisions cannot grant current permission; meaningful changes enter review. |
| Approval bypass | Self-approval, changed-after-review content and compromised/revoked roles cannot publish. |
| Policy downgrade / replay | Old signed packs, receipts and backups cannot reinstate revoked authorization. |
| Distributed stale cache | Revocation reaches consumers within the measured limit; stale/offline clients cannot complete gated actions. |
| Boundary / actor confusion | Border ambiguity, wrong carrier class and wrong licence scope block or require review. |
| Numeric / temporal errors | Equivalency units, effective intervals, time-zone transitions and clock skew cannot produce unsafe `ALLOW`. |
| Credential outage | Unknown, revoked, expired and unavailable evidence remain distinguishable and block mandatory checks. |
| Mid-order change | Dispatch/handover re-evaluation and lawful return/recovery preserve custody and history. |
| Cross-app authority drift | Compliance cannot execute payment, override custody authority or open Travel checkout. |
| Privacy leakage | Public guidance, logs, exports, commitments and Travel presence reveal no protected personal records. |
| Coverage misrepresentation | Missing domains/municipal rules are visible gaps and never inferred from a nearby reviewed region. |

## 17. Parallel delivery with DOOBr and 420Travel

Complete C01 before DOOBr locks its policy implementation. Develop C02–C04 alongside DOOBr durable backend work. DOOBr may build workflows against explicit non-operational fixtures while the reviewed pack is prepared, but cannot treat them as live approval. C05 connects both apps; C06 and C07 can proceed once their interfaces stabilize. C08 closes the repository phase; C09/C10 align with each consumer's own release gates.

Explicit DOOBr roadmap reconciliation:

- R01.4/R01.7 consume Compliance's legal matrix and policy contracts.
- R02 credential, presence, order, custody and return steps retain DOOBr ownership and consume stage-specific decisions.
- R03.7 uses app-specific compliance status while shared policy review stays in Compliance's console.
- R03.10 preserves coarse Travel presence and handoff.
- R04 protocol integrations preserve existing canonical authorities.
- R05 policy-expiry/emergency scenarios include cross-app revocation evidence.
- R06 legal, partner and operational acceptance remains mandatory; neither roadmap can close it using the other's CI alone.

This plan can be implemented incrementally before testnet launch. Live providers, deployed integration, independent reviews and operational approval are real external gates; they must remain visible rather than being represented as repository-complete work.

## 18. Sources and review notes

Repository records:

- DOOBr proposed roadmap: https://github.com/abvhiael/420-integrated-v0.1/pull/601
- DOOBr compatibility closeout: `docs/audit/DOOBR-PHASE-CLOSEOUT.md` on inspected main.
- Travel boundaries: `genesis/svc3/travelapp/ATTRIBUTES.md` and `COMPATIBILITY.md`.
- Oracle authority: `docs/apps/oracle/index.md`.

Official regulatory starting sources inspected October 9, 2026; revalidate during implementation and each applicable release:

- BC delivery requirements and links to licence handbooks: https://www2.gov.bc.ca/gov/content/employment-business/business/liquor-regulation-licensing/cannabis-licences/cannabis-resources-information/delivering-cannabis
- BC Cannabis Licensing Regulation: https://www.bclaws.gov.bc.ca/civix/document/id/complete/statreg/202_2018
- Vancouver cannabis retail licensing: https://vancouver.ca/doing-business/cannabis-retail-dealer-business-licence.aspx
- Vancouver general business licensing: https://vancouver.ca/doing-business/get-a-business-licence.aspx
- Federal cannabis laws/regulations entry point: https://www.canada.ca/en/health-canada/services/drugs-medication/cannabis.html

This is a software-development and acceptance roadmap. The source list is a research starting set, not an exhaustive approved legal register. Federal primary provisions, current BC handbook versions, municipal bylaws and any applicable Indigenous-authority requirements must be resolved and recorded at C02/C04 before approving policy content.

## C01.1 adoption and execution register

This file is the repository-adopted copy of the user-approved roadmap. Original phase and step IDs are preserved. C01.1 is the inventory step only; C01.2 remains product-scope lock. See `C01.1-INVENTORY-REUSE-GAPS.md`, `C01.1-INVENTORY.json` and `qualification/C01.1-level1.json` for exact implementation/evidence status. Source review is not operational authorization. Maps is an explicit shared consumer through the existing 420Location boundary.

### C01.2 adopted product contract

The locked scope is recorded in [C01.2-PRODUCT-SCOPE-AND-JOURNEYS.md](C01.2-PRODUCT-SCOPE-AND-JOURNEYS.md) and its machine-readable JSON companion. Nine actors, 24 journeys and 14 exclusions define the first infrastructure release. C01.1 qualification remains retained; C01.2 acceptance is recorded separately.

### C01.3 adopted discovery contract

[C01.3-SOURCE-AUTHORITY-AND-REVIEW.md](C01.3-SOURCE-AUTHORITY-AND-REVIEW.md) and its JSON companion establish 12 source types, 17 discovery entries, 10 review roles and 25 unresolved interpretation questions. C01.1/C01.2 remain qualified and unchanged. No legal approval, external reviewer appointment or operational eligibility is implied.

## 17. Explicit external-authority and production-signing testnet handoff (October 10, 2026)

**Disposition:** The remaining independently supplied credentials, qualified legal/partner evidence, non-exportable managed signing keys, authenticated service-discovery deployment and end-to-end operational acceptance are **deferred from the repository-only implementation track to C08.3 / C09 / C10**. This does not mark them complete, supersede C01.7, change any canonical C08–C10 requirement ID or waive any release gate. The detailed ledger is [C08.3 external authority / signing handoff](C08.3-EXTERNAL-AUTHORITY-TESTNET-HANDOFF.md).

- **C08.3:** retain explicit live dependencies and provenance, scope, owner, prerequisites and disposition; keep the new registry synchronized with the prior external-authority acceptance record.
- **C09.1 / C09.4:** create the isolated testnet services and provision approved *testnet-specific* non-exportable managed signing keys, key rotation/revocation, managed signer access and authenticated discovery. Never promote test keys into production.
- **C09.3 / C09.9:** ingest genuine official sources and secure qualified reviewer review of the jurisdiction-specific policy with immutable evidence and independent security/legal-policy acceptance. Independent reviewer engagement and legal interpretation may start **before** testnet, but deployed approval lifecycle proof belongs at this boundary.
- **C09.5 / C09.7:** connect actual issuer trust and revocation feeds, independently verifiable retailer/carrier licensing and authority evidence, test expiry, suspension, outage, cross-tenant/action and stale-consumer denial.
- **C09.6 / C09.8 / C09.10:** qualify deployed DOOBr/Travel boundaries, operational recovery and retained exact artifact/configuration evidence. Simulated orders only; this does not approve regulated deliveries.
- **C10.1 / C10.2 / C10.3 / C10.7:** revalidate live legal opinions, valid retailer/carrier licences and partner agreements; authorize separately managed *production* signing keys and scoped production service identity; complete independent legal, partner and operational go/no-go before any region/action is enabled.

Keep production `ALLOW` disabled and distinguish a repository Go test PASS, a testnet integration PASS and independently accepted live operational permission. **Testnet availability alone never establishes legal or partner authorization.**


## 18. C07.4 repository qualification evidence (October 13, 2026)

**C07.4 — Capacity and abuse controls; load, soak, backpressure, rate limits and overload fail-closed behaviour:** repository Level 1 COMPLETE at exact implementation `9a76efca0e9affbacc7e13d5c17fb885bc830459`. [Certificate](qualification/C07.4-level1.json), [original runtime result and 135-file input manifest](qualification/C07.4-runtime-level1.json), [durable tests](qualification/C07.4-tests.log), [supply-chain evidence](qualification/C07.4-supply-chain.json) and [vulnerability report](qualification/C07.4-vulnerability.json) record run 38357497923 / job 115163678920: all 14 steps, 47 top-level tests and 30 subtests successful, zero required failures/skips/cancellations. This final certificate supersedes the implementation document's historical CI-pending checkpoint; the canonical step requirements and numbering are unchanged.

Thirty-second TLS/PostgreSQL soak and 32,000-request load are repository software evidence, not production throughput, prolonged soak, legal approval or release acceptance. Production-equivalent capacity/soak measurement and approved fleet/tenant connection/ingress targets remain **C09.8**. Operational Level 2 remains **C07.10**; full current-main reconciliation and Level 3 remain **C08.5**. PR #602 remains draft, open and unmerged. Next canonical step is **C07.5 — Privacy retention/deletion schedules, legal holds and role-limited evidence access; required delivery records remain under the accountable retailer/app boundary.**


## 19. C07.5 repository qualification evidence (October 13, 2026)

**C07.5 — Privacy retention/deletion schedules, legal holds and role-limited evidence access; required delivery records remain under the accountable retailer/app boundary:** repository Level 1 COMPLETE at exact implementation `880ec8a21932d54d547af237818b053d6104444d`. [Certificate](qualification/C07.5-level1.json), [original runtime result and 138-file input manifest](qualification/C07.5-runtime-level1.json), [durable tests](qualification/C07.5-tests.log), [supply-chain evidence](qualification/C07.5-supply-chain.json) and [complete checksum-verified original evidence bundle](qualification/C07.5-evidence.zip) record run 38441676602 / job 115449562448: all 14 steps, 53 top-level tests and 30 subtests successful, zero required failures/skips/cancellations. The implementation checkpoint's pending status is superseded by this certificate; canonical requirements and numbering remain unchanged.

Actual law/source/period approval, deployed scoped IAM/case/owner mandates, backup/media deletion and the accountable retailer/app's required delivery records remain external C09/C10 acceptance. Primary SQL deletion does not certify physical-media/backup erasure. Backup/restore and privacy-receipt replay remain **C07.6 / C09.8**; operational Level 2 remains **C07.10** and current-main reconciliation/full Level 3 remains **C08.5**. PR #602 remains draft, open and unmerged. Next canonical step is **C07.6 — Backup/restore and disaster recovery with policy/publication consistency; stale backup must not reactivate a revoked policy.**


## Post-C08.6 consolidated outstanding-work handoff (2026-10-14)

**C08.6 repository qualification and main merge are complete** (PR #660; implementation `3f12c3b95db160b36f4bafb1491adea8dbd23ef1`, merge `612ada971b57084b8e7df8fb39f49384aa24d95c`). This supersedes historical progress notes that still describe PR #602 as the active unmerged release candidate; those older notes remain retained as historical evidence, not current status.

**All unfinished deployed/testnet, legal, identity, signing, consumer, recovery, independent security review and production acceptance work is now consolidated in [420COMPLIANCE-TESTNET-WORK-ROADMAP.md](420COMPLIANCE-TESTNET-WORK-ROADMAP.md).** The original canonical C09.1–C09.10 and C10.1–C10.8 requirements above remain unchanged, with the existing C08.3 external handoff and machine-readable ledger retained and linked. Five historical standalone Level 1 certificates (C06.5, C06.6, C06.7, C06.8, C07.6) remain `NOT_VERIFIED`; COMP-R02 reconciles the historical evidence recovery scope with separately identified, current-candidate Level 1 component replacement results. See [COMP-R02 replacement acceptance register](qualification/COMP-R02-replacement-acceptance.json). The original certificates were not recovered, retained Level 2 evidence was not relabeled, and full canonical exit and operational acceptance remain unverified. Repository-achievable remaining work stays within the remediation workstreams, including full C07.6 recovery; genuine deployed and independent approval work remains C09/C10. Independent C07.9 external security acceptance remains open for C09.9.

**Next canonical step: C09.1.** Production `ALLOW` is disabled until separately verified C10 legal/partner/operational release authority. Documentation-only handoff updates do not trigger repeat global Level 3 qualification.


## COMP-R03 — Executable runtime composition (December 23, 2026)

Repository runtime composition is qualified at production source `d8765540ca08380e06313c355ce8816f0cef4e6f` with supplemental test candidate `aeebcdf9b96160d6d257b675fe1b5d102a8d6e89`. [Acceptance register](qualification/COMP-R03-acceptance.json), [runtime and deployment contract](COMP-R03-RUNTIME.md), [original evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/7c9b4d47cdc243f8cfed21783ee14a76a8dcbe71/qualification/d8765540ca08380e06313c355ce8816f0cef4e6f/comp-r03), and [supplemental evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/1e32ff649aba5564264a855e08d15ba3e0593273/qualification/aeebcdf9b96160d6d257b675fe1b5d102a8d6e89/comp-r03-supplement) identify the exact source, 18 distinct passing top-level tests and 64 passing subtests, reproducible non-root scratch container, distinct TLS PostgreSQL primaries, authenticated fixture authorities, durable worker takeover and recovery-generation denial. The original failed attempts are retained; unchanged shared-boundary results and successful package rehearsal were not rerun after test-only supplementation.

The executable is now present; this is not deployed legal/partner/operational acceptance. C09.1 infrastructure provisioning, C09.3 real official-source/archive provider, C09.4 real signer, C09.5 actual issuer/consumer integration, C09.7 multi-instance deployed checks, C09.8 full physical recovery and C09.9 independent approvals remain OPEN. C10 remains entirely OPEN. COMP-R02 historical certificates remain NOT_VERIFIED; full C07.6 recovery is not certified. Next repository remediation: **COMP-R04 — official source ingestion, provenance and change intake**. Other outstanding repository remediation remains in its applicable workstreams; no operational deferral or release permission is inferred.


## COMP-R04 — Regulatory source ingestion and evidence lifecycle (December 23, 2026)

Controlled repository qualification completed at `c6f7a29f03327adb71b3a0bfbc9aa27c07b895a0`: 14 distinct top-level tests, 56 subtests, all 12 scoped source fixtures (ten exact registered discovery sources and two explicitly synthetic Indigenous/venue registrations). [Acceptance register](qualification/COMP-R04-acceptance.json), [source lifecycle contract](COMP-R04-SOURCE-LIFECYCLE.md) and [permanent evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/839712b2185c06920d2fb91097ddf2d53400184e/qualification/c6f7a29f03327adb71b3a0bfbc9aa27c07b895a0/comp-r04). The source pipeline verifies signed per-source evidence, raw digests, bounded extraction, externally witnessed append-only history, effective dates and contradictory evidence, durable review intake, restricted export and explicit AI proposal provenance. The prior failed attempts remain retained; unchanged C02 and transport boundary evidence was reused.

This does not approve current law or activate policy. Actual current-law collection, source-specific extraction for unsupported live formats, appointed issuers/reviewers, deployed immutable storage and live archive-provider integration remain C09.3 and relevant C09/C10 gates. COMP-R02 historical certificates and full C07.6 recovery remain unverified; no new operational release permission. After repository merge, the next remediation milestone is **COMP-R05 — Deterministic temporal and jurisdiction policy evaluation**.


## COMP-R05 — Deterministic temporal and jurisdiction policy evaluation (December 23, 2026)

Repository qualification completed at `1ba275fcf1e862dafd0ab0191bb2a2089e5386ee`: 26 distinct passing top-level tests and 135 passing subtests; zero required failures or skips. [Acceptance register](qualification/COMP-R05-acceptance.json), [policy engine contract](COMP-R05-POLICY-ENGINE.md) and [permanent original evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/8a0026056b1a8f1f0044f9f33d8a304975efe677/qualification/1ba275fcf1e862dafd0ab0191bb2a2089e5386ee/comp-r05). Initial 25/135 pass retained; the final targeted 14/87 pass replaced affected results and preserved 12/48 unaffected results. Signed scoped rules and fact snapshots bind source/review commitments, exact underlying runtime rule bytes and review digest, temporal history, typed evaluation and original publication fence. The configured runtime requires the assessment and independent history witness; encrypted exclusive local history supports deterministic replay. PostgreSQL publication races and bounded receipt expiry are qualified.

The explicit R05 runtime profile is qualified; legacy signed boolean-only paths and independent safety recovery remain separate. Controlled fixtures do not establish actual current law, approved carrier/payment arrangements, external operational authority or deployed immutable retention. C09/C10 remain OPEN, production authorization disabled, full C07.6 recovery and missing historical certificates unresolved. **COMP-R05 formally closed for controlled repository policy-engine and configured-runtime scope** (PR #1759; merge `609e542ea3a1773b6d2226a9ebfac04eacecd73b`; all 23 PR files verified on main). Next repository remediation milestone: **COMP-R06 — API, SDK and receipt hardening**.


## COMP-R06 — API, SDK and decision receipt hardening (December 23, 2026)

Controlled repository qualification completed at `5b1d75057283b468cc4160de2c80667b5bc7f980`: 33 Go top-level tests, 86 subtests and 17 Python tests, zero remaining required failures or skips. [Acceptance register](qualification/COMP-R06-acceptance.json), [interface contract](COMP-R06-INTERFACE-HARDENING.md), and [permanent original and retry evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/0e25f523141bfa030e6bcd6f64ff7225579b317e/qualification/5b1d75057283b468cc4160de2c80667b5bc7f980/comp-r06). The original qualification passed all Go cases and 11 Python cases; the corrected six-case retry passed without changing production source. The original failed fixture results remain retained. Mandatory recovery, scoped identities, exact JSON, bounded HTTPS and credential rotation, RM06/RM08 receipt bindings, PostgreSQL one-use challenge reservations and final authority checks are qualified in controlled repository scope. Informational evaluation explicitly cannot authorize execution.

Additive migration 10 requires runtime role rebinding; DOOBr consumer configuration versions require explicit approved origins and authority scope. Actual external issuer/managed signer, deployed clients, current-law legal approval, sustainable challenge retention and full recovery/backup replay remain open in applicable remediation and C09/C10 workstreams. Production authorization remains disabled. **COMP-R06 formally closed for controlled repository interface, SDK, receipt and consumer scope** (PR #1761; merge `a16296fe19b78b2c36337797c1775de1744ddde3`; all 31 PR files verified on main). Next repository remediation milestone: **COMP-R07 — Managed signing and independent reviewer identity**.

## COMP-R07 — Identity, reviewer authorization and managed signing (December 23, 2026)

Controlled repository qualification completed at `386d88b425628d90b0d202472aec2a0e16e55e61`: 31 distinct Go tests, 169 subtests, zero outstanding required failures or skips. [Acceptance register](qualification/COMP-R07-acceptance.json), [implementation contract](COMP-R07-IDENTITY-SIGNING.md) and [permanent evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/b91e009ec68b9db7d6f558b9ff32afe1fd578080/qualification/386d88b425628d90b0d202472aec2a0e16e55e61/comp-r07). Initial 26/167 and supplemental 18/165 passes retain 13/4 unaffected results; the initial workflow validation failure is retained separately (no jobs ran). The R03 runtime requires fresh scoped role/MFA/device/session/mandate assurance, independently signed reviewer and publisher approval, exact correction-specific approval and final durable lock recheck. Managed Ed25519 inventory rejects aliases, observed compromised-key resurrection and epoch rollback. Operator halt remains restrictive, correction cannot unhalt or rewrite old decisions.

Actual externally appointed reviewers/issuers, managed signing and environment inventories, independent durable revocation witness, deployed MFA/device issuer, legal and operational approval, recovery checkpoint/permit and full disaster recovery remain open under applicable C09/C10 and COMP-R11 gates. No production activation or release permission. **COMP-R07 formally closed for controlled repository identity, signing and correction scope** (PR #1762; merge `f199f16508cc25e7de540fc92dd027032c1a6a5b`; all 17 PR files verified by exact merge-tree equality to reviewed head). Next repository remediation milestone: **COMP-R08**.

## COMP-R08 — Canonical blockchain and service integration (December 23, 2026)

Controlled repository qualification at `f99528217823715217d2bb11bd09f419250ab0e4`: 15 distinct tests and 239 subtests, zero outstanding failures/skips. [Acceptance register](qualification/COMP-R08-acceptance.json), [service integration contract](COMP-R08-CANONICAL-INTEGRATION.md), [permanent evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/96b90ee4e3be33a9635afc118684c6c5bbfba2e2/qualification/f99528217823715217d2bb11bd09f419250ab0e4/comp-r08). Initial run failed one legacy shared-authority fixture and omitted the Location selector; corrected run passed all eight affected tests; seven unaffected tests retained. Canonical source closure inventory (61 files), four anchor addresses/ABIs/events, Registry-resolved Pay deployment package and Wallet authority commitments checked. C05.11 prohibits fabricating a new Compliance contract or direct chain interaction; local-chain transaction qualification not applicable. Independently signed provider evidence binds exact purpose, scope, service/version, manifest, key and request/evidence; no payment execution or governance override. Actual external provider-side integration, independent keys and real Registry/Identity chain state, current-law and deployed operational acceptance remain unverified under C09/C10. **COMP-R08 formally closed for controlled repository canonical service consuming-boundary scope** (PR #1763; merge `5d35fa52164f770f14e959fb13825e2825628b5c`; all 21 PR files verified unchanged in the merge). Production authorization remains disabled. Next repository remediation milestone: **COMP-R09**.

## COMP-R09 — DOOBr integrated lifecycle qualification (December 23, 2026)

Controlled repository qualification at `bfc4b5a9650ec281c0fc8167a4c5fead49eaf58d`: 9 distinct Go tests, 265 subtests and 3 actual integrated Python journeys; no outstanding failures or skips. [Acceptance register](qualification/COMP-R09-acceptance.json), [implementation contract](COMP-R09-DOOBR-LIFECYCLE.md), [permanent evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/4f5334d19e3fb3109213c3137f3b07ba9646fec8/qualification/bfc4b5a9650ec281c0fc8167a4c5fead49eaf58d/comp-r09). R03 mandates independently resolved and R08-signed lifecycle evidence for exact order, actor, role, scope, state, revision, receipt history, current retailer/carrier credentials, custody and policy publication, with stable post-signing recheck. Actual signed HTTPS receipts and restricted PostgreSQL execution qualify admission/eligibility through handover or independent refusal, secure return and reconciliation; concurrent commands, stale receipts, policy amendment, revoked credentials, incorrect scope, interruption and fresh process recovery are covered. RM06 historical evidence retained with affected paths requalified; RM08/RM15 historical evidence preserved without rerun. Four unaffected standalone results/19 subtests retained; workflow-definition failure retained separately (zero jobs). No regulated goods, external commercial approval, actual legal credential verification, production activation or full disaster-recovery certification. C09/C10 and applicable COMP-R11 gates remain open. **COMP-R09 formally closed for controlled repository DOOBr lifecycle scope (PR #1764; merge `866d046d4a1774f1b6a7a65acfa3011eb00d5191`; all 13 PR files verified unchanged from the reviewed head).** Next repository remediation milestone: **COMP-R10**. External legal, operational, provider and full disaster-recovery gates remain OPEN; no production activation.


## COMP-R10 — 420Travel, Maps, Location, Search and 420BnB policy consumption (December 23, 2026)

Controlled repository qualification at `f62ed30913e5efccd9967ea82f05992d1125b9ac`: 11 distinct Go tests, 46 Go subtests and 44 BnB Python tests, no unresolved failures/skips. [Acceptance register](qualification/COMP-R10-acceptance.json), [consumer contract](COMP-R10-CONSUMER-POLICY.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/1f1af802cd0c0fd0db9fc72b0d10515b5bd356d1/qualification/f62ed30913e5efccd9967ea82f05992d1125b9ac/comp-r10). Ten unaffected Go tests and 46 subtests inherited from initial scoped run 51449362283; R03 route allowlist corrected and final scoped runtime/BnB run 51450233711 passed. Workflow validation run 51450119383 executed zero jobs. Both original ZIPs and 17 internal member checksums independently verified. Reviewed Travel guidance and shared public Location/Maps projections suppress stale, geographically mismatched, prohibited or revoked evidence; signed Search/Location BnB discovery retracts withdrawn eligibility. BnB migration 034 binds property eligibility to current jurisdiction publication and Location proof; guest fences bind current authority and expiry at booking/acceptance/invoice/finality. No production policy activation, legal authorization or regulated transaction. COMP-R10 formally closed for controlled repository consumer-policy scope (PR #1765; merge `a9f17a9451494bfe3c5de07ebb7b7f9f77e52379`; all 46 PR files verified preserved from the reviewed head). Next repository remediation milestone: **COMP-R11**. External provider, legal, deployed consumer, live migration/reissuance, operational acceptance and full disaster-recovery gates remain OPEN; no production activation. C09/C10 remain open for external provider implementation/provisioning, independent legal review, deployed service configuration, live schema migration/reissuance and operational acceptance; full recovery remains COMP-R11/C09.8.


## COMP-R11 — PostgreSQL persistence and disaster recovery (December 23, 2026)

Controlled repository qualification at `76f1dcd97a10b6893a3b289970aa92944249c364`: 21 distinct race-enabled Go tests and 39 subtests, zero required failures/skips; 12 controlled acceptance criteria passed. [Acceptance register](qualification/COMP-R11-acceptance.json), [recovery contract](COMP-R11-POSTGRES-RECOVERY.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/8a41d9d712c95d13cd097a930993da3657e59248/qualification/76f1dcd97a10b6893a3b289970aa92944249c364/comp-r11). Initial run 51457065230 passed 20/39; two unaffected pure tests retained. Strict intermediate run 51458333366 passed 12/7 with four UTC scan representation regressions; eight unaffected strict results retained. Final run 51459026692 passed 11/18 and corrected all four regressions. Workflow validation run 51458234922 executed zero jobs. Three original ZIPs and 30 internal checksums verified; independent ZIP readback matched all three SHA-256 values. Eleven runtime migrations reconcile with four standalone historical checksums and independent authority schema. Dedicated pgx strict profile enforces TLS verification and SCRAM channel binding; root module unchanged. Actual isolated backup restoration replays three deletion tombstones and consumed challenges, preserves encrypted surviving evidence, quarantines unreconciled jobs/outbox and rejects stale authority, including 12 concurrent stale-generation writes. Independent signed backup/target/restore anchors and current permit are required; no distributed cross-database atomic commit is claimed. **COMP-R11 formally closed for controlled repository PostgreSQL persistence and recovery scope (PR #1766; merge `c50b88a0948ad03cc623a1522b0d6a45fcc0d03b`; all 31 PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R12**. Production authorization remains disabled. Live independent authority/storage, production credential and CA rotation, managed archive encryption, sustained external journal/challenge retention, failover/WAL/PITR and independently witnessed disaster recovery remain C09/C10 obligations.

## COMP-R12 — Browser interfaces (December 23, 2026)

[Acceptance register](qualification/COMP-R12-acceptance.json), [browser interface contract](COMP-R12-BROWSER-INTERFACES.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/e2889cc0490a0bc216ef1a4a07cbe06201f9b1cc/qualification/comp-r12). Controlled repository qualification at `dca9b419109112ad5f7afd6ff0f3795552aa73f3`: eight retained race-enabled Go tests plus the final packaged browser runtime; 60/60 browser-route-viewport combinations, 78/78 additional public page combinations, 12/12 browser role-security sets, two retained author/reviewer journeys and ten final functional journeys. Earlier failures retained as failures: initial browser run 51470420905, overflow run 51471993079, zero-job workflow validation 51472800428 and auditor fixture timestamp run 51472919298. Final run 51475184526 passed; archival-only run 51475511224 retained four original ZIPs and independently verified 31 internal and four outer checksums against remote Git. Author CAS, independent signed review, case-scoped redacted export with digest verification, fail-closed public guidance, private session expiry/revocation/logout/history and durable restrictive operator halt qualified in controlled fixtures. No production or legal authorization. **COMP-R12 formally closed for controlled repository browser-interface scope (PR #1767; merge `29b2f208c8d88e4250a480f914ea50d973d6204b`; all 30 PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R13**. C09.4 independently managed signing and external v2 verifier, C09.5 actual identity/role provisioning, C09.6 deployed clients, C09.7 live revocation/denial, C09.8 independent manual accessibility, capacity and full disaster recovery, C09.9 legal/security approval and all C10 gates remain OPEN. COMP-R13 through COMP-R16 remain assigned to their respective repository remediation steps.

## COMP-R13 — Security, privacy, concurrency and supply chain (December 23, 2026)

[Acceptance register](qualification/COMP-R13-acceptance.json), [security and supply-chain contract](COMP-R13-SECURITY-SUPPLY-CHAIN.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/95b7886610e77f355945a1ce9f63b0334d7f823d/qualification/comp-r13). Controlled repository qualification at `492eaee8feb8c4ac008e229343333cc32d4a5d22`: 40 distinct race-enabled Go tests, 34 unaffected passes retained and six corrective tests passed. Initial run 51479710412 retained as failure (38/39; distributed rate accounting 7 confirmed versus 8 debits). Corrective run 51483575618 passed all six; 160 attempts, eight confirmed and eight durable debits, 152 rejected, zero discrepancies. Uncertain COMMIT outcome denies execution and never refunds or retries the debit; distinct statement/transaction deadlines, distributed work and restrictive recovery reserve, bounded readiness and independent authorization preserved. Go 1.27.5 checksum, root/strict modules, govulncheck source and actual runtime/recovery binaries, pinned Actions, actual scratch image Grype scan and software inventory passed; unchanged browser tool npm audit retained. No vulnerabilities reported by applicable scans at qualification time. Archival-only run 51483703672 retained two original ZIPs, verified 62 internal checksums and two outer SHA-256 and Git blob readbacks. **COMP-R13 formally closed for controlled repository security, privacy, concurrency and supply-chain scope (PR #1768; merge `f02ae7431e834cf7e6c06fc9776ef8c8ca4e0cb8`; all 11 PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R14**. Independent C07.9/C09.9 security and legal review, approved actual source/identity/managed signing providers, deployed consumer security and revocation, manual accessibility, sustained production-equivalent capacity, independent recovery authority, live failover/WAL/PITR and witnessed disaster recovery, and all C10 gates remain OPEN. COMP-R14 through COMP-R16 remain assigned to their repository remediation steps. No production or policy authorization.

## COMP-R14 — Deployment packaging and operational readiness (December 23, 2026)

[Acceptance register](qualification/COMP-R14-acceptance.json), [deployment package and runbook](COMP-R14-DEPLOYMENT-PACKAGE.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/160ecc66ac76d1da2e1cc6c2b0dca082890c9c3c/qualification/comp-r14). Initial run 51499871556 retained as failure: seven race-enabled Go tests and two manifest tests passed, but staging checksum comparison failed. Packaging-only run 51500927570 passed identical staging checksums and hardened runtime/container lifecycle; its full server maintenance image failed scanning (184 high and nine critical package findings across 59 distinct high/critical CVEs). The runtime image and three Go binary scans had zero reported vulnerabilities. Maintenance-only run 51503483993 replaced the rejected image with the digest-pinned Alpine 3.24.4 PostgreSQL 16.16 client environment, verified exact unchanged binaries and signed APK closure, qualified native verify-full/SCRAM-PLUS backup/restore and downgrade rejection, and passed complete image scanning with zero matches and no exemptions. Release custody retains exact runtime from the packaging run and corrected maintenance from the final security run; no registry publication or repeated full combined package double-build at the final SHA is claimed. Archival-only runs 51501110739 and 51503629700 retained three original ZIPs, 56 internal checksums, three outer digests and eight Git parts with independent repository readback. **COMP-R14 formally closed for controlled repository deployment packaging and operational readiness scope (PR #1769; merge `34cb08aab466e6e046c4301e88205faf560ead53`; all 17 PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R15**. Render/Neon are candidate providers, not commissioned infrastructure. Approved registry publication, actual network/secret/storage enforcement, deployed external authorities and alert delivery, independent security/legal/operational acceptance, live failover/WAL/PITR and witnessed disaster recovery, and all C09/C10 release gates remain OPEN. COMP-R15 and COMP-R16 remain assigned to their repository remediation steps. No production or policy authorization.

## COMP-R15 — Unified end-to-end qualification (December 23, 2026)

[Acceptance register](qualification/COMP-R15-acceptance.json), [unified qualification contract](COMP-R15-UNIFIED-QUALIFICATION.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/93622f2dab97005d90d7420c43ea24e159c3afb8/qualification/comp-r15). Initial run 51507149128 retained as failure: the harness attempted to access C065ReviewConsole.Service through http.Handler and compilation failed before stage execution. Corrective run 51510708257 passed TestR15UnifiedSourceToAudit with the race detector and two separate certificate-verified PostgreSQL primaries; all fourteen continuous lifecycle stages passed, from controlled source acquisition through signed exact-version review, atomic publication, authenticated evaluation, actual DOOBr receipt verification, revocation, durable invalidation and acknowledgements, superseded receipt/replay denial, cold restart, authoritative state recovery and case-scoped audit export. No production authorization logic changed. Historical DOOBr RM15 evidence retained; unchanged consumer pins verified and current verifier directly exercised, without repeating the full RM15 harness. Archival-only run 51510834465 verified two original ZIPs, 25 internal checksums and fourteen stage digests, with independent remote Git readback. Original failure provenance retained. **COMP-R15 formally closed for controlled repository unified source-to-audit scope (PR #1770; merge `21a980e0ffc2e2d81025423e32f4a7d9fdb58b0f`; all eight PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R16**. Actual runtime handlers and current DOOBr receipt verifier were exercised in-process, not live external transport. Source and legal attestations, independent reviewer and managed signing, identity/service grants, independent checkpoint issuance and Notifications acknowledgement transport remain controlled external fixtures. Actual provider commissioning, live consumer integration, independent security/legal/operational acceptance, witnessed disaster recovery and C09/C10 gates remain OPEN. COMP-R16 remains the next repository remediation milestone. No production or policy authorization.

## COMP-R16 — Final repository freeze and programme closeout (December 24, 2026)

[Acceptance register](qualification/COMP-R16-acceptance.json), [final freeze contract](COMP-R16-FINAL-FREEZE.md), [permanent archive](https://github.com/abvhiael/420-integrated-v0.1/tree/28bd6e9cb8331bb587da21809501f49fb7cfe690/qualification/comp-r16). Exact qualified candidate `da1cb8c2adf8cc3b6b71f7241d5880cbad344cc5`, tree `998d33322c337c782d8e83a123fb8987b9a60602`. Corrective run 51523561465 passed final freeze; 15 prior milestones, 172 historical criteria, 17 original findings, 1042 explicit source pins, 561 historical C08 pins, 372 archive Git pins, 36 original ZIP files plus split release evidence independently verified. Original run 51518418038 freeze failure preserved; native physical recovery passed actual base backup, streamed WAL, named PITR, future/uncommitted state exclusion and stale-generation serving/write/replay denial. Physical job skipped in corrective run; executable inputs unchanged. Archive job 159233604296 verified three R16 ZIPs, 24 inner checksums, three outer SHA-256 digests and remote Git readback. Original C08.6 certificate preserved; five historical standalone certificates remain NOT_VERIFIED, not retroactively certified. No new whole-repository qualification claimed. 6 intervening unrelated main commits reconciled; exact qualified candidate and post-qualification integration commits distinguished.

**COMP-R16 and the COMP-R01–R16 pre-testnet remediation programme are formally closed for controlled repository scope (PR #1771; merge `90534a6c51bdd91405ea454ba8c9d6aef90b2993`; all ten PR files verified against the reviewed head and no qualified executable or qualification input changes).** Next canonical step: **C09.1 — approved infrastructure provisioning**. Repository-controlled local recovery evidence does not certify deployed physical recovery, full production RPO/RTO, independent legal/security acceptance, actual authority commissioning, live consumer integration or registry publication. All C09.1–C09.10 and C10.1–C10.8 remain OPEN. Next canonical step C09.1, approved infrastructure provisioning. No production authorization, policy activation or regulated activity permitted.
