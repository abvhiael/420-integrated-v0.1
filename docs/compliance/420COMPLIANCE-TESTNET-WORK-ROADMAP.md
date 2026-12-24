# 420Compliance — Outstanding testnet and external-acceptance work register

**Status: OPEN — not qualified or approved.** This is the consolidated post-C08.6 handoff, not a replacement for the canonical roadmap. All original step IDs C09.1–C09.10 and C10.1–C10.8 remain unchanged. No claims of approved legal interpretations, issuer credentials, deployed consumers, independently anchored recovery, or production authorization are made.

**Repository baseline:** C08.6 qualified implementation `3f12c3b95db160b36f4bafb1491adea8dbd23ef1`; closeout certificate `docs/compliance/qualification/C08.6-level3-closeout.json`; main merge commit `612ada971b57084b8e7df8fb39f49384aa24d95c` (PR #660). Read and preserve `docs/compliance/C08.3-EXTERNAL-AUTHORITY-TESTNET-HANDOFF.md`, `docs/compliance/qualification/C08.3-testnet-work-ledger.json`, and the canonical `docs/compliance/420COMPLIANCE-ROADMAP.md`. This register makes the remaining work executable and auditable without changing canonical requirements.

## 1. Canonical C09 — Deployed testnet qualification

| Canonical step | Outstanding work and required proof | Owner/dependency | Exit disposition |
| --- | --- | --- | --- |
| **C09.1** | Provision isolated production-equivalent Compliance API/evaluators/workers, real PostgreSQL and storage, secrets and pinned-TLS workload identities, approved testnet KMS/HSM signers, independently operated recovery/immutable evidence store, observability, MFA reviewer/operator identities, network policy, RBAC, backups and operator controls. Do not use ephemeral Travel staging as independent recovery authority. | Infrastructure/security/operator approvals; Identity and managed signer providers | OPEN: inventory resource IDs, environment/network identities, signed access matrix, config digests, deployed SHA, recovery-domain separation and independent owners |
| **C09.2** | Deploy only approved adapters/contracts; record addresses, bytecode/code hashes, ABI, canonical registry resolution, frozen-address comparison and deployment transactions. If no contract applies, record evidenced not-applicable decision. | Genesis/Registry/Chain deployment authority | OPEN |
| **C09.3** | Real official federal, BC, Vancouver, applicable Indigenous/licensing and jurisdiction sources with authorized acquisition; store provenance, effective periods, issuer, immutable hashes, changes/conflicts and review queue. Resolve federal product/packaging/equivalency/promotions/payment and BC/Vancouver licensing/delivery-class issues against actual text. | Qualified independent legal reviewer, source operators | OPEN: local source fixtures alone are insufficient |
| **C09.4** | Test managed signing/publishing/rollback, scheduled publication, signer expiry/rotation/revocation, two-person ceremony, instance/consumer generation consistency and immutable anti-rollback checkpoint. | Managed signing/KMS, isolated recovery authority | OPEN |
| **C09.5** | Wire real authorized Identity/Verify/Registry/Location/Notifications, optional Oracle where applicable, issuer/retailer/carrier licence authority and revocation feeds; independently verify account/workload role scope, credential expiry and tenant/region boundary. | External provider accounts, issuer approvals, consumer teams | OPEN: missing integrations must be explicit blockers |
| **C09.6** | Deploy real networked DOOBr/420Travel clients/SDKs and Compliance gateways; run simulated orders and informational Travel journeys across actual deployed browsers/mobile clients, signed change notification, persistent ACKs, multiple replicas and deny/unknown behavior. No regulated deliveries. | DOOBr, Travel, SDK, accessibility and partner test actors | OPEN |
| **C09.7** | Adversarial live multi-instance revocation/staleness/clock skew, source tampering, cross-tenant access, outages/partitions, credential compromise, backup rollback, concurrent checkpoint writers, promotion/recovery, deletion-tombstone replay and missing-authority fail-closed enforcement. | Independent assessor, operators, consumers | OPEN |
| **C09.8** | Production-equivalent capacity, full-duration soak, rate limits, ingress targets, durable true PostgreSQL backup/WAL/PITR restore with measured approved RPO/RTO, privacy/erasure/legal holds, access logging, operator/incident drills, manual independent accessibility and client recovery. | Infra, privacy, DR, independent accessibility and operations | OPEN |
| **C09.9** | Independent security review and qualified jurisdiction/carrier/legal-policy approval with named authorized reviewers, source-to-rule traceability, negative/stale tests, signed exact policy digest, unresolved findings register and remediation/retest. C07.9 independent assessment was not completed by repository fixtures. | Independent qualified security/legal reviewers | OPEN: no implied approval |
| **C09.10** | Testnet phase certificate: exact deployed code/SDK/ABI/chain/env/config/policy SHA, provider identity, artifact checksums, signed review outcomes, workflow/deployment/test logs, remaining blocked C10 gates and explicit deny-first release posture. | Audit owner and independent gatekeepers | OPEN |

## 2. Cross-cutting unfinished work, anchored to unchanged C09/C10 steps

| Workstream / source | Unfinished proof | Primary C09 steps | Follow-on C10 |
| --- | --- | --- | --- |
| **LEGAL / federal, BC, Vancouver and applicable Indigenous authority** | Actual primary-source text, qualified independently signed legal opinion and changing-law review; genuine retailer/carrier/DOOBr operating classifications and lawful payment routing | C09.3, C09.5, C09.9 | C10.1, C10.2, C10.4, C10.7 |
| **IDENTITY & MANAGED SIGNING** | Approved reviewer/operator identities, MFA/WebAuthn, independently scoped workload identity, real KMS keys, revocation, rotation and two-person publication | C09.1, C09.4, C09.5, C09.7 | C10.1, C10.3, C10.7 |
| **CONSUMERS / DOOBr, Travel and SDKs** | Deployed services/clients, end-to-end consumer receipts and persistent ACK, propagation timing, stale/revoked decisions, independent manual accessibility | C09.1, C09.5–C09.8 | C10.2, C10.6, C10.7 |
| **RECOVERY / C07.6** | Dedicated external immutable/WORM high-water generation authority, TLS/RBAC/KMS, disaster domain separation, crash/replay fencing, real base-backup+WAL PITR, retained deletion/hold state and measured incident drills | C09.1, C09.4, C09.7–C09.9 | C10.3, C10.6, C10.7 |
| **INDEPENDENT SECURITY / C07.9** | Qualified external assessor and approval after remediation; local threat-model/verifier evidence does not substitute | C09.7, C09.9 | C10.3, C10.7 |
| **HISTORICAL STANDALONE EVIDENCE / COMP-R02** | Historical provenance search and current-candidate scoped replacement qualification completed; original five Level 1 certificates remain `NOT_VERIFIED`. [Replacement register](qualification/COMP-R02-replacement-acceptance.json) records distinct passing component evidence and unresolved full canonical exits. C06.9/C07.10 Level 2 remains integration evidence only. | Historical recovery scope reconciled; live scenarios C09.6, C09.7, C09.9 remain OPEN | C10.1, C10.7 |

**Important boundary:** COMP-R02 resolves historical evidence recovery through a documented search and targeted current-candidate replacement qualification. It does not certify missing original results, grant operational authority, or complete full disaster recovery. Remaining repository implementation and local qualification (including full recovery orchestration and physical WAL/PITR drills) remain explicit remediation obligations in the [replacement register](qualification/COMP-R02-replacement-acceptance.json); independently operated infrastructure, human approvals and deployed acceptance remain C09/C10.

## 3. Canonical C10 — production/operational acceptance (all OPEN)

- **C10.1:** Revalidate official sources, policy digests, qualified reviewer mandate, licence evidence and legal applicability at release.
- **C10.2:** Verify actual DOOBr retailer/courier agreements, licences, insurance, payment, privacy, delivery record ownership and partner acceptance.
- **C10.3:** Explicitly approve production release artifacts/config, separate production identity and non-exportable signer authority, deployment refs, incidents and support.
- **C10.4:** Publish separately reviewed public guidance where allowed; leave transactional regions disabled without their own approvals.
- **C10.5:** Run scoped production shadow evaluation and independently approved canary; shadow never confers authority.
- **C10.6:** Validate actual production DOOBr stage enforcement, Travel informational limitation, expiry, cross-region revocation and incident response.
- **C10.7:** Signed go/no-go by qualified independent authorities; scope by region, actor and action. Preserve DOOBr's independent audit gates.
- **C10.8:** Post-launch incident drills, lawful-change SLAs, coverage review and controlled expansion.

## 4. Acceptance packets and operation rules

For each unfinished item record `step / owner / issuer or legal authority / environment / scope / exact code and policy digest / configuration / source-effective interval / adverse and positive tests / deployment and CI run IDs / artifact SHA-256 / assessor sign-off / outstanding risks / disposition`. Status progresses `OPEN → VERIFIED` only on demonstrable external evidence, with `REJECTED/BLOCKED` where applicable. No secrets or personal credentials in Git.

**No silent skips, no invented providers, no production ALLOW**. Missing, revoked, stale, unlicensed, unavailable or unreviewed mandatory authority yields `UNKNOWN`, `DENY` or `REVIEW_REQUIRED` per existing policy. A successful repo build, testnet pass or simulated order is not regulatory authorization.

## 5. Next work item

Start **C09.1** from the canonical roadmap when approved infrastructure accounts/owners are available. Complete its targeted Level 1 qualification. Keep unrelated global Solidity/Genesis/Integrated/Docs reruns out of ordinary C09 steps unless the actual change or canonical gate requires them. C09.10 is the deployed-testnet phase closeout. C10 is independent production acceptance.


## COMP-R03 repository runtime handoff

The canonical executable and local deployment package now exist and passed their repository qualification. See [COMP-R03 acceptance](qualification/COMP-R03-acceptance.json) and [operational configuration contract](COMP-R03-RUNTIME.md). C09/C10 remain open: independently operated authority broker, managed signing and reviewer grants, real source/archive and notification providers, separate protected recovery infrastructure, deployed consumer acceptance and regulatory approvals must be provided and qualified. The disposable local providers and PostgreSQL clusters certify software composition only, not those external authorities. Remaining repository remediation, including COMP-R04 through COMP-R16, is not moved into testnet solely because this runtime exists.


## COMP-R04 controlled source lifecycle handoff

The source preparation pipeline is qualified against controlled fixtures only. See [COMP-R04 acceptance](qualification/COMP-R04-acceptance.json) and [source lifecycle contract](COMP-R04-SOURCE-LIFECYCLE.md). C09.3 remains OPEN for real federal/BC/Vancouver, applicable Indigenous and venue-specific current-law sources; independently appointed and scoped evidence authorities, approved publisher terms, source-specific parser qualification for live formats, externally retained head witness and deployed immutable archive are not supplied by local fixtures. No AI or automated source collection can authorize policy; all C09/C10 approval and production gates remain OPEN.


## COMP-R05 controlled policy-engine handoff

[Acceptance register](qualification/COMP-R05-acceptance.json) and [policy engine contract](COMP-R05-POLICY-ENGINE.md) record deterministic repository qualification of the configured R05 policy path, including publication races, exact signed fact binding and encrypted historical replay. Actual official legal source review, independently appointed issuers and reviewers, carrier/retailer/payment approval, deployed runtime/profile and externally witnessed immutable retention remain C09/C10 requirements. All external gates remain OPEN; no production release is inferred. Remaining repository remediation COMP-R06 through COMP-R16 stays in its respective workstreams.

COMP-R05 was merged in PR #1759 (`609e542ea3a1773b6d2226a9ebfac04eacecd73b`) and formally closed for controlled repository scope. The operational and production acceptance gates above remain unchanged.


## COMP-R06 controlled interface and receipt handoff

[Acceptance register](qualification/COMP-R06-acceptance.json) and [interface contract](COMP-R06-INTERFACE-HARDENING.md) certify only controlled repository interface, SDK, receipt and consumer qualification. C09.5 scoped live service issuers and credential rotation, C09.4 independently managed signing, C09.6 deployed consumer configuration, C09.7 deployed cross-instance denial and revocation, and C09.8 capacity/recovery and restored replay history remain OPEN. Repository-achievable COMP-R07 through COMP-R16 obligations remain in their respective remediation steps; no release permission is inferred.

COMP-R06 was merged in PR #1761 (`a16296fe19b78b2c36337797c1775de1744ddde3`) and formally closed for controlled repository scope. All operational, legal, production and full disaster-recovery gates remain open as described above.

## COMP-R07 controlled identity, signing and correction handoff

[Acceptance register](qualification/COMP-R07-acceptance.json) and [implementation contract](COMP-R07-IDENTITY-SIGNING.md) qualify only controlled repository identity, role separation, managed signing and correction composition. C09.4 actual managed signing, isolated environment key inventories and durable revocation witness; C09.5 independent issuers, actual human mandates and MFA/device assurance; C09.7 deployed multi-instance expiry/revocation/denial; C09.8 full recovery and independently authorized release; C09.9 legal/security approvals and all C10 production gates remain OPEN. No operator, administrator, Wallet holder, governance actor or AI may override a denial. Repository-achievable COMP-R08 through COMP-R16 remain assigned to their respective remediation steps. COMP-R07 was merged in PR #1762 (`f199f16508cc25e7de540fc92dd027032c1a6a5b`) and formally closed for controlled repository scope. All operational, legal, production and full disaster-recovery gates remain OPEN.

## COMP-R08 controlled canonical service integration handoff

[Acceptance register](qualification/COMP-R08-acceptance.json) and [integration contract](COMP-R08-CANONICAL-INTEGRATION.md) certify controlled Compliance consumption of independently signed Identity, Verify, Registry, Location, Wallet, Pay and Notifications evidence, with governance excluded from regulatory authority. C09.5 external service endpoint and issuer provisioning, independent Registry/Identity current chain-state and version proof, canonical provider credential and Wallet consent checks; C09.4 independent managed keys; C09.6 deployed consumer configurations; C09.7 real multi-instance denial/revocation and notification acknowledgements; C09.9 legal/security review; all C10 gates remain OPEN. No new Compliance contract or address; no chain execution authority. Remaining COMP-R09 through COMP-R16 repository remediation stays assigned to its respective steps. COMP-R08 was merged in PR #1763 (`5d35fa52164f770f14e959fb13825e2825628b5c`) and formally closed for controlled repository consuming-boundary scope. All external operational, legal, production and full disaster-recovery gates remain OPEN.

## COMP-R09 controlled DOOBr lifecycle handoff

[Acceptance register](qualification/COMP-R09-acceptance.json) and [implementation contract](COMP-R09-DOOBR-LIFECYCLE.md) record controlled exact-state lifecycle evidence binding, receipt-time revalidation, signed HTTPS and isolated PostgreSQL consumer qualification, including cold-process secure-return recovery. Actual provider endpoints/independent signing and identity/partner/custody authorization remain C09.4/C09.5 obligations; deployed consumers C09.6, live denial/revocation C09.7, full restored-history recovery C09.8 and COMP-R11, legal/security review C09.9, and C10 operational acceptance remain OPEN. No regulated testing or production authorization. Repository-achievable COMP-R10 through COMP-R16 remain in their own steps. COMP-R09 formally closed for controlled repository DOOBr lifecycle scope (PR #1764; merge `866d046d4a1774f1b6a7a65acfa3011eb00d5191`; all 13 PR files verified unchanged from the reviewed head). Next repository remediation milestone: **COMP-R10**. External legal, operational, provider and full disaster-recovery gates remain OPEN; no production activation.


## COMP-R10 controlled consumer-policy handoff

[Acceptance register](qualification/COMP-R10-acceptance.json) and [consumer contract](COMP-R10-CONSUMER-POLICY.md) record controlled Travel, shared Maps/Location projection, Search/Location BnB discovery and independent BnB eligibility/guest authority qualification. C09.3 actual current-law review; C09.4/C09.5 independent signatures, provider implementation and credential provisioning; C09.6 deployed consumer configurations and schema 034 migration with reissued current approvals; C09.7 live invalidation/expiry/denial and C09.8 full recovery; C09.9 independent legal/security approval and all C10 gates remain OPEN. Public informational guidance cannot grant booking, purchase, cannabis delivery or regulated transaction authority. No production authorization. COMP-R10 formally closed for controlled repository consumer-policy scope (PR #1765; merge `a9f17a9451494bfe3c5de07ebb7b7f9f77e52379`; all 46 PR files verified preserved from the reviewed head). Next repository remediation milestone: **COMP-R11**. External provider, legal, deployed consumer, live migration/reissuance, operational acceptance and full disaster-recovery gates remain OPEN; no production activation. Repository scope closed; COMP-R11 through COMP-R16 remain assigned to their respective steps.


## COMP-R11 controlled PostgreSQL and recovery handoff

[Acceptance register](qualification/COMP-R11-acceptance.json) and [recovery contract](COMP-R11-POSTGRES-RECOVERY.md) record controlled migration, role isolation, encrypted persistence, verified TLS/SCRAM channel binding, concurrent fencing, and actual isolated logical recovery. C09.4 managed keys, credentials and certificates; C09.8 independently operated nonrollbackable authority and recovery storage, sustained external challenge/journal retention, managed archive encryption, live failover/WAL/PITR and witnessed recovery; C09.9 independent legal/security acceptance and all C10 gates remain OPEN. **COMP-R11 formally closed for controlled repository PostgreSQL persistence and recovery scope (PR #1766; merge `c50b88a0948ad03cc623a1522b0d6a45fcc0d03b`; all 31 PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R12**. Repository scope closed; COMP-R12 through COMP-R16 remain assigned to their respective steps. No production authorization.

## COMP-R12 controlled browser-interface handoff

[Acceptance register](qualification/COMP-R12-acceptance.json), [browser interface contract](COMP-R12-BROWSER-INTERFACES.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/e2889cc0490a0bc216ef1a4a07cbe06201f9b1cc/qualification/comp-r12). **COMP-R12 formally closed for controlled repository browser-interface scope (PR #1767; merge `29b2f208c8d88e4250a480f914ea50d973d6204b`; all 30 PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R13**. C09.4 independently managed signing and external v2 verifier, C09.5 actual identity/role provisioning, C09.6 deployed clients, C09.7 live revocation/denial, C09.8 independent manual accessibility, capacity and full disaster recovery, C09.9 legal/security approval and all C10 gates remain OPEN. COMP-R13 through COMP-R16 remain assigned to their respective repository remediation steps. No production activation.

## COMP-R13 controlled security and supply-chain handoff

[Acceptance register](qualification/COMP-R13-acceptance.json), [security and supply-chain contract](COMP-R13-SECURITY-SUPPLY-CHAIN.md), [permanent original archives](https://github.com/abvhiael/420-integrated-v0.1/tree/95b7886610e77f355945a1ce9f63b0334d7f823d/qualification/comp-r13). **COMP-R13 formally closed for controlled repository security, privacy, concurrency and supply-chain scope (PR #1768; merge `f02ae7431e834cf7e6c06fc9776ef8c8ca4e0cb8`; all 11 PR files verified preserved from the reviewed head).** Next repository remediation milestone: **COMP-R14**. Independent C07.9/C09.9 security and legal review, approved actual source/identity/managed signing providers, deployed consumer security and revocation, manual accessibility, sustained production-equivalent capacity, independent recovery authority, live failover/WAL/PITR and witnessed disaster recovery, and all C10 gates remain OPEN. COMP-R14 through COMP-R16 remain assigned to their repository remediation steps. No production or policy authorization.
