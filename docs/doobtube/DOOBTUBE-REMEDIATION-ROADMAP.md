# DoobTube pre-testnet remediation roadmap

Preserves DOOBTUBE-0–11 historical qualification and DOOBTUBE-12/13 live gates. No new protocol authority or financial scope is adopted by this programme. Each milestone requires implementation, exact-source affected qualification, durable evidence, acceptance and merge. No unrelated CI; evidence-only edits must not trigger runtime tests.

| Milestone | Scope | Gate |
|---|---|---|
| DT-R01 | Baseline, inventory and historical reconciliation | CLOSED — STATIC QUALIFIED, ARCHIVED AND MERGED; HISTORICAL RAW ARTIFACTS UNAVAILABLE |
| DT-R02 | Contracts, ABIs and authority | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R03 | Native dependency and transport | CLOSED — REPOSITORY TRANSPORT QUALIFIED, ARCHIVED AND MERGED |
| DT-R04 | 420ID, Wallet and authentication | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R05 | Deployable backend | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R06 | Persistence and durable jobs | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R07 | Indexing and finality | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R08 | Storage and uploads | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R09 | Media processing and Compute | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R10 | Publication and playback | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R11 | Livestreaming | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R12 | Channels and subscriptions | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R13 | Rights and moderation | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R14 | Deletion, retention and export | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R15 | Ecosystem interoperability | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R16 | Website and browser qualification | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R17 | Security and supply chain | CLOSED — REPOSITORY QUALIFIED, ARCHIVED AND MERGED |
| DT-R18 | Resilience and performance | NEXT — ACTIVE MILESTONE |
| DT-R19 | Deployment reconciliation | NOT STARTED |
| DT-R20 | Final pre-testnet freeze | NOT STARTED |

DOOBTUBE-12 retains real public-testnet evidence. DOOBTUBE-13 remains Genesis/production acceptance. Do not promote local or simulated evidence to live readiness.

DT-R01 integration: `70a9f7a8438f83602b0ecb571fbedc1733d789ed`. Closure recorded in the acceptance register. DT-R02 and DT-R03 integration: `920de3c5a2a76bcf6b77b34389ef595c64142cfd`. Both repository milestones are formally closed; live canonical service/issuer, deployed contract identity, session gateway and release gates remain open. DT-R04 and DT-R05 integrated at `019ce55f27d727d35564b7febecb0c7a7c6f04a8`. Both are formally closed at repository scope, with 49 and 43 passing tests respectively; container build and Compose validation passed. Live canonical owner/issuer deployment and release gates remain open. DT-R06 integrated at `326066fd07192a5532fee8a4d6afa42f45fcca99` and is formally closed at repository scope: 64 distinct passing tests, prior exact candidate container build and Compose validation, and three verified original evidence archives. Live database and owner-specific adapter provisioning remain release gates. DT-R07 integrated at `6b688c04cfdc2ad9c0b5824c5fae6306990f33e8` and is formally closed at repository scope: 80 distinct passing tests, owner executable built, five original evidence archives independently verified. DT-F28 remains open for authentic historical owner producer/data, credentials and ingress; no live readiness claim. DT-R08 integrated at `ce2e4385321f5061fede9dd7a9aa9887f90e831e` and is formally closed at repository scope: 38 distinct passing tests, web structural checks and build, five independently verified original evidence archives. DT-F30 remains open for live owner composition, canonical wallet placements, provider credentials, ingress and scheduler activation; no live readiness claim. DT-R09 is active.

DT-R09 checkpoint: 15 codec profiles, real scanner, 14 node/lease tests, derivative/custody/Compute fixture and six resource-bound subcases passed; twelve original archives retained. DT-F31 tracks remaining executable and canonical contract qualification; no merge or live acceptance claimed. See `DT-R09-ACCEPTANCE.json`.

DT-R09 integrated at `172cbde9ed17f116138b4abb671a3a97b92e964a` and formally closed at repository scope: 15 original verified archives, owner executable build, actual Media finalized result on Anvil, real canonical Compute funding composition and 17 passing Solidity tests; 15 codec profiles, ClamAV, resource bounds and custody evidence retained. DT-F31 remains a live deployment gate only. DT-R10 is active.

DT-R10 integrated at `15b89a80fda551e38537d342fda230dccb45421c` and formally closed at repository scope. Provider-backed publication and finalized-result checks, scoped owner visibility and current Rights/Storage, four Python relay/feed tests, scoped gateway and two Node locator tests, three real browser engines under constrained delivery; eleven original archives verified. Adaptive streams and caption/transcript presentation are unavailable from the owner contract. Live owner activation and physical deletion/export remain gated. DT-R11 is active.

DT-R11 integrated at `dfd4fe13e97da533d4287843c3bdc34886a1c45f` and formally closed at repository scope. Actual local canonical stream registry, owner HTTP lifecycle/recovery, scanner, isolated codec, authenticated relay, capacity limits, public discovery and Chrome capture/viewer passed; four original ZIPs verified and archived. Only delayed segmented webm-clip-v1 is supported. External encoder and archival recording are not adopted or advertised; actual owner activation and canonical live records remain release gates. DT-R12 is active.

DT-R12 integrated at `995542ce3747fd098e242bf00bf1ecc8800f6b0c` and formally closed at repository scope. Media owner channel and authenticated private library, canonical Search relay with current visibility, Notifications-owned durable consent and in-app availability, persisted preferences, actual SmokeSignals typed share consumption and two Chromium browser flows qualified; seven original evidence archives verified. Live service admissions, endpoints, credentials, current canonical records and ingress remain release prerequisites; no push/email/device delivery claim. DT-R13 is active.

DT-R13 integrated at `e8cb9fd56996fe5ca51329af26476439f60df50a` and formally closed at repository scope. Actual local canonical Rights ownership/provenance/licence/revocation, provider-backed report/review/appeal and publication enforcement, independent moderator admission, current Search/feed/playback visibility and corrected Chromium report/review qualified; five original ZIPs verified. Live owner/moderator/issuer/Search configuration, authentic Rights records and trusted age assurance remain release prerequisites. DT-R14 is active.

DT-R14 integrated at `c0e2aaf2cc4a241acf40bc6ad447fe8b2d0b7e9a` and formally closed at repository scope. Authenticated durable deletion, immediate withdrawal and playback invalidation, private metadata/provenance export, retention holds, actual local provider retirement of original and three derivative placements, restart/replay and worker fencing, and browser controls qualified. Four original ZIPs archived and verified. Live owner scheduler and exact provider/canonical release composition, independent retention of unknown crash artifacts and backups remain release prerequisites. No live deletion or deployment claim. DT-R15 is active.

DT-R14 supplemental owner lifecycle: `storage.RunVideoPublicationOwner` binds secure publication and scoped-upload ingress to the trusted retirement scheduler and common cancellation lifetime. Actual provider-backed startup/restart retirement passed run `52789068736` at `dab52764dbdf3ca6b52aaac1342010a70f94714d`; fifth original ZIP independently verified and archived in `qualification/doobtube-dt-r14/OWNER-LIFECYCLE-RECEIPT.json`. Existing DT-R14 closure remains valid; live provider bindings and ingress activation remain deployment gates. DT-R15 remains active.

DT-R15 integrated at `a097cade63a3ab03b37b2a6d3864579345e57658` and formally closed at repository scope. Canonical direct watch links, exact public Media/SmokeSignals reference, PostgreSQL reference and reward isolation, common 420ID presentation and consent-bound in-app notice destinations qualified. Two verified original ZIPs archived. V1 adoption/deferment explicitly recorded; no direct Messenger, Attention/Cannaseur or creator monetization authority added. Live service activation remains a deployment gate. DT-R16 is active.

DT-R16 integrated at `96d02232c5ee3be4a94a657e06773955b9db9b88` and formally closed at repository scope. Three real browser engines, responsive layouts, keyboard/automated accessibility, bounded owner library, upload recovery, owner data export/deletion and real playback/local captions qualified; final WebKit 1.57.0 isolated owner qualification passed run `52813299691`. Fifteen verified original ZIPs retained. Canonical publisher/live captions and full manual assistive-technology certification are not claimed; live owner provisioning remains a release gate. DT-R17 is active.

DT-R17 integrated in PRs #1926 and #1927, final merge `949b3a97fffd607fd9e88e64eeb53822828f8c52`, and formally closed at repository scope. All 17 original evidence archives independently verified; three browser engines, gateway origin/CSRF and account transitions, shared abuse admission, owner metadata/thumbnail handling and non-adopted webhook inventory, scoped static and supply-chain analysis qualified. Live owner materialization, egress, scanner, image SBOM, patched deployed toolchain and operational evidence remain release gates. Permanent receipt `qualification/doobtube-dt-r17-merge-receipt.json`. DT-R18 is active; implementation not yet commenced.
