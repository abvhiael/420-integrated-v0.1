# LIFTD-R13 — Native Android and iOS applications

Status: **OPEN — 82 distinct affected application tests PASS; native platform qualification running.** Baseline R12 closed at 31b56dd00ab17bfecad4695b36868fd56d3ffa60. Candidate c65f05d9e3ab5e80f6986184c0997d44b7b1f9af. No M-MBL-A, MBL closeout L3, physical-device or distribution acceptance asserted yet.

## Implemented

- Operational assembly guarded by approved managed testnet configuration, canonical confidential 420ID SSO with PKCE, state-bound one-time exchange and fresh account/role grant verification; preview remains default.
- Rider/driver service adapters are wired into role-restricted native navigation, route/quote/trip state, driver offers, Wallet intent and Pay projection, Travel and Messenger, with server-owned authorization.
- Native SecureStore, installation binding, logout erasure, foreground permission and location requests, privacy-safe notification hints, rejected untrusted deep links, background suspension and interrupted-trip recovery.
- Frozen npm dependency resolution, zero high/critical npm findings (one low and sixteen moderate remain, not waived), compatible Expo template extraction retaining patched tar, shared-policy Metro watch folders, release-bundle preflight and native-only Android/Linux KVM and macOS simulator qualification.
- Controlled-build instructions; real release credentials and external signing/admission remain TN-MBL gates. No actual APNs/FCM delivery, store release, or physical-device acceptance is inferred from controlled consumer or OS fixtures.

## Qualification ledger

| Run | Result |
|---|---|
| [50748797637](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50748797637) | 67 mobile regression tests and exact lock resolution PASS (superseded by 72 mobile tests below). |
| [50749694227](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50749694227) | 72 mobile + 10 backend/Identity/PostgreSQL tests PASS; Android KVM permission and iOS tar template extraction failures. |
| [50750231168](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50750231168) | Native setup corrections worked; both release assemblies failed at shared policy Metro resolution. |
| [50751335998](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50751335998) | Native-only bundle correction running. Previous application checks retained; no unrelated suite required. |

[Original evidence manifest](qualification/r13/MANIFEST.json). Six downloaded ZIPs and 17 internal checksums independently verified; archive-only transfer does not run tests. Failure archives remain classified as failures. Final native same-candidate evidence, platform result, M-MBL-A and MBL closeout reconciliation remain open until successful native qualification is observed.

Existing TN-MBL-1–4 and LT gates remain NOT ACCEPTED. No unauthorized production, passenger, financial, signing or physical-device acceptance.
