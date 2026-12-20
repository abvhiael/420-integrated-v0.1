# MBL-6 — working requirements and qualification ledger

Status (2026-12-20 reconciliation): MBL-6 merged #766 at implementation head 1beca9dca09aa18c914eea5f6f8674b9ac59e62e; recorded Level 1 PASS, iOS interactive Level 2 PASS, Android interactive Level 2 FAIL (emulator boot/ADB). M-MBL-A NOT QUALIFIED. Current mobile subtree matches that head; full shared-input equivalence and independent artifact verification are not established. No production, distribution or physical-device acceptance.

| Requirement | Current evidence | Required before completion |
| --- | --- | --- |
| Native permissions | Preview manifest requests no Android permissions; iOS ATS denies arbitrary transport | Generated Android manifest / Info.plist permission audit on exact SHA; explicit denial matrix |
| Encrypted credentials | Existing SecureStore with WHEN_UNLOCKED_THIS_DEVICE_ONLY | Corruption/key loss/reinstall/migration and durable erasure tests on both native targets |
| Logout and private erasure | Separate session and identity keys; native-lifecycle.ts invokes two-key erasure in finally on logout/recover | Wire into operational App.tsx lifecycle; verify actual device failure semantics, backend retention remains independent |
| Background | App and driver preview suspend upon background | Simulator lifecycle/revocation/return-to-foreground tests |
| External links | Only preview OAuth scheme; strict callback parser added | Integrate with native auth callback and reject all unauthorized incoming links; associated-domain links require verified domain ownership |
| Accessibility | Basic labels, live regions and ≥48 dp controls | Actual TalkBack/VoiceOver, contrast, dynamic-type, reduced-motion and focus/error audits |
| Crash recovery | Fresh session authorization and server-owned transitions; pure recovery guard | Interrupted ride, offer, payment, quote and consent simulator integration; server receipt tied to exact command |
| Supply chain | Expo ~54; committed package-lock.json; existing workflow uses npm ci | Review locked dependencies and provenance; no duplicate lockfile creation |
| Android/iOS builds | Debug Android and no-signing iOS simulator build previously passed at MBL-5 | Exact-SHA artifacts, generated native config audit, reproducible dependency restore |
| M-MBL-A Level 2 | Workflow and native interactive tests exist; PR #766 records iOS PASS and Android infrastructure FAIL | Repair Android emulator qualification and verify equivalent same-candidate inputs; operational App.tsx still preview-only |

Prohibitions: no public rides, payment custody, live dispatch, production endpoints, fake acceptance, reuse of previous qualification as MBL-6 PASS, or global unrelated suites.

External gates remain TN-MBL-1 through TN-MBL-4 and LT-02/03/04/05/08. Level 3 only after implementation and Level 2 reconcile.
