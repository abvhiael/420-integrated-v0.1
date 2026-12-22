# MJ-3.9 — Cross-language engine parity

**CLOSED — canonical engine parity qualification, permanent archival and repository integration (2026-12-21 Saskatchewan local date).**

The existing browser ES modules and authoritative Go engine implement the same frozen v1.0.0 ruleset. The wall, hand, scoring and match sources remain byte-identical to the qualified MJ-3.2 through MJ-3.8 implementation. New parity modules provide deterministic canonical JSON (sorted keys, preserved array order, printable ASCII state vocabulary, safe integer numbers, no insignificant whitespace) and explicit legal commands for each seat in each hand phase, including frozen claims and all kong types. Match-level command choices exclude terminal/between-hand play; trusted scheduling remains separate. Complete canonical state contains hidden tiles and is not a client projection.

The shared fixture inventory is the immutable retained gzip JSON traces from MJ-3.2, MJ-3.7 and MJ-3.8, with their archived checksums and source pins. The new gate independently replays these in each language, compares SHA-256 of canonical states and legal command arrays for each state, verifies every enumerated command against the actual reducer and rejects previously recorded illegal commands. It adds byte-canonical serialization coverage across 1,260 wall states, 1,148 hand states and 310 match states. Four match and thirty hand scenarios include special hands, cannabis, Green Goddess, kong/rob claims, settlement and full match progression. All six player command types and six hand phases must be exercised. The new evidence is structured JSON, not console dumps.

Retain the latest exact scorer evidence: 304 conventional cases, 294 oracle comparisons, 101 special recognition cases covering all 18 special hands, 309 Green Goddess score cases, and 176 payment comparisons. Verify the archived integrity and unchanged engine dependencies before accepting these as applicable. No duplicate scoring or wall suite launches; the new replay is necessary to qualify the newly implemented canonical representation and legal-action interface. Full application integration, authenticated projection and deployment are later milestones.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Browser-compatible JavaScript and authoritative Go engines | PASS — immutable previously qualified engine sources |
| Shared deterministic fixture manifest | 10/10 fixture pins; 11/11 dependency pins |
| Canonical serialization | 2,718 identical states (1,260 wall, 1,148 hand, 310 match) |
| Legal actions and executable command verification | 1,458 identical action sets; 8,802 verified legal commands |
| Rejected commands | 48/48 matching rejections |
| Scenario coverage | 30 hand and 4 match scenarios; all six command types and six hand phases |
| Conventional recognition and faan | 304 exact scoring cases; 294 oracle comparisons retained |
| Special recognition | 101 cases covering all 18 special hands; 309 Green Goddess cases retained |
| Deterministic payment | 176/176 retained |
| Focused tests | 8 JavaScript and 2 Go tests PASS; zero failures or skips in dedicated JS suite |
| Structured parity JSON | PASS |
| Evidence integrity | 40 retained checksums; 8 new checksums independently verified before and after archive |

Candidate `9957fea680b2b3a0ecb411163081fa1f1e06b014` qualified in [run 50956628490](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50956628490). Archive job 157309620705 independently verified the repository readback at `0f78e87708eabc58f1b8879f1227fe3d10f671a5`. [Permanent evidence](../../../qualification/mj3-9/).

Main baseline `6b3e4abac1a31d3474b121b1995633e5b155b288` contains nine intervening DOOBR RM11 commits; no overlapping changes or unexpected Mahjong dependency differences. Exact qualified source and archive blobs are integrated, excluding the isolated runner tree. Previously qualified frozen specification, wall, hand, score and match sources remain unchanged. No implementation tests restarted for closure. See [consolidated MJ-3 closure](MJ-3-RULES-ENGINE.md).
