# PB-R16 — iOS application reconciliation

Status: implementation committed, actual iOS Wallet/Identity owner authentication PASS; SDK and simulator qualification in progress.

## Implemented acceptance scope
- PB-R16.01: XcodeGen project, stable bundle identifier, iOS 17 minimum, Swift 5 language mode, Xcode test schemes, existing brand asset, injected API/link host. Debug simulator build intentionally has no AppIcon catalog; distribution icon and production signing are separate.
- PB-R16.02: functional SwiftUI Home, Profile, Discover, Matches, Messages, Activity, Safety, Settings and Membership screens; server-controlled navigation and contextual controls.
- PB-R16.03: bounded native HTTPS transport with no cookies or redirects, exact ios-v1 transport admission on shared Wallet owner, challenge validation, Keychain device-only bearer storage and owner revocation.
- PB-R16.04: profile editing, PhotosPicker and bounded media upload, authorized media preview, reorder/remove and audience controls.
- PB-R16.05: discovery and coarse-area preferences, consent-epoch relationship operations, server-confirmed matches.
- PB-R16.06: CryptoKit canonical Messenger proof, P-256 ECDH/HKDF/HMAC/AES-GCM, device lifecycle and ciphertext retry records, text send/read/ack/report, foreground notification feed and preferences.
- PB-R16.07: contextual block/report/unmatch, profile visibility, account deactivation/deletion, verification indicators and exact dual-currency membership display.
- PB-R16.08: scene and connection revalidation, epoch checks, memory-only derived views, background clearing.
- PB-R16.09: exact injected HTTPS universal-link host/path validation, no query/fragment/credentials/alternate port, associated domains entitlement.
- PB-R16.10/11: actual Xcode compilation, isolated TLS iPhone simulator hosted-model consumer journey, and XCUITest welcome/navigation gates. Final evidence pending.

## Qualification and scope boundaries
The actual local iOS transport owner test (run 53253247714 job 164915159485) passed signed Wallet proof, independent adult eligibility, replay denial, same-account recovery and revocation across native and browser sessions. The Android and web clients retain their existing authority and passing evidence; the only native edge change is an explicit ios-v1 allowlist member. No new authority or external signer is introduced.

Initial iOS job 164915159677 failed at the asset compiler because the original project specified a nonexistent AppIcon set. Corrective job 164915644455 passed that stage and identified SwiftUI multi-variable @State declarations and report-view initialization. Source f54e8824ec4ee91b84d86c14038b63d470d2c168 corrects the remaining compile findings; iOS-only run 53253523783 is active. Both failed logs and the passing owner-auth log are permanently archived. No repeat of the successful owner test is required.

The iOS application does not store Wallet signing keys or automatically approve transactions. As with PB-R15, current upstream native Wallet connection intents do not implement the signing/result callback; explicit external message signature and validated transaction request export/reconciliation are supported. Physical iOS builds require a Secure Enclave P-256 key; the simulator-only Keychain software-key path exists for local qualification and is not used on devices. No device hardware or live Apple signing credentials are supplied. Native foreground notifications are supported; APNs background delivery, real associated-domain verification, physical-device Wallet interoperability, production signing/store distribution and deployment are external gates. Attachment save/send and membership checkout remain supported via the existing web client, not claimed as native checkout or attachment delivery. The simulator HTTPS fixture uses controlled Wallet signatures and server state but exercises real Swift transport, Keychain and CryptoKit; actual Wallet authority is qualified separately. No live transactions, Render or Neon production compute are initiated. No unrelated CI authorized.

## SDK compilation evidence

Run 53253523783 job 164916025820 completed the unconfigured simulator build successfully using Xcode 16.4/iOS SDK 18.5. The isolated simulator test step is still executing. Independent device-only compile [run 53253887111](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53253887111), job 164917175497, PASS (`PB_R16_PHYSICAL_SDK_COMPILE_PASS`, BUILD SUCCEEDED). The generic iOS build compiles the physical-only Secure Enclave path without signing; it does not demonstrate operation on physical hardware. Source is identical to the simulator candidate except documentation and temporary workflow selection. No unrelated Android, browser, contract or infrastructure qualification repeated.
