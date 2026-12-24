# SB-01 acceptance register

**CLOSED — repository architecture foundation only, 2026-12-23.** Qualified implementation `58ea33de2c156ec4b0adf5f3f2ccc4170dced00f`; workflow [51435523998](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51435523998), four tests passed, zero failures/skips. Original artifact and independent readback: [qualification/sb01](../../qualification/sb01/). No operational activation or live service functionality claimed.

| ID | Acceptance criterion | Implementation evidence | Qualification |
| --- | --- | --- | --- |
| SB01-A | Pinned SmokeSignals and BongGoggles source audit | audit.json | PASS — SB-01 scope |
| SB01-B | Frozen product, service ownership and economic architecture | SHUTTERBUD-ARCHITECTURE.md | PASS — SB-01 scope |
| SB01-C | Application identifiers, workspace and deployment topology | manifest.json; architecture | PASS — SB-01 scope |
| SB01-D | Frontend/backend/worker/database roles and API ownership | architecture; component README files | PASS — SB-01 scope |
| SB01-E | Wallet-free ordinary participation; Wallet-authorized settlement | manifest.json; architecture | PASS — SB-01 scope |
| SB01-F | Canonical roadmap and acceptance register | SHUTTERBUD-ROADMAP.md; SHUTTERBUD-ACCEPTANCE-REGISTER.md | PASS — SB-01 scope |
| SB01-G | Focused CI with fail-closed configuration and negative tests | .github/workflows/sb01-foundation.yml; qualification | PASS — SB-01 scope |
| SB01-H | Unqualified financial and external services disabled | manifest.json; policy.mjs; tests | PASS — SB-01 scope |

Closure evidence: original ZIP and extracted files archived at `5b229b73eae281551b28359efc903db6b85ecf12`; independent repository download matched original ZIP bytes and SHA-256 and both internal checksums; extracted Git blob identities verified. Integration preserves current main and the original qualified commit ancestry. No deployment or external transactions in SB-01.

## SB-02 acceptance register

**CLOSED — branding and interface preview only, 2026-12-23.** Initial implementation `2bed1bb21af8c09eb5d26cc79674a8c8fc112b04`; corrected qualification `668192659fcff86adeeff2b1c350f9c46902f764`. Initial run [51440051010](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51440051010) failed the browser heading assertion but passed policy regression (4/4), artwork, publication budgets, deterministic builds and all 14 publication checksums. Corrective run [51441496099](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51441496099) confirmed unchanged frontend inputs and passed 60/60 browser combinations. Archive [51442436701](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51442436701) retained and independently verified the original ZIP, 22 member checksums and 15 screenshots at `9555d591ddf510e5ac09c4359f9e8e662fe31381`.

| ID | Acceptance criterion | Evidence | Qualification |
| --- | --- | --- | --- |
| SB02-A | Selected filmstrip logo and independent branding | SB-02-INTERFACE.md; asset manifest | PASS — retained composition, transparent-corner badge and independent SVG assets |
| SB02-B | Film-inspired palette, typography and components | styles.css | PASS — interface preview |
| SB02-C | Desktop, tablet and mobile shells and navigation | browser-report.json; screenshots | PASS — five viewports |
| SB02-D | Six navigable interface layouts | app.mjs; browser report | PASS — Feed, Explore, Stories, Reels, Profile, Creator Studio |
| SB02-E | Light/dark, accessible control structure and interaction | browser report; implementation | PASS — both themes and scoped interaction checks; not a comprehensive accessibility certification |
| SB02-F | Asset integrity, dimensions, publication budgets and manifest | original log; publication checksums | PASS — 7 assets, 8,065 bytes; publication 30,975 bytes; 14 checksums |
| SB02-G | Inactive service and economic boundaries | unchanged policy; browser report | PASS — no external requests; no operational activation |

Permanent evidence: [qualification/sb02](../../qualification/sb02/). Initial failed workflow is not relabeled successful. Full original selected PNG remains in owner's Library; repository derivative retains transparent outer corners rather than full background removal. No production publication, real media playback, live accounts, payments or rewards claimed.

## SB-03 acceptance register

**CLOSED — repository qualification of restricted identity and account service, 2026-12-23.** Exact qualified implementation `75131dae987a10c755025d0f86a4fcc8e89b6e6b`; workflow [51444259801](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51444259801), seven named tests passed (four unit/gateway and three integration/regression), including the actual canonical 420ID lifecycle and affected SmokeSignals regression. Original artifact 17709057455 retained at `03c28fe9f06b666d625ce15f4f2654781c0d3fb5`; independent retrieval verified the original ZIP digest, all three SHA-256 member checksums, exact qualified HEAD and all five Git blob identities.

| ID | Acceptance criterion | Implementation evidence | Qualification |
| --- | --- | --- | --- |
| SB03-A | Independently scoped 420ID sessions, wallet-free enrollment and sign-in | Canonical app-gateway; SB-03 integration | PASS — actual central email/passkey and SSO code |
| SB03-B | Sign-out, expiry, revocation, session and account recovery | Canonical gateway and recovery; SB-03 integration | PASS — real central recovery and old-session rejection |
| SB03-C | Identity and profile projections | services/shutterbud/account.go | PASS — application-local subject and privacy-bound profiles |
| SB03-D | Optional verified wallet association | Central consent, verified wallet proof and status projection | PASS — explicit consent, forged proof rejection and unlink; no financial authority |
| SB03-E | Application isolation and cross-account authorization | Dedicated database, restricted grants, gateway and profile handler | PASS — foreign gateway, unauthorized mutations, private profile and duplicate handle rejection |
| SB03-F | Personal, creator and business classifications | Profile schema and validation | PASS — no entitlement granted |
| SB03-G | Privacy and lifecycle settings | Profile API and restricted account UI | PASS — private defaults, deactivation, private reactivation and terminal deletion; JS syntax checked, not full browser certification |
| SB03-H | Shared identity boundary regression | SmokeSignals lifecycle and shared gateway tests | PASS — scoped regression |

Permanent evidence: [qualification/sb03](../../qualification/sb03/). The restricted local account service uses actual central code and separate disposable PostgreSQL databases, not a live identity deployment. Production DNS, approved central client/credentials, trusted reverse proxy, callback landing integration with the static preview and dedicated production database remain operational gates. The SB-01 manifest and SB-02 preview stay inactive. No public identity registration, financial functionality or external deployment is claimed. No full browser lifecycle test was executed in this milestone.

## SB-04 acceptance register

**CLOSED — repository qualification of persistence and social graph, 2026-12-23.** Exact qualified implementation `899e362f6df53521f3d038217bc2a3368b083ecd`; workflow [51447506255](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51447506255), three named tests passed, including actual social graph integration and affected SB-03 lifecycle regression. Original artifact 17711037018 retained at `51172c11a1d0e280f4f3b301693778bdfabc8d78`; independent repository retrieval matched all five extracted artifact members and original ZIP Git blob, four internal SHA-256 checksums, exact qualified HEAD and ZIP digest.

| ID | Acceptance criterion | Evidence | Qualification |
| --- | --- | --- | --- |
| SB04-A | Dedicated PostgreSQL schema and versioned migration ledger | schema.sql; migrations/002_social.sql; account.go | PASS — disposable database provisioning, SB-03 adoption, repeat migration, tamper rejection and least privilege |
| SB04-B | Profiles, biographies, avatar and banner imagery | account.go; social.go | PASS — persistent profiles and authorized bounded PNG/JPEG ingestion |
| SB04-C | Follow, unfollow, requests and approval | social.go; follows table | PASS — authenticated relationship transitions and private request acceptance/rejection |
| SB04-D | Public/private profile visibility | can_view; profile and imagery routes | PASS — owner/public/approved-follower visibility and block exclusion |
| SB04-E | Blocks, restrictions and mute controls | controls table; can_interact | PASS — bidirectional block, directional restriction, personal mute filtering |
| SB04-F | Follower/following projections and account discovery | social API; restricted account interface | PASS — bounded privacy-aware lists and prefix discovery |
| SB04-G | Restart and transaction consistency | TestSB04ActualSocialGraph | PASS — fresh connection and gateway, concurrent block/follow and lifecycle cleanup |
| SB04-H | Prior identity and profile behavior preserved | TestSB03ProfileValidation; TestSB03ActualCanonicalAccountLifecycle | PASS — directly affected regression |

Permanent evidence: [qualification/sb04](../../qualification/sb04/). Database provisioning and restart were qualified on disposable PostgreSQL, not live Neon. No full database crash/disaster recovery, comprehensive browser qualification, production deployment or external identity activation is claimed. Browser module syntax and backend compilation passed. Discovery and network lists are bounded to 50 and 100 entries respectively. Coarse transaction serialization remains subject to SB-20 performance qualification. No shared authentication implementation or financial functionality changed.

## SB-05 acceptance register

**CLOSED — repository qualification of photography and publishing, 2026-12-23.** Initial implementation 7b977e7845f9387030c42d5a19564e670d8722fb; initial run 51454137281 passed unit tests and build/syntax checks but failed restriction authorization. Corrective backend `0d53061c93a3a0995af60cf4f14430177f9b1484` passed publication integration and SB-04 regression in run 51454856467; that run failed the final Chromium mobile overflow assertion. Responsive correction `533551a7c73702aacbdaefb68d78788ac41e0300` passed the actual authenticated two-account Chromium qualification in run 51456380883, with backend source and dependencies verified unchanged. Original artifacts for all three runs permanently retained and independently verified. Nine successful-run member SHA-256 checksums verified (four backend, five browser); failed-run evidence retained without relabeling it successful.

| ID | Acceptance criterion | Evidence | Qualification |
| --- | --- | --- | --- |
| SB05-A | Versioned persistence and photographic publishing | migration 003; publication integration | PASS — SB-04 upgrade, repeat migration, durable drafts and published state |
| SB05-B | Single photos and ordered carousels, alt text and media validation | publishing.go; actual integration and Chromium | PASS — bounded normalized PNG, slot integrity, revisions, carousel and alt text |
| SB05-C | Caption, hashtags, mentions and consent-based broad location | publication integration | PASS — validated metadata and explicit consent, no location verification or mention delivery claim |
| SB05-D | Draft, scheduling, editing, deletion and restart | publication integration | PASS — due transition, replay safety and deletion scrub |
| SB05-E | Film Roll and Contact Sheet galleries; private saves and collections | publication integration; restricted UI | PASS — ownership and visibility intersection; browser gallery interaction not comprehensively qualified |
| SB05-F | Collaborative publishing | publication integration | PASS — explicit invitation, acceptance, collaborative caption, owner-only publication and deletion |
| SB05-G | Likes, threaded comments and authorization | publication integration and Chromium | PASS — duplicate commands, restriction direction, blocked and private projections, rejected interactions |
| SB05-H | Affected social graph regression | TestSB04ActualSocialGraph | PASS — migration readiness, relationship controls, lifecycle and recovery |
| SB05-I | Actual authenticated responsive composer | Chromium run 51456380883 | PASS — two scoped sessions, draft, two image uploads, carousel, publish, read, like, save, comment; document/control/grid overflow zero at 320/390/768/1440 px |

Permanent evidence: [qualification/sb05](../../qualification/sb05/). Backend artifact 17715110109, initial failed artifact 17714400494, intermediate failed browser artifact 17714466350, successful browser artifact 17714662191. Archive commits ca897798dc306ac70014575873ca6a4a7fa2ff68, 533d93f46e2539cf70c34dc04c0fb39c86d7bc64, c3b75849427b1d5e203e47a158dcfe1d8b05b685; independent readback matched original ZIP and retained member blob identities. Test fixture uses disposable PostgreSQL and loopback TLS with browser certificate exceptions for the test server only; certificate warnings retained in original log. No production TLS qualification, live Neon, canonical Media/Storage, network activation, finance or full backup erasure claimed. SB-07 retains canonical external media integration; mentions remain metadata. Migration 002 unchanged; migration 003 repairs directional restriction SQL argument shadowing. Responsive sizing correction does not suppress overflow.

## SB-06 acceptance register

**CLOSED — restricted-service repository qualification of Stories, Reels and visual lifecycle (2026-12-23 Saskatchewan local date; final CI completed 2026-12-24 UTC).** Initial implementation 10f9d19d87c4f3eb5ab2191f9d8e3f389c3583c4 failed valid WebVTT validation in run 51459601697. Corrective backend `6454e40416ee5dbd66d3d2f6db0d225d4dad5eef` passed unit, build/syntax, actual visual lifecycle and SB-05 publication regression in run 51462045150; its Chromium polling failed under CSP. Browser-only correction 0df9bbdd451089a7326a3771c13a43141f983987 reached the final CSP header assertion but the separate API request could not resolve the fixture hostname (run 51469397211). Final browser fixture `fb4e7205f266f19879e7a3720671a97ac58ffb2c` passed run 51469870606 with unchanged backend and application source and CSP enforced. Five original artifacts permanently retained with original SHA-256 and independent repository readback; all nine successful-run member checksums passed. Earlier failed runs remain classified as failed.

| ID | Acceptance criterion | Evidence | Qualification |
| --- | --- | --- | --- |
| SB06-A | Immutable migration history and restricted persistence | migration 004; TestSB06ActualVisualLifecycle | PASS — actual upgrade from 003, least privilege and repeat migration |
| SB06-B | Exposure lifetime and retention | TestSB06ActualVisualLifecycle | PASS — exact 24-hour boundary independent of purge, expired media and receipt cleanup |
| SB06-C | Developed highlights and audience intersection | TestSB06ActualVisualLifecycle | PASS — explicit retention, authorization and removal of final highlight |
| SB06-D | Viewer privacy, audience and ownership | TestSB06ActualVisualLifecycle | PASS — owner-only receipt projection, followers, block and account deletion |
| SB06-E | Durable resumable upload | TestSB06ActualVisualLifecycle | PASS — exact offsets, replay/conflict, concurrent chunks, restart, digest and stale session cleanup |
| SB06-F | Video and accessibility | TestSB06CaptionsValidation; TestSB06ActualVisualLifecycle | PASS — validated timed plain-text WebVTT, normalized WebM, poster and byte-range delivery |
| SB06-G | Directly affected publishing regression | TestSB05ActualPublishing | PASS — actual PostgreSQL and canonical scoped identity fixture |
| SB06-H | Actual authenticated visual UI and playback | TestSB06ChromiumVisual | PASS — two accounts, story frames, vertical Reel decode, preview, caption cues, play/pause/completed seek; document width equals viewport at 320/390/768/1440 px; no page errors; unsafe-eval prohibited |

Permanent evidence: [qualification/sb06](../../qualification/sb06/). Initial artifact 17717205205; corrective backend 17716993683; corrective browser failure 17717636076; CSP header lookup failure 17720097803; final browser 17720282378. Archive commits 121922ef6a8fde05992a2a6632b49d9546656230, 86af4e5bcde6ab456ea98498778d808545146d84, 2ac94e5f1f6f247ae8bf6abd22092c0a42bf409c, 716e417820077ec1a8a2d87615835fe4e8db17fa. Independent readback verified original ZIP blob identities and extracted manifest/results retained. Initial and failed browser member digests are archival metadata, not successful runner manifests. Backend and browser test environments use disposable databases and loopback TLS (fixture certificate warnings retained); no live Neon, production TLS, canonical Media/Storage, external activation, production-grade decoder isolation, MP4 conversion, automatic transcription or backup erasure claimed. Native WebM playback qualified in Chromium only. SB-07 retains external media/storage integration and isolation. No application CSP change was necessary.

## SB-07 acceptance register

**CLOSED — repository-qualified canonical publication-media integration, 2026-12-23 Saskatchewan local date (2026-12-24 UTC CI).** Qualified commit `82cf18ec18bc116d7f610f42282a8c090d991a3d`; run 51473784331, job 159069259699, completed successfully on first execution. All 15 primary workflow steps passed; 12 top-level named shared Media unit tests and four named integration/browser tests passed, including 15 authorization subtests. The services/shutterbud package had no matching unit tests in the scoped filter; its build and actual application integration were qualified separately. No additional run was required. Two original artifacts, 10 internal SHA-256 checksums, CRCs, exact HEAD and independent repository ZIP-byte SHA-256 readback verified.

| ID | Acceptance criterion | Qualification |
| --- | --- | --- |
| SB07-A | Canonical migration and sticky operator gate | PASS — real PostgreSQL upgrade from 004, prior migration bytes preserved, runtime cannot change gate or immutable digest; missing adapter fails closed |
| SB07-B | Application-scoped Media authority | PASS — current issuer, wallet, network, chain, subject and operation checks; cross-application and revoked grants rejected; shared SmokeSignals regression passed |
| SB07-C | Scanning and rendition processing | PASS — actual ClamAV deterministic local signature rejection before decode, FFmpeg video processing, 320px photo thumbnail, three video renditions; production signature policy not qualified |
| SB07-D | Canonical prepare/ingest/confirm | PASS — real TLS provider and file runtime with explicit chain-state and Rights fixtures; plan substitution denied, failed receipt and restart preserve prepared identity |
| SB07-E | Publication readiness and verified delivery | PASS — all required renditions confirmed, live Rights rechecked, owner/viewer audience enforced, exact provider bytes and byte-range retrieval including low rendition |
| SB07-F | Withdrawal and retirement | PASS — immediate app withdrawal, premature capacity reclamation rejected, released capacity and provider byte retirement verified |
| SB07-G | Directly affected local application regression | PASS — TestSB05ActualPublishing and TestSB06ActualVisualLifecycle |
| SB07-H | Authenticated Chromium regression | PASS — restricted-mode story carousel and Reel playback, caption cues, pause/seek, 320/390/768/1440 px and CSP retained; canonical journal UI and automatic/manual rendition switching not independently exercised in canonical-mode Chromium |

Evidence: [qualification/sb07](../../qualification/sb07/), archive commit 3fe400998a7a5b785dc2c40349ee0a3ee1b72b09; engine artifact 17721134959 (7 member checksums) and browser artifact 17722940707 (3 member checksums). Original ZIPs include all logs, manifests and HEADs; selected members extracted without modification. Provider fixtures use actual TLS transport, real PostgreSQL and durable local file storage against controlled chain-state/Rights, not deployed contracts or live agreements. Browser fixture TLS warnings are retained and not production certificate qualification. The restricted executable remains restricted. SB-21 operational gates retain approved canonical service composition, live issuer and credentials, Wallet-authorized placement provisioning and funding, deployed provider/retirement authority, production scanner approval and stronger decoder isolation, live canonical browser end-to-end qualification and operational recovery. No actual transaction signing, funding, network activation, HLS/DASH continuous bitrate adaptation, MP4 conversion, automatic transcription, avatar/banner migration or production-grade sandbox certification is claimed. Bounded local normalized source copies remain until frame removal; no local byte fallback in canonical delivery. No production activation.

## SB-08 acceptance register

**CLOSED — repository-qualified social experience and communication, 2026-12-23 Saskatchewan local date (2026-12-24 UTC CI).** Initial candidate `16ff068aeaf383505c080f9c901c6977d5c5ccc7`, run 51480752799, passed Mail delivery/durable recovery, ShutterBud and Notifications runtime builds, and JavaScript/Python syntax; the account integration fixture failed to compile because the variable first collided with an EmailResult. The failed run remains classified as failed. Corrective candidate `a5c5e6ac522f30e4dfa830fc7843441f716f634b`, run 51483913530, job 159102953767, completed successfully. Only the feed pagination fixture variable and qualification workflow changed after the first run, besides evidence; the retained source comparison and archive checksum passed, preserving the applicability of the previously passed Mail and runtime results. All outstanding qualifications passed.

| ID | Acceptance criterion | Qualification |
| --- | --- | --- |
| SB08-A | Durable migration and authority | PASS — actual PostgreSQL upgrade from 005, prior migrations preserved, scoped 420ID accounts and immutable notification recipient |
| SB08-B | Feeds and pagination | PASS — chronological/following ordering, viewer-bound snapshots, inserted posts excluded from existing snapshots, cross-account/mode cursor rejection |
| SB08-C | Discovery and privacy | PASS — interests, hashtag and Viewfinder filtering, hidden posts, account search, changed preferences, mute and block enforcement and private post denial; trending public-gallery implementation present but no dedicated positive trending fixture asserted |
| SB08-D | Canonical ecosystem Search | PASS — explicit public query to signed-service environment using actual TLS and validated public result fixture; no live index or deployed Search availability qualified |
| SB08-E | Notifications and Mail | PASS — durable deduplication, recipient-specific read and preferences, signed delivery receipts, lost-receipt retry across database restart, consent suppression; separate actual Mail durable queue/store qualification retained, including destination binding and duplicate suppression |
| SB08-F | Messenger and private sharing | PASS — scoped request/accept/send authorization, both-participant post reference visibility and block enforcement through actual app sessions and signed TLS fixture; canonical local Messenger contract lifecycle separately qualified request, accept, reject, commitments, receipts, device rotation/revocation/recovery and source revocation |
| SB08-G | Affected application regressions | PASS — TestSB05ActualPublishing (1.06s), TestSB06ActualVisualLifecycle (1.01s) |
| SB08-H | Authenticated Chromium | PASS — two actual scoped sessions, publishing/carousel, tag feed, account search, hide filter, notice read, widths 320/390/768/1440 px, no overflow or page errors; full live encrypted Messenger browser round-trip and deployed notification delivery not exercised |

Evidence: [qualification/sb08](../../qualification/sb08/). Initial artifact 17724532652 (3 member checksums), successful corrective engine artifact 17725648879 (6), browser artifact 17726316815 (4). Original ZIPs retained without modification; all 13 member checksums and ZIP CRCs verified, original archive SHA-256 recalculated from independent repository retrieval for all three ZIPs, and 14 original/extracted repository blob identities matched. Initial archive commit 4caf0f9403d3d34a62e7e3e70944d25e19fb2276; final archive 9d8574b0ba86a4e4afa21e405cc83129607b1cd7. Tests use disposable PostgreSQL, TLS owner fixtures, local contracts and a local durable Mail store; no live network activation, live message delivery or Wallet transaction signing claimed. The full deployed owner routes, verified recipient/consent directory, credentials, device authorization, production Wallet/Messenger provisioning, live Search and notification/Mail delivery and end-to-end encrypted browser sharing remain SB-21 operational qualification gates. Dedicated positive trending-gallery qualification is not claimed; retain that coverage gap for repository security/performance and pre-testnet qualification. No financial activation.

## SB-09 acceptance register

**CLOSED upon authorized integration — owner-approved repository economic design freeze, 2026-12-23 Saskatchewan local date (2026-12-24 UTC CI).** Qualified commit `8d691e1dac324dd7c82d5c1f741f5d430f33dc1b`, workflow 51500286226, job 159156955618. All 169 inspection-only reference policy tests passed, zero failed/skipped, 50 audited source blob pins verified at audited main afc02e2eb79bf624992541f230265e9ccb41fb0a and current candidate; financial manifest remained disabled. This is a specification qualification, not smart contract deployment, actual EVM settlement qualification or owner/governance approval of live numerical parameters.

| ID | Specification acceptance criterion | Disposition |
| --- | --- | --- |
| SB09-A | BG-18 architecture audit and SS-09/10/11 reconciliation | Defined and verified against pinned sources; no shared grant or ledger reuse |
| SB09-B | Canonical Attention/Cannaseur and shared rewards contract audit | Defined mandatory original-work app/type and direct-call guard extension; shared cross-placement sponsored frequency/admission authority required; neither currently qualifies SB activation |
| SB09-C | Independent registration | Defined distinct service/reward app preimages, EVM Keccak IDs and registry/governance/capability route; no live registration receipt or grant |
| SB09-D | Contribution types and IDs | PHOTO, CAROUSEL and REEL mutually exclusive; Exposures and wrapper/engagement/sponsored classes excluded; reference cases passed |
| SB09-E | Scoring, audiences, eligibility and windows | Fixed kief original-root profile; independent one-unit sponsored observation; public original source and verified adult lawful sponsored audience; reference boundaries passed |
| SB09-F | Uniqueness, caps and anti-farming | Stable cross-app original/component/subject and engagement domains, rolling caps, migration history and atomic designated campaign; reference cases passed; actual shared canonical implementation required SB-10/11 |
| SB09-G | Funding and accounting | Exact prefunding, immutable cap and budget, no creator pool refund, sponsor attention refund only after closed and zero reserved, no app custody or subsidy entitlement, zero commission; reference cases passed |
| SB09-H | Privacy, consent, beneficiary and Wallet authorization | Separate default-off consent, no raw identity/content/telemetry on chain, independent Wallet association, review/grants and current beneficiary, no client financial authority; reference cases passed |
| SB09-I | Application contract interfaces | Proposed ShutterBud verifier/adapter and sponsored verifier interface descriptor frozen for implementation; no deployed ABI or new Solidity claimed |
| SB09-J | Economic invariants and adversarial test matrix | 18 invariant groups catalogued with required SB-10/11/19/20/21 qualification; actual on-chain adversarial cases not run at specification stage |
| SB09-K | Testnet/production dependencies and financial gate | Inactive reference testnet and proposed production profiles, no registration, funds or chain writes; manifest verified fail-closed |
| SB09-L | Economic policy approval | PASS — owner expressly approved the repository economic specification; actual live rates, budget, launch economics, registration and authority remain unapproved and cannot enable finance |

Permanent evidence: [qualification/sb09](../../qualification/sb09/), archive commit c3214189f4e8e29e7f72d44e754b6542d198f026, artifact 17733505693. Original ZIP SHA-256 3eea054bf559b73d3fd87be07d5a3f3443f9feadf43055760930e7d07295d98a, CRC, exact HEAD and four internal member checksums verified; independent repository readback matched four ZIP/extracted Git blob identities and recalculated original ZIP SHA-256. Full TAP and verification logs retained inside ZIP. No additional qualification needed for the tested specification scope. SB-10 must implement original-source provenance capture before normalization and governed common admission including legacy direct-call guards and history migration; SB-11 must implement shared sponsored admission and cross-placement rolling counters with independent app consent. Exact contract transaction, migration, creative digest and deployed integration qualification remain later implementation obligations, not passed SB-09 tests. Financial functionality remains disabled. No live funding, deployment, approval of live economic parameters or network activation claimed.

Owner approval recorded: approval of the repository economic specification, merge into main, and formal SB-09 closure expressly authorized. The approval freezes the design, contribution taxonomy, proposed interfaces, eligibility policies, reference fixtures and inactive proposed ceilings as implementation requirements; it is not a governance transaction, a live numerical rate/budget approval, a registry grant, funding or financial activation. The exact qualified source 8d691e1dac324dd7c82d5c1f741f5d430f33dc1b and archived original artifact are preserved without change. SB-10 is the next milestone.

## SB-10 acceptance register

**CLOSED upon authorized integration — repository-qualified creator contributions and rewards, 2026-12-23 Saskatchewan local date (2026-12-24 UTC CI).** Qualified commit `117c6112f42080896cee31247a8fc5d5b28ce3ef`, workflow 51507761594, jobs 159181516186 (canonical) and 159181515728 (application), both successful; no failed/skipped test cases in the executed suites. Owner authorized archive, readback, reconciliation, merge and closure.

| ID | Criterion | Qualified disposition |
| --- | --- | --- |
| SB10-A | Shared canonical admission, app/type authorization and adapters | PASS — ShutterBud PHOTO/CAROUSEL/REEL, scoped reviewer/publisher, unknown/legacy direct-call and cross-campaign rejection |
| SB10-B | Original provenance and source admission | PASS — migration 007, no historical digest backfill, exact pre-normalization PHOTO and Reel digest, source identity and rights/consent boundary in actual application integration; independent history/provenance review remains required |
| SB10-C | Canonical cross-app uniqueness and replay | PASS — SB/SS/BG/Town actual adapter cases, historical source/fingerprint, duplicate and cross-campaign fuzz |
| SB10-D | Scoring, maturity, review/consent and caps | PASS — fixed rates, consent revocation, expiry, frequency and atomic rollback in executed contract cases |
| SB10-E | Campaign funding and settlement | PASS — exact funding/approval, three contribution classes and exact local claims, no double payout, reentrancy and reserve/accounting regression |
| SB10-F | Governed cutover | PASS — local replacement, paused/revoked predecessor, fixture history and usage import/seal, preserved old earned claims; actual complete historical coverage and live bindings not qualified |
| SB10-G | Wallet and beneficiary | PASS — four Wallet-plan tests and actual local 420ID linked beneficiary, unauthorized claims, 128-run wrong-beneficiary fuzz; real browser Wallet integration unqualified |
| SB10-H | Application projection and recovery | PASS — actual authenticated PHOTO request, local funded chain, finalized reserved/paid projections, source rights and consent checks, reorg and re-claim, ownership isolation; CAROUSEL/REEL end-to-end not claimed |
| SB10-I | Affected shared reward regression | PASS — 64 total Solidity cases: SB 9, SS 7, BG 7, Town 8, core 6, hardening 17, cross-app 10; 0 failed/skipped, two fuzz tests each 128 runs |
| SB10-J | Evidence and disabled finance | PASS — original ZIPs, 7 member checksums, 6 independently retrieved blob identities, both repository ZIP SHA-256 digests matched; no live activation |

### Qualification boundaries and retained gates

The funded application-level end-to-end qualification covers PHOTO only. CAROUSEL and REEL funded settlement are verified in actual local Solidity contract tests; full application-to-chain journeys for those two types remain required before activation. The Reel upload provenance is checked in the actual integration. Wallet tests exercise four transaction-plan cases, not an actual browser Wallet round-trip. The Python reviewer was syntax-checked and its field derivation exercised by the local PHOTO journey; a standalone reviewer suite and broader browser/Wallet adversarial qualification are not claimed. The scoped integration runs the canonical-media fixture with creator rewards, not separate complete SB-04/05/06/08 regression suites. The CI immutability command refers to 006_experience.sql instead of 006_social_experience.sql; the actual migration 006 is unchanged in the candidate and must be explicitly checked in merge verification. Solidity compiler warnings were reported, not errors. Carry remaining repository coverage into SB-19/SB-20 and before activation, and real network journeys into SB-21. The governed predecessor cutover test proves behavior with fixture history; completeness of real historical source/fingerprint/usage and liability manifests, actual revoked grants and deployment bindings remain independent operational gates. Source changes after review require timely revocation/current consent and expiry; the contract cannot independently inspect private live app state. Restricted executable projects only; canonical Media composition is required for new review. No live rates, funding, registration, grants, external settlement or financial activation approved or executed.

Permanent evidence: [qualification/sb10](../../qualification/sb10/), archive commit 498235e2e93ada6e6413630ed0fd88b37f05ecb6. Canonical artifact 17736151559, SHA-256 1351f500dd3f43d0d9680f4d41e0713247e875c7e558eed08add008e31dcacf2; application artifact 17736072460, SHA-256 0a65b9f552d375517217859e24ab066d1559b955ce73203061079233655a0c33. Exact HEAD, ZIP CRC, full manifest coverage, sizes and SHA-256 verified before archiving; independent readback recalculated both original ZIP hashes and matched six blob identities. Full original logs retained in ZIPs. SB-11 next; sponsored attention is not part of SB-10 qualification.

## SB-11 acceptance register

**CLOSED upon authorized integration — repository-qualified opt-in Cannaseur sponsored attention, 2026-12-24.** Owner authorized corrections, scoped qualification, permanent archival, reconciliation, PR, merge and formal closure.

| ID | Criterion | Qualified disposition |
| --- | --- | --- |
| SB11-A | Shared proof and independent admission | PASS — governed migration freeze, sealed fixture history, legacy bypass rejection, managed verifier and cross-placement stable replay and rolling wallet/subject caps |
| SB11-B | Consent, review and eligibility | PASS — independent app, campaign and global consent, revocation, expiry, adult/jurisdiction restrictions, current linked beneficiary, independent reviewer boundary |
| SB11-C | Funding and accounting | PASS — exact funding/reserve/claim/refund, exhausted reserve rollback, legacy attention and SmokeSignals regressions, 128-run replay/beneficiary fuzz |
| SB11-D | Creative integrity and app grants | PASS — scoped creative tests (2), exact reviewed immutable media and tampering denial, migration 008 idempotency, immutable migrations 001–007, runtime cannot modify admission |
| SB11-E | Actual 420ID and HTTP boundary | PASS — two actual scoped sessions, no foreign audience access, cross-site consent rejection, private identity isolation, expired approval denied |
| SB11-F | Browser attention | PASS — authenticated CAROUSEL, 2 frames, server samples, voluntary continuous observation, premature/duplicate and cancelled attempt handling, explicit confirmation, widths 320/390/768/1440, zero page errors |
| SB11-G | Actual local settlement and outage | PASS — independently reviewed proof intent executed on disposable Anvil, reserve, canonical claim after consent withdrawal and campaign cancellation, exact refund, private history, outage isolation and retention |
| SB11-H | Affected consumer and UI regressions | PASS — 7 JS tests and 2 SmokeSignals runtime tests inherited; 3 SmokeSignals and 26 legacy Solidity cases passed |
| SB11-I | Evidence, integration and inactive finance | PASS — all six original archives retained and independently matched, main reconciled; repository scope only, no live financial activation |

Original run 51519874015 (e51d1d32664f3ec40b3ef8cbab5d5d8f58d71752): 2 creative tests, 7 JS tests, 2 SmokeSignals runtime regressions passed; Solidity and Go integration compilation failed. Corrective run 51610278395 (b77591ffdc4d1cec9791cbefc2c5bc1c408028e2): 35 Solidity tests passed, 0 failed/skipped (26 legacy, 3 SmokeSignals, 6 ShutterBud including 128 fuzz iterations); actual application stopped at missing required fixture classification. Run 51611003023 (f43cea5c4bb035b85d6ad65732e0a0ff16d43e40): reached actual authenticated Chromium carousel observation, failed 320px layout. Final actual application-only run 51611952083 (488b1a331f457ccf02c8b9fc4043ed634111837e), job 159526139992, passed TestSB11ActualSponsoredHTTPAndSettlement (23.47s), including two scoped sessions, two carousel frames, responsive widths 320/390/768/1440, no page errors and actual local settlement. All six original ZIPs retained with job logs and run/job/artifact metadata; ZIP CRCs, original SHA-256 digests, exact source and 25 internal member checksums verified, with independent repository readback matching all six original Git blob identities. Archive commits 6ca8700fb31ad2078d8c6fb0bd17a3f6740461d0, 75253a6c9da21aad96dfa86e1786fae6452e5911, 3ece183337314210fc8efb0ec102297efbd0f6c7, 8ffb107c46eea4e0006ec82cdb11952ba9552e98. Main reconciliation 477059a42ab98dffbf6d1173ffcbc80fbcd9baf2 preserved all 20 intervening nonoverlapping main commits; no affected qualified source changed. Subsequent evidence and documentation are administrative; passing source/dependency evidence inherited without rerunning tests.

Qualification is repository/local only, not live financial activation. The funded authenticated application journey exercises CAROUSEL; PHOTO, REEL and STORY preparation and media integrity are covered by scoped creative checks, not full funded browser-to-chain journeys for all formats. Wallet association is preinstalled in a disposable central database; actual wallet-link signature and real browser Wallet approval round-trip remain unqualified. Independent reviewer/admission roles and history manifests are fixture authorities. Broad lifecycle/adversarial coverage and performance/recovery remain SB-19/SB-20; live Wallet, governance, funded campaigns, actual deployed bytecode and chain bindings, complete historical manifests, legacy deployed authority retirement and operational reviewer/provider provisioning remain SB-21 prerequisites. No live funding, grants, registration, financial approval or activation is authorized.

Permanent evidence: [qualification/sb11](../../qualification/sb11/). Two earlier workflow-definition failures (51519766246, 51519831614) executed zero jobs and produced zero artifacts; their run metadata is retained separately without treating them as qualification. SB-12 is next.

## SB-12 acceptance register

**CLOSED upon authorized integration — repository-qualified Creator Studio, analytics and monetization, 2026-12-24.**

| ID | Qualification | Disposition |
|---|---|---|
| SB12-A | Creator dashboard, public organic analytics, privacy and CSV | PASS — actual count, privacy suppression, cross-account denial, CSV exclusions |
| SB12-B | Qualified creator contribution and pending/confirmed rewards | PASS — actual canonical reserve, paid, reorg recovery and foreign projection denial |
| SB12-C | Cannaseur history and rewards | PASS — actual sponsored reserve/paid, foreign history denied |
| SB12-D | Publication scheduling and creator sponsorship disclosure | PASS — draft disclosure, foreign mutation denial, immutable label, real scheduled worker and published disclosure |
| SB12-E | Native 420Pay tipping and commercial terms | PASS — real local registration, merchant impersonation denial, invoice, checkout, tip; restricted grants |
| SB12-F | Creator subscription and premium content | PASS — actual subscription settlement, private text and image; seller and paid subscriber authorized, foreign denied |
| SB12-G | Cancellation, refunds, expiry and reconciliation | PASS — real canonical delivered refund, term expiry, access revoked, tip grants no subscriber access; gross and net verified |
| SB12-H | Browser, Wallet intent boundary and outage isolation | PASS — three authenticated roles across four widths, zero page errors; 2/2 JS intent checks; fail-closed RPC outage |

Repository qualification complete. Original run 51616558329, exact source `9f38619215f9ef1a9dc65b3a26902d8b11b2a61f`: creator projection job 159541603610 passed TestSB10ActualCreatorRewards (3.79s), including Studio reserve/paid/reorg and cross-account access; attention projection job 159541604077 passed TestSB11ActualSponsoredHTTPAndSettlement (22.17s), including Studio reserved/paid and cross-account access. Studio commerce job 159541604236 failed only at stale revision in new fixture (HTTP 409); application build and two JS intent tests passed. Corrective commit `0b0233fdb9562fdc65f63249276c6e523582d46e` changed only the SB-12 fixture to read actual revision and added the one-job corrective workflow (plus preceding docs). Run 51617247408, job 159543944277, passed TestSB12ActualStudioAndCommerce (10.26s), 2/2 Wallet intent JS tests, and authenticated Chromium seller/buyer/foreign authorization at 320/390/768/1440px with zero page errors. The actual commerce integration verified migration 009 and runtime grants, six scoped 420ID accounts, analytics count and suppression, foreign access denial, scheduling/disclosure, CSV, actual canonical merchant/invoice/checkout/tip/refund/expiry, subscription cancellation, subscriber image and text authorization, fail-closed outages, and gross/refund/net reconciliation. No functional implementation change between these successful jobs; no contract changes, no repeated successful projection jobs.

Permanent evidence: [qualification/sb12](../../qualification/sb12/). Original run archives: commerce failure artifact 17780687314 SHA-256 d608d230c821942c687015c49a8f02796e97926b6b7818d7a1cc21e0f3c969f4; attention artifact 17780612468 SHA-256 5d53fb8c2867f2fa3996fdae66711be986aa455f9a6b89706f5472116adaa857; creator artifact 17780118840 SHA-256 418be59b8ae4486458e2778e171ca910472b921661db94f3f3f328ab53d9e6dc. Final commerce artifact 17781745194 SHA-256 2196be7735903a7dd19c4445cf320193b2fe53035304649149bbf8c2c1002e1b. Four original ZIPs, full logs and run/job/artifact metadata archived at `b7e68e2a82211d64228230a608d35488296cff4d` and `a55354375925eab7ff529074a2267ff48eb0632e`. All 18 manifest member checksums, ZIP CRCs, original archive SHA-256 digests and exact source pins independently verified from downloaded bytes. Independent repository directory readback matched locally calculated Git blob hashes and byte sizes for all four original ZIPs; the connector does not allow fetching binary ZIP contents as UTF-8, so no separate post-upload byte download is claimed. Five intervening main commits through 21b039cb0d2bc5d91aa7b0f97feab0ebd22ea2ea change only nonoverlapping High Street Commerce docs and CI definitions, with no affected ShutterBud or canonical dependency changes; preserved by this reconciliation. No production activation or real Wallet signing claimed.

Operational SB-21/SB-22 gates remain as specified. No live financial approval, deployment or activation; manual renewal only; current analytics are bounded recent publication and canonical entitlement projections; no fabricated impressions or Reel views.

Owner authorized merge and formal closure on 2026-12-24 via PR #1774. A further eight intervening main commits through `f4a84ec2e3c0e6bc83a84646736b1b8a3fedf32a` (BongGoggles Spades SP-6 implementation, evidence and CI) were reconciled without file overlap or changes to SB-12 qualified source. SB-12 closes upon integration, within the documented repository qualification scope; SB-13 is next. SB-21/SB-22 operational gates remain open.

## SB-13 acceptance register

**CLOSED upon authorized integration — repository-qualified Darkroom and advanced creative tools, 2026-12-24.**

| ID | Qualification boundary | Disposition |
|---|---|---|
| SB13-A | Image crop, rotation, tone and film processing | PASS — exact output geometry/pixels and deterministic tone/preset/monochrome changes |
| SB13-B | Frames, grain, watermark and attribution | PASS — distinct repeatable bounded outputs, immutable original |
| SB13-C | Non-destructive editing, original preservation and draft recovery | PASS — raw identity/download, reset, revision recovery/conflict, migration, account lifecycle |
| SB13-D | Video trim, cover and captions | PASS — actual WebM normalization and clip duration, selected cover, rebased caption track and original bytes |
| SB13-E | Processing and authorization isolation | PASS — bounded fixed decoder, invalid media/recipe rejection, foreign/CSRF denial, immutable-source grants, canonical-required gate |
| SB13-F | Integrated draft placement | PASS — actual photo and Reel draft placement, original and derivative hashes, ownership, slot conflict and publication gate |
| SB13-G | Accessible mobile editing | PASS — authenticated Chromium photo and video 320/390/768/1440, native keyboard input, reload recovery and no page errors |

SB-13 repository qualification complete. Exact implementation SHA `2dfdd484e7e5f07d3220f30fd13d9adc3338c682`; run 51624740996, job 159569111485 passed TestSB13ImageFidelity, TestSB13BoundsAndCaptionIsolation and TestSB13ActualDarkroom. Application build, JS/Python syntax checks, immutable migrations 001–009, actual migration 010/idempotent readiness and restricted original grants passed. Exact crop/rotation pixels, deterministic tone, monochrome, grain, all presets, frame/mark rendering, invalid recipe/media/CSRF rejection, original byte identity, reset, stale revision and foreign-account denial, actual WebM trim and selected cover, retimed captions, destination ownership, occupied-slot denial and original-versus-rendition SHA-256 placement verified. Canonical-required publication and scan gate fail closed without configured authority. Deactivation/reactivation and account deletion preserve/recover/erase private originals as appropriate. Actual authenticated Chromium owner edited photo and video at 320/390/768/1440px with no page errors, native keyboard adjustment, saved recipe recovery, original download and caption track; foreign owner denied. Local test TLS fixture, not public certificate/deployment qualification.

Permanent evidence [qualification/sb13/original](../../qualification/sb13/original/): original artifact 17783714120 (214552 bytes), SHA-256 `33644d774d88fcef707bccf64bc53ca9b173dc7d0bf93fbba87adc47e987dc5c`, Git blob `d0720b2a335c6d41621e5a15a4e302957bd847db`. Independent downloaded ZIP verification: CRC, exact source pin and 7 internal manifest checksums. Archive-only run 51625488063, job 159571588667; archive commit `faa57173a765ac423eb7ec6ccd53860cc13a5291`. Extraction and independent fetched Git repository readback verified all 13 archived objects, original bytes and 7 internal member checksums. Screenshots, browser report, decoder versions, complete logs and run/job/artifact metadata retained. No source/dependency changes since qualification. Main baseline `930a0811ab2ab793ee6c4e2a4e1e0a8ef3942e9d` unchanged. No corrective/redundant or unrelated qualification initiated.

Scope: repository qualification only. Bounded PNG/JPEG and WebM; video trim/cover (not still-photo filters); last saved recipe recovery; numeric keyboard-accessible editor; fixed bitmap watermark text; no production deployment or independent new kernel sandbox claim. Live scanner/provider provisioning, native devices and operational testnet remain at their established gates. SB-14 follows authorized integration.


Owner authorized merge and formal closure on 2026-12-24 via PR #1776. SB-13 closes upon integration within the documented repository qualification scope. Exact qualified implementation `2dfdd484e7e5f07d3220f30fd13d9adc3338c682`, original qualification run 51624740996 and independent archive readback run 51625488063 remain preserved. No implementation changes after qualification. SB-14 — Communities, galleries and cannabis culture — is next. Operational SB-21/SB-22 gates remain open.

## SB-14 acceptance register

**CLOSED upon authorized integration — repository-qualified communities, galleries and cannabis culture, 2026-12-24.**

| ID | Qualification boundary | Disposition |
|---|---|---|
| SB14-A | Public/restricted membership and moderation authority | PASS — actual approval, ban/unban, role escalation denial and owner protections |
| SB14-B | Restricted media access and moderation | PASS — local and canonical media bytes, membership revocation, hidden entries, audience-change protection and global-feed isolation |
| SB14-C | Specialized collections | PASS — all eight persisted types, voluntary original and joint contributions, timed collections and event RSVP/cancellation |
| SB14-D | Authorized ecosystem sharing | PASS — explicit consent, actual TLS resolver fixture and finalized public transaction provenance, denied unverified/hidden/duplicate references |
| SB14-E | Contribution eligibility and cross-application duplication prevention | PASS — canonical reward source reuse, single request row, foreign/moderated denial; inherited named cross-app test and exact 35-file closure verified |
| SB14-F | Browser, lifecycle and migration | PASS — actual scoped sessions, migration 011 and restricted grants, owner deletion, authenticated Chromium approved access across four widths and visitor denial |

SB-14 repository qualification complete. Exact candidate `207e18a60e8c0c8dd328659354913eb940f26c1e`; run 51628041357, job 159580134136 passed TestSB14ActualCommunities (3.64s), including migration 011, immutable migrations 001–010, restricted runtime grants, four actual scoped 420ID accounts, public and restricted admission, approval/ban/unban, role escalation denial, owner/moderator controls, eight persisted specialized collection types, event RSVP/cancellation, private photo and member joint-project contributions, cross-account and unauthorized audience-change denial, direct media revocation, general feed/list isolation, public references, verified finalized public Search activity, explicit consent, moderation, owner lifecycle, authenticated Chromium approved-member access at 320/390/768/1440px and visitor denial at 390px, zero page errors. Job 159580134445 passed TestSB10ActualCreatorRewards (6.00s) with actual canonical media delivery to approved restricted member and revocation on ban; public original reward source identity shared across multiple community placements with exactly one request row, foreign and moderated placement review denied, independent organic original unaffected, actual local funded original reward settlement and reorg/reclaim. Existing cross-application duplicate prevention test `testSB10GlobalFingerprintAcrossActualApplications` from SB-10 canonical qualified source `117c6112f42080896cee31247a8fc5d5b28ce3ef` was verified from the original artifact SHA-256, internal manifest, named PASS and 35 byte-identical dependency files; no unchanged Solidity suite was rerun.

Permanent original evidence [qualification/sb14](../../qualification/sb14/): community artifact 17784593942 (39234 bytes), SHA-256 `00cf96a2de5e91e55b6d564a209360c2e45c2185793f3e62ddcb5926de848e1e`, Git blob `e6bd43220f4a98cddc005a169067d1a02c8a5bd3`; canonical-community-reward artifact 17785826810 (1726 bytes), SHA-256 `7c76945518d11fe20e326cd6ca90f045fccd963ddc0b26404bd5ca0ca43bd73d`, Git blob `003b28240612d0421ff958393a3a69f412c04c9d`. Both original ZIPs independently verified for CRC, exact source pins and all nine internal manifest checksums from downloaded bytes. Archive-only run 51628789384 job 159582637627, archive commit `f759bc8ef985d0fbc527e75944dfadb80bd52149`: independent fetched Git repository readback verified 21 archived objects, nine internal member checksums and original ZIP SHA-256/blob identities. Original logs, run/job/artifact metadata, browser screenshot and inherited evidence record retained. Eight intervening main commits through `f74580517de0a154045733c3324bebca7dc7179f` contain only nonoverlapping BongGoggles SP-7 implementation, documentation and evidence; no ShutterBud or shared canonical reward dependency changes. These are preserved by the reconciliation; no functional changes to SB-14 after qualification. Only two directly affected implementation jobs and one archive-only job executed; no corrective/redundant or unrelated qualification.

Limits: authenticated application public communities, restricted names discoverable by design, bounded directory and collection counts, contribution references to published photographs/carousels only; joint projects aggregate member-owned works rather than introducing shared financial ownership. Ecosystem sharing is limited to explicit, verified finalized public transaction references. Existing profile visibility and canonical media rights remain enforced. Local TLS and approved-source fixtures do not establish production provider, operational testnet or live financial activation. Existing SB-21/SB-22 gates remain open.


Owner authorized merge into main and formal closure on 2026-12-24 via PR #1778. SB-14 closes upon authorized integration within the documented repository qualification scope. Exact qualified implementation `207e18a60e8c0c8dd328659354913eb940f26c1e`, original qualification run 51628041357 and independent archive readback run 51628789384 remain preserved. No functional changes after qualification; eight intervening nonoverlapping SP-7 commits retained. SB-15 — Livestreaming and real-time creator engagement — is next. Operational SB-21/SB-22 gates remain open.

## SB-15 acceptance register

**CLOSED upon authorized integration — repository-qualified livestreaming and real-time creator engagement, 2026-12-24.**

| ID | Qualification boundary | Disposition |
|---|---|---|
| SB15-A | Canonical streaming authorization | PASS — actual local registry and scoped issuer fixture, actor/controller and canonical-state enforcement, disabled default |
| SB15-B | Actual visual streaming and bounded media | PASS — actual scanner, WebM normalization, committed sequence, authenticated camera and playback |
| SB15-C | Host/moderator/chat/report/termination | PASS — distinct sessions, role denial, hide/mute/ban, report privacy, outage termination |
| SB15-D | Participation, capacity and recovery | PASS — race-enabled spool, exact retry, three of five concurrent viewers admitted, durable reconnect and expiry |
| SB15-E | Independent live contribution scoring | PASS — exact recording digest, independently approved policy-bound score, runtime write denial; nonmonetary only |
| SB15-F | Optional canonical 420Pay tip | PASS — actual local merchant, invoice, checkout and finalized settlement, unauthorized order denial |
| SB15-G | Recording/replay, lifecycle and responsive browser | PASS — consented replay, revocation and purge, migration 012, host/viewer Chromium across four widths |

SB-15 repository qualification complete: exact candidate `5f6ee3be693bb96015f6afdd14865e8c9d1a13c9`; successful run 51631895280, job 159592982947, all 19 steps successful. TestSB15SegmentSpool (0.01s) and TestSB15ActualLive (9.51s) passed with race detection. Verified immutable migrations 001–011, migration 012 and restricted grants, application build and syntax checks; actual local canonical MediaStreamRegistry420 and Pay contracts, PostgreSQL and six scoped 420ID accounts, TLS issuer fixture, invalid/revoked/foreign grant rejection, canonical retirement and outage denial, actual scanner and bounded WebM normalization, sequence idempotence and reconnect, chat/moderation/report privacy, emergency termination, independent recording-hash-bound score, canonical tip invoice and finalized settlement, capacity race admitting exactly three of five contenders, recording/replay, expiry and host lifecycle purge. Actual authenticated Chromium host camera segment and viewer playback/chat passed at 320/390/768/1440px with zero page errors.

Permanent evidence [qualification/sb15/original](../../qualification/sb15/original/): artifact 17787106405 (86672 bytes), SHA-256 `2c11545f4c9fa873bb111829b8d7e1dcba8fe6a7daf5bf95aab870fc5a8c1019`, Git blob `7c1da02a08c9f7b82a1af011859ebc6c56339875`. Independent download verified original ZIP CRC, exact source pin and all nine internal manifest checksums. Archive-only run 51656114885, job 159673788804, archive commit `94fdf072fb07ed32377297711312aa586130e61a`; independent fetched Git repository readback verified 17 archived objects and all nine internal checksums. Original ZIP, extracted members, full job log, run/job/artifact metadata and initial malformed workflow run 51631843966 (zero executed jobs) retained. No corrective implementation qualification or unrelated qualification was initiated. Ten intervening main commits through `75dc7a8ea4bf213d2ac030dde33d211b56a88b9b` were checked for path overlap; changes are nonoverlapping HSM-R03 market implementation, documentation/evidence and workflow controls. The transitive Solidity imports of the isolated Pay deployment and MediaStreamRegistry were inspected and contain none of the changed market implementations. No functional SB-15 or directly qualified dependency change after qualification.

Owner authorized permanent evidence retention, independent verification, acceptance and roadmap reconciliation, pull request, merge into main and formal closure on 2026-12-24. SB-15 is CLOSED upon authorized integration within its documented repository qualification scope. SB-16 — Moderation, trust, reputation and privacy — is next. SB-21/SB-22 operational gates remain open; no operational streaming infrastructure, issuer provisioning, production financial activation, native-device qualification or new live token reward admission is asserted.

Limitations: bounded delayed WebM segments, single-node spool, configured rather than production-proven capacity, seven-day consented replay and independent nonmonetary scoring. Live provider, multi-node distribution, genuine issuer operation and approved financial activation require separate qualification. See [SB-15 livestream specification](SB-15-LIVE.md).

## SB-16 acceptance register

**CLOSED upon authorized integration — repository-qualified moderation, trust, reputation and privacy, 2026-12-24.**

| ID | Qualification boundary | Disposition |
|---|---|---|
| SB16-A | Reporting and scoped moderation | PASS — independent scoped authority, privacy, duplicate rejection, revision and revocation |
| SB16-B | Emergency content hiding and appeal | PASS — durable restriction, independent appeal reviewer, restoration, restart and foreign rejection |
| SB16-C | Harassment, spam and impersonation | PASS — block gate, repeated-comment rejection, comment hiding and deterministic display-name collision heuristic |
| SB16-D | Age and media delivery | PASS — independently verified adult admission and revocation, local and canonical media gates |
| SB16-E | Advertising and sponsorship/reward authority | PASS — canonical advertising and original-work review source revocation, canonical settlement preserved |
| SB16-F | Trust/Reputation and Arbitration | PASS — actual local canonical Trust and Arbitration contracts, validated Reputation fixture, identity binding and final ruling readback |
| SB16-G | Deletion, retention and audit | PASS — restricted grants, migration 013, bounded retention and deletion |
| SB16-H | Authenticated responsive safety UI | PASS — actual owner/reviewer/foreign Chromium sessions, private report and queue isolation, four widths |

SB-16 repository qualification complete: exact corrected candidate `5177fc4981e746a39a92b713616043bb0279a128`; corrective run 51660190976, all three jobs successful. Job 159687249795 TestSB16ActualSafety (3.44s): scoped moderation, independent appeals, recovery, age admission and revocation, comment spam/impersonation, privacy retention and deletion, real local Trust and Arbitration contracts, validated TLS Reputation projection, authenticated Chromium owner/reviewer/foreign sessions across 320/390/768/1440 px with zero page errors. Job 159687249800 TestSB10ActualCreatorRewards (5.18s): canonical media hide/age admission/revocation and original-work review source revocation. Job 159687249357 TestSB11ActualSponsoredHTTPAndSettlement (24.29s): suspended account canonical advertising delivery denied; canonical settlement preserved. Historical migrations 001–012 and application compilation verified. Initial run 51659691194 failed all three jobs on the same Go package projection-name collision; the alias correction at `8b6e85ded41fdd7a45fc1f7d6880c6373bd444ea` was qualified by the corrective run. Original failures are retained, not counted as passing evidence.

Permanent evidence [qualification/sb16](../../qualification/sb16/): six exact original ZIPs with run/job/artifact metadata, full logs and extracted members. Original artifact IDs 17798980936, 17797214581, 17796459985; corrective IDs 17798354195, 17798272644, 17798164692. Each ZIP matched Actions SHA-256 and exact source pin; all 22 internal checksums and 58 archived objects independently verified from fetched repository bytes in archive-only run 51662181438, job 159693862546, commit `ae085f07f33ac8a3c8763b940cc47c3040a0c8aa`. Seven intervening main commits through `8810a1f5fc88b912e88788c0706d880bc24425e4` contain only nonoverlapping BongGoggles SP-8 application, workflow, documentation and evidence changes. No ShutterBud/shared canonical dependency changes. All retained; no functional SB-16 changes after corrective qualification. No further implementation qualification or unrelated CI required.

Owner authorized permanent retention, independent verification, reconciliation, PR creation, merge into main and formal closure on 2026-12-24. SB-16 CLOSED upon authorized integration within repository qualification scope. SB-17 — Ecosystem integrations and application registration — is next. Operational identity/adult admission, external evidence adjudication, approved Arbitration policies, jurisdiction-specific legal retention and external erasure, canonical provider provisioning and SB-21/SB-22 operational gates remain open.

Limits: deterministic spam and impersonation heuristics, positive adult admission to explicitly classified media, metadata-only moderator evidence inspection, read-only canonical dispute and reputation projection, no automatic financial remedies. Operational legal retention, privacy holds and external service activation remain separate. See [SB-16 safety specification](SB-16-SAFETY.md).


## SB-17 — Ecosystem integrations and application registration

Implementation in progress on `feature/shutterbud-sb17`. Initial candidate `e9dabb1dbf8820a9f0acc7a3f39d44c6b9a0577d`, workflow run 51666049894: compile gate passed; actual integration jobs not yet established as passing. Follow-up `900350b8761832eda265d313b243a2fa6a1fd3d7` replaces Messenger participant database access; `82d431fb7e36ba15e333045cc7450affdd4eb7da` adds AppStore metadata and actual Identity denial fixtures. These changes postdate initial candidate and require scoped qualification.

| Acceptance boundary | Disposition |
|---|---|
| SB17-A — owner-consented reciprocal SmokeSignals and BongGoggles references | Implemented; actual cross-provider qualification outstanding |
| SB17-B — authorized BnB/Travel/DOOBr/LIFTd photography | Source-owned signed grants implemented; actual local source test running on initial candidate |
| SB17-C — Identity/Wallet/Pay/Attention/Cannaseur and Messenger directory | Service clients and confidential Identity routes implemented; economic tests running; Messenger follow-up outstanding |
| SB17-D — Media/Storage/Notifications/Mail/Trust/Reputation/Arbitration | Existing qualified interfaces retained; exact dependency review outstanding |
| SB17-E — Search/Analytics privacy and recovery | Projection implementations and controlled source fixture; qualification running |
| SB17-F — Registry/AppStore/Indexer/Explorer | Immutable descriptor and unsigned proposal, finalized canonical checks and independent projections implemented; local registry job running; exact final candidate and actual receipt verification outstanding |
| SB17-G — service identity, outage isolation, durable recovery | New scoped fixtures; not accepted until successful logs and permanent evidence verified |

No production registration, source consent admission, provider deployment, new Wallet authority, or financial activation. No acceptance closure or merger is asserted. See [SB-17 implementation specification](SB-17-ECOSYSTEM.md).
