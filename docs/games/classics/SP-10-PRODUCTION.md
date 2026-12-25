# SP-10 — Production deployment and activation

Status: CLOSED — wallet-free production publication and qualification (2026-12-24). Authenticated production activation remains DEFERRED / NOT QUALIFIED; full BC-15 operational closure remains open.

Frozen SP-9 integrated source `5c21c7ecc8738808b5b3fe37e59bfcf100af3e8f`, permanent SP-9 archive `814c7c1c80f743038bfb60098b5812cf951613d4`. Rules specification blob `e845b791937c69aca42bb1a358f186f6b01b2b29`; parity fixture blob `f75ed5a24bd2cd02f1b1865d4bc65c42d54d5eee`; SP-3.9 retained 1,714/1,714 parity records, digest ab4edc2fe2fe5f9766f83350ce0e3175e5e604b337b336e29d3cc89dd5aa2f21. Artwork manifest blob `1c3997a954381248dc9de543cccb250ba51d2909`, exactly 166 approved PNGs and 52 faces plus back, logo, wallpaper and 111 UI assets. Reuse SP-1–SP-9 evidence; exact release qualification checks source identity and published bytes, without rerunning canonical game or security suites.

## Activation and operating constraints

Production Render service `srv-dc0iijm1egvs7382fkag` autoDeploy disabled; current live deployment `dep-dcip4cmtlv9c738itf3g` (commit `9db4f0635ddf6402c4eb8d74c554c203220012f9`, December 18 Hearts release), not SP-10. Approved Neon project `patient-night-81272367`, main branch `br-dark-cloud-becyw66f` reports archived on December 24; consumption period ends 2027-01-01T00:00:00Z. Prior GO-10/MJ-10 SQL HTTP 402 quota exceeded and compute start HTTP 423 are retained historical evidence; owner deferred Neon qualification until after New Year. No new SQL or compute start attempted, no billing change, grants, migration or shared-service restart. A reset date is not connectivity proof.

Backend prepared production mode requires exact `SOCIAL420_SPADES_RELEASE_AUTHORIZATION=sp10:5c21c7ecc8738808b5b3fe37e59bfcf100af3e8f:814c7c1c80f743038bfb60098b5812cf951613d4:e845b791937c69aca42bb1a358f186f6b01b2b29`, patched Go 1.26.12, existing authenticated room and communication dependencies, actual ReadySpades and ReadySpadesSocial checks (migrations 024 and 025 plus applicable prior schema and least-privilege grants). Readiness checks canonical production mode, recent successful bot sweep and current DB ping. Frontend fails closed outside exact production readiness; loopback acceptance unchanged. Do not use restricted acceptance as a production bypass.

Wallet-free local Spades is published to the existing `bonggoggles` Cloudflare Pages main target. Production configuration and unrelated flags were preserved; no development preview is exposed. See the final acceptance register below.

## Operational resumption

After confirmed Neon access, apply canonical migrations 024/025 and intervening prerequisites only to approved database with established owner and runtime role; verify TLS, SCRAM, grants and canonical schema, then set production mode and exact release evidence on existing Render service without replacing other variables. Verify exact deployed revision, startup readiness, database, 420ID authentication, live four-human/mixed matches, invitations, chat, history, statistics, rematches, refresh/reconnect and restart recovery; archive evidence. No physical-device claim from emulation. Production shared-service restart requires healthy database and known rollback target. Frontend rollback to recorded previous Cloudflare deployment; backend rollback disable Spades mode and restore prior deployment only after shared DB compatibility review. Never delete additive schema/history. Owner authorized closure of the wallet-free publication scope on 2026-12-24; authenticated production activation remains deferred until after New Year and actual Neon connectivity recovery. Full SP-10 operational acceptance and BC-15 closure require the outstanding gates above; no live multiplayer or new physical-device claim is made.

## Final wallet-free acceptance register — 2026-12-24

| Gate | Disposition |
| --- | --- |
| Exact SP-9 source, rules, parity, artwork and evidence freeze | PASS — original release run |
| Affected backend authorization/build and frontend release gates | PASS — original release run; backend prepared only, not activated |
| Cloudflare configuration, release package and canonical production publication | PASS — original run; unchanged canonical deployment independently confirmed before and after corrective live run |
| Original live network independence | FAIL — three external Cloudflare analytics script requests; original failure retained without reclassification |
| Corrective live static-only network isolation | PASS — exact known analytics script blocked by policy, all other non-static/external requests and WebSockets rejected; no analytics attempts observed on corrective execution, zero unexpected requests; 1,663 permitted static requests |
| Approved PNG artwork and runtime bytes | PASS — 166/166 assets, 29/29 runtime/catalogue paths and exact retained runtime configuration |
| Catalogue, local play, Easy/Medium/Hard, recovery and responsive emulation | PASS — three complete 13-trick hands (39 tricks), Chromium desktop/mobile and WebKit mobile; mid-hand and settled refresh; zero page errors |
| Printable rules, inaccessible preview and online readiness | PASS — authenticated production remains fail-closed |
| Permanent evidence and independent repository readback | PASS — 19 original files (18 checksums), 13 corrective files (12 checksums), original ZIP and three archive-level checksums |
| Live Neon, Render activation, live 420ID, multiplayer and operational recovery | DEFERRED / NOT QUALIFIED — after New Year and demonstrated Neon recovery; no new database or backend activation |
| Wallet-free publication scope | CLOSED |

- Original [run 51666245167](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51666245167), exact workflow source `8dcf8df2d3a12b908dfe32419116628f2a9ea5d8`; original artifact 17801472398, ZIP SHA-256 `6f8a074db3152831c77f8e9ab4051813d74d3cf2cbc28fca61e0517e7d56acd1`.
- Exact published production commit `da509c79899ace8c4b5427fb45de51439bbfd425`; canonical deployment `df16c066-89e7-47e6-8511-f098b89ea044`; previous rollback target `d53630f1-9912-40af-a79e-59a316953388`. No corrective republish.
- Corrective [run 51668574569](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51668574569), exact qualification source `f99b8b010e83687e188f834a81205ce14258524a`; permanent [archive](../../../qualification/sp10/) at `1a4d9bbf7a9e54f641971d93dc1b75cea3fa1f37`, [public report](https://github.com/abvhiael/420-integrated-v0.1/blob/43d55aa42f595ba743a4a8061cde0ef1ff085d76/qualification/sp10/corrective/PUBLIC.json), [archive checksums](../../../qualification/sp10/ARCHIVE-SHA256SUMS). Repository readback PASS in corrective run.
- Scope reconciliation: no game-engine, artwork, security, backend runtime or production configuration changes during corrective qualification. No redundant tests, billing changes or database operations are required for this wallet-free closure.
