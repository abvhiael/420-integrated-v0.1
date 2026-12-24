# ShutterBud canonical roadmap

Revision 1; SB-01 through SB-10 closure 2026-12-23; preserves the December 22 22-stage sequence. No milestone is closed without matching qualification evidence and authorized integration.

| Phase | Scope | State |
| --- | --- | --- |
| SB-01 | Application architecture and canonical scope | CLOSED — qualified, archived and integrated |
| SB-02 | Branding and interface | CLOSED — qualified, archived and integrated |
| SB-03 | 420ID and account lifecycle | CLOSED — qualified, archived and integrated (restricted account service) |
| SB-04 | Persistence and social graph | CLOSED — qualified, archived and integrated (restricted service) |
| SB-05 | Photography and publishing | CLOSED — qualified, archived and integrated (restricted service) |
| SB-06 | Stories and Reels | CLOSED — qualified, archived and integrated (restricted service) |
| SB-07 | 420Media and 420Storage | CLOSED — qualified canonical repository integration, archived and integrated |
| SB-08 | Feeds, discovery and communication | CLOSED — qualified repository integration, archived and integrated |
| SB-09 | Attention economy and economic contract specification | CLOSED — owner-approved repository design freeze, qualified and integrated |
| SB-10 | Creator contribution rewards | CLOSED — repository-qualified, archived and integrated within documented scope |
| SB-11 | Opt-in Cannaseur sponsored attention | Pending |
| SB-12 | Creator Studio, analytics and monetization | Pending |
| SB-13 | The Darkroom and advanced creative tools | Pending |
| SB-14 | Communities, galleries and cannabis culture | Pending |
| SB-15 | Livestreaming and real-time creator engagement | Pending |
| SB-16 | Moderation, trust, reputation and privacy | Pending |
| SB-17 | Ecosystem integrations and application registration | Pending |
| SB-18 | Native Android and iOS applications | Pending |
| SB-19 | Security, economic integrity and adversarial qualification | Pending |
| SB-20 | Performance, recovery and pre-testnet closeout | Pending |
| SB-21 | Operational testnet deployment and qualification | Pending |
| SB-22 | Post-Genesis production launch | Pending |

SB-20 is repository qualification only. SB-21 requires real deployed testnet services/contracts, Wallet authorization, funded fixture campaigns, recovery and verified receipts; mocks cannot satisfy it. SB-22 requires Genesis, approved production registration, legal/privacy/advertising and jurisdictional approvals, funded campaigns, Wallet qualification, signed distribution releases, monitoring and rollback, and archived evidence. No finance or external activation until relevant implementation and operational gates pass. SB-11 is the next implementation milestone. SB-01 exact-head evidence: ../../qualification/sb01/; run 51435523998.

SB-02 evidence: ../../qualification/sb02/; initial run 51440051010 (partial success, browser failed), corrective run 51441496099 (60/60 browser combinations), independent archive run 51442436701 (success).

SB-03 evidence: ../../qualification/sb03/; run 51444259801 (seven named tests passed; original artifact and independent readback verified). Production identity activation remains gated on actual provisioned central client, credentials, dedicated database and trusted same-origin proxy/callback integration.

SB-04 evidence: ../../qualification/sb04/; run 51447506255 (three named tests passed, original artifact and independent readback verified). Live database provisioning, operational deployment and comprehensive browser/disaster recovery remain separate gates.

SB-05 evidence: ../../qualification/sb05/; run 51454137281 (initial partial pass, restriction failure), run 51454856467 (corrective backend and SB-04 regression passed, mobile browser overflow failed), run 51456380883 (authenticated Chromium and four widths passed). All original artifacts retained, verified readback; backend unchanged by final CSS correction. Canonical media/storage, operational infrastructure and activation remain separate gates.

SB-06 evidence: ../../qualification/sb06/; initial run 51459601697 failed caption validation; run 51462045150 passed backend and affected SB-05 regression but failed browser string polling under CSP; run 51469397211 failed separate API-client hostname resolution at final CSP-header assertion; run 51469870606 passed actual authenticated Chromium playback and responsive layouts, with application source unchanged from qualified backend. All five original artifacts retained and independently verified. SB-07 remains canonical Media/Storage and stronger decoder isolation; no operational activation claimed.

SB-07 evidence: ../../qualification/sb07/; run 51473784331 passed scoped shared Media authority/lifecycle, actual canonical provider integration, SB-05/SB-06 regressions and restricted-mode authenticated Chromium regression. Original engine and browser artifacts permanently retained and independently verified. Canonical-mode service composition, live issuer/Wallet/Storage provisioning, approved production scanning and decoder isolation, canonical-mode browser end-to-end and live retirement/recovery remain SB-21 operational acceptance gates. No live activation; two-rendition delivery, not HLS/DASH.

SB-08 evidence: ../../qualification/sb08/; run 51480752799 failed integration fixture compilation after Mail and runtime/syntax checks passed. Corrective run 51483913530 passed actual social experience, affected SB-05/SB-06 regressions, canonical local Messenger lifecycle, and authenticated Chromium feed/search/filter/notice regression; prior passing evidence retained after source comparison. All three original ZIPs and 13 member checksums independently verified. Dedicated positive trending-gallery coverage remains a repository qualification gap; deployed owner routes, verified Mail consent directory, live Search/Notifications/Mail/Messenger, Wallet and device provisioning, and encrypted browser end-to-end remain SB-21 gates. No live activation.

SB-09 evidence: ../../qualification/sb09/; run 51500286226, exact source 8d691e1dac324dd7c82d5c1f741f5d430f33dc1b, 169/169 reference cases passed, 50 source pins verified, four artifact member checksums and independent original ZIP readback verified. See SB-09-ECONOMICS.md. Owner-approved repository design freeze, no live financial approval or activation; shared original-work and sponsored admission changes are mandatory SB-10/SB-11 implementation scope. SB-10 subsequently qualified; SB-11 is next.

SB-10 evidence: ../../qualification/sb10/; workflow 51507761594, candidate 117c6112f42080896cee31247a8fc5d5b28ce3ef; 64 Solidity tests across seven affected suites (including two 128-run fuzz cases), four Wallet-plan tests and one actual PostgreSQL/420ID/canonical Media/local EVM integration passed; 7 member checksums and both original ZIP SHA-256 digests independently verified. The funded application-level end-to-end qualification covers PHOTO only. CAROUSEL and REEL funded settlement are verified in actual local Solidity contract tests; full application-to-chain journeys for those two types remain required before activation. The Reel upload provenance is checked in the actual integration. Wallet tests exercise four transaction-plan cases, not an actual browser Wallet round-trip. The Python reviewer was syntax-checked and its field derivation exercised by the local PHOTO journey; a standalone reviewer suite and broader browser/Wallet adversarial qualification are not claimed. The scoped integration runs the canonical-media fixture with creator rewards, not separate complete SB-04/05/06/08 regression suites. The CI immutability command refers to 006_experience.sql instead of 006_social_experience.sql; the actual migration 006 is unchanged in the candidate and must be explicitly checked in merge verification. Solidity compiler warnings were reported, not errors. Carry remaining repository coverage into SB-19/SB-20 and before activation, and real network journeys into SB-21. The governed predecessor cutover test proves behavior with fixture history; completeness of real historical source/fingerprint/usage and liability manifests, actual revoked grants and deployment bindings remain independent operational gates. Source changes after review require timely revocation/current consent and expiry; the contract cannot independently inspect private live app state. Restricted executable projects only; canonical Media composition is required for new review. No live rates, funding, registration, grants, external settlement or financial activation approved or executed.
