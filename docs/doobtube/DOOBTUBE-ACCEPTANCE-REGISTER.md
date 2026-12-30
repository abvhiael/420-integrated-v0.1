# DT-R01 acceptance register

Baseline `aba59602b870803858769718884b5fa8c9713a80`. Status: CLOSED — static baseline scope; qualified, archived and merged; historical raw artifact recovery unavailable. No runtime or live qualification claimed.

| Requirement | Evidence | Status |
|---|---|---|
| Pin main | exact Git commit and app tree in baseline inventory | VERIFIED |
| Historical records | 12 Git blob identities, original run IDs | RECORDS VERIFIED; RAW ARTIFACTS BLOCKED (404) |
| Historical merge | PR #553 merged; qualified SHA ancestor of merge; merge ancestor of baseline | VERIFIED |
| File inventory | complete nontruncated app Git tree | VERIFIED |
| Function/import/reverse inventory | executable AST generator under scripts/doobtube | PASS: runs 52458771126 and 52460183906; 31 Go references plus Media API parsed; 148 AST references and 18 upstream routes |
| Orphan/redundancy/reachability | 15 no-incoming modules classified; incomplete wiring distinguished from dead code; dynamic reachability not proved | STATIC REVIEW COMPLETE; runtime proof deferred |
| Catalogue reconciliation | Decision 1, owner-authorized Decision 2, canonical Media consumer registry, 420ID account-only catalogue | VERIFIED |
| Findings and roadmap | companion registers | RECORDED |
| CI | path filters and Level 2 scheduling validated on exact candidate; direct non-force integration used to avoid unrelated shared workflow self-trigger | PASS STATIC; INTEGRATED |
| Cloudflare | three independently verified failed check receipts, one skipped, separate register | VERIFIED HISTORICAL; current status unknown |

No repository-wide test or deployment was requested for this inventory milestone. Preserve historical success claims as historical, not current results.

Archive: `qualification/doobtube-dt-r01/`, commit `1693631f6761248a7542bafe3791cc60352218dd`; archive run 52459269410. Original ZIP and extracted file blob hashes independently match. No raw historical run artifacts were recovered.

Supplement: run 52460183906 passed on `86e27930eb640c857bc9b9291b59cfdd55d48533`; evidence commit `03a8e523cff7dfd254b9558ba30c3374441d7fb1`. All original archive checksum entries verified, including restored job.log. Go evidence digest 5217ceac5045929ceecfa2445697893ff68bba0ba097f91b83e69ac4d13c9655. No runtime suite was dispatched. User-authorized direct non-force merge completed; no PR was opened and the shared Resource workflow self-trigger was avoided. Future PRs modifying shared workflows still require affected-scope preflight. Historical raw artifacts remain explicitly unavailable, not passed anew.

## Final closure — 2026-12-29

- Merge commit: `70a9f7a8438f83602b0ecb571fbedc1733d789ed`.
- Qualified branch parent: `e9b83ec345b0e366e481d1a65d9246a8c6781666`; prior main parent: `ef07b71d574ca756baffd2e0c9a74f7d94eed917`.
- All 28 candidate file paths, dispositions and Git blob identities verified in the merge delta. Six intervening main commits are unrelated artwork changes and preserved.
- User authorized merge and closure. Direct non-force update accepted by GitHub; main readback verified. No PR, no protection changes, no new runtime qualification. Historical raw artifact recovery remains unavailable and is not fabricated.
- DT-R01 CLOSED for static baseline and inventory scope. No testnet or release authorization. DT-R02 is next.

## DT-R02 and DT-R03 repository qualification

DT-R02 acceptance is retained in `DT-R02-ACCEPTANCE.json`; DT-R03 acceptance is retained in `DT-R03-ACCEPTANCE.json`. Both are repository-qualified, archived and merged; see the final closure record below. DT-R03: 33 distinct Python, 9 JavaScript and 6 Go test cases passed across exact source candidates, 48 distinct tests total. Signed-discovery verification and actual authenticated Media handler transport are qualified locally; live issuer, service identity and production authorization are not claimed. See `qualification/doobtube-dt-r03/RECEIPT.json` and the original ZIPs. No new deployment or broad qualification was authorized.

## DT-R02 / DT-R03 final closure — 2026-12-29

- Merge: `920de3c5a2a76bcf6b77b34389ef595c64142cfd`; prior main `a8c068f96fc08051c5b54e9b97e77d6cede0158b`; qualified branch parent `d40cfd094e1e219e8dc9ca976de73fcb40fd4aee`. Both qualified milestones are ancestors of main. No intervening main changes overlapped the qualified delta.
- Exact DoobTube application, Media API and both qualification archive trees verified. All 14 original ZIP Git blob identities match retained verification (8 DT-R02; 6 DT-R03).
- Retained qualification: DT-R02 55 passing tests; DT-R03 48 distinct passing tests; no current failures. Counts are per milestone and not a deduplicated aggregate. No new tests required for this integration.
- Integration-only fixture rename: `scripts/doobtube/native_media_transport_test.go.txt` preserves the identical tested blob, avoids mixed Go package discovery and can be copied to `media/api/doobtube_native_transport_test.go` for future focused qualification. Historical workflow evidence retains its original source revision and path.
- Direct non-force two-parent merge accepted by GitHub. Main reported unprotected; no protection changes, no PR or manual dispatch. Exact-source qualification is retained without redundant CI or deployment.
- DT-R02 and DT-R03 CLOSED at repository scope. Live canonical Registry publication/issuer, deployed contract and service identity, Wallet session gateway, deployable backend and public-testnet/production gates remain outstanding. No live readiness claim.
- Next: DT-R04 — 420ID, Wallet and authenticated session authority.

Permanent integration receipt: `qualification/doobtube-dt-r02-r03-merge-receipt.json`.

## DT-R04 repository qualification — 2026-12-29

Exact final source `c499e10503749e998026f75387edc52aa51942bd`. 49 distinct passing tests: 23 Python, 13 browser-unit, 13 Go; app-gateway command compiled. Actual account gateway with PostgreSQL and confidential provider fixture, separate actual central passkey-to-SSO test, EIP-191 and EIP-1271 proof, optional Identity display, and actual authenticated edge → Python HTTP → Media security boundary qualified locally. Three initial gateway passes and two corrective gateway passes retained; corrected Registry fixture and sparse checkout diagnostics retained. Six original archives independently checked against GitHub SHA-256 and Git blob identities. Acceptance: `DT-R04-ACCEPTANCE.json`; evidence: `qualification/doobtube-dt-r04/RECEIPT.json`. No unrelated tests executed. Integration pending; no live issuer, deployment, production or on-chain authority claimed.

## DT-R05 repository qualification — 2026-12-29

42 Python tests and one actual Go-edge → production-capable Python service → Go Media security handler integration passed. Exact runtime/build source `e86465b515a4c0ac448423c4f88aee70c72a2ada`; final source `4c52ca91858303332de9df579dc63cfce64bde99` adds isolated qualification scripts and host service unit only. Docker image built from digest-pinned Node/Python bases, non-root runtime import and web build checked, Compose definition validated. All three original ZIPs independently checked against GitHub SHA-256 and Git blob identities. See `qualification/doobtube-dt-r05/RECEIPT.json` and `DT-R05-ACCEPTANCE.json`. No new live deployment, no redundant prior qualification, no unrelated jobs observed. DT-R04 and DT-R05 remain integration pending.

## DT-R04 / DT-R05 final closure — 2026-12-29

- Merge: `019ce55f27d727d35564b7febecb0c7a7c6f04a8`; prior main `de5660d5f055d1a117ac7604aee1c008bc53b1df`; qualified parent `ced899f08812cefb9c5873f3a6742b593f286be1`.
- Verified all 81 integrated paths and eight qualified subtree identities; 90 intervening paths preserved without overlap. All nine original ZIP blob identities match retained independently checked SHA-256 receipts (six DT-R04, three DT-R05). Historical failed setup attempts remain preserved and distinguished from passing qualification.
- Retained qualification: DT-R04 49 distinct passing tests; DT-R05 43 distinct passing tests and successful container build/non-root smoke/Compose validation. Counts are per milestone, not a deduplicated aggregate. DT-R05 supersedes and qualifies its affected Python service/transport changes and actual Go edge-to-service path; DT-R04 unaffected gateway/browser/provider/Media qualification is retained.
- Non-force two-parent merge accepted and verified on main. No protection changes, no PR, no new runtime qualification, no merge-triggered workflows observed.
- DT-R04 and DT-R05 CLOSED at repository scope. DT-F01, F03, F14, F24 and F25 closed at repository scope. DT-F07 remains open for DT-R06; live DT-F20/F23 remain release gates. No live deployment or production readiness claimed.
- Next active milestone: DT-R06 — Persistence and durable jobs.

Permanent integration receipt: `qualification/doobtube-dt-r04-r05-merge-receipt.json`.

## DT-R06 repository qualification — 2026-12-29

Exact final source `7dc733163a6380f00c16e1c23b9bb6c4482fb59e`. 64 distinct passing tests (21 new persistence tests across SQLite and real PostgreSQL 16, 43 affected existing regressions); initial 58 of 59 passed, one launcher test lacked web build; corrective 28 of 28 passed including new cross-replica replay, worker completion fencing and actual PostgreSQL service composition. Previously successful unaffected tests and container build on `f5f62387d05b294a75f8b68b879a291a818d3bbf` retained; final source has unchanged build inputs, changed runtime code qualified directly. Three original ZIPs independently checked against GitHub SHA-256 and Git blob identities. Schema v3 inventories ten tables, transaction-safe migration, pool ownership, role denial, leases and dead letters, durable local idempotency and owner-reconciled job effects, shared edge nonce replay, logical backup and restore. Live DB and owner-specific external adapters remain unprovisioned; no live readiness claim. See `DT-R06-ACCEPTANCE.json` and `qualification/doobtube-dt-r06/RECEIPT.json`. Integration pending; DT-R07 follows.

## DT-R06 final closure — 2026-12-29

- Merge: `326066fd07192a5532fee8a4d6afa42f45fcca99`; prior main `7fff9fe2477ad1872af65cfc842b24e10069e35b`; qualified parent `2073e5010181b3861c5d53b2d85c9a28d4c7e79e`.
- All 35 integration paths and three subtree identities verified; 165 intervening paths across 45 commits preserved without overlap or runtime dependency drift. The DoobTube runtime tree is identical to qualified source `7dc733163a6380f00c16e1c23b9bb6c4482fb59e`.
- Three original ZIP blob identities match retained independent SHA-256 receipts; 14 archived evidence files retained. Qualification: 64 distinct passing tests (21 persistence, 43 affected regressions), 0 unresolved failures. Initial missing launcher fixture corrected by the targeted run. Container and Compose build acceptance retained from `f5f62387d05b294a75f8b68b879a291a818d3bbf`; no claim of a final-source image build.
- Non-force two-parent merge accepted and verified on main; no protection changes, no PR, no new qualification or merge-triggered workflow observed.
- DT-R06 CLOSED at repository scope; DT-F07, DT-F26 and DT-F27 closed at repository scope. Live PostgreSQL, owner-specific external reconciliation adapters and physical/PITR backup infrastructure are not provisioned. Canonical projection rebuilding and worker registration remain DT-R07; DT-F05 and DT-F06 remain open. No live deployment or release readiness claimed.
- Next active milestone: DT-R07 — Indexing and finality.

Permanent integration receipt: `qualification/doobtube-dt-r06-merge-receipt.json`.

## DT-R07 repository qualification — 2026-12-29

Final source `8b8d6b08a62f912e2b71081d1346020be6834111`. 80 distinct passing tests (52 Python, 15 Go top-level, 13 Node), owner executable build passed. Initial projection job aborted on frozen APIError traceback propagation; targeted corrective job passed 52/52; initial Media and frontend qualification retained, final owner-only qualification passed actual persisted Indexer/Media/Python HTTP and trusted import/private listener. Five original ZIPs independently SHA-256 and Git blob checked. Schema v4, ordered events, reorg reconstruction, finalized history protection, atomic rebuild job, PostgreSQL concurrency/restart, snapshot cursor expiry/scope and current owner withdrawal qualified. Historical owner producer and authentic history, live credential and ingress remain unprovisioned; no live readiness claim. Integration pending. See `qualification/doobtube-dt-r07/RECEIPT.json` and `DT-R07-ACCEPTANCE.json`.

## DT-R07 final repository closure — 2026-12-29

- Merge: `6b688c04cfdc2ad9c0b5824c5fae6306990f33e8`; prior main `3ecb0fe5040ff09fd1cc328c3042297197984d1b`; qualified parent `e103c603caf21e6bb3405811eb1986bdb36105d6`.
- All 52 integration paths and five qualified subtree identities verified; 134 intervening paths across 19 commits preserved with zero overlap/dependency drift. Runtime DoobTube, Media API and Media node trees exactly match `8b8d6b08a62f912e2b71081d1346020be6834111`.
- Five original ZIP blob identities match independent SHA-256 receipts; 22 archived files preserved. 80 distinct tests pass (52 Python, 15 Go top-level, 13 Node), and Media-node executable builds. Initial aborted Python job preserved; corrected by focused run. Initial Media and web passes retained; final owner-only job requalifies changed Go history and actual Go/Python path.
- Non-force two-parent merge accepted and verified on main; no protection changes, no PR, no new integration qualification or merge-triggered workflow observed.
- DT-R07 CLOSED at repository scope; DT-F05, DT-F06 and DT-F29 closed at repository scope. Actual trusted owner import, private history listener and in-process resolver composition are implemented and locally qualified. DT-F28 remains open: the live authoritative historical Media/Rights/Storage producer and authentic complete records, credential and ingress have not been provisioned; no fabricated history or live release claim. Existing bounds and fixture limitations remain recorded in the acceptance record.
- Next active milestone: DT-R08 — Storage and uploads.

Permanent integration receipt: `qualification/doobtube-dt-r07-merge-receipt.json`.

## DT-R08 repository qualification — 2026-12-29

Final source `03801b8b3dc68901669e4c925336cd504d3f53c8`. 38 distinct passing tests (16 Python, 8 Go top-level with race, 14 Node), web structural check and build passed. Initial synthetic container fixture rejected and older gateway fixture lacked GetAsset; corrected with actual encoded MP4/WebM video-track inspection, exact RPC chain guard, scoped relay qualification, and lost provider acknowledgement recovery. Initial app and four Media API tests retained, only affected Storage and gateway jobs repeated. Five original ZIPs independently SHA-256, ZIP CRC and Git blob checked. Canonical ABI/Rights fixtures exercise actual TLS provider, durable FileStore and Runtime; identical bytes by independent creators, exact wallet scope, 15-minute authorization, 48 KiB resumable parts, 16 MiB bound, 64 KiB streaming digest, manifest checks, restart/duplicate delivery, orphan cleanup, private retrieval and canonical retention/release verified. No wallet signing, live owner provisioning, public publication or production deployment claimed. DT-F30 live gate retained. Integration pending. See `qualification/doobtube-dt-r08/RECEIPT.json` and `DT-R08-ACCEPTANCE.json`.

## DT-R08 final repository closure — 2026-12-29

- Merge: `ce2e4385321f5061fede9dd7a9aa9887f90e831e`; prior main `b0d1e153e817bd48db77a9eda9af2ca67ddd657f`; qualified parent `a79271fad07921b7e80aead1a74b451b20437427`.
- Verified 47 integration paths including exact file status and blob identities, six subtree pins, and 34 intervening paths across 24 commits preserved with zero overlap or relevant dependency drift. Runtime DoobTube, Media API, Media storage and execution/storage trees match `03801b8b3dc68901669e4c925336cd504d3f53c8` exactly.
- Recomputed SHA-256 and Git blob hashes, checked ZIP CRC for all five original artifacts, and verified their merged identities; all 22 archived files retained. 38 distinct passing tests (16 Python, 8 Go with race detection, 14 Node), frontend structural checks and build. Initial partial failure evidence retained; successful app and Media API tests reused, corrective Storage and gateway qualification passed.
- Non-force two-parent merge verified on main. No protection changes, no PR opened, no new integration qualification, no merge-triggered workflow observed.
- DT-R08 CLOSED at repository scope; DT-F08 closed at repository scope. DT-F30 remains OPEN for live Media-owner composition, authentic wallet-created placements and Rights records, provider credentials, ingress and scheduler activation. The owner-local journal, bounded whole-object provider buffers, 16 MiB object limit and container validation limitations remain recorded. No public publication, wallet signing, automatic agreement creation or live production deployment claimed.
- Next active milestone: DT-R09 — Media processing and Compute integration.

Permanent integration receipt: `qualification/doobtube-dt-r08-merge-receipt.json`.

## DT-R09 scoped qualification checkpoint — 2026-12-29

- Source: `8f88e228dde248b1f77263cc3c7b894b20fc6fc7`; retained archive checkpoint: `62f01f119170d4062cc834696181d857a697303c`.
- All 15 codec profiles, real ClamAV deterministic signature check, 14 node/lease tests, actual derivative encoding and six resource-bound subcases passed. Actual Storage provider custody/restart/duplicate ingestion and Rights/funding rejection exercised with canonical RPC/Rights fixtures. Compute binding ABI fixture and affected custody qualification passed.
- Twelve original ZIPs (including failed attempts) archived and independently verified by SHA-256, CRC and Git blob identity in `qualification/doobtube-dt-r09/`. Successful unaffected results retained; ten branch runs confined to the DT-R09 workflow, no manual dispatch or unrelated runs observed.
- Exact final code matches final resource qualification; later evidence-only changes do not alter runtime. Current main has ten intervening changed paths and zero overlap. Temporary qualification workflow/request must not be integrated.
- DT-R09 remains OPEN: executable Media owner worker dispatch/result composition and actual canonical contract interaction/confirmation/reconciliation qualification are not yet demonstrated. Live owner configuration and authentic jobs/placements/rights, provider credentials and production scanner signatures remain release gates. No merge or formal closure asserted. See `DT-R09-ACCEPTANCE.json`.

## DT-R09 final repository closure — 2026-12-29

- Merge: `172cbde9ed17f116138b4abb671a3a97b92e964a`; prior main `616d11bd77b7bc22d05f8c4cd7b42568f2034d93`; qualified parent `4be38666b846e25c6fe886dd276dc9ff87135da0`; final qualified source `f5e417fe6df6a7f17b3973b82e25d578b5f06a49`.
- Independently verified 47 integration paths, including 25 exact qualified source blobs; all 52 intervening paths across 11 commits preserved, zero overlap. Temporary workflow and request marker absent from main. No force update or protection changes.
- Fifteen original qualification ZIPs retained, SHA-256, ZIP CRC and Git blob identities verified. All 15 codec profiles, actual ClamAV with deterministic test definitions, 14 node/lease tests, six resource-bound cases, actual derivative encoding, Compute ABI fixture and provider custody passes retained. Owner executable build and input qualification, lost-acknowledgement custody recovery, actual local Anvil finalized result and 17 Solidity tests (zero failures/skips) passed. The new Solidity test combines actual signed Compute request, Vault funding, priced match and router with Media contracts; terminal settlement is outside this new test.
- Owner executable exposes explicit generate and commit phases for a pre-existing running Compute-funded job. Private staging and canonical placement/Rights verification precede result submission. Durable intent, exact finalized result reconciliation and no blind duplicate submission qualified. A permanently unresolved intent requires operator reconciliation; no automatic scheduler, new job creation, or live activation claimed.
- Twelve scoped branch runs; failed compile attempt corrected in isolated import graph. Three repository-configured push workflows automatically triggered after integration (420Docs Qualification, 420 Genesis Contract Hardening, 420Docs Pages); no manual broad dispatch, cancellation capability unavailable, not relied on for DT-R09 qualification.
- DT-R09 CLOSED at repository scope. DT-F31 repository implementation/qualification resolved; live owner configuration, authentic canonical records, provider/signer credentials, discovery, production scanner and actual deployment remain open release prerequisites. No live readiness claim.
- Next active milestone: DT-R10 — Publication and playback.

Permanent integration receipt: `qualification/doobtube-dt-r09-merge-receipt.json`.

## DT-R10 final repository closure — 2026-12-29

- Integration `15b89a80fda551e38537d342fda230dccb45421c`; 33 changed implementation/evidence paths exactly match the qualified branch; 25 intervening main changes preserved, zero overlap. Both temporary trigger paths excluded. Main unprotected and mandatory preflight ruleset disabled; non-force two-parent merge, no protection changes or manual dispatch. Merge-triggered workflow runs observed: 0.
- DRAFT/PENDING/PROCESSING/READY/PUBLISHED/UNAVAILABLE lifecycle, exact finalized derivative result and current Rights/Storage, owner revision-checked visibility, public feed filtering, public/unlisted access and private session-bound access qualified. Authorized expiring locators, single range/HEAD, no-store, visibility revision, expiry, Rights revocation, withdrawal and RETIRE_PENDING denial qualified against actual provider and controlled canonical fixtures.
- Four Python relay/feed tests, affected Go provider and gateway tests, two Node locator tests, and actual Chromium/Firefox/WebKit watch playback, seek and recovery on 390x844 touch viewport with delivery constrained to 64 KB/s. Initial browser timeout traced to illegal native fetch receiver; corrected and all three engines passed. Backend evidence retained without unnecessary repetition.
- Eleven original evidence ZIPs verified by SHA-256, CRC and exact Git blob identity, including failed attempts and corrected runs. Evidence: `qualification/doobtube-dt-r10/RECEIPT.json`; integration receipt: `qualification/doobtube-dt-r10-merge-receipt.json`.
- Progressive MP4/WebM only, no owner HLS/DASH or caption/transcript contract. No unsupported feature advertised. Previously received authorized bytes cannot be recalled or guaranteed uncopyable. Physical deletion/export remains DT-R14; live owner configuration and actual chain records, credentials and ingress remain release gates. No public-testnet or production readiness claim.
- DT-R10 CLOSED at repository scope. Next active milestone: DT-R11 — Livestreaming.

## DT-R11 final repository closure — 2026-12-29

- Integration `dfd4fe13e97da533d4287843c3bdc34886a1c45f`; 29 exact implementation/evidence paths verified, nine intervening main paths preserved, zero overlap. Non-force two-parent merge, no protection change; temporary workflow/request excluded. Zero integration-triggered runs observed.
- Actual local Anvil MediaStreamRegistry420 registration/live transitions, pinned identity, real ClamAV fixture database, network-isolated FFmpeg normalization, scoped owner sessions and grants, cross-wallet/session denial, replay, rate/capacity, public discovery and range/HEAD, restart/reconnect, outage, expiry and stop passed. Two Python relay tests, Node validation and actual authenticated Go gateway route passed.
- Initial bundled Chromium MP4 metadata timeout; browser-only full Chrome recheck passed actual 390x844 listing, playback, removal and MediaRecorder camera/microphone capture using synthetic devices, verified by ffprobe. No product source change; unaffected owner and relay evidence retained. Four original ZIPs checked by SHA-256, ZIP CRC and exact Git blobs. Evidence: `qualification/doobtube-dt-r11/RECEIPT.json`.
- Trusted owner runtime composition and wallet-controlled canonical registration/LIVE state required. Delayed independently verified webm-clip-v1 clips only. No configured external encoder transport or adopted permanent recording; no public-testnet/production readiness claim. Live owner configuration, actual registry records, production scanner and ingress remain release gates.
- DT-R11 CLOSED at repository scope. Next: DT-R12 — Channels and subscriptions. Receipt: `qualification/doobtube-dt-r11-merge-receipt.json`.

## DT-R12 final repository closure — 2026-12-30

- Integration `995542ce3747fd098e242bf00bf1ecc8800f6b0c`; 34 exact source/evidence paths verified, five intervening main paths preserved, zero overlap. Non-force two-parent merge; no protection changes. Temporary workflow and request marker excluded. Zero merge-triggered runs observed.
- Canonical wallet creator channels, creator-specific Media owner query and scoped snapshot cursor, private owner library cursor and durable staging metadata, publication controls and existing DT-R08 resume flow; actual provider-backed publication/channel/share and private library passed. Actual canonical Search response checks and current Media visibility passed. Authenticated gateway and Notifications relay, full canonical identifier, durable consent/revision, restart/cancel/resubscribe, current public notice revalidation, outage and executable build passed.
- Public and authenticated Chromium UI fixtures passed pagination, empty/failure/recovery, private library, cancel/resubscribe, notices, preference retrieval/application and authority clearing. Actual SmokeSignals typed share consumer over local TLS Media API passed public projection and private denial. The browser uses controlled fixtures; no live endpoint is claimed. No new public Identity name mapping is fabricated; channel presentation uses verified canonical wallet reference. External email/push/device receipt is not provided; in-app current availability only.
- Seven original evidence ZIPs verified by SHA-256, ZIP CRC and exact Git blob identity; `qualification/doobtube-dt-r12/RECEIPT.json`. First malformed YAML run started zero jobs; corrected creator fixture and owner-only journal test permission; unaffected passing results retained. Five branch-triggered workflow records, zero manual dispatches. No unrelated qualification observed.
- DT-R12 CLOSED at repository scope. Next: DT-R13 — Rights and moderation. Permanent receipt: `qualification/doobtube-dt-r12-merge-receipt.json`.

## DT-R13 final repository closure — 2026-12-30

- Merged `e8cb9fd56996fe5ca51329af26476439f60df50a`; exact 35 integrated blobs verified, temporary qualification workflow and request marker excluded, 28,188 unrelated existing blobs preserved. No force, protection change, manual dispatch or unrelated run observed.
- Actual local Anvil RightsAsset/Claim/License/Router, live ownership and provenance, licence right/actor/scope matching and revocation, holder transfer and fail-closed checks passed. Provider-backed moderation and publication path, affected Media API and owner library regressions passed. Report status, rights-holder complaint and takedown, independent moderator review and owner appeal/restoration, evidence-reference redaction, revision checks, durable hash-linked case history and current delivery authority qualified.
- Authenticated gateway and native relay, executable gateway and Search builds, current owner visibility and Search config tests passed. Browser initially failed because connecting a wallet reset the route target; fixed by restoring only the validated public route ID and clearing review form. Chromium report/status/review and logout invalidation passed; unaffected three jobs retained. Active public discovery and playback revalidate at bounded intervals; previously delivered bytes cannot be recalled.
- Default-deny moderator composition: operator supplies `DOOBTUBE_MODERATOR_WALLETS` to gateway and independently configures Media moderation authorizer. Search requires `SEARCH_MEDIA_ORIGIN` and `SEARCH_MEDIA_NETWORK`; no unconfigured media results. `MinimumContentAge` defaults to 19 (18–21); age-restricted playback denied until trusted age assurance. Evidence digest references only; append-only hash-linked owner-local history is not external immutable notarization. Holder-only publication remains; license binding applies to derivative reuse. Live provisioning and canonical records remain DT-F35 release gates; no live deployment or public-testnet readiness claim.
- Five original ZIPs (including failed and corrected browser) independently verified by SHA-256, ZIP CRC and Git blob identity; `qualification/doobtube-dt-r13/RECEIPT.json`. Automatic runs 52701668965 and 52702323173 only, zero manual dispatches, no unrelated qualification observed. DT-R13 CLOSED at repository scope. Next: DT-R14 — Deletion, retention and export. Permanent receipt: `qualification/doobtube-dt-r13-merge-receipt.json`.

## DT-R14 final repository closure — 2026-12-30

- Integrated `c0e2aaf2cc4a241acf40bc6ad447fe8b2d0b7e9a`; verified 20 exact qualified source/test paths and five evidence paths (25 total), four original ZIPs, preserved 28,212 unrelated existing blobs including one intervening 45s asset path. Temporary branch workflow and request marker excluded; non-force two-parent merge, no protection changes.
- Authenticated owner deletion request persists withdrawal and invalidates playback revision before retirement. Cross-account export/deletion denied, moderator holds and unadjudicated cases defer erasure, 24-hour grace enforced. Existing current Media visibility gates deny discovery of withdrawn records; actual publication listing/share and playback denial qualified, previously qualified DT-R13 Search/feed owner checks retained.
- Actual local provider Runtime/FileStore retirement of original and three known derivative placements, partial canonical release, restart/replay, local thumbnail/poster/preview removal, active worker fencing, durable tombstone consistency and incomplete-composition denial passed. Actual codec and publication fixture also passed. Gateway and Python relay passed; Chromium authenticated library export, confirmation, pending status and logout clearing passed. Owner metadata export retains canonical references; no provider secrets or local paths. Evidence: `qualification/doobtube-dt-r14/RECEIPT.json`.
- The initial scoped run passed; recovery hardening affected only Media and its direct dependencies, so only Media was requalified. Four original ZIPs verified by SHA-256, ZIP CRC and exact Git blob identity. Runs 52786909375 and 52787397099; no manual dispatches, unrelated runs observed or evidence-triggered qualification. Zero integration-triggered runs observed.
- Explicit live owner composition, trusted scheduler, exact provider bindings and finalized canonical release remain DT-F36 release gates. Known journaled media artifacts are retired; immutable chain records and local provenance/tombstone/audit references are retained. Unattributed crash remnants, backups and other parties' copies require independent retention and attribution. Logical deletion is not forensic secure erasure. No live testnet/production deployment or deletion asserted. DT-R14 CLOSED at repository scope; DT-R15 — Ecosystem interoperability active. Permanent receipt: `qualification/doobtube-dt-r14-merge-receipt.json`.

DT-R14 supplemental owner lifecycle: `storage.RunVideoPublicationOwner` binds secure publication and scoped-upload ingress to the trusted retirement scheduler and common cancellation lifetime. Actual provider-backed startup/restart retirement passed run `52789068736` at `dab52764dbdf3ca6b52aaac1342010a70f94714d`; fifth original ZIP independently verified and archived in `qualification/doobtube-dt-r14/OWNER-LIFECYCLE-RECEIPT.json`. Existing DT-R14 closure remains valid; live provider bindings and ingress activation remain deployment gates. DT-R15 remains active.

## DT-R15 final repository closure — 2026-12-30

- PR #1921 merged at `a097cade63a3ab03b37b2a6d3864579345e57658`; exact candidate tree verified, 13 integrated paths and two original evidence ZIPs. Temporary qualification workflow and request marker excluded; non-force two-parent merge, no protection changes, zero observed merge-triggered runs.
- Canonical root PUBLIC/UNLISTED direct link, exact publication identity, malformed route handling, public-only navigable Media share projection and actual SmokeSignals TLS reference/real disposable PostgreSQL reward isolation passed. Legacy non-navigable Media references no longer advertised; no new custody or duplicate Storage/Media ownership.
- Current wallet, creator, asset/version and Notifications consent revision bind in-app destinations; 11 Node tests, two Chromium scenarios and two Go race tests passed. Canonical 420ID client byte identity verified; prior DT-R04/12/13/14 account, owner, visibility and provider qualification retained. Run `52792411366`, source `16c09e803b262e36d0deb0ceab3719a4a4c17e89`, two original ZIPs independently verified against SHA-256, ZIP CRC and Git blob identity.
- Frozen scope reconciled in `docs/doobtube/DT-R15-ECOSYSTEM.md`: BongGoggles/ShutterBud catalogue/link-only, SmokeSignals public typed reference, no direct Messenger, Attention/Cannaseur, advertising/sponsorship, monetization, comments, reactions or playlists adopted. Existing live endpoint, secure owner, canonical records and service admissions remain deployment gates. No live testnet or production deployment asserted. DT-R15 CLOSED; DT-R16 active. Permanent receipt: `qualification/doobtube-dt-r15-merge-receipt.json`.


## DT-R16 final repository closure — 2026-12-30

- PR #1924 merged at `96d02232c5ee3be4a94a657e06773955b9db9b88`; exact candidate tree `4a16a71c12766e1e351c4f6afeb4d16d470b82c3` independently verified against the merge and current main, 24 integrated paths, 15 original ZIPs matched to their recorded source, SHA-256, CRC, Git blob and byte size. Temporary workflow and request marker excluded; non-force two-parent merge, unchanged branch protection, zero observed merge-triggered Actions runs.
- Final WebKit owner qualification run `52813299691`, pinned source `00d6244a54ae4f2ac24d4b93d111efb5f3d66cd7`, Playwright 1.57.0: all three independent Data, responsive/accessibility/library/Identity, and publication/upload/live scenarios passed. Earlier WebKit 1.51 runner and process failures preserved as diagnostics. Chromium and Firefox responsive/owner and final Data results, real playback/seek/recovery and local caption checks across all three engines, Chrome camera/live and four owner regressions, 12 targeted Node tests and build retained without redundant requalification. Four tested viewport sizes, bounded library fixture of 1,200 logical publications, 13 visited pages, 24 rendered per page; final WebKit 0.552 seconds in the controlled fixture.
- Canonical discovery, direct navigation, current publication/owner revisions, upload progress and recovery, owner metadata export and deletion, focus and reduced-motion checks qualified at repository scope. Prior actual owner, service and provider evidence retained. Local WebVTT only: no owner-supplied captions, transcript or live-caption interface; locator refresh may require reselection. Automated accessibility and keyboard checks do not establish full manual assistive-technology or WCAG certification. Live canonical service activation and deployment remain separate gates.
- DT-R16 CLOSED at repository scope; DT-R17 — Security and supply chain active. Permanent receipt: `qualification/doobtube-dt-r16-merge-receipt.json`; machine-readable acceptance: `docs/doobtube/DT-R16-ACCEPTANCE.json`.

## DT-R17 final repository closure — 2026-12-30

- Initial PR #1926 integrated shared limits, CSP, transport and bounded response controls. Final PR #1927 merged at `949b3a97fffd607fd9e88e64eeb53822828f8c52`; exact tree `da12b8506544f08fcb52e1c5011f08bd714105f6` verified, 15 integrated paths, all 17 original evidence ZIPs matched to recorded Git blobs and sizes following independent download/SHA-256/CRC verification. Temporary triggers excluded; zero merge-triggered workflows observed; no protection changes.
- Final Chromium, Firefox and WebKit content checks, five gateway tests including 28 mutation-route subcases, actual local account/Wallet and Media integration, Go vet, source-level webhook inventory and corrected local relay non-adoption passed. Runs `52827298016` and `52827553789`; initial relay diagnostic preserved, passing evidence retained. Prior canonical JPEG generation/scanner evidence retained; no thumbnail delivery or webhook receiver adopted. Future webhook adoption requires durable shared replay protection.
- Scoped Python advisory and redacted secret checks, patched Go advisory analysis (zero reachable advisories on analyzed revision), shared SQLite/PostgreSQL limits, schema migration, restore and Media isolation evidence retained. Deployment-specific egress, scanner, runtime image/OS SBOM, operational limits, owner materialization, and toolchain identity remain release gates; no live readiness claimed.
- DT-R17 CLOSED at repository scope; DT-R18 — Resilience and performance is next active milestone. Permanent receipt: `qualification/doobtube-dt-r17-merge-receipt.json`; machine-readable acceptance: `docs/doobtube/DT-R17-ACCEPTANCE.json`.

## DT-R18 final repository closure — 2026-12-30

- PR #1929 merged at `5bba9540b14205fa37b3c9707006c2244870250f`; exact candidate tree `6cd81a807afa92341b3c479ac20e9de7119c96ea` verified, 19 integrated paths, 209 intervening unrelated paths preserved, five original ZIPs independently matched against SHA-256, CRC, pinned source, Git blob and byte size. Temporary qualification triggers removed, no observed merge-triggered workflows, no protection changes.
- Private HTTP health/readiness/metrics, fixed-cardinality redacted logs, bounded playback slots and connection backpressure, suspension/resumption and authorization, isolated recovery/worker retry, alert evaluator and owner staging quota passed. Nine initial Python tests, one staging Go test, three recovery/telemetry Python tests, one owner Go endurance test, one exact-source rollback Python test: 15 test executions, including repeated telemetry for changed snapshot identity. Runs `52830178130`, `52831003467`, `52831260967`. Workflow `52830726323` failed validation before any job; only its corrected scope ran. Prior canonical owner, real codecs/playback and actual PostgreSQL evidence retained.
- Bounded local performance: 96 requests at four concurrent workers, 2.478 seconds; two controlled upload transactions, 13 playback requests and 12 live clips. Actual owner journal 60 clips over 183 logical seconds with controlled authority/normalized output, codec failure, renewal, restart and reconnect. Exact prior-revision rollback used same compatible isolated schema and preserved idempotency; no deployed image rollback claimed.
- SLOs, resource ceilings, incident and rollback procedures defined. Deployment-specific alert collection/delivery, live provider capacity and processing, approved cost budget, enforced container limits, scheduled backup/recovery and public SLO measurements remain release obligations. DT-R18 CLOSED at repository scope; DT-R19 active. Permanent receipt `qualification/doobtube-dt-r18-merge-receipt.json`; machine-readable acceptance `docs/doobtube/DT-R18-ACCEPTANCE.json`.

### DT-R19 deployment reconciliation — source qualified, external gates open

- Exact source `9c88d2ff943bbd3b4af71d9b69db84cb53429d5d`: reproducible frontend build, Wrangler dry run, corrected real local Chrome smoke, private backend and pinned non-root image, Compose, gateway executable and isolated gateway/Media boundary all passed. The initial browser assertion was corrected without rerunning passing backend/gateway qualification. Four original ZIPs archived and independently verified. Temporary workflow triggers removed.
- Historical source lacked a Wrangler configuration. The actual existing Worker inventory returned HTTP 200 with no exact name match; named settings and historical build metadata returned 403. No Cloudflare write or traffic activation occurred.
- Dedicated Neon PostgreSQL 16 project provisioned; exact-source schema v5 and all 14 table grants independently read back using owner, runtime and backup connections. Separate gateway database schema and restricted runtime role also provisioned and verified; cross-database CONNECT denied to runtime roles. Evidence: `qualification/doobtube-dt-r19/neon-gateway-readback.json`. Application DSN injection, deployed persistence/backup recovery, dedicated host, trusted Registry/Media bindings, live issuer and worker credentials, canonical ingress/DNS/TLS/redirect, actual secret rotation, operational enforcement and canonical deployment manifests remain open. Evidence: `qualification/doobtube-dt-r19/neon-persistence-readback.json`. No unrelated shared resources or paid services modified.
- Main integration held until Cloudflare's upload-only configuration is verified to prevent accidental live activation. DT-R19 remains active; DT-R20 not started. See `docs/doobtube/DT-R19-ACCEPTANCE.json` and `qualification/doobtube-dt-r19/receipt.json`.
