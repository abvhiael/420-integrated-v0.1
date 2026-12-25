# ShutterBud native clients — SB-18

Android and iOS packages use the application identity `org.integrated420.shutterbud`. The canonical account surface remains on the first-party HTTPS origin; native UI integrates camera, document/photo selection, private draft staging, media playback, system sharing, Wallet handoff and device notifications. The account workspace is an embedded first-party web surface, not an independent account authority.

## Build and qualification

- Android: JDK 17, Gradle 8.9, SDK 35. From the repository root: `gradle -p shutterbud/mobile/android :app:assembleDebug :app:assembleDebugAndroidTest :app:assembleRelease :app:bundleRelease`. Release APK and AAB are unsigned. The scoped Android workflow installs the packages on an API 35 emulator, runs the native instrumentation tests and compares clean repeat release package bytes.
- iOS: Xcode 16.4 and XcodeGen. Run `xcodegen generate` from `shutterbud/mobile/ios`, then build the ShutterBud scheme for device and simulator. The scoped iOS workflow builds an unsigned device app, compares clean repeat app file hashes and runs simulator unit/UI tests with separate simulator entitlements.
- Backend: the dedicated SB-18 workflow compiles the changed executables, tests the affected shared account gateway and Notifications registry, and exercises native session redemption, upload recovery, media and push against isolated PostgreSQL databases.

## Authority and recovery

420ID authenticates through a system browser with a state- and proof-bound one-time handoff. Only the app-scoped opaque session is retained in the Android Keystore-backed vault or iOS device-only Keychain. The native client revalidates the current subject before accessing private data. Wallet is optional and opens the canonical Wallet HTTPS origin; no financial or signing authority is granted to ShutterBud.

Native drafts accept PNG/JPEG (up to 2 MiB) or WebM (up to 12 MiB); camera captures are bounded JPEGs. Alternative text is mandatory, and video requires WebVTT captions. Native transfer stages encrypted bytes and metadata, checks content SHA-256, and resumes from the authoritative server offset in 512 KiB chunks. Android uses WorkManager; iOS uses BGProcessingTask and foreground resume. OS background scheduling is discretionary, not a guaranteed immediate transfer. The source is a private draft until separately published using the account surface. Android uses native VideoView; iOS uses AVPlayer with a bounded, rights-checked transient MP4 rendition of the canonical WebM.

Push requires account consent, OS permission and provisioned FCM/APNs configuration. The dedicated ShutterBud device authority rechecks session and current consent; notification payloads are generic private-update hints. Release signing, store distribution, actual FCM/APNs credentials, verified public-domain association files and real-device permission/handoff tests remain operational qualification requirements. Simulator/emulator evidence is not physical-device or production delivery evidence.

## Status

All three scoped repository qualification workflows passed against `f32e92030a11cc67e97365897829246732143572`. Permanent evidence: [qualification/sb18](../../qualification/sb18/), three ZIPs, 28 internal checksums and 18 independently verified Git objects, run 51703783869. SB-18 closes upon verified owner-authorized integration; SB-19 is next. No production release is enabled.
