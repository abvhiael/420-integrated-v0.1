# PB-R15 — Android application reconciliation

Status: native implementation committed, actual owner authentication PASS, SDK debug APK PASS and independently verified; final emulator evidence and integration pending.

## Implementation

| Acceptance | Source implementation |
| --- | --- |
| PB-R15.01 | AGP 8.7.3, Gradle 8.10.2, Kotlin 2.0.21, JVM 17, Android SDK 35/minimum 34, explicit SDK provisioning |
| PB-R15.02 | Native Activity, responsive scrollable navigation and dedicated branded screens |
| PB-R15.03 | Native-only TLS Wallet challenge/completion routes, same independently owned proof, bearer grant protected by unlocked-device AndroidKeyStore AES-GCM, sign-out/revocation |
| PB-R15.04 | Eligibility-gated profile editing, Android document-picker media, bounded multipart, private photo read, reorder/remove, audience preview |
| PB-R15.05 | Server discovery preferences/page, profile cards, current consent epoch for like/pass/unmatch, server-confirmed matches |
| PB-R15.06 | Canonical Messenger device/pair context, Wallet proof, nonexportable AndroidKeyStore P-256 ECDH, HKDF/HMAC, AES-GCM, encrypted retry record, register/rotate/revoke, text send/read/ack/report, canonical Wallet transaction descriptor and explicit reconciliation; current notification feed/open/preferences |
| PB-R15.07 | Contextual block/report/unmatch, field/profile visibility, account deactivation/reactivation/deletion, verification presentation, membership display |
| PB-R15.08 | Route/session epochs, private view clearing on background, current-session/eligibility revalidation, denial handling, connectivity callback |
| PB-R15.09 | Injected HTTPS host, allowlisted paths and rejection of query/fragment/credentials/port, manifest autoVerify, server-gated route revalidation |
| PB-R15.10 | Ordinary APK built from source and independently checksum-verified; fixture variant and instrumentation APK compiled |
| PB-R15.11 | API 35 emulator boot and native UI journey through profile creation verified; photo upload, authorized photo reading, activation and discovery preview passed in corrective journey; current-view instrumentation requalification pending |

The Android source has no embedded production endpoint, owner credential, Wallet signing key or development certificate. The native edge is distinct from the browser cookie edge; the same independently verified Wallet proof and Identity admission are required. Native responses contain an owner grant only after proof, do not set cookies, reject browser-origin/cookie/Fetch Metadata admission, preserve server-side rate limits and revoke grants through the Wallet owner. No new authority is minted by the Android app.

## Wallet and device boundary

The existing native 420Wallet `AndroidDappHandoff420.kt` and `MainActivity.kt` implement bounded verified-link connection intent parsing, but do not provide a completed dApp message-signing callback or transaction-result callback. The Android consumer therefore implements an explicit external compatible-Wallet signature entry and validated transaction-descriptor export/reconciliation path; it never pretends to have signed, broadcast or finalized a transaction. Automatic native Wallet approval/return requires an independently qualified Wallet owner/device transport. The local auth test uses actual Wallet owner signatures; the emulator uses controlled fixture signatures and real Android cryptography. Sending encrypted text is supported; encrypted attachment saving/sending and full mobile membership checkout remain on the supported web client. Native foreground notifications are implemented; APNs/FCM provider enrollment/background push is a later live gate. The approved deployment API host and link host, production signing certificate and corresponding Digital Asset Links statement, real-device passkey/Wallet interoperability, live network and store distribution are not asserted by this milestone. No production API, production credentials, Render or Neon compute are used.

## Qualification to date

Initial run 53231051713: actual local Wallet/Identity TLS and disposable PostgreSQL native authorization job 164843969717 PASS, including signed proof, replay rejection, independent adult eligibility, recovery and cross-client revocation. Android job 164843969440 failed before compilation because sdkmanager was absent. Android-only corrective run 53231178419 job 164844387671 provisioned command-line tools but the setup action's default obsolete tools package failed. Corrective run 53231284189 explicitly selects current platform-tools, SDK 35, build-tools 35 and emulator; initial Android SDK/source/build stage PASS. Emulator result pending. Passing auth evidence is retained without re-running.

Build with approved configuration: from `puffbuddies/mobile/android`, run `gradle :app:assembleDebug -PPUFFBUDDIES_API_BASE=https://<approved-host>/api/puffbuddies/v1 -PPUFFBUDDIES_LINK_HOST=<approved-host>`. The ordinary debug APK built without these parameters deliberately does not connect. CI separately provisions a disposable fixture certificate and endpoint only in its emulator test variant; these are not committed or included in the ordinary APK.

## Retained artifact and corrective evidence

- Ordinary APK: [artifact 18438083093](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53231284189/artifacts/18438083093). Archive SHA-256 `f65bf45d06753e95fed0b6b7bc4332c9ff8deee0c17dbcc517bf5a500166b5b1`; APK SHA-256 `615cedac9e915a7787868a52f436a5eb6e010a8cb35ac6a0d5abd29653e9dddf`, 2,559,693 bytes. Both independently recomputed from downloaded bytes. APK ZIP integrity passed; no fixture assets in the APK.
- Run 53231284189 SDK and ordinary APK steps PASS; emulator booted, then Gradle was incorrectly invoked at repository root. Run 53231778474 corrected project directory, compiled both fixture APKs and executed the emulator test, which reached profile creation but failed at `View photo 1`. Archived job 164846306270 and independently downloaded evidence artifact 18438608923 establish this failure. No application crash or fixture-server assertion appeared in its captured logs.
- Test-only correction `58bd91b6db7cbdc07c0e1a11343c4a430e1b1461` adds picker MIME/category matching and checks the interception occurred; also improves UI failure diagnostics and waits for the prior discovery response before injecting denial. No production source changed. Focused corrective run [53232443059](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53232443059) completed with a stale UIAutomator object failure at discovery relationship action (job 164848422369); native-auth and ordinary APK qualification retained.

- Run 53232443059: corrected picker interception and photo upload, authorized photo reading, profile activation and discovery preview progressed successfully; stale accessibility node exception occurred at `Pass Juniper`/`Like Cedar` (ConsumerJourney line 77). [Evidence artifact 18438663980](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53232443059/artifacts/18438663980). No fixture assertion appeared in the archived fixture log. Corrective instrumentation `23115ad182ac02217bb2e3f7dc2e834030aed48d` executes the actual current native hierarchy on the UI thread, retaining functional assertions and confirmation-dialog UI checks. [Run 53233176649](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53233176649) started for that correction. Compare from ordinary APK source `bc425419261221f19d8518e6efd32751bf31fdf8` confirms changes only to tests, workflow and evidence. No production-source change; no unnecessary ordinary APK or owner auth requalification.
