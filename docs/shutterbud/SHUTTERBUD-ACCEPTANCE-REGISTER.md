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
