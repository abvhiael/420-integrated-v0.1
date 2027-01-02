# PB-R14 — Complete web application and user experience

Status: consumer application implemented; focused browser qualification in progress. Do not close until browser evidence and integration are verified.

## Scope and architectural decisions

The original PB-11 single-page qualification client is now a routed, responsive consumer web experience. Existing PuffBuddies artwork is retained: the original `puffbuddies-logo.webp` and `puffbuddies-favicon.png` are included in the actual static build. The consumer shell uses a green/cream palette, desktop/sidebar navigation and mobile scrollable navigation. This is a repository design decision, not a claim of owner-approved final artwork or production publication.

| Acceptance | Repository implementation |
| --- | --- |
| PB-R14.01 | Existing logo/favicon in source and distribution; no invented external assets |
| PB-R14.02 | Responsive screen shell with authorized navigation, history and focus management |
| PB-R14.03 | Welcome, Wallet login, independent eligibility and guided profile entry |
| PB-R14.04 | Profile editor, optional detail/preferences sections, server-confirmed readiness and activation |
| PB-R14.05 | Authorized photo upload, order/removal, current gallery, audience preview |
| PB-R14.06 | Recommendation cards, bounded authorized photo reads, expanded modal profile, private filters and continuation |
| PB-R14.07 | Current consent epoch on Like/Pass/unmatch; mutual match feedback only from server |
| PB-R14.08 | Match-selected Messenger workspace, encrypted device management, message composer and transcript, contextual safety |
| PB-R14.09 | Activity center, unread status, validated notification navigation and preferences |
| PB-R14.10 | Profile/match/conversation block/report/unmatch controls, private report context, independent staff review and appeals |
| PB-R14.11 | Profile and discovery preferences, visibility, participation, deletion status and session controls |
| PB-R14.12 | Server-offered Free/Plus/Premium, exact USD and native units, pending quote, explicitly opened canonical hosted checkout, cancellation |
| PB-R14.13 | Loading, empty, offline, denial and retry presentation; private state cleared on sign-out/offline |
| PB-R14.14 | Semantic landmarks, skip-to-content, keyboard/focus management, native dialog and visible focus |
| PB-R14.15 | Actual built browser journeys across Chromium, Firefox, WebKit and desktop/tablet/mobile viewport sizes; evidence must pass |

## Authority preservation

The new shell controls presentation only; it does not grant eligibility, profile visibility, paid features, matches, messaging or safety bypass. Existing same-origin no-store API, Wallet challenge, consent epoch, Messenger encryption/device proof, notification authority, premium billing and server lifecycle remain the owners. Private card photos are fetched through existing authorized profile preview/media reads, never public object URLs. Photo queue is bounded and checks the current request/session/generation; changed or denied authority clears derived views. The dialog and conversation are cleared on navigation or invalidation. No new browser authority storage or third-party trackers were added. Existing encrypted-device key storage remains separately scoped to Messenger.

The browser fixture is synthetic: approved API-shaped replies and a test Wallet provider allow browser interactions without any live credentials or real account. Browser WebCrypto and local encryption/decryption are real; payment link is validated but not visited or paid. Retain PB-R06–R13 actual owner/backend/Pay/PostgreSQL evidence; do not repeat those suites solely for frontend changes. Live integration and deployment remain separate PB-17/R17/R19 obligations.

## Qualification

The first scoped run 53225829515 passed static checks, production build and 26 web tests (job 164827098888). Browser jobs exposed an image-decode timing and initial deep-link focus assumption; corrective browser-only run 53226287395 targets actual built screens with explicit keyboard skip behavior and decode wait, preserving the 26 passing results. Additional corrective evidence, if needed, must be retained accurately.

No unrelated game, ResourceProtocol, Resource 8A8, contract, infrastructure, Render or Neon qualification is authorized for this web-only milestone.
