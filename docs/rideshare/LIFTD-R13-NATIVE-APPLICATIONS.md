# LIFTD-R13 — Native Android and iOS applications

Status: **CLOSED on merge — 82 distinct affected application tests PASS; Android emulator and iOS simulator qualification PASS.** Baseline R12 closed at 31b56dd00ab17bfecad4695b36868fd56d3ffa60. Candidate e205b22ef0ee4fcf5731d742436030cd72c7548f. No M-MBL-A, MBL closeout L3, physical-device or distribution acceptance asserted yet.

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
| [50751335998](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50751335998) | Both packaged release builds PASS; Android explicit manifest assertion FAIL; iOS native credential assertion FAIL. |

| [50752648047](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50752648047) | Android native assembly, actual APK manifest and native credential/recovery checks PASS; UI traversal failed on off-screen trip status. |
| [50829784613](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50829784613) | Android assembly and APK audit PASS; emulator reached driver status but status was off-screen. iOS native build and entitlement verification PASS, simulator launch failed (FBProcessExit 64). |

Android prebuild now enforces cleartext denial and backup denial through a configuration plugin; release manifest audit is unchanged. iOS archived XCResult diagnostics identify Keychain error -34018 with unsigned simulator fixture. Qualification-only ad hoc signing provides a bundle-scoped keychain group; no distribution credential, shared group, or storage bypass. Bounded actual UI scrolling and stage-specific synthetic-check diagnostics retain the original assertions. 82 prior application results remain intact. Three subsequent original evidence archives and 970 internal SHA-256 entries were independently verified, pending consolidated permanent transfer.

[Original evidence manifest](qualification/r13/MANIFEST.json). Six downloaded ZIPs and 17 internal checksums independently verified; archive-only transfer does not run tests. Failure archives remain classified as failures. Final native same-candidate evidence, platform result, M-MBL-A and MBL closeout reconciliation remain open until successful native qualification is observed.

Existing TN-MBL-1–4 and LT gates remain NOT ACCEPTED. No unauthorized production, passenger, financial, signing or physical-device acceptance.

## Android driver-only correction

The only changed test assertion enables bounded scrolling to locate the real driver status. No application source or APK changes. The next emulator job downloads the original audited APK from artifact 17450831991 and verifies both original ZIP and APK SHA-256; no native rebuild or unrelated tests. iOS simulator launch denial is recorded, not accepted; no iOS rerun is authorized in this operation. Two additional ZIPs and 855 internal checksums independently verified. Final closure requires both native platform qualifications.

## Android acceptance and iOS launch correction

[50834709327](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50834709327): Android emulator integration PASS, using the same previously security-audited APK. Original result archive independently verified (eight checksums). All eleven earlier originals transferred and repository identities verified. iOS launch failure occurred after manual signing, before XCTest could exercise SecureStore; replace post-build signing and the synthetic team identifier with Xcode-managed ad hoc simulator signing and bundle-scoped entitlement expansion. Direct launch preflight and OS diagnostic collection distinguish launch failure from assertion failure. The iOS-only job also searches UI elements in both directions while retaining every original denial assertion. No Android rerun or general regression suite.

## iOS simulator executable entitlement reconciliation

[50837249408 attempt 2](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50837249408/attempts/2): assembly and signature verification passed. The archived build log explicitly shows all three required values in the generated LIFTdPreview.app-Simulated.xcent, and both arm64/x86_64 linker commands embedding XML and DER in __TEXT,__entitlements and __TEXT,__ents_der. The regular host-signature .xcent was intentionally empty. Previous audit read the wrong entitlement container. Corrected qualification verifies the Xcode-generated values against the actual signed executable sections on both architectures and the generated DER; host signature still verified, no re-signing, no permission bypass. Direct simulator launch and existing real OS Keychain, permission and UI checks remain mandatory. Failed original independently verified, not accepted. Android remains qualified; no application source or shared policy changed.

## Final repository acceptance — 2026-12-21

[50849304742](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50849304742) PASS: final Xcode XML/DER executable entitlement audit on arm64 and x86_64, direct launch and actual rider/driver UI and OS integration, one XCTest with zero failures. Android run 50834709327 PASS against the original audited APK; no application source changes between native candidates. All 82 distinct affected application tests retained. All 14 original ZIPs and 1902 internal checksums independently verified; final two exact originals permanently archived. Failed attempts remain historical failures. Owner authorized repository R13 closure and merge. No additional tests or deployment. Existing TN-MBL, LT, physical-device, distribution and separate formal MBL acceptance gates remain NOT ACCEPTED.
