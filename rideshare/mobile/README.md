# LIFTd native mobile

The shared React Native/Expo SDK 54 Android and iOS application defaults to **nonproduction preview**. The R13 operational assembly uses canonical 420ID confidential SSO, fresh role-scoped authority, and existing server-owned rider/driver/Wallet/Pay/Travel/Messenger boundaries. No public ride, real payment, production credential or dispatch admission is enabled by the mobile app.

## Frozen build preparation

Use Node 22, Java 17 for Android and Xcode/CocoaPods on macOS for iOS. In this directory:

```sh
npm ci --ignore-scripts --no-audit --no-fund
npm run check
# Preview qualification (no live API):
export LIFTD_NATIVE_QUALIFICATION=1
npx --no-install expo export --platform android --output-dir /tmp/liftd-android-bundle
node test/expo-native-prebuild.mjs android
(cd android && ./gradlew :app:assembleRelease -PreactNativeArchitectures=x86_64 --no-daemon)
# On macOS, use the same locked npm input:
npx --no-install expo export --platform ios --output-dir /tmp/liftd-ios-bundle
node test/expo-native-prebuild.mjs ios
(cd ios && pod install)
```

The native prebuild helper adapts the exact SDK 54 CLI to the security-patched tar 8 dependency in disposable node_modules. Metro uses the existing shared policies and SDK directly, without cloning or weakening them. Android x86_64 is emulator qualification only, not a physical-device release. Build iOS against the generated workspace with Release configuration, iphonesimulator SDK, and CODE_SIGNING_ALLOWED=NO for simulator qualification.

## Controlled testnet packaging

Use an independently approved managed JSON file via LIFTD_NATIVE_CONFIG_FILE containing exactly apiOrigin (approved HTTPS .420integrated.org origin), environment (testnet), and releaseSha (40 lowercase hexadecimal characters). Do not store credentials in this file; do not set LIFTD_NATIVE_QUALIFICATION for distribution. A managed configuration never enables public transport or financial admission. Reuse the exact npm lockfile, retained CocoaPods resolution and qualified native toolchain. Audit the generated native manifests and bind release provenance to the actual approved backend SHA. Actual arm64/device assembly, Android release signing, Apple signing/provisioning, TestFlight/internal distribution and physical-device installation require independently approved identities and testnet environment; do not treat emulator APKs or unsigned simulator apps as distribution acceptance.

See [R13 implementation and evidence](../../docs/rideshare/LIFTD-R13-NATIVE-APPLICATIONS.md) and the existing TN-MBL-1–4 gates. Native background operation is intentionally suspend/revalidate, not background location tracking. Native notification permission and privacy-safe hints do not certify actual APNs/FCM delivery.
