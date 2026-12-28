# PT-05 — Chill Zone jackpot and accounting

Status: QUALIFIED AND CLOSED (2026-12-25, effective on main merge) — authoritative jackpot accounting and durable local version-store scope.

The jackpot is match-scoped, with a version-3 state, explicit match ID and command sequence. The deterministic compatibility constructor is for local fixtures; production callers supply a unique ID and trusted seed. Every accepted command is match-bound and sequence checked. State transitions clone the input and publish only after reconciliation. The journal is append-only under the engine: every contribution, partial bankruptcy payment/write-off, and Chill Zone landing (including an empty pot) has an immutable obligation ID derived from match, originating command sequence, source reason and source index/card ID. Actual paid amounts, original due amounts, write-offs, posting sequence, payer/recipient seat, denomination counts and resulting pot balance are recorded. No client-supplied amount or collection command exists.

Tax, licensing, mandatory/voluntary bail and fixed or asset-based High Risk penalties enter the same journal. The PT-04 card explicitly paying opponents remains an opponent transfer; non-jackpot economy retains PT-03/PT-04 rules. Unpaid obligations do not increase the pot; settlement posts the original obligation once, and bankruptcy credits only actual cash with the remainder recorded as written off. Landing on Chill Zone transfers the full balance and existing bill inventory atomically, never merely passing through. Each contribution uses deterministic descending denominations 500,100,25,10,5,1, preserving the deposited physical bill counts rather than silently exchanging them. No real money. No active public match or animation changes.

Reconciliation reconstructs the pot and bill inventory from the complete journal, checks source identities, unique obligation IDs, balances, ordering and outstanding debt linkage. Trusted persisted state is required; validation is not authentication or proof against an attacker rewriting a coherent history. Version-2 snapshots are not silently migrated; there are no activated PT-04 matches. Qualification exercised all affected engine paths, replay, durable recovery and exact JS/Go parity.

## Durable authoritative storage
The Go VersionStore writes one immutable, synchronized JSON version per accepted command to a private local directory. Atomic no-replace hard-link publication acts as the compare-and-swap for independent processes on the same filesystem. Creation rejects reused match IDs, concurrent contribution or payout commits at the same sequence yield one winner, and stale commands after restart are rejected. Load verifies the contiguous version sequence and latest state; Audit replays every command from the initial seed and compares complete states. A failed/uncertain write is resolved by reloading rather than blindly retrying. This is a local trusted-filesystem adapter, not a deployed multi-host database or authenticated API. Browser snapshots serialize the exact same ledger and are validated on restore. No prior engine or UI deployment claimed.

## Acceptance register

| Sub-milestone | Acceptance evidence | Result |
|---|---|---|
| PT-05.1 | Match ID, append-only journal, unique origin/reason/source obligation IDs, command binding | PASS |
| PT-05.2 | Every transition reconciles the full ledger balance and six-denomination inventory | PASS |
| PT-05.3 | Both tax spaces route actual paid cash to the pot | PASS |
| PT-05.4 | Licensing and voluntary/mandatory bail route through the same journal | PASS |
| PT-05.5 | All 64 card fixtures retained; eligible fixed, development and property penalties journaled; opponent payment exception retained | PASS |
| PT-05.6 | Approved six bill assets pinned; exact decomposition checked across 0–5000, additional boundary amounts and invalid amounts | PASS |
| PT-05.7 | Landing on Chill Zone, including card movement and empty pot; passing does not collect | PASS |
| PT-05.8 | Atomic debit/credit, full bill inventory payout, bail plus collection in one command; concurrent duplicate payout rejected | PASS |
| PT-05.9 | Debt origin preserved; no payment before settlement; actual cash partial/zero bankruptcy with explicit write-off | PASS |
| PT-05.10 | Versioned durable local CAS, independent store instances, restart, match isolation, stale command rejection, corrupt-state rejection and full historical replay audit | PASS |

## Exact-source qualification

- [Successful qualification #51889578574](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51889578574), qualified source `51f16b6143328c71d65204bcfd9c416790edf247`, evidence commit `bf92008e2e21f3c932bf4dc4cc3305a2eb7dbef1`.
- 15/15 JavaScript and 6/6 Go test groups passed. 140 scenarios, 1,971 accepted and 170 rejected command outcomes; identical state SHA-256 digests, append-only ledger parity and serialized recovery. 146 newly posted jackpot entries (123 contributions, 23 collections), including five insolvency write-offs. All 64 individual card effects and three completed 2-, 4- and 6-seat games (320, 573 and 848 commands) retained.
- Independent Go tests exercised actual durable filesystem publication, duplicate contribution and jackpot collection races, match isolation, restart and full replay, plus tampered-history and malformed ledger rejection.
- All 11 evidence members and 13 source checksums independently recomputed from GitHub bytes and matched. [Permanent evidence](../../qualification/pt05/run-51889578574/), [parity summary](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt05/run-51889578574/PARITY.json), [exact integration receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt05/INTEGRATION.json).
- Version-3 rule data SHA-256 `dd73a2b92e969a02a5c61a5c02c4d2b30040e57eadd7ded79da47e28ce4e945d`; unchanged PT-04 card authority SHA-256 `22615610a472a94296eaf7d82450b382adc1625bccf8904c41ef83265a1e5123`. Prior artwork, preview, card data, build and static allocation retained. No full frontend build, Chromium rerun or unrelated service qualification.
- No real money, public match activation, network authorization, multi-host storage, physical animation or production deployment claimed.
