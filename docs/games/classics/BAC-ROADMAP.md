# Baccarat implementation roadmap

Authority: [BAC-01](BAC-01-RULES.md); [acceptance register](BAC-ACCEPTANCE.md). Catalogue remains planned until publication gates. 

| Milestone | Title | Acceptance scope | Status |
| --- | --- | --- | --- |
| BAC-01 | Canonical rules and architecture | Versioned identity, rules, shoe, settlement, architecture, UI, fixtures and register; integrated specification. | Closed — verified integration; [closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/1ab964068d479e569d0c0f9abf93e112afed3c71/qualification/692117a515b20664ad0b1fc59e0fe38cf46fdfc3/bac01-closure/receipt.json) |
| BAC-02 | Artwork reconciliation | Verify 171 uploaded PNGs; alpha, equal card sizes, rank/suit, names, missing/misaligned decor and icons, registry/checksums, actual rendering. | Closed on verified integration — [artwork qualification](BAC-02-ARTWORK.md) |
| BAC-03 | Deterministic engine | Card values, naturals, complete matrix, phase transitions, replay and shared JSON fixtures. | Qualified source; closure on verified integration — [evidence](https://github.com/abvhiael/420-integrated-v0.1/blob/d73c823956cc16f18679c2740a5673f2a43678fc/qualification/4dcfb060277939a1ac65493b6e58d85eb1d1ca38/bac03-local/receipt.json) |
| BAC-04 | Shoe and dealing | 416 unique cards, shuffle, burn, cut, conservation, replacement and persistence. | Pending |
| BAC-05 | Chip accounting | Selection, reserve, exact commission, push, refunds, idempotency and free reset. | Pending |
| BAC-06 | Gameplay interface | Full-screen table, character-safe overlays, dynamic controls, sidebar, rules, accessibility, navigation and planned catalogue metadata. | Pending |
| BAC-07 | Local gameplay | Wallet-free practice and computer table, customization, persistence, recovery, endurance. | Pending |
| BAC-08 | Multiplayer backend | Existing authenticated service, shared shoe, independent balances, atomic settlement, authorization, parity and reconnect. | Pending |
| BAC-09 | Multiplayer frontend | Lobby, private invitations, seating, countdown, chat, synchronization and multi-browser recovery. | Pending |
| BAC-10 | History and tournaments | Five descriptive roadmaps, statistics, fixed-round free competition, equal balances, persistence and ties. | Pending |
| BAC-11 | Integrated qualification | Affected browser, desktop/tablet/mobile, accessibility, security, persistence, build and delivery; archive exact evidence. | Pending |
| BAC-12 | Publication and closure | Cloudflare Pages, local live play, catalogue, live backend and multiplayer where available, evidence and formal closure. | Pending |

Reuse existing BongGoggles account/social and local game infrastructure. Local publication may proceed independently of unavailable online infrastructure only with explicit release gating and a retained testnet obligation; do not claim live multiplayer without verification. No added paid hosting. Follow repository qualification policy: dependency-aware checks, exact SHA, separate evidence archive, no redundant unrelated runs, merge verification and closure. Preserve approved artwork. BAC-02 artwork acceptance passed. BAC-03 standalone engine and shared fixtures passed exact-source assertions; BAC-04 through BAC-12 remain outstanding.
